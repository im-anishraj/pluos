# Native PLUOS 0.2

## Choose a distribution

| Goal | Requirements |
| --- | --- |
| Run an executable built with `pluos build` | The target OS and CPU architecture |
| Check, run, test, format or manage PLUOS packages | The [native CLI](https://github.com/im-anishraj/pluos/releases/latest) |
| Build an executable or build PLUOS itself | [Go 1.24+](https://go.dev/dl/) on PATH |
| Try a single file in the [playground](https://im-anishraj.github.io/pluos/) | A browser with WebAssembly |
| Use an `extern fn` to call Python | The separate [0.1 bootstrap toolchain](cli.md) |

The first four workflows are Python-free. Extract the release ZIP for your system. Run `./pluos --version` or `.\pluos.exe --version` from that directory. The rest of the examples assume that the directory is on PATH and that `pluos --version` reports `PLUOS 0.2.0 (native)`. If you previously installed the Python CLI, check which executable your shell selects with `Get-Command pluos` or `command -v pluos`.

To compile the CLI from a checkout, run `go build -trimpath -o bin/ ./cmd/pluos`. This produces `bin/pluos` or `bin/pluos.exe`. The module uses the Go standard library. No registry or Python installation is needed.

## From source to executable

```sh
pluos new greeting
pluos check greeting --locked
pluos test greeting
pluos run greeting
pluos build greeting --locked -o hello
```

Run `./hello` on Linux or macOS and `.\hello.exe` in Windows PowerShell. You can copy this executable to a different directory or a compatible machine. It includes the application, all used libraries and the runtime. Input files are separate.

## CLI reference

| Command | Behavior |
| --- | --- |
| `new DIR [--lib] [--name NAME]` | Create a new application or library with source, manifest and initial lock |
| `check [PATH] [--json]` | Parse and type-check declarations without running them |
| `fmt FILE [--check]` | Normalize spacing and indentation while preserving comments and line breaks, or check without writing |
| `run [PATH] [--input FILE] [--steps N]` | Evaluate the checked program inside the native CLI |
| `test [PATH] [--steps N]` | Run the project's tests with separate execution contexts |
| `build [PATH] [-o FILE]` | Generate and link a host executable |
| `schema PATH TYPE` | Print JSON Schema for a data type |
| `validate PATH TYPE` | Check stdin and print compact JSON on success |
| `add`, `remove`, `deps`, `lock`, `install`, `pack` | [Manage dependencies and create portable libraries](packages.md) |

A missing path means the current directory. A directory selects `main.plu` for an app or `lib.plu` for a library. Standalone source files still work. Checks, tests, runs, builds, validation and schema generation verify the dependency graph. `--locked` additionally requires a manifest and lock even for projects with no dependencies.

By default `build` writes to `build/NAME` under the project directory and adds `.exe` on Windows. The CLI stages a new executable before replacing an existing PLUOS build. An unrelated file at the output path causes an error. To build for a different OS or architecture, run the build on that target.

## How compilation works

1. The [resolver](../internal/project/resolve.go) loads local source files and checks package versions, content and imports.
2. The [frontend](../internal/lang/check.go) collects signatures, checks each function, and resolves names and types. The evaluator and native backend both consume the checked tree.
3. The [emitter](../internal/native/emit.go) lowers PLUOS functions, conditionals, loops, comprehensions, calls and short-circuit expressions to Go source. It generates ordinary control flow and calls into the shared [runtime](../internal/rt/runtime.go) for value semantics, checked arithmetic, I/O and data contracts.
4. The [builder](../internal/native/build.go) creates a temporary module containing the generated source and the runtime embedded in the CLI. It invokes the local Go compiler and linker with C interop and module downloads disabled. The executable has no PLUOS parser or evaluator.

`run` avoids the compilation step for quick feedback. Both `run` and built executables accept `--input FILE` and `--steps N`. The latter counts function entries, statements, loop iterations and built-in calls. See [runtime limits](../SECURITY.md).

## Current limits

Version 0.2 targets the host OS and CPU. Output contains a garbage-collected Go runtime. Python foreign functions are rejected with E222. Use the bootstrap launcher for those programs. Unicode case conversion follows Go's simple rune mapping. Some case expansions and floating-point text formatting can differ from the Python prototype. Source syntax remains experimental.
