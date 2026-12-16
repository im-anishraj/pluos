"""Build a reproducible Python zip application containing runtime and bytecode."""

import json
import zipfile
from importlib import metadata
from pathlib import Path

from .bytecode import Program

RUNTIME = ("__init__", "diagnostics", "model", "bytecode", "data", "runtime", "runner")


def license_text(package: Path) -> str:
    source = package.parent / "LICENSE"
    if source.is_file() and (package.parent / "pyproject.toml").is_file():
        return source.read_text(encoding="utf-8")
    dist = metadata.distribution("pluos")
    for file in dist.files or ():
        if file.name == "LICENSE" and ".dist-info/" in str(file):
            return file.read_text(encoding="utf-8")
    raise OSError("missing PLUOS license in installation")


def build(program: Program, output: Path) -> None:
    if output.suffix != ".pyz":
        raise ValueError("the output must have a .pyz extension")
    package = Path(__file__).parent
    packed = program.pack()
    packed["routines"] = {k: v for k, v in packed["routines"].items() if not k.startswith(":")}
    files = {
        "__main__.py": "from pluos.runner import bundled\nraise SystemExit(bundled())\n",
        "program.json": json.dumps(packed, separators=(",", ":")),
        "LICENSE": license_text(package),
    }
    for module in RUNTIME:
        files[f"pluos/{module}.py"] = (package / f"{module}.py").read_text(encoding="utf-8")
    with zipfile.ZipFile(output, "x") as archive:
        for name, content in files.items():
            entry = zipfile.ZipInfo(name)
            entry.create_system = 3
            archive.writestr(entry, content, compress_type=zipfile.ZIP_DEFLATED)
