# Design principles

1. **Check a program without running it.** Imports of PLUOS source resolve declarations. Reading stdin, printing and Python imports happen during execution.
2. **Make changes local.** A record defines constructor fields, field access, JSON decoding and schema output. A function signature states types and effects. Changing either should expose broken uses at check time.
3. **Give failure a type.** A fallible operation returns `Result[T]`. A caller can inspect the outcome or propagate it with `?`. A bad field should carry its location in the input.
4. **Keep a small program small.** A source file, a `main` function and the CLI are sufficient. Local types are inferred, mutation is explicit and tests can live beside the code.
5. **Keep the implementation replaceable.** Observable behavior belongs in the specification and conformance cases. The current VM instruction set is internal.
6. **Be precise about guarantees.** The compiler checks declared effects. A host function still runs with Python's privileges. Every feature proposal should explain what happens when assumptions fail.
