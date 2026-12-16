<h1 align="center">
  <img src="playground/mark.svg" width="45" height="45" alt=""><br>
  PLUOS
</h1>

<p align="center"><strong>A statically typed language for scripts that work with real-world data.</strong></p>
<p align="center">
  <a href="https://im-anishraj.github.io/pluos/"><strong>Open the playground</strong></a> ·
  <a href="https://github.com/im-anishraj/pluos/releases/tag/v0.1.0">Download v0.1.0</a> ·
  <a href="docs/spec.md">Language reference</a> ·
  <a href="https://github.com/im-anishraj/pluos/discussions">Discussions</a>
</p>

<p align="center">
  <a href="https://github.com/im-anishraj/pluos/actions/workflows/ci.yml"><img src="https://github.com/im-anishraj/pluos/actions/workflows/ci.yml/badge.svg?branch=main" alt="Compiler and CLI checks"></a>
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

The experimental compiler and bytecode VM require Python 3.11+ with no third-party runtime dependencies. Clone the repository or extract the [source archive](https://github.com/im-anishraj/pluos/archive/refs/tags/v0.1.0.zip).

```sh
git clone https://github.com/im-anishraj/pluos.git
cd pluos
python -m pluos run examples/power --input examples/power/readings.json
```

The program prints `180`. Now pass the [same readings with one quoted number](examples/power/invalid.json).

```sh
python -m pluos run examples/power --input examples/power/invalid.json
```

```text
error: $[1].watts: expected Int
```

Export the input contract with `python -m pluos schema examples/power "List[Reading]"`. You can also [install the CLI](docs/cli.md) and use `pluos` in place of `python -m pluos`.

## Build something

```sh
python -m pluos new greeting
python -m pluos test greeting
python -m pluos build greeting -o greeting.pyz
python greeting.pyz
```

The archive contains checked bytecode and the VM. Recipients need Python 3.11+ and any Python libraries you call.

| Example | What you'll learn |
| --- | --- |
| [Hello, PLUOS](examples/hello.plu) | Write a first function and print a message |
| [Factorials](examples/tour.plu) | Compare recursion with a loop in a test |
| [Power meter](examples/power/main.plu) | Decode JSON, filter rows and use a pipeline |
| [CI report](examples/ci/main.plu) | Split a program across files and test business rules |
| [Python interop](examples/python.plu) | Call a typed Python function with an explicit runtime grant |

## Get involved

The language is experimental. Syntax and bytecode may change. Try a small program and [tell us which line surprised you](https://github.com/im-anishraj/pluos/discussions). For a first contribution, start with [a small task](https://github.com/im-anishraj/pluos/issues?q=is%3Aissue%20state%3Aopen%20label%3A%22good%20first%20issue%22) or [report a bug](https://github.com/im-anishraj/pluos/issues/new/choose).

- **Use PLUOS** · [CLI guide](docs/cli.md) · [Standard library](docs/library.md) · [VS Code](editor/vscode/README.md) · [Runtime limits](SECURITY.md)
- **Explore the design** · [Research](docs/vision.md) · [Principles](docs/principles.md) · [Specification](docs/spec.md) · [RFC 0001](docs/rfcs/0001-bootstrap.md)
- **Contribute** · [Roadmap](ROADMAP.md) · [Developer setup](CONTRIBUTING.md) · [Playground](playground/README.md) · [Code of conduct](CODE_OF_CONDUCT.md)

The software is licensed under [Apache-2.0](LICENSE). The PLUOS name and logo are excluded from the software license.
