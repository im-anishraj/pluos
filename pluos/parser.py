"""Recursive descent for declarations and statements, precedence climbing for expressions."""

import json
import math

from . import model as m
from .diagnostics import Diagnostic
from .lexer import Token, lex

PRECEDENCE = {
    "|>": 1,
    "or": 2,
    "and": 3,
    "==": 4,
    "!=": 4,
    "<": 5,
    "<=": 5,
    ">": 5,
    ">=": 5,
    "+": 6,
    "-": 6,
    "*": 7,
    "/": 7,
    "%": 7,
}


class Parser:
    def __init__(self, source: str, file: str):
        self.tokens = lex(source, file)
        self.index = 0

    @property
    def token(self) -> Token:
        return self.tokens[self.index]

    def take(self, kind: str) -> bool:
        if self.token.kind != kind:
            return False
        self.index += 1
        return True

    def expect(self, kind: str) -> Token:
        token = self.token
        if not self.take(kind):
            label = {"id": "an identifier", "end": "end of input"}.get(kind, repr(kind))
            raise Diagnostic(token.at, "E103", f"expected {label}, found {token.text!r}")
        return token

    def name(self) -> str:
        return self.expect("id").text

    def string(self) -> str:
        return json.loads(self.expect("string").text)

    def type(self) -> m.Type:
        name = self.name()
        if not self.take("["):
            return m.Type(name)
        inner = self.type()
        self.expect("]")
        return m.Type(name, inner)

    def fields(self, end: str) -> dict[str, m.Type]:
        types: dict[str, m.Type] = {}
        while self.token.kind != end:
            field = self.expect("id")
            if field.text in types:
                raise Diagnostic(field.at, "E104", f"duplicate name '{field.text}'")
            self.expect(":")
            types[field.text] = self.type()
            if not self.take(","):
                break
        self.expect(end)
        return types

    def declarations(self) -> list[m.Declaration]:
        declarations: list[m.Declaration] = []
        while self.token.kind != "end":
            declarations.append(self.declaration())
            self.take(";")
        return declarations

    def declaration(self) -> m.Declaration:
        at = self.token.at
        if self.take("use"):
            return m.Use(at, self.string())
        if self.take("record"):
            name = self.name()
            self.expect("{")
            return m.Record(at, name, self.fields("}"))
        if self.take("test"):
            title = self.string()
            if not title.strip() or not title.isprintable():
                raise Diagnostic(at, "E105", "expected a printable test name")
            return m.Function(at, ":" + title, {}, m.UNIT, frozenset(), self.block())

        external = self.take("extern")
        self.expect("fn")
        name = self.name()
        self.expect("(")
        params = self.fields(")")
        result = self.type() if self.take("->") else m.UNIT
        if external:
            self.expect("=")
            return m.Function(at, name, params, result, frozenset({"python"}), [], self.string())
        effects = set()
        if self.take("uses"):
            while True:
                effect = self.expect("id")
                if effect.text not in {"io", "python"} or effect.text in effects:
                    raise Diagnostic(
                        effect.at, "E106", f"unknown or repeated effect '{effect.text}'"
                    )
                effects.add(effect.text)
                if not self.take(","):
                    break
        return m.Function(at, name, params, result, frozenset(effects), self.block())

    def block(self) -> m.Block:
        self.expect("{")
        body = []
        while not self.take("}"):
            if self.token.kind == "end":
                self.expect("}")
            body.append(self.statement())
            self.take(";")
        return body

    def statement(self) -> m.Stmt:
        token = self.token
        at = token.at
        if self.take("let") or self.take("var"):
            name = self.name()
            annotation = self.type() if self.take(":") else None
            self.expect("=")
            return m.Bind(at, name, annotation, self.expr(), token.kind == "var")
        if self.take("return"):
            return m.Return(at, self.expr())
        if self.take("if"):
            condition = self.expr()
            yes = self.block()
            no = []
            if self.take("else"):
                no = [self.statement()] if self.token.kind == "if" else self.block()
            return m.If(at, condition, yes, no)
        if self.take("while"):
            return m.While(at, self.expr(), self.block())
        if self.take("for"):
            name = self.name()
            self.expect("in")
            return m.For(at, name, self.expr(), self.block())
        if self.take("match"):
            value = self.expr()
            self.expect("{")
            arms: dict[str, tuple[str, m.Block]] = {}
            while not self.take("}"):
                tag = self.expect("id")
                if tag.text not in {"ok", "err"} or tag.text in arms:
                    raise Diagnostic(tag.at, "E107", "expected one ok arm and one err arm")
                self.expect("(")
                binding = self.name()
                self.expect(")")
                self.expect("=>")
                arms[tag.text] = (binding, self.block())
                self.take(",")
            if len(arms) != 2:
                raise Diagnostic(at, "E107", "a match must handle both ok and err")
            return m.Match(at, value, arms)
        if token.kind == "id" and self.tokens[self.index + 1].kind == "=":
            self.index += 2
            return m.Assign(at, token.text, self.expr())
        return m.Discard(at, self.expr())

    def expr(self, minimum: int = 1) -> m.Expr:
        left = self.atom()
        while True:
            op = self.token
            if self.take("."):
                left = m.Field(op.at, left, self.name())
            elif self.take("?"):
                left = m.Unary(op.at, "?", left)
            elif (priority := PRECEDENCE.get(op.kind, 0)) >= minimum:
                self.index += 1
                if op.kind == "|>":
                    name = self.expect("id")
                    left = self.call(name, left)
                else:
                    left = m.Binary(op.at, left, op.kind, self.expr(priority + 1))
            else:
                return left

    def atom(self) -> m.Expr:
        token = self.token
        at = token.at
        if self.take("("):
            value = self.expr()
            self.expect(")")
            return value
        if self.take("-") or self.take("not"):
            return m.Unary(at, token.kind, self.expr(8))
        if self.take("["):
            if self.take("]"):
                return m.Sequence(at, [])
            first = self.expr()
            if self.take("for"):
                name = self.name()
                self.expect("in")
                iterable = self.expr()
                condition = self.expr() if self.take("if") else None
                self.expect("]")
                return m.Comprehension(at, first, name, iterable, condition)
            items = [first]
            while self.take(",") and self.token.kind != "]":
                items.append(self.expr())
            self.expect("]")
            return m.Sequence(at, items)
        if token.kind == "string":
            return m.Literal(at, self.string())
        if self.take("number"):
            if any(c in token.text for c in ".eE"):
                number = float(token.text)
                if not math.isfinite(number):
                    raise Diagnostic(at, "E108", "Float must be finite")
                return m.Literal(at, number)
            digits = token.text.lstrip("0") or "0"
            if len(digits) > 19:
                raise Diagnostic(at, "E108", "Int exceeds 64 bits")
            return m.Literal(at, int(digits))
        if self.take("true") or self.take("false"):
            return m.Literal(at, token.kind == "true")
        if self.take("unit"):
            return m.Literal(at, None)
        if self.take("id"):
            if self.token.kind == "(" or (token.text == "decode" and self.token.kind == "["):
                return self.call(token)
            return m.Name(at, token.text)
        raise Diagnostic(at, "E109", f"expected an expression, found {token.text!r}")

    def call(self, name: Token, piped: m.Expr | None = None) -> m.Call:
        target = None
        if name.text == "decode":
            self.expect("[")
            target = self.type()
            self.expect("]")
        self.expect("(")
        args = [] if piped is None else [piped]
        labels: list[str] = []
        while self.token.kind != ")":
            if self.token.kind == "id" and self.tokens[self.index + 1].kind == ":":
                field = self.expect("id")
                self.expect(":")
                if field.text in labels:
                    raise Diagnostic(field.at, "E104", f"duplicate argument '{field.text}'")
                labels.append(field.text)
            args.append(self.expr())
            if not self.take(","):
                break
        self.expect(")")
        if labels and len(labels) != len(args):
            raise Diagnostic(name.at, "E110", "cannot mix named and positional arguments")
        return m.Call(name.at, name.text, args, labels, target)
