package lang

import (
	"fmt"
	"strings"
)

func gap(a, b token, minus bool) string {
	if b.kind == "comment" {
		return "  "
	}
	if minus || a.kind == "(" || a.kind == "[" || a.kind == "." || strings.Contains(" ) ] . , : ? ; ", " "+b.kind+" ") {
		return ""
	}
	if a.kind == "{" && b.kind == "}" || b.kind == "(" && (a.kind == "id" || a.kind == "]") {
		return ""
	}
	if b.kind == "[" && (a.raw == "decode" || a.raw == "List" || a.raw == "Result") {
		return ""
	}
	return " "
}
func Format(file, text string) (string, error) {
	if _, err := Parse(file, text, ""); err != nil {
		return "", err
	}
	tokens := lex(file, text, true)
	var buf strings.Builder
	var prev token
	last, depth := 0, 0
	minus := false
	for i, t := range tokens {
		if t.kind == "end" {
			break
		}
		if t.Line != last {
			if last != 0 {
				buf.WriteByte('\n')
				if t.Line-last > 1 {
					buf.WriteByte('\n')
				}
			}
			indent := depth
			for j := i; j < len(tokens) && tokens[j].Line == t.Line && strings.Contains("}])", tokens[j].kind); j++ {
				indent--
			}
			buf.WriteString(strings.Repeat("    ", max(indent, 0)))
		} else {
			buf.WriteString(gap(prev, t, minus))
		}
		buf.WriteString(strings.TrimRight(t.raw, " \t\r"))
		minus = t.kind == "-" && !strings.Contains(" id number string true false unit ) ] ? ", " "+prev.kind+" ")
		if strings.Contains("{[(", t.kind) {
			depth++
		} else if strings.Contains("}])", t.kind) {
			depth--
		}
		if t.kind != "comment" {
			prev = t
		}
		last = t.Line
	}
	buf.WriteByte('\n')
	result := buf.String()
	after := lex(file, result, true)
	if len(after) != len(tokens) {
		return "", fmt.Errorf("formatting would change tokens")
	}
	for i, t := range after {
		if t.kind != tokens[i].kind || t.raw != strings.TrimRight(tokens[i].raw, " \t\r") {
			return "", fmt.Errorf("formatting would change tokens")
		}
	}
	return result, nil
}
