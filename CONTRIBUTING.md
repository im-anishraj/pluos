# Contributing to PLUOS

Start with the [code of conduct](CODE_OF_CONDUCT.md), [specification](docs/spec.md) and [roadmap](ROADMAP.md). A checkout and Python 3.11+ are enough to run the examples and compiler tests.

```sh
python -m unittest discover -v
python -m pluos check examples/ci
python -m pluos test examples/ci
python -m pluos run examples/ci --input examples/ci/jobs.json
```

To match the quality job in CI, install the development tools into a virtual environment. The editor command tests use Node.js 22 or later and mock the VS Code API.

```sh
python -m pip install ruff==0.15.22 mypy==2.3.1
ruff check .
ruff format --check .
mypy pluos
node --test tests/editor.test.cjs
```

To build an installable wheel, run `python -m pip wheel --no-deps . -w dist`. Test with the installed `pluos` executable from outside the repository. The [editor guide](editor/vscode/README.md) covers VSIX packaging.

For browser work, see the [playground build and smoke test](playground/README.md). The playground ships the same compiler as the CLI. The [power meter](examples/power/main.plu) is also the README example. Update both together and verify that the [animated demo](docs/assets/power.gif) still reflects their output.

## How a program runs

| Component | Responsibility |
| --- | --- |
| `pluos/project.py` | Resolve local files and preserve source text for diagnostics |
| `pluos/lexer.py`, `parser.py`, `model.py` | Tokenize and parse source into a located syntax tree |
| `pluos/compiler.py`, `intrinsics.py` | Collect signatures, check types and effects, and emit bytecode with source locations |
| `pluos/bytecode.py`, `runtime.py` | Store portable instructions and evaluate them with per-call locals and operand stacks |
| `pluos/data.py` | Validate input, convert foreign results and generate schemas |
| `pluos/cli.py`, `runner.py`, `bundle.py` | Provide development commands and build portable applications |

The compiler checks all declarations before execution. It emits a branch with an unresolved destination, compiles the branch body and fills in the final address. A call consumes its arguments and produces one value, including `Unit`. Each loop leaves the surrounding operand stack balanced. Bytecode is private to this implementation.

## Proposing changes

Use a small program and its expected output to explain a bug or feature. For a language change, open a proposal and include motivation, alternatives, failure behavior and compatibility costs. Larger designs can follow [RFC 0001](docs/rfcs/0001-bootstrap.md). Clearly indicate whether behavior is proposed or implemented.

Add a positive and negative test where possible. Update the specification, examples, formatter and editor support when relevant. Document the commands you ran and any platform you could not verify. Report security concerns [privately](SECURITY.md).
