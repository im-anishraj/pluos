# Changelog

## 0.1.0

First experimental toolchain for PLUOS.

- Compile typed functions, records, lists, comprehensions, pipelines and control flow to bytecode.
- Check external effects and propagate recoverable errors with `Result`, `match` and `?`.
- Validate JSON against data types and export JSON Schema.
- Run, check, format, test and package programs with the CLI.
- Try the compiler in the [browser playground](https://im-anishraj.github.io/pluos/) or install the VS Code extension.
- Call explicitly granted Python functions with typed inputs and checked results.

The CLI and compiled archives require Python 3.11+. The playground supports one source file and disables Python calls. Syntax and bytecode are experimental.
