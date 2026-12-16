# PLUOS for VS Code

Open a `.plu` file for syntax highlighting, bracket pairs, line comments and snippets. Try typing `main`, `record`, `match` or `test`.

Extract the [native PLUOS CLI](https://github.com/im-anishraj/pluos/releases/latest) for your platform. Set `pluos.executable` to the absolute path of the installed `pluos` command if it is outside your PATH.

In a trusted workspace, run **PLUOS: Check Current File** to see compiler diagnostics in Problems. **PLUOS: Run Current File** and **PLUOS: Test Current File** run in a terminal. Choose the entry file for multi-file programs. Commands save that file first. For package imports, run `pluos install` in the project directory before checking the entry file.

Build the extension from this folder with `vsce package --no-dependencies`. Use **Extensions: Install from VSIX** to install the resulting package locally.
