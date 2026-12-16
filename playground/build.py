"""Assemble only public files, the pinned WASM runtime and the current PLUOS sources."""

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
    for file in ("index.html", "style.css", "app.js", "worker.js", "mark.svg"):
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


if __name__ == "__main__":
    build()
