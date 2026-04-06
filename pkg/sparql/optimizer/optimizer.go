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

// Package optimizer applies simple optimizations to translated SQL results.
// Current optimizations include filter pushdown. Redundant join elimination
// and subquery-to-CTE conversion are stubbed for future implementation.
package optimizer

import (
	"regexp"
	"strings"

	"github.com/logos-project/logos/pkg/sparql/translator"
)

// Optimizer applies post-translation SQL optimizations.
type Optimizer struct{}

// NewOptimizer creates a new Optimizer.
func NewOptimizer() *Optimizer {
	return &Optimizer{}
}

// Optimize applies available optimizations to the SQL result.
// The input is not modified; a new SQLResult is returned.
func (o *Optimizer) Optimize(sql *translator.SQLResult) *translator.SQLResult {
	optimized := &translator.SQLResult{
		SQL:        sql.SQL,
		Parameters: sql.Parameters,
		Dialect:    sql.Dialect,
		Explain:    sql.Explain,
	}

	optimized.SQL = pushFiltersDown(optimized.SQL)
	optimized.SQL = eliminateRedundantJoins(optimized.SQL)
	optimized.SQL = convertSubqueriesToCTEs(optimized.SQL)

	if optimized.SQL != sql.SQL {
		if optimized.Explain != "" {
			optimized.Explain += "; "
		}
		optimized.Explain += "optimizer applied transformations"
	}

	return optimized
}

// ---------- filter pushdown ----------

// pushFiltersDown moves WHERE conditions that reference a single table alias
// into the corresponding JOIN ON clause, reducing intermediate result sizes.
//
// Example transformation:
//
//	FROM t1 INNER JOIN t2 ON t2.fk = t1.pk WHERE t2.status = 'active'
//	→ FROM t1 INNER JOIN t2 ON t2.fk = t1.pk AND t2.status = 'active'
func pushFiltersDown(sql string) string {
	// Split into main clauses.
	whereParts := splitWHERE(sql)
	if whereParts.where == "" {
		return sql // nothing to push
	}

	conditions := splitAND(whereParts.where)
	if len(conditions) == 0 {
		return sql
	}

	remaining := make([]string, 0, len(conditions))
	pushed := make(map[string][]string) // alias -> pushed conditions

	// Pattern to extract table alias from a simple condition like "t2.col = 'val'"
	aliasRe := regexp.MustCompile(`^(t\d+)\.`)

	for _, cond := range conditions {
		cond = strings.TrimSpace(cond)
		if cond == "" {
			continue
		}

		// Only push conditions that reference exactly one table alias.
		matches := aliasRe.FindAllStringSubmatch(cond, -1)
		aliases := uniqueAliases(matches)

		if len(aliases) == 1 && isJoinedTable(aliases[0], whereParts.from) {
			pushed[aliases[0]] = append(pushed[aliases[0]], cond)
		} else {
			remaining = append(remaining, cond)
		}
	}

	if len(pushed) == 0 {
		return sql // nothing to push
	}

	// Rebuild FROM clause with pushed conditions appended to ON clauses.
	newFrom := whereParts.from
	for alias, conds := range pushed {
		// Find "alias ON <condition>" and append our pushed conditions.
		onPattern := regexp.MustCompile(`(\b` + regexp.QuoteMeta(alias) + `\s+ON\s+)(.+?)(\n|$)`)
		newFrom = onPattern.ReplaceAllStringFunc(newFrom, func(match string) string {
			parts := onPattern.FindStringSubmatch(match)
			if len(parts) < 4 {
				return match
			}
			return parts[1] + parts[2] + " AND " + strings.Join(conds, " AND ") + parts[3]
		})
	}

	// Rebuild SQL.
	var sb strings.Builder
	sb.WriteString(whereParts.selectClause)
	sb.WriteString("\n")
	sb.WriteString(newFrom)
	if len(remaining) > 0 {
		sb.WriteString("\nWHERE ")
		sb.WriteString(strings.Join(remaining, "\n  AND "))
	}
	if whereParts.tail != "" {
		sb.WriteString("\n")
		sb.WriteString(whereParts.tail)
	}
	return sb.String()
}

// sqlParts holds decomposed SQL for manipulation.
type sqlParts struct {
	selectClause string
	from         string
	where        string
	tail         string // ORDER BY, LIMIT, etc.
}

func splitWHERE(sql string) sqlParts {
	var parts sqlParts

	// Find SELECT ... FROM boundary
	fromIdx := strings.Index(sql, "\nFROM ")
	if fromIdx < 0 {
		parts.selectClause = sql
		return parts
	}
	parts.selectClause = sql[:fromIdx]
	rest := sql[fromIdx+1:]

	// Find WHERE
	whereIdx := strings.Index(rest, "\nWHERE ")
	if whereIdx < 0 {
		// No WHERE; check for ORDER BY / LIMIT
		tailIdx := findTailIndex(rest)
		if tailIdx >= 0 {
			parts.from = rest[:tailIdx]
			parts.tail = rest[tailIdx+1:]
		} else {
			parts.from = rest
		}
		return parts
	}
	parts.from = rest[:whereIdx]
	afterWhere := rest[whereIdx+7:] // skip "\nWHERE "

	// Find ORDER BY / LIMIT after WHERE
	tailIdx := findTailIndex(afterWhere)
	if tailIdx >= 0 {
		parts.where = afterWhere[:tailIdx]
		parts.tail = afterWhere[tailIdx+1:]
	} else {
		parts.where = afterWhere
	}

	return parts
}

func findTailIndex(s string) int {
	for _, marker := range []string{"\nORDER BY ", "\nLIMIT ", "\nOFFSET "} {
		idx := strings.Index(s, marker)
		if idx >= 0 {
			return idx
		}
	}
	return -1
}

func splitAND(where string) []string {
	// Split on " AND " respecting the fact that conditions may span lines.
	parts := strings.Split(where, "\n  AND ")
	if len(parts) == 1 {
		parts = strings.Split(where, " AND ")
	}
	return parts
}

func uniqueAliases(matches [][]string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, m := range matches {
		if len(m) >= 2 && !seen[m[1]] {
			seen[m[1]] = true
			result = append(result, m[1])
		}
	}
	return result
}

func isJoinedTable(alias string, fromClause string) bool {
	// A table is a "joined" table if it appears in a JOIN (not the first FROM table).
	return strings.Contains(fromClause, "JOIN") &&
		strings.Contains(fromClause, alias+" ON")
}

// ---------- redundant join elimination (stub) ----------

// eliminateRedundantJoins removes joins that are not referenced in the SELECT
// or WHERE clauses and whose columns are not needed. This is a stub that
// returns the input unchanged; full implementation is planned.
func eliminateRedundantJoins(sql string) string {
	// TODO: Implement redundant join elimination.
	// Strategy: parse table aliases from SELECT + WHERE, then remove JOINs
	// whose aliases are unreferenced (provided no FK dependency exists).
	return sql
}

// ---------- subquery to CTE conversion (stub) ----------

// convertSubqueriesToCTEs rewrites correlated subqueries as Common Table
// Expressions where beneficial. This is a stub that returns the input
// unchanged; full implementation is planned.
func convertSubqueriesToCTEs(sql string) string {
	// TODO: Implement subquery-to-CTE conversion.
	// Strategy: detect subqueries in WHERE/SELECT, extract to WITH clause,
	// replace inline reference with CTE name.
	return sql
}
