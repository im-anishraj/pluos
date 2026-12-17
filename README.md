<h1 align="center">
  <img src="playground/mark.svg" width="45" height="45" alt=""><br>
  PLUOS
</h1>

<p align="center"><strong>A statically typed language for building standalone data tools.</strong></p>
<p align="center">
  <a href="https://im-anishraj.github.io/pluos/"><strong>Open the playground</strong></a> ·
  <a href="https://github.com/im-anishraj/pluos/releases/latest">Download the native CLI</a> ·
  <a href="docs/spec.md">Language reference</a> ·
  <a href="https://github.com/im-anishraj/pluos/discussions">Discussions</a>
</p>

<p align="center">
  <a href="https://github.com/im-anishraj/pluos/actions/workflows/native.yml"><img src="https://github.com/im-anishraj/pluos/actions/workflows/native.yml/badge.svg?branch=main" alt="Compiler and CLI checks"></a>
  <a href="https://github.com/im-anishraj/pluos/actions/workflows/playground.yml"><img src="https://github.com/im-anishraj/pluos/actions/workflows/playground.yml/badge.svg?branch=main" alt="Playground checks and deployment"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache_2.0-267361" alt="Apache 2.0"></a>
</p>

[![PLUOS flags a string at $[1].watts. Replacing it with the integer 60 makes the power meter print 180.](docs/assets/power.gif)](https://im-anishraj.github.io/pluos/)

**Try the demo** in the [playground](https://im-anishraj.github.io/pluos/). Press **Run** to total two readings. Choose **Try wrong type** and run again. PLUOS shows exactly where the data stopped matching the record.

## One record, three uses

A power meter expects integer readings. The same `Reading` declaration checks field access in your code, validates incoming JSON and generates a schema for the system that sends it.

```pluos
record Reading { sensor: Str, watts: Int }

fn main() -> Result[Unit] uses io {
    let rows = read()? |> decode[List[Reading]]()?
    let loads = [r.watts for r in rows if r.watts > 0]
    loads |> sum() |> print()
    return ok(unit)
}
```

- **Follow the data.** The pipeline operator `|>` passes a value as the next call's first argument.
- **Handle failures.** `?` returns an error to the caller. [Match both outcomes](examples/tour.plu) when you can recover locally.
- **See external effects.** `uses io` tells callers that `main` can read and print. The checker follows these declarations across calls.

## Run it locally

[Download PLUOS for Windows, Linux or macOS](https://github.com/im-anishraj/pluos/releases/latest). Extract the ZIP and open a terminal in that directory. **The CLI and compiled programs run without Python or Go installed.**

```sh
./power --input readings.json
./pluos new greeting
./pluos test greeting
./pluos run greeting
```

The included power meter prints `180 W`. The new project prints `Hello, PLUOS!`. In Windows PowerShell you can use `.\pluos.exe` and `.\power.exe`.

## Ship a single executable

Install [Go 1.24+](https://go.dev/dl/) for the compilation step. PLUOS generates native code for the host platform and includes your program's dependencies and runtime in one executable.

```sh
./pluos build greeting --locked -o hello
./hello
```

Copy `hello` or `hello.exe` to another machine with the same OS and CPU architecture. See the [native CLI guide](docs/native.md) for building PLUOS itself and migrating from 0.1.

## Share a library

The ZIP includes a portable `powercalc` package. It depends on a second library for units. Add it to the project and inspect both entries in the lockfile.

```sh
./pluos add powercalc-0.1.0.plupkg --project greeting
./pluos deps --project greeting
./pluos install --offline --project greeting
```

Add `use "pkg:powercalc"` to call `powercalc.total(rows)`. See the [complete example](examples/packages/main.plu) and [package guide](docs/packages.md) for typed imports, local development, HTTPS downloads and SHA-256 pins.

## Explore the examples

From a checkout with `pluos` on PATH, try the README program and export its JSON Schema.

```sh
pluos run examples/power --input examples/power/readings.json
pluos run examples/power --input examples/power/invalid.json
pluos schema examples/power "List[Reading]"
```

The first run prints `180`. The second fails with `error: $[1].watts: expected Int`.

| Example | What you'll learn |
| --- | --- |
| [Hello, PLUOS](examples/hello.plu) | Write a first function and print a message |
| [Factorials](examples/tour.plu) | Compare recursion with a loop in a test |
| [Clean a list of names](examples/names.plu) | Read plain text, trim blank lines and print JSON |
| [Power meter](examples/power/main.plu) | Decode JSON, filter rows and use a pipeline |
| [CI report](examples/ci/main.plu) | Split a program across files and test business rules |
| [Package application](examples/packages/main.plu) | Use a record and a function from another library |

Python interop remains available through the [legacy 0.1 bootstrap](docs/cli.md). Native builds reject `extern fn` and `uses python`.

## Get involved

The language is experimental. Syntax and package formats may change. Try a small program and [tell us which line surprised you](https://github.com/im-anishraj/pluos/discussions). For a first contribution, start with [a small task](https://github.com/im-anishraj/pluos/issues?q=is%3Aissue%20state%3Aopen%20label%3A%22good%20first%20issue%22) or [report a bug](https://github.com/im-anishraj/pluos/issues/new/choose).

- **Use PLUOS** · [Native CLI](docs/native.md) · [Packages](docs/packages.md) · [Standard library](docs/library.md) · [VS Code](editor/vscode/README.md) · [Runtime limits](SECURITY.md)
- **Explore the design** · [Research](docs/vision.md) · [Principles](docs/principles.md) · [Specification](docs/spec.md) · [RFC 0001](docs/rfcs/0001-bootstrap.md)
- **Contribute** · [Roadmap](ROADMAP.md) · [Developer setup](CONTRIBUTING.md) · [Playground](playground/README.md) · [Code of conduct](CODE_OF_CONDUCT.md)

The software is licensed under [Apache-2.0](LICENSE). The PLUOS name and logo are excluded from the software license.
