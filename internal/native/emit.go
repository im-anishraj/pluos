// Package native lowers checked PLUOS directly to functions, expressions
// and control flow. No lexer, AST, interpreter or compiler ships in the app.
package native

import (
	"fmt"
	"go/format"
	"sort"
	"strconv"
	"strings"

	"github.com/im-anishraj/pluos/internal/lang"
	"github.com/im-anishraj/pluos/internal/rt"
)

type emitter struct {
	strings.Builder
	names map[string]string
}

func pos(p rt.Pos) string {
	return fmt.Sprintf("rt.Pos{File:%q,Line:%d,Column:%d}", p.File, p.Line, p.Column)
}
func (g *emitter) expr(e *lang.Expr) string {
	a, n, p := e.Args, e.Name, pos(e.Pos)
	q := strconv.Quote
	switch e.Kind {
	case "literal":
		switch v := e.Value.(type) {
		case nil:
			return "any(nil)"
		case string:
			return "any(" + q(v) + ")"
		case bool:
			return fmt.Sprintf("any(%t)", v)
		case float64:
			return "any(float64(" + strconv.FormatFloat(v, 'g', -1, 64) + "))"
		default:
			return fmt.Sprintf("any(int64(%d))", v)
		}
	case "name":
		return "v_" + n
	case "unary":
		return "rt.Unary(" + p + "," + q(n) + "," + g.expr(a[0]) + ")"
	case "binary":
		left, right := g.expr(a[0]), g.expr(a[1])
		if n == "and" || n == "or" {
			op := "&&"
			if n == "or" {
				op = "||"
			}
			return "any(" + left + ".(bool) " + op + " " + right + ".(bool))"
		}
		return "rt.Binary(" + p + "," + q(n) + "," + left + "," + right + ")"
	case "field":
		return g.expr(a[0]) + ".(rt.Record).Values[" + q(n) + "]"
	case "comprehension":
		cond := "true"
		if len(a) == 3 {
			cond = g.expr(a[2]) + ".(bool)"
		}
		return fmt.Sprintf("func() any {xs:=rt.List{};for _,v_%s:=range %s.(rt.List){ctx.Step(%s);_=v_%s;if %s {xs=append(xs,%s)}};return xs}()", n, g.expr(a[1]), p, n, cond, g.expr(a[0]))
	}
	args := ""
	for _, arg := range a {
		args += "," + g.expr(arg)
	}
	switch e.Kind {
	case "list":
		return "any(rt.List{" + strings.TrimPrefix(args, ",") + "})"
	case "record":
		return fmt.Sprintf("any(rt.Make(%#v%s))", e.Labels, args)
	case "function":
		return g.names[n] + "(ctx" + args + ")"
	case "call":
		return "ctx.Call(" + p + "," + q(n) + "," + q(e.Target) + args + ")"
	}
	panic("unhandled checked node")
}
func (g *emitter) line(pattern string, args ...any) { fmt.Fprintf(&g.Builder, pattern+"\n", args...) }
func (g *emitter) block(b lang.Block) {
	for _, s := range b {
		p, v, n := pos(s.Pos), g.expr(s.Value), s.Name
		g.line("ctx.Step(%s)", p)
		switch s.Kind {
		case "let", "var":
			g.line("v_%s:=%s; _=v_%s", n, v, n)
		case "assign":
			g.line("v_%s=%s", n, v)
		case "discard":
			g.line("_=%s", v)
		case "return":
			g.line("return %s", v)
		case "if":
			g.line("if %s.(bool){", v)
			g.block(s.Body)
			g.line("}else{")
			g.block(s.Else)
			g.line("}")
		case "while":
			g.line("for %s.(bool){ctx.Step(%s)", v, p)
			g.block(s.Body)
			g.line("}")
		case "for":
			g.line("for _,v_%s:=range %s.(rt.List){ctx.Step(%s);_=v_%s", n, v, p, n)
			g.block(s.Body)
			g.line("}")
		case "match":
			g.line("if m:=%s.(rt.Result);m.OK{v_%s:=m.Value;_=v_%s", v, n, n)
			g.block(s.Body)
			g.line("}else{v_%s:=m.Value;_=v_%s", s.Other, s.Other)
			g.block(s.Else)
			g.line("}")
		}
	}
}

func Source(p *lang.Program) ([]byte, error) {
	if p.Functions["main"] == nil {
		return nil, fmt.Errorf("E205 missing fn main()")
	}
	g := emitter{names: map[string]string{}}
	var names []string
	for n := range p.Functions {
		names = append(names, n)
	}
	sort.Strings(names)
	for i, n := range names {
		g.names[n] = fmt.Sprintf("fn%d", i)
	}
	g.line("package main\nimport \"pluosapp/rt\"")
	for _, n := range names {
		fn := p.Functions[n]
		params := ""
		for _, f := range fn.Fields {
			params += ",v_" + f.Name + " any"
		}
		g.line("func %s(ctx *rt.Context%s)(out any){", g.names[n], params)
		g.line("ctx.Enter(%s);defer ctx.Leave(&out)", pos(fn.Pos))
		g.block(fn.Body)
		g.line("return nil\n}")
	}
	g.line("func main(){rt.Main(%s,%#v)}", g.names["main"], p.Records)
	code, err := format.Source([]byte(g.String()))
	if err != nil {
		return nil, fmt.Errorf("internal: invalid native output: %w", err)
	}
	return code, nil
}
