// Package expr parses and evaluates the small condition language used in a
// transition's `when`, such as `outcome == 'failed' && failuresInARow >= 3`.
package expr

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Schema names the variables a condition may use and the type of each. The caller owns it, so the language
// knows nothing about what the variables mean.
type Schema map[string]Type

// Env holds the value of each variable at the moment a condition is evaluated.
type Env map[string]Value

type Expr struct {
	root condition
}

func (e Expr) Eval(env Env) bool {
	return e.root.holds(env)
}

type Type int

const (
	TextType Type = iota
	NumberType
)

func (t Type) String() string {
	if t == TextType {
		return "text"
	}
	return "number"
}

type Value struct {
	text   string
	number int
}

func Text(text string) Value { return Value{text: text} }

func Number(number int) Value { return Value{number: number} }

type operand struct {
	typ  Type
	read func(Env) Value
}

type condition interface {
	holds(Env) bool
}

type either struct{ left, right condition }
type both struct{ left, right condition }
type comparison struct {
	op          string
	left, right operand
}

func (c either) holds(env Env) bool { return c.left.holds(env) || c.right.holds(env) }
func (c both) holds(env Env) bool   { return c.left.holds(env) && c.right.holds(env) }

func (c comparison) holds(env Env) bool {
	left, right := c.left.read(env), c.right.read(env)
	var order int
	if c.left.typ == TextType {
		order = strings.Compare(left.text, right.text)
	} else {
		order = left.number - right.number
	}
	switch c.op {
	case "==":
		return order == 0
	case "!=":
		return order != 0
	case "<":
		return order < 0
	case "<=":
		return order <= 0
	case ">":
		return order > 0
	default:
		return order >= 0
	}
}

func Parse(src string, schema Schema) (Expr, error) {
	if strings.TrimSpace(src) == "" {
		return Expr{}, fmt.Errorf("empty condition")
	}
	tokens, err := tokenize(src)
	if err != nil {
		return Expr{}, err
	}
	p := &parser{tokens: tokens, schema: schema}
	root, err := p.parseEither()
	if err != nil {
		return Expr{}, err
	}
	if tok, ok := p.peek(); ok {
		return Expr{}, fmt.Errorf("unexpected %q", tok.text)
	}
	return Expr{root: root}, nil
}

type tokenKind int

const (
	nameToken tokenKind = iota
	textToken
	numberToken
	symbolToken
)

type token struct {
	kind tokenKind
	text string
}

var twoCharSymbols = []string{"==", "!=", "<=", ">=", "&&", "||"}

func tokenize(src string) ([]token, error) {
	var tokens []token
	runes := []rune(src)
	for i := 0; i < len(runes); {
		r := runes[i]
		switch {
		case unicode.IsSpace(r):
			i++
		case unicode.IsLetter(r) || r == '_':
			start := i
			for i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
				i++
			}
			tokens = append(tokens, token{nameToken, string(runes[start:i])})
		case unicode.IsDigit(r):
			start := i
			for i < len(runes) && unicode.IsDigit(runes[i]) {
				i++
			}
			tokens = append(tokens, token{numberToken, string(runes[start:i])})
		case r == '\'':
			end := i + 1
			for end < len(runes) && runes[end] != '\'' {
				end++
			}
			if end == len(runes) {
				return nil, fmt.Errorf("unterminated string starting at position %d", i+1)
			}
			tokens = append(tokens, token{textToken, string(runes[i+1 : end])})
			i = end + 1
		case twoRuneSymbol(runes, i) != "":
			tokens = append(tokens, token{symbolToken, twoRuneSymbol(runes, i)})
			i += 2
		case strings.ContainsRune("()<>", r):
			tokens = append(tokens, token{symbolToken, string(r)})
			i++
		default:
			return nil, fmt.Errorf("unexpected character %q at position %d", string(r), i+1)
		}
	}
	return tokens, nil
}

func twoRuneSymbol(runes []rune, i int) string {
	if i+1 >= len(runes) {
		return ""
	}
	pair := string(runes[i : i+2])
	for _, sym := range twoCharSymbols {
		if pair == sym {
			return sym
		}
	}
	return ""
}

type parser struct {
	tokens []token
	pos    int
	schema Schema
}

func (p *parser) peek() (token, bool) {
	if p.pos >= len(p.tokens) {
		return token{}, false
	}
	return p.tokens[p.pos], true
}

func (p *parser) next() (token, error) {
	tok, ok := p.peek()
	if !ok {
		return token{}, fmt.Errorf("unexpected end of condition")
	}
	p.pos++
	return tok, nil
}

func (p *parser) acceptSymbol(sym string) bool {
	if tok, ok := p.peek(); ok && tok.kind == symbolToken && tok.text == sym {
		p.pos++
		return true
	}
	return false
}

func (p *parser) parseEither() (condition, error) {
	left, err := p.parseBoth()
	if err != nil {
		return nil, err
	}
	for p.acceptSymbol("||") {
		right, err := p.parseBoth()
		if err != nil {
			return nil, err
		}
		left = either{left, right}
	}
	return left, nil
}

func (p *parser) parseBoth() (condition, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for p.acceptSymbol("&&") {
		right, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		left = both{left, right}
	}
	return left, nil
}

func (p *parser) parsePrimary() (condition, error) {
	if p.acceptSymbol("(") {
		inner, err := p.parseEither()
		if err != nil {
			return nil, err
		}
		if !p.acceptSymbol(")") {
			return nil, fmt.Errorf(`expected ")"`)
		}
		return inner, nil
	}
	return p.parseComparison()
}

func (p *parser) parseComparison() (condition, error) {
	left, err := p.parseOperand()
	if err != nil {
		return nil, err
	}
	opToken, err := p.next()
	if err != nil {
		return nil, err
	}
	if !isComparisonOperator(opToken) {
		return nil, fmt.Errorf("expected a comparison operator after the first value, got %q", opToken.text)
	}
	right, err := p.parseOperand()
	if err != nil {
		return nil, err
	}
	if left.typ != right.typ {
		return nil, fmt.Errorf("cannot compare %s with %s", left.typ, right.typ)
	}
	isEquality := opToken.text == "==" || opToken.text == "!="
	if left.typ == TextType && !isEquality {
		return nil, fmt.Errorf("%q needs numbers, not text", opToken.text)
	}
	return comparison{op: opToken.text, left: left, right: right}, nil
}

func isComparisonOperator(tok token) bool {
	if tok.kind != symbolToken {
		return false
	}
	switch tok.text {
	case "==", "!=", "<", "<=", ">", ">=":
		return true
	}
	return false
}

func (p *parser) parseOperand() (operand, error) {
	tok, err := p.next()
	if err != nil {
		return operand{}, err
	}
	switch tok.kind {
	case textToken:
		literal := Value{text: tok.text}
		return operand{TextType, func(Env) Value { return literal }}, nil
	case numberToken:
		n, err := strconv.Atoi(tok.text)
		if err != nil {
			return operand{}, fmt.Errorf("number %q is too large", tok.text)
		}
		literal := Value{number: n}
		return operand{NumberType, func(Env) Value { return literal }}, nil
	case nameToken:
		typ, ok := p.schema[tok.text]
		if !ok {
			return operand{}, fmt.Errorf("unknown name %q", tok.text)
		}
		name := tok.text
		return operand{typ, func(env Env) Value { return env[name] }}, nil
	default:
		return operand{}, fmt.Errorf("unexpected %q", tok.text)
	}
}
