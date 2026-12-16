# Contributing to PLUOS

Start with the [code of conduct](CODE_OF_CONDUCT.md), [specification](docs/spec.md) and [roadmap](ROADMAP.md). The native compiler uses Go 1.24+ and the standard library.

## Build and test

```sh
go build -trimpath -o bin/ ./cmd/pluos
go vet ./...
go test -trimpath ./...
go run -trimpath ./cmd/release
```

The last command creates a release ZIP under `dist` and verifies the native CLI, a compiled application and a fresh package consumer with an empty PATH. Run `gofmt -w cmd internal` after editing Go files. For the CLI quickstart, see [native builds](docs/native.md) and [packages](docs/packages.md).

## How a program runs

| Component | Responsibility |
| --- | --- |
| `cmd/pluos` | Parse commands and report diagnostics |
| `internal/project` | Load local files, resolve imports, verify package pins and create bundles |
| `internal/lang` | Parse, type-check, format and evaluate PLUOS |
| `internal/native` | Generate code and invoke the Go toolchain in a temporary module |
| `internal/rt` | Provide value semantics, errors, JSON contracts and I/O for both execution paths |
| `cmd/web` | Connect the shared frontend and evaluator to a browser worker |

Use `node --test tests/editor.test.cjs` with Node.js 22+ to test the VS Code commands. The [editor guide](editor/vscode/README.md) covers VSIX packaging. For the browser build and tests, see the [playground guide](playground/README.md). Keep the [power meter](examples/power/main.plu), README snippet and [animated demo](docs/assets/power.gif) consistent.

## Legacy bootstrap

The `pluos/` directory contains the 0.1 Python implementation for existing users. Its separate compatibility suite uses Python 3.11+. Run its checks in a virtual environment.

```sh
python -m unittest discover -v
python -m pip install ruff==0.15.22 mypy==2.3.1
ruff check .
ruff format --check .
mypy pluos
```

## Proposing changes

Use a small program and its expected output to explain a bug or feature. For a language change, open a proposal and include motivation, alternatives, failure behavior and compatibility costs. Larger designs can follow [RFC 0001](docs/rfcs/0001-bootstrap.md). Clearly indicate whether behavior is proposed or implemented.

Add a positive and negative test where possible. Update the specification, examples, formatter and editor support when relevant. Document the commands you ran and any platform you could not verify. Report security concerns [privately](SECURITY.md).
