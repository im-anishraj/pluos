"""Syntax tree. Only Type and the record table are needed by the runtime."""

from __future__ import annotations

from dataclasses import dataclass
from .diagnostics import Location


@dataclass(frozen=True, slots=True)
class Type:
    name: str
    item: Type | None = None

    def __str__(self) -> str:
        return self.name if self.item is None else f"{self.name}[{self.item}]"

    @classmethod
    def unpack(cls, text: str) -> Type:
        name, bracket, rest = text.partition("[")
        return cls(name, cls.unpack(rest[:-1]) if bracket else None)


INT, FLOAT, BOOL, STR, UNIT = map(Type, ["Int", "Float", "Bool", "Str", "Unit"])
PRIMITIVES = (INT, FLOAT, BOOL, STR)
Records = dict[str, dict[str, Type]]


@dataclass(frozen=True)
class Node:
    at: Location


@dataclass(frozen=True)
class Literal(Node):
    value: int | float | bool | str | None


@dataclass(frozen=True)
class Name(Node):
    name: str


@dataclass(frozen=True)
class Binary(Node):
    left: Expr
    op: str
    right: Expr


@dataclass(frozen=True)
class Unary(Node):
    op: str
    value: Expr


@dataclass(frozen=True)
class Call(Node):
    name: str
    args: list[Expr]
    labels: list[str]
    target: Type | None = None


@dataclass(frozen=True)
class Field(Node):
    value: Expr
    name: str


@dataclass(frozen=True)
class Sequence(Node):
    items: list[Expr]


@dataclass(frozen=True)
class Comprehension(Node):
    value: Expr
    name: str
    iterable: Expr
    condition: Expr | None


Expr = Literal | Name | Binary | Unary | Call | Field | Sequence | Comprehension


@dataclass(frozen=True)
class Bind(Node):
    name: str
    annotation: Type | None
    value: Expr
    mutable: bool


@dataclass(frozen=True)
class Assign(Node):
    name: str
    value: Expr


@dataclass(frozen=True)
class Return(Node):
    value: Expr


@dataclass(frozen=True)
class Discard(Node):
    value: Expr


@dataclass(frozen=True)
class If(Node):
    condition: Expr
    yes: Block
    no: Block


@dataclass(frozen=True)
class While(Node):
    condition: Expr
    body: Block


@dataclass(frozen=True)
class For(Node):
    name: str
    iterable: Expr
    body: Block


@dataclass(frozen=True)
class Match(Node):
    value: Expr
    arms: dict[str, tuple[str, Block]]


Stmt = Bind | Assign | Return | Discard | If | While | For | Match
Block = list[Stmt]


@dataclass(frozen=True)
class Record(Node):
    name: str
    fields: dict[str, Type]


@dataclass(frozen=True)
class Function(Node):
    name: str
    params: dict[str, Type]
    result: Type
    effects: frozenset[str]
    body: Block
    external: str | None = None


@dataclass(frozen=True)
class Use(Node):
    path: str


Declaration = Record | Function | Use
