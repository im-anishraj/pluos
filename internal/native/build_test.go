package native_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/im-anishraj/pluos/internal/lang"
	"github.com/im-anishraj/pluos/internal/native"
)

// Execute the generated machine code with no search path or source files.
func TestStandalone(t *testing.T) {
	text := `record Reading { sensor: Str, watts: Int }
fn positive(data: Str) -> Result[List[Int]] {
 let rows = decode[List[Reading]](data)?
 return ok([r.watts for r in rows if r.watts > 0])
}
fn fact(n: Int) -> Int {
 if n < 2 { return 1 }
 return n * fact(n - 1)
}
fn main() -> Result[Unit] uses io {
 let xs = positive(read()?)?
 var total = 0
 for x in xs { total = total + x }
 while total < 1 { total = total + 1 }
 match at(xs, 0) {
  ok(n) => { print(fact(n)) }
  err(reason) => { print(reason) }
 }
 print(Reading(sensor: "total", watts: total))
 return ok(unit)
}`
	ds, err := lang.Parse("main.plu", text, "")
	if err != nil {
		t.Fatal(err)
	}
	program, err := lang.Check(ds)
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(t.TempDir(), native.Output("meter"))
	if err = native.Build(program, exe); err != nil {
		t.Fatal(err)
	}
	if err = native.Build(program, exe); err != nil {
		t.Fatalf("rebuild previously generated app: %v", err)
	}
	existing := filepath.Join(t.TempDir(), "user.txt")
	if err = os.WriteFile(existing, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = native.Build(program, existing); err == nil {
		t.Fatal("overwrote unrelated file")
	}
	if data, _ := os.ReadFile(existing); string(data) != "keep" {
		t.Fatal("existing file changed")
	}
	bytes, err := os.ReadFile(exe)
	if err != nil || len(bytes) < 1024 || string(bytes[:2]) == "PK" {
		t.Fatal("expected native executable")
	}
	for _, tc := range []struct {
		input, want string
		fail        bool
	}{
		{`[{"sensor":"a","watts":4},{"sensor":"b","watts":-1}]`, "24\n{\"sensor\":\"total\",\"watts\":4}\n", false},
		{`[{"sensor":"a","watts":false}]`, "error: $[0].watts: expected Int\n", true},
		{"[]", "index 0 outside list of length 0\n{\"sensor\":\"total\",\"watts\":1}\n", false},
	} {
		cmd := exec.Command(exe)
		cmd.Dir = t.TempDir()
		cmd.Env = []string{"PATH="}
		cmd.Stdin = strings.NewReader(tc.input)
		got, e := cmd.CombinedOutput()
		if (e != nil) != tc.fail || string(got) != tc.want {
			t.Fatalf("got %q (%v), want %q", got, e, tc.want)
		}
	}
}
