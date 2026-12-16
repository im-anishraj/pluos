import unittest
from pathlib import Path

from pluos.formatter import format_source


class FormatTests(unittest.TestCase):
    def test_preserves_comments_strings_and_line_breaks(self):
        source = """// hi
fn main( )uses io{
let x:List[Int]=[ -1,2,- 3]  // list
print(" // keep  spaces ")
if true{print( x )}
}"""
        expected = """// hi
fn main() uses io {
    let x: List[Int] = [-1, 2, -3]  // list
    print(" // keep  spaces ")
    if true { print(x) }
}
"""
        self.assertEqual(format_source(source, "sample"), expected)
        self.assertEqual(format_source(expected, "sample"), expected)

    def test_examples_are_formatted(self):
        for source in (Path(__file__).resolve().parents[1] / "examples").rglob("*.plu"):
            # Packages use the 0.2 grammar. The Go formatter checks every example.
            if source.with_name("pluos.json").is_file():
                continue
            with self.subTest(file=source):
                original = source.read_text(encoding="utf-8")
                self.assertEqual(format_source(original, str(source)), original)
