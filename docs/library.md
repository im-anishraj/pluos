# PLUOS 0.2 standard library

In the tables, `T` means any data type and `N` means `Int` or `Float`. These are documentation variables. User-defined generic functions are outside 0.2.

## Input, output and data

| Call | Result | Behavior |
| --- | --- | --- |
| `read()` | `Result[Str]` | Read remaining UTF-8 standard input. Requires `uses io`. |
| `print(x: T)` | `Unit` | Print the display form followed by a newline. Requires `uses io`. |
| `show(x: T)` | `Str` | Return strings unchanged and use compact JSON for other data. |
| `encode(x: T)` | `Str` | Write compact JSON, including quotes around strings. |
| `decode[T](s: Str)` | `Result[T]` | Parse and validate JSON. See [data interchange](spec.md#6-data-interchange). |
| `assert(condition: Bool)` | `Unit` | Stop the current run or fail the current test on false. |

## Text and numbers

| Call | Result | Behavior |
| --- | --- | --- |
| `trim(s: Str)` | `Str` | Strip surrounding whitespace. |
| `lower(s: Str)`, `upper(s: Str)` | `Str` | Apply simple Unicode case conversion to each scalar. |
| `lines(s: Str)` | `List[Str]` | Split at line boundaries, dropping terminators and a trailing empty line. |
| `split(s: Str, delimiter: Str)` | `Result[List[Str]]` | Preserve empty pieces. An empty delimiter fails. |
| `join(xs: List[Str], separator: Str)` | `Str` | Put the separator between consecutive elements. |
| `parse_int(s: Str)` | `Result[Int]` | Parse an optional sign and ASCII decimal digits within range. Trim whitespace explicitly. |
| `to_float(n: Int)` | `Float` | Convert to binary64. Very large integers may lose precision. |

## Collections

| Call | Result | Behavior |
| --- | --- | --- |
| `len(s: Str)` | `Int` | Count Unicode scalar values. |
| `len(xs: List[T])` | `Int` | Count elements. |
| `range(n: Int)` | `List[Int]` | Materialize integers from zero up to but excluding `n`. Nonpositive inputs yield an empty list. |
| `at(xs: List[T], index: Int)` | `Result[T]` | Zero-based lookup. Negative and out-of-range indices fail. |
| `append(xs: List[T], x: T)` | `List[T]` | Return a new list with one additional value. |
| `sum(xs: List[N])` | `N` | Add in input order with checked arithmetic. Empty input returns the appropriate numeric zero. |

## Handling errors

```pluos
fn first_number(line: Str) -> Result[Int] {
    let fields = split(line, ",")?
    let first = at(fields, 0)?
    return first |> trim() |> parse_int()
}

test "parse a column" {
    assert(first_number(" 42,ok") == ok(42))
}
```

Use `?` when the caller should decide how to recover. Use `match` when the current function can handle both outcomes. See [the tour](../examples/tour.plu) for a complete program.
