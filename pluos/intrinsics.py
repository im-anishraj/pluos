"""Static signatures for standard functions, including simple generic constraints."""

from .data import is_data
from .diagnostics import Diagnostic, Location
from .model import BOOL, FLOAT, INT, STR, UNIT, Records, Type

STRINGS = Type("List", STR)
FIXED = {
    "read": ((), Type("Result", STR)),
    "assert": ((BOOL,), UNIT),
    "trim": ((STR,), STR),
    "upper": ((STR,), STR),
    "lower": ((STR,), STR),
    "lines": ((STR,), STRINGS),
    "split": ((STR, STR), Type("Result", STRINGS)),
    "join": ((STRINGS, STR), STR),
    "parse_int": ((STR,), Type("Result", INT)),
    "to_float": ((INT,), FLOAT),
    "range": ((INT,), Type("List", INT)),
}
BUILTINS = set(FIXED) | {
    "print",
    "show",
    "encode",
    "decode",
    "len",
    "at",
    "append",
    "sum",
    "ok",
    "err",
}


def infer(name: str, args: list[Type], at: Location, records: Records) -> Type:
    """Check polymorphic builtins after arguments have been evaluated."""
    first = args[0]
    if name in {"show", "encode", "print"} and is_data(first, records):
        return UNIT if name == "print" else STR
    if name == "len" and (first == STR or first.name == "List"):
        return INT
    if first.name == "List" and first.item:
        if name == "at" and args[1] == INT:
            return Type("Result", first.item)
        if name == "append" and args[1] == first.item:
            return first
        if name == "sum" and first.item in (INT, FLOAT):
            return first.item
    signature = ", ".join(map(str, args))
    raise Diagnostic(at, "E218", f"invalid argument types for {name}({signature})")
