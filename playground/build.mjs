// Build the web worker with the same standard library as the native CLI.
import { createHash } from "node:crypto";
import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync, readFileSync, writeFileSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { gzipSync } from "node:zlib";

const root = fileURLToPath(new URL("../", import.meta.url));
const site = join(root, "playground", "dist");
const dir = join(site, "native");
mkdirSync(dir, {recursive: true});
const toolchain = execFileSync("go", ["env", "GOROOT"], {cwd: root, encoding: "utf8"}).trim();
const temp = mkdtempSync(join(tmpdir(), "pluos-wasm-"));
try {
  execFileSync("go", ["build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -buildid=",
    "-o", join(temp, "pluos.wasm"), "./cmd/web"], {
    cwd: root, env: {...process.env, GOOS: "js", GOARCH: "wasm", CGO_ENABLED: "0"}, stdio: "inherit",
  });
  const wasm = readFileSync(join(temp, "pluos.wasm"));
  writeFileSync(join(dir, "pluos.wasm"), wasm);
  writeFileSync(join(dir, "pluos-gzip.bin"), gzipSync(wasm, {level: 9}));
} finally {
  rmSync(temp, {recursive: true, force: true});
}
copyFileSync(join(toolchain, "lib", "wasm", "wasm_exec.js"), join(dir, "wasm_exec.js"));
copyFileSync(join(toolchain, "LICENSE"), join(dir, "GO-LICENSE.txt"));
copyFileSync(join(root, "LICENSE"), join(dir, "LICENSE.txt"));

const samples = {};
for (const [name, file] of Object.entries({
  power: "power/main.plu", tour: "tour.plu", hello: "hello.plu",
  readings: "power/readings.json", invalid: "power/invalid.json",
})) {
  samples[name] = readFileSync(join(root, "examples", file), "utf8").replaceAll("\r\n", "\n");
}

const assets = {"examples.json": JSON.stringify(samples)};
for (const file of ["index.html", "style.css", "worker.js", "app.js", "mark.svg"]) {
  assets[file] = readFileSync(join(root, "playground", file), "utf8");
}
const stamp = createHash("sha256").update(readFileSync(join(dir, "pluos.wasm")))
  .update(JSON.stringify(assets)).digest("hex").slice(0, 12);
for (const [name, data] of Object.entries(assets)) {
  const versioned = data.replace(/(style\.css|app\.js|worker\.js|examples\.json|wasm_exec\.js|pluos\.wasm|pluos-gzip\.bin)(?=")/g,
    "$1?v=" + stamp);
  writeFileSync(join(dir, name), versioned);
}
console.log("Built playground/dist/native");
