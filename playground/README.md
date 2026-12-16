# PLUOS Playground

[Open the playground](https://im-anishraj.github.io/pluos/) and choose **Run**. The power meter prints 180. Choose **Try wrong type** and run again to see the exact JSON path of the bad field. Try **Factorials & tests** to run a test block. The editor keeps changes to each example until you reset it or reload the page.

The playground uses the compiler and VM from this repository. The site downloads the runtime on first use, then processes code and standard input inside a browser worker. It has no application server, tracking script or code upload feature. Only run programs you trust.

## Browser limits

- Single-file programs only. The CLI supports local source files and explicitly granted Python calls.
- The editor and input each accept at most 65,536 UTF-16 code units. Output is limited to 32,768 characters.
- Each invocation of the VM has a budget of 100,000 instructions. A five-second timeout stops the worker. Retry reloads the runtime and keeps the current edits.
- The browser worker streams a gzip-compressed WebAssembly module when supported. The download timer resets on progress, so a slow connection can continue past 90 seconds.
- Use the CLI for full test reporting, formatting, schema export and building applications.

## Local preview

From the repository root with Python 3.11+ and Node.js 22 or later, run the following commands.

```sh
npm ci --prefix playground --ignore-scripts
python playground/build.py
node playground/smoke.mjs
python playground/serve.py
```

Open [the local preview](http://127.0.0.1:8765). The server sets the MIME types for JavaScript modules and WebAssembly on every platform. Regenerate the preview after changing the compiler, examples or site files.

## Credits

The site bundles the unmodified runtime from [Pyodide 314.0.8](https://github.com/pyodide/pyodide/tree/314.0.8), distributed under [MPL 2.0](https://www.mozilla.org/MPL/2.0/), including [CPython](https://docs.python.org/3/license.html). See the [Pyodide project](https://pyodide.org/) for source, notices and build instructions. The PLUOS source is [Apache-2.0](../LICENSE).
