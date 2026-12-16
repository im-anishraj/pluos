package rt

import (
	"strings"
	"testing"
)

func TestStrictData(t *testing.T) {
	for _, s := range []string{"false", "null", "\"123\"", "1.000000000000000000001", "3e90", "9223372036854775808", "-9223372036854775809", "1e-999999999", "NaN", "1 2"} {
		if _, err := Decode(s, "Int", nil); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
	for s, want := range map[string]int64{"1.00": 1, "0.30e1": 3, "9.223372036854775807e18": 9223372036854775807, "-9223372036854775808": -9223372036854775808} {
		if got, err := Decode(s, "Int", nil); err != nil || got != want {
			t.Errorf("%s => %v %v", s, got, err)
		}
	}
	for _, s := range []string{"\"\\ud800\"", "\"\\udFFF\"", "\"\\ud800\\u1234\"", "\"\xff\""} {
		if _, err := Decode(s, "Str", nil); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
func TestRecursiveData(t *testing.T) {
	r := Records{"Node": {{"count", "Int"}, {"children", "List[Node]"}}}
	text := "{\"count\":1,\"children\":[{\"count\":2,\"children\":[]}]}"
	v, err := Decode(text, "Node", r)
	if err != nil || Encode(v) != text {
		t.Fatalf("%v %v", v, err)
	}
	for input, part := range map[string]string{
		"{}":                              "$.count",
		"{\"count\":0,\"count\":2}":       "duplicate",
		"{\"count\":0,\"children\":[{}]}": "$.children[0].count",
		"{\"x\":0}":                       "unexpected field",
	} {
		if _, err := Decode(input, "Node", r); err == nil || !strings.Contains(err.Error(), part) {
			t.Errorf("%s: %v", input, err)
		}
	}
	if Schema("List[Node]", r)["$defs"].(map[string]any)["Node"] == nil {
		t.Fatal("missing recursive definition")
	}
}
