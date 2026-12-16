# PLUOS for VS Code

Open a `.plu` file for syntax highlighting, bracket pairs, line comments and snippets. Try typing `main`, `record`, `match` or `test`.

Install the [PLUOS toolchain](https://github.com/im-anishraj/pluos) with `python -m pip install .` from its root. Set `pluos.executable` to the absolute path of the installed `pluos` command if it is outside your PATH.

In a trusted workspace, run **PLUOS: Check Current File** to see compiler diagnostics in Problems. **PLUOS: Run Current File** and **PLUOS: Test Current File** run in a terminal. Choose the entry file for multi-file programs. Commands save that file first. The extension never grants Python interop permissions.

Build the extension from this folder with `vsce package --no-dependencies`. Use **Extensions: Install from VSIX** to install the resulting package locally.
