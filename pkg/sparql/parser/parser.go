// Copyright 2024 The LOGOS Authors
//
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

package parser

import (
	"fmt"
	"strconv"
	"strings"
)

// Parser is a recursive descent parser for SPARQL 1.1 queries.
type Parser struct {
	lexer    *Lexer
	prefixes map[string]string // prefix -> IRI mapping
}

// Parse parses a SPARQL query string and returns the AST.
func Parse(input string) (*Query, error) {
	p := &Parser{
		lexer:    NewLexer(input),
		prefixes: make(map[string]string),
	}
	return p.parseQuery()
}

func (p *Parser) error(tok Token, msg string) error {
	return fmt.Errorf("parse error at line %d, column %d: %s (got %s)", tok.Line, tok.Col, msg, tok)
}

func (p *Parser) expect(expected TokenType) (Token, error) {
	tok := p.lexer.Next()
	if tok.Type != expected {
		return tok, p.error(tok, fmt.Sprintf("expected %s", expected))
	}
	return tok, nil
}

func (p *Parser) parseQuery() (*Query, error) {
	q := &Query{Limit: -1, Offset: -1}

	// Parse prefixes
	prefixes, err := p.parsePrefixes()
	if err != nil {
		return nil, err
	}
	q.Prefixes = prefixes

	// Parse query form
	tok := p.lexer.Peek()
	switch tok.Type {
	case TokenSELECT:
		q.Type = SelectQuery
		if err := p.parseSelectClause(q); err != nil {
			return nil, err
		}
	case TokenASK:
		q.Type = AskQuery
		p.lexer.Next()
	case TokenCONSTRUCT:
		q.Type = ConstructQuery
		p.lexer.Next()
		// Skip construct template for now - just consume until WHERE
		for {
			t := p.lexer.Peek()
			if t.Type == TokenWHERE || t.Type == TokenEOF {
				break
			}
			p.lexer.Next()
		}
	case TokenDESCRIBE:
		q.Type = DescribeQuery
		p.lexer.Next()
		// Consume described resources
		for {
			t := p.lexer.Peek()
			if t.Type == TokenWHERE || t.Type == TokenEOF || t.Type == TokenLBRACE {
				break
			}
			p.lexer.Next()
		}
	default:
		return nil, p.error(tok, "expected SELECT, ASK, CONSTRUCT, or DESCRIBE")
	}

	// Parse WHERE clause
	where, err := p.parseWhereClause()
	if err != nil {
		return nil, err
	}
	q.Where = where

	// Parse solution modifiers
	if err := p.parseSolutionModifiers(q); err != nil {
		return nil, err
	}

	return q, nil
}

func (p *Parser) parsePrefixes() ([]Prefix, error) {
	var prefixes []Prefix
	for p.lexer.Peek().Type == TokenPREFIX {
		p.lexer.Next() // consume PREFIX

		// Expect prefix name with colon (e.g., "logos:")
		tok := p.lexer.Next()
		var name string
		if tok.Type == TokenPNAME {
			// "logos:" gets lexed as PNAME with value "logos:"
			name = tok.Value
			if strings.HasSuffix(name, ":") {
				name = strings.TrimSuffix(name, ":")
			} else if idx := strings.Index(name, ":"); idx >= 0 {
				name = name[:idx]
			}
		} else {
			return nil, p.error(tok, "expected prefix name")
		}

		// Expect IRI
		iriTok, err := p.expect(TokenIRI)
		if err != nil {
			return nil, err
		}

		prefix := Prefix{Name: name, IRI: iriTok.Value}
		prefixes = append(prefixes, prefix)
		p.prefixes[name] = iriTok.Value
	}
	return prefixes, nil
}

func (p *Parser) parseSelectClause(q *Query) error {
	p.lexer.Next() // consume SELECT

	// Check for DISTINCT/REDUCED
	tok := p.lexer.Peek()
	if tok.Type == TokenDISTINCT || tok.Type == TokenREDUCED {
		p.lexer.Next()
	}

	// Parse variable list or *
	tok = p.lexer.Peek()
	if tok.Type == TokenSTAR {
		p.lexer.Next()
		q.Variables = []Variable{{IsWildcard: true}}
	} else {
		for {
			tok = p.lexer.Peek()
			if tok.Type != TokenVAR && tok.Type != TokenLPAREN {
				break
			}
			if tok.Type == TokenVAR {
				p.lexer.Next()
				q.Variables = append(q.Variables, Variable{Name: tok.Value})
			} else {
				// Expression alias: (expr AS ?var)
				p.lexer.Next() // consume (
				depth := 1
				for depth > 0 {
					t := p.lexer.Next()
					if t.Type == TokenLPAREN {
						depth++
					} else if t.Type == TokenRPAREN {
						depth--
					} else if t.Type == TokenEOF {
						return p.error(t, "unexpected EOF in select expression")
					}
				}
			}
		}
	}

	if len(q.Variables) == 0 {
		return p.error(p.lexer.Peek(), "expected at least one variable or * in SELECT")
	}

	return nil
}

func (p *Parser) parseWhereClause() (*GroupGraphPattern, error) {
	// WHERE keyword is optional
	if p.lexer.Peek().Type == TokenWHERE {
		p.lexer.Next()
	}

	return p.parseGroupGraphPattern()
}

func (p *Parser) parseGroupGraphPattern() (*GroupGraphPattern, error) {
	if _, err := p.expect(TokenLBRACE); err != nil {
		return nil, err
	}

	ggp := &GroupGraphPattern{}

	for {
		tok := p.lexer.Peek()

		switch tok.Type {
		case TokenRBRACE:
			p.lexer.Next()
			return ggp, nil

		case TokenEOF:
			return nil, p.error(tok, "unexpected EOF, expected '}'")

		case TokenOPTIONAL:
			opt, err := p.parseOptional()
			if err != nil {
				return nil, err
			}
			ggp.Optionals = append(ggp.Optionals, opt)

		case TokenFILTER:
			expr, err := p.parseFilter()
			if err != nil {
				return nil, err
			}
			ggp.Filters = append(ggp.Filters, expr)

		case TokenBIND:
			bind, err := p.parseBind()
			if err != nil {
				return nil, err
			}
			ggp.Patterns = append(ggp.Patterns, bind)

		case TokenLBRACE:
			// Sub-group or start of UNION
			sub, err := p.parseGroupGraphPattern()
			if err != nil {
				return nil, err
			}
			// Check for UNION
			if p.lexer.Peek().Type == TokenUNION {
				unions := []*GroupGraphPattern{sub}
				for p.lexer.Peek().Type == TokenUNION {
					p.lexer.Next() // consume UNION
					u, err := p.parseGroupGraphPattern()
					if err != nil {
						return nil, err
					}
					unions = append(unions, u)
				}
				ggp.Unions = unions
			} else {
				// Just a sub-group; merge patterns in
				ggp.Patterns = append(ggp.Patterns, sub.Patterns...)
				ggp.Filters = append(ggp.Filters, sub.Filters...)
			}

		case TokenDOT:
			p.lexer.Next() // consume separator dot

		default:
			// Try to parse a triple pattern
			triples, err := p.parseTriplePattern()
			if err != nil {
				return nil, err
			}
			for _, t := range triples {
				ggp.Patterns = append(ggp.Patterns, t)
			}
		}
	}
}

func (p *Parser) parseTriplePattern() ([]TriplePattern, error) {
	subject, err := p.parseNode()
	if err != nil {
		return nil, err
	}

	var triples []TriplePattern

	// Parse predicate-object pairs, handling ; for same subject
	for {
		tok := p.lexer.Peek()
		if tok.Type == TokenDOT || tok.Type == TokenRBRACE || tok.Type == TokenFILTER ||
			tok.Type == TokenOPTIONAL || tok.Type == TokenUNION || tok.Type == TokenBIND ||
			tok.Type == TokenEOF {
			break
		}

		predicate, err := p.parseNode()
		if err != nil {
			return nil, err
		}

		// Parse object list, handling , for same predicate
		for {
			object, err := p.parseNode()
			if err != nil {
				return nil, err
			}

			triples = append(triples, TriplePattern{
				Subject:   subject,
				Predicate: predicate,
				Object:    object,
			})

			// Check for comma (more objects with same predicate)
			if p.lexer.Peek().Type == TokenCOMMA {
				p.lexer.Next()
				continue
			}
			break
		}

		// Check for semicolon (more predicate-object pairs for same subject)
		if p.lexer.Peek().Type == TokenSEMICOLON {
			p.lexer.Next()
			// Peek to see if there's actually another predicate or if ; is trailing
			next := p.lexer.Peek()
			if next.Type == TokenDOT || next.Type == TokenRBRACE || next.Type == TokenEOF {
				break
			}
			continue
		}
		break
	}

	// Consume trailing dot if present
	if p.lexer.Peek().Type == TokenDOT {
		p.lexer.Next()
	}

	return triples, nil
}

func (p *Parser) parseNode() (Node, error) {
	tok := p.lexer.Next()

	switch tok.Type {
	case TokenVAR:
		return Node{Type: NodeVariable, Value: tok.Value}, nil

	case TokenIRI:
		return Node{Type: NodeIRI, Value: tok.Value}, nil

	case TokenPNAME:
		// Expand prefixed name
		iri := p.expandPrefixedName(tok.Value)
		return Node{Type: NodeIRI, Value: iri}, nil

	case TokenA:
		return Node{Type: NodeIRI, Value: "http://www.w3.org/1999/02/22-rdf-syntax-ns#type"}, nil

	case TokenLITERAL:
		node := Node{Type: NodeLiteral, Value: tok.Value}
		// Check for language tag or datatype
		next := p.lexer.Peek()
		if next.Value == "^" {
			p.lexer.Next() // consume first ^
			if p.lexer.Peek().Value == "^" {
				p.lexer.Next() // consume second ^
				dtTok := p.lexer.Next()
				if dtTok.Type == TokenIRI {
					node.DataType = dtTok.Value
				} else if dtTok.Type == TokenPNAME {
					node.DataType = p.expandPrefixedName(dtTok.Value)
				}
			}
		}
		return node, nil

	case TokenINTEGER:
		return Node{
			Type:     NodeLiteral,
			Value:    tok.Value,
			DataType: "http://www.w3.org/2001/XMLSchema#integer",
		}, nil

	case TokenDECIMAL:
		return Node{
			Type:     NodeLiteral,
			Value:    tok.Value,
			DataType: "http://www.w3.org/2001/XMLSchema#decimal",
		}, nil

	case TokenBOOLEAN:
		return Node{
			Type:     NodeLiteral,
			Value:    strings.ToLower(tok.Value),
			DataType: "http://www.w3.org/2001/XMLSchema#boolean",
		}, nil

	default:
		return Node{}, p.error(tok, "expected variable, IRI, literal, or 'a'")
	}
}

func (p *Parser) expandPrefixedName(pname string) string {
	idx := strings.Index(pname, ":")
	if idx < 0 {
		return pname
	}
	prefix := pname[:idx]
	local := pname[idx+1:]
	if iri, ok := p.prefixes[prefix]; ok {
		return iri + local
	}
	return pname
}

func (p *Parser) parseFilter() (Expression, error) {
	p.lexer.Next() // consume FILTER

	// FILTER can be followed by a parenthesized expression or a constraint
	tok := p.lexer.Peek()
	if tok.Type == TokenLPAREN {
		p.lexer.Next() // consume (
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(TokenRPAREN); err != nil {
			return nil, err
		}
		return expr, nil
	}

	// NOT EXISTS or EXISTS
	if tok.Type == TokenNOT {
		p.lexer.Next()
		if _, err := p.expect(TokenEXISTS); err != nil {
			return nil, err
		}
		ggp, err := p.parseGroupGraphPattern()
		if err != nil {
			return nil, err
		}
		return ExistsExpr{Not: true, Pattern: ggp}, nil
	}
	if tok.Type == TokenEXISTS {
		p.lexer.Next()
		ggp, err := p.parseGroupGraphPattern()
		if err != nil {
			return nil, err
		}
		return ExistsExpr{Not: false, Pattern: ggp}, nil
	}

	return nil, p.error(tok, "expected '(' or EXISTS/NOT EXISTS after FILTER")
}

func (p *Parser) parseExpression() (Expression, error) {
	return p.parseOrExpr()
}

func (p *Parser) parseOrExpr() (Expression, error) {
	left, err := p.parseAndExpr()
	if err != nil {
		return nil, err
	}

	for p.lexer.Peek().Type == TokenOR {
		p.lexer.Next()
		right, err := p.parseAndExpr()
		if err != nil {
			return nil, err
		}
		left = LogicalExpr{Op: "||", Left: left, Right: right}
	}

	return left, nil
}

func (p *Parser) parseAndExpr() (Expression, error) {
	left, err := p.parseCompareExpr()
	if err != nil {
		return nil, err
	}

	for p.lexer.Peek().Type == TokenAND {
		p.lexer.Next()
		right, err := p.parseCompareExpr()
		if err != nil {
			return nil, err
		}
		left = LogicalExpr{Op: "&&", Left: left, Right: right}
	}

	return left, nil
}

func (p *Parser) parseCompareExpr() (Expression, error) {
	left, err := p.parsePrimaryExpr()
	if err != nil {
		return nil, err
	}

	tok := p.lexer.Peek()
	switch tok.Type {
	case TokenEQ, TokenNE, TokenLT, TokenGT, TokenLE, TokenGE:
		p.lexer.Next()
		right, err := p.parsePrimaryExpr()
		if err != nil {
			return nil, err
		}
		return CompareExpr{Op: tok.Value, Left: left, Right: right}, nil
	}

	return left, nil
}

func (p *Parser) parsePrimaryExpr() (Expression, error) {
	tok := p.lexer.Peek()

	switch tok.Type {
	case TokenVAR:
		p.lexer.Next()
		return VarExpr{Name: tok.Value}, nil

	case TokenLITERAL:
		p.lexer.Next()
		return LiteralExpr{Value: tok.Value}, nil

	case TokenINTEGER, TokenDECIMAL:
		p.lexer.Next()
		return LiteralExpr{Value: tok.Value}, nil

	case TokenBOOLEAN:
		p.lexer.Next()
		return LiteralExpr{Value: strings.ToLower(tok.Value)}, nil

	case TokenIRI:
		p.lexer.Next()
		return IRIExpr{Value: tok.Value}, nil

	case TokenPNAME:
		// Check if this is a builtin function call like COUNT(...), BOUND(...), etc.
		if isBuiltinFunction(tok) {
			return p.parseFunctionCall()
		}
		p.lexer.Next()
		return IRIExpr{Value: p.expandPrefixedName(tok.Value)}, nil

	case TokenBANG:
		p.lexer.Next()
		expr, err := p.parsePrimaryExpr()
		if err != nil {
			return nil, err
		}
		return LogicalExpr{Op: "!", Left: expr}, nil

	case TokenLPAREN:
		p.lexer.Next()
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(TokenRPAREN); err != nil {
			return nil, err
		}
		return expr, nil

	case TokenNOT:
		p.lexer.Next()
		if _, err := p.expect(TokenEXISTS); err != nil {
			return nil, err
		}
		ggp, err := p.parseGroupGraphPattern()
		if err != nil {
			return nil, err
		}
		return ExistsExpr{Not: true, Pattern: ggp}, nil

	case TokenEXISTS:
		p.lexer.Next()
		ggp, err := p.parseGroupGraphPattern()
		if err != nil {
			return nil, err
		}
		return ExistsExpr{Not: false, Pattern: ggp}, nil

	default:
		return nil, p.error(tok, "expected expression")
	}
}

func isBuiltinFunction(tok Token) bool {
	if tok.Type == TokenPNAME {
		upper := strings.ToUpper(tok.Value)
		switch upper {
		case "BOUND", "ISIRI", "ISURI", "ISBLANK", "ISLITERAL",
			"STR", "LANG", "DATATYPE", "REGEX", "STRLEN",
			"SUBSTR", "UCASE", "LCASE", "CONTAINS", "STRSTARTS",
			"STRENDS", "CONCAT", "COUNT", "SUM", "AVG", "MIN", "MAX",
			"COALESCE", "IF", "SAMTERM", "REPLACE":
			return true
		}
	}
	return false
}

func (p *Parser) parseFunctionCall() (Expression, error) {
	nameTok := p.lexer.Next()
	name := strings.ToUpper(nameTok.Value)

	if _, err := p.expect(TokenLPAREN); err != nil {
		return nil, err
	}

	var args []Expression
	if p.lexer.Peek().Type != TokenRPAREN {
		for {
			// Handle DISTINCT inside aggregate functions
			if p.lexer.Peek().Type == TokenDISTINCT {
				p.lexer.Next()
			}
			arg, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
			if p.lexer.Peek().Type != TokenCOMMA {
				break
			}
			p.lexer.Next()
		}
	}

	if _, err := p.expect(TokenRPAREN); err != nil {
		return nil, err
	}

	return FunctionExpr{Name: name, Args: args}, nil
}

func (p *Parser) parseOptional() (*GroupGraphPattern, error) {
	p.lexer.Next() // consume OPTIONAL
	return p.parseGroupGraphPattern()
}

func (p *Parser) parseBind() (BindPattern, error) {
	p.lexer.Next() // consume BIND
	if _, err := p.expect(TokenLPAREN); err != nil {
		return BindPattern{}, err
	}

	expr, err := p.parseExpression()
	if err != nil {
		return BindPattern{}, err
	}

	if _, err := p.expect(TokenAS); err != nil {
		return BindPattern{}, err
	}

	varTok, err := p.expect(TokenVAR)
	if err != nil {
		return BindPattern{}, err
	}

	if _, err := p.expect(TokenRPAREN); err != nil {
		return BindPattern{}, err
	}

	return BindPattern{
		Expr: expr,
		Var:  Variable{Name: varTok.Value},
	}, nil
}

func (p *Parser) parseSolutionModifiers(q *Query) error {
	// GROUP BY
	if p.lexer.Peek().Type == TokenGROUP {
		p.lexer.Next()
		if _, err := p.expect(TokenBY); err != nil {
			return err
		}
		for {
			tok := p.lexer.Peek()
			if tok.Type == TokenVAR {
				p.lexer.Next()
				q.GroupBy = append(q.GroupBy, VarExpr{Name: tok.Value})
			} else if tok.Type == TokenLPAREN {
				p.lexer.Next()
				expr, err := p.parseExpression()
				if err != nil {
					return err
				}
				q.GroupBy = append(q.GroupBy, expr)
				if _, err := p.expect(TokenRPAREN); err != nil {
					return err
				}
			} else {
				break
			}
		}
	}

	// HAVING
	if p.lexer.Peek().Type == TokenHAVING {
		p.lexer.Next()
		if _, err := p.expect(TokenLPAREN); err != nil {
			return err
		}
		expr, err := p.parseExpression()
		if err != nil {
			return err
		}
		q.Having = append(q.Having, expr)
		if _, err := p.expect(TokenRPAREN); err != nil {
			return err
		}
	}

	// ORDER BY
	if p.lexer.Peek().Type == TokenORDER {
		p.lexer.Next()
		if _, err := p.expect(TokenBY); err != nil {
			return err
		}
		orderBy, err := p.parseOrderBy()
		if err != nil {
			return err
		}
		q.OrderBy = orderBy
	}

	// LIMIT
	if p.lexer.Peek().Type == TokenLIMIT {
		p.lexer.Next()
		tok, err := p.expect(TokenINTEGER)
		if err != nil {
			return err
		}
		val, err := strconv.Atoi(tok.Value)
		if err != nil {
			return p.error(tok, "invalid LIMIT value")
		}
		q.Limit = val
	}

	// OFFSET
	if p.lexer.Peek().Type == TokenOFFSET {
		p.lexer.Next()
		tok, err := p.expect(TokenINTEGER)
		if err != nil {
			return err
		}
		val, err := strconv.Atoi(tok.Value)
		if err != nil {
			return p.error(tok, "invalid OFFSET value")
		}
		q.Offset = val
	}

	return nil
}

func (p *Parser) parseOrderBy() ([]OrderCondition, error) {
	var conditions []OrderCondition

	for {
		tok := p.lexer.Peek()

		if tok.Type == TokenASC || tok.Type == TokenDESC {
			ascending := tok.Type == TokenASC
			p.lexer.Next()
			if _, err := p.expect(TokenLPAREN); err != nil {
				return nil, err
			}
			expr, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(TokenRPAREN); err != nil {
				return nil, err
			}
			conditions = append(conditions, OrderCondition{Expr: expr, Ascending: ascending})
		} else if tok.Type == TokenVAR {
			p.lexer.Next()
			conditions = append(conditions, OrderCondition{
				Expr:      VarExpr{Name: tok.Value},
				Ascending: true,
			})
		} else if tok.Type == TokenLPAREN {
			p.lexer.Next()
			expr, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(TokenRPAREN); err != nil {
				return nil, err
			}
			conditions = append(conditions, OrderCondition{Expr: expr, Ascending: true})
		} else {
			break
		}
	}

	return conditions, nil
}
