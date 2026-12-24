"use strict";

const boot = async () => {
    importScripts("wasm_exec.js");
    const go = new Go();
    const response = await fetch("blang.wasm");
    if (!response.ok) {
        throw new Error(`Could not load blang.wasm (HTTP ${response.status}).`);
    }
    const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
    go.run(instance).then(
        () => reportFailure("The Go runtime stopped."),
        (error) => reportFailure(error.message),
    );
    if (typeof self.bRun !== "function") {
        throw new Error("The Go runtime did not register bRun.");
    }
    self.onmessage = ({ data }) => {
        try {
            const result = self.bRun(data.source, data.input, data.profile, data.options);
            self.postMessage({ type: "result", result });
        } catch (error) {
            reportFailure(error.message);
        }
    };
    self.postMessage({ type: "ready" });
};

function reportFailure(message) {
    self.postMessage({ type: "failure", message });
}

boot().catch((error) => reportFailure(error.message));
