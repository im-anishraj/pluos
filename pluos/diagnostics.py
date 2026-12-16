"""Locations shared by the frontend, bytecode, and runtime."""

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class Location:
    file: str
    line: int
    column: int


class Diagnostic(Exception):
    def __init__(self, at: Location, code: str, message: str, hint: str = ""):
        self.at = at
        self.code = code
        self.message = message
        self.hint = hint
        super().__init__(message)

    def as_dict(self) -> dict:
        return dict(
            file=self.at.file,
            line=self.at.line,
            column=self.at.column,
            code=self.code,
            message=self.message,
            hint=self.hint,
        )

    def render(self, sources: dict[str, str]) -> str:
        loc = self.at
        lines = [f"{loc.file}:{loc.line}:{loc.column}: {self.code} {self.message}"]
        if loc.file in sources:
            rows = sources[loc.file].split("\n")
            if 1 <= loc.line <= len(rows):
                row = rows[loc.line - 1].rstrip("\r")
                pad = len(row[: loc.column - 1].expandtabs(4))
                lines.extend(["  | " + row.expandtabs(4), "  | " + " " * pad + "^"])
        if self.hint:
            lines.append("  help: " + self.hint)
        return "\n".join(lines)
