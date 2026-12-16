import io
import json
import unittest
from unittest.mock import patch

from pluos.bytecode import Program
from pluos.compiler import compile_declarations
from pluos.diagnostics import Diagnostic
from pluos.parser import Parser
from pluos.runtime import VM, Result


def compile_text(source: str) -> Program:
    return compile_declarations(Parser(source, "case.plu").declarations())


def execute(source: str, stdin="", grants=(), steps=10_000):
    program = compile_text(source)
    stdout = io.StringIO()
    vm = VM(program, io.StringIO(stdin), stdout, frozenset(grants), steps)
    result = vm.run()
    return stdout.getvalue(), result


def printed(expr: str) -> str:
    return execute("fn main() uses io { print(" + expr + ") }")[0]


class LanguageTests(unittest.TestCase):
    def test_precedence(self):
        self.assertEqual(printed("2 + 3 * 4 - 10 % 4"), "12\n")
        self.assertEqual(printed("20 / 4"), "5.0\n")
        self.assertEqual(printed("15 - 6 - 3"), "6\n")
        self.assertEqual(printed("not false and true or false"), "true\n")
        self.assertEqual(printed("-2 * -3"), "6\n")

    def test_short_circuit(self):
        self.assertEqual(printed("false and 1 / 0 == 1.0"), "false\n")
        self.assertEqual(printed("true or 1 / 0 == 1.0"), "true\n")

    def test_unicode_escapes_and_comments(self):
        source = r"""// header
        fn main() uses io { print("hi // \u2600\n\t\"🥭\"") } // end"""
        self.assertEqual(execute(source)[0], 'hi // ☀\n\t"🥭"\n')
        self.assertEqual(printed('len("🥭")'), "1\n")

    def test_pipelines_and_standard_library(self):
        source = """fn main() -> Result[Unit] uses io {
            let words = " hi:there " |> trim() |> upper() |> split(":")?
            print(join(words, " ") |> lower())
            print("a\\nb" |> lines())
            let n = "-0007" |> parse_int()?
            print(to_float(n))
            return ok(unit)
        }"""
        self.assertEqual(execute(source), ('hi there\n["a","b"]\n-7.0\n', Result(True, None)))

    def test_recursion_and_forward_calls(self):
        source = """fn main() uses io { print(even(17)) }
        fn even(n: Int) -> Bool {
            if n == 0 { return true } else { return odd(n - 1) }
        }
        fn odd(n: Int) -> Bool {
            if n == 0 { return false }
            return even(n - 1)
        }"""
        self.assertEqual(execute(source)[0], "false\n")

    def test_mutation_is_local(self):
        source = """fn main() uses io {
            var x = 1
            while x < 4 { let old = x; x = old + 1 }
            if x == 4 { let answer = 42; print(answer) }
            else if x < 4 { print(0) } else { print(-1) }
            let answer = x
            print(answer)
        }"""
        self.assertEqual(execute(source)[0], "42\n4\n")

    def test_nested_comprehensions_and_iteration(self):
        source = """fn main() uses io {
            let xs = [[x * y for y in range(4) if y != 2] for x in [1, 2]]
            var total = 0
            for row in xs { for cell in row { total = total + cell } }
            print(xs)
            print(total)
        }"""
        self.assertEqual(execute(source)[0], "[[0,1,3],[0,2,6]]\n12\n")

    def test_immutable_collections_and_empty_sum(self):
        source = """fn main() uses io {
            let xs: List[Float] = []
            let ys = append(xs, 2.5)
            print(sum(xs))
            print(sum(ys + [0.5]))
        }"""
        self.assertEqual(execute(source)[0], "0.0\n3.0\n")

    def test_record_field_order_and_equality(self):
        source = """record Entry { count: Int, title: Str }
        fn main() uses io {
            let a = Entry(title: "hi", count: 2)
            print(a == Entry(count: 2, title: "hi"))
            print(a.title)
        }"""
        self.assertEqual(execute(source)[0], "true\nhi\n")

    def test_result_propagation(self):
        source = """fn pick(xs: List[Int]) -> Result[Int] { return ok(at(xs, 1)? + 1) }
        fn main() -> Result[Unit] uses io {
            print(pick([1, 8])?)
            print(pick([1])?)
            return ok(unit)
        }"""
        out, result = execute(source)
        self.assertEqual(out, "9\n")
        self.assertEqual(result, Result(False, "index 1 outside list of length 1"))

    def test_match_returns(self):
        source = """fn safe(s: Str) -> Int {
            match parse_int(s) {
                err(issue) => { return 0 }
                ok(value) => { return value }
            }
        }
        fn main() uses io { print([safe(s) for s in ["12", "hi", "1_2", "+1", " 1"]]) }"""
        self.assertEqual(execute(source)[0], "[12,0,0,1,0]\n")

    def test_minimum_integer(self):
        self.assertEqual(printed("-9223372036854775808"), "-9223372036854775808\n")

    def test_bytecode_round_trip(self):
        program = compile_text("""record R { i: Int }
        fn main() -> Result[Unit] uses io {
            let rs = decode[List[R]](read()?)?
            print(sum([r.i for r in rs]))
            return ok(unit)
        }""")
        restored = Program.unpack(json.loads(json.dumps(program.pack())))
        out = io.StringIO()
        VM(restored, io.StringIO('[{"i":42}]'), out).run()
        self.assertEqual(out.getvalue(), "42\n")


class RejectionTests(unittest.TestCase):
    def test_invalid_programs(self):
        cases = [
            ("@", "E101"),
            ('fn main(){print("end)}', "E101"),
            (r'fn main(){let x = "\z"}', "E102"),
            ("fn main( {}", "E103"),
            ("fn main() {", "E103"),
            ("fn foo(x: Int, x: Int) {}", "E104"),
            ('test "" {}', "E105"),
            ("fn foo() uses files {}", "E106"),
            ("fn foo() uses io, io {}", "E106"),
            ("fn main(){ match ok(1) { ok(x) => {} } }", "E107"),
            ("fn main(){ let x = 1e999 }", "E108"),
            ("fn main(){ let x = 9223372036854775808 }", "E108"),
            ("fn main(){let x = }", "E109"),
            ("fn main(){ f(1, x:2) }", "E110"),
            ("fn x() { let n = missing }", "E201"),
            ("fn x() { if true { let n = 2 } let v = n }", "E201"),
            ("fn len() {}", "E203"),
            ("record A {} fn A() {}", "E203"),
            ("fn f() {let n = 2; let n = 3}", "E203"),
            ("fn f(n: None) {}", "E204"),
            ("record R { x: Result[Int] }", "E204"),
            ("fn f() -> List[Unit] {}", "E204"),
            ("fn f() -> Int[Int] {}", "E204"),
            ("fn main(x: Int) {}", "E205"),
            ("fn main() -> Int { return 1 }", "E205"),
            ('extern fn x() -> Int = "m.x"', "E206"),
            ('extern fn x() -> Result[Int] = "x"', "E206"),
            ("fn f(n: Int) -> Int { if n == 0 { return 1 } }", "E207"),
            ("fn f() { return unit; let y = 3 }", "E208"),
            ("fn f() { for x in 1 {} }", "E209"),
            ("fn f() { let x = 0; x = 1 }", "E210"),
            ('fn f() { parse_int("1") }', "E211"),
            ("fn f() { match 1 {ok(x) => {} err(e) => {}} }", "E212"),
            ("fn f() { let x = [true, 1] }", "E213"),
            ("fn f() { if 1 {} }", "E213"),
            ("fn f() { var a = 1; a = true }", "E213"),
            ("fn f() -> Int { return true }", "E213"),
            ("fn f() { let y = 1 + 1.0 }", "E213"),
            ('fn main() { let n = parse_int("1")? }', "E214"),
            ("fn f() { let x = true + false }", "E215"),
            ("fn f() { let x = [] }", "E216"),
            ("fn f() { print(1) }", "E217"),
            ("fn f() uses io {} fn g() { f() }", "E217"),
            ('test "no IO" { print(1) }', "E217"),
            ("fn f() { let x = len(3) }", "E218"),
            ("fn f() { let x = sum([true]) }", "E218"),
            ("fn f() { let x = at([1], true) }", "E218"),
            ("fn f() { let x = len() }", "E219"),
            ("record A {x: Int} fn f() { let a = A(y: 1) }", "E220"),
            ('fn f() { let x = err("bad") }', "E221"),
        ]
        for text, code in cases:
            with self.subTest(text=text):
                with self.assertRaises(Diagnostic) as error:
                    compile_text(text)
                self.assertEqual(error.exception.code, code)

    def test_diagnostic_caret_hint_and_location(self):
        text = "fn main() {\n\tprnit(42)\n}"
        with self.assertRaises(Diagnostic) as error:
            compile_text(text)
        rendered = error.exception.render({"case.plu": text})
        self.assertIn("case.plu:2:2: E201", rendered)
        self.assertIn("did you mean 'print'?", rendered)
        self.assertIn("  |     ^", rendered)

    def test_runtime_faults_have_positions(self):
        cases = [
            ("print(1 / 0)", "E301"),
            ("print(1 % 0)", "E301"),
            ("print(9223372036854775807 + 1)", "E301"),
            ("print(1e300 * 1e300)", "E301"),
            ("print(sum([9223372036854775807,1]))", "E301"),
            ("assert(false)", "E304"),
            ("while true {}", "E305"),
            ("main()", "E305"),
            ("print(range(1000001))", "E305"),
        ]
        for code, expected in cases:
            with self.subTest(code=code):
                with self.assertRaises(Diagnostic) as error:
                    execute("fn main() uses io {\n" + code + "\n}")
                self.assertEqual(error.exception.code, expected)
                self.assertEqual(error.exception.at.line, 2)


class ForeignTests(unittest.TestCase):
    SOURCE = """extern fn root(x: Float) -> Result[Float] = "math.sqrt"
    fn main() -> Result[Unit] uses io, python {
        print(root(9.0)?)
        return ok(unit)
    }"""

    def test_default_deny_before_import(self):
        with patch("pluos.runtime.importlib.import_module") as importer:
            with self.assertRaises(Diagnostic) as error:
                execute(self.SOURCE, grants=["math"])
            self.assertEqual(error.exception.code, "E303")
            importer.assert_not_called()

    def test_exact_allow_and_error_conversion(self):
        self.assertEqual(execute(self.SOURCE, grants=["math.sqrt"])[0], "3.0\n")
        out, result = execute(self.SOURCE.replace("9.0", "-1.0"), grants=["math.sqrt"])
        self.assertEqual(out, "")
        self.assertFalse(result.success)
        self.assertIn("math.sqrt", result.value)

    def test_bad_python_result_is_rejected(self):
        _, result = execute(
            self.SOURCE.replace("Result[Float]", "Result[Str]"), grants=["math.sqrt"]
        )
        self.assertFalse(result.success)
        self.assertIn("expected Str", result.value)

    def test_foreign_argument_is_copied(self):
        source = """extern fn change(x: List[Int]) -> Result[Int] = "demo.change"
        fn main() -> Result[Unit] uses python, io {
            let xs = [1]
            let count = change(xs)?
            print(xs)
            return ok(unit)
        }"""
        with patch("pluos.runtime.importlib.import_module") as importer:
            importer.return_value.change.side_effect = lambda xs: xs.pop()
            self.assertEqual(execute(source, grants=["demo.change"])[0], "[1]\n")
