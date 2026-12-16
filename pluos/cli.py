"""PLUOS development commands."""

import argparse
import json
import sys
from pathlib import Path

from . import __version__, runner
from .bundle import build
from .bytecode import Program
from .data import decode, encode, is_data, schema
from .diagnostics import Diagnostic, Location
from .formatter import format_file
from .parser import Parser
from .project import compile_file, entry_path
from .runtime import VM

STARTER = """fn greet(name: Str) -> Str {
    return "Hello, " + name + "!"
}

fn main() uses io {
    print(greet("PLUOS"))
}

test "greets a reader" {
    assert(greet("Ada") == "Hello, Ada!")
}
"""


def arguments() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="pluos", description="PLUOS language tools")
    parser.add_argument("--version", action="version", version=f"PLUOS {__version__}")
    commands = parser.add_subparsers(dest="command", required=True)
    new = commands.add_parser("new", help="create a project with a sample test")
    new.add_argument("path", type=Path)
    fmt = commands.add_parser("fmt", help="normalize indentation and spacing in a .plu file")
    fmt.add_argument("path", type=Path)
    fmt.add_argument("--check", action="store_true", help="check formatting without writing")
    for name, help_text in {
        "run": "check and execute main",
        "check": "check all declarations without executing",
        "test": "run test blocks in the source tree",
        "build": "package checked bytecode and runtime into a .pyz",
        "schema": "export a JSON Schema for a data type",
        "validate": "check stdin against a data type and emit compact JSON",
    }.items():
        sub = commands.add_parser(name, help=help_text)
        if name in ("schema", "validate"):
            sub.add_argument("path", type=Path)
            sub.add_argument("type")
        else:
            sub.add_argument(
                "path",
                type=Path,
                nargs="?",
                default=Path("."),
                help="file or directory with main.plu",
            )
        if name == "run":
            runner.options(sub)
        elif name == "check":
            sub.add_argument("--json", action="store_true", help="machine-readable diagnostics")
        elif name == "build":
            sub.add_argument("-o", "--output", type=Path)
        elif name == "test":
            sub.add_argument(
                "--steps",
                type=runner.positive,
                default=1_000_000,
                help="instruction budget per test (default 1000000)",
            )
    return parser


def run_tests(program: Program, sources: dict[str, str], steps: int) -> int:
    tests = [name for name in program.routines if name.startswith(":")]
    if not tests:
        print("no tests found", file=sys.stderr)
        return 1
    failed = 0
    for name in tests:
        try:
            VM(program, sys.stdin, sys.stdout, steps=steps).run(name)
        except Diagnostic as exc:
            failed += 1
            print(f"FAIL {name[1:]}\n{exc.render(sources)}", file=sys.stderr)
        else:
            print(f"PASS {name[1:]}")
    print(f"{len(tests) - failed} passed, {failed} failed")
    return int(bool(failed))


def execute(args: argparse.Namespace, sources: dict[str, str]) -> int:
    cmd, path = args.command, args.path
    if cmd == "fmt":
        changed = format_file(path, args.check, sources)
        if changed:
            print(f"Would format {path}" if args.check else f"Formatted {path}")
        return int(changed and args.check)
    if cmd == "new":
        path.mkdir(parents=True)
        (path / "main.plu").write_text(STARTER, encoding="utf-8", newline="\n")
        print(f"Created {path / 'main.plu'}")
        return 0
    entry = entry_path(path)
    program = compile_file(entry, sources)
    if cmd == "check":
        print('{"ok":true,"diagnostics":[]}' if args.json else f"OK {entry}")
    elif cmd == "test":
        return run_tests(program, sources, args.steps)
    elif cmd in {"schema", "validate"}:
        parser = Parser(args.type, "<type>")
        target = parser.type()
        parser.expect("end")
        if not is_data(target, program.records):
            raise Diagnostic(Location("<type>", 1, 1), "E204", f"invalid data type {target}")
        if cmd == "schema":
            print(json.dumps(schema(target, program.records), indent=2))
        else:
            print(encode(decode(sys.stdin.read(), target, program.records)))
    else:
        if "main" not in program.routines:
            raise Diagnostic(Location(entry.name, 1, 1), "E205", "missing fn main()")
        if cmd == "run":
            return runner.run(program, args, sources)
        output = args.output or entry.with_suffix(".pyz")
        build(program, output)
        print(f"Built {output}")
    return 0


def main(argv: list[str] | None = None) -> int:
    runner.configure_streams()
    args = arguments().parse_args(argv)
    sources: dict[str, str] = {}
    try:
        return execute(args, sources)
    except Diagnostic as exc:
        if getattr(args, "json", False):
            print(json.dumps({"ok": False, "diagnostics": [exc.as_dict()]}))
        else:
            print(exc.render(sources), file=sys.stderr)
    except (OSError, ValueError, RecursionError) as exc:
        print(f"error: {exc}", file=sys.stderr)
    return 1
