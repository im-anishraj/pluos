// Package lang parses and checks PLUOS modules. Both the evaluator and the native
// backend consume this checked tree, including resolved calls and record types.
package lang

import (
	"encoding/json"
	"github.com/im-anishraj/pluos/internal/rt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Pos = rt.Pos
type Field = rt.Field
type token struct {
	Pos
	kind, raw string
}

var pattern = regexp.MustCompile(`^(?:[ \r\t]+|\n|//[^\n]*|"(?:[^"\\\n]|\\[^\n])*"|[0-9]+(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?|[a-zA-Z_][a-zA-Z0-9_]*|->|=>|\|>|==|!=|<=|>=|[+\-*/%<>=(){}\[\],.:;?])`)

const keywords = " use fn record extern uses test if else for in while match return let var true false unit and or not "

func Reserved(name string) bool { return strings.Contains(keywords, " "+name+" ") || builtin(name) }

func lex(file, code string, comments bool) []token {
	pos := Pos{File: file, Line: 1, Column: 1}
	if !utf8.ValidString(code) {
		pos.Fail("E101", "input must be UTF-8")
	}
	var tokens []token
	for len(code) > 0 {
		raw := pattern.FindString(code)
		if raw == "" {
			pos.Fail("E101", "unexpected character or unterminated string")
		}
		code = code[len(raw):]
		kind := raw
		switch {
		case raw == "\n":
			pos.Line++
			pos.Column = 1
			continue
		case strings.ContainsRune(" \t\r", rune(raw[0])):
			pos.Column += len(raw)
			continue
		case strings.HasPrefix(raw, "//"):
			if !comments {
				pos.Column += utf8.RuneCountInString(raw)
				continue
			}
			kind = "comment"
		case raw[0] == '"':
			if !json.Valid([]byte(raw)) || !rt.Scalars(raw) {
				pos.Fail("E102", "invalid string literal or escape")
			}
			kind = "string"
		case raw[0] >= '0' && raw[0] <= '9':
			kind = "number"
		case raw[0] == '_' || unicode.IsLetter(rune(raw[0])):
			if !strings.Contains(keywords, " "+raw+" ") {
				kind = "id"
			}
		}
		tokens = append(tokens, token{pos, kind, raw})
		pos.Column += utf8.RuneCountInString(raw)
	}
	return append(tokens, token{pos, "end", "<end of file>"})
}

type Expr struct {
	Pos
	Kind, Name, Type, Target string
	Value                    any
	Args                     []*Expr
	Labels                   []string
}
type Block []*Stmt
type Stmt struct {
	Pos
	Kind, Name, Other, Type string
	Value                   *Expr
	Body, Else              Block
}
type Decl struct {
	Pos
	Kind, Name, Type, Module string
	Effects                  map[string]bool
	Fields                   []Field
	Body                     Block
}
type parser struct {
	tokens []token
	depth  int
	module string
}

func (p *parser) tok() token       { return p.tokens[0] }
func (p *parser) is(k string) bool { return p.tok().kind == k }
func (p *parser) take(k string) bool {
	if !p.is(k) {
		return false
	}
	p.tokens = p.tokens[1:]
	return true
}
func (p *parser) need(k string) token {
	t := p.tok()
	if !p.take(k) {
		t.Fail("E103", "expected %s, found %q", k, t.raw)
	}
	return t
}
func (p *parser) enter() {
	p.depth++
	if p.depth > 256 {
		p.tok().Fail("E114", "source nesting too deep")
	}
}
func (p *parser) leave()       { p.depth-- }
func (p *parser) name() string { return p.need("id").raw }
func (p *parser) str() string {
	var s string
	_ = json.Unmarshal([]byte(p.need("string").raw), &s)
	return s
}
func (p *parser) typ() string {
	p.enter()
	defer p.leave()
	n := p.name()
	if p.take(".") {
		n += "." + p.name()
	}
	if p.take("[") {
		n += "[" + p.typ() + "]"
		p.need("]")
	}
	return n
}
func (p *parser) fields(end string) []Field {
	var fields []Field
	seen := map[string]bool{}
	for !p.is(end) {
		t := p.need("id")
		if seen[t.raw] {
			t.Fail("E104", "duplicate name %q", t.raw)
		}
		seen[t.raw] = true
		p.need(":")
		fields = append(fields, Field{Name: t.raw, Type: p.typ()})
		if !p.take(",") {
			break
		}
	}
	p.need(end)
	return fields
}
func Parse(file, source, module string) (decls []*Decl, err error) {
	defer rt.Catch(&err)
	p := parser{tokens: lex(file, source, false), module: module}
	for !p.is("end") {
		d := &Decl{Pos: p.tok().Pos, Module: module, Kind: "fn", Type: "Unit", Effects: map[string]bool{}}
		switch {
		case p.take("use"):
			d.Kind = "use"
			d.Name = p.str()
		case p.take("record"):
			d.Kind = "record"
			d.Name = p.name()
			p.need("{")
			d.Fields = p.fields("}")
		case p.take("test"):
			d.Kind = "test"
			d.Name = p.str()
			if strings.TrimSpace(d.Name) == "" || strings.IndexFunc(d.Name, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
				d.Fail("E105", "expected printable test name")
			}
			d.Body = p.block()
		default:
			foreign := p.take("extern")
			p.need("fn")
			d.Name = p.name()
			p.need("(")
			d.Fields = p.fields(")")
			if p.take("->") {
				d.Type = p.typ()
			}
			if foreign {
				p.need("=")
				p.str()
				d.Kind = "extern"
				break
			}
			if p.take("uses") {
				for {
					t := p.need("id")
					if d.Effects[t.raw] || (t.raw != "io" && t.raw != "python") {
						t.Fail("E106", "unknown or repeated effect %q", t.raw)
					}
					d.Effects[t.raw] = true
					if !p.take(",") {
						break
					}
				}
			}
			d.Body = p.block()
		}
		decls = append(decls, d)
		p.take(";")
	}
	return decls, nil
}
func (p *parser) block() Block {
	p.enter()
	defer p.leave()
	p.need("{")
	var b Block
	for !p.take("}") {
		b = append(b, p.stmt())
		p.take(";")
	}
	return b
}
func (p *parser) stmt() *Stmt {
	p.enter()
	defer p.leave()
	t := p.tok()
	s := &Stmt{Pos: t.Pos, Kind: t.kind}
	switch {
	case p.take("let") || p.take("var"):
		s.Name = p.name()
		if p.take(":") {
			s.Type = p.typ()
		}
		p.need("=")
		s.Value = p.expr(1)
	case p.take("return"):
		s.Value = p.expr(1)
	case p.take("if"):
		s.Value = p.expr(1)
		s.Body = p.block()
		if p.take("else") {
			if p.is("if") {
				s.Else = Block{p.stmt()}
			} else {
				s.Else = p.block()
			}
		}
	case p.take("while"):
		s.Value = p.expr(1)
		s.Body = p.block()
	case p.take("for"):
		s.Name = p.name()
		p.need("in")
		s.Value = p.expr(1)
		s.Body = p.block()
	case p.take("match"):
		s.Value = p.expr(1)
		p.need("{")
		for !p.take("}") {
			tag := p.need("id")
			p.need("(")
			n := p.name()
			p.need(")")
			p.need("=>")
			if tag.raw == "ok" && s.Name == "" {
				s.Name = n
				s.Body = p.block()
			} else if tag.raw == "err" && s.Other == "" {
				s.Other = n
				s.Else = p.block()
			} else {
				tag.Fail("E107", "expected one ok arm and one err arm")
			}
			p.take(",")
		}
		if s.Name == "" || s.Other == "" {
			t.Fail("E107", "a match must handle both ok and err")
		}
	case p.is("id") && p.tokens[1].kind == "=":
		s.Kind = "assign"
		s.Name = p.name()
		p.need("=")
		s.Value = p.expr(1)
	default:
		s.Kind = "discard"
		s.Value = p.expr(1)
	}
	return s
}

var precedence = map[string]int{"|>": 1, "or": 2, "and": 3, "==": 4, "!=": 4, "<": 5, "<=": 5, ">": 5, ">=": 5, "+": 6, "-": 6, "*": 7, "/": 7, "%": 7}

func (p *parser) expr(minimum int) *Expr {
	p.enter()
	defer p.leave()
	left := p.atom()
	for i := 0; ; i++ {
		t := p.tok()
		if i > 512 {
			t.Fail("E114", "expression too long")
		}
		switch {
		case p.take("."):
			left = &Expr{Pos: t.Pos, Kind: "field", Name: p.name(), Args: []*Expr{left}}
		case p.take("?"):
			left = &Expr{Pos: t.Pos, Kind: "unary", Name: "?", Args: []*Expr{left}}
		case precedence[t.kind] >= minimum:
			p.take(t.kind)
			if t.kind == "|>" {
				left = p.call(p.need("id"), left)
			} else {
				left = &Expr{Pos: t.Pos, Kind: "binary", Name: t.kind, Args: []*Expr{left, p.expr(precedence[t.kind] + 1)}}
			}
		default:
			return left
		}
	}
}
func (p *parser) atom() *Expr {
	t := p.tok()
	e := &Expr{Pos: t.Pos, Kind: "literal"}
	switch {
	case p.take("("):
		x := p.expr(1)
		p.need(")")
		return x
	case p.take("-") || p.take("not"):
		if t.kind == "-" && p.is("number") && strings.TrimLeft(p.tok().raw, "0") == "9223372036854775808" {
			p.take("number")
			e.Type = "Int"
			e.Value = int64(math.MinInt64)
			break
		}
		e.Kind = "unary"
		e.Name = t.kind
		e.Args = []*Expr{p.expr(8)}
	case p.take("["):
		e.Kind = "list"
		if p.take("]") {
			break
		}
		e.Args = []*Expr{p.expr(1)}
		if p.take("for") {
			e.Kind = "comprehension"
			e.Name = p.name()
			p.need("in")
			e.Args = append(e.Args, p.expr(1))
			if p.take("if") {
				e.Args = append(e.Args, p.expr(1))
			}
		} else {
			for p.take(",") && !p.is("]") {
				e.Args = append(e.Args, p.expr(1))
			}
		}
		p.need("]")
	case p.is("string"):
		e.Type = "Str"
		e.Value = p.str()
	case p.take("number"):
		var err error
		if strings.ContainsAny(t.raw, ".eE") {
			e.Type = "Float"
			e.Value, err = strconv.ParseFloat(t.raw, 64)
		} else {
			e.Type = "Int"
			e.Value, err = strconv.ParseInt(t.raw, 10, 64)
		}
		if err != nil {
			t.Fail("E108", "%s literal out of range", e.Type)
		}
	case p.take("true") || p.take("false"):
		e.Type = "Bool"
		e.Value = t.kind == "true"
	case p.take("unit"):
		e.Type = "Unit"
	case p.take("id"):
		if p.is("(") || t.raw == "decode" && p.is("[") || len(p.tokens) > 2 && p.is(".") && p.tokens[2].kind == "(" {
			return p.call(t, nil)
		}
		e.Kind = "name"
		e.Name = t.raw
	default:
		t.Fail("E109", "expected an expression, found %q", t.raw)
	}
	return e
}
func (p *parser) call(t token, piped *Expr) *Expr {
	e := &Expr{Pos: t.Pos, Kind: "call", Name: t.raw}
	if p.take(".") {
		e.Name += "." + p.name()
	}
	if e.Name == "decode" {
		p.need("[")
		e.Target = p.typ()
		p.need("]")
	}
	if piped != nil {
		e.Args = append(e.Args, piped)
	}
	p.need("(")
	seen := map[string]bool{}
	for !p.is(")") {
		if p.is("id") && p.tokens[1].kind == ":" {
			label := p.need("id")
			if seen[label.raw] {
				label.Fail("E104", "duplicate argument %q", label.raw)
			}
			seen[label.raw] = true
			e.Labels = append(e.Labels, label.raw)
			p.need(":")
		}
		e.Args = append(e.Args, p.expr(1))
		if !p.take(",") {
			break
		}
	}
	p.need(")")
	if len(e.Labels) > 0 && len(e.Labels) != len(e.Args) {
		t.Fail("E110", "cannot mix named and positional arguments")
	}
	return e
}
