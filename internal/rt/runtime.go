// Package rt implements the value and error semantics shared by the native
// backend, the CLI evaluator and the WebAssembly playground.
package rt

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Pos struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}
type Diagnostic struct {
	Pos
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint"`
}

func (d *Diagnostic) Error() string {
	return fmt.Sprintf("%s:%d:%d: %s %s", d.File, d.Line, d.Column, d.Code, d.Message)
}
func (p Pos) Fail(code, format string, args ...any) {
	panic(&Diagnostic{p, code, fmt.Sprintf(format, args...), ""})
}
func Catch(err *error) {
	if x := recover(); x != nil {
		if d, ok := x.(*Diagnostic); ok {
			*err = d
			return
		}
		panic(x)
	}
}

type Field struct{ Name, Type string }
type Records map[string][]Field
type List []any
type Result struct {
	OK    bool
	Value any
}
type Record struct {
	Names  []string
	Values map[string]any
}

func Make(names []string, values ...any) Record {
	rec := Record{names, make(map[string]any, len(names))}
	for i, k := range names {
		rec.Values[k] = values[i]
	}
	return rec
}

type Context struct {
	Records Records
	Input   io.Reader
	Output  io.Writer
	Budget  int64 // zero means unlimited
	depth   int
}

func (c *Context) Step(p Pos) {
	if c.Budget < 0 {
		p.Fail("E305", "instruction limit reached")
	}
	if c.Budget > 0 {
		c.Budget--
		if c.Budget == 0 {
			c.Budget = -1
		}
	}
}
func (c *Context) Enter(p Pos) {
	c.Step(p)
	if c.depth >= 256 {
		p.Fail("E305", "call depth exceeds 256")
	}
	c.depth++
}

// Propagate is the non-local return of '?' within a single PLUOS function.
// All other runtime faults keep unwinding to the driver.
type propagation struct{ value Result }

func Try(v any) any {
	r := v.(Result)
	if !r.OK {
		panic(propagation{r})
	}
	return r.Value
}
func (c *Context) Leave(out *any) {
	c.depth--
	if v := recover(); v != nil {
		if prop, ok := v.(propagation); ok {
			*out = prop.value
			return
		}
		panic(v)
	}
}

func equal(a, b any) bool {
	switch x := a.(type) {
	case Record:
		y := b.(Record)
		for k, val := range x.Values {
			if !equal(val, y.Values[k]) {
				return false
			}
		}
		return true
	case List:
		y := b.(List)
		if len(x) != len(y) {
			return false
		}
		for i, val := range x {
			if !equal(val, y[i]) {
				return false
			}
		}
		return true
	case Result:
		y := b.(Result)
		return x.OK == y.OK && equal(x.Value, y.Value)
	}
	return a == b
}
func finite(p Pos, n float64) float64 {
	if math.IsInf(n, 0) || math.IsNaN(n) {
		p.Fail("E301", "non-finite Float")
	}
	return n
}
func Unary(p Pos, op string, a any) any {
	switch op {
	case "?":
		return Try(a)
	case "not":
		return !a.(bool)
	}
	if n, ok := a.(int64); ok {
		if n == math.MinInt64 {
			p.Fail("E301", "Int overflow")
		}
		return -n
	}
	return -a.(float64)
}
func compare[T int64 | float64 | string](op string, x, y T) bool {
	switch op {
	case "<":
		return x < y
	case "<=":
		return x <= y
	case ">":
		return x > y
	default:
		return x >= y
	}
}
func Binary(p Pos, op string, a, b any) any {
	if op == "==" || op == "!=" {
		return equal(a, b) == (op == "==")
	}
	switch x := a.(type) {
	case List:
		return append(append(List{}, x...), b.(List)...)
	case string:
		y := b.(string)
		if op == "+" {
			return x + y
		}
		return compare(op, x, y)
	case int64:
		y := b.(int64)
		switch op {
		case "+":
			z := x + y
			if (x^z)&(y^z) < 0 {
				p.Fail("E301", "Int overflow")
			}
			return z
		case "-":
			z := x - y
			if (x^y)&(x^z) < 0 {
				p.Fail("E301", "Int overflow")
			}
			return z
		case "*":
			z := x * y
			if (x != 0 && z/x != y) || (x == -1 && y == math.MinInt64) {
				p.Fail("E301", "Int overflow")
			}
			return z
		case "/", "%":
			if y == 0 {
				p.Fail("E301", "division by zero")
			}
			if op == "/" {
				return float64(x) / float64(y)
			}
			r := x % y
			if r != 0 && (r < 0) != (y < 0) {
				r += y
			}
			return r
		default:
			return compare(op, x, y)
		}
	case float64:
		y := b.(float64)
		switch op {
		case "+":
			return finite(p, x+y)
		case "-":
			return finite(p, x-y)
		case "*":
			return finite(p, x*y)
		case "/", "%":
			if y == 0 {
				p.Fail("E301", "division by zero")
			}
			if op == "/" {
				return finite(p, x/y)
			}
			z := math.Mod(x, y)
			if z == 0 {
				return math.Copysign(0, y)
			}
			if (z < 0) != (y < 0) {
				z += y
			}
			return z
		default:
			return compare(op, x, y)
		}
	}
	panic("invalid checked operands")
}

func (c *Context) Call(p Pos, name, target string, args ...any) any {
	c.Step(p)
	if name == "read" {
		buf, err := io.ReadAll(c.Input)
		if err != nil {
			return Result{false, err.Error()}
		}
		if !utf8.Valid(buf) {
			return Result{false, "expected UTF-8 input"}
		}
		return Result{true, strings.TrimPrefix(string(buf), "\ufeff")}
	}
	a := args[0]
	switch name {
	case "ok", "err":
		return Result{name == "ok", a}
	case "assert":
		if !a.(bool) {
			p.Fail("E304", "assertion failed")
		}
		return nil
	case "show", "print", "encode":
		s, isString := a.(string)
		if name == "encode" || !isString {
			s = Encode(a)
		}
		if name == "print" {
			if _, err := fmt.Fprintln(c.Output, s); err != nil {
				p.Fail("E301", "%v", err)
			}
			return nil
		}
		return s
	case "decode":
		v, err := Decode(a.(string), target, c.Records)
		if err != nil {
			return Result{false, err.Error()}
		}
		return Result{true, v}
	case "len":
		if s, ok := a.(string); ok {
			return int64(utf8.RuneCountInString(s))
		}
		return int64(len(a.(List)))
	case "range":
		n := a.(int64)
		if n > 1_000_000 {
			p.Fail("E305", "range exceeds 1,000,000 elements")
		}
		xs := List{}
		for i := int64(0); i < n; i++ {
			xs = append(xs, i)
		}
		return xs
	case "append":
		return append(append(List{}, a.(List)...), args[1])
	case "at":
		xs, i := a.(List), args[1].(int64)
		if i < 0 || i >= int64(len(xs)) {
			return Result{false, fmt.Sprintf("index %d outside list of length %d", i, len(xs))}
		}
		return Result{true, xs[i]}
	case "sum":
		var sum any = int64(0)
		if target == "Float" {
			sum = float64(0)
		}
		for _, v := range a.(List) {
			sum = Binary(p, "+", sum, v)
		}
		return sum
	case "trim":
		return strings.TrimSpace(a.(string))
	case "upper":
		return strings.ToUpper(a.(string))
	case "lower":
		return strings.ToLower(a.(string))
	case "join":
		var words []string
		for _, v := range a.(List) {
			words = append(words, v.(string))
		}
		return strings.Join(words, args[1].(string))
	case "lines":
		s := strings.ReplaceAll(a.(string), "\r\n", "\n")
		s = strings.Map(func(r rune) rune {
			if strings.ContainsRune("\r\v\f\x1c\x1d\x1e\u0085\u2028\u2029", r) {
				return '\n'
			}
			return r
		}, s)
		lines := List{}
		if s != "" {
			for _, line := range strings.Split(strings.TrimSuffix(s, "\n"), "\n") {
				lines = append(lines, line)
			}
		}
		return lines
	case "split":
		sep := args[1].(string)
		if sep == "" {
			return Result{false, "empty separator"}
		}
		pieces := List{}
		for _, s := range strings.Split(a.(string), sep) {
			pieces = append(pieces, s)
		}
		return Result{true, pieces}
	case "parse_int":
		n, err := strconv.ParseInt(a.(string), 10, 64)
		if err != nil {
			return Result{false, "invalid Int"}
		}
		return Result{true, n}
	case "to_float":
		return float64(a.(int64))
	}
	panic("unknown checked builtin " + name)
}
