# PLUOS 0.1 bootstrap command-line guide

For current installations, see the [native CLI](native.md) and [package manager](packages.md). This page describes the original Python toolchain for projects that use Python interop or bytecode archives.

## Installation

Use Python 3.11 or newer. From a source checkout, run `python -m pluos --help` directly. To use the shorter `pluos` command, activate a virtual environment and install the checkout with `python -m pip install .`.

For a released build without a checkout, download the wheel from [v0.1.0](https://github.com/im-anishraj/pluos/releases/tag/v0.1.0). In the directory containing the wheel, run the following commands.

```sh
python -m pip install pluos-0.1.0-py3-none-any.whl
pluos --version
pluos new greeting
pluos check greeting
pluos run greeting
```

A directory resolves to `main.plu`. Omitting the path for check, run, test or build uses the current directory.

| Command | Behavior |
| --- | --- |
| `new DIR` | Create a directory with a sample program and test |
| `check PATH [--json]` | Check all reachable declarations without executing |
| `fmt FILE [--check]` | Format a source file or report a formatting difference |
| `run PATH [--input FILE] [--steps N]` | Execute main with stdin or a UTF-8 file |
| `test PATH [--steps N]` | Run reachable tests in fresh VMs |
| `build PATH [-o APP.pyz]` | Create an application archive at a new path |
| `schema PATH "List[Job]"` | Print JSON Schema for a data type |
| `validate PATH "List[Job]"` | Check JSON on stdin and print compact JSON on success |

For examples of compiler errors and how to fix them, see [Common compiler diagnostics](diagnostics.md).

## Run the CI report

From the repository root, use the [CI example](../examples/ci/main.plu) to process three jobs.

```sh
pluos check examples/ci --json
pluos test examples/ci
pluos run examples/ci --input examples/ci/jobs.json
pluos build examples/ci -o report.pyz
python report.pyz --input examples/ci/jobs.json
```

The last two executions print the same report.

```json
{"jobs":3,"failed":["integration"],"total_ms":1970}
```

A negative duration fails the business rule in [jobs.plu](../examples/ci/jobs.plu). Passing a string instead of an integer fails during JSON decoding. Both return exit code 1 and write the error to stderr. The JSON Schema describes the data types. The application checks the business rule.

## Call Python

The [Python example](../examples/python.plu) declares a typed signature for `math.sqrt`. Running it without permission reports E303. To try this example with trusted code, grant the exact callable at launch.

```sh
pluos run examples/python.plu --allow-python math.sqrt
```

Repeat the flag for each allowed function. Python imports and functions run with host privileges. Review the [runtime limits](../SECURITY.md) before using foreign calls.
