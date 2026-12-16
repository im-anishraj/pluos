# Changelog

## 0.2.0

- Run, check, test and format PLUOS with a standalone CLI for Windows, Linux and macOS.
- Build host executables with `pluos build` and Go 1.24+. The resulting executable includes all PLUOS libraries and the runtime.
- Create apps and libraries with `pluos new`. Import qualified functions and records from local paths, portable bundles or HTTPS releases.
- Pin exact dependency versions and SHA-256 digests in `pluos.lock`, restore packages and verify offline installs.
- Use the same checker and evaluator in the CLI and the WebAssembly playground.

See the [native installation guide](docs/native.md) and [package tutorial](docs/packages.md). The new CLI uses native executables in place of Python archives. Projects that use `extern fn` or `uses python` can continue using the legacy 0.1 toolchain.

## 0.1.0

First experimental toolchain for PLUOS.

- Compile typed functions, records, lists, comprehensions, pipelines and control flow to bytecode.
- Check external effects and propagate recoverable errors with `Result`, `match` and `?`.
- Validate JSON against data types and export JSON Schema.
- Run, check, format, test and package programs with the CLI.
- Try the compiler in the [browser playground](https://im-anishraj.github.io/pluos/) or install the VS Code extension.
- Call explicitly granted Python functions with typed inputs and checked results.

The CLI and compiled archives require Python 3.11+. The playground supports one source file and disables Python calls. Syntax and bytecode are experimental.
