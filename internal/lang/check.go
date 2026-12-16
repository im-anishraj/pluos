package lang

import (
	"github.com/im-anishraj/pluos/internal/rt"
	"strings"
)

type Program struct {
	Records   rt.Records
	Functions map[string]*Decl
	Tests     []*Decl
	Imports   map[string]map[string]bool
}
type local struct {
	typ     string
	mutable bool
}
type checker struct {
	*Program
	fn    *Decl
	vars  map[string]local
	depth int
}

var fixed = map[string][]string{
	"read": {"Result[Str]"}, "assert": {"Unit", "Bool"},
	"trim": {"Str", "Str"}, "upper": {"Str", "Str"}, "lower": {"Str", "Str"},
	"lines": {"List[Str]", "Str"}, "split": {"Result[List[Str]]", "Str", "Str"},
	"join": {"Str", "List[Str]", "Str"}, "parse_int": {"Result[Int]", "Str"},
	"to_float": {"Float", "Int"}, "range": {"List[Int]", "Int"},
}
var generic = map[string]int{"print": 1, "show": 1, "encode": 1, "decode": 1, "len": 1, "at": 2, "append": 2, "sum": 1, "ok": 1, "err": 1}

func builtin(n string) bool { return fixed[n] != nil || generic[n] != 0 }
func qualify(mod, n string) string {
	if mod == "" {
		return n
	}
	return mod + "." + n
}
func (p *Program) resolve(at Pos, mod, n string) string {
	if prefix, _, ok := strings.Cut(n, "."); ok {
		if !p.Imports[mod][prefix] {
			at.Fail("E201", "package %q is not imported", prefix)
		}
		return n
	}
	return qualify(mod, n)
}
func (p *Program) canonical(at Pos, mod, t string) string {
	if t == "" || t == "Unit" || t == "Str" || t == "Int" || t == "Float" || t == "Bool" {
		return t
	}
	for _, outer := range []string{"List", "Result"} {
		if item := rt.Inner(t, outer); item != "" {
			return outer + "[" + p.canonical(at, mod, item) + "]"
		}
	}
	return p.resolve(at, mod, t)
}
func (p *Program) valid(at Pos, mod, t string) string {
	n := p.canonical(at, mod, t)
	item := rt.Inner(n, "Result")
	if item == "" {
		item = n
	}
	if item != "Unit" && !p.Records.Data(item) {
		at.Fail("E204", "invalid type %s", n)
	}
	return n
}

// Check first collects declarations, then resolves signatures, then checks bodies.
// A package import never introduces unqualified names in another package.
func Check(ds []*Decl) (out *Program, err error) {
	defer rt.Catch(&err)
	p := &Program{rt.Records{}, map[string]*Decl{}, nil, map[string]map[string]bool{}}
	seen := map[string]bool{}
	for _, d := range ds {
		if d.Kind == "use" {
			if !strings.HasPrefix(d.Name, "pkg:") {
				d.Fail("E202", "source dependencies require a project")
			}
			if p.Imports[d.Module] == nil {
				p.Imports[d.Module] = map[string]bool{}
			}
			p.Imports[d.Module][strings.TrimPrefix(d.Name, "pkg:")] = true
			continue
		}
		if d.Kind == "extern" || d.Effects["python"] {
			d.Fail("E222", "Python interop requires the legacy Python backend")
		}
		n := d.Name
		if d.Kind == "test" {
			n = ":" + n
		} else if builtin(n) || strings.Contains(" Int Float Bool Str Unit List Result ", " "+n+" ") {
			d.Fail("E203", "reserved name %q", n)
		}
		if d.Module != "" && n == "main" {
			d.Fail("E205", "libraries cannot declare main")
		}
		d.Name = qualify(d.Module, n)
		if seen[d.Name] {
			d.Fail("E203", "duplicate name %q", n)
		}
		seen[d.Name] = true
		switch d.Kind {
		case "record":
			p.Records[d.Name] = d.Fields
		case "test":
			p.Tests = append(p.Tests, d)
		default:
			p.Functions[d.Name] = d
		}
	}
	for _, d := range ds {
		if d.Kind == "use" {
			continue
		}
		for i, f := range d.Fields {
			t := p.valid(d.Pos, d.Module, f.Type)
			d.Fields[i].Type = t
			if d.Kind == "record" && !p.Records.Data(t) {
				d.Fail("E204", "invalid field type %s", t)
			}
		}
		d.Type = p.valid(d.Pos, d.Module, d.Type)
		if d.Name == "main" && (len(d.Fields) != 0 || d.Type != "Unit" && d.Type != "Result[Unit]") {
			d.Fail("E205", "main must take no arguments and return Unit or Result[Unit]")
		}
	}
	for _, d := range ds {
		if d.Kind != "fn" && d.Kind != "test" {
			continue
		}
		c := checker{Program: p, fn: d, vars: map[string]local{}}
		for _, f := range d.Fields {
			c.bind(d.Pos, f.Name, f.Type, false)
		}
		if !c.block(d.Body) && d.Type != "Unit" {
			d.Fail("E207", "%s must return %s on every path", d.Name, d.Type)
		}
	}
	return p, nil
}
func (c *checker) bind(at Pos, n, t string, mutable bool) {
	if _, exists := c.vars[n]; exists {
		at.Fail("E203", "%q already bound in this scope", n)
	}
	c.vars[n] = local{t, mutable}
}
func (c *checker) local(at Pos, n string) local {
	v, ok := c.vars[n]
	if !ok {
		at.Fail("E201", "unknown binding %q", n)
	}
	return v
}
func (c *checker) block(body Block) bool {
	returns := false
	for _, s := range body {
		if returns {
			s.Fail("E208", "unreachable statement")
		}
		switch s.Kind {
		case "let", "var":
			if s.Type != "" {
				s.Type = c.valid(s.Pos, c.fn.Module, s.Type)
			}
			c.bind(s.Pos, s.Name, c.expr(s.Value, s.Type), s.Kind == "var")
		case "assign":
			v := c.local(s.Pos, s.Name)
			if !v.mutable {
				s.Fail("E210", "%q is immutable", s.Name)
			}
			c.expr(s.Value, v.typ)
		case "return":
			c.expr(s.Value, c.fn.Type)
			returns = true
		case "discard":
			if t := c.expr(s.Value, ""); t != "Unit" {
				s.Fail("E211", "discarded %s value", t)
			}
		case "if", "while":
			c.expr(s.Value, "Bool")
			a := c.block(s.Body)
			b := c.block(s.Else)
			returns = a && b
		case "for":
			c.iter(s.Name, s.Value)
			c.block(s.Body)
			delete(c.vars, s.Name)
		case "match":
			item := rt.Inner(c.expr(s.Value, ""), "Result")
			if item == "" {
				s.Fail("E212", "match expects a Result")
			}
			c.bind(s.Pos, s.Name, item, false)
			a := c.block(s.Body)
			delete(c.vars, s.Name)
			c.bind(s.Pos, s.Other, "Str", false)
			b := c.block(s.Else)
			delete(c.vars, s.Other)
			returns = a && b
		}
	}
	for _, s := range body {
		if s.Kind == "let" || s.Kind == "var" {
			delete(c.vars, s.Name)
		}
	}
	return returns
}
func (c *checker) iter(n string, e *Expr) {
	item := rt.Inner(c.expr(e, ""), "List")
	if item == "" {
		e.Fail("E209", "expected List")
	}
	c.bind(e.Pos, n, item, false)
}
func (c *checker) expr(e *Expr, want string) string {
	c.depth++
	if c.depth > 512 {
		e.Fail("E114", "expression too deep")
	}
	e.Type = c.infer(e, want)
	c.depth--
	if want != "" && e.Type != want {
		e.Fail("E213", "expected %s, found %s", want, e.Type)
	}
	return e.Type
}
func numeric(t string) bool { return t == "Int" || t == "Float" }
func (c *checker) infer(e *Expr, want string) string {
	a, n := e.Args, e.Name
	switch e.Kind {
	case "literal":
		return e.Type
	case "name":
		return c.local(e.Pos, n).typ
	case "field":
		t := c.expr(a[0], "")
		for _, f := range c.Records[t] {
			if f.Name == n {
				return f.Type
			}
		}
		e.Fail("E201", "unknown field %s on %s", n, t)
	case "unary":
		t := c.expr(a[0], "")
		if n == "?" {
			item := rt.Inner(t, "Result")
			if item == "" || rt.Inner(c.fn.Type, "Result") == "" {
				e.Fail("E214", "? needs a Result and a Result-returning function")
			}
			return item
		}
		if n == "not" && t == "Bool" || n == "-" && numeric(t) {
			return t
		}
		e.Fail("E215", "cannot apply %s to %s", n, t)
	case "binary":
		t := c.expr(a[0], "")
		c.expr(a[1], t)
		switch n {
		case "==", "!=":
			return "Bool"
		case "and", "or":
			if t == "Bool" {
				return t
			}
		case "<", "<=", ">", ">=":
			if t == "Str" || numeric(t) {
				return "Bool"
			}
		case "/":
			if numeric(t) {
				return "Float"
			}
		default:
			if numeric(t) || n == "+" && (t == "Str" || rt.Inner(t, "List") != "") {
				return t
			}
		}
		e.Fail("E215", "cannot apply %s to %s", n, t)
	case "list", "comprehension":
		item := rt.Inner(want, "List")
		if e.Kind == "list" {
			for _, x := range a {
				item = c.expr(x, item)
			}
		} else {
			c.iter(n, a[1])
			if len(a) == 3 {
				c.expr(a[2], "Bool")
			}
			item = c.expr(a[0], item)
			delete(c.vars, n)
		}
		if !c.Records.Data(item) {
			e.Fail("E216", "list needs a data element type; annotate empty lists")
		}
		return "List[" + item + "]"
	case "call":
		return c.call(e, want)
	}
	panic("unknown expression")
}
func (c *checker) call(e *Expr, want string) string {
	n, a := e.Name, e.Args
	arity := func(size int) {
		if len(a) != size {
			e.Fail("E219", "%s expects %d arguments, got %d", n, size, len(a))
		}
	}
	if !builtin(n) {
		n = c.resolve(e.Pos, c.fn.Module, n)
		e.Name = n
		if fields, ok := c.Records[n]; ok {
			if len(fields) != len(a) || len(fields) != len(e.Labels) {
				e.Fail("E220", "%s requires all named fields", n)
			}
			byName := map[string]string{}
			for _, f := range fields {
				byName[f.Name] = f.Type
			}
			for i, label := range e.Labels {
				if byName[label] == "" {
					e.Fail("E220", "unknown field %q in %s", label, n)
				}
				c.expr(a[i], byName[label])
			}
			e.Kind = "record"
			return n
		}
	}
	if len(e.Labels) > 0 {
		e.Fail("E220", "only records accept named arguments")
	}
	fn := c.Functions[n]
	if (n == "read" || n == "print" || fn != nil && fn.Effects["io"]) && !c.fn.Effects["io"] {
		panic(&rt.Diagnostic{Pos: e.Pos, Code: "E217", Message: "undeclared effect: io", Hint: "declare uses io on the calling function"})
	}
	if fn != nil {
		arity(len(fn.Fields))
		for i, f := range fn.Fields {
			c.expr(a[i], f.Type)
		}
		e.Kind = "function"
		return fn.Type
	}
	if !builtin(n) {
		e.Fail("E201", "unknown function %q", n)
	}
	if sig := fixed[n]; sig != nil {
		arity(len(sig) - 1)
		for i, t := range sig[1:] {
			c.expr(a[i], t)
		}
		return sig[0]
	}
	arity(generic[n])
	switch n {
	case "decode":
		t := c.canonical(e.Pos, c.fn.Module, e.Target)
		if !c.Records.Data(t) {
			e.Fail("E204", "invalid decode target %s", t)
		}
		e.Target = t
		c.expr(a[0], "Str")
		return "Result[" + t + "]"
	case "err":
		if rt.Inner(want, "Result") == "" {
			e.Fail("E221", "err requires an expected Result type")
		}
		c.expr(a[0], "Str")
		return want
	case "ok":
		t := c.expr(a[0], rt.Inner(want, "Result"))
		if rt.Inner(t, "Result") != "" {
			e.Fail("E221", "nested Results are unsupported")
		}
		return "Result[" + t + "]"
	}
	first := c.expr(a[0], "")
	item := rt.Inner(first, "List")
	switch n {
	case "show", "encode", "print":
		if c.Records.Data(first) {
			if n == "print" {
				return "Unit"
			}
			return "Str"
		}
	case "len":
		if first == "Str" || item != "" {
			return "Int"
		}
	case "append":
		if item != "" {
			c.expr(a[1], item)
			return first
		}
	case "at":
		if item != "" {
			c.expr(a[1], "Int")
			return "Result[" + item + "]"
		}
	case "sum":
		if numeric(item) {
			e.Target = item
			return item
		}
	}
	e.Fail("E218", "invalid argument for %s: %s", n, first)
	return ""
}
