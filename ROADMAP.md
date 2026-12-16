# Roadmap

## 0.2 · Native builds and packages

- [Standalone CLI and host executables](docs/native.md) for Linux, Windows and macOS.
- [Library packages](docs/packages.md) with qualified imports, exact versions, a SHA-256 lockfile and offline installs.
- A browser playground sharing the native frontend and runtime through WebAssembly.
- [A multi-package example](examples/packages/main.plu) verified in the release workflow, including a compiled binary and a portable library.

## 0.1 · Experimental bootstrap

Implemented in this repository.

- A lexer, parser, static checker, bytecode compiler and VM.
- Typed records, immutable collections, local mutation, functions, loops, pipelines and comprehensions.
- Recoverable errors, checked external effects, strict JSON input, schema export and opt-in Python calls.
- Local source dependencies, starter projects, formatting, test blocks, portable Python archives and a VS Code extension.

## Next · Evaluate the language

These are proposed milestones. Dates, syntax and compatibility guarantees remain open.

1. **Usability and correct diagnostics.** Run the [user study](docs/vision.md#what-to-measure-next), collect small failing examples, add related source spans and report independent errors in one check. Keep an executable regression case for each diagnostic change.
2. **Data model.** Explore optional fields, typed application errors and match patterns. Require each proposal to specify equality, propagation, exhaustive handling, Python conversion and schema compatibility.
3. **Projects and tooling.** Evaluate language-server navigation, source debugging, cross-compilation and package discovery. Collect feedback on direct HTTPS distribution before considering a registry.
4. **Runtime conformance.** Share more executable cases across the CLI, browser and compiled programs. Measure startup time, throughput and peak memory on published workloads.

## Conditions for a stable release

Publish a compatibility policy for source, data contracts and tooling. Document host requirements and resource limits. Run the conformance suite on every supported platform, review the interop boundary and provide migration examples for breaking changes.
