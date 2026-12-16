package lang

import (
	"fmt"
	"io"
	"strings"

	"github.com/im-anishraj/pluos/internal/rt"
)

type frame struct {
	*rt.Context
	program *Program
	vars    map[string]any
}

func (p *Program) invoke(ctx *rt.Context, fn *Decl, args []any) (out any) {
	ctx.Enter(fn.Pos)
	defer ctx.Leave(&out)
	f := frame{ctx, p, make(map[string]any, len(args))}
	for i, v := range args {
		f.vars[fn.Fields[i].Name] = v
	}
	out, _ = f.block(fn.Body)
	return
}
func (f *frame) block(body Block) (any, bool) {
	for _, s := range body {
		f.Step(s.Pos)
		switch s.Kind {
		case "let", "var", "assign":
			f.vars[s.Name] = f.eval(s.Value)
		case "discard":
			f.eval(s.Value)
		case "return":
			return f.eval(s.Value), true
		case "if", "match":
			b := s.Body
			if s.Kind == "if" {
				if !f.eval(s.Value).(bool) {
					b = s.Else
				}
			} else {
				r := f.eval(s.Value).(rt.Result)
				n := s.Name
				if !r.OK {
					b = s.Else
					n = s.Other
				}
				f.vars[n] = r.Value
			}
			if v, ok := f.block(b); ok {
				return v, true
			}
		case "for":
			for _, v := range f.eval(s.Value).(rt.List) {
				f.Step(s.Pos)
				f.vars[s.Name] = v
				if r, ok := f.block(s.Body); ok {
					return r, true
				}
			}
		case "while":
			for f.eval(s.Value).(bool) {
				f.Step(s.Pos)
				if r, ok := f.block(s.Body); ok {
					return r, true
				}
			}
		}
	}
	return nil, false
}
func (f *frame) eval(e *Expr) any {
	a, n := e.Args, e.Name
	switch e.Kind {
	case "name":
		return f.vars[n]
	case "literal":
		return e.Value
	case "unary":
		return rt.Unary(e.Pos, n, f.eval(a[0]))
	case "binary":
		x := f.eval(a[0])
		if n == "and" {
			return x.(bool) && f.eval(a[1]).(bool)
		}
		if n == "or" {
			return x.(bool) || f.eval(a[1]).(bool)
		}
		return rt.Binary(e.Pos, n, x, f.eval(a[1]))
	case "field":
		return f.eval(a[0]).(rt.Record).Values[n]
	case "comprehension":
		xs := rt.List{}
		for _, v := range f.eval(a[1]).(rt.List) {
			f.Step(e.Pos)
			f.vars[n] = v
			if len(a) == 2 || f.eval(a[2]).(bool) {
				xs = append(xs, f.eval(a[0]))
			}
		}
		return xs
	}
	args := make([]any, len(a))
	for i, v := range a {
		args[i] = f.eval(v)
	}
	switch e.Kind {
	case "list":
		return rt.List(args)
	case "record":
		return rt.Make(e.Labels, args...)
	case "function":
		return f.program.invoke(f.Context, f.program.Functions[n], args)
	case "call":
		return f.Call(e.Pos, n, e.Target, args...)
	}
	panic("unexpected expression")
}
func (p *Program) Run(input io.Reader, output io.Writer, steps int64) error {
	fn := p.Functions["main"]
	if fn == nil {
		return fmt.Errorf("E205 missing fn main()")
	}
	return rt.Execute(func(c *rt.Context) any { return p.invoke(c, fn, nil) }, p.Records, input, output, steps)
}
func (p *Program) Test(output io.Writer, steps int64) error {
	if len(p.Tests) == 0 {
		return fmt.Errorf("no tests found")
	}
	if steps == 0 {
		steps = 1_000_000
	}
	failed := 0
	for _, fn := range p.Tests {
		name := strings.TrimPrefix(fn.Name, ":")
		err := rt.Execute(func(c *rt.Context) any { return p.invoke(c, fn, nil) }, p.Records, strings.NewReader(""), output, steps)
		if err != nil {
			failed++
			fmt.Fprintf(output, "FAIL %s\n%v\n", name, err)
		} else {
			fmt.Fprintln(output, "PASS", name)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d passed, %d failed", len(p.Tests)-failed, failed)
	}
	_, err := fmt.Fprintf(output, "%d passed, 0 failed\n", len(p.Tests))
	return err
}
