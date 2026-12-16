"""Serve a local playground build, including ES modules on Windows."""

from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


class Handler(SimpleHTTPRequestHandler):
    extensions_map = {
        **SimpleHTTPRequestHandler.extensions_map,
        ".js": "text/javascript",
        ".mjs": "text/javascript",
        ".wasm": "application/wasm",
    }


if __name__ == "__main__":
    handle = partial(Handler, directory=str(Path(__file__).parent / "dist"))
    with ThreadingHTTPServer(("127.0.0.1", 8765), handle) as server:
        print("Playground at http://127.0.0.1:8765", flush=True)
        server.serve_forever()
