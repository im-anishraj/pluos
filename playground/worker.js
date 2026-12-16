import { runtimeFetch } from "./download.js";

async function loadRuntime() {
  const base = new URL("./runtime/", import.meta.url);
  const { loadPyodide } = await import("./runtime/pyodide.mjs");
  // The loader constructs the WASM URL internally. Adapt only this worker's
  // downloads during startup, then restore the platform implementation.
  const original = self.fetch;
  self.fetch = runtimeFetch(base, original.bind(self), (progress) => self.postMessage({ progress }));
  try {
    return await loadPyodide({ indexURL: base.href });
  } finally {
    self.fetch = original;
  }
}

async function bootstrap() {
  const [py, response] = await Promise.all([
    loadRuntime(),
    fetch("./pluos.zip"),
  ]);
  if (!response.ok) throw new Error("PLUOS download failed");
  py.unpackArchive(await response.arrayBuffer(), "zip");
  const run = py.runPython("from bridge import run\nrun");
  self.onmessage = ({ data }) => {
    try {
      self.postMessage(JSON.parse(run(data.source, data.input, data.action)));
    } catch {
      self.postMessage({ failed: true });
    }
  };
  self.postMessage({ ready: true });
}

bootstrap().catch((error) => self.postMessage({ failed: true, message: error.message }));
