const vscode = require("vscode");
const path = require("node:path");
const { execFile } = require("node:child_process");

function activate(context) {
    const problems = vscode.languages.createDiagnosticCollection("pluos");
    context.subscriptions.push(problems);
    let checkId = 0;

    async function execute(command) {
        const editor = vscode.window.activeTextEditor;
        const document = editor?.document;
        if (!vscode.workspace.isTrusted || document?.languageId !== "pluos") {
            return;
        }
        if (document.uri.scheme !== "file") {
            return vscode.window.showWarningMessage("Save a local .plu file first.");
        }
        if (document.isDirty && !(await document.save())) {
            return;
        }

        const file = document.fileName;
        const cwd = path.dirname(file);
        const cli = vscode.workspace.getConfiguration("pluos", document.uri).get("executable");
        const args = [command, file];
        if (command !== "check") {
            const scope = vscode.workspace.getWorkspaceFolder(document.uri) || vscode.TaskScope.Global;
            const task = new vscode.Task(
                { type: "pluos", command, file }, scope, command, "PLUOS",
                new vscode.ProcessExecution(cli, args, { cwd })
            );
            return vscode.tasks.executeTask(task);
        }

        const request = ++checkId;
        problems.clear();
        execFile(cli, [...args, "--json"], { cwd, timeout: 20000 }, (error, stdout) => {
            if (request !== checkId) return;
            try {
                const report = JSON.parse(stdout);
                if (report.ok) {
                    vscode.window.setStatusBarMessage("PLUOS check passed", 3000);
                    return;
                }
                for (const item of report.diagnostics) {
                    const uri = vscode.Uri.file(path.resolve(cwd, item.file));
                    const row = item.line - 1;
                    const source = vscode.workspace.textDocuments.find(d => d.uri.fsPath === uri.fsPath);
                    const col = source && row < source.lineCount
                        ? Array.from(source.lineAt(row).text).slice(0, item.column - 1).join("").length
                        : item.column - 1;
                    const range = new vscode.Range(row, col, row, col + 1);
                    const message = item.hint ? item.message + "\n" + item.hint : item.message;
                    const diagnostic = new vscode.Diagnostic(range, message, vscode.DiagnosticSeverity.Error);
                    diagnostic.source = "PLUOS";
                    diagnostic.code = item.code;
                    problems.set(uri, [diagnostic]);
                }
                vscode.commands.executeCommand("workbench.actions.view.problems");
            } catch {
                vscode.window.showErrorMessage(error?.message || "Unexpected PLUOS checker output.");
            }
        });
    }

    for (const cmd of ["check", "run", "test"]) {
        context.subscriptions.push(vscode.commands.registerCommand("pluos." + cmd, () => execute(cmd)));
    }
}

module.exports = { activate };
