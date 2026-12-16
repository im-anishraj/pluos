package rt

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

func Inner(t, outer string) string {
	if strings.HasPrefix(t, outer+"[") && strings.HasSuffix(t, "]") {
		return t[len(outer)+1 : len(t)-1]
	}
	return ""
}
func (r Records) Data(t string) bool {
	for strings.HasPrefix(t, "List[") {
		t = Inner(t, "List")
	}
	_, ok := r[t]
	return ok || t == "Int" || t == "Bool" || t == "Float" || t == "Str"
}

// encoding/json replaces unpaired surrogate escapes. Reject them before decoding.
func Scalars(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			continue
		}
		i++
		if i+4 >= len(s) || s[i] != 'u' {
			continue
		}
		n, err := strconv.ParseUint(s[i+1:i+5], 16, 16)
		if err != nil {
			return false
		}
		i += 4
		if n < 0xd800 || n > 0xdfff {
			continue
		}
		if n > 0xdbff || i+6 >= len(s) || s[i+1:i+3] != "\\u" {
			return false
		}
		m, err := strconv.ParseUint(s[i+3:i+7], 16, 16)
		if err != nil || m < 0xdc00 || m > 0xdfff {
			return false
		}
		i += 6
	}
	return true
}

// Check integers in base ten without rounding through a float or allocating
// a power of ten controlled by the exponent.
func integer(s string) (int64, bool) {
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign = "-"
		s = s[1:]
	}
	var exp int64
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		exp, _ = strconv.ParseInt(s[i+1:], 10, 32)
		s = s[:i]
	}
	if a, b, ok := strings.Cut(s, "."); ok {
		s = a + b
		exp -= int64(len(b))
	}
	s = strings.TrimLeft(s, "0")
	if s == "" {
		return 0, true
	}
	if exp > 19 || int64(len(s))+exp > 19 || int64(len(s))+exp <= 0 {
		return 0, false
	}
	if exp < 0 {
		end := int64(len(s)) + exp
		if strings.Trim(s[end:], "0") != "" {
			return 0, false
		}
		s = s[:end]
	} else {
		s += strings.Repeat("0", int(exp))
	}
	n, err := strconv.ParseInt(sign+s, 10, 64)
	return n, err == nil
}

func Decode(s, t string, records Records) (any, error) {
	if !Scalars(s) {
		return nil, fmt.Errorf("invalid Unicode")
	}
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	var read func(string, string, int) (any, error)
	read = func(typ, path string, depth int) (any, error) {
		if depth > 256 {
			return nil, fmt.Errorf("JSON nesting exceeds 256")
		}
		tok, err := d.Token()
		if err != nil {
			return nil, fmt.Errorf("%s: invalid JSON: %w", path, err)
		}
		switch v := tok.(type) {
		case string:
			if typ == "Str" {
				return v, nil
			}
		case bool:
			if typ == "Bool" {
				return v, nil
			}
		case json.Number:
			if typ == "Int" {
				if n, ok := integer(string(v)); ok {
					return n, nil
				}
			}
			if typ == "Float" {
				if n, err := v.Float64(); err == nil {
					return n, nil
				}
			}
		case json.Delim:
			if item := Inner(typ, "List"); item != "" && v == '[' {
				xs := List{}
				for d.More() {
					elem, err := read(item, fmt.Sprintf("%s[%d]", path, len(xs)), depth+1)
					if err != nil {
						return nil, err
					}
					xs = append(xs, elem)
				}
				_, err = d.Token()
				return xs, err
			}
			if fields, ok := records[typ]; ok && v == '{' {
				types := map[string]string{}
				obj := Make(nil)
				for _, f := range fields {
					types[f.Name] = f.Type
					obj.Names = append(obj.Names, f.Name)
				}
				for d.More() {
					k, e := d.Token()
					if e != nil {
						return nil, e
					}
					key, ok := k.(string)
					if !ok {
						return nil, fmt.Errorf("expected field name")
					}
					if types[key] == "" {
						return nil, fmt.Errorf("%s: unexpected field '%s' in %s", path, key, typ)
					}
					if _, dup := obj.Values[key]; dup {
						return nil, fmt.Errorf("%s: duplicate field '%s'", path, key)
					}
					obj.Values[key], err = read(types[key], path+"."+key, depth+1)
					if err != nil {
						return nil, err
					}
				}
				if _, err = d.Token(); err != nil {
					return nil, err
				}
				for _, f := range fields {
					if _, ok := obj.Values[f.Name]; !ok {
						return nil, fmt.Errorf("%s.%s: required field is missing", path, f.Name)
					}
				}
				return obj, nil
			}
		}
		return nil, fmt.Errorf("%s: expected %s", path, typ)
	}
	val, err := read(t, "$", 0)
	if err != nil {
		return nil, err
	}
	if _, err = d.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing JSON data")
	}
	return val, nil
}

func Encode(val any) string {
	var b strings.Builder
	var write func(any)
	write = func(value any) {
		switch v := value.(type) {
		case Record:
			b.WriteByte('{')
			for i, name := range v.Names {
				if i > 0 {
					b.WriteByte(',')
				}
				write(name)
				b.WriteByte(':')
				write(v.Values[name])
			}
			b.WriteByte('}')
		case List:
			b.WriteByte('[')
			for i, x := range v {
				if i > 0 {
					b.WriteByte(',')
				}
				write(x)
			}
			b.WriteByte(']')
		case float64:
			format := byte('f')
			if n := math.Abs(v); n >= 1e16 || n != 0 && n < 1e-4 {
				format = 'e'
			}
			s := strconv.FormatFloat(v, format, -1, 64)
			b.WriteString(s)
			if !strings.ContainsAny(s, ".e") {
				b.WriteString(".0")
			}
		case string:
			var quoted strings.Builder
			enc := json.NewEncoder(&quoted)
			enc.SetEscapeHTML(false)
			_ = enc.Encode(v)
			b.WriteString(strings.TrimSuffix(quoted.String(), "\n"))
		default:
			fmt.Fprint(&b, v)
		}
	}
	write(val)
	return b.String()
}

func Schema(t string, records Records) map[string]any {
	type object = map[string]any
	defs := object{}
	var visit func(string) object
	visit = func(typ string) object {
		switch typ {
		case "Int":
			return object{"type": "integer", "minimum": int64(math.MinInt64), "maximum": int64(math.MaxInt64)}
		case "Bool":
			return object{"type": "boolean"}
		case "Float":
			return object{"type": "number"}
		case "Str":
			return object{"type": "string"}
		}
		if item := Inner(typ, "List"); item != "" {
			return object{"type": "array", "items": visit(item)}
		}
		if _, seen := defs[typ]; !seen {
			props := object{}
			names := []string{}
			defs[typ] = nil
			for _, f := range records[typ] {
				names = append(names, f.Name)
				props[f.Name] = visit(f.Type)
			}
			defs[typ] = object{"type": "object", "properties": props, "required": names, "additionalProperties": false}
		}
		return object{"$ref": "#/$defs/" + typ}
	}
	root := visit(t)
	root["$defs"] = defs
	root["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	return root
}
