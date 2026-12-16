# What should PLUOS be good at?

A developer has a list of build jobs from an API and wants a short report. The service can change field types tomorrow. The script might live in CI for years. The language should make it easy to find a bad field, inspect the input contract, test a change locally and share the working program.

That is the first use case for a broader general-purpose language. It exercises type checking, data processing, composition, error handling, testing and distribution in one small example.

## Evidence and decisions

| Observation | Decision in 0.1 | How to challenge it |
| --- | --- | --- |
| In the [2025 Stack Overflow developer survey](https://survey.stackoverflow.co/2025/ai), 66% cited almost-correct AI output as a frustration. | Check all functions before execution, give errors a source position and provide runnable tests alongside functions. | Seed a wrong field name, wrong argument type and wrong business rule in the report example. The checker should catch the first two. A test must catch the third. |
| [GitHub's analysis of Octoverse 2025](https://github.blog/ai-and-ml/llms/why-ai-is-pushing-developers-toward-typed-languages/) reports growth in typed ecosystems. | Require types at function boundaries and infer them for local bindings. | Measure how often a first-time user needs to add local annotations or consult the reference. |
| The [2025 Stack Overflow technology survey](https://survey.stackoverflow.co/2025/technology) reported a seven percentage point increase in Python adoption over the previous year. | Bootstrap on Python and let a program call named Python functions with checked results. | Try a small existing Python library. Document where its objects or exceptions do not fit the data model. |

These are signals from surveys and platform activity. They do not establish demand for a new language or prove that this design prevents defects. The next evidence should come from people using PLUOS.

## Design precedents

- [Rust's recoverable errors](https://doc.rust-lang.org/book/ch09-02-recoverable-errors-with-result.html) informed `Result` and `?`. PLUOS fixes the error payload to a string to keep the initial type rules small. Structured application errors are a candidate extension.
- [Gleam pipelines](https://tour.gleam.run/functions/pipelines/) informed the first-argument rule. PLUOS always requires a call on the right, so argument order is visible.
- [Unison abilities](https://www.unison-lang.org/docs/fundamentals/abilities/) show how signatures can describe what a computation needs. PLUOS starts with two checked effect names. It lacks polymorphic effects and handlers.
- [Deno permissions](https://docs.deno.com/runtime/fundamentals/security/) informed the separate runtime grant for Python. A PLUOS grant authorizes a host call. It cannot constrain code running inside that call.
- [Pydantic strict mode](https://pydantic.dev/docs/validation/latest/concepts/strict_mode/) illustrates why coercion needs an explicit policy. PLUOS rejects numeric strings at a numeric field. [JSON Schema object rules](https://json-schema.org/understanding-json-schema/reference/object) informed required fields and closed records.

## The working hypothesis

A single record definition can serve three users. An author gets completion-ready type information and checked field access. An upstream service can consume an exported schema. An operator gets an input path such as `$[2].duration_ms` when a payload breaks the contract.

Shape and business rules have different jobs. In [the report example](../examples/ci/jobs.plu), the decoder checks that a duration is an integer. The `summarize` function separately checks that it is nonnegative. Exported schemas currently describe shape only.

## What to measure next

Give new users the same task in their usual language and PLUOS. Record time to a correct first run, time to locate an invalid nested field, tests added when a requirement changes and whether a second person can run the artifact. Track confusing diagnostics and missing features alongside timings. Publish sample sizes, task inputs and tool versions before drawing performance or usability conclusions.
