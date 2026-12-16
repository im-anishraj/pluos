# PLUOS 0.1 language specification

This document defines the experimental source language. The [standard library](library.md) is part of the definition. VM instructions, implementation language, file layout inside an archive and internal object representations may change independently.

## 1. Source and programs

A program starts at a UTF-8 `.plu` file. A directory selects its `main.plu`. An initial UTF-8 BOM is permitted. Spaces, tabs, CR, LF and `//` comments to the end of the line separate tokens. Newlines have no syntactic meaning. A single semicolon may follow a declaration or a statement.

Identifiers match `[A-Za-z_][A-Za-z_0-9]*` and are case-sensitive. Reserved words are `use fn record extern uses test if else for in while match return let var true false unit and or not`. A string uses JSON double quotes and escapes and must contain Unicode scalar values. A number begins with one or more decimal digits. It may have a decimal point followed by digits and an exponent of the form `e` or `E`, optional sign and digits. A point or exponent makes it a `Float`. A leading minus is a unary operator.

The grammar uses braces for repetition, brackets for optional parts and quoted strings for terminals. Comma-separated lists of fields, parameters, arguments and elements allow a final comma.

```text
program     = { declaration [ ";" ] } EOF
declaration = "use" string
            | "record" name "{" [ fields ] "}"
            | "fn" signature [ "uses" name { "," name } ] block
            | "extern" "fn" signature "=" string
            | "test" string block
signature   = name "(" [ fields ] ")" [ "->" type ]
fields      = name ":" type { "," name ":" type }
type        = name [ "[" type "]" ]
block       = "{" { statement [ ";" ] } "}"
statement   = ("let" | "var") name [ ":" type ] "=" expr
            | name "=" expr | "return" expr | expr
            | conditional | "while" expr block | "for" name "in" expr block
            | "match" expr "{" arm [ "," ] arm [ "," ] "}"
conditional = "if" expr block [ "else" (block | conditional) ]
arm         = ("ok" | "err") "(" name ")" "=>" block
```

`use "part.plu"` resolves relative to the importing file. The resolved path must stay under the entry file's directory. Absolute paths and import cycles are errors. Each file contributes its declarations once, in source order with depth-first inclusion. All files share one namespace for record and function names. Forward references and recursive calls are legal. Top-level names cannot duplicate built-in functions or type names.

A library may omit `main`. An executable defines one ordinary `fn main()` returning `Unit` or `Result[Unit]`. The runtime calls it once as the entry point. An unhandled `err` there prints an error to stderr and fails the process. The checker examines every declaration, including unused functions and tests.

## 2. Values and bindings

| Type | Values and rules |
| --- | --- |
| `Int` | Signed 64-bit integers from −2⁶³ to 2⁶³−1. The minimum value can be written as `-9223372036854775808`. |
| `Float` | Finite binary64 numbers. |
| `Bool` | `true` or `false`. Conditions require `Bool`. |
| `Str` | Immutable Unicode scalar sequences. |
| `Unit` | The single value `unit`. A missing return annotation means `Unit`. |
| `List[T]` | An immutable, ordered list of elements of the same data type. |
| A record name | A nominal type with a fixed set of named data fields. |
| `Result[T]` | Either `ok(value)` of type `T` or `err(message)` with a `Str` message. |

A **data type** is a primitive other than `Unit`, a record or a list of data. A result may contain data or `Unit`. Results cannot be nested directly or placed inside lists or records. There is no null value or implicit conversion between types.

A `let` creates an immutable binding. A `var` allows later assignment of the same type. A definition checks its initializer before introducing the name. An annotation supplies the expected type, otherwise the binding takes the initializer's type. A local name cannot hide an active local or parameter. Blocks, loops and match arms have lexical scope. Reassigning an outer `var` persists after a block exits.

Record construction requires each field exactly once by name. Empty records use `Name()`. Two records with distinct declared names have distinct types even when their fields agree. Field access uses a dot. Field assignment is unsupported.

## 3. Expressions

```text
expr         = prefix { binary prefix | "|>" call }
prefix       = ("-" | "not") prefix | primary { "." name | "?" }
primary      = number | string | "unit" | "true" | "false" | name
             | call | "(" expr ")" | list
call         = name "(" [ arguments ] ")"
             | "decode" "[" type "]" "(" [ arguments ] ")"
arguments    = argument { "," argument }
argument     = [ name ":" ] expr
list         = "[" "]" | "[" expr { "," expr } "]"
             | "[" expr "for" name "in" expr [ "if" expr ] "]"
```

Postfix `.` and `?` may also follow a pipeline's call. Precedence, strongest first, resolves the expression grammar.

| Operators | Rule |
| --- | --- |
| `.` and `?` | Field access and result propagation, left to right |
| unary `-` and `not` | Numeric negation or boolean complement, right to left |
| `* / %` | Numeric operations |
| `+ -` | Numeric operations, plus concatenation for like strings or lists |
| `< <= > >=` | Order numbers of the same type or compare strings by scalar value |
| `== !=` | Equal types only. Lists, records and results compare structurally. Record field order is irrelevant. |
| `and` | Evaluate the right operand only when the left is true |
| `or` | Evaluate the right operand only when the left is false |
| `\|>` | Pass the left value as argument one of the call on the right |

Binary operators associate left. Evaluation proceeds from left to right, including arguments and record initializers in written order. `x |> f(y)` means `f(x, y)`. Each operand is evaluated once. A function uses positional arguments. Only a record uses named arguments.

Arithmetic requires matching operand types. Division always produces `Float`. Remainder uses the sign of the divisor. Integer overflow, non-finite float results and division or remainder by zero stop execution with a runtime diagnostic. Operations on `Int` otherwise preserve exact values.

The first element determines a list's type when no expected type exists. An empty list needs context such as `let names: List[Str] = []`. A comprehension evaluates its source list once, binds each element in order, evaluates any predicate and appends the expression value for each accepted element. Only the predicate and output expression see the loop binding.

## 4. Control flow and failure

An expression used as a statement must yield `Unit`. In particular, using a result-returning call as a standalone statement is an error. An unused local holding a result is currently permitted.

`if` selects one branch. `while` reevaluates the condition before each iteration. `for` evaluates the list once and visits all elements in order. A loop binding is immutable. `return expr` exits the current function immediately. A `Unit` function can fall through. Other functions must explicitly return along every path. A loop alone cannot prove a return. Statements after an unconditional return are errors.

`ok(x)` infers the successful type from `x`. `err(s)` needs an expected result type from the surrounding context. A match must cover both `ok` and `err` exactly once, in either order. Only the matching block runs. `value?` unwraps success and returns an error immediately from the enclosing function on failure. Both the operand and the enclosing return type must be results. Their successful types may differ.

## 5. Effects, foreign calls and tests

Functions without `uses` have no declared external effects. A caller must declare at least the effects of every callee, even on paths never taken. The known effects are `io` for standard streams and `python` for foreign functions. Effects describe external access. An effect-free function can still fail an assertion or loop forever.

An external declaration names a Python module and attribute, takes data parameters and returns `Result[T]` for a data type `T`. It implicitly requires `python`. The runtime checks an exact callable grant before importing a module. It passes copies of lists and records as Python lists and dictionaries. Python exceptions derived from `Exception` and invalid return shapes become errors. An absent grant stops execution. See [host trust](../SECURITY.md).

A test has a unique printable, nonblank title and an effect-free `Unit` body. Running tests executes each reachable test once with a new VM. A runtime fault fails that test and later tests still run. Normal execution never invokes test bodies.

## 6. Data interchange

`decode[T]` validates one complete JSON value against a data type. All record fields are required. Extra or duplicated keys fail. Lists validate every element recursively. Strings, booleans and numbers are distinct. An `Int` accepts a mathematically integral JSON number within range, including `1.0`. A `Float` converts a JSON number to binary64 and rejects non-finite results. JSON null, nonstandard numeric constants and unpaired surrogates fail.

The schema command emits JSON Schema draft 2020-12 with reachable record definitions and references. It expresses the integer range, required properties and closed records. It cannot express parser limits, duplicate input keys, finite machine precision or application rules. `encode` emits compact JSON. Consumers should treat object member order as unspecified.
