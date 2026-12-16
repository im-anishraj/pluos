import io
import re
import unittest
from pathlib import Path

from pluos.runtime import VM, Result
from tests.test_language import compile_text, execute

ROOT = Path(__file__).resolve().parents[1]


def example(file: str) -> str:
    text = (ROOT / file).read_text(encoding="utf-8")
    return text.split("```pluos\n", 1)[1].split("```", 1)[0]


class DocumentationTests(unittest.TestCase):
    def test_readme_example_success_and_failure(self):
        program = example("README.md")
        self.assertEqual(program, (ROOT / "examples/power/main.plu").read_text(encoding="utf-8"))
        data = '[{"sensor":"a","watts":20},{"sensor":"b","watts":-1}]'
        self.assertEqual(execute(program, data), ("20\n", Result(True, None)))
        invalid = data.replace("-1", '"bad"')
        self.assertEqual(execute(program, invalid), ("", Result(False, "$[1].watts: expected Int")))

    def test_library_example(self):
        program = compile_text(example("docs/library.md"))
        VM(program, io.StringIO(), io.StringIO()).run(":parse a column")

    def test_demo_matches_input_files(self):
        folder = ROOT / "examples/power"
        source = example("README.md")
        readings = (folder / "readings.json").read_text(encoding="utf-8")
        invalid = (folder / "invalid.json").read_text(encoding="utf-8")
        self.assertEqual(execute(source, readings), ("180\n", Result(True, None)))
        self.assertEqual(execute(source, invalid), ("", Result(False, "$[1].watts: expected Int")))
        self.assertEqual((ROOT / "docs/assets/power.gif").read_bytes()[:6], b"GIF89a")

    def test_local_links(self):
        docs = [*ROOT.glob("*.md"), *(ROOT / "docs").rglob("*.md"), ROOT / "playground/README.md"]
        for file in docs:
            prose = re.sub(r"`[^`]*`", "", file.read_text(encoding="utf-8"))
            targets = re.findall(r"\]\(([^)]+)\)", prose)
            targets += re.findall(r'(?:src|href)="([^"]+)"', prose)
            for target in targets:
                if "://" not in target:
                    with self.subTest(source=file, target=target):
                        self.assertTrue((file.parent / target.split("#")[0]).exists())
