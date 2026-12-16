# Roadmap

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
3. **Projects and tooling.** Introduce explicit module namespaces, a project manifest, dependency resolution with a lockfile, language-server navigation and a source debugger. Demonstrate a reproducible multi-package build before considering a registry.
4. **Independent runtime.** Extract a language-neutral conformance corpus, version an intermediate representation and compare a second implementation against the bootstrap VM. Measure startup time, throughput and peak memory on published workloads. Choose native or WebAssembly targets based on those results.

## Conditions for a stable release

Publish a compatibility policy for source, data contracts and tooling. Document host requirements and resource limits. Run the conformance suite on every supported platform, review the interop boundary and provide migration examples for breaking changes.
