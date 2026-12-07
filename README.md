<!-- banner placeholder: add once the logo exists -->
# PLUOS

**An experimental general-purpose programming language, currently at the concept and specification stage.**

> **Status: Concept.** There is no compiler or interpreter yet. Everything below describes goals, not working features.

## Vision

PLUOS aims to be a modern language that is simple to start with and capable enough for professional software, with a dependable type system and good developer tooling.

## Why this exists

This is a long-term project to design a language with its own identity, philosophy and technical direction, rather than a variant of an existing one. The reasoning will be written down in `docs/vision.md` as it develops.

## Design principles (draft)

Principles are being drafted in [`docs/principles.md`](docs/principles.md). Nothing is final.

## Planned capabilities

All items below are **planned**, not implemented:

- A well-defined type system
- A language specification independent of any implementation
- Python interoperability in early stages (planned)
- An independent compiler and runtime in the long term, with native compilation where justified
- Standard library, package tooling, editor and debugging support

## Syntax

Syntax has not been designed yet. It will be proposed and discussed through RFCs in `docs/rfcs/`. This section stays empty rather than showing invented examples.

## Architecture (high level)

The intended long-term shape is a language frontend, an intermediate representation, a runtime, and compiler backends. A first prototype may be written in Python for fast iteration; that prototype is a bootstrap tool and does not define the language.

## Roadmap

See [ROADMAP.md](ROADMAP.md).

## Contributing

Ideas and design feedback are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Documentation

- Vision: `docs/vision.md`
- Principles: `docs/principles.md`
- Language specification: *coming later*

## License

Apache-2.0. See [LICENSE](LICENSE). The name “PLUOS” and its logo are not licensed by the software license.

## Acknowledgements

To be added as the project draws on others’ work.
