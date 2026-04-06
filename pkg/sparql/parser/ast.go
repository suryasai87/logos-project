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

// QueryType represents the type of SPARQL query.
type QueryType int

const (
	SelectQuery QueryType = iota
	ConstructQuery
	AskQuery
	DescribeQuery
)

func (qt QueryType) String() string {
	switch qt {
	case SelectQuery:
		return "SELECT"
	case ConstructQuery:
		return "CONSTRUCT"
	case AskQuery:
		return "ASK"
	case DescribeQuery:
		return "DESCRIBE"
	default:
		return "UNKNOWN"
	}
}

// Query is the top-level AST node for a SPARQL query.
type Query struct {
	Type      QueryType
	Prefixes  []Prefix
	Variables []Variable
	Where     *GroupGraphPattern
	OrderBy   []OrderCondition
	Limit     int
	Offset    int
	GroupBy   []Expression
	Having    []Expression
}

// Prefix represents a PREFIX declaration.
type Prefix struct {
	Name string // prefix name without colon, e.g. "logos"
	IRI  string // full IRI without angle brackets
}

// Variable represents a projected variable or wildcard.
type Variable struct {
	Name       string // variable name without '?', e.g. "patient"
	IsWildcard bool   // true if '*'
}

// GroupGraphPattern represents a { ... } block.
type GroupGraphPattern struct {
	Patterns  []Pattern
	Filters   []Expression
	Optionals []*GroupGraphPattern
	Unions    []*GroupGraphPattern
}

// Pattern is the interface implemented by all pattern types.
type Pattern interface {
	patternNode()
}

// TriplePattern represents a subject-predicate-object triple.
type TriplePattern struct {
	Subject   Node
	Predicate Node
	Object    Node
}

func (TriplePattern) patternNode() {}

// BindPattern represents a BIND(expr AS ?var) pattern.
type BindPattern struct {
	Expr Expression
	Var  Variable
}

func (BindPattern) patternNode() {}

// ValuesPattern represents an inline VALUES block.
type ValuesPattern struct {
	Variables []Variable
	Rows      [][]Node
}

func (ValuesPattern) patternNode() {}

// NodeType represents the type of a node in a triple.
type NodeType int

const (
	NodeVariable  NodeType = iota
	NodeIRI
	NodeLiteral
	NodeBlankNode
)

func (nt NodeType) String() string {
	switch nt {
	case NodeVariable:
		return "Variable"
	case NodeIRI:
		return "IRI"
	case NodeLiteral:
		return "Literal"
	case NodeBlankNode:
		return "BlankNode"
	default:
		return "Unknown"
	}
}

// Node represents a single element in a triple pattern.
type Node struct {
	Type     NodeType
	Value    string
	DataType string
	Lang     string
}

// Expression is the interface for all filter/expression types.
type Expression interface {
	exprNode()
}

// CompareExpr represents a binary comparison (=, !=, <, >, <=, >=).
type CompareExpr struct {
	Op    string
	Left  Expression
	Right Expression
}

func (CompareExpr) exprNode() {}

// LogicalExpr represents a logical combination (&&, ||, !).
type LogicalExpr struct {
	Op    string
	Left  Expression
	Right Expression // nil for unary NOT
}

func (LogicalExpr) exprNode() {}

// FunctionExpr represents a function call like BOUND(?x), STR(?x), etc.
type FunctionExpr struct {
	Name string
	Args []Expression
}

func (FunctionExpr) exprNode() {}

// ExistsExpr represents EXISTS { ... } or NOT EXISTS { ... }.
type ExistsExpr struct {
	Not     bool
	Pattern *GroupGraphPattern
}

func (ExistsExpr) exprNode() {}

// VarExpr represents a variable reference inside an expression.
type VarExpr struct {
	Name string
}

func (VarExpr) exprNode() {}

// LiteralExpr represents a literal value inside an expression.
type LiteralExpr struct {
	Value    string
	DataType string
	Lang     string
}

func (LiteralExpr) exprNode() {}

// IRIExpr represents an IRI reference inside an expression.
type IRIExpr struct {
	Value string
}

func (IRIExpr) exprNode() {}

// OrderCondition specifies a single ORDER BY clause element.
type OrderCondition struct {
	Expr      Expression
	Ascending bool
}
