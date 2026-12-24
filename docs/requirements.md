# Requirement and test traceability  

**Implementation through Batch 9.** Both profiles run on the native CLI  
and in the WebAssembly playground. Native and Chromium checks pass.  
Jan approved the decision baseline on 2026-12-24.  

Authority and feature evidence: [CONFORMANCE](../CONFORMANCE.md). Exact  
interpretations/defaults and departures: [COMPATIBILITY](../COMPATIBILITY.md).  
[Example inventory](../testdata/examples.md).  
[Source provenance](sources/README.md).  

## Requirement index  

Each section rule is covered by the named subcase/test groups below or an  
explicit exclusion/gap. Profile `both` means independent cases for T16 and  
J36; test IDs may later be split into named subcases without renumbering.  
Conformance oracles use documented facts, inferred oracles record the  
inference, and policy oracles use approved decision records. A test group  
combining those must label its assertions accordingly; a single passing group  
is never evidence that a chosen behavior was historical.  

| Requirement | Spec section | Named coverage / subcases | Decision records | Test IDs | Status |
|---|---|---|---|---|---|
| R-EVIDENCE | 0.1 | Authority, honest evidence labels, all decisions and approval; no decision overrides clear manual prose. | D-AUTHORITY | DOC-AUTHORITY DOC-TRACE | Reviewed the approval and evidence labels and verified all 14 original questions have decision records. |  
| R-SOURCES | 0.2 | All3 sources/URLs/authors/dates/hashes; scan locators and errata; no redistribution claim. | D-AUTHORITY | DOC-AUTHORITY DOC-TRACE | Validated the six provenance records and three Batch 3 HTML inputs. Original Batch 1 bodies were unavailable for hash re-verification. |  
| R-CLI | 1 | All4 commands, default/profile/flags, representations, source/input split, stdout/stderr/status. | D-CLI | CLI-EXIT CLI-PROFILE CLI-STREAMS CLI-USAGE | All four commands verified in both profiles. Run limits, streams, warnings and status codes pass. |  
| R-API | 1 | Compile/Run, streams/context/options/structured results, core isolation, exact Go types documented later. | D-BUILTINS D-HOST-IO D-ARITY D-CANCEL D-API | API-ISOLATION API-OPTIONS API-RESULT BUILD-NATIVE CANCEL-COMPILE CANCEL-RUNTIME ENTRY-POINT EXIT-VM IO-BYTES IO-EOF IO-ERROR IO-NINE-BIT RESOLVE-BUILTIN RUN-RESET RUNTIME-ARITY RUNTIME-RESULTS WEB-CANCEL | Compile and Run, supplied streams, warnings, structured failures, statistics and fresh run state verified. |  
| R-WEB | 1 | Serializable API, input/output text conversion, worker lifecycle/cancel/error/fresh state/build. | D-CANCEL D-WEB | BUILD-WASM CANCEL-COMPILE CANCEL-RUNTIME RUN-RESET WEB-CANCEL WEB-PARITY WEB-RUN WEB-UTF8 WEB-WORKER | Chromium checks pass for structured results, partial output, UTF-8 conversion, worker lifecycle and native parity. |
| R-PROFILE | 2 | Every C01–C30 matrix cell; documented-vs-chosen vs unsupported pairs. | D-WORD D-CHAR-WIDTH D-NAMES D-J-NAMES D-OCTAL D-KEYWORDS D-ASSIGN-TOKENS D-EXT-DEFS D-VECTORS D-BREAK D-EXCLUSIONS | ARITH-SHIFT BREAK-BARE BREAK-COMPOUND BREAK-NESTED CHAR-PACK CHAR-WIDTH COPY-EOF DATA-EXTERNAL DATA-FORWARD DATA-LABEL-CELL DATA-VECTOR-J DATA-VECTOR-T EXPR-ASSIGN FRAME-VECTOR GOTO-COMPOUND GOTO-LABEL-MUTATION GOTO-RECURSION IO-EOF LCHAR-RETURN LEX-ASSIGN LEX-KEYWORDS LEX-NAME-J LEX-NAME-T LEX-OCTAL PARSE-CONSTANT-POSITIONS PARSE-DIALECT PARSE-PRECEDENCE PRINTF-MIN PRINTF-OCTAL PUTCHAR-J PUTCHAR-RETURN PUTCHAR-SUPPRESS PUTCHAR-T RESOLVE-COLLISION-WARN RESOLVE-EXTRN-T RESOLVE-FIRST-USE-J RESOLVE-SELF-T RETURN-FORMS RUNTIME-ARITY SWITCH-DISPATCH TRUTH-BOUNDARIES TRUTH-PROPAGATION TRUTH-ROOT TRUTH-SIDE-EFFECTS TRUTH-THOMPSON WORD-WIDTH | Native tests verify profile-specific syntax, binding, truth, control flow, character I/O and runtime behavior. |  
| R-ARITH | 3.1 | Words, wrap/sign/large products, literals, division/remainder and shift boundaries. | D-WORD D-DIVISION D-SHIFT D-LITERAL | ARITH-DIV ARITH-DIV-ZERO ARITH-MIN ARITH-SHIFT LEX-RANGE WORD-COMPARE WORD-PRODUCT WORD-WIDTH WORD-WRAP | Literal limits and normalized word arithmetic pass in both profiles, including signed comparisons, large products, division and shifts. |  
| R-ADDRESS | 3.3 | Decode, address0/caps, &* behavior, registry/code kinds/calls/gotos, callable cells and internal label cells. | D-STATIC D-LABEL-CELLS D-ADDRESS D-CODE-TOKENS D-GOTO-ACTIVATION | ADDRESS-DECODE ADDRESS-IDENTITY ADDRESS-INVALID CALL-TARGET CODE-TOKENS DATA-LABEL-CELL DATA-STATIC-ORDER DATA-STRING-EXTENT GOTO-COMPOUND GOTO-LABEL-MUTATION GOTO-RECURSION GOTO-TARGET | Checked address paths, callable cells, indirect calls and computed gotos verified in both profiles. |  
| R-FRAME | 3.4 | In-memory args/autos/vectors, missing/extra, fixed-address stack/heap layout/collision, zero/init/lifetime. | D-VECTORS D-FRAME D-ZERO D-HEAP | DATA-VECTOR-J DATA-VECTOR-T DATA-ZERO FRAME-ARGS FRAME-COLLISION FRAME-GOTO-INIT FRAME-LAYOUT FRAME-VECTOR HEAP-COLLISION HEAP-FREE HEAP-REUSE HEAP-SIZE RUN-RESET | Frame layout and limits verified in isolation and through recursive calls, argument walks and goto past declarations. |  
| R-CHAR | 3.2,3.5 | Packing/slot order/alignment/EOT/mutation/access, ASCII source, host bytes/errors/UTF8. | D-CHAR-WIDTH D-CHAR-LAYOUT D-CHAR-ACCESS D-PUTCHAR-T D-PUTCHAR-J D-HOST-IO D-WEB | BUILD-WASM CHAR-ACCESS CHAR-PACK CHAR-WIDTH COPY-EOF IO-BYTES IO-EOF IO-ERROR IO-NINE-BIT LCHAR-RETURN PUTCHAR-J PUTCHAR-RETURN PUTCHAR-SUPPRESS PUTCHAR-T STRING-LAYOUT STRING-MUTABLE WEB-CANCEL WEB-PARITY WEB-RUN WEB-UTF8 WEB-WORKER | Native byte I/O passes. WEB-UTF8 verifies browser UTF-8 round trips, replacement and positioned ASCII-source failures. |  
| R-LEX | 4 | Comments/numbers/escapes/greedy tokens/names/keywords/loader warnings/malformed positions. | D-LITERAL D-NAMES D-J-NAMES D-EXTERNAL-NAMES D-OCTAL D-KEYWORDS D-LEX-POLICY D-ASSIGN-TOKENS | EXPR-ASSIGN LEX-ASCII LEX-ASSIGN LEX-ESCAPES LEX-GREEDY LEX-KEYWORDS LEX-MALFORMED LEX-NAME-J LEX-NAME-T LEX-OCTAL LEX-POSITION LEX-RANGE PARSE-C-REJECT PARSE-DIALECT RESOLVE-COLLISION-WARN | Lexer subcases, C-syntax rejection and Johnson loader collision warnings verified. |  
| R-DATA | 5 | External cell/vector/multi-ival sizes, address/name/string initializers, forward fixups/static labels. | D-CHAR-LAYOUT D-EXT-DEFS D-VECTORS D-CONSTANT-POSITIONS D-STATIC D-LABEL-CELLS D-FRAME D-ZERO | CHAR-PACK DATA-EXTERNAL DATA-FORWARD DATA-FUNCTION-CELL DATA-LABEL-CELL DATA-STATIC-ORDER DATA-STRING-EXTENT DATA-VECTOR-J DATA-VECTOR-T DATA-ZERO FRAME-ARGS FRAME-COLLISION FRAME-GOTO-INIT FRAME-LAYOUT FRAME-VECTOR GOTO-LABEL-MUTATION PARSE-CONSTANT-POSITIONS RUN-RESET STRING-LAYOUT STRING-MUTABLE | External, vector and label layout, forward cell addresses, string relocations and extent validation pass. |  
| R-RESOLVE | 6 | T self exception/extrn; J first-use token rule; external namespace/unresolved symbols/entry/builtins. | D-EXTERNAL-NAMES D-SELF D-IMPLICIT D-SCOPE D-DUPLICATES D-BUILTINS | ENTRY-POINT RESOLVE-BUILTIN RESOLVE-COLLISION-WARN RESOLVE-EXCLUDED RESOLVE-EXTRN-T RESOLVE-FIRST-USE-J RESOLVE-SELF-T RESOLVE-UNDEFINED SCOPE-COLLISIONS SCOPE-FORWARD SCOPE-NESTED SCOPE-ORDER | Resolver tests pass in both profiles. Valid numeric entry and unregistered entry token both tested at runtime. |  
| R-SCOPE | 6.1 | Textual scope, function-end nested declarations, parameters/internal forward labels/collision cases. | D-SELF D-IMPLICIT D-SCOPE D-DUPLICATES D-LABEL-CELLS | DATA-LABEL-CELL GOTO-LABEL-MUTATION RESOLVE-EXTRN-T RESOLVE-FIRST-USE-J RESOLVE-SELF-T RESOLVE-UNDEFINED SCOPE-COLLISIONS SCOPE-FORWARD SCOPE-NESTED SCOPE-ORDER | Textual binding, declaration collisions, function-wide labels and forward references pass in both profiles. |  
| R-EXPR | 7.1 | Every precedence/associativity level, unary/postfix, lvalues, all assignment operators/results. | D-ASSIGN-TOKENS D-EVAL D-GRAMMAR | EVAL-ALIAS EVAL-DESTINATION EVAL-ORDER EXPR-ASSIGN EXPR-LVALUE LEX-ASSIGN LEX-GREEDY PARSE-DECLARATION PARSE-GRAMMAR PARSE-PRECEDENCE | Precedence, lvalues, result words and side effects verified, including every compound assignment operator. |  
| R-EVAL | 7.1a | Manual-required order vs chosen left-to-right, callee/args, destination once/read-before-RHS, selected arm. | D-EVAL D-TRUTH-SHORT | EVAL-ALIAS EVAL-DESTINATION EVAL-ORDER EXPR-LVALUE TRUTH-SIDE-EFFECTS | Destination once, old-value capture, evaluation order and selected conditional arms verified in both profiles. |  
| R-TRUTH | 7.2 | Both profiles, every VALUE/TRUTH row/boundary/outcome/short-circuit side effect. | D-TRUTH-SCOPE D-TRUTH-SHORT D-TRUTH-T | TRUTH-BOUNDARIES TRUTH-PROPAGATION TRUTH-ROOT TRUTH-SIDE-EFFECTS TRUTH-THOMPSON | Johnson truth propagation and short circuiting and Thompson bitwise behavior verified. |  
| R-GRAMMAR | 8.1 | All productions/dialect restrictions, declaration wrapping/nearest else, constant positions and signed/empty/string cases. | D-KEYWORDS D-CONSTANT-POSITIONS D-GRAMMAR D-RETURN D-CASES | DATA-STRING-EXTENT LEX-KEYWORDS PARSE-C-REJECT PARSE-CONSTANT-POSITIONS PARSE-DECLARATION PARSE-DIALECT PARSE-GRAMMAR PARSE-PRECEDENCE RETURN-FORMS RETURN-ZERO SWITCH-DISPATCH SWITCH-INVALID SWITCH-NESTED | Both profiles pass definition, statement and expression tests, including constant-only positions and the inventoried parser examples. |
| R-CONTROL | 8,8.2 | While/if/switch/fallthrough/case validity, computed goto/current activation, J compound breaks and return/exit. | D-CONSTANT-POSITIONS D-GOTO-ACTIVATION D-RETURN D-BREAK D-CASES | BREAK-BARE BREAK-COMPOUND BREAK-NESTED DATA-STRING-EXTENT GOTO-COMPOUND GOTO-RECURSION PARSE-CONSTANT-POSITIONS RETURN-FORMS RETURN-ZERO SWITCH-DISPATCH SWITCH-INVALID SWITCH-NESTED | Native tests verify return, runtime exit, switch dispatch, compound-body break targeting and current-activation goto. |  
| R-RUNTIME | 9 | Every included function/arity/result, printf/octet/suppression, host errors, heap/free, explicit exclusions. | D-CHAR-ACCESS D-BUILTINS D-ZERO D-PUTCHAR-T D-PUTCHAR-J D-HOST-IO D-PRINTF D-ARITY D-HEAP D-EXCLUSIONS | CHAR-ACCESS COPY-EOF DATA-ZERO ENTRY-POINT EXIT-VM FRAME-GOTO-INIT HEAP-COLLISION HEAP-FREE HEAP-REUSE HEAP-SIZE IO-BYTES IO-EOF IO-ERROR IO-NINE-BIT LCHAR-RETURN PARSE-C-REJECT PRINTF-CONVERSIONS PRINTF-FALLBACK PRINTF-MIN PRINTF-OCTAL PUTCHAR-J PUTCHAR-RETURN PUTCHAR-SUPPRESS PUTCHAR-T RESOLVE-BUILTIN RESOLVE-EXCLUDED RUN-RESET RUNTIME-ARITY RUNTIME-RESULTS | All scoped builtins run under the selected profile. Fixtures check arity, results, byte output, failures and heap operations. |  
| R-VM | 10 | Separate address/value compiler paths, stackVM/calls/control, portable representation/no host panic. | D-CODE-TOKENS D-VM D-API | API-ISOLATION API-OPTIONS API-RESULT BUILD-NATIVE CALL-TARGET CODE-TOKENS GOTO-TARGET VM-EXEC VM-LVALUE VM-NO-PANIC | Separate lvalue and rvalue compilation, stack dispatch, indirect calls and checked control transfers verified. |  
| R-LIMITS | 10.1 | All defaults/caps/exact boundaries/event accounting, hidden loops, cancellation, parsing bounds/blocking IO limit. | D-HEAP D-LIMITS D-CANCEL D-DIAGNOSTICS | CANCEL-COMPILE CANCEL-RUNTIME DIAG-CODES DIAG-PARTIAL DIAG-POSITION HEAP-COLLISION HEAP-FREE HEAP-REUSE HEAP-SIZE LIMIT-DEPTH LIMIT-HIDDEN LIMIT-MEMORY LIMIT-OUTPUT LIMIT-PARSER LIMIT-WORK RUN-RESET WEB-CANCEL | Native limits and cancellation pass. Chromium verifies lowered work/output budgets and worker termination during active requests. |  
| R-DIAGNOSTICS | 10.2 | Stable phases/codes/positions/host neutrality/builtin callsite/partial output/internal bugs. | D-LEX-POLICY D-DIAGNOSTICS | DIAG-CODES DIAG-PARTIAL DIAG-POSITION LEX-ASCII LEX-ESCAPES LEX-MALFORMED LEX-POSITION | Native checks pass. Browser checks preserve warnings, source positions and partial output on core errors. |  
| R-TESTS | 11 | Both fixture suites/unit/browser tests; spec11.1/11.2/11.4, every example, ID/oracle/path/evidence trace. | D-TESTS | DOC-TRACE EXAMPLE-COVERAGE FIXTURE-RUNNER | Native fixtures check 92 inventoried entries in 96 cases. WEB-* checks pass over local HTTP. |  
| R-DOCS | 12 | Final docs/build/run/API/VM/history/C comparison, exclusions/deviations/unimplemented requirements and clean checkout. | D-AUTHORITY D-EXCLUSIONS D-VM D-TESTS | DOC-AUTHORITY DOC-CLEAN-CHECKOUT DOC-TRACE EXAMPLE-COVERAGE FIXTURE-RUNNER PARSE-C-REJECT RESOLVE-EXCLUDED VM-EXEC VM-LVALUE VM-NO-PANIC | README and traceability reconciled. Native, WebAssembly and local HTTP checks pass from a fresh checkout of the candidate tree. |  

## Test catalog  

The status column records the verified subcases and later coverage. Shared  
tests select both profiles. Evidence and decision IDs apply to the indicated  
profile, and test comments distinguish historical rules from implementation  
policy.  

| Test group ID | Profiles | Subcases / independent oracle | Test path / batch | Decision / evidence | Status |  
|---|---|---|---|---|---|
| ADDRESS-DECODE | both | T unsigned pointers above32767; J low18 mask with nonzero upper bits; normalize before Go indexing. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-ADDRESS | Pass in both profiles, including a signed Thompson pointer and a Johnson pointer with high bits set. |  
| ADDRESS-IDENTITY | both | *&x roundtrip valid; &*p checked decoded canonical address, J upper bits cleared. | b/memory_test.go, b/layout_test.go (batch5); b/vm_test.go (batch6); fixtures (batch7) | D-ADDRESS | Checked address expressions execute in both profiles. Johnson &* clears high bits. |  
| ADDRESS-INVALID | both | 0/capacity/out-of-range addresses E_ADDRESS; no object bounds/lifetime checks promised. | b/memory_test.go, b/layout_test.go (batch5); b/vm_test.go (batch6); fixtures (batch7) | D-ADDRESS | Invalid addresses fail in memory tests and at positioned VM dereference sites. |  
| API-ISOLATION | both | Compile/Run separate, supplied streams only, no os.Exit/browser dependencies in core. | b/lexer.go (inspection, batch2); b/api_test.go (execution batch6); b/vm_test.go, cmd/blang/main_test.go | D-API | Compile and Run use caller streams and context. CLI alone accesses process streams. |  
| API-OPTIONS | both | Default/positive overrides/caps/context; immutable compiled program fresh run state. | b/api_test.go (contracts batch2; execution batch6); b/vm_test.go, cmd/blang/main_test.go | D-API D-LIMITS | Profile defaults, caps and overrides pass. Repeated Run calls use fresh execution state. |  
| API-RESULT | both | Diagnostics/warnings/statistics/error and partial output; filename retained. | b/api_test.go (contracts batch2; execution batch6); b/vm_test.go, cmd/blang/main_test.go | D-API D-DIAGNOSTICS | Warnings, stable diagnostics, statistics, return words and partial runtime output verified. Startup errors retain work charged before failure. |  
| ARITH-DIV | both | Positive/exact documented cases; all sign combinations for policy quotient/remainder identity. | b/word_test.go (batch5) | D-DIVISION | Pass, including all quotient/remainder sign combinations. |  
| ARITH-DIV-ZERO | both | Division and remainder by0 => runtime E_DIV_ZERO at source operator. | b/word_test.go (batch5) | D-DIVISION | Both operators return positioned E_DIV_ZERO. |  
| ARITH-MIN | both | min/-1 wraps min, min%-1=0; no host panic. | b/word_test.go (batch5) | D-DIVISION | Both profiles wrap minimum/-1 and return zero remainder. |  
| ARITH-SHIFT | both | Counts -1/0/W/W+1; zero-fill (-1)>>(W-1)=1, shiftW=0; E_SHIFT_COUNT outside range. | b/word_test.go (batch5) | D-SHIFT | Both profiles pass zero-fill and counts -1, 0, W-1, W and W+1. |  
| BREAK-BARE | johnson | J while(x) break; without qualifying outer target fails; with outer qualifying compound exits that outer body. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-BREAK | Bare break fails without a qualifying compound and exits the outer target when one exists. |  
| BREAK-COMPOUND | johnson | J compound while/switch target, ignored ordinary compound; T identifier/label spelling acceptance. | b/parser_test.go (batch3); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-BREAK | Directly controlled compounds qualify. Ordinary nested compounds inherit the enclosing target. |  
| BREAK-NESTED | johnson | Nearest qualifying while/switch compound; ordinary if compound ignored; finite positive/negative paths. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-BREAK | Nested while and switch exercises verify nearest qualifying targets. |  
| BUILD-NATIVE | both | Go1.22+ stdlib module CLI build/native tests with wasm entry isolated. | go test ./...; go build ./cmd/blang (batch2 onward) | D-API | Native tests and CLI build pass with the js/wasm entry isolated by a build constraint. |  
| BUILD-WASM | both | Standard-Go js/wasm build matching wasm_exec.js, local HTTP demo; optional TinyGo report only. | build-wasm.sh; web/tests/browser.cjs | D-WEB | Standard Go build and local HTTP tests pass. TinyGo is absent. |
| CALL-TARGET | both | Registered function/builtin token works; data address/label/unregistered token E_CALL_TARGET. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-CODE-TOKENS | Function cells, vector callees and dereferenced cells work. Noncallable data and labels fail. |  
| CANCEL-COMPILE | both | Precancelled context and cancellation during lex/parse/resolve/compile checked periodically. | b/layout_test.go (batch5); b/resolve_test.go (batch4); b/parser_test.go (batch3); b/lexer_test.go (batch2); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-CANCEL | Precancelled Compile and checkpoints in lexer, parser, resolver and layout verified. Code generation checks per node. |  
| CANCEL-RUNTIME | both | Dispatch/runtime scan check intervals, partial output; native cancellable vs blocked I/O documented. | b/memory_test.go (batch5); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-CANCEL | Startup, in-progress allocator and no-progress I/O cancellation verified. Partial output survives cancellation. |  
| CHAR-ACCESS | both | Indices0..N/N+1, mask behavior, negative index and bad computed word address; no EOT stopping. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-CHAR-ACCESS | Cross-word indexes, negative and out-of-range indexes, masks and access past EOT pass. |  
| CHAR-PACK | both | Right-adjusted one/full-word constants; high-first order with independent expected bits. | b/lexer_test.go (batch2); b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-CHAR-WIDTH D-CHAR-LAYOUT | Right-adjusted constants and separately left-aligned strings pass. |  
| CHAR-WIDTH | both | Two8-bit/four9-bit slots, max constant decoded length, EOT4. | b/lexer_test.go (batch2); b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-CHAR-WIDTH | 8-bit/9-bit access, constant lengths and EOT slots pass. |  
| CLI-EXIT | both | 0 normal/exit,1 compile/runtime/I/O,2 usage; read-file failure is1. | cmd/blang/main_test.go (tokens batch2; AST batch3; dis/run batch6) | D-CLI | All four command paths tested. Builtin exit returns status zero under both profiles. |  
| CLI-PROFILE | both | All4 subcommands accept both/default/invalid selectors before filename; requested representations never execute. | cmd/blang/main_test.go (tokens batch2; AST batch3; dis/run batch6) | D-CLI | All four commands accept both profiles. Default Thompson and invalid selectors tested. |  
| CLI-STREAMS | both | Source file distinct stdin; stdout only output/representation, stderr diagnostics/warnings. | cmd/blang/main_test.go (tokens batch2; AST batch3; dis/run batch6) | D-CLI | Representations and program output use stdout. Warnings and errors use stderr. Run reads stdin. |  
| CLI-USAGE | both | Unknown flags/profiles/missing files/nonpositive limits; reject unsupported ordering/options with usage error. | cmd/blang/main_test.go (tokens batch2; allcommands batch6) | D-CLI | Invalid flags, profiles, filenames and run limits return usage errors. |  
| CODE-TOKENS | both | Exact token ranges/boundaries, registry kind/limit, stable per-program token assignment and numeric forgery rules. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-CODE-TOKENS | Exact bounds, stride, kinds, stability and exhaustion pass. VM call and goto checks cover allowed and invalid tokens. |  
| COPY-EOF | both | abc copied exactly and EOF suppressed, byte4 stops sentinel loop; no false general all-bytes-copy guarantee. | b/runtime_test.go; testdata/{profile}/ (batch6; fixture expansion batch7) | D-PUTCHAR-T D-PUTCHAR-J | Copy loop preserves native bytes and stops at input byte 4 or EOF in both profiles. |  
| DATA-EXTERNAL | both | Uninitialized scalar zero; scalar/name/string ivals, T multi-ivals consecutive via &name, J rejects multi-ivals. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-EXT-DEFS | Scalar, string and consecutive Thompson initializers pass. Prior parser check covers the Johnson rejection. |  
| DATA-FORWARD | both | Forward name-address ivals, vector pointer reassignment, nested pointer vectors and separate address/code values. | b/resolve_test.go (batch4); b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-EXT-DEFS | Forward addresses resolve to external cells, including functions. EX-T-004 and EX-K-049 exercise vector callees and pointer aliasing. |  
| DATA-FUNCTION-CELL | both | p f initializer is &f; (*p)(x) works, p(x) invalid; reading/reassigning f cell changes calls. | b/resolve_test.go (batch4); b/memory_test.go, b/layout_test.go (batch5); b/vm_test.go (batch6); fixtures (batch7) | D-EXT-DEFS | Function ival stores the cell address. Dereferenced calls, vector calls and cell reassignment verified. |  
| DATA-LABEL-CELL | both | Address-of/read/write label lvalues, static sharing across recursion; definitions do not reset modified cell. | b/resolve_test.go (batch4); b/memory_test.go, b/layout_test.go (batch5); b/vm_test.go (batch6); fixtures (batch7) | D-LABEL-CELLS | Writable static label cells persist when the label is reached, including runtime goto tests. |  
| DATA-STATIC-ORDER | both | Literal-first, sorted nonoverridden builtins, source-order externals, static internal label cells and forward fixups. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-STATIC | Literal-first allocation, sorted builtins and overrides, user externals and final label cells pass. |  
| DATA-STRING-EXTENT | both | Literal addresses established before extent/case evaluation; nonnegative signed value and memory checks; unique string case addresses. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-CONSTANT-POSITIONS D-STATIC | Source-order literal addresses, distinct case values, extent sizing and signed/capacity errors pass. |  
| DATA-VECTOR-J | both | auto10 means11; ext max(n+1,ivals); ext empty brackets means at least1; initializer overflow extends. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-VECTORS | Inclusive element count, initializer expansion and at least one element for empty brackets pass. |  
| DATA-VECTOR-T | both | auto10 means10; ext max(n,ivals); absent0; zero element, pointer cell extra and no per-object checks. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-VECTORS | Element count, initializer expansion, zero-size vectors and separate pointer cells pass. |  
| DATA-ZERO | both | Scalar documented zero; vector tails/autos/heap and padding chosen zero; repeated runs clear state. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-ZERO | Scalar/vector tails, frame reuse, heap reuse, string padding and fresh backing stores pass. |  
| DIAG-CODES | both | Stable lex/parse/resolve/compile/runtime/host phase+code; usage/source/entry distinctions. | b/resolve_test.go (batch4); b/parser_test.go (batch3); b/api_test.go, b/lexer_test.go, cmd/blang/main_test.go (batch2); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-DIAGNOSTICS | Compile and runtime errors verify stable codes alongside earlier phases. |  
| DIAG-PARTIAL | both | Output prefix/stats/warnings survive failure; deterministic local validation/checkpoint precedence. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-DIAGNOSTICS | Writer, reader, output limit and cancellation tests verify accepted output and counts. |  
| DIAG-POSITION | both | Filename,1-based LF/CRLF/tab columns; host neutral location; builtin failures at B callsite. | b/resolve_test.go (batch4); b/parser_test.go (batch3); b/api_test.go, b/lexer_test.go (batch2); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-DIAGNOSTICS | Compile and runtime source sites verified, including builtin call parentheses. |  
| DOC-AUTHORITY | both | Manual/profile precedence, evidence labels and approval gate; no code before acceptance. | docs/check_batch1.py; docs/requirements.md; batches.md (Batch 9) | D-AUTHORITY | Reviewed the approval record, source precedence, and separation of documented, inferred and chosen behavior. |  
| DOC-CLEAN-CHECKOUT | both | Fresh checkout native test/build and wasm build/local demo; exact commands/outcomes, README/API/limits/VM-vs-history/C differences. | docs/check_batch1.py; docs/requirements.md; batches.md (Batch 9) | D-VM D-API D-WEB D-TESTS | Passed the native test/build, Windows cross-build, standard-Go wasm build and Chromium checks from a fresh checkout. See the Batch 9 report. |  
| DOC-TRACE | both | All25 requirement IDs, every decision/test link and example disposition; no false passing claims. | docs/check_batch1.py; docs/requirements.md; batches.md (Batch 9) | D-AUTHORITY D-TESTS | Validated 25 requirements, 53 decisions, 30 profile rows, 14 verification topics, 138 test groups, and 185 original example dispositions. |  
| ENTRY-POINT | both | Missing/noncallable main E_ENTRY; callable entry, returning main and overridden exit do not hijack startup termination. | b/resolve_test.go (batch4); b/vm_test.go (batch6) | D-BUILTINS | Missing or statically noncallable entry, registered numeric entry and unregistered entry token tested. |  
| EVAL-ALIAS | both | x=+(x=3) uses old x read before RHS; nested calls and aliasing destinations. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-EVAL | The old destination word is captured before a right-hand assignment changes the cell. |  
| EVAL-DESTINATION | both | v[i++] =+3 and indirect side effects evaluate destination once; prefix/postfix update once; selected ?: arm only. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-EVAL | Subscripts, increments and dereferences evaluate the destination once. Only the selected conditional arm runs. |  
| EVAL-ORDER | both | Callee then args left-to-right, binary operands left-to-right, T bitwise order documented vs other cases policy. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-EVAL | Callee, arguments and operands execute in the approved order with visible mutations. |  
| EXAMPLE-COVERAGE | both | Each planned example becomes tested runnable/adapted or explicit exclusion; full185-block manifest reconciled. | b/fixture_test.go; testdata/examples.md; docs/check_batch3_examples.py (Batch 3) | D-TESTS | All 92 entries have checked-in fixtures, with 96 byte-exact or structured-error checks. |  
| EXIT-VM | both | No subsequent B statements run, host process survives and can execute a second program. | b/runtime_test.go; cmd/blang/main_test.go; testdata/{profile}/EXIT-VM.b | D-ARITY | Nested exit stops B execution and returns zero. The same executable can run again with fresh state. |  
| EXPR-ASSIGN | both | Every simple/compound assignment result/store/associativity, including relational assignments and J=^. | b/parser_test.go (batch3); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-ASSIGN-TOKENS | All operator spellings, parse shapes, result words and stores verified. |  
| EXPR-LVALUE | both | Name/*/[]/parenthesized lvalues accepted; constants/calls/assignment/inc results rejected for assignment/address/inc. | b/parser_test.go (batch3); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-EVAL | Syntactic lvalues, actual addresses and separate value evaluation verified. |  
| FIXTURE-RUNNER | both | Exact bytes/.input/.expected/.error.json/.options.json, explicit phase/code/compile-only and partial-output assertions. | b/fixture_test.go; testdata/{profile}/ | D-TESTS | Both profiles run through the fixture driver, including resolved errors, partial output and limit overrides. |  
| FRAME-ARGS | both | Contiguous source-order argument cells; pointer-walk extras, missing zeros, call-by-value mutation. | b/memory_test.go, b/layout_test.go (batch5); b/vm_test.go (batch6); fixtures (batch7) | D-FRAME | Argument walking observes extras. Missing parameter words read as zero. |  
| FRAME-COLLISION | both | Static/heap/stack capacity exact-boundary vs next allocation, overflow checked before host allocation. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-FRAME | Exact capacity and rejection of the next frame pass. |  
| FRAME-GOTO-INIT | both | Goto bypassing textual auto declaration still finds initialized vector pointer at runtime; resolver rules separate. | b/memory_test.go, b/layout_test.go (batch5); b/vm_test.go (batch6); fixtures (batch7) | D-ZERO | A goto bypasses the vector declaration and accesses its preinitialized elements. |  
| FRAME-LAYOUT | both | Args then auto cells then vector data, stack-down/heap-up and fixed-address backing store; no exposed host metadata. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-FRAME | Argument, auto and vector-data order, nested stack placement and stable addresses pass. |  
| FRAME-VECTOR | both | Inspect actual frame element count/pointer cell separately; last element access and stable addresses. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-VECTORS | Both profiles pass distinct pointer-cell/element sizes and last-element checks. |  
| GOTO-COMPOUND | both | Into/out of compounds with no frame recreation; auto vector pointers already initialized. | b/parser_test.go (batch3); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-GOTO-ACTIVATION | Computed goto enters and exits compounds without allocating a new frame. |  
| GOTO-LABEL-MUTATION | both | Assign another same-function label value then goto via changed cell; invalid/cross-function values fail. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-LABEL-CELLS | A rewritten label cell changes goto destination and is preserved on reaching the label. |  
| GOTO-RECURSION | both | Label token from another activation resolves current owning-function activation; no prior frame restoration. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-GOTO-ACTIVATION | The saved token selects the current activation, preserving its local words. |  
| GOTO-TARGET | both | Registered current-function label works; function/data/foreign label E_GOTO_TARGET. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-CODE-TOKENS | Current-function labels work. Zero, function and foreign label targets fail. |  
| HEAP-COLLISION | johnson | Heap vs active stack exact boundaries; allocator scans/zeroing work charged. | b/memory_test.go (batch5); b/runtime_test.go; testdata/{profile}/ (batch7) | D-HEAP | Exact capacity, both allocation directions and work charged for free-block inspections pass. |  
| HEAP-FREE | johnson | Exact base+size only; wrongsize/nonheap/interior/doublefree/negative E_FREE. | b/memory_test.go (batch5); b/runtime_test.go; testdata/{profile}/ (batch7) | D-HEAP | Wrong-size, negative, nonheap, interior and double-free cases pass. |  
| HEAP-REUSE | johnson | First-fit/split/coalesce/top reclamation with independent address oracle and stable live pointers. | b/memory_test.go (batch5); b/runtime_test.go; testdata/{profile}/ (batch7) | D-HEAP | First fit, splitting, two-sided coalescing, top reclamation and zeroed reuse pass. |  
| HEAP-SIZE | johnson | J getvec5 gives6 words; n0 gives1; negative/overflow/capacity E_MEMORY; zero initialized. | b/memory_test.go (batch5); b/runtime_test.go; testdata/{profile}/ (batch7) | D-HEAP | Inclusive size, zero extent, negative/oversized size and capacity errors pass. |  
| IO-BYTES | both | 0..255 input, output after suppression, no CRLF translation, slots255 and byte4 behavior. | b/runtime_test.go; testdata/{profile}/ (batch6; fixture expansion batch7) | D-HOST-IO | Byte 255, CRLF and control bytes travel unchanged, subject to suppression. |  
| IO-EOF | both | Repeated EOF4; buffered bytes before simultaneous EOF/non-EOF reader error. | b/runtime_test.go; testdata/{profile}/ (batch6; fixture expansion batch7) | D-HOST-IO | Repeated EOF returns 4. A byte delivered with EOF or another error is consumed first. |  
| IO-ERROR | both | Reader failure/no-progress budget, writer error/short write; preserve successfully written prefix and source callsite. | b/runtime_test.go; testdata/{profile}/ (batch6; fixture expansion batch7) | D-HOST-IO | Deferred reader failure, no progress, short writes and accepted output before failure verified. |  
| IO-NINE-BIT | both | J255 emitted,256/511 E_CHAR_ENCODING; lchar/char can still store/extract9bit values. | b/runtime_test.go; testdata/{profile}/ (batch6; fixture expansion batch7) | D-HOST-IO | Byte 255 emits. A 9-bit nonbyte slot raises an encoding error after the valid output prefix. |  
| LCHAR-RETURN | both | High bits in c retained in returned word while only lowC stored; especially J c=1025 stores1 and returns1025. | b/memory_test.go (batch5); b/runtime_test.go; testdata/{profile}/ (batch7) | D-CHAR-ACCESS | The full word is returned while only the low character bits are stored. |  
| LEX-ASCII | both | Non-ASCII source rejected with lex code/position; ASCII backspace name accepted. | b/lexer_test.go (batch2) | D-LEX-POLICY | Pass in both profiles, including non-ASCII in comments and literals. |
| LEX-ASSIGN | both | All16/17 tokens greedy, x=-1 vs x = -1; === and =!=; reject =\|= as a compound op. | b/lexer_test.go (batch2) | D-ASSIGN-TOKENS | Pass in both profiles, including all 16/17 documented spellings and the Thompson typo correction. |
| LEX-ESCAPES | both | Every documented escape in character/string, literal-star/quotes; no escapes outside quotes. | b/lexer_test.go (batch2) | D-LEX-POLICY | Pass in both quote styles and profiles. |
| LEX-GREEDY | both | a+++b and a+++++b exact token boundaries; parser/lvalue failures tested separately. | b/lexer_test.go (batch2) | D-ASSIGN-TOKENS | Pass in both profiles. Parser and illegal lvalue cases are also tested. |  
| LEX-KEYWORDS | both | Exact profile sets; uppercase variants/names for C-only words legal; default/break ordinary names in T. | b/lexer_test.go (batch2) | D-KEYWORDS | Pass in both profiles, including ordinary C-only names. |
| LEX-MALFORMED | both | Unknown escapes, empty/overlong char constants, unterminated quotes/comments, raw quoted newlines, illegal controls. | b/lexer_test.go (batch2) | D-LEX-POLICY | Pass in both profiles, including comment, control-byte and literal errors. |
| LEX-NAME-J | johnson | Dot names yes; eight-character chosen limit; case-sensitive identifiers and numeric/name boundaries. | b/lexer_test.go (batch2) | D-J-NAMES | Pass for Johnson, including dot and the chosen length limit. |
| LEX-NAME-T | thompson | 8 chars accepted,9 rejected; digits only after first; underscore/backspace yes, dot no; lowercase keywords. | b/lexer_test.go (batch2) | D-NAMES | Pass for Thompson, including underscore, backspace and the documented length limit. |
| LEX-OCTAL | both | T09=011=9, T08=8, T010=8; J08/09 E_OCTAL_DIGIT while J077 valid. | b/lexer_test.go (batch2) | D-OCTAL | Pass. Documented Thompson behavior and chosen Johnson rejection. |
| LEX-POSITION | both | LF/CRLF,8-column tabs, literal backspace name column, positioned token/operator errors. | b/lexer_test.go (batch2) | D-LEX-POLICY | Pass in both profiles, including lone CR and EOF. |
| LEX-RANGE | both | 0, unsigned maximum, one above; decimal/octal accumulation without host overflow; unary minus separate. | b/lexer_test.go (batch2) | D-LITERAL | Pass for decimal and octal boundaries in both profiles. |
| LIMIT-DEPTH | both | At most configured active user frames; next E_DEPTH_LIMIT; builtins excluded from user-frame count. | b/memory_test.go (batch5); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-LIMITS | Exact user-frame limit and next-frame failure verified in recursive execution. |  
| LIMIT-HIDDEN | both | Long %s/noEOT/format/input/output/allocation/allocator loops consume central accounting and terminate; earlier address error allowed. | b/memory_test.go (batch5); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-LIMITS | No-progress input, allocation, allocator scans and unterminated string traversal consume shared work. |  
| LIMIT-MEMORY | both | Per-profile caps incl0, lower positive options, reject oversized/overflowed capacity before allocation. | b/memory_test.go (batch5); b/api_test.go (batch2); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-LIMITS | Startup capacity and active frame allocation limits verified through Run. |  
| LIMIT-OUTPUT | both | Exact output bytes then E_OUTPUT_LIMIT before next append; preserve prefix; suppressed slots not output bytes. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-LIMITS | Exact byte cap succeeds. Next byte fails and retains the prefix. Suppressed slots use no byte allowance. |  
| LIMIT-PARSER | both | Nesting512 default boundary and E_NESTING_LIMIT on overflow without host stack overflow. | b/parser_test.go (batch3) | D-LIMITS | 512 accepted and 513 rejected in both profiles for statement, prefix, group, assignment, conditional, left-fold and postfix nesting. |
| LIMIT-WORK | both | Exact limit then next charged event E_STEP_LIMIT, initial allocation and repeated EOF included. | b/api_test.go; b/memory_test.go (batch5); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-LIMITS | Verified exact work limits, hidden charges and startup failure statistics. A rejected charge leaves the previously accepted work count intact. |  
| PARSE-C-REJECT | both | Typed declarations, for/do/continue constructions, structs, &&/\|\|, += forms, preprocessor and floats; ordinary for name allowed. | b/parser_test.go (batch3) | D-KEYWORDS D-EXCLUSIONS | Passes in both profiles. Unreserved identifiers and spaced B operator pairs remain legal. |
| PARSE-CONSTANT-POSITIONS | both | Each position accepts numeric/char/string token; rejects minus/parenthesized/arithmetic/name except name ival; auto empty extent rejected. | b/parser_test.go (batch3) | D-CONSTANT-POSITIONS | Passes in both profiles. Layout and compiler tests cover relocation and switch validation. |  
| PARSE-DECLARATION | both | Declaration wraps next statement, trailing declaration rejected unless followed by null; J chosen placement. | b/parser_test.go (batch3) | D-GRAMMAR | Passes in both profiles. |
| PARSE-DIALECT | both | Paired auto vector syntax, J-only operators/default/break, switch parentheses, unbracketed multi-ivals. | b/parser_test.go (batch3) | D-KEYWORDS | Passes in both profiles. |
| PARSE-GRAMMAR | both | All definition/statement/expression productions, null/noncompound function bodies and no implicit semicolons. | b/parser_test.go (batch3) | D-GRAMMAR | Passes in both profiles. |
| PARSE-PRECEDENCE | both | Every level/associativity including ?:/assignment final-arm rule, chained calls/subscripts and nearest else; -!x++. | b/parser_test.go (batch3) | D-GRAMMAR | Passes in both profiles. |
| PRINTF-CONVERSIONS | both | d/o/c/s, mixed literals, EOT traversal, %c packed behavior, %s output-character suppression. | b/runtime_test.go; testdata/{profile}/ (batch7; heap foundation batch5) | D-PRINTF | All four conversions verified, including packed %c, direct NUL output and EOT termination in %s. |  
| PRINTF-FALLBACK | both | Chosen %% literal, unknown/trailing%, missing arg E_ARITY, extra unused args within cap ignored; no width/precision. | b/runtime_test.go; testdata/{profile}/ (batch7; heap foundation batch5) | D-PRINTF | Tests verify %% and unknown/trailing percent, missing arguments with partial output and unused extras. |  
| PRINTF-MIN | both | Both signed minima %d; T %o sign+magnitude without overflow; J full-word octal. | b/runtime_test.go; testdata/{profile}/ (batch7; heap foundation batch5) | D-PRINTF | Both profiles print their decimal minima and distinct minimum-word octal forms. |  
| PRINTF-OCTAL | both | T -1 -> -1; J -1 ->777777777777; positive/octal zero cases. | b/runtime_test.go; testdata/{profile}/ (batch7; heap foundation batch5) | D-PRINTF | Both profiles print 0 and positive octal; T07 and J05 distinguish their negative octal forms. |  
| PUTCHAR-J | johnson | Four9-bit slots high-first; packed two/four-character constants. | b/runtime_test.go; testdata/{profile}/ (batch6; fixture expansion batch7) | D-PUTCHAR-J | Four 9-bit slots emit high to low, including a four-character packed constant. |  
| PUTCHAR-RETURN | both | Original entire normalized word returned even if slots suppressed; no narrowing to last emitted byte. | b/runtime_test.go; testdata/{profile}/ (batch6; fixture expansion batch7) | D-PUTCHAR-T D-PUTCHAR-J | The packed original value is retained even when a slot is suppressed. |  
| PUTCHAR-SUPPRESS | both | NUL/EOT in every slot skipped; other slots retained; 9-bit nonbyte slot raises encoding error. | b/runtime_test.go; testdata/{profile}/ (batch6; fixture expansion batch7) | D-PUTCHAR-T D-PUTCHAR-J | NUL and EOT are skipped. A nonbyte Johnson slot reports an encoding error. |  
| PUTCHAR-T | thompson | Two8-bit slots high-first, packed two-newline constant; inferred packing distinguished from suppression policy. | b/runtime_test.go; testdata/{profile}/ (batch6; fixture expansion batch7) | D-PUTCHAR-T | High-first output of two packed 8-bit characters verified. |  
| RESOLVE-BUILTIN | both | Builtin external cells only for selected profile; user char/printf override; ordinary local name binding. | b/resolve_test.go (batch4; entry runtime check batch6) | D-BUILTINS | Both profiles pass binding and override cases. EX-K-056, EX-K-057 and EX-T-027 exercise B implementations of builtin names. |  
| RESOLVE-COLLISION-WARN | johnson | Case/six-prefix collisions including builtins; one deterministic warning group, distinct bindings still callable. | b/resolve_test.go (batch4; entry runtime check batch6) | D-EXTERNAL-NAMES | Pass for case and six-character prefix collisions, builtin participation and warning positions/order. CLI tests call distinct case-colliding functions. |  
| RESOLVE-EXCLUDED | both | No predefined excluded OS/string/BCD/argv/nargs/foreign symbols; user B definitions still legal. | b/resolve_test.go (batch4; entry runtime check batch6) | D-EXCLUSIONS | Pass for both profiles. Tested excluded names are absent as builtins and legal as user definitions. |  
| RESOLVE-EXTRN-T | thompson | With/without extrn call acceptance pair; entire-program forward external references. | b/resolve_test.go (batch4; entry runtime check batch6) | D-SELF | Pass for explicit extrn and forward definitions, including rejection without extrn. |  
| RESOLVE-FIRST-USE-J | johnson | f(x), (f)(x), (*f)(x), `v[0](x)`, comments/whitespace, earlier f; and predeclared auto/param callees. | b/resolve_test.go (batch4; entry runtime check batch6) | D-IMPLICIT | Pass for token adjacency, non-call first use, grouped/dereferenced/subscript callees, and parameter/auto callees. |  
| RESOLVE-SELF-T | thompson | Recursive printn without self extrn; explicit self confirmation; parameter/early auto self spelling; other undeclared function still fails. | b/resolve_test.go (batch4; entry runtime check batch6) | D-SELF | Pass for recursive printn, explicit confirmation and parameter/early auto bindings. |  
| RESOLVE-UNDEFINED | both | Missing internal label vs unresolved external stable distinct errors; all definitions collected first. | b/resolve_test.go (batch4; entry runtime check batch6) | D-DUPLICATES | Pass in both profiles, with distinct positioned diagnostics. |  
| RETURN-FORMS | both | return; and return(expr); accepted; bare return expr; rejected for both profiles. | b/parser_test.go (batch3); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-RETURN | Both forms execute, including bare zero return. Bare return expressions fail to parse. |  
| RETURN-ZERO | both | Bare/fallthrough/noncompound function return zero; explicit expression normalized; main return stops normally. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-RETURN | Bare return and fallthrough from compound and noncompound bodies return zero. |  
| RUN-RESET | both | Independent core/CLI/web runs have fresh words, counters/input/output and label cells. | b/memory_test.go; b/compiler_test.go, b/vm_test.go; testdata/{profile}/; web/tests/browser.cjs | D-ZERO D-CANCEL | The core resets the executable state. Browser tests repeat mutated static data, input and counters on a reused worker. |  
| RUNTIME-ARITY | both | All builtin exact counts, T printf budgeted variadic; J format+0..10 accepted,11data args E_ARITY; user arity separate. | b/runtime_test.go; testdata/{profile}/ (batch7; heap foundation batch5) | D-ARITY | Each fixed builtin enforces its argument count. Johnson accepts ten printf data arguments and rejects eleven. Thompson accepts eleven. |  
| RUNTIME-RESULTS | both | lchar full c, printf0, J rlsevec0; normalized results. | b/runtime_test.go; testdata/{profile}/ (batch7; heap foundation batch5) | D-ARITY | Fixtures verify full-word lchar, zero printf and zero rlsevec results. |  
| SCOPE-COLLISIONS | both | Duplicate auto/extrn/params/labels/global defs and conflicting classes; narrow implicit/self extrn confirmations. | b/resolve_test.go (batch4; entry runtime check batch6) | D-DUPLICATES | Pass in both profiles, including permitted single implicit/self confirmation. |  
| SCOPE-FORWARD | both | Function-wide forward labels and parameters; computed labels can be stored and used before textual definition. | b/resolve_test.go (batch4; entry runtime check batch6) | D-SCOPE | Parameters and forward labels pass, including VM tests that store and use forward label values. |  
| SCOPE-NESTED | both | Declaration in nested statement visible through function end; no block shadowing; skipped declaration still allocates at entry. | b/resolve_test.go (batch4; entry runtime check batch6) | D-SCOPE | Nested declarations remain visible through function end. VM control tests verify frame allocation before the declaration is reached. |  
| SCOPE-ORDER | both | Before/after declarations, no retroactive reclassification, compile traversal independent of runtime branching. | b/resolve_test.go (batch4; entry runtime check batch6) | D-SCOPE | Pass for textual traversal, branch order and rejection of retroactive declaration changes. |  
| STRING-LAYOUT | both | Empty/short/exact-boundary/long strings, EOT and padding, distinct occurrences. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-CHAR-LAYOUT | Empty, short and full-word strings, EOT padding and distinct occurrences pass. |  
| STRING-MUTABLE | both | Literal mutation through lchar and word store; no dedup aliasing; reassignment changes pointers only. | b/memory_test.go, b/layout_test.go (batch5; source fixtures batch7) | D-CHAR-LAYOUT | Character and word stores mutate literals. Equal occurrences stay independent. |  
| SWITCH-DISPATCH | both | Selector once, stacked cases/fallthrough/no-match and J default; T default ordinary label. | b/parser_test.go (batch3); b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-CASES | Stacked cases, fallthrough, no match and Johnson default verified. |  
| SWITCH-INVALID | both | Case/default outside switch, duplicate normalized values, repeated defaults; string cases relocated. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-CASES | Case or default outside switch and duplicate cases/defaults produce compile diagnostics. |  
| SWITCH-NESTED | both | Nearest switch excludes nested switch cases but collects cases through ordinary nested statements. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-CASES | Cases bind to the nearest switch, including cases beneath ordinary nested statements. |  
| TRUTH-BOUNDARIES | johnson | \|,^,comparisons,assignment,calls force VALUE operands then booleanize; both bitwise operands run. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-TRUTH-SCOPE | Comparison, assignment, call, bitwise OR and XOR tests verify value operand boundaries. |  
| TRUTH-PROPAGATION | johnson | Each TRUTH table row and both outcomes: parentheses, ! and selected ?: arms; VALUE counterparts differ as specified. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-TRUTH-SCOPE | Parentheses, negation, nested AND and both conditional arms verified in context. |  
| TRUTH-ROOT | johnson | J if/while/?: condition 1&2 true, comparison !=0 boundary false, nested root &: Boolean result. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-TRUTH-SCOPE | Johnson if, while and conditional conditions apply truth rules. |  
| TRUTH-SIDE-EFFECTS | johnson | J TRUTH &: skip RHS if false; VALUE &: both; nested !/?: and visible RHS counters. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-TRUTH-SHORT | False truth operands skip the right side. Value AND and logical true-left paths evaluate it. |  
| TRUTH-THOMPSON | thompson | T all &/\| bitwise, both operands run; if(1&2) false and ordinary ! behavior. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-TRUTH-T | Thompson tests verify bitwise conditions and evaluation of both operands. |  
| VM-EXEC | both | Factorial, recursive printn, argument walking, expression callees/vector functions and demos end-to-end. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-VM | Factorial, recursive printn, argument walking, vector and pointer calls execute in both profiles. |  
| VM-LVALUE | both | Compiler distinct address/value paths; assignments yield values, code/data cell distinction preserved. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-VM | Loads, stores, updates and address-of exercise distinct paths and checked addresses. |  
| VM-NO-PANIC | both | Invalid targets/addresses/depth/allocation return stable diagnostics, never host panic; internal defect not hidden. | b/compiler_test.go, b/vm_test.go; testdata/{profile}/ (batch6/7) | D-VM | Invalid targets and addresses and resource exhaustion return structured diagnostics. |  
| WEB-CANCEL | both | Terminate/recreate worker, later run succeeds; cancel during compile or runtime. | web/tests/browser.cjs | D-CANCEL D-WEB | Cancels an infinite run and a large-source request after dispatch. The browser test does not observe the exact compile checkpoint. Fresh workers run successfully after cancellation. |
| WEB-PARITY | both | Shared ASCII fixtures agree CLI/core/browser; profile changes and repeated runs. | web/tests/browser.cjs | D-WEB | Chromium checks pass. |
| WEB-RUN | both | Structured bRun result, source/input/profile/options and fresh-state examples. | web/tests/browser.cjs | D-WEB | Chromium checks pass. |
| WEB-UTF8 | both | Encode input UTF8/decode output replacement, ASCII source errors, byte oracles in core vs text display. | web/tests/browser.cjs | D-WEB | Chromium checks pass. |
| WEB-WORKER | both | Worker-only compile/run, one active run, stale-result clearing, startup failure and responsive infinite loop. | web/tests/browser.cjs | D-WEB | Chromium checks pass. |
| WORD-COMPARE | both | Signed min/max, equality and relational0/1; left-associative comparison/equality chains. | b/word_test.go (batch5) | D-WORD | Signed comparisons and normalized 0/1 results pass. Chains are checked by parser tests. |  
| WORD-PRODUCT | both | J products exceeding int64 mathematically; compare low36 bits using an independent big-integer oracle. | b/word_test.go (batch5) | D-WORD | Johnson low 36 bits match an arbitrary-precision oracle for products wider than int64. |  
| WORD-WIDTH | both | T16 and J36 independent mask/sign oracles; word-address increments. | b/word_test.go (batch5) | D-WORD | 16-bit and 36-bit sign extension and word address increments pass. |  
| WORD-WRAP | both | T32767+1 -> -32768; J34359738367+1 -> -34359738368; normalization after arithmetic/assignment. | b/word_test.go (batch5) | D-WORD | Both signed maxima wrap and combined subtraction returns the expected low word. |  

## Examples and original acceptance suites  

The example inventory lists every TEST-EX ID and its fixture or exclusion.  
Each fixture belongs to R-TESTS and the applicable grammar, control and  
runtime requirements. Negative fixtures check the phase and diagnostic code.  

| Original spec tests | Verified group coverage |
|---|---|
| 11.1 T1–2 | FRAME-VECTOR DATA-VECTOR-T DATA-EXTERNAL |
| 11.1 T3–4 | LEX-ASSIGN EXPR-ASSIGN LEX-OCTAL |
| 11.1 T5–7 | WORD-WRAP ARITH-SHIFT PRINTF-OCTAL |
| 11.1 T8–9 | TRUTH-THOMPSON RESOLVE-EXTRN-T RESOLVE-SELF-T |
| 11.1 T10–12 | FRAME-ARGS PARSE-DIALECT PARSE-C-REJECT LEX-KEYWORDS GOTO-COMPOUND SWITCH-DISPATCH VM-EXEC COPY-EOF |
| 11.2 J1–2 | FRAME-VECTOR DATA-VECTOR-J |
| 11.2 J3–5 | LEX-ASSIGN EXPR-ASSIGN WORD-WRAP ARITH-SHIFT PRINTF-OCTAL |
| 11.2 J6–9 | TRUTH-ROOT TRUTH-SIDE-EFFECTS TRUTH-BOUNDARIES EXPR-ASSIGN SWITCH-DISPATCH BREAK-COMPOUND RESOLVE-FIRST-USE-J |
| 11.2 J10–13 | VM-EXEC PUTCHAR-J PUTCHAR-SUPPRESS PUTCHAR-RETURN TEST-EX-K-008 COPY-EOF HEAP-SIZE |
| 11.3 | Every example ID/disposition in testdata/examples.md; EXAMPLE-COVERAGE |
| 11.4 arithmetic/boundaries | LEX-RANGE WORD-WRAP WORD-PRODUCT ARITH-DIV ARITH-DIV-ZERO ARITH-MIN ARITH-SHIFT |
| 11.4 declarations/expressions | SCOPE-* RESOLVE-* DATA-FUNCTION-CELL EVAL-* TRUTH-* |
| 11.4 characters/host | CHAR-* STRING-* LEX-* IO-* LCHAR-RETURN WEB-UTF8 |
| 11.4 pointers/control | ADDRESS-* CODE-TOKENS CALL-TARGET GOTO-* FRAME-ARGS RETURN-* SWITCH-* BREAK-* |
| 11.4 heap/isolation/resources | HEAP-* FRAME-COLLISION RUN-RESET LIMIT-* CANCEL-* DIAG-* |
| 11.4 CLI/wasm | CLI-* API-* BUILD-NATIVE BUILD-WASM WEB-* |

Wildcard rows abbreviate the individually enumerated catalog IDs, not  
unspecified future test scope.  

## Final review, gaps and exclusions  

- **Implementation and scope.** The listed CLI, Go API, both language  
  profiles, selected builtins and WebAssembly worker are implemented. The  
  historical OS, file-unit, string helper, argument, BCD and foreign-call  
  facilities are explicitly excluded. Native code formats, the original  
  assembler/loader and hardware behavior are also outside scope. The  
  [runtime exclusion list](../COMPATIBILITY.md#excluded-historical-runtime-facilities)  
  names each facility, and the decision register records the deviations that  
  apply within the implemented scope.  
- **Historical questions.** The  
  [ledger](../COMPATIBILITY.md#original-verification-marker-ledger) resolves  
  all 14 original verification questions for implementation. Thompson  
  character width and packed output include inference, and several  
  source-silent rules use approved policies. These include Thompson's  
  self-binding and output results, Johnson's name and octal checks,  
  contextual truth propagation and short circuiting, and the choice for the  
  conflicting Johnson break example. Johnson and Kernighan source errors  
  still lack independent original scans. The Batch 1 provenance manifest  
  was checked for structure. Its six original bodies were unavailable for  
  hash re-verification. The recorded Batch 3 HTML copies did match.  
- **Examples.** The [inventory](../testdata/examples.md) accounts for 185  
  displayed blocks. It lists 90 tested original entries, 77 non-program  
  blocks and 18 out-of-scope examples. Two additional adapted entries  
  exercise parts of excluded Johnson examples. The 92 runnable or adapted  
  entries produce 96 native cases with byte-exact or diagnostic oracles.  
  The original host-dependent and non-program blocks have no execution  
  oracle. Inline illustrations map to language-rule tests.  
- **Cancellation.** Native tests check core cancellation checkpoints and  
  output retained on failure. Native cancellation relies on caller-provided  
  I/O returning control. Browser checks cover terminating a running loop  
  and a large-source request after dispatch. The browser test has no  
  observation of the exact Go compilation checkpoint. A cancelled worker  
  has no result to return. A core failure that reaches the caller retains  
  partial output and execution statistics.  
- **Verification environment.** The final native runs used Linux amd64 and  
  Go 1.27.0 and 1.23.4. The declared minimum Go 1.22 toolchain was unavailable.  
  The Windows amd64 CLI was cross-built. Windows execution and browsers  
  other than Chromium were outside the observed checks. TinyGo was absent.  
  The standard-Go WebAssembly build and matching support script passed.  

## Validation record  

### Batch 2 interface  

- The Go module is `blang` (Go 1.22 or later, standard library). The native  
  entry point is now `cmd/blang`. The `wasm` and `web` entry points were  
  implemented in Batch 8.  
- `b.Lex(ctx, b.Source{Filename, Text}, profile)` accepts source in memory and  
  returns tokens ending at `TokenEOF` or a `*b.Diagnostic`. `b.ParseProfile`  
  accepts the two exact names. `b.DefaultProfile` selects Thompson for the  
  CLI.  
- `Token.Kind` is the exact keyword or symbol spelling, or `name`, `integer`,  
  `character`, `string`, or `eof`. `Token.Text` is the source spelling.  
  `Token.Word` is the sign-extended value of an integer or packed character  
  constant. `Token.Characters` contains decoded string bytes. The implicit  
  string terminator belongs to the later layout pass.  
- `b.Diagnostic` supplies `Phase`, `Code`, `Position` and `Message`. Position  
  uses a zero-based byte offset and one-based line and column. The zero  
  position identifies diagnostics without a source site. Lexer diagnostics  
  point to the literal or comment opener for range, length and unterminated  
  inputs, the escape introducer for a bad escape, and the offending byte for  
  invalid characters, octal digits and raw newlines. `E_UNTERMINATED_STRING`  
  covers both quote styles.  
- `b.ResolveOptions(profile, options)` fills in the execution defaults and  
  validates the limits without allocating VM state. A zero options field  
  selects its default, a nil context uses `context.Background`, and explicit  
  positive memory limits must fit the profile. The runtime budgets will apply  
  when Run is available.  
- `blang tokens [--profile=thompson|johnson] file.b` prints one tab-delimited row  
  per token including EOF. Each row gives line:column, kind, and Go-quoted  
  source spelling, with a decimal word or a quoted decoded byte string after  
  the spelling for literal tokens.  

### Verification  

See the [Batch 1 review](../BATCH1-REVIEW.md) for the approval and provenance  
checks. The  
[Batch 2 record](../batches.md#batch-2--project-profiles-diagnostics-contracts-and-lexer)  
lists the executed native and CLI checks.  

### Batch 3 interface  

- `b.Parse(ctx, source, profile)` returns a `*b.Program` or the first fatal  
  `*b.Diagnostic`. It lexes and parses a complete source file. Each definition  
  and expression retains its source token, and statements retain their  
  starting positions. An expression name records whether the next token is `(`  
  for Johnson's later resolution pass. Nil context uses `context.Background`.  
- `blang ast [--profile=thompson|johnson] file.b` prints indented JSON with  
  definition, statement and expression kinds, source tokens, positions and  
  children. A missing token `word` or `characters` field has its usual zero or  
  empty-string value. Parse errors go to stderr with exit status 1 and no AST  
  output.  
- A statement or expression root counts as one nesting level. The parser  
  bounds statement nesting, recursive expression descent and expression AST  
  height at 512, including left-associated binary and chained postfix trees.  
  It checks context at entry, periodically during parsing and before  
  returning.  
- Evaluated extents, switch-table and break-target validity, symbol binding  
  and execution remain assigned to later batches.  
  [Example syntax check](../testdata/examples.md#progress)  

### Batch 4 interface  

- `b.Resolve(ctx, program)` accepts the result of `b.Parse` and returns symbol  
  bindings without changing the AST. Name expressions and name initializers  
  identify their cells. Each function lists parameter, auto and label cells  
  in declaration order. Auto cells retain their extent tokens.  
- Johnson collision warnings group external names by their historical loader  
  key. Builtins are considered before source names. Each group uses the first  
  appearance of each distinct name and reports the last of those positions.  
- A missing entry or a `main` initializer that cannot be callable yields  
  `E_ENTRY`. Numeric initializers with the profile's code-token shape reach  
  the later runtime check, which must verify the token is registered and  
  callable.  
- Resolution test IDs map to `b/resolve_test.go`. D-IMPLICIT's token lookahead  
  exercises the documented Johnson rule. D-SELF, D-DUPLICATES, D-BUILTINS and  
  D-EXTERNAL-NAMES tests also cover the approved implementation policies.  

### Batch 5 interface  
  
- The layout pass takes a parsed program and its resolution. It builds a  
  static image, records cell and literal addresses, assigns code tokens,  
  and computes automatic storage for each function. The resolver keeps  
  string token occurrences in source order for this pass.  
- Each memory instance copies the image into its own fixed backing store.  
  Address extraction, character access, frames and the Johnson heap use that  
  store. Work charges cover the backing store, logical initialization,  
  frame copies and pointer stores, character slots and free-list inspections.  
- The catalog records the word, layout and memory tests beside their policy  
  IDs. The registry assigns tokens in builtin, user function and label cell  
  order. The compiler and VM will consume the registry, frame offsets and  
  shared work counter in Batch 6.  
  
### Batch 6 interface  

- `Compile(source, profile, options)` returns a reusable `*Executable` or  
  a structured error. `Warnings()` returns copied diagnostics for an  
  executable. `Disassemble(writer)` writes source-positioned bytecode.  
- `Run(executable, reader, writer, options)` returns a `Result` with the  
  entry return word and `Statistics` with work units, peak user-frame  
  depth and accepted output bytes. On failure it returns the statistics at  
  the stopping point along with a positioned diagnostic when applicable.  
  The writer retains bytes it has accepted.  
- The operand stack holds intermediate words. The VM keeps arguments and  
  autos in B word memory and uses an explicit continuation stack for calls.  
  Switch dispatch uses normalized words. Label tokens select instruction  
  locations in the current activation.  
- CLI usage errors return status 2. Compilation, runtime and I/O errors  
  return status 1. Normal completion returns status 0, independent of the  
  B return word.  
- Batch 6 implemented `getchar` and `putchar`. User definitions that override  
  builtin names execute as ordinary functions. Batch 7 implements the other  
  registered builtins.  

### Batch 7 verification  

Run `go test ./...` to execute both native fixture suites. The  
[fixture runner](../b/fixture_test.go) reads raw `.input` and `.expected`  
bytes. For negative cases it reads `.error.json` with the required `phase`  
and `code` and optional `line`, `column`, and `message` substring. Compile  
failures stop before execution. Runtime failures can assert partial output.  
The optional `.options.json` overrides `b.Options` limits.  

The acceptance fixtures use the spec item number in the filename. Related  
Go tests provide independent frame and static allocation checks for T1–2 and  
J1–2. J12 is the original hello-world program, EX-K-008. The manual fixture  
groups and their input, adaptation and oracle are listed in the  
[example inventory](../testdata/examples.md).  

| Requirement | Fixtures by stem or test group | Evidence |  
|---|---|---|  
| R-DATA, R-FRAME | T01–T02, J01–J02; FRAME-VECTOR, DATA-VECTOR-T, DATA-VECTOR-J | Historical extents; chosen initialization and address layout |  
| R-LEX, R-ARITH, R-EXPR | T03–T06, T11-*, J03–J04, J07, ARITH-*, LEX-ascii; WORD-PRODUCT, LEX-RANGE, EVAL-DESTINATION | Historical operators, octal and shifts; chosen overflow and diagnostics |  
| R-TRUTH, R-RESOLVE | T08, T09-*, J06, J09; TRUTH-*, RESOLVE-FIRST-USE-J | Historical root distinction and scope; chosen nested propagation, short circuit and self-call |  
| R-ADDRESS, R-CONTROL | T09-recursive, T10, T12-control, J08, J10, ADDRESS-null, LIMIT-address-space, EX-J-020; ADDRESS-DECODE, FRAME-ARGS, SWITCH-NESTED, GOTO-TARGET | Historical call and control forms; chosen code targets and break policy |  
| R-CHAR, R-RUNTIME | T07, T12-copy, J05, J11*, J13, CHAR-*, PRINTF-*, ARITY-*, HEAP-*, EXIT-VM; IO-* | Historical slots, conversions and heap extent; chosen host encoding, fallback and allocator policies |  
| R-LIMITS, R-DIAGNOSTICS | LIMIT-*, PRINTF-scan, PRINTF-limit-output, PRINTF-missing, HEAP-work; LIMIT-*, CANCEL-*, DIAG-* | Chosen limit accounting and callsite diagnostics |  
| R-TESTS | EX-T-*, EX-J-*, EX-K-*; FIXTURE-RUNNER | Native fixtures check 92 inventoried entries in 96 cases. WEB-* checks pass over local HTTP. |  

Source fixtures cover the native 11.1 and 11.2 acceptance cases. Boundary  
coverage in 11.4 also uses Go tests for direct inspection of VM layouts,  
deterministic cancellation, reader/writer failures and CLI status codes.  
Wasm builds with standard Go and its matching support script. Over local HTTP,  
the browser and CLI agree on four shared ASCII cases, and both profiles pass  
the UTF-8 input/output and ASCII-source checks. The browser tests also cover  
worker startup failure, recovery, responsiveness and Cancel. Browser Cancel  
terminates the worker immediately. A result returned by the core on failure  
retains partial output, while a terminated worker returns no result. See the  
[Batch 8 report](../batches.md#batch-8--webassembly-and-demo-page) for the  
commands and outcomes. The  
[Batch 9 report](../batches.md#batch-9-report) records the final checkout,  
source example and browser checks.  
