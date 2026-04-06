// Copyright 2024 The LOGOS Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package translator

import (
	"fmt"
	"strings"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/sparql/parser"
)

// SQLTranslator implements the Translator interface by converting SPARQL AST
// nodes to dialect-aware SQL fragments.
type SQLTranslator struct{}

// NewSQLTranslator creates a new SQLTranslator.
func NewSQLTranslator() *SQLTranslator {
	return &SQLTranslator{}
}

// Ensure SQLTranslator satisfies Translator at compile time.
var _ Translator = (*SQLTranslator)(nil)

// ---------- internal bookkeeping ----------

// tableRef tracks a resolved table and its alias.
type tableRef struct {
	binding  *model.DataBinding
	alias    string
	joinType string // "", "LEFT OUTER JOIN"
	joinCond string // ON condition for joins
}

// varMapping records which table alias + column a SPARQL variable maps to.
type varMapping struct {
	tableAlias string
	column     string
}

// translationCtx holds mutable state during a single translation.
type translationCtx struct {
	dialect      Dialect
	prefixes     map[string]string              // prefix -> IRI namespace
	bindings     map[string]*model.DataBinding   // entity_type_id -> binding
	tables       []tableRef
	varMap       map[string]varMapping           // variable name (without ?) -> mapping
	whereClauses []string
	params       []interface{}
	aliasCounter int
	explain      []string
}

func newCtx(dialect Dialect, prefixes []parser.Prefix, bindings []*model.DataBinding) *translationCtx {
	ctx := &translationCtx{
		dialect:  dialect,
		prefixes: make(map[string]string),
		bindings: make(map[string]*model.DataBinding),
		varMap:   make(map[string]varMapping),
	}
	for _, p := range prefixes {
		ctx.prefixes[p.Name] = p.IRI
	}
	for _, b := range bindings {
		ctx.bindings[b.EntityTypeID] = b
	}
	return ctx
}

func (ctx *translationCtx) nextAlias() string {
	ctx.aliasCounter++
	return fmt.Sprintf("t%d", ctx.aliasCounter)
}

// resolveNodeToEntityType extracts the entity type name from a Node.
// Handles full IRIs (http://hl7.org/fhir/Patient), prefixed names
// (fhir:Patient), and bare names (Patient).
func (ctx *translationCtx) resolveNodeToEntityType(n parser.Node) string {
	val := n.Value

	// First, try to strip a known namespace prefix (works for full IRIs).
	for _, ns := range ctx.prefixes {
		if strings.HasPrefix(val, ns) {
			return strings.TrimPrefix(val, ns)
		}
	}

	// Try prefixed-name form: "prefix:LocalName" -> extract local part
	// using declared prefixes to confirm the prefix is valid.
	if idx := strings.Index(val, ":"); idx >= 0 {
		prefix := val[:idx]
		local := val[idx+1:]
		if _, ok := ctx.prefixes[prefix]; ok {
			return local
		}
		// Well-known prefixes that may not be declared.
		if prefix == "rdf" || prefix == "rdfs" || prefix == "owl" || prefix == "xsd" {
			return local
		}
	}

	// Full IRI without matching prefix: return fragment after last / or #.
	if idx := strings.LastIndexAny(val, "/#"); idx >= 0 {
		return val[idx+1:]
	}

	return val
}

// resolveNodeToProperty extracts the property name from a predicate Node.
func (ctx *translationCtx) resolveNodeToProperty(n parser.Node) string {
	return ctx.resolveNodeToEntityType(n) // same resolution logic
}

// isRDFTypeNode checks if a predicate Node represents rdf:type (or the 'a' keyword).
func isRDFTypeNode(n parser.Node) bool {
	return n.Value == "a" ||
		n.Value == "rdf:type" ||
		n.Value == "http://www.w3.org/1999/02/22-rdf-syntax-ns#type"
}

// isVariableNode checks if a Node is a variable.
func isVariableNode(n parser.Node) bool {
	return n.Type == parser.NodeVariable
}

// quoteIdent quotes an identifier according to the SQL dialect.
func (ctx *translationCtx) quoteIdent(name string) string {
	switch ctx.dialect {
	case SparkSQL:
		return "`" + name + "`"
	default: // PostgreSQL, ANSISQL
		return "\"" + name + "\""
	}
}

// qualifiedTable returns the fully-qualified table reference for a binding.
func (ctx *translationCtx) qualifiedTable(b *model.DataBinding) string {
	switch ctx.dialect {
	case SparkSQL:
		return ctx.quoteIdent(b.CatalogName) + "." +
			ctx.quoteIdent(b.SchemaName) + "." +
			ctx.quoteIdent(b.TableName)
	case PostgreSQL:
		return ctx.quoteIdent(b.SchemaName) + "." +
			ctx.quoteIdent(b.TableName)
	default: // ANSISQL
		return ctx.quoteIdent(b.SchemaName) + "." +
			ctx.quoteIdent(b.TableName)
	}
}

// findColumn looks up the column name for a property ID in a binding.
func findColumn(b *model.DataBinding, propertyID string) (string, bool) {
	for _, cm := range b.ColumnMappings {
		if cm.PropertyID == propertyID {
			return cm.ColumnName, true
		}
	}
	return "", false
}

// findBindingForEntity looks up the data binding for a given entity type ID.
func (ctx *translationCtx) findBindingForEntity(entityTypeID string) (*model.DataBinding, error) {
	b, ok := ctx.bindings[entityTypeID]
	if !ok {
		return nil, fmt.Errorf("no data binding found for entity type %q", entityTypeID)
	}
	return b, nil
}

// ---------- main translation ----------

// Translate converts a SPARQL query AST into SQL.
func (t *SQLTranslator) Translate(query *parser.Query, bindings []*model.DataBinding, dialect Dialect) (*SQLResult, error) {
	ctx := newCtx(dialect, query.Prefixes, bindings)

	// Phase 1: Process WHERE patterns to build tables, joins, filters.
	if query.Where != nil {
		if err := ctx.processGroupPattern(query.Where, false); err != nil {
			return nil, fmt.Errorf("translating WHERE patterns: %w", err)
		}
	}

	// Phase 2: Build SELECT list from query variables.
	selectCols, err := ctx.buildSelectList(query.Variables)
	if err != nil {
		return nil, fmt.Errorf("building SELECT list: %w", err)
	}

	// Phase 3: Assemble full SQL.
	sql := ctx.assembleSQL(query, selectCols)

	return &SQLResult{
		SQL:        sql,
		Parameters: ctx.params,
		Dialect:    dialect,
		Explain:    strings.Join(ctx.explain, "; "),
	}, nil
}

// processGroupPattern handles a GroupGraphPattern (the { ... } block).
func (ctx *translationCtx) processGroupPattern(ggp *parser.GroupGraphPattern, optional bool) error {
	// Process basic patterns (triples, binds, etc.)
	for _, p := range ggp.Patterns {
		switch tp := p.(type) {
		case parser.TriplePattern:
			if err := ctx.processTriple(tp, optional); err != nil {
				return err
			}
		default:
			// Skip unsupported pattern types (BindPattern, ValuesPattern)
		}
	}

	// Process filters -> WHERE clauses
	for _, f := range ggp.Filters {
		clause, err := ctx.translateExpression(f)
		if err != nil {
			return fmt.Errorf("translating filter: %w", err)
		}
		ctx.whereClauses = append(ctx.whereClauses, clause)
	}

	// Process OPTIONAL blocks -> LEFT OUTER JOINs
	for _, opt := range ggp.Optionals {
		if err := ctx.processGroupPattern(opt, true); err != nil {
			return err
		}
	}

	// Process UNION blocks
	for _, union := range ggp.Unions {
		if err := ctx.processGroupPattern(union, false); err != nil {
			return err
		}
	}

	return nil
}

// processTriple handles a single triple pattern.
func (ctx *translationCtx) processTriple(tp parser.TriplePattern, optional bool) error {
	subj := tp.Subject
	pred := tp.Predicate
	obj := tp.Object

	// Case 1: rdf:type triple -> FROM clause table selection.
	if isRDFTypeNode(pred) {
		entityType := ctx.resolveNodeToEntityType(obj)
		binding, err := ctx.findBindingForEntity(entityType)
		if err != nil {
			return err
		}
		alias := ctx.nextAlias()
		joinType := ""
		if optional {
			joinType = "LEFT OUTER JOIN"
		}
		ctx.tables = append(ctx.tables, tableRef{
			binding:  binding,
			alias:    alias,
			joinType: joinType,
		})
		// Map the subject variable to this table.
		if isVariableNode(subj) {
			ctx.varMap[subj.Value] = varMapping{tableAlias: alias}
		}
		ctx.explain = append(ctx.explain,
			fmt.Sprintf("rdf:type %s -> table %s as %s", entityType, binding.TableName, alias))
		return nil
	}

	// Case 2: Property access triple -> column reference.
	propertyID := ctx.resolveNodeToProperty(pred)

	// Find which table the subject variable is bound to.
	if !isVariableNode(subj) {
		return fmt.Errorf("subject must be a variable, got %s", subj.Type)
	}
	subjMapping, ok := ctx.varMap[subj.Value]
	if !ok {
		return fmt.Errorf("subject variable ?%s not bound to a table (missing rdf:type triple?)", subj.Value)
	}

	// Find the table's binding to look up the column.
	var binding *model.DataBinding
	for _, t := range ctx.tables {
		if t.alias == subjMapping.tableAlias {
			binding = t.binding
			break
		}
	}
	if binding == nil {
		return fmt.Errorf("internal error: no binding for alias %q", subjMapping.tableAlias)
	}

	col, found := findColumn(binding, propertyID)
	if !found {
		return fmt.Errorf("property %q not found in column mappings for entity %q", propertyID, binding.EntityTypeID)
	}

	// If the object is a variable, map it to this column.
	if isVariableNode(obj) {
		ctx.varMap[obj.Value] = varMapping{
			tableAlias: subjMapping.tableAlias,
			column:     col,
		}
	} else {
		// Literal value -> WHERE clause equality.
		ctx.whereClauses = append(ctx.whereClauses,
			fmt.Sprintf("%s.%s = '%s'", subjMapping.tableAlias, ctx.quoteIdent(col), obj.Value))
	}

	return nil
}

// ---------- JOIN resolution ----------

// resolveJoinConditions infers join conditions between tables by matching
// foreign key column mappings.
func (ctx *translationCtx) resolveJoinConditions() {
	for i := 1; i < len(ctx.tables); i++ {
		if ctx.tables[i].joinCond != "" {
			continue
		}
		current := ctx.tables[i]
		for j := 0; j < i; j++ {
			prev := ctx.tables[j]
			// Check if current table has a FK referencing the previous table.
			for _, cm := range current.binding.ColumnMappings {
				if cm.PropertyID == prev.binding.EntityTypeID ||
					strings.HasSuffix(cm.PropertyID, prev.binding.EntityTypeID+"_id") ||
					strings.EqualFold(cm.PropertyID, strings.ToLower(prev.binding.EntityTypeID)+"_id") {
					ctx.tables[i].joinCond = fmt.Sprintf("%s.%s = %s.%s",
						current.alias, ctx.quoteIdent(cm.ColumnName),
						prev.alias, ctx.quoteIdent(findPKColumn(prev.binding)))
					break
				}
			}
			if ctx.tables[i].joinCond != "" {
				break
			}
			// Reverse: previous table references current table.
			for _, cm := range prev.binding.ColumnMappings {
				if cm.PropertyID == current.binding.EntityTypeID ||
					strings.HasSuffix(cm.PropertyID, current.binding.EntityTypeID+"_id") ||
					strings.EqualFold(cm.PropertyID, strings.ToLower(current.binding.EntityTypeID)+"_id") {
					ctx.tables[i].joinCond = fmt.Sprintf("%s.%s = %s.%s",
						prev.alias, ctx.quoteIdent(cm.ColumnName),
						current.alias, ctx.quoteIdent(findPKColumn(current.binding)))
					break
				}
			}
		}
	}
}

// findPKColumn returns the column name for the primary key (first "id"-like
// property, or the first column as fallback).
func findPKColumn(b *model.DataBinding) string {
	for _, cm := range b.ColumnMappings {
		if strings.HasSuffix(cm.PropertyID, "_id") || cm.PropertyID == "id" {
			return cm.ColumnName
		}
	}
	if len(b.ColumnMappings) > 0 {
		return b.ColumnMappings[0].ColumnName
	}
	return "id"
}

// ---------- filter / expression translation ----------

func (ctx *translationCtx) translateExpression(expr parser.Expression) (string, error) {
	switch e := expr.(type) {
	case parser.CompareExpr:
		left, err := ctx.translateExpression(e.Left)
		if err != nil {
			return "", err
		}
		right, err := ctx.translateExpression(e.Right)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s %s %s)", left, e.Op, right), nil

	case parser.LogicalExpr:
		if e.Right == nil {
			// Unary NOT
			inner, err := ctx.translateExpression(e.Left)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("(NOT %s)", inner), nil
		}
		left, err := ctx.translateExpression(e.Left)
		if err != nil {
			return "", err
		}
		right, err := ctx.translateExpression(e.Right)
		if err != nil {
			return "", err
		}
		sqlOp := "AND"
		if e.Op == "||" {
			sqlOp = "OR"
		}
		return fmt.Sprintf("(%s %s %s)", left, sqlOp, right), nil

	case parser.FunctionExpr:
		return ctx.translateFunction(e)

	case parser.VarExpr:
		m, ok := ctx.varMap[e.Name]
		if !ok {
			return "", fmt.Errorf("filter references unbound variable ?%s", e.Name)
		}
		return fmt.Sprintf("%s.%s", m.tableAlias, ctx.quoteIdent(m.column)), nil

	case parser.LiteralExpr:
		escaped := strings.ReplaceAll(e.Value, "'", "''")
		return "'" + escaped + "'", nil

	case parser.IRIExpr:
		return "'" + e.Value + "'", nil

	default:
		return "", fmt.Errorf("unsupported expression type: %T", expr)
	}
}

func (ctx *translationCtx) translateFunction(f parser.FunctionExpr) (string, error) {
	name := strings.ToUpper(f.Name)
	switch name {
	case "CONTAINS":
		if len(f.Args) < 2 {
			return "", fmt.Errorf("CONTAINS requires 2 arguments")
		}
		haystack, err := ctx.translateExpression(f.Args[0])
		if err != nil {
			return "", err
		}
		needle, err := ctx.translateExpression(f.Args[1])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s LIKE '%%' || %s || '%%'", haystack, needle), nil

	case "REGEX":
		if len(f.Args) < 2 {
			return "", fmt.Errorf("REGEX requires at least 2 arguments")
		}
		operand, err := ctx.translateExpression(f.Args[0])
		if err != nil {
			return "", err
		}
		pattern, err := ctx.translateExpression(f.Args[1])
		if err != nil {
			return "", err
		}
		switch ctx.dialect {
		case SparkSQL:
			return fmt.Sprintf("RLIKE(%s, %s)", operand, pattern), nil
		case PostgreSQL:
			return fmt.Sprintf("%s ~ %s", operand, pattern), nil
		default:
			return fmt.Sprintf("%s LIKE %s", operand, pattern), nil
		}

	case "BOUND":
		if len(f.Args) < 1 {
			return "", fmt.Errorf("BOUND requires 1 argument")
		}
		operand, err := ctx.translateExpression(f.Args[0])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s IS NOT NULL", operand), nil

	case "STR":
		if len(f.Args) < 1 {
			return "", fmt.Errorf("STR requires 1 argument")
		}
		operand, err := ctx.translateExpression(f.Args[0])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("CAST(%s AS STRING)", operand), nil

	case "LANG":
		return "NULL", nil

	default:
		args := make([]string, 0, len(f.Args))
		for _, a := range f.Args {
			s, err := ctx.translateExpression(a)
			if err != nil {
				return "", err
			}
			args = append(args, s)
		}
		return fmt.Sprintf("%s(%s)", name, strings.Join(args, ", ")), nil
	}
}

// ---------- SELECT list ----------

func (ctx *translationCtx) buildSelectList(vars []parser.Variable) ([]string, error) {
	cols := make([]string, 0, len(vars))
	for _, v := range vars {
		if v.IsWildcard {
			for varName, m := range ctx.varMap {
				if m.column != "" {
					col := fmt.Sprintf("%s.%s AS %s", m.tableAlias,
						ctx.quoteIdent(m.column), ctx.quoteIdent(varName))
					cols = append(cols, col)
				}
			}
			continue
		}
		m, ok := ctx.varMap[v.Name]
		if !ok {
			return nil, fmt.Errorf("SELECT variable ?%s not bound in WHERE clause", v.Name)
		}
		col := fmt.Sprintf("%s.%s AS %s", m.tableAlias,
			ctx.quoteIdent(m.column), ctx.quoteIdent(v.Name))
		cols = append(cols, col)
	}
	return cols, nil
}

// ---------- SQL assembly ----------

func (ctx *translationCtx) assembleSQL(query *parser.Query, selectCols []string) string {
	var sb strings.Builder

	sb.WriteString("SELECT ")
	sb.WriteString(strings.Join(selectCols, ", "))

	// FROM + JOINs
	ctx.resolveJoinConditions()
	for i, t := range ctx.tables {
		if i == 0 {
			sb.WriteString("\nFROM ")
			sb.WriteString(ctx.qualifiedTable(t.binding))
			sb.WriteString(" ")
			sb.WriteString(t.alias)
		} else {
			jt := "INNER JOIN"
			if t.joinType != "" {
				jt = t.joinType
			}
			sb.WriteString("\n")
			sb.WriteString(jt)
			sb.WriteString(" ")
			sb.WriteString(ctx.qualifiedTable(t.binding))
			sb.WriteString(" ")
			sb.WriteString(t.alias)
			if t.joinCond != "" {
				sb.WriteString(" ON ")
				sb.WriteString(t.joinCond)
			}
		}
	}

	// WHERE
	if len(ctx.whereClauses) > 0 {
		sb.WriteString("\nWHERE ")
		sb.WriteString(strings.Join(ctx.whereClauses, "\n  AND "))
	}

	// ORDER BY
	if len(query.OrderBy) > 0 {
		sb.WriteString("\nORDER BY ")
		orderParts := make([]string, 0, len(query.OrderBy))
		for _, o := range query.OrderBy {
			part := ctx.translateOrderExpr(o.Expr)
			if o.Ascending {
				part += " ASC"
			} else {
				part += " DESC"
			}
			orderParts = append(orderParts, part)
		}
		sb.WriteString(strings.Join(orderParts, ", "))
	}

	// LIMIT / OFFSET
	if query.Limit > 0 {
		sb.WriteString(fmt.Sprintf("\nLIMIT %d", query.Limit))
	}
	if query.Offset > 0 {
		sb.WriteString(fmt.Sprintf("\nOFFSET %d", query.Offset))
	}

	return sb.String()
}

func (ctx *translationCtx) translateOrderExpr(expr parser.Expression) string {
	switch e := expr.(type) {
	case parser.VarExpr:
		if m, ok := ctx.varMap[e.Name]; ok {
			return fmt.Sprintf("%s.%s", m.tableAlias, ctx.quoteIdent(m.column))
		}
		return e.Name
	default:
		s, err := ctx.translateExpression(expr)
		if err != nil {
			return "1"
		}
		return s
	}
}
