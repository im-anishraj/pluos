# Common compiler diagnostics

Save one example at a time as `main.plu` and run `python -m pluos check main.plu` from the source checkout. The checker reports the file, line, column, and diagnostic code without running the program. Each corrected example prints `OK main.plu`.

## E201: Unknown binding

```pluos
fn main() {
    let doubled = count + count
}
```

```text
main.plu:2:19: E201 unknown binding 'count'
  |     let doubled = count + count
  |                   ^
```

`count` has not been declared in this scope when it is read. Declare it before using it:

```pluos
fn main() {
    let count = 2
    let doubled = count + count
}
```

## E213: Type mismatch

```pluos
fn main() {
    var count = 1
    count = true
}
```

```text
main.plu:3:13: E213 expected Int, found Bool
  |     count = true
  |             ^
```

`var` allows reassignment, but it does not change the binding's type. Here `1` makes `count` an `Int`, so assign another integer instead of a Boolean:

```pluos
fn main() {
    var count = 1
    count = 2
}
```

## E217: Undeclared effect

```pluos
fn main() {
    print(1)
}
```

```text
main.plu:2:5: E217 undeclared effect: io
  |     print(1)
  |     ^
  help: add 'uses io' to the signature
```

`print` produces output, so the enclosing function must declare the `io` effect. Add `uses io` to its signature:

```pluos
fn main() uses io {
    print(1)
}
```
