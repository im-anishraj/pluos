# Runtime limits and private reports

PLUOS 0.1 is experimental. Run trusted programs and archives. The VM runs inside the Python process and provides no process isolation.

- `uses io` enables standard streams. `--input` lets the caller select the file used as stdin.
- `uses python` describes an effect. Each foreign call additionally needs an exact `--allow-python module.function` grant. The module's import code and callable run with the privileges of the Python process. Verify the import path, the package and its dependencies before granting access. The interpreter checks returned data after the call.
- `--steps N` counts bytecode instructions. A single instruction may process a large list, allocate memory, wait for input or execute arbitrary Python code. The counter cannot limit wall-clock time or memory. Each test defaults to one million instructions. Normal execution defaults to no instruction limit.
- The bootstrap VM limits active PLUOS calls to 256 and `range` to one million items. Source nesting, JSON depth and available memory also depend on the host. Input is read in full. Limit incoming payload sizes outside the program when necessary.
- A `.pyz` contains executable Python and bytecode. Only run archives from sources you trust. Do not put secrets into source literals or diagnostic messages.

Report suspected vulnerabilities using the repository's [private advisory form](https://github.com/im-anishraj/pluos/security/advisories/new). Include the affected revision, operating system, Python version, minimal reproduction and expected impact. Remove credentials and sensitive data. Avoid posting details publicly while a report is being investigated.
