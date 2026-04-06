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
	"strings"
	"unicode"
	"unicode/utf8"
)

// TokenType represents the type of a lexer token.
type TokenType int

const (
	// Keywords
	TokenSELECT TokenType = iota
	TokenWHERE
	TokenFILTER
	TokenOPTIONAL
	TokenUNION
	TokenORDER
	TokenBY
	TokenLIMIT
	TokenOFFSET
	TokenGROUP
	TokenHAVING
	TokenASK
	TokenCONSTRUCT
	TokenDESCRIBE
	TokenPREFIX
	TokenBASE
	TokenBIND
	TokenAS
	TokenVALUES
	TokenEXISTS
	TokenNOT
	TokenAND
	TokenOR
	TokenASC
	TokenDESC
	TokenDISTINCT
	TokenREDUCED

	// Delimiters
	TokenLPAREN
	TokenRPAREN
	TokenLBRACE
	TokenRBRACE
	TokenDOT
	TokenSEMICOLON
	TokenCOMMA

	// Values
	TokenVAR
	TokenIRI
	TokenPNAME
	TokenLITERAL
	TokenINTEGER
	TokenDECIMAL
	TokenBOOLEAN

	// Operators
	TokenA
	TokenSTAR
	TokenPLUS
	TokenCARET
	TokenSLASH
	TokenPIPE
	TokenLT
	TokenGT
	TokenLE
	TokenGE
	TokenEQ
	TokenNE
	TokenBANG

	TokenEOF
	TokenERROR
)

var tokenNames = map[TokenType]string{
	TokenSELECT: "SELECT", TokenWHERE: "WHERE", TokenFILTER: "FILTER",
	TokenOPTIONAL: "OPTIONAL", TokenUNION: "UNION", TokenORDER: "ORDER",
	TokenBY: "BY", TokenLIMIT: "LIMIT", TokenOFFSET: "OFFSET",
	TokenGROUP: "GROUP", TokenHAVING: "HAVING", TokenASK: "ASK",
	TokenCONSTRUCT: "CONSTRUCT", TokenDESCRIBE: "DESCRIBE",
	TokenPREFIX: "PREFIX", TokenBASE: "BASE", TokenBIND: "BIND",
	TokenAS: "AS", TokenVALUES: "VALUES", TokenEXISTS: "EXISTS",
	TokenNOT: "NOT", TokenAND: "AND", TokenOR: "OR",
	TokenASC: "ASC", TokenDESC: "DESC",
	TokenDISTINCT: "DISTINCT", TokenREDUCED: "REDUCED",
	TokenLPAREN: "(", TokenRPAREN: ")", TokenLBRACE: "{", TokenRBRACE: "}",
	TokenDOT: ".", TokenSEMICOLON: ";", TokenCOMMA: ",",
	TokenVAR: "VAR", TokenIRI: "IRI", TokenPNAME: "PNAME",
	TokenLITERAL: "LITERAL", TokenINTEGER: "INTEGER",
	TokenDECIMAL: "DECIMAL", TokenBOOLEAN: "BOOLEAN",
	TokenA: "a", TokenSTAR: "*", TokenPLUS: "+", TokenCARET: "^",
	TokenSLASH: "/", TokenPIPE: "|", TokenLT: "<", TokenGT: ">",
	TokenLE: "<=", TokenGE: ">=", TokenEQ: "=", TokenNE: "!=",
	TokenBANG: "!", TokenEOF: "EOF", TokenERROR: "ERROR",
}

func (t TokenType) String() string {
	if s, ok := tokenNames[t]; ok {
		return s
	}
	return fmt.Sprintf("Token(%d)", int(t))
}

// Token represents a single lexed token.
type Token struct {
	Type  TokenType
	Value string
	Line  int
	Col   int
}

func (t Token) String() string {
	return fmt.Sprintf("%s(%q) at %d:%d", t.Type, t.Value, t.Line, t.Col)
}

// keywords maps uppercase keyword strings to their token types.
var keywords = map[string]TokenType{
	"SELECT":    TokenSELECT,
	"WHERE":     TokenWHERE,
	"FILTER":    TokenFILTER,
	"OPTIONAL":  TokenOPTIONAL,
	"UNION":     TokenUNION,
	"ORDER":     TokenORDER,
	"BY":        TokenBY,
	"LIMIT":     TokenLIMIT,
	"OFFSET":    TokenOFFSET,
	"GROUP":     TokenGROUP,
	"HAVING":    TokenHAVING,
	"ASK":       TokenASK,
	"CONSTRUCT": TokenCONSTRUCT,
	"DESCRIBE":  TokenDESCRIBE,
	"PREFIX":    TokenPREFIX,
	"BASE":      TokenBASE,
	"BIND":      TokenBIND,
	"AS":        TokenAS,
	"VALUES":    TokenVALUES,
	"EXISTS":    TokenEXISTS,
	"NOT":       TokenNOT,
	"ASC":       TokenASC,
	"DESC":      TokenDESC,
	"DISTINCT":  TokenDISTINCT,
	"REDUCED":   TokenREDUCED,
	"TRUE":      TokenBOOLEAN,
	"FALSE":     TokenBOOLEAN,
}

// Lexer tokenizes a SPARQL input string.
type Lexer struct {
	input  string
	pos    int
	line   int
	col    int
	peeked *Token
}

// NewLexer creates a new Lexer for the given input.
func NewLexer(input string) *Lexer {
	return &Lexer{input: input, line: 1, col: 1}
}

// Peek returns the next token without consuming it.
func (l *Lexer) Peek() Token {
	if l.peeked != nil {
		return *l.peeked
	}
	tok := l.Next()
	l.peeked = &tok
	return tok
}

// Next returns the next token and advances the lexer.
func (l *Lexer) Next() Token {
	if l.peeked != nil {
		tok := *l.peeked
		l.peeked = nil
		return tok
	}
	return l.scan()
}

func (l *Lexer) scan() Token {
	l.skipWhitespaceAndComments()

	if l.pos >= len(l.input) {
		return Token{Type: TokenEOF, Line: l.line, Col: l.col}
	}

	startLine, startCol := l.line, l.col
	ch := l.input[l.pos]

	switch {
	case ch == '(':
		l.advance()
		return Token{Type: TokenLPAREN, Value: "(", Line: startLine, Col: startCol}
	case ch == ')':
		l.advance()
		return Token{Type: TokenRPAREN, Value: ")", Line: startLine, Col: startCol}
	case ch == '{':
		l.advance()
		return Token{Type: TokenLBRACE, Value: "{", Line: startLine, Col: startCol}
	case ch == '}':
		l.advance()
		return Token{Type: TokenRBRACE, Value: "}", Line: startLine, Col: startCol}
	case ch == '.':
		if l.pos+1 < len(l.input) && isDigit(rune(l.input[l.pos+1])) {
			return l.scanNumber(startLine, startCol)
		}
		l.advance()
		return Token{Type: TokenDOT, Value: ".", Line: startLine, Col: startCol}
	case ch == ';':
		l.advance()
		return Token{Type: TokenSEMICOLON, Value: ";", Line: startLine, Col: startCol}
	case ch == ',':
		l.advance()
		return Token{Type: TokenCOMMA, Value: ",", Line: startLine, Col: startCol}
	case ch == '*':
		l.advance()
		return Token{Type: TokenSTAR, Value: "*", Line: startLine, Col: startCol}
	case ch == '+':
		l.advance()
		return Token{Type: TokenPLUS, Value: "+", Line: startLine, Col: startCol}
	case ch == '^':
		l.advance()
		return Token{Type: TokenCARET, Value: "^", Line: startLine, Col: startCol}
	case ch == '/':
		l.advance()
		return Token{Type: TokenSLASH, Value: "/", Line: startLine, Col: startCol}
	case ch == '|':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '|' {
			l.advance()
			l.advance()
			return Token{Type: TokenOR, Value: "||", Line: startLine, Col: startCol}
		}
		l.advance()
		return Token{Type: TokenPIPE, Value: "|", Line: startLine, Col: startCol}
	case ch == '&':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '&' {
			l.advance()
			l.advance()
			return Token{Type: TokenAND, Value: "&&", Line: startLine, Col: startCol}
		}
		l.advance()
		return Token{Type: TokenERROR, Value: "unexpected '&'", Line: startLine, Col: startCol}
	case ch == '=':
		l.advance()
		return Token{Type: TokenEQ, Value: "=", Line: startLine, Col: startCol}
	case ch == '!':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '=' {
			l.advance()
			l.advance()
			return Token{Type: TokenNE, Value: "!=", Line: startLine, Col: startCol}
		}
		l.advance()
		return Token{Type: TokenBANG, Value: "!", Line: startLine, Col: startCol}
	case ch == '<':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '=' {
			l.advance()
			l.advance()
			return Token{Type: TokenLE, Value: "<=", Line: startLine, Col: startCol}
		}
		if l.looksLikeIRI() {
			return l.scanIRI(startLine, startCol)
		}
		l.advance()
		return Token{Type: TokenLT, Value: "<", Line: startLine, Col: startCol}
	case ch == '>':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '=' {
			l.advance()
			l.advance()
			return Token{Type: TokenGE, Value: ">=", Line: startLine, Col: startCol}
		}
		l.advance()
		return Token{Type: TokenGT, Value: ">", Line: startLine, Col: startCol}
	case ch == '?' || ch == '$':
		return l.scanVariable(startLine, startCol)
	case ch == '"' || ch == '\'':
		return l.scanLiteral(startLine, startCol)
	case isDigit(rune(ch)):
		return l.scanNumber(startLine, startCol)
	case ch == '_' && l.pos+1 < len(l.input) && l.input[l.pos+1] == ':':
		return l.scanBlankNode(startLine, startCol)
	default:
		if isNameStartChar(rune(ch)) {
			return l.scanNameOrKeyword(startLine, startCol)
		}
		l.advance()
		return Token{Type: TokenERROR, Value: fmt.Sprintf("unexpected character %q", ch), Line: startLine, Col: startCol}
	}
}

func (l *Lexer) advance() {
	if l.pos < len(l.input) {
		if l.input[l.pos] == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.pos++
	}
}

func (l *Lexer) skipWhitespaceAndComments() {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			l.advance()
		} else if ch == '#' {
			for l.pos < len(l.input) && l.input[l.pos] != '\n' {
				l.advance()
			}
		} else {
			break
		}
	}
}

func (l *Lexer) looksLikeIRI() bool {
	if l.pos+1 >= len(l.input) {
		return false
	}
	next := l.input[l.pos+1]
	return next != ' ' && next != '\t' && next != '\n' && next != '=' && next != '>'
}

func (l *Lexer) scanIRI(startLine, startCol int) Token {
	l.advance() // skip '<'
	start := l.pos
	for l.pos < len(l.input) && l.input[l.pos] != '>' {
		if l.input[l.pos] == '\n' {
			return Token{Type: TokenERROR, Value: "unterminated IRI", Line: startLine, Col: startCol}
		}
		l.advance()
	}
	if l.pos >= len(l.input) {
		return Token{Type: TokenERROR, Value: "unterminated IRI", Line: startLine, Col: startCol}
	}
	value := l.input[start:l.pos]
	l.advance() // skip '>'
	return Token{Type: TokenIRI, Value: value, Line: startLine, Col: startCol}
}

func (l *Lexer) scanVariable(startLine, startCol int) Token {
	l.advance() // skip '?' or '$'
	start := l.pos
	for l.pos < len(l.input) && isNameChar(rune(l.input[l.pos])) {
		l.advance()
	}
	if l.pos == start {
		return Token{Type: TokenERROR, Value: "empty variable name", Line: startLine, Col: startCol}
	}
	return Token{Type: TokenVAR, Value: l.input[start:l.pos], Line: startLine, Col: startCol}
}

func (l *Lexer) scanLiteral(startLine, startCol int) Token {
	quote := l.input[l.pos]
	l.advance()

	var buf strings.Builder
	for l.pos < len(l.input) && l.input[l.pos] != quote {
		if l.input[l.pos] == '\\' {
			l.advance()
			if l.pos >= len(l.input) {
				return Token{Type: TokenERROR, Value: "unterminated string escape", Line: startLine, Col: startCol}
			}
			switch l.input[l.pos] {
			case 'n':
				buf.WriteByte('\n')
			case 't':
				buf.WriteByte('\t')
			case '\\':
				buf.WriteByte('\\')
			case '"':
				buf.WriteByte('"')
			case '\'':
				buf.WriteByte('\'')
			default:
				buf.WriteByte('\\')
				buf.WriteByte(l.input[l.pos])
			}
		} else {
			buf.WriteByte(l.input[l.pos])
		}
		l.advance()
	}
	if l.pos >= len(l.input) {
		return Token{Type: TokenERROR, Value: "unterminated string literal", Line: startLine, Col: startCol}
	}
	l.advance() // skip closing quote
	return Token{Type: TokenLITERAL, Value: buf.String(), Line: startLine, Col: startCol}
}

func (l *Lexer) scanNumber(startLine, startCol int) Token {
	start := l.pos
	isDecimal := false

	if l.pos < len(l.input) && l.input[l.pos] == '.' {
		isDecimal = true
		l.advance()
	}
	for l.pos < len(l.input) && isDigit(rune(l.input[l.pos])) {
		l.advance()
	}
	if !isDecimal && l.pos < len(l.input) && l.input[l.pos] == '.' {
		if l.pos+1 < len(l.input) && isDigit(rune(l.input[l.pos+1])) {
			isDecimal = true
			l.advance()
			for l.pos < len(l.input) && isDigit(rune(l.input[l.pos])) {
				l.advance()
			}
		}
	}

	value := l.input[start:l.pos]
	if isDecimal {
		return Token{Type: TokenDECIMAL, Value: value, Line: startLine, Col: startCol}
	}
	return Token{Type: TokenINTEGER, Value: value, Line: startLine, Col: startCol}
}

func (l *Lexer) scanBlankNode(startLine, startCol int) Token {
	l.advance() // skip '_'
	l.advance() // skip ':'
	start := l.pos
	for l.pos < len(l.input) && isNameChar(rune(l.input[l.pos])) {
		l.advance()
	}
	return Token{Type: TokenVAR, Value: "_:" + l.input[start:l.pos], Line: startLine, Col: startCol}
}

func (l *Lexer) scanNameOrKeyword(startLine, startCol int) Token {
	start := l.pos
	for l.pos < len(l.input) && isNameChar(rune(l.input[l.pos])) {
		l.advance()
	}
	word := l.input[start:l.pos]

	// 'a' is the rdf:type shorthand
	if word == "a" {
		return Token{Type: TokenA, Value: "a", Line: startLine, Col: startCol}
	}

	// Check for prefixed name (name:local)
	if l.pos < len(l.input) && l.input[l.pos] == ':' {
		l.advance() // skip ':'
		localStart := l.pos
		for l.pos < len(l.input) && isNameChar(rune(l.input[l.pos])) {
			l.advance()
		}
		local := l.input[localStart:l.pos]
		return Token{Type: TokenPNAME, Value: word + ":" + local, Line: startLine, Col: startCol}
	}

	// Check keywords (case-insensitive)
	upper := strings.ToUpper(word)
	if tokType, ok := keywords[upper]; ok {
		return Token{Type: tokType, Value: word, Line: startLine, Col: startCol}
	}

	return Token{Type: TokenPNAME, Value: word, Line: startLine, Col: startCol}
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isNameStartChar(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_' || r > 127
}

func isNameChar(r rune) bool {
	if r < utf8.RuneSelf {
		return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '_' || r == '-'
	}
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
