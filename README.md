# PLUOS

PLUOS is an experimental, statically typed language for small programs that work with external data. Define a record once, check incoming JSON against it and export the same structure as JSON Schema.

**Version 0.1.0** includes a compiler, bytecode VM, command-line tools and a VS Code extension. The bootstrap toolchain runs on Python 3.11+ with no runtime dependencies. The language and bytecode format can change.

```pluos
record Reading { sensor: Str, watts: Int }

fn main() -> Result[Unit] uses io {
    let rows = read()? |> decode[List[Reading]]()?
    let loads = [row.watts for row in rows if row.watts > 0]
    loads |> sum() |> print()
    return ok(unit)
}
```

A missing field or wrong value type stops this program before the calculation. A string in the second row's `watts` field produces `error: $[1].watts: expected Int`. The `?` propagates a failed result. A function without `uses io` cannot call `read`, `print` or another function that declares I/O.

## Try PLUOS

From the repository root, use Python 3.11 or later.

```sh
python -m pluos run examples/hello.plu
python -m pluos run examples/tour.plu
python -m pluos test examples/ci
python -m pluos run examples/ci --input examples/ci/jobs.json
```

The last command summarizes three build jobs.

```json
{"jobs":3,"failed":["integration"],"total_ms":1970}
```

Open [main.plu](examples/ci/main.plu) and [jobs.plu](examples/ci/jobs.plu) to trace the data from input to report. Change a duration in [jobs.json](examples/ci/jobs.json) to `-1` to try an application error. Change it to `"fast"` to try a type error.

## Start a project

```sh
python -m pluos new greeting
python -m pluos check greeting
python -m pluos fmt greeting/main.plu --check
python -m pluos test greeting
python -m pluos run greeting
python -m pluos build greeting -o greeting.pyz
python greeting.pyz
```

The `.pyz` includes checked bytecode and the VM. The recipient needs Python 3.11+ and any explicitly used Python libraries. For a shorter command, install the CLI into an active virtual environment with `python -m pip install .`. Then `pluos` works in place of `python -m pluos`.

## Tools

| Command | Behavior |
| --- | --- |
| `new DIR` | Create a directory with `main.plu` and a passing test |
| `check PATH [--json]` | Check declarations and dependencies without execution |
| `fmt FILE [--check]` | Format one source file or check its formatting |
| `run PATH [--input FILE] [--steps N]` | Execute `main` with stdin or a UTF-8 file |
| `test PATH [--steps N]` | Run each reachable test block in a fresh VM |
| `build PATH [-o APP.pyz]` | Create a new application archive |
| `schema PATH "List[Job]"` | Print a JSON Schema for a data type |
| `validate PATH "List[Job]"` | Validate JSON on stdin and print compact JSON on success |

A directory resolves to `main.plu`. For `run`, `test`, `check` and `build`, omitting the path uses the current directory. To inspect the report input contract, run `python -m pluos schema examples/ci "List[Job]"`.

## Python interop

[examples/python.plu](examples/python.plu) declares `math.sqrt` with a typed signature. Running it without permission reports `E303`. For trusted code, grant the exact callable at launch.

```sh
python -m pluos run examples/python.plu --allow-python math.sqrt
```

Python imports and functions run with host privileges. Treat programs, archives and Python dependencies as trusted code. Read the [runtime limits](SECURITY.md) before embedding PLUOS.

## Explore the project

- [Design research and direction](docs/vision.md) and [principles](docs/principles.md)
- [Language specification](docs/spec.md) and [standard library](docs/library.md)
- [First design proposal](docs/rfcs/0001-bootstrap.md) and [roadmap](ROADMAP.md)
- [VS Code setup](editor/vscode/README.md) and [contributor guide](CONTRIBUTING.md)

The software is licensed under [Apache-2.0](LICENSE). The PLUOS name and logo are excluded from the software license.
