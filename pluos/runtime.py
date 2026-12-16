"""PLUOS bytecode interpreter. No source parser or compiler is needed at runtime."""

import copy
import importlib
import math
import operator
import re
from dataclasses import dataclass
from typing import Any, TextIO

from .bytecode import Program, Routine
from .data import MAX_INT, MIN_INT, decode, encode, validate
from .diagnostics import Diagnostic, Location
from .model import Type

BINARY = {
    "+": operator.add,
    "-": operator.sub,
    "*": operator.mul,
    "/": operator.truediv,
    "%": operator.mod,
    "==": operator.eq,
    "!=": operator.ne,
    "<": operator.lt,
    "<=": operator.le,
    ">": operator.gt,
    ">=": operator.ge,
}


@dataclass(frozen=True)
class Result:
    success: bool
    value: Any


def checked(value: Any) -> Any:
    if type(value) is int and not MIN_INT <= value <= MAX_INT:
        raise OverflowError("Int overflow")
    if type(value) is float and not math.isfinite(value):
        raise OverflowError("non-finite Float")
    return value


def show(value: Any) -> str:
    return value if isinstance(value, str) else encode(value)


def pop_args(stack: list, count: int) -> list:
    if not count:
        return []
    values = stack[-count:]
    del stack[-count:]
    return values


class VM:
    def __init__(
        self,
        program: Program,
        stdin: TextIO,
        stdout: TextIO,
        allow_python: frozenset[str] = frozenset(),
        steps: int | None = None,
    ):
        self.program = program
        self.stdin = stdin
        self.stdout = stdout
        self.allow_python = allow_python
        self.remaining = steps

    def foreign(self, fn: Routine, args: list, at: Location) -> Result:
        path = fn.external
        assert path and fn.result.item
        if path not in self.allow_python:
            raise Diagnostic(
                at,
                "E303",
                f"Python call '{path}' denied",
                "only for trusted code, pass --allow-python " + path,
            )
        module, symbol = path.rsplit(".", 1)
        try:
            func = getattr(importlib.import_module(module), symbol)
            value = func(*copy.deepcopy(args))
            return Result(True, validate(value, fn.result.item, self.program.records))
        except Exception as exc:
            return Result(False, f"{path}: {exc}")

    def builtin(self, name: str, args: list, at: Location) -> Any:
        if name == "read":
            try:
                return Result(True, self.stdin.read())
            except (OSError, UnicodeError) as exc:
                return Result(False, str(exc))
        x = args[0]
        match name:
            case "print":
                print(show(x), file=self.stdout)
                return None
            case "assert":
                if not x:
                    raise Diagnostic(at, "E304", "assertion failed")
                return None
            case "ok" | "err":
                return Result(name == "ok", x)
            case "show":
                return show(x)
            case "encode":
                return encode(x)
            case "trim":
                return x.strip()
            case "upper":
                return x.upper()
            case "lower":
                return x.lower()
            case "lines":
                return x.splitlines()
            case "split":
                if not args[1]:
                    return Result(False, "empty separator")
                return Result(True, x.split(args[1]))
            case "join":
                return args[1].join(x)
            case "parse_int":
                if re.fullmatch(r"[+-]?[0-9]+", x):
                    digits = x.lstrip("+-0") or "0"
                    if len(digits) <= 19:
                        number = int(digits) * (-1 if x.startswith("-") else 1)
                        if MIN_INT <= number <= MAX_INT:
                            return Result(True, number)
                return Result(False, "invalid Int")
            case "to_float":
                return float(x)
            case "range":
                if x > 1_000_000:
                    raise Diagnostic(at, "E305", "range exceeds 1,000,000 elements")
                return list(range(x))
            case "len":
                return len(x)
            case "at":
                i = args[1]
                if 0 <= i < len(x):
                    return Result(True, x[i])
                return Result(False, f"index {i} outside list of length {len(x)}")
            case "append":
                return [*x, args[1]]
            case "sum" | "sum_float":
                total: int | float = 0.0 if name == "sum_float" else 0
                for item in x:
                    total = checked(total + item)
                return total
        raise AssertionError(f"invalid builtin {name}")

    def run(self, name: str = "main") -> Any:
        """Enter a compiled, zero-argument routine."""
        routine = self.program.routines[name]
        if routine.params or routine.external:
            raise ValueError("entry point must be a PLUOS function with no parameters")
        return self.execute(routine, [], 0)

    def execute(self, fn: Routine, args: list, depth: int) -> Any:
        stack: list[Any] = []
        bindings = dict(zip(fn.params, args))
        pc = 0
        while True:
            op, arg, line, col = fn.code[pc]
            pc += 1
            at = Location(fn.file, line, col)
            if self.remaining is not None:
                if self.remaining <= 0:
                    raise Diagnostic(at, "E305", "instruction limit reached")
                self.remaining -= 1
            try:
                match op:
                    case "CONST":
                        stack.append(arg)
                    case "GET":
                        stack.append(bindings[arg])
                    case "SET":
                        bindings[arg] = stack.pop()
                    case "POP":
                        stack.pop()
                    case "BINARY":
                        b, a = stack.pop(), stack.pop()
                        stack.append(checked(BINARY[arg](a, b)))
                    case "UNARY":
                        x = stack.pop()
                        stack.append(checked(-x) if arg == "-" else not x)
                    case "LIST":
                        stack.append(pop_args(stack, arg))
                    case "RECORD":
                        stack.append(dict(zip(arg, pop_args(stack, len(arg)))))
                    case "FIELD":
                        stack.append(stack.pop()[arg])
                    case "ITER":
                        stack.append(iter(stack.pop()))
                    case "NEXT":
                        try:
                            stack.append(next(stack[-1]))
                        except StopIteration:
                            stack.pop()
                            pc = arg
                    case "COLLECT":
                        # The comprehension's output list sits below its iterator.
                        value = stack.pop()
                        stack[-2].append(value)
                    case "JUMP":
                        pc = arg
                    case "FALSE":
                        if not stack.pop():
                            pc = arg
                    case "AND" | "OR":
                        if stack[-1] == (op == "OR"):
                            pc = arg
                        else:
                            stack.pop()
                    case "TRY" | "MATCH":
                        outcome = stack.pop()
                        if not outcome.success:
                            if op == "TRY":
                                return outcome
                            pc = arg
                        stack.append(outcome.value)
                    case "DECODE":
                        try:
                            value = decode(stack.pop(), Type.unpack(arg), self.program.records)
                            stack.append(Result(True, value))
                        except ValueError as error:
                            stack.append(Result(False, str(error)))
                    case "BUILTIN":
                        builtin, count = arg
                        stack.append(self.builtin(builtin, pop_args(stack, count), at))
                    case "CALL":
                        target, count = arg
                        callee = self.program.routines[target]
                        values = pop_args(stack, count)
                        if depth >= 255:
                            raise Diagnostic(at, "E305", "call depth exceeds 256")
                        if callee.external:
                            stack.append(self.foreign(callee, values, at))
                        else:
                            stack.append(self.execute(callee, values, depth + 1))
                    case "RETURN":
                        return stack.pop()
                    case _:
                        raise AssertionError(f"invalid opcode {op}")
            except (ArithmeticError, OSError, UnicodeError, RecursionError) as exc:
                raise Diagnostic(at, "E301", str(exc)) from None
