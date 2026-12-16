"""Command-line runtime shared by the source runner and built applications."""

import argparse
import json
import sys
import zipfile
from contextlib import nullcontext
from pathlib import Path
from typing import TextIO

from .bytecode import Program
from .diagnostics import Diagnostic
from .runtime import Result, VM


def configure_streams() -> None:
    for stream in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(stream, "reconfigure"):
            stream.reconfigure(encoding="utf-8")


def positive(text: str) -> int:
    value = int(text)
    if value < 1:
        raise argparse.ArgumentTypeError("expected a positive integer")
    return value


def options(parser: argparse.ArgumentParser) -> None:
    parser.add_argument(
        "--allow-python",
        action="append",
        default=[],
        metavar="MODULE.FUNCTION",
        help="permit an exact Python callable, repeat for multiple grants",
    )
    parser.add_argument("--steps", type=positive, help="stop after this many VM instructions")
    parser.add_argument(
        "--input", type=Path, help="read UTF-8 input from this file instead of stdin"
    )


def run(program: Program, args: argparse.Namespace, sources: dict[str, str]) -> int:
    try:
        stream: TextIO
        with (
            args.input.open(encoding="utf-8-sig") if args.input else nullcontext(sys.stdin)
        ) as stream:
            vm = VM(program, stream, sys.stdout, frozenset(args.allow_python), args.steps)
            outcome = vm.run()
        if isinstance(outcome, Result) and not outcome.success:
            print(f"error: {outcome.value}", file=sys.stderr)
            return 1
        return 0
    except Diagnostic as exc:
        print(exc.render(sources), file=sys.stderr)
    except (OSError, UnicodeError) as exc:
        print(f"error: {exc}", file=sys.stderr)
    return 1


def bundled() -> int:
    configure_streams()
    parser = argparse.ArgumentParser(description="Compiled PLUOS program")
    options(parser)
    args = parser.parse_args()
    with zipfile.ZipFile(sys.argv[0]) as app:
        program = Program.unpack(json.loads(app.read("program.json")))
    return run(program, args, {})
