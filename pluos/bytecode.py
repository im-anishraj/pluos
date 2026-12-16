"""Portable, JSON-serializable stack machine code."""

from dataclasses import dataclass
from typing import Any

from .model import Records, Type

Instruction = tuple[str, Any, int, int]


@dataclass
class Routine:
    file: str
    params: list[str]
    code: list[Instruction]
    external: str | None
    result: Type


@dataclass
class Program:
    records: Records
    routines: dict[str, Routine]

    def pack(self) -> dict:
        return {
            "records": {
                name: {k: str(t) for k, t in fields.items()}
                for name, fields in self.records.items()
            },
            "routines": {
                name: {**vars(routine), "result": str(routine.result)}
                for name, routine in self.routines.items()
            },
        }

    @classmethod
    def unpack(cls, raw: dict) -> "Program":
        records = {
            name: {k: Type.unpack(v) for k, v in fields.items()}
            for name, fields in raw["records"].items()
        }
        routines = {
            name: Routine(**{**r, "result": Type.unpack(r["result"])})
            for name, r in raw["routines"].items()
        }
        return cls(records, routines)
