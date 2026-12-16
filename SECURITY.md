# Runtime limits and private reports

PLUOS is experimental. Run trusted programs, packages and executables. The CLI and compiled programs execute with the privileges of the current process.

## Native toolchain

- `uses io` enables standard streams. `--input` lets the caller select a file as standard input.
- `--steps N` counts function entries, statements, loop iterations and built-in calls. One step may allocate memory, process a collection or wait for input. The counter does not bound elapsed time or memory. A test defaults to one million steps. Normal execution has no default step limit.
- Native programs allow up to 256 active PLUOS calls, one million items in `range` and a maximum JSON nesting depth of 256. Input is read in full. Limit incoming payload sizes outside the program when necessary.
- Inspect changes to manifests, local paths and lockfiles. Use `pluos add URL --sha256 HEX` when you have a trusted checksum. Without a supplied digest, the first download establishes the pin. Use `pluos install --offline` to verify an existing checkout without contacting package hosts. See [package management](docs/packages.md).
- Compiling requires a trusted local Go toolchain. The native runtime rejects Python interop. The [browser worker](playground/README.md) imposes additional limits.

## Legacy 0.1 bootstrap

The Python VM executes bytecode in the Python process. A `.pyz` contains executable Python and bytecode. Foreign calls require an explicit `--allow-python module.function` grant. Import code and the callable run with the privileges of the Python process. The interpreter checks returned data after the call. Its step limit counts bytecode instructions.

## Private reports

Report suspected vulnerabilities using the repository's [private advisory form](https://github.com/im-anishraj/pluos/security/advisories/new). Include the affected revision, operating system, toolchain version, minimal reproduction and expected impact. Remove credentials and sensitive data. Avoid posting details publicly while a report is being investigated.
