import json
import subprocess
import sys
import tempfile
import unittest
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CI = ROOT / "examples" / "ci"
INPUT = CI / "jobs.json"
OUTPUT = '{"jobs":3,"failed":["integration"],"total_ms":1970}\n'


def cli(*args, stdin="", status=0, standalone=False):
    options = ["-I"] if standalone else ["-m", "pluos"]
    proc = subprocess.run(
        [sys.executable, *options, *args],
        input=stdin,
        cwd=ROOT,
        capture_output=True,
        encoding="utf-8",
        timeout=20,
    )
    if proc.returncode != status or "Traceback" in proc.stderr:
        raise AssertionError(f"{args} returned {proc.returncode}:\n{proc.stdout}\n{proc.stderr}")
    return proc


class CommandTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.entry = self.root / "main.plu"

    def write(self, source: str):
        self.entry.write_text(source, encoding="utf-8")
        return self.entry

    def test_new_project(self):
        project = self.root / "two words"
        cli("new", project)
        cli("new", project, status=1)
        self.assertIn("Hello, PLUOS!", cli("run", project).stdout)
        self.assertIn("1 passed", cli("test", project).stdout)
        self.assertTrue(json.loads(cli("check", project, "--json").stdout)["ok"])

    def test_formatter_checks_before_writing(self):
        source = "fn main(){\nassert( true )\n}\n"
        self.write(source)
        cli("fmt", self.entry, "--check", status=1)
        self.assertEqual(self.entry.read_text(), source)
        cli("fmt", self.entry)
        cli("fmt", self.entry, "--check")
        self.assertEqual(self.entry.read_text(), "fn main() {\n    assert(true)\n}\n")
        self.write("fn invalid(")
        cli("fmt", self.entry, status=1)
        self.assertEqual(self.entry.read_text(), "fn invalid(")

    def test_examples(self):
        self.assertIn("4 passed", cli("test", CI).stdout)
        self.assertIn("1 passed", cli("test", ROOT / "examples/tour.plu").stdout)
        self.assertEqual(cli("run", CI, "--input", INPUT).stdout, OUTPUT)
        self.assertEqual(cli("run", CI, stdin=INPUT.read_text()).stdout, OUTPUT)
        self.assertIn("Hello, PLUOS!", cli("run", ROOT / "examples/hello.plu").stdout)

    def test_python_gate_in_source_and_bundle(self):
        source = ROOT / "examples/python.plu"
        app = self.root / "trusted.pyz"
        cli("build", source, "-o", app)
        for args, standalone in [(("run", source), False), ((app,), True)]:
            self.assertIn("E303", cli(*args, standalone=standalone, status=1).stderr)
            result = cli(*args, "--allow-python", "math.sqrt", standalone=standalone)
            self.assertEqual(result.stdout, "9.0\n")

    def test_validate_and_export(self):
        doc = json.loads(cli("schema", CI, "List[Job]").stdout)
        self.assertEqual(doc["items"]["$ref"], "#/$defs/Job")
        report = cli("validate", CI, "List[Job]", stdin=INPUT.read_text())
        self.assertEqual(json.loads(report.stdout), json.loads(INPUT.read_text()))
        result = cli("validate", CI, "List[Job]", stdin="[{}]", status=1)
        self.assertIn("$[0].name", result.stderr)
        self.assertEqual(result.stdout, "")
        cli("schema", CI, "List", status=1)
        cli("schema", CI, "Int garbage", status=1)

    def test_unhandled_error_goes_to_stderr(self):
        proc = cli("run", CI, stdin='[{"name":"A","passed":true,"duration_ms":-1}]', status=1)
        self.assertEqual(proc.stdout, "")
        self.assertIn("A: negative duration", proc.stderr)
        self.assertIn("expected", cli("run", CI, stdin="false", status=1).stderr)

    def test_check_avoids_executing_and_formats_diagnostic(self):
        cli("check", self.write("fn main() { while true {} }"))
        proc = cli("run", self.entry, "--steps", "1000", status=1)
        self.assertIn("E305", proc.stderr)
        self.write("fn main() uses io {\n  print(wrong)\n}")
        data = json.loads(cli("check", self.entry, "--json", status=1).stdout)
        self.assertFalse(data["ok"])
        diag = data["diagnostics"][0]
        self.assertEqual((diag["file"], diag["line"], diag["column"]), ("main.plu", 2, 9))
        self.assertEqual(diag["code"], "E201")
        data = json.loads(cli("check", self.root / "absent.plu", "--json", status=1).stdout)
        self.assertEqual(data["diagnostics"][0]["code"], "E113")

    def test_standalone_bytecode_and_reproducibility(self):
        app = self.root / "report.pyz"
        second = self.root / "second.pyz"
        for path in (app, second):
            cli("build", CI, "-o", path)
        self.assertEqual(app.read_bytes(), second.read_bytes())
        with zipfile.ZipFile(app) as archive:
            self.assertIn("LICENSE", archive.namelist())
            self.assertNotIn("pluos/compiler.py", archive.namelist())
            self.assertFalse(
                any(
                    name.startswith(":")
                    for name in json.loads(archive.read("program.json"))["routines"]
                )
            )
        self.assertEqual(cli(app, "--input", INPUT, standalone=True).stdout, OUTPUT)
        self.assertIn("$[0].name", cli(app, stdin="[{}]", standalone=True, status=1).stderr)
        cli("build", CI, "-o", app, status=1)
        self.assertEqual(app.read_bytes(), second.read_bytes())
        cli("build", CI, "-o", self.entry, status=1)
        self.assertFalse(self.entry.exists())

    def test_local_sources_and_cycle_diagnostics(self):
        self.write('use "part.plu" use "lib.plu" fn main() uses io { print(answer()) }')
        part, lib = self.root / "part.plu", self.root / "lib.plu"
        lib.write_text("fn answer() -> Int { return 42 }", encoding="utf-8")
        part.write_text('use "lib.plu"', encoding="utf-8")
        self.assertEqual(cli("run", self.entry).stdout, "42\n")
        part.write_text('use "main.plu"', encoding="utf-8")
        self.assertIn("part.plu:1:1: E112", cli("check", self.entry, status=1).stderr)
        for path in ("../outside.plu", "lib.txt", str(lib.as_posix())):
            self.write(f'use "{path}"')
            self.assertIn("E111", cli("check", self.entry, status=1).stderr)

    def test_test_runner_isolates_failures(self):
        self.write('test "one" { assert(false) } test "two" { assert(true) }')
        proc = cli("test", self.entry, status=1)
        self.assertIn("FAIL one", proc.stderr)
        self.assertIn("PASS two", proc.stdout)
        cli("run", self.entry, status=1)
        cli("test", self.write("fn main() {}"), status=1)
