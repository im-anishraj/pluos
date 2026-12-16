# PLUOS Playground

[Open the playground](https://im-anishraj.github.io/pluos/) and choose **Run**. The power meter prints 180. Choose **Try wrong type** and run again to see the exact JSON path of the bad field. Try **Factorials & tests** to run a test block. The editor keeps changes to each example until you reset it or reload the page.

The playground runs the native CLI's parser, checker and evaluator compiled to WebAssembly. The browser downloads a worker and a compressed module on first use. Source and standard input stay in the browser. Only run programs you trust.

## Browser limits

- Edit one file at a time. Use the [CLI](../docs/native.md) for packages, local imports, formatting, schema export and building executables.
- Source and input each accept up to 65,536 UTF-16 code units. Program output is limited to 32 KiB.
- Each run or individual test has a budget of 100,000 steps. A five-second timeout stops the worker. Retry reloads the runtime and preserves your edits.
- Browsers without gzip streaming support download the uncompressed module. The download timer resets on progress.

## Local preview

From the repository root with Go 1.24+ and Node.js 22+, run the following commands.

```sh
node playground/build.mjs
node playground/smoke.mjs
go run ./cmd/preview
```

Open [the local preview](http://127.0.0.1:8765). The server serves `playground/dist/native`. Rebuild after changing the compiler, examples or site files. The smoke test loads the actual module and compares the compressed and uncompressed versions.

The distribution includes the [Go runtime and WebAssembly loader](https://go.dev/LICENSE) and the [Apache-2.0 PLUOS license](../LICENSE).
