// Count the two large runtime files while leaving the compiler's own requests alone.
export function runtimeFetch(base, get, report) {
  const wasm = new URL("pyodide.asm.wasm", base).href;
  const stdlib = new URL("python_stdlib.zip", base).href;
  const gzip = new URL("wasm-gzip.bin", base);
  let loaded = 0;
  let lastUpdate = 0;
  return async (resource, options) => {
    const url = resource instanceof Request ? resource.url : String(resource);
    if (url !== wasm && url !== stdlib) return get(resource, options);
    const compress = url === wasm && typeof DecompressionStream !== "undefined";
    const response = await get(compress ? gzip : resource, options);
    if (compress && !response.ok) return get(resource, options);
    if (!response.ok || !response.body) return response;
    const meter = new TransformStream({
      transform(chunk, controller) {
        controller.enqueue(chunk);
        loaded += chunk.byteLength;
        if (performance.now() - lastUpdate > 150) {
          report(loaded);
          lastUpdate = performance.now();
        }
      },
      flush() { report(loaded); },
    });
    const bytes = response.body.pipeThrough(meter);
    const body = compress ? bytes.pipeThrough(new DecompressionStream("gzip")) : bytes;
    const type = url === wasm ? "application/wasm" : "application/zip";
    return new Response(body, { headers: { "Content-Type": type } });
  };
}
