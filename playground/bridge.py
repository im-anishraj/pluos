"""Single-file PLUOS programs in the browser. Never evaluate user input as Python."""

import io
import json

from pluos.compiler import compile_declarations
from pluos.diagnostics import Diagnostic
from pluos.parser import Parser
from pluos.runtime import Result, VM


class Output(io.StringIO):
    def write(self, text: str) -> int:
        if self.tell() + len(text) > 32_768:
            raise ValueError("Output exceeded the playground limit of 32,768 characters.")
        return super().write(text)


def run(source: str, stdin: str, action: str) -> str:
    output = Output()
    success = False
    try:
        program = compile_declarations(Parser(source, "main.plu").declarations())
        if action == "check":
            output.write("Check passed.")
        elif action == "test":
            tests = [name for name in program.routines if name.startswith(":")]
            if not tests:
                raise ValueError(
                    'No tests found. Add a test such as test "sum" { assert(1 + 1 == 2) }'
                )
            for name in tests:
                VM(program, io.StringIO(), output, steps=100_000).run(name)
                output.write(f"PASS {name[1:]}\n")
        else:
            if "main" not in program.routines:
                raise ValueError("Add fn main() to run this program.")
            result = VM(program, io.StringIO(stdin), output, steps=100_000).run()
            if isinstance(result, Result) and not result.success:
                raise ValueError(f"error: {result.value}")
        success = True
        text = output.getvalue()
    except Diagnostic as exc:
        text = output.getvalue() + exc.render({"main.plu": source})
    except (ValueError, RecursionError) as exc:
        text = output.getvalue() + str(exc)
    return json.dumps({"success": success, "text": text})
