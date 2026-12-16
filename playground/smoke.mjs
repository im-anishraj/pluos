import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { gunzipSync } from "node:zlib";
import "./dist/native/wasm_exec.js";

const dir = new URL("./dist/native/", import.meta.url);
const data = JSON.parse(await readFile(new URL("examples.json", dir), "utf8"));
const bytes = gunzipSync(await readFile(new URL("pluos-gzip.bin", dir)));
assert.deepEqual(bytes, await readFile(new URL("pluos.wasm", dir)));
const go = new Go();
const module = await WebAssembly.instantiate(bytes, go.importObject);
go.run(module.instance);
const run = (source, input = "", action = "run") => globalThis.runPLUOS(source, input, action);

assert.deepEqual(run(data.power, data.readings), {success: true, text: "180\n"});
assert.deepEqual(run(data.power, data.invalid), {success: false, text: "error: $[1].watts: expected Int"});
assert.match(run(data.tour, "", "test").text, /^PASS iterative/);
assert.equal(run(data.hello).text, "Hello, PLUOS!\n");
assert.equal(run("fn main() { print(1) }", "", "check").success, false);
assert.match(run("fn main() { while true {} }").text, /instruction limit/);
assert.match(run('extern fn x() -> Result[Int] = "host.x"').text, /E222/);
console.log("PLUOS WebAssembly checks passed.");
