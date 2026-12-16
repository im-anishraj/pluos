"""One data model for JSON, record types and Python foreign calls."""

import json
import math
from decimal import Decimal, InvalidOperation
from typing import Any

from .model import BOOL, FLOAT, INT, PRIMITIVES, STR, Records, Type

MIN_INT, MAX_INT = -(2**63), 2**63 - 1


def is_data(t: Type, records: Records) -> bool:
    if t.item is not None:
        return t.name == "List" and is_data(t.item, records)
    return t in PRIMITIVES or t.name in records


def _object(items: list[tuple[str, Any]]) -> dict:
    result: dict[str, Any] = {}
    for name, value in items:
        if name in result:
            raise ValueError(f"duplicate field {ascii(name)}")
        result[name] = value
    return result


def _invalid(text: str) -> None:
    raise ValueError(f"invalid number {text}")


def decode(text: str, target: Type, records: Records) -> Any:
    try:
        value = json.loads(
            text,
            object_pairs_hook=_object,
            parse_constant=_invalid,
            parse_float=Decimal,
            parse_int=Decimal,
        )
        return validate(value, target, records)
    except (RecursionError, InvalidOperation, OverflowError):
        raise ValueError("JSON nesting or number exceeds implementation limits") from None


def validate(value: Any, t: Type, records: Records, path: str = "$") -> Any:
    """Validate and copy values crossing into PLUOS. Never treat a bool as a number."""
    kind = type(value)
    if t == BOOL and kind is bool:
        return value
    if t == STR and kind is str:
        try:
            value.encode("utf-8")
        except UnicodeError:
            raise ValueError(f"{path}: invalid Unicode") from None
        return value
    if t == INT and kind in (int, Decimal):
        if MIN_INT <= value <= MAX_INT and int(value) == value:
            return int(value)
    if t == FLOAT and kind in (int, float, Decimal):
        number = float(value)
        if math.isfinite(number):
            return number
    if t.name == "List" and t.item and kind is list:
        return [validate(v, t.item, records, f"{path}[{i}]") for i, v in enumerate(value)]
    if t.name in records and kind is dict:
        fields = records[t.name]
        for key in value:
            if key not in fields:
                raise ValueError(f"{path}: unexpected field {ascii(key)} in {t}")
        result = {}
        for name, field in fields.items():
            if name not in value:
                raise ValueError(f"{path}.{name}: required field is missing")
            result[name] = validate(value[name], field, records, f"{path}.{name}")
        return result
    raise ValueError(f"{path}: expected {t}")


def encode(value: Any) -> str:
    return json.dumps(value, ensure_ascii=False, allow_nan=False, separators=(",", ":"))


def schema(target: Type, records: Records) -> dict:
    """Emit just the reachable record graph, including recursive references."""
    definitions: dict[str, dict] = {}

    def visit(t: Type) -> dict:
        if t == INT:
            return {"type": "integer", "minimum": MIN_INT, "maximum": MAX_INT}
        if t in PRIMITIVES:
            return {"type": {BOOL: "boolean", FLOAT: "number", STR: "string"}[t]}
        if t.item:
            return {"type": "array", "items": visit(t.item)}
        if t.name not in definitions:
            definitions[t.name] = {}
            fields = records[t.name]
            definitions[t.name] = {
                "type": "object",
                "properties": {key: visit(field) for key, field in fields.items()},
                "required": list(fields),
                "additionalProperties": False,
            }
        return {"$ref": f"#/$defs/{t.name}"}

    return {
        "$schema": "https://json-schema.org/draft/2020-12/schema",
        **visit(target),
        "$defs": definitions,
    }
