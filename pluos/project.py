"""Resolve a tree of local PLUOS files into a single checked program."""

from pathlib import Path

from . import model as m
from .bytecode import Program
from .compiler import compile_declarations
from .diagnostics import Diagnostic, Location
from .parser import Parser


def entry_path(path: Path) -> Path:
    return path / "main.plu" if path.is_dir() else path


def compile_file(path: Path, sources: dict[str, str]) -> Program:
    root = path.resolve().parent
    declarations: list[m.Declaration] = []
    seen: set[Path] = set()
    active: set[Path] = set()

    def visit(file: Path, origin: Location) -> None:
        file = file.resolve()
        if file.suffix != ".plu" or not file.is_relative_to(root):
            raise Diagnostic(origin, "E111", "expected a .plu file inside the project directory")
        if file in active:
            raise Diagnostic(origin, "E112", f"cyclic use of '{file.name}'")
        if file in seen:
            return
        active.add(file)
        name = file.relative_to(root).as_posix()
        try:
            text = file.read_text(encoding="utf-8-sig")
        except (UnicodeError, OSError) as exc:
            raise Diagnostic(origin, "E113", f"cannot read '{name}': {exc}") from None
        sources[name] = text
        for decl in Parser(text, name).declarations():
            if isinstance(decl, m.Use):
                if not decl.path or "\0" in decl.path or Path(decl.path).anchor:
                    raise Diagnostic(decl.at, "E111", "expected a relative .plu path")
                visit(file.parent / decl.path, decl.at)
            else:
                declarations.append(decl)
        active.remove(file)
        seen.add(file)

    try:
        visit(path, Location(path.name, 1, 1))
        return compile_declarations(declarations)
    except RecursionError:
        raise Diagnostic(Location(path.name, 1, 1), "E114", "source nesting too deep") from None
