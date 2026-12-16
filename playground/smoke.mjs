// Exercise the packaged compiler inside the same WebAssembly runtime used by the site.
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { loadPyodide } from "./dist/runtime/pyodide.mjs";
import { runtimeFetch } from "./dist/download.js";

const dist = new URL("./dist/", import.meta.url);
const base = new URL("runtime/", dist);
let loaded = 0;
const fetchLocal = async (url) => new Response(await readFile(url));
const loadFile = runtimeFetch(base, fetchLocal, bytes => { loaded = bytes; });
const wasm = new URL("pyodide.asm.wasm", base);
const response = await loadFile(wasm);
assert.equal(response.headers.get("content-type"), "application/wasm");
const moduleBytes = await readFile(wasm);
assert.deepEqual(Buffer.from(await response.arrayBuffer()), moduleBytes);
assert.ok(loaded > 0 && loaded < moduleBytes.length);
assert.deepEqual(await (await loadFile(new URL("pyodide-lock.json", base))).json(),
  JSON.parse(await readFile(new URL("pyodide-lock.json", base), "utf8")));
const py = await loadPyodide({ indexURL: fileURLToPath(new URL("runtime/", dist)) });
py.unpackArchive(new Uint8Array(await readFile(new URL("pluos.zip", dist))), "zip");
const bridge = py.runPython("from bridge import run\nrun");
const data = JSON.parse(await readFile(new URL("examples.json", dist), "utf8"));
const run = (source, input = "", action = "run") => JSON.parse(bridge(source, input, action));

assert.deepEqual(run(data.power, data.readings), { success: true, text: "180\n" });
assert.deepEqual(run(data.power, data.invalid), {
  success: false, text: "error: $[1].watts: expected Int",
});
assert.match(run(data.tour, "", "test").text, /^PASS iterative/);
assert.equal(run(data.hello).text, "Hello, PLUOS!\n");
assert.equal(run("fn main() { print(1) }", "", "check").success, false);
assert.match(run("fn main() { while true {} }").text, /instruction limit/);
assert.match(run('extern fn x() -> Result[Int] = "host.x" fn main() uses python { let n = x() }').text, /E303/);
console.log("WebAssembly checks passed.");
