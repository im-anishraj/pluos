import "./wasm_exec.js";

async function bootstrap() {
  const compressed = typeof DecompressionStream !== "undefined";
  const response = await fetch(compressed ? "./pluos-gzip.bin" : "./pluos.wasm");
  if (!response.ok || !response.body) throw new Error("PLUOS download failed.");
  let progress = 0;
  let last = 0;
  const stream = response.body.pipeThrough(new TransformStream({
    transform(chunk, controller) {
      progress += chunk.byteLength;
      if (performance.now() - last > 150) {
        self.postMessage({ progress });
        last = performance.now();
      }
      controller.enqueue(chunk);
    },
    flush() { self.postMessage({ progress }); },
  }));
  const bytes = compressed ? stream.pipeThrough(new DecompressionStream("gzip")) : stream;
  const go = new Go();
  const module = await WebAssembly.instantiateStreaming(
    new Response(bytes, {headers: {"Content-Type": "application/wasm"}}), go.importObject
  );
  go.run(module.instance).then(() => self.postMessage({failed: true}));
  self.onmessage = ({data}) => {
    try {
      self.postMessage(self.runPLUOS(data.source, data.input, data.action));
    } catch {
      self.postMessage({failed: true});
    }
  };
  self.postMessage({ready: true});
}

bootstrap().catch((error) => self.postMessage({failed: true, message: error.message}));
