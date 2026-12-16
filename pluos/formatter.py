"""A layout-preserving formatter. Keep newline and comment placement under author control."""

from itertools import groupby
from pathlib import Path

from .lexer import Token, lex
from .parser import Parser

OPEN = {"{", "(", "["}
CLOSE = {"}", ")", "]"}
OPERANDS = {"id", "number", "string", "true", "false", "unit", ")", "]", "?"}


def gap(previous: Token, current: Token, after_minus: bool) -> str:
    a, b = previous.kind, current.kind
    if b == "comment":
        return "  "
    if after_minus or a in {"(", "[", "."} or b in {")", "]", ".", ",", ":", "?", ";"}:
        return ""
    if (a, b) in {("{", "}"), ("id", "("), ("]", "(")}:
        return ""
    if b == "[" and previous.text in {"List", "Result", "decode"}:
        return ""
    return " "


def format_source(source: str, file: str) -> str:
    parser = Parser(source, file)
    parser.declarations()
    tokens = lex(source, file, comments=True)[:-1]
    lines: list[str] = []
    depth = last_line = 0
    previous: Token | None = None
    for number, group in groupby(tokens, lambda t: t.at.line):
        row = list(group)
        if lines and number > last_line + 1:
            lines.append("")
        indent = depth
        for token in row:
            if token.kind not in CLOSE:
                break
            indent -= 1
        pieces = ["    " * indent]
        unary = False
        for index, token in enumerate(row):
            if previous and index:
                pieces.append(gap(previous, token, unary))
            unary = token.kind == "-" and (not previous or previous.kind not in OPERANDS)
            pieces.append(token.text.rstrip())
            depth += (token.kind in OPEN) - (token.kind in CLOSE)
            previous = token if token.kind != "comment" else previous
        lines.append("".join(pieces))
        last_line = number
    formatted = "\n".join(lines) + "\n"
    before = [(t.kind, t.text) for t in parser.tokens]
    after = [(t.kind, t.text) for t in lex(formatted, file)]
    if before != after:
        raise ValueError("formatting would change the token stream")
    return formatted


def format_file(path: Path, check: bool, sources: dict[str, str]) -> bool:
    if path.suffix != ".plu":
        raise ValueError("fmt expects a .plu file")
    original = path.read_text(encoding="utf-8-sig")
    sources[str(path)] = original
    formatted = format_source(original, str(path))
    if original == formatted:
        return False
    if not check:
        path.write_text(formatted, encoding="utf-8", newline="\n")
    return True
