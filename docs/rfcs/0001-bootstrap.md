# RFC 0001 · Typed data programs

**Status** Experimental implementation in 0.1. Community review remains open.

## Problem

A short transformation over JSON should preserve the conveniences of a script while making the input structure, failure paths and external effects reviewable. The starter implementation also needs an interface that a later independent compiler can reproduce.

## Proposal

Adopt named, closed records, typed function boundaries, immutable values with mutable local bindings, `Result[T]`, the `?` propagation operator and a `uses` clause. Pipelines insert their input as the first argument. Ship checking, testing and schema export with the compiler. The [specification](../spec.md) defines the grammar and semantics under review.

## Alternatives considered

- **Generate Python source.** This would simplify early deployment. A bytecode interpreter gives the project its own instruction semantics, branch targets, diagnostics and step counter.
- **Accept untyped dictionaries.** They handle partial and changing payloads well. Closed records detect drift at the entry point at the cost of rejecting extra fields.
- **Infer effects globally.** This reduces annotations. Requiring a declaration makes an effect change visible to callers during review.
- **Start with a native backend.** This would enable a standalone binary earlier. It would also require committing to data layout, runtime interfaces and a toolchain before evaluating the syntax.

## Open questions

Should an explicit open-record mode accept extra input fields? Should optional values use a separate `Option[T]` type? How should failures carry typed data as well as human-readable messages? Should checking reject an unused local bound to a result? These questions are independent of the current examples.

## Evaluation

Run `python -m unittest discover -v`. Try the [CI example](../../examples/ci/main.plu), then remove `uses io`, change a field to the wrong type and pass a negative duration. Each change should fail at the intended boundary. See the [research notes](../vision.md) for the rationale and proposed user study.
