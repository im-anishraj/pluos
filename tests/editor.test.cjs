// Exercise command registration and process arguments without installing into a user's editor.
const { test } = require("node:test");
const assert = require("node:assert/strict");
const path = require("node:path");
const fs = require("node:fs");
const vm = require("node:vm");
const extension = path.resolve(__dirname, "../editor/vscode");

function harness() {
    const state = { commands: {}, tasks: [], checks: [], diagnostics: [] };
    const document = {
        languageId: "pluos",
        fileName: path.join(extension, "two words.plu"),
        uri: { scheme: "file" },
    };
    const api = {
        workspace: {
            isTrusted: true, textDocuments: [],
            getConfiguration: () => ({ get: () => "pluos" }),
            getWorkspaceFolder: () => "test",
        },
        window: { activeTextEditor: { document } },
        commands: {
            registerCommand: (name, action) => { state.commands[name] = action; },
            executeCommand: () => {},
        },
        languages: { createDiagnosticCollection: () => ({
            clear: () => { state.diagnostics = []; },
            set: (uri, entries) => state.diagnostics.push(...entries),
        }) },
        tasks: { executeTask: task => state.tasks.push(task) },
        ProcessExecution: class { constructor(cli, args) { this.cli = cli; this.args = args; } },
        Task: class { constructor(def, scope, name, source, execution) { this.execution = execution; } },
        Diagnostic: class {},
        DiagnosticSeverity: { Error: 0 },
        Range: class {},
        Uri: { file: name => ({ fsPath: name }) },
    };
    const mod = {};
    const mocks = {
        vscode: api,
        "node:path": path,
        "node:child_process": { execFile: (...args) => state.checks.push(args) },
    };
    vm.runInNewContext(fs.readFileSync(path.join(extension, "extension.js"), "utf8"), {
        module: mod, require: name => mocks[name],
    });
    mod.exports.activate({ subscriptions: [] });
    return { ...state, api, document, state };
}

test("manifest commands match registration and never execute in restricted mode", async () => {
    const { api, commands, tasks, checks } = harness();
    const manifest = require(path.join(extension, "package.json"));
    api.workspace.isTrusted = false;
    for (const item of manifest.contributes.commands) await commands[item.command]();
    assert.equal(tasks.length + checks.length, 0);
});

test("run and test preserve file paths as a single argument", async () => {
    const { commands, tasks, document } = harness();
    for (const action of ["run", "test"]) {
        await commands["pluos." + action]();
        const job = tasks.pop().execution;
        assert.equal(job.cli, "pluos");
        assert.deepEqual(Array.from(job.args), [action, document.fileName]);
    }
});

test("check consumes structured compiler errors", async () => {
    const { commands, checks, document, state } = harness();
    await commands["pluos.check"]();
    const [cli, args, options, done] = checks[0];
    assert.equal(cli, "pluos");
    assert.deepEqual(Array.from(args), ["check", document.fileName, "--json"]);
    assert.equal(options.cwd, extension);
    done(new Error("exit 1"), JSON.stringify({ok: false, diagnostics: [
        { file: "two words.plu", line: 2, column: 3, code: "E201", message: "unknown binding" }
    ]}));
    assert.equal(state.diagnostics[0].code, "E201");
});
