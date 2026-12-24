# B compiler: work batches for DeepSeek (spec v3)  

This plan implements **`blang-spec.md` (v3)**. Keep the two documents  
synchronized. Their batch numbers are identical. The older verification  
transcripts use the original CLI path. Batch 9 records the rename and the  
commands for the current tree.  

How to use this file:  

- Give DeepSeek **one batch at a time**.  
- With every batch, paste the common preamble below, attach `blang-spec.md`,  
  and attach the current repository (or the files listed under Input).  
- Do not start the next batch until the current batch's Done when checks pass  
  on your machine.  
- Batch 1 requires Jan's acceptance of conformance and decisions before  
  compiler code begins. Checkpoints marked ★ are useful for a second opinion;  
  they do not introduce additional mandatory approval gates.  
- These are implementation instructions only when implementation is  
  authorized. A request to review or edit the plan/spec does not authorize  
  building the compiler.  

| Batch | Topic | Code? | Checkpoint | Finished |
|---|---|---|---|---|
| 1 | Conformance, grammar and decision records — approved | No compiler code | ★ | Yes |
| 2 | Project, profiles, diagnostics contracts and lexer | Yes | | Yes |
| 3 | Parser and AST | Yes | ★ | Yes |
| 4 | Name resolution | Yes | | Yes |
| 5 | Word memory, addresses and data layout | Yes | | Yes |  
| 6 | Compiler and VM | Yes | ★ | Yes |  
| 7 | Runtime library and full test suites | Yes | | Yes |  
| 8 | WebAssembly and demo page | Yes | | Yes |  
| 9 | Documentation and final review | Mostly docs | ★ | Yes |  

---

## Common preamble (paste at the start of every batch)  

> You are continuing a historically faithful B implementation in Go, specified  
> by the attached `blang-spec.md` (v3).  
>
> Authority: the selected profile's normative manual, then approved  
> `CONFORMANCE.md`/`COMPATIBILITY.md`, then the spec's implementation  
> requirements and defaults. Decisions cannot override an unambiguous manual  
> rule. If evidence conflicts, stop the affected work, explain the conflict  
> and propose a correction; do not silently change behavior. Continue only  
> independent work that the conflict cannot affect.  
>
> Rules for this batch:  
> - Do only this batch. Do not start later batches or refactor earlier code  
>   unless this batch requires it; explicitly list such changes.  
> - Go 1.22+, standard library only. Write clean, commented code suitable for  
>   teaching.  
> - Preserve evidence labels: documented, inferred, chosen behavior,  
>   unsupported. Do not present an implementation default as a historical fact  
>   or fabricate a citation for an absence.  
> - Track stable requirement IDs from spec section 11.5 and stable test IDs in  
>   `docs/requirements.md`. Record profile-specific subcases and decision IDs.  
>   Keep conformance tests distinct from implementation-policy tests.  
> - Output complete files, not fragments or diffs.  
> - End with: (1) files created/changed, (2) exact verification commands and  
>   observed results, (3) open questions, gaps and new decision entries. If a  
>   command was not run, say so.  

---

## Batch 1 — Conformance, grammar and decisions ★  

**Input:** `blang-spec.md` v3. Read both normative manuals:  

- Thompson: https://www.nokia.com/bell-labs/about/dennis-m-ritchie/kbman.html  
- Johnson: https://www.nokia.com/bell-labs/about/dennis-m-ritchie/bref.html  

Read Kernighan's tutorial for examples and background; identify and record its  
exact URL. It does not override Johnson. If a required normative source cannot  
be accessed, report the blockage and stop dependent conformance work; do not  
substitute memory.  

**Goal:** freeze the evidence, grammar and behavior choices before coding.  

**Status (2026-12-24):** all batch 1 documents are prepared in this project,  
including `BATCH1-REVIEW.md`. Document checks have passed as recorded there.  
Jan explicitly approved the decisions in chat on 2026-12-24. Batch 1 was  
marked finished at that approval.  

**Deliverables:**  

1. `CONFORMANCE.md`: complete the section 2 table with evidence statuses and  
   manual sections or decision references. Publish the reconciled grammar from  
   section 8.1. A source-silent cell must say so; absence is not automatically  
   proof of rejection.  
2. `COMPATIBILITY.md`: one entry per original verification question, **and  
   every chosen policy**, with profile, stable decision ID, evidence,  
   rationale and expected tests. Record departures from historical  
   hardware/toolchain behavior explicitly.  
3. Source provenance per R-SOURCES, including retrieval dates and checksums;  
   source snapshots only when redistribution permits. List suspected OCR  
   errors and corrections separately from language choices, using scans where  
   available.  
4. `testdata/examples.md`: inventory every example program in both manuals and  
   the tutorial, including incomplete function examples. Record source  
   section/profile and planned runnable/adapted/excluded status, with  
   dependencies/adaptations explained. Do not claim a test already exists.  
5. `docs/requirements.md`: initial mapping for every section 11.5 requirement,  
   including planned test IDs, profile subcases, decision links, unresolved  
   questions and exclusions.  

**Resolve in particular:**  

- Thompson self-recursion; first-use implicit externals in Johnson; textual  
  declaration visibility, nested declarations and collisions.  
- Complete assignment-token lists, identifier lengths/reserved words, octal  
  8/9, return parentheses and constant-only positions (string, signed value  
  and extent restrictions).  
- Johnson's entire VALUE/TRUTH table: propagation through `!` and conditional  
  expressions, short circuiting and ordinary bitwise `|`/`^`.  
- Arithmetic boundary policies, evaluation order, single-evaluation  
  destinations, and missing/extra user arguments.  
- Short constants vs string layout, per-profile `putchar` packed  
  output/suppression/return value, host byte mapping and formatting fallbacks.  
- Function cells vs code values, unsigned pointer decoding, recursive label  
  handling, portable code-token encoding and its historical departures.  
- Johnson compound-body `break` interpretation, case validity and fallthrough.  
- Initialization/allocator policies, runtime arities/results, builtin  
  overrides, resource budgets and diagnostic contracts.  

Where a manual is silent, review and record the spec's chosen default rather  
than conducting open-ended research or inventing a historical claim. If a  
default conflicts with clear evidence, propose the correction and update all  
affected records before acceptance.  

**Out of scope:** compiler/VM Go code.  

**Done when:** every original verification question and chosen behavior has a  
record; every conformance cell has an honest evidence/reference status; the  
grammar and planned tests are reconciled; and **Jan has read and accepted the  
decisions**. Present these artifacts and wait before batch 2.  

---

## Batch 2 — Project, profiles, diagnostics contracts and lexer  

**Input:** spec v3, approved batch 1 artifacts.  

**Goal:** tokenize either profile with consistent diagnostics and options  
contracts.  

**Deliverables:**  

- `go.mod`, spec section 1 directory structure; isolate js/wasm-specific code  
  so native `go test ./...` works.  
- `b/profile.go`: profile data/features from approved conformance records.  
- Shared diagnostic types/codes, source positions and execution-option  
  defaults/contracts (actual execution follows later).  
- `b/lexer.go`, lexer unit tests, and `cmd/b/main.go` supporting  
  `b tokens [--profile=...] file.b`.  
- Updated requirement/test mapping for R-PROFILE, R-LEX, relevant  
  R-CLI/R-API/R-DIAGNOSTICS cases.  

**Must handle:** comments, permitted name characters (digits after the first),  
keyword sets per profile, documented lengths, ASCII source policy, LF/CRLF/tab  
positions, decimal/octal accumulation without host overflow, literal range,  
escapes, malformed literals/comments, constant packing, greedy `=op`, and  
profile-specific tokens. Reject C syntax without globally reserving otherwise  
legal identifier names.  

Test `x=-1`, the complete approved assignment list, octal 8/9 decisions,  
unknown escapes, empty/overlong char constants, non-ASCII source and both  
profile selectors. Apply Johnson token decisions from batch 1 rather than  
assuming Thompson behavior.  

**Done when:** `go test ./...` passes, the CLI builds, and token output shows  
`=-` as one token with correct positions; lexer requirement rows identify  
passing tests and any remaining gaps.  

**Verification:** Go 1.27.0 ran both test packages successfully. With CRLF  
followed by a tab-indented `break`, both CLI profiles printed `=-` at 1:2 and  
integer `1` at 1:4. Thompson classified `break` at 2:9 as a name and Johnson  
classified it as a keyword. The workspace lacks usable Git metadata, so the  
build used `-buildvcs=false`.  

```sh
GOCACHE=/tmp/blang-go-cache go test -count=1 ./...
GOCACHE=/tmp/blang-go-cache go build -buildvcs=false -o /tmp/blang-go-cache/b ./cmd/b
printf 'x=-1\r\n\tbreak\n' > /tmp/blang-go-cache/tokens.b
/tmp/blang-go-cache/b tokens /tmp/blang-go-cache/tokens.b
/tmp/blang-go-cache/b tokens --profile=johnson /tmp/blang-go-cache/tokens.b
python3 docs/check_batch1.py
```

See the [requirement and test mapping](docs/requirements.md) for cases still  
pending. The batch introduced no new compatibility decisions.  


---

## Batch 3 — Parser and AST ★  

**Input:** repository after batch 2 and resolved grammar.  

**Goal:** parse complete programs using the approved per-profile grammar.  

**Deliverables:** `b/ast.go`, `b/parser.go`, readable  
`b ast [--profile=...] file.b`, parser tests and requirement mappings for  
R-GRAMMAR/R-EXPR and relevant R-CONTROL/R-LIMITS cases.  

**Must handle:**  

- Scalar/vector/function definitions, Thompson unbracketed multi-ival objects,  
  profile-specific auto syntax and constant positions.  
- Declaration-as-statement structure, labels/cases/default, computed goto,  
  switch syntax, return forms, null statements and nearest-if binding of else.  
- Full precedence/associativity, prefix/postfix operators, lvalue syntax  
  validation and expression callees (`f(x)`, `(*fp)(x)`, `v[2](x)`).  
- Clear acceptance/rejection pairs for dialect differences and unsupported C  
  constructions; preserve legal uses of nonreserved names.  
- Parser nesting ceiling and cancellation without uncontrolled host recursion.  

**Out of scope:** name binding and execution semantics.  

**Done when:** `go test ./...` passes; all planned runnable/adapted examples  
parse with documented adaptations; malformed input produces positioned errors;  
nesting-limit tests pass.  

**Verification:** Both Go test packages passed normally and with the race  
detector. The CLI built and `go vet` completed successfully. The AST tests  
checked Thompson and Johnson output, error positions and stream behavior. The  
source check passed all 92 planned example entries in 96 cases, including four  
expected lvalue errors. [Example adaptations](testdata/examples.md#progress)  

```sh
GOCACHE=/tmp/blang-go-cache go test -count=1 ./...
GOCACHE=/tmp/blang-go-cache go test -race -count=1 ./...
GOCACHE=/tmp/blang-go-cache go vet ./...
GOCACHE=/tmp/blang-go-cache go build -buildvcs=false -o /tmp/blang-go-cache/b ./cmd/b
python3 docs/check_batch3_examples.py /tmp/blang-go-cache/b /tmp/blang-nokia-{kbman,bref,btut}.html
python3 docs/check_batch1.py
```

The batch added the parser and AST, extended the existing profile feature  
table and CLI, and recorded implementation details under D-GRAMMAR and  
D-LIMITS. It added no new compatibility decision IDs. Evaluated extents,  
binding and control validity follow in later batches.  
[Requirement and test mapping](docs/requirements.md#batch-3-interface)  

---

## Batch 4 — Name resolution  

**Input:** repository after batch 3.  

**Goal:** a separate `b/resolve.go` pass deciding  
auto/argument/external/internal bindings in textual order.  

**Must handle:**  

- Thompson internal-name errors and the approved self-recursion rule; Johnson  
  implicit external based on the first token occurrence.  
- Function-wide label visibility, forward references, nested textual  
  declarations without C block scope, no retroactive reclassification and  
  explicit declaration collisions.  
- `f(x)`, `(f)(x)`, `(*f)(x)`, prior non-call use, whitespace/comments, auto  
  callees and vector-element callees.  
- Entire-program external namespace and unresolved symbols, forward  
  initializers, builtin replacement, entry-point validation and labels used as  
  values.  
- Symbol annotations usable by the compiler; source-positioned diagnostics.  

Map R-RESOLVE/R-SCOPE and related R-DATA/R-ADDRESS cases.  

**Done when:** resolution tests pass for both profiles, including  
accepted/rejected first-use forms, recursive `printn`, nested declarations,  
duplicates and builtin override. `go test ./...` passes.  

**Verification:** Both Go test packages passed normally and with the race  
detector. The CLI built and `go vet` passed. The existing example syntax check  
passed 92 entries in 96 parser cases. The native build used `-buildvcs=false`  
because the workspace has no usable Git metadata.  

```sh
GOCACHE=/tmp/blang-go-cache go test -count=1 ./...
GOCACHE=/tmp/blang-go-cache go test -race -count=1 ./...
GOCACHE=/tmp/blang-go-cache go vet ./...
GOCACHE=/tmp/blang-go-cache go build -buildvcs=false -o /tmp/blang-go-cache/b ./cmd/b
python3 docs/check_batch3_examples.py /tmp/blang-go-cache/b /tmp/blang-nokia-{kbman,bref,btut}.html
python3 docs/check_batch1.py
```

Batch 4 added `b/resolve.go` and `b/resolve_test.go`, extended the machine  
profile with code-token shape information, and updated the test mapping and  
compatibility test statuses. It added no new compatibility decision IDs.  
Numeric entry values with a code-token shape still require a registry check  
at runtime. Layout and execution checks follow in batches 5 and 6.  
[Requirement and test mapping](docs/requirements.md#batch-4-interface)  

---

## Batch 5 — Word memory, addresses and data layout  

**Input:** repository after batch 4.  

**Goal:** machine foundations tested independently before code generation.  

**Deliverables:** word arithmetic, character packing/access, memory,  
layout/frame and heap-allocation modules (for example `word.go`, `memory.go`,  
`layout.go`), with tests and mappings for  
R-ARITH/R-ADDRESS/R-FRAME/R-CHAR/R-DATA and allocation portions of  
R-RUNTIME/R-LIMITS.  

**Must handle:**  

- 16/36-bit normalization, signed comparison, low-bit multiplication,  
  zero-fill shifts including W, rejected counts, division/remainder and  
  zero-divisor/minimum-word boundaries.  
- Distinct constant/string alignment, EOT boundary/empty strings, writable  
  literals, character masking and checked address extraction.  
- Unsigned Thompson pointer patterns above 32767; Johnson low-18-bit decoding;  
  chosen code-token ranges/registry limits.  
- External cells and forward name-address initializers, vector pointer cells  
  separate from elements, unbracketed Thompson layout, per-profile vector  
  lengths.  
- Actual/formal argument slots in source order, extra/missing arguments, all  
  autos allocated/initialized at entry.  
- Static/heap/stack layout, capacity checks, first-fit reuse/coalescing,  
  wrong-size/double-free detection and memory/work accounting hooks.  

**Done when:** unit tests pass, including the original wrap/shift/vector-size  
checks, short constant vs string layouts, address decoding, function-cell  
initializer distinction, large 36-bit products, allocation failure and  
heap/stack collision. Native `go test ./...` passes.  

Implemented `b/word.go`, `b/layout.go`, and `b/memory.go` with dedicated tests  
for both profiles. The resolver now retains literal occurrences in source  
order. The profile table records address widths separately from word widths.  
The spec file tree and requirement catalog record the new modules.  
[Requirement and test mapping](docs/requirements.md#batch-5-interface)  

Both Go test packages passed normally and with the race detector. Vet and the  
native CLI build passed. The example check covered 92 entries in 96 parser  
cases. The document check validated the provenance manifest format. Source-body  
checksum verification remains pending. The CLI build disabled VCS stamping  
because the workspace has no usable Git metadata.  

```sh
GOCACHE=/tmp/blang-go-cache go test -count=1 ./...
GOCACHE=/tmp/blang-go-cache go test -race -count=1 ./...
GOCACHE=/tmp/blang-go-cache go vet ./...
GOCACHE=/tmp/blang-go-cache go build -buildvcs=false -o /tmp/blang-go-cache/b ./cmd/b
python3 docs/check_batch3_examples.py /tmp/blang-go-cache/b /tmp/blang-nokia-{kbman,bref,btut}.html
python3 docs/check_batch1.py
```

The registry assigns tokens in builtin, user function and label cell order.  
The implementation follows the approved compatibility decisions. Call and goto  
execution, runtime builtins, executable examples and the browser remain later  
work.  

**Estimated total project work completed: 52%.** Batches 1–5 account for  
roughly half the effort across all nine batches. The compiler and VM plus  
the runtime and executable fixtures make up most of the remaining 48%,  
followed by WebAssembly and final review.  

---

## Batch 6 — Compiler and VM ★  

**Input:** repository after batch 5.  

**Goal:** run B programs end to end with bounded execution.  

**Deliverables:**  

- `b/compiler.go`: AST -> VM code with separate lvalue/rvalue paths and  
  VALUE/TRUTH context rules.  
- `b/vm.go`: memory-resident frames, calls through numeric function values,  
  label/goto handling, while/switch/fallthrough and approved Johnson break  
  targeting.  
- Temporary `putchar`/`getchar` using the already approved final semantics;  
  full runtime is batch 7.  
- `b dis` and `b run`, each accepting profile selection; run options, stream  
  separation and exit statuses per R-CLI.  
- Structured runtime diagnostics, partial-output preservation, cancellation  
  and centralized work/depth/memory/output accounting.  

**Must demonstrate:** `=-`, factorial, recursive `printn`, argument walking  
and extra/missing arguments, calls through `v[0](x)` and `(*p)(x)`, reassigned  
function cells, computed goto with recursive activation policy, switch  
fallthrough/nesting, Johnson compound-body break rules, bare/fallthrough  
returns and builtin replacement.  

For expressions, prove single evaluation of side-effecting lvalues, chosen  
operand/call order, conditional branch selection and every relevant  
VALUE/TRUTH table row. Do not conflate associativity with order.  

Map R-EVAL/R-TRUTH/R-CONTROL/R-VM and completed  
R-API/R-CLI/R-DIAGNOSTICS/R-LIMITS cases.  

**Done when:** `go test ./...` passes and the demonstrations produce expected  
results. Infinite execution, depth/output/memory limits, invalid  
calls/gotos/addresses and cancellation produce their stable errors without Go  
panics. Native CLI exit-status/stream tests pass. No ad hoc alternate runtime  
semantics remain.  

**Batch 6 report**  

Added the compiler, VM and character I/O in `b/compiler.go`, `b/vm.go` and  
`b/runtime.go`, with tests alongside each. Updated the shared diagnostics and  
memory work-counter comment. Extended the native CLI and its tests in  
`cmd/b`, and updated [requirement and test traceability](docs/requirements.md).  

Factorial, recursive `printn`, argument walking and indirect calls execute in  
both profiles. The suite also verifies evaluation order, Johnson truth  
propagation, switch and break behavior, current-activation goto, builtin  
overrides, cancellation and limit boundaries.  

The test suite passed normally and with the race detector. Vet and the native  
build passed. The earlier parser check passed all 92 example entries in 96  
cases. The document audit passed. Both native profiles printed `OK` with  
status 0. Disassembly printed a listing with status 0. A one-byte output  
limit retained `O` and returned status 1 with `E_OUTPUT_LIMIT`. A zero limit  
returned status 2 with `E_USAGE` and empty stdout.  

```sh  
GOCACHE=/tmp/blang-go-cache go test -count=1 ./...  
GOCACHE=/tmp/blang-go-cache go test -race -count=1 ./...  
GOCACHE=/tmp/blang-go-cache go vet ./...  
GOCACHE=/tmp/blang-go-cache go build -o /tmp/blang-go-cache/b ./cmd/b  
python3 docs/check_batch1.py  
python3 docs/check_batch3_examples.py /tmp/blang-go-cache/b /tmp/blang-nokia-{kbman,bref,btut}.html  
printf '%s\n' "main() { extrn putchar; putchar('OK'); }" > /tmp/blang-go-cache/batch6.b  
/tmp/blang-go-cache/b dis /tmp/blang-go-cache/batch6.b  
/tmp/blang-go-cache/b run --profile=thompson /tmp/blang-go-cache/batch6.b  
/tmp/blang-go-cache/b run --profile=johnson /tmp/blang-go-cache/batch6.b  
/tmp/blang-go-cache/b run --max-output=1 /tmp/blang-go-cache/batch6.b  
/tmp/blang-go-cache/b run --max-output=0 /tmp/blang-go-cache/batch6.b  
```  

The batch follows the approved decisions and adds no compatibility decision  
IDs. Reserved builtins other than `getchar` and `putchar` return  
`E_BUILTIN`. The library and executable fixtures are Batch 7 work. Wasm and  
browser verification are scheduled for Batch 8.  

**Estimated total project work completed is 74%.** Batches 1–5 accounted for  
about 52%, and the compiler, VM and native execution add about 22 points.  
The remaining 26% covers the full runtime and fixture suite, followed by  
WebAssembly and final documentation and review.  

---

## Batch 7 — Runtime library and full test suites  

**Input:** repository after batch 6.  

**Goal:** complete the runtime subset and executable conformance/policy  
coverage.  

**Deliverables:**  

- `b/runtime.go`: `char`, `lchar`, `getchar`, per-profile `putchar`, `printf`,  
  `exit`, and Johnson `getvec`/`rlsevec` with approved arities/results and  
  error behavior.  
- B fixtures for every test in spec sections 11.1/11.2 plus section 11.4  
  boundary/integration cases.  
- Fixture runner for `.b`, optional raw `.input`, `.expected`, `.error.json`  
  and `.options.json`; compare output byte-for-byte, check error phase/code  
  and optional source location/message. Runtime-error cases can also assert  
  partial output.  
- Tests for every runnable/adapted example; update `testdata/examples.md` from  
  planned to actual statuses.  
- `docs/requirements.md` reconciled with actual tests, separating historical  
  conformance from chosen behavior.  

**Must test:** all formatting conversions and fallbacks, missing/extra  
arguments, minimum-word formatting, packed-character suppression, host  
byte/9-bit encoding policy, repeated EOF and reader/writer failures; heap  
reuse/coalescing and invalid frees; runtime scans/allocations cannot evade  
resource limits.  

**Done when:** `go test ./...` passes, hello world produces exactly  
`hello, world!\n`, the copy loop returns exactly the input bytes permitted by  
the approved profile semantics, and all pre-web requirements have passing  
tests or explicit documented gaps. No example is labeled runnable/adapted  
without a test.  

**Verification outcome.** Both profiles pass `go test ./...`. The runtime  
library, native acceptance suites and 96 fixtures for 92 inventoried manual  
and tutorial examples are complete. Byte-exact checks cover hello world,  
copy-loop input, formatted output and the 4,000-digit e−2 program. The  
[requirements mapping](docs/requirements.md) records the verified cases and  
the browser and final-review work.  

**Estimated total project work completed is 90%.** Batches 1–6 accounted for  
about 74%. The runtime, fixture suites and coverage reconciliation add about  
16 percentage points. The remaining 10% covers WebAssembly and browser  
verification in Batch 8 and final documentation and review in Batch 9.  

---

## Batch 8 — WebAssembly and demo page  

**Input:** repository after batch 7.  

**Goal:** a responsive, cancellable browser demo using the same core.  

**Deliverables:**  

- `wasm/main.go`: `bRun(source, input, profile, options?)` returning  
  structured output/diagnostics/error/statistics, including partial output on  
  failure.  
- `web/index.html` and `web/worker.js`: source editor, profile selector,  
  input, Run, Cancel and output/diagnostics; Go compiler/VM runs only in the  
  worker.  
- `build-wasm.sh`: standard-Go build with matching `wasm_exec.js`, plus  
  optional TinyGo attempt with sizes and any failures reported.  
- Hello world (Johnson), recursive `printn` (Thompson), and input copy  
  examples.  
- Browser verification records/tests and completed R-WEB/host-encoding parity  
  mappings.  

**Must handle:** worker startup failure, no overlapping runs, fresh state on  
every run, cancellation via worker termination/recreation, profile changes,  
lower optional budgets, UTF-8 input/output conversion and ASCII-source  
diagnostics.  

**Done when:** standard-Go wasm builds; native `go test ./...` still passes;  
the locally HTTP-served page runs examples and reports limits/errors; Cancel  
stops a run and a later run works; repeated runs do not leak state; infinite  
execution leaves the UI responsive. Compare CLI/core and browser results for  
shared ASCII fixtures. TinyGo failure alone is not a blocker.  

**Batch 8 report**  

Added `wasm/main.go`, `build-wasm.sh` and the worker and playground under  
`web/`, with browser checks in `web/tests/browser.cjs`. Updated the project  
status, the compatibility record, and the requirement and test mapping. The  
adapter accepts optional `maxSteps`, `maxMemory`, `maxDepth`, and `maxOutput`  
integers up to the corresponding core defaults. Worker cancellation discards  
the in-flight result. Completed core errors include any partial output. No  
new compatibility decision IDs were needed.  

Go 1.27.0 built a 4,890,423-byte wasm file and copied the matching 16,992-byte  
support script. The native tests and CLI build passed, and Go vet passed for  
the WebAssembly entry. Chromium 160.0.8195.19 served the playground over local  
HTTP and passed all five WEB test groups, including four CLI comparisons.  
The browser test cancels a large-source request after dispatch. The exact  
compiler checkpoint is covered separately by native tests. TinyGo is absent  
from this workspace, so the optional attempt reported a skip.  

```sh  
GOCACHE=/tmp/blang-go-cache ./build-wasm.sh --tinygo  
cmp /usr/local/go/lib/wasm/wasm_exec.js web/wasm_exec.js  
GOCACHE=/tmp/blang-go-cache go test -count=1 ./...  
GOCACHE=/tmp/blang-go-cache go build -o /tmp/blang-go-cache/b ./cmd/b  
GOCACHE=/tmp/blang-go-cache GOOS=js GOARCH=wasm go vet ./wasm  
browser_dir="$HOME/.cache/ms-playwright/chromium_headless_shell-1259"  
export BLANG_CHROMIUM="$browser_dir/chrome-headless-shell-linux64/chrome-headless-shell"  
export NODE_PATH="$(npm root -g)/@playwright/cli/node_modules"  
node web/tests/browser.cjs /tmp/blang-go-cache/b  
python3 docs/check_batch1.py  
```  

The browser test uses the installed Playwright Node package and launches  
its Chromium by default. Set `BLANG_CHROMIUM` to use an existing compatible  
Chromium executable. The test starts its own loopback HTTP server.  

**Estimated total project work completed is 96%.** Batches 1–7 accounted for  
about 90%, and the WebAssembly build, browser demo and verification add about  
six percentage points. Batch 9 contains the final documentation, conformance  
review and clean-checkout verification.  

---

## Batch 9 — Documentation and final review ★  

**Input:** complete repository.  

**Deliverables:**  

- `README.md`: history and profile differences; build, CLI and local web  
  usage; API/options; limits/cancellation; host encoding; VM design vs  
  historical threaded code; explicit implementation departures; short B vs C  
  explanation.  
- Final reconciliation of `blang-spec.md`, `CONFORMANCE.md`,  
  `COMPATIBILITY.md`, `testdata/examples.md` and `docs/requirements.md` with  
  the actual code.  
- Self-review listing every unimplemented/untested requirement, deviation,  
  unresolved question and excluded example. Do not label the selected runtime  
  subset historically complete.  
- Reproducible verification commands and observed outcomes.  

**Done when:** a fresh checkout passes `go test ./...`, builds the native CLI  
and standard-Go wasm, and runs the documented local demo. Every requirement is  
mapped to actual tests or an explicit gap; every original verification  
question, chosen policy, deviation and excluded example is accounted for.  
Report remaining gaps plainly rather than claiming conformance from a green  
test suite alone.  

### Batch 9 report  

The CLI now builds as `blang` from `cmd/blang`. Its usage output and the  
browser test instructions use the same name. The final review also fixed  
the Go API and WebAssembly result statistics for a VM initialization error  
after work had already been charged. A native regression test exercises  
that boundary in both profiles.  

Verified a fresh local checkout of the candidate source with Go 1.27.0 on  
Linux amd64. Native tests, vet and the README CLI examples passed. The  
native CLI reported status 2  
and `usage: blang` for missing arguments. The Windows amd64 cross-build  
produced a PE executable. Standard Go produced 4,890,379 bytes of wasm and a  
matching 16,992-byte support script. The optional TinyGo attempt reported  
that TinyGo was absent. Go 1.23.4 also passed the native suite.  

```sh  
go test -count=1 ./...  
go vet ./...  
go build ./cmd/blang  
GOOS=windows GOARCH=amd64 go build -o blang.exe ./cmd/blang  
./build-wasm.sh --tinygo  
cmp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm_exec.js  
GOOS=js GOARCH=wasm go vet ./wasm  
GOTOOLCHAIN=go1.23.4 go test -count=1 ./...  
python3 docs/check_batch1.py  
```  

The `cmp` command uses the Go 1.27 support script location. On distributions  
using `misc/wasm`, use that directory in the command. The source checks  
validated 25 requirements, 53 decisions, 30 profile rows, 14 verification  
topics, 138 test groups, and 185 original example dispositions. The verified  
fixtures cover 92 runnable or adapted entries in 96 native test cases.  
With the recorded Batch 3 HTML copies, the parser check also passed all 96  
cases independently of the checked-in fixtures. The source argument names  
below refer to locally supplied copies.  

```sh  
python3 docs/check_batch3_examples.py ./blang kbman.html bref.html btut.html  
```  

With Node.js 22.19.0 and local Chromium 160.0.8195.19, the browser suite  
passed all five WEB groups, including four CLI comparisons. The documented  
Python HTTP server also served the playground and ran the Johnson hello  
example. The browser test requires Playwright's Node package on the module  
path and uses its Chromium by default. `BLANG_CHROMIUM` can select an existing  
Chromium executable.  

```sh  
node web/tests/browser.cjs "$PWD/blang"  
python3 -m http.server 8000 --bind 127.0.0.1 --directory web  
```  

The [final requirement review](docs/requirements.md#final-review-gaps-and-exclusions)  
records platform and source-verification gaps and gives the scope of the  
historical departures. The [example inventory](testdata/examples.md)  
lists each excluded block and the reason for its exclusion.  

**Estimated total project work completed is 100%.** Batches 1–8 accounted  
for about 96% of the scoped effort. The final implementation check, rename,  
documentation reconciliation and fresh-checkout verification account for the  
remaining 4%. The estimate applies to the nine-batch scope.  
