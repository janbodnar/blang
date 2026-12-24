"use strict";

const examples = {
    hello: {
        profile: "johnson",
        source: `main() {
    printf("hello, world!*n");
}
`,
        input: "",
    },
    printn: {
        profile: "thompson",
        source: `printn(n, base) {
    extrn putchar;
    auto digit;
    if (digit = n/base) printn(digit, base);
    putchar(n%base + '0');
}

main() {
    extrn printn, putchar;
    printn(12345, 10);
    putchar('*n');
}
`,
        input: "",
    },
    copy: {
        profile: "johnson",
        source: `main() {
    extrn putchar, getchar;
    while (putchar(getchar()) != '*e') ;
}
`,
        input: "Type something here.\n",
    },
};

const form = document.querySelector("#run-form");
const source = document.querySelector("#source");
const input = document.querySelector("#input");
const profile = document.querySelector("#profile");
const example = document.querySelector("#example");
const run = document.querySelector("#run");
const cancel = document.querySelector("#cancel");
const output = document.querySelector("#output");
const status = document.querySelector("#status");
const diagnostics = document.querySelector("#diagnostics");
const statistics = document.querySelector("#statistics");

let worker;
let active = false;
let startupTimer;

function loadExample() {
    const selection = examples[example.value];
    source.value = selection.source;
    input.value = selection.input;
    profile.value = selection.profile;
}

function setBusy(busy) {
    active = busy;
    run.disabled = busy;
    cancel.disabled = !busy;
}

function setText(element, text) {
    element.textContent = text;
    element.hidden = text === "";
}

function formatDiagnostic({ filename, line, column, phase, code, message }) {
    const location = line ? `${filename}:${line}:${column}: ` : "";
    return `${location}${phase} ${code}: ${message}`;
}

function showResult(result) {
    output.textContent = result.output;
    const entries = [...result.diagnostics];
    if (result.error) entries.push(result.error);
    setText(diagnostics, entries.map(formatDiagnostic).join("\n"));
    const { workUnits, peakDepth, outputBytes } = result.statistics;
    setText(statistics, `Work units ${workUnits} · Peak depth ${peakDepth} · Output bytes ${outputBytes}`);
    status.textContent = result.error ? "Failed" : "Finished";
    setBusy(false);
}

function discardWorker() {
    clearTimeout(startupTimer);
    worker?.terminate();
    worker = undefined;
}

function failWorker(message) {
    discardWorker();
    setBusy(false);
    status.textContent = "Worker failed";
    setText(diagnostics, `host E_WORKER: ${message}`);
}

function startWorker(request) {
    const current = new Worker("worker.js");
    worker = current;
    startupTimer = setTimeout(() => failWorker("Initialization timed out."), 15000);
    current.onmessage = ({ data }) => {
        if (worker !== current) return;
        switch (data.type) {
        case "ready":
            clearTimeout(startupTimer);
            status.textContent = "Running";
            current.postMessage(request);
            break;
        case "result":
            showResult(data.result);
            break;
        case "failure":
            failWorker(data.message);
            break;
        }
    };
    current.onerror = (error) => {
        if (worker === current) failWorker(error.message || "Could not start the worker.");
    };
    current.onmessageerror = () => {
        if (worker === current) failWorker("Could not read the worker response.");
    };
}

form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (active) return;

    const options = {};
    for (const field of form.querySelectorAll("input[name]")) {
        if (field.value !== "") options[field.name] = field.valueAsNumber;
    }
    const request = { source: source.value, input: input.value, profile: profile.value, options };
    setBusy(true);
    output.textContent = "";
    setText(diagnostics, "");
    setText(statistics, "");

    try {
        if (worker) {
            status.textContent = "Running";
            worker.postMessage(request);
        } else {
            status.textContent = "Starting worker";
            startWorker(request);
        }
    } catch (error) {
        failWorker(error.message);
    }
});

cancel.addEventListener("click", () => {
    discardWorker();
    setBusy(false);
    status.textContent = "Cancelled";
});

example.addEventListener("change", loadExample);
for (const field of [source, input, profile]) {
    field.addEventListener("input", () => { example.value = ""; });
}
loadExample();
