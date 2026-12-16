"""Resolve declarations, check types and effects, and emit stack instructions."""

from dataclasses import dataclass
from difflib import get_close_matches
from typing import Any

from . import model as m
from .bytecode import Instruction, Program, Routine
from .data import MAX_INT, MIN_INT, is_data
from .diagnostics import Diagnostic, Location
from .intrinsics import BUILTINS, FIXED, infer
from .model import BOOL, FLOAT, INT, STR, UNIT, Type


def result(t: Type) -> Type:
    return Type("Result", t)


def valid(t: Type, records: m.Records) -> bool:
    if t.name == "Result" and t.item:
        t = t.item
    return t == UNIT or is_data(t, records)


def unknown(at: Location, kind: str, name: str, choices) -> Diagnostic:
    similar = get_close_matches(name, sorted(choices), n=1)
    hint = f"did you mean '{similar[0]}'?" if similar else ""
    return Diagnostic(at, "E201", f"unknown {kind} '{name}'", hint)


def compile_declarations(declarations: list[m.Declaration]) -> Program:
    records: m.Records = {}
    functions: dict[str, m.Function] = {}
    used = BUILTINS | {"Int", "Str", "Bool", "Float", "Unit", "List", "Result"}
    for decl in declarations:
        if isinstance(decl, m.Use):
            raise Diagnostic(decl.at, "E202", "unresolved source dependency")
        if decl.name in used:
            raise Diagnostic(decl.at, "E203", f"duplicate or reserved name '{decl.name}'")
        used.add(decl.name)
        if isinstance(decl, m.Record):
            records[decl.name] = decl.fields
        else:
            functions[decl.name] = decl

    for decl in declarations:
        if isinstance(decl, m.Record):
            for field, t in decl.fields.items():
                if not is_data(t, records):
                    raise Diagnostic(decl.at, "E204", f"invalid field type {t} for '{field}'")
    for fn in functions.values():
        for t in [*fn.params.values(), fn.result]:
            if not valid(t, records):
                raise Diagnostic(fn.at, "E204", f"invalid type {t} in '{fn.name}'")
        if fn.name == "main" and (
            fn.params or fn.result not in (UNIT, result(UNIT)) or fn.external is not None
        ):
            raise Diagnostic(
                fn.at, "E205", "main must take no arguments and return Unit or Result[Unit]"
            )
        if fn.external is not None:
            parts = fn.external.split(".")
            if len(parts) < 2 or not all(p.isidentifier() for p in parts):
                raise Diagnostic(fn.at, "E206", "expected a dotted Python path such as 'math.sqrt'")
            if not (
                fn.result.name == "Result"
                and fn.result.item
                and is_data(fn.result.item, records)
                and all(is_data(t, records) for t in fn.params.values())
            ):
                raise Diagnostic(
                    fn.at, "E206", "extern functions take data and return Result[Data]"
                )

    return Program(
        records, {name: Emitter(records, functions, fn).compile() for name, fn in functions.items()}
    )


@dataclass(frozen=True)
class Local:
    type: Type
    mutable: bool = False


class Emitter:
    def __init__(self, records: m.Records, functions: dict[str, m.Function], fn: m.Function):
        self.records = records
        self.functions = functions
        self.fn = fn
        self.locals = {name: Local(t) for name, t in fn.params.items()}
        self.code: list[Instruction] = []

    def emit(self, at: Location, op: str, arg: Any = None) -> int:
        self.code.append((op, arg, at.line, at.column))
        return len(self.code) - 1

    def patch(self, index: int) -> None:
        op, _, line, column = self.code[index]
        self.code[index] = (op, len(self.code), line, column)

    def compile(self) -> Routine:
        fn = self.fn
        if fn.external is None and not self.block(fn.body):
            if fn.result != UNIT:
                raise Diagnostic(
                    fn.at, "E207", f"'{fn.name}' must return {fn.result} on every path"
                )
            self.emit(fn.at, "CONST")
            self.emit(fn.at, "RETURN")
        return Routine(fn.at.file, list(fn.params), self.code, fn.external, fn.result)

    def bind(self, at: Location, name: str, t: Type, mutable: bool = False) -> None:
        if name in self.locals:
            raise Diagnostic(at, "E203", f"'{name}' is already bound in this scope")
        self.locals[name] = Local(t, mutable)
        self.emit(at, "SET", name)

    def local(self, at: Location, name: str) -> Local:
        if name not in self.locals:
            raise unknown(at, "binding", name, self.locals)
        return self.locals[name]

    def block(self, body: m.Block) -> bool:
        outer = self.locals.copy()
        returns = False
        for stmt in body:
            if returns:
                raise Diagnostic(stmt.at, "E208", "unreachable statement")
            returns = self.statement(stmt)
        self.locals = outer
        return returns

    def begin_for(self, at: Location, name: str, iterable: m.Expr) -> int:
        collection = self.expr(iterable)
        if collection.name != "List" or not collection.item:
            raise Diagnostic(iterable.at, "E209", f"expected a List, found {collection}")
        self.emit(at, "ITER")
        head = self.emit(at, "NEXT")
        self.bind(at, name, collection.item)
        return head

    def end_for(self, at: Location, name: str, head: int) -> None:
        self.emit(at, "JUMP", head)
        self.patch(head)
        del self.locals[name]

    def statement(self, stmt: m.Stmt) -> bool:
        at = stmt.at
        if isinstance(stmt, m.Bind):
            if stmt.annotation and not valid(stmt.annotation, self.records):
                raise Diagnostic(at, "E204", f"invalid type {stmt.annotation}")
            t = self.expr(stmt.value, stmt.annotation)
            self.bind(at, stmt.name, t, stmt.mutable)
        elif isinstance(stmt, m.Assign):
            local = self.local(at, stmt.name)
            if not local.mutable:
                raise Diagnostic(
                    at, "E210", f"'{stmt.name}' is immutable", "declare it with var to reassign it"
                )
            self.expr(stmt.value, local.type)
            self.emit(at, "SET", stmt.name)
        elif isinstance(stmt, m.Discard):
            t = self.expr(stmt.value)
            if t != UNIT:
                hint = (
                    "use match or propagate with ?"
                    if t.name == "Result"
                    else "bind the value with let"
                )
                raise Diagnostic(at, "E211", f"discarded {t} value", hint)
            self.emit(at, "POP")
        elif isinstance(stmt, m.Return):
            self.expr(stmt.value, self.fn.result)
            self.emit(at, "RETURN")
            return True
        elif isinstance(stmt, m.If):
            self.expr(stmt.condition, BOOL)
            no = self.emit(at, "FALSE")
            yes_returns = self.block(stmt.yes)
            end = self.emit(at, "JUMP")
            self.patch(no)
            no_returns = self.block(stmt.no)
            self.patch(end)
            return yes_returns and no_returns
        elif isinstance(stmt, m.While):
            head = len(self.code)
            self.expr(stmt.condition, BOOL)
            end = self.emit(at, "FALSE")
            self.block(stmt.body)
            self.emit(at, "JUMP", head)
            self.patch(end)
        elif isinstance(stmt, m.For):
            head = self.begin_for(at, stmt.name, stmt.iterable)
            self.block(stmt.body)
            self.end_for(at, stmt.name, head)
        elif isinstance(stmt, m.Match):
            t = self.expr(stmt.value)
            if t.name != "Result" or not t.item:
                raise Diagnostic(at, "E212", f"match expects a Result, found {t}")
            error = self.emit(at, "MATCH")
            yes_returns = self.arm(at, stmt.arms["ok"], t.item)
            end = self.emit(at, "JUMP")
            self.patch(error)
            no_returns = self.arm(at, stmt.arms["err"], STR)
            self.patch(end)
            return yes_returns and no_returns
        return False

    def arm(self, at: Location, arm: tuple[str, m.Block], t: Type) -> bool:
        name, body = arm
        self.bind(at, name, t)
        returns = self.block(body)
        del self.locals[name]
        return returns

    def expr(self, e: m.Expr, expected: Type | None = None) -> Type:
        actual = self.lower(e, expected)
        if expected and actual != expected:
            raise Diagnostic(e.at, "E213", f"expected {expected}, found {actual}")
        return actual

    def lower(self, e: m.Expr, expected: Type | None) -> Type:
        at = e.at
        if isinstance(e, m.Literal):
            if type(e.value) is int and e.value > MAX_INT:
                raise Diagnostic(at, "E108", "Int exceeds 64 bits")
            self.emit(at, "CONST", e.value)
            return {str: STR, int: INT, float: FLOAT, bool: BOOL, type(None): UNIT}[type(e.value)]
        if isinstance(e, m.Name):
            self.emit(at, "GET", e.name)
            return self.local(at, e.name).type
        if isinstance(e, m.Field):
            record = self.expr(e.value)
            fields = self.records.get(record.name, {})
            if e.name not in fields:
                raise unknown(at, f"field on {record}", e.name, fields)
            self.emit(at, "FIELD", e.name)
            return fields[e.name]
        if isinstance(e, m.Unary):
            if (
                e.op == "-"
                and isinstance(e.value, m.Literal)
                and type(e.value.value) is int
                and e.value.value == -MIN_INT
            ):
                self.emit(at, "CONST", MIN_INT)
                return INT
            t = self.expr(e.value)
            if e.op == "?":
                if t.name != "Result" or not t.item or self.fn.result.name != "Result":
                    raise Diagnostic(
                        at, "E214", "? needs a Result value and a Result-returning function"
                    )
                self.emit(at, "TRY")
                return t.item
            if (e.op == "not" and t != BOOL) or (e.op == "-" and t not in (INT, FLOAT)):
                raise Diagnostic(at, "E215", f"cannot apply {e.op} to {t}")
            self.emit(at, "UNARY", e.op)
            return t
        if isinstance(e, m.Binary):
            return self.binary(e)
        if isinstance(e, m.Call):
            return self.call(e, expected)
        item = expected.item if expected and expected.name == "List" else None
        if isinstance(e, m.Sequence):
            for element in e.items:
                item = self.expr(element, item)
            self.emit(at, "LIST", len(e.items))
        elif isinstance(e, m.Comprehension):
            self.emit(at, "LIST", 0)
            head = self.begin_for(at, e.name, e.iterable)
            if e.condition:
                self.expr(e.condition, BOOL)
                self.emit(at, "FALSE", head)
            item = self.expr(e.value, item)
            self.emit(at, "COLLECT")
            self.end_for(at, e.name, head)
        if item is None or not is_data(item, self.records):
            raise Diagnostic(
                at,
                "E216",
                "lists need a data element type",
                "annotate an empty list, e.g. let xs: List[Int] = []",
            )
        return Type("List", item)

    def binary(self, e: m.Binary) -> Type:
        op = e.op
        if op in ("and", "or"):
            self.expr(e.left, BOOL)
            skip = self.emit(e.at, op.upper())
            self.expr(e.right, BOOL)
            self.patch(skip)
            return BOOL
        t = self.expr(e.left)
        self.expr(e.right, t)
        self.emit(e.at, "BINARY", op)
        if op in ("==", "!="):
            return BOOL
        if op in ("<", "<=", ">", ">=") and t in (INT, FLOAT, STR):
            return BOOL
        if op == "+" and (t == STR or t.name == "List"):
            return t
        if t in (INT, FLOAT) and op in ("+", "-", "*", "/", "%"):
            return FLOAT if op == "/" else t
        raise Diagnostic(e.at, "E215", f"cannot apply {op} to {t}")

    def require(self, at: Location, effects: set[str] | frozenset[str]) -> None:
        missing = effects - self.fn.effects
        if missing:
            hint = (
                "tests must be pure"
                if self.fn.name.startswith(":")
                else "add 'uses "
                + ", ".join(sorted(effects | self.fn.effects))
                + "' to the signature"
            )
            raise Diagnostic(at, "E217", "undeclared effect: " + ", ".join(sorted(missing)), hint)

    def call(self, e: m.Call, expected: Type | None) -> Type:
        at, name = e.at, e.name

        def arity(count: int) -> None:
            if len(e.args) != count:
                raise Diagnostic(
                    at, "E219", f"'{name}' expects {count} arguments, got {len(e.args)}"
                )

        if name in self.records:
            fields = self.records[name]
            if set(fields) != set(e.labels) or len(e.args) != len(fields):
                raise Diagnostic(at, "E220", f"'{name}' requires named fields: {', '.join(fields)}")
            for label, arg in zip(e.labels, e.args):
                self.expr(arg, fields[label])
            self.emit(at, "RECORD", e.labels)
            return Type(name)
        if e.labels:
            raise Diagnostic(at, "E220", "only record constructors accept named arguments")
        if name in self.functions:
            fn = self.functions[name]
            self.require(at, fn.effects)
            arity(len(fn.params))
            for arg, t in zip(e.args, fn.params.values()):
                self.expr(arg, t)
            self.emit(at, "CALL", (name, len(e.args)))
            return fn.result
        if name not in BUILTINS:
            raise unknown(
                at, "function", name, self.functions.keys() | self.records.keys() | BUILTINS
            )
        if name in ("read", "print"):
            self.require(at, {"io"})
        if name in FIXED:
            params, output = FIXED[name]
            arity(len(params))
            for arg, t in zip(e.args, params):
                self.expr(arg, t)
        elif name == "decode":
            arity(1)
            if not e.target or not is_data(e.target, self.records):
                raise Diagnostic(at, "E204", f"invalid decode target {e.target}")
            self.expr(e.args[0], STR)
            self.emit(at, "DECODE", str(e.target))
            return result(e.target)
        elif name in ("ok", "err"):
            arity(1)
            inner = expected.item if expected and expected.name == "Result" else None
            if name == "err":
                if not inner:
                    raise Diagnostic(at, "E221", "err needs an expected Result type")
                self.expr(e.args[0], STR)
            else:
                inner = self.expr(e.args[0], inner)
                if inner.name == "Result":
                    raise Diagnostic(at, "E221", "nested Results are not supported")
            output = result(inner)
        else:
            arity(2 if name in ("at", "append") else 1)
            arg_types = [self.expr(arg) for arg in e.args]
            output = infer(name, arg_types, at, self.records)
            if name == "sum" and output == FLOAT:
                name = "sum_float"
        self.emit(at, "BUILTIN", (name, len(e.args)))
        return output
