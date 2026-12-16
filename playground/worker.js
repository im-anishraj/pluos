async function bootstrap() {
  const { loadPyodide } = await import("./runtime/pyodide.mjs");
  const [py, response] = await Promise.all([
    loadPyodide({ indexURL: new URL("./runtime/", import.meta.url).href }),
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
