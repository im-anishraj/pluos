const el = (id) => document.getElementById(id);
const code = el("code");
const input = el("input");
const example = el("example");
const output = el("output");
const status = el("status");
const actions = document.querySelectorAll("[data-action]");
const drafts = new Map();
const hints = {
  power: 'Try a string instead of a number for "watts", then run the program again.',
  tour: "Run the factorial program, or choose Test to compare recursion with a loop.",
  hello: "Edit the greeting and press Ctrl + Enter or ⌘ + Enter to run.",
};

let samples;
let worker;
let timer;
let current;
let busy = false;
let ready = false;

const token = /\/\/[^\n]*|"(?:\\.|[^"\\\n])*"|\b(?:fn|uses|let|record|return|var|test|if|else|match|for|while|in|not|and|or|true|false|unit|extern|use)\b|\b[A-Z]\w*\b|\b[a-z_]\w*(?=\s*\()|\b\d+(?:\.\d+)?|\|>|->|\?|=>/g;
function highlight() {
  // Use text nodes so that source text can never introduce markup.
  const source = code.value;
  const fragment = document.createDocumentFragment();
  let start = 0;
  for (const match of source.matchAll(token)) {
    const word = match[0];
    fragment.append(source.slice(start, match.index));
    const span = document.createElement("span");
    span.className = word.startsWith("//") ? "comment" : word[0] === '"' ? "str" :
      /^[A-Z]/.test(word) ? "type" : /^\d/.test(word) ? "num" :
      /^[?|=>-]/.test(word) ? "op" : ["main", "print", "sum", "read", "ok", "err", "assert"].includes(word) ||
        /^\(/.test(source[match.index + word.length]) ? "fn" : "kw";
    span.textContent = word;
    fragment.append(span);
    start = match.index + word.length;
  }
  fragment.append(source.slice(start) + "\n");
  el("colors").replaceChildren(fragment);
  el("numbers").textContent = source.split("\n").map((_, i) => i + 1).join("\n") + "\n";
  syncScroll();
}

function syncScroll() {
  el("colors").style.width = code.clientWidth + "px";
  el("colors").style.height = el("numbers").style.height = code.clientHeight + "px";
  el("numbers").scrollTop = el("colors").scrollTop = code.scrollTop;
  el("colors").scrollLeft = code.scrollLeft;
}

function display(message, text, style = "") {
  status.textContent = message;
  output.textContent = text;
  output.className = status.className = style;
  output.scrollTop = 0;
}

function controls() {
  for (const button of actions) button.disabled = !ready || busy;
  for (const button of [example, el("toggle"), el("restore"), el("copy")]) {
    button.disabled = !samples || busy;
  }
  code.disabled = input.disabled = !samples;
  code.readOnly = input.readOnly = busy;
}

function edited() {
  el("toggle").textContent = input.value === samples.invalid ? "Use valid data" : "Try wrong type";
  if (ready) display("Ready", "Press Run to execute main.plu.");
}

function loadExample(reset = false) {
  if (current && !reset) drafts.set(current, [code.value, input.value]);
  current = example.value;
  if (reset) drafts.delete(current);
  [code.value, input.value] = drafts.get(current) ??
    [samples[current], current === "power" ? samples.readings : ""];
  code.scrollTop = code.scrollLeft = input.scrollTop = 0;
  el("hint").textContent = hints[current];
  el("toggle").hidden = current !== "power";
  highlight();
  edited();
}

function failed(message) {
  clearTimeout(timer);
  worker?.terminate();
  ready = busy = false;
  display("Stopped", message, "err");
  el("retry").hidden = false;
  controls();
}

function watchDownload() {
  clearTimeout(timer);
  timer = setTimeout(() => failed("Download stalled. Check your connection and retry."), 90000);
}

async function start() {
  el("retry").hidden = true;
  display("Loading runtime…", "The first visit downloads the compiler and WebAssembly runtime.");
  try {
    if (!samples) {
      const response = await fetch("./examples.json");
      if (!response.ok) throw new Error("Failed to load examples");
      samples = await response.json();
      loadExample();
      controls();
    }
    worker = new Worker("./worker.js", { type: "module" });
    watchDownload();
    worker.onerror = (event) => failed(event.message || "The compiler could not start. Retry in a WebAssembly-enabled browser.");
    worker.onmessage = ({ data }) => {
      clearTimeout(timer);
      if (data.progress) {
        watchDownload();
        const size = (data.progress / 1_000_000).toFixed(1);
        display("Loading runtime…", size + " MB loaded. You can edit the program while it loads.");
        return;
      }
      if (data.failed) return failed(data.message || "The runtime stopped. Retry to reload it and keep your edits.");
      busy = false;
      if (data.ready) {
        ready = true;
        display("Ready", "Press Run to execute main.plu.");
      } else {
        display(data.success ? "Passed" : "Error", data.text || "Finished without output.",
          data.success ? "ok" : "err");
        if (window.matchMedia("(max-width: 850px)").matches) {
          output.closest(".pane").scrollIntoView({ block: "nearest" });
        }
      }
      controls();
    };
  } catch {
    failed("The playground could not load. Check your connection and retry.");
  }
}

function execute(action) {
  if (!ready || busy) return;
  busy = true;
  controls();
  display("Running…", "");
  timer = setTimeout(() => failed("Execution exceeded five seconds. Retry to restart the worker."), 5000);
  worker.postMessage({ source: code.value, input: input.value, action });
}

for (const button of actions) button.onclick = () => execute(button.dataset.action);
el("retry").onclick = start;
el("restore").onclick = () => loadExample(true);
example.onchange = () => loadExample();
el("copy").onclick = async () => {
  try {
    await navigator.clipboard.writeText(code.value);
    el("copy").textContent = "Copied";
  } catch {
    code.select();
    el("copy").textContent = "Selected";
  }
  setTimeout(() => { el("copy").textContent = "Copy"; }, 1800);
};
el("toggle").onclick = () => {
  input.value = input.value === samples.invalid ? samples.readings : samples.invalid;
  edited();
};
code.oninput = () => { highlight(); edited(); };
input.oninput = edited;
code.onscroll = syncScroll;
new ResizeObserver(syncScroll).observe(code);
document.addEventListener("keydown", (event) => {
  if ((event.ctrlKey || event.metaKey) && event.key === "Enter") {
    event.preventDefault();
    execute("run");
  }
});
start();
