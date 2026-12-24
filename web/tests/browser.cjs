"use strict";

const assert = require("node:assert/strict");
const { execFileSync, spawnSync } = require("node:child_process");
const { readFile } = require("node:fs/promises");
const { createServer } = require("node:http");
const { resolve } = require("node:path");
const { chromium } = require("playwright");

const cli = process.argv[2];
if (!cli) throw new Error("Usage: node web/tests/browser.cjs /path/to/blang");

const root = resolve(__dirname, "../..");
const assets = new Map([
    ["/", ["index.html", "text/html"]],
    ["/style.css", ["style.css", "text/css"]],
    ["/playground.js", ["playground.js", "text/javascript"]],
    ["/worker.js", ["worker.js", "text/javascript"]],
    ["/wasm_exec.js", ["wasm_exec.js", "text/javascript"]],
    ["/blang.wasm", ["blang.wasm", "application/wasm"]],
]);
let missingAsset = "";
const server = createServer(async (request, response) => {
    const asset = assets.get(request.url);
    if (!asset || request.url === missingAsset) {
        response.writeHead(404).end();
        return;
    }
    try {
        const [file, type] = asset;
        const body = await readFile(resolve(root, "web", file));
        response.writeHead(200, { "Content-Type": type, "Cache-Control": "no-store" }).end(body);
    } catch {
        response.writeHead(500).end();
    }
});

async function selectExample(page, name) {
    await page.selectOption("#example", name);
}

async function start(page) {
    await page.click("#run");
}

async function waitForStatus(page, expected) {
    try {
        await page.waitForFunction(
            (status) => document.querySelector("#status").textContent === status,
            expected, { timeout: 5000 },
        );
    } catch (error) {
        const status = await page.textContent("#status");
        const diagnostics = await page.textContent("#diagnostics");
        throw new Error(`Expected status "${expected}", got "${status}". ${diagnostics}`, { cause: error });
    }
}

async function finish(page, expectedOutput, expectedStatus = "Finished") {
    await waitForStatus(page, expectedStatus);
    assert.equal(await page.textContent("#output"), expectedOutput);
    assert.equal(await page.isEnabled("#run"), true);
    assert.equal(await page.isEnabled("#cancel"), false);
}

async function sourceFromFixture(page, profile, name) {
    const file = resolve(root, "testdata", profile, name + ".b");
    await page.selectOption("#profile", profile);
    await page.fill("#source", await readFile(file, "utf8"));
    return file;
}

async function verify() {
    await new Promise((resolve, reject) => {
        server.once("error", reject);
        server.listen(0, "127.0.0.1", resolve);
    });
    let browser;
    try {
        browser = await chromium.launch({ executablePath: process.env.BLANG_CHROMIUM });
        console.log(`Chromium ${browser.version()}`);
        const page = await browser.newPage();
        await page.addInitScript(() => {
            window.workerCalls = { created: 0, posted: 0, terminated: 0 };
            window.Worker = class extends Worker {
                constructor(...args) {
                    super(...args);
                    window.workerCalls.created++;
                }
                postMessage(...args) {
                    window.workerCalls.posted++;
                    super.postMessage(...args);
                }
                terminate() {
                    window.workerCalls.terminated++;
                    super.terminate();
                }
            };
        });
        await page.goto(`http://127.0.0.1:${server.address().port}/`);

        // WEB-RUN. Reuse a worker for the three examples and check fresh state.
        await start(page);
        await finish(page, "hello, world!\n");
        assert.match(await page.textContent("#statistics"), /Output bytes 14$/);
        assert.equal(await page.evaluate(() => typeof window.bRun), "undefined");
        await selectExample(page, "printn");
        await start(page);
        await finish(page, "12345\n");
        await selectExample(page, "copy");
        await start(page);
        await finish(page, "Type something here.\n");
        await page.fill("#source", "count 4; main() { extrn count; printf(\"%d\", count++); }");
        await start(page);
        await finish(page, "4");
        const firstStats = await page.textContent("#statistics");
        await start(page);
        await finish(page, "4");
        assert.equal(await page.textContent("#statistics"), firstStats);
        assert.equal(await page.evaluate(() => window.workerCalls.created), 1);

        await page.fill("#source", 'PRINTF() ; main() { printf("ok"); }');
        await start(page);
        await finish(page, "ok");
        assert.match(await page.textContent("#diagnostics"), /resolve W_EXTERNAL_COLLISION/);

        // WEB-PARITY. Compare shared fixtures to the native CLI.
        for (const [profile, name, input] of [
            ["johnson", "EX-K-008", ""],
            ["thompson", "EX-T-025", ""],
            ["johnson", "J11-copy", "browser\n"],
            ["thompson", "T12-copy", "browser\n"],
        ]) {
            const file = await sourceFromFixture(page, profile, name);
            await page.fill("#input", input);
            const native = execFileSync(cli, ["run", "--profile=" + profile, file], { input });
            await start(page);
            await finish(page, native.toString("ascii"));
        }

        // Stable error, positioned diagnostic, and identical partial output.
        const file = await sourceFromFixture(page, "thompson", "PRINTF-limit-output");
        const native = spawnSync(cli, ["run", "--max-output=1", file], { encoding: "utf8" });
        assert.equal(native.status, 1);
        assert.match(native.stderr, /runtime E_OUTPUT_LIMIT/);
        await page.locator("summary").click();
        await page.fill("[name=maxOutput]", "1");
        await start(page);
        await finish(page, native.stdout, "Failed");
        assert.match(await page.textContent("#diagnostics"), /^editor\.b:\d+:\d+: runtime E_OUTPUT_LIMIT/);
        await page.fill("[name=maxOutput]", "1048577");
        await start(page);
        await finish(page, "", "Failed");
        assert.match(await page.textContent("#diagnostics"), /host E_USAGE/);
        await page.fill("[name=maxOutput]", "");

        // WEB-UTF8. Browser text travels as UTF-8 bytes through the B copy loop.
        for (const profile of ["johnson", "thompson"]) {
            await selectExample(page, "copy");
            await page.selectOption("#profile", profile);
            await page.fill("#input", "\uFEFFcafé 🌲");
            const copy = profile === "johnson" ? "J11-copy" : "T12-copy";
            const input = Buffer.from("\uFEFFcafé 🌲");
            const native = execFileSync(cli, [
                "run", "--profile=" + profile, resolve(root, "testdata", profile, copy + ".b"),
            ], { input });
            assert.deepEqual(native, input);
            await start(page);
            await finish(page, "\uFEFFcafé 🌲");

            await page.fill("#source", "main() { extrn putchar; putchar(255); putchar(226); putchar(130); }");
            await start(page);
            await finish(page, "\ufffd\ufffd");
            assert.match(await page.textContent("#statistics"), /Output bytes 3$/);

            await page.fill("#source", "main() {\n/* café */\n}");
            await start(page);
            await finish(page, "", "Failed");
            assert.match(await page.textContent("#diagnostics"), /^editor\.b:2:7: lex E_ASCII/);
        }

        // WEB-CANCEL / WEB-WORKER. The UI can paint and handle input while
        // the worker executes an infinite loop. A duplicate submit is ignored.
        await page.fill("#source", "main() { while (1) ; }");
        const before = await page.evaluate(() => window.workerCalls.posted);
        await start(page);
        await waitForStatus(page, "Running");
        await page.evaluate(() => document.querySelector("form").requestSubmit());
        await page.evaluate(() => new Promise(requestAnimationFrame));
        await page.locator("summary").click();
        assert.equal(await page.isEnabled("#run"), false);
        assert.equal(await page.textContent("#output"), "");
        assert.equal(await page.locator("#diagnostics").isVisible(), false);
        assert.equal(await page.evaluate(() => window.workerCalls.posted), before + 1);
        await page.click("#cancel");
        await waitForStatus(page, "Cancelled");
        assert.equal(await page.evaluate(() => window.workerCalls.terminated), 1);
        await selectExample(page, "hello");
        await start(page);
        await finish(page, "hello, world!\n");
        assert.equal(await page.evaluate(() => window.workerCalls.created), 2);

        // Cancel a request with a large source immediately after dispatch.
        await page.evaluate(() => {
            document.querySelector("#source").value = "main() {" + "1;".repeat(300000) + "}";
            document.querySelector("form").requestSubmit();
            document.querySelector("#cancel").click();
        });
        await waitForStatus(page, "Cancelled");
        assert.equal(await page.evaluate(() => window.workerCalls.terminated), 2);
        await selectExample(page, "printn");
        await start(page);
        await finish(page, "12345\n");

        // A lower work limit ends the infinite loop with a core diagnostic.
        await page.fill("#source", "main() { while (1) ; }");
        await page.locator("summary").click();
        await page.fill("[name=maxSteps]", "100000");
        await start(page);
        await finish(page, "", "Failed");
        assert.match(await page.textContent("#diagnostics"), /runtime E_STEP_LIMIT/);

        // Missing worker and wasm assets both surface a recoverable error.
        for (const asset of ["/worker.js", "/blang.wasm"]) {
            missingAsset = asset;
            await page.reload();
            await start(page);
            await waitForStatus(page, "Worker failed");
            assert.match(await page.textContent("#diagnostics"), /host E_WORKER/);
            assert.equal(await page.isEnabled("#run"), true);
            assert.equal(await page.isEnabled("#cancel"), false);
            missingAsset = "";
            await start(page);
            await finish(page, "hello, world!\n");
        }
        console.log("PASS: WEB-RUN, WEB-PARITY, WEB-UTF8, WEB-CANCEL, WEB-WORKER");
    } finally {
        await browser?.close();
        await new Promise((resolve) => server.close(resolve));
    }
}

verify().catch((error) => {
    console.error(error);
    process.exitCode = 1;
});
