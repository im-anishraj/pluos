"""Assemble only public files, the pinned WASM runtime and the current PLUOS sources."""

import gzip
import hashlib
import json
import shutil
from pathlib import Path
from zipfile import ZipFile, ZIP_DEFLATED

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
SITE = HERE / "dist"
VENDOR = HERE / "node_modules" / "pyodide"


def build() -> None:
    runtime = SITE / "runtime"
    runtime.mkdir(exist_ok=True, parents=True)
    for file in (
        "pyodide.mjs",
        "pyodide.asm.mjs",
        "pyodide.asm.wasm",
        "pyodide-lock.json",
        "python_stdlib.zip",
    ):
        shutil.copyfile(VENDOR / file, runtime / file)
    # A static file host may serve wasm without transfer compression.
    module = (runtime / "pyodide.asm.wasm").read_bytes()
    (runtime / "wasm-gzip.bin").write_bytes(gzip.compress(module, mtime=0))
    for file in ("index.html", "style.css", "app.js", "worker.js", "download.js", "mark.svg"):
        shutil.copyfile(HERE / file, SITE / file)
    shutil.copyfile(ROOT / "LICENSE", SITE / "LICENSE.txt")
    with ZipFile(SITE / "pluos.zip", "w", compression=ZIP_DEFLATED) as bundle:
        for path in sorted((ROOT / "pluos").glob("*.py")):
            bundle.write(path, f"pluos/{path.name}")
        bundle.write(HERE / "bridge.py", "bridge.py")
    examples = ROOT / "examples"
    presets = {
        "power": "power/main.plu",
        "tour": "tour.plu",
        "hello": "hello.plu",
    }
    samples = {
        name: (examples / path).read_text(encoding="utf-8") for name, path in presets.items()
    }
    for kind in ("readings", "invalid"):
        samples[kind] = (examples / "power" / f"{kind}.json").read_text(encoding="utf-8")
    (SITE / "examples.json").write_text(json.dumps(samples), encoding="utf-8")
    # Version related assets together so cached JS never loads an older compiler.
    digest = hashlib.sha256()
    for name in ("app.js", "worker.js", "download.js", "style.css", "examples.json", "pluos.zip"):
        digest.update((SITE / name).read_bytes())
    stamp = digest.hexdigest()[:12]
    for name, references in {
        "index.html": ("app.js", "style.css"),
        "app.js": ("worker.js", "examples.json"),
        "worker.js": ("download.js", "pluos.zip"),
    }.items():
        file = SITE / name
        contents = file.read_text(encoding="utf-8")
        for ref in references:
            contents = contents.replace(f'{ref}"', f'{ref}?v={stamp}"')
        file.write_text(contents, encoding="utf-8")


if __name__ == "__main__":
    build()
