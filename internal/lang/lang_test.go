package lang_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/im-anishraj/pluos/internal/lang"
)

func run(source string) (string, error) {
	ds, err := lang.Parse("main.plu", source, "")
	if err != nil {
		return "", err
	}
	p, err := lang.Check(ds)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	err = p.Run(strings.NewReader(""), &out, 2000)
	return out.String(), err
}
func TestExpressions(t *testing.T) {
	for _, tt := range []struct{ expr, want string }{
		{"2 + 3 * 4 - 10 % 4", "12"},
		{"20 / 4", "5.0"},
		{"15 - 6 - 3", "6"},
		{"-3 % 2", "1"},
		{"3 % -2", "-1"},
		{"false and 1 / 0 == 1.0", "false"},
		{"true or 1 / 0 == 1.0", "true"},
		{"-9223372036854775808", "-9223372036854775808"},
		{"sum([1.5, 2.5])", "4.0"},
		{"[[i*j for j in range(4) if j != 2] for i in [1,2]]", "[[0,1,3],[0,2,6]]"},
		{"[1,2] |> append(3) |> sum()", "6"},
		{"len(\"🥭\")", "1"},
		{"\" hi \" |> trim() |> upper()", "HI"},
		{"lines(\"first\\r\\nsecond\\n\") |> join(\" / \")", "first / second"},
		{"[true, false] == [true, false]", "true"},
		{"1.25 + 0.25", "1.5"},
		{"encode(\"a\\nb\")", "\"a\\nb\""},
	} {
		t.Run(tt.expr, func(t *testing.T) {
			got, err := run("fn main() uses io {print(" + tt.expr + ")}")
			if err != nil || got != tt.want+"\n" {
				t.Fatalf("want %q, got %q, %v", tt.want, got, err)
			}
		})
	}
}
func TestReject(t *testing.T) {
	for _, tt := range []struct{ source, code string }{
		{"@", "E101"},
		{"fn main(){let a = \"\\ud800\"}", "E102"},
		{"fn main( {}", "E103"},
		{"record R { n: Int, n: Str }", "E104"},
		{"fn main() uses foo {}", "E106"},
		{"fn main(){match ok(1) {ok(x)=>{}}}", "E107"},
		{"fn main(){let x = 9223372036854775808}", "E108"},
		{"fn main(){if true {let x=2} let y=x}", "E201"},
		{"fn main(){let x=2 let x=3}", "E203"},
		{"fn main(){let a: List[Result[Int]]=[]}", "E204"},
		{"fn main(x: Int){}", "E205"},
		{"fn bad(x: Bool)->Int {if x{return 1}}", "E207"},
		{"fn main(){ return unit return unit }", "E208"},
		{"fn main(){for v in 1{}}", "E209"},
		{"fn main(){let x=0 x=1}", "E210"},
		{"fn main(){parse_int(\"3\")}", "E211"},
		{"fn main(){let x=[true,1]}", "E213"},
		{"fn main(){let x=ok(1)?}", "E214"},
		{"fn main(){let x=1+1.5}", "E213"},
		{"fn main(){let x=[]}", "E216"},
		{"fn f() uses io {} fn main(){f()}", "E217"},
		{"test \"no IO\"{print(1)}", "E217"},
		{"fn main(){let a=len(true)}", "E218"},
		{"fn main(){let x=len()}", "E219"},
		{"record A{x:Int} fn main(){let a=A(y:1)}", "E220"},
		{"fn main(){let r=err(\"bad\")}", "E221"},
		{"extern fn x()->Result[Int]=\"math.sqrt\"", "E222"},
		{"fn main(){assert(false)}", "E304"},
		{"fn main(){while true {}}", "E305"},
		{"fn main(){main()}", "E305"},
		{"fn main(){let n = 9223372036854775807 + 1}", "E301"},
		{"fn main(){let n = -9223372036854775808 * -1}", "E301"},
		{"fn main(){let n = 1e300 * 1e300}", "E301"},
	} {
		t.Run(tt.source, func(t *testing.T) {
			_, err := run(tt.source)
			if err == nil || !strings.Contains(err.Error(), tt.code) {
				t.Fatalf("want %s, got %v", tt.code, err)
			}
		})
	}
}
func TestResultScope(t *testing.T) {
	source := `fn count(s: Str)->Result[Int] {
  let nums = [parse_int(n)? for n in lines(s)]
  return ok(sum(nums))
 }
 fn main() uses io {
  match count("1\nwrong") {
   ok(n) => { assert(false) }
   err(e) => { print(e) }
  }
  let xs: List[Float] = []
  print(sum(xs))
  print(count("1\n2") == ok(3))
 }`
	got, err := run(source)
	if err != nil || got != "invalid Int\n0.0\ntrue\n" {
		t.Fatalf("%q %v", got, err)
	}
}
func TestFormat(t *testing.T) {
	original := "// note\nfn main( )uses io{\nlet x:List[Int]=[ -1,2,- 3] // list\nprint(\" // keep  spaces \")\n}\n"
	want := "// note\nfn main() uses io {\n    let x: List[Int] = [-1, 2, -3]  // list\n    print(\" // keep  spaces \")\n}\n"
	for _, s := range []string{original, want} {
		got, err := lang.Format("sample.plu", s)
		if err != nil || got != want {
			t.Fatalf("%q: %v", got, err)
		}
	}
}

func TestAllExamplesFormatted(t *testing.T) {
	err := filepath.WalkDir("../../examples", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".plu" {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := strings.ReplaceAll(string(src), "\r\n", "\n")
		got, err := lang.Format(path, text)
		if err != nil || got != text {
			t.Errorf("format %s: %v\n%s", path, err, got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
