"""Single-pass UTF-8 source lexer with one-based source positions."""

import json
import re
from dataclasses import dataclass
from .diagnostics import Diagnostic, Location

KEYWORDS = set(
    """
use fn record extern uses test if else for in while match return
let var true false unit and or not
""".split()
)

TOKEN = re.compile(
    r"(?P<space>[ \t\r]+|//[^\n]*)|(?P<newline>\n)"
    r'|(?P<string>"(?:[^"\\\n]|\\[^\n])*")'
    r"|(?P<number>[0-9]+(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?)"
    r"|(?P<id>[A-Za-z_][A-Za-z_0-9]*)"
    r"|(?P<symbol>->|=>|\|>|==|!=|<=|>=|[+\-*/%<>=(){}\[\],.:;?])"
)


@dataclass(frozen=True, slots=True)
class Token:
    kind: str
    text: str
    at: Location


def lex(source: str, file: str, *, comments: bool = False) -> list[Token]:
    tokens = []
    line, start, pos = 1, 0, 0
    while pos < len(source):
        match = TOKEN.match(source, pos)
        at = Location(file, line, pos - start + 1)
        if not match:
            msg = (
                "unterminated string"
                if source[pos] == '"'
                else f"unexpected character {source[pos]!r}"
            )
            raise Diagnostic(at, "E101", msg)
        kind, text = match.lastgroup, match[0]
        pos = match.end()
        if kind == "newline":
            line, start = line + 1, pos
        elif comments and text.startswith("//"):
            tokens.append(Token("comment", text, at))
        elif kind != "space":
            if kind == "symbol" or (kind == "id" and text in KEYWORDS):
                kind = text
            if kind == "string":
                try:
                    value = json.loads(text)
                    value.encode("utf-8")
                except ValueError:
                    raise Diagnostic(at, "E102", "invalid string literal or escape") from None
            assert kind is not None
            tokens.append(Token(kind, text, at))
    tokens.append(Token("end", "<end of file>", Location(file, line, pos - start + 1)))
    return tokens
