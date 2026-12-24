# Task: Build a historically faithful implementation of the B programming language (spec v3)  

**Batch 1 revision, 2026-12-24 — approved by Jan.** The conformance records,  
grammar, provenance, example inventory and requirement mapping have been  
reviewed against the completed implementation in Batch 9. See  
[BATCH1-REVIEW.md](BATCH1-REVIEW.md) for approval and the  
[final review](docs/requirements.md#final-review-gaps-and-exclusions) for results. Decision references below resolve the earlier  
verification questions without claiming that source-silent policies are  
historical facts.  

You are an expert compiler engineer and computing historian. Build a  
**genuine** implementation of B, the Bell Labs language (~1969–1973) that  
preceded C. "Genuine" means behavior follows the original manuals, not modern  
C intuition. When B and C differ, **B wins**.  

This project models **two documented dialects** of B, and they differ in  
syntax, expression semantics and library behavior, not just word size. This  
implementation supports both as separate **profiles**.  

## 0. Ground rules  

### Normative sources (these define the language)  

| Profile | Machine | Source |
|---|---|---|
| `thompson` | PDP-11, 16-bit words | Ken Thompson, *Users' Reference to B* — https://www.nokia.com/bell-labs/about/dennis-m-ritchie/kbman.html |
| `johnson` | Honeywell 6070 (GCOS / MH-TSS), 36-bit words | S. C. Johnson, *Users' Reference to B on MH-TSS* — https://www.nokia.com/bell-labs/about/dennis-m-ritchie/bref.html |

### Non-normative sources (examples and background only)  

- B. W. Kernighan, *A Tutorial Introduction to the Language B* (H6070): use  
  for **example programs**, never to override Johnson's reference.  
- Dennis Ritchie, *The Development of the C Language* (1993): background only.  
  Do **not** derive semantics from it.  

### Rules  

1. **Target the documented language**, not the historical toolchain. Where a  
   manual documents a feature that the shipped implementation lacked (e.g.  
   Thompson §13), implement the documented feature. Record each such case in  
   `COMPATIBILITY.md`. A `--historical` flag that reproduces toolchain gaps is  
   optional future work; do not build it now.  
2. Items marked **verification question** are not settled by this spec. Check  
   the normative source for that profile, implement what it says, and record  
   the finding in `COMPATIBILITY.md`. If the source is silent or ambiguous,  
   choose the most plausible reading and record it as a **decision**, with the  
   reason. Never silently invent behavior.  
3. Syntax and language features established as unsupported in the approved  
   conformance table must be **rejected** in that profile with a clear error.  
   Silence in a manual is not proof of absence: record a decision instead. The  
   runtime subset is explicitly limited by section 9.  
4. Do not add C syntax: types, `for`/`do` loops, `continue` statements,  
   `struct`, `&&`, `||`, `+=`-style operators, preprocessor, or floating  
   point. This does not reserve C-only words as B keywords: reject the  
   unsupported construction, not a historically legal identifier such as `for`  
   used as a name.  
5. Language: **Go** 1.22+, standard library only.  

### 0.1 Evidence, authority and decision records — R-EVIDENCE  

This document is an implementation specification, not a replacement historical  
manual. Use this precedence:  

1. The normative manual for the selected profile, with transcription  
   corrections checked against its scan where possible.  
2. The approved `CONFORMANCE.md` and `COMPATIBILITY.md`, interpreting gaps and  
   recording the permitted implementation choices below.  
3. This specification's implementation requirements and defaults.  

A decision must not override an unambiguous manual rule. If evidence conflicts  
with this specification or an approved decision, stop the affected work,  
report the conflict, and propose a correction for approval. Continue  
independent work only where that conflict cannot affect it.  

Each conformance cell or requirement record has: stable ID, profile, behavior,  
evidence status, source section/link (when available), decision ID (when  
applicable), and test IDs. Use these statuses:  

- **documented**: directly supported by the normative source;  
- **inferred**: interpretation supported by examples or indirect evidence;  
- **chosen behavior**: deterministic implementation policy where the manual is  
  silent, undefined, or where this specification explicitly permits a  
  departure;  
- **unsupported**: rejected syntax or an excluded runtime facility, with  
  evidence or an explicit project-scope reason.  

Do not invent a source citation for an absence or decision. Record  
`source silent`, `manual undefined`, or `project scope` and give the  
rationale. Mixed claims must be split into separate records. Table entries  
below are working requirements until batch 1 checks them; unmarked entries are  
not automatically historically proven.  

Every `verification question` gets an entry in `COMPATIBILITY.md`; once  
resolved, replace the marker with its decision/reference ID. Every chosen  
behavior below also gets an entry, even without a `verification question`  
marker. Batch 1 approval freezes the initial decisions before code begins.  
Later corrections update the specification, conformance records, tests and  
batch plan together.  

### 0.2 Sources and reproducibility — R-SOURCES  

Record title, author, URL, section, retrieval date, and any scan/page used for  
each normative source. Link Kernighan's tutorial explicitly in the example  
inventory. Prefer local HTML/text snapshots and SHA-256 checksums in  
`docs/sources/` when redistribution permits; otherwise record the retrieval  
information and checksum without copying the source. Do not treat OCR text as  
stronger evidence than the scan. Separate a transcription correction from an  
actual language deviation.  

## 1. Deliverables  

```
blang/  
├── b/                  # core: no direct os.Stdin/os.Stdout access
│   ├── profile.go      # the two profiles and their feature tables (section 2)
│   ├── lexer.go
│   ├── parser.go       # B source -> AST, consults the profile's feature table
│   ├── ast.go
│   ├── resolve.go      # name resolution: auto / extrn / internal / implicit extern
│   ├── word.go         # word arithmetic and packed character operations  
│   ├── layout.go       # static image, code tokens and frame layout  
│   ├── memory.go       # word storage, active frames and Johnson heap  
│   ├── compiler.go     # AST -> VM code
│   ├── vm.go           # word-addressed virtual machine
│   └── runtime.go      # library, per profile (section 9)
├── cmd/blang/main.go   # desktop CLI  
├── wasm/main.go        # WebAssembly entry: bRun(source, input, profile, options?)
├── web/                # index.html, worker.js, Go wasm support and demo assets
├── testdata/
│   ├── thompson/       # .b, .input, .expected or .error.json fixtures
│   ├── johnson/
│   └── examples.md     # manual example inventory (section 11.3)
├── docs/requirements.md # requirement IDs -> conformance decisions -> tests
├── CONFORMANCE.md      # feature table, evidence status and source/decision references
├── COMPATIBILITY.md    # every verification question finding, decision and deviation
└── README.md
```

**CLI — R-CLI:** The `blang` executable provides `tokens`, `ast`, `dis` and  
`run`. All commands accept `--profile=thompson|johnson` before the file  
name. The default is `thompson`.  
`blang run` also accepts `--max-steps`, `--max-memory`, `--max-depth`, and  
`--max-output`, with section 10 defaults. Reject unknown profiles, flags,  
missing file arguments and nonpositive limits. A file read failure is an I/O  
error. Source comes from the named file and program input comes from  
standard input. Program output goes to stdout.  
diagnostics/warnings go to stderr. Exit status: 0 for normal  
completion/`exit()`, 1 for compile/runtime/I/O failure, 2 for CLI usage  
errors. `ast`, `tokens` and `dis` print their requested representation to  
stdout without executing the program.  

**Core API — R-API:** separate `Compile(source, profile, options)` from  
`Run(program, input, output, options)`, with source filename/positions  
available for diagnostics. Input and output use `io.Reader` and `io.Writer`.  
Options contain limits and a `context.Context` for cancellation. Return  
structured diagnostics (phase, stable code, filename, line, column, message),  
warnings, execution statistics and any error. The core never reads/writes  
process streams, calls `os.Exit`, or depends on browser APIs. The  
[README](README.md#go-api) lists the implemented types and signatures.  

**WebAssembly — R-WEB:** input is passed in as a string up front. Run the  
compiler and VM in a **Web Worker**, never on the UI thread.  
`bRun(source, input, profile, options?)` returns a serializable result with  
output (including partial output on failure), diagnostics, error,  
statistics, and the entry return word. The page has a Cancel button.  
Cancellation terminates the worker and discards the active request. The next  
run starts a fresh worker. Disable overlapping Run requests,  
clear stale results, and reset program memory/input/output on every run.  
Report worker initialization failures. Apply the same defaults and semantics  
as CLI (sections 3.5 and 10), with configurable lower limits permitted. Build  
with `GOOS=js GOARCH=wasm`; use the matching Go distribution's `wasm_exec.js`.  
Serve locally over HTTP. TinyGo is optional: failure is documented and does  
not block standard Go completion.  

## 2. Conformance table (complete and confirm this first)  

Before writing the lexer, copy this table into `CONFORMANCE.md`, add the  
evidence status and source or decision reference for every cell (section 0.1),  
and resolve every verification question. "—" means **unsupported feature  
semantics in this profile** after conformance review (not necessarily a  
reserved spelling); cite evidence or the explicit decision, rather than  
fabricating a reference for absence.  

| Feature | `thompson` (PDP-11) | `johnson` (H6070) |
|---|---|---|
| Word size | 16 bits | 36 bits |
| Characters per word / in a char constant | 2 | 4 |
| Character width | 8 bits (inferred; D-CHAR-WIDTH) | 9 bits (`lchar` uses the rightmost 9 bits) |
| Name characters | first: letters, `_`, backspace; later: also digits | first: letters, `_`, `.`, backspace; later: also digits |
| Name length | max 8 characters (grammar); longer is an error, not truncation (D-NAMES) | 8-character source/internal limit chosen (D-J-NAMES); historical loader: 6 significant characters, case-insensitive; see 4.3/D-EXTERNAL-NAMES |
| Octal digits 8 and 9 | allowed: `09` = `011` (documented) | rejected (chosen; D-OCTAL) |
| Auto vector syntax | `auto v 10;` (no brackets) | `auto v[10];` |
| Auto vector size | 10 words (indices 0–9) | 11 words (indices 0–10) |
| Auto scalar initializer | — | — |
| External vector syntax | `v[n] ival, ...;` or `v[] ...;`; unbracketed multi-ival object is a separate form (section 5) | `v[n] ival, ...;` or `v[] ...;` |
| External vector size | max(n, number of ivals); missing n = 0 | max(n+1, number of ivals); missing n = 0 |
| External ival forms | constant (including string address) or name address (D-EXT-DEFS/D-CONSTANT-POSITIONS) | constant (including string address) or name address (D-EXT-DEFS/D-CONSTANT-POSITIONS) |
| `switch` form | `switch rvalue statement` (no parentheses required) | `switch ( rvalue ) statement` |
| `default:` | — | yes |
| `break;` | — | yes: exits the innermost enclosing `while` or `switch` compound statement |
| `return` forms | `return;` and `return(rvalue);` (parentheses required) | `return;` and `return(rvalue);`, parentheses required (D-RETURN) |
| `goto rvalue;` (computed) | yes | yes |
| Unary operators | `-` `!` `*` `&` `++` `--` | `-` `!` `*` `&` `++` `--` `~` |
| Binary `^` | — | yes, between `&` and `\|` in precedence |
| Assignment operators | `=` `=\|` `=&` `===` `=!=` `=<` `=<=` `=>` `=>=` `=<<` `=>>` `=+` `=-` `=%` `=*` `=/` (D-ASSIGN-TOKENS) | the same plus `=^` (D-ASSIGN-TOKENS) |
| `&` in truth context | always bitwise | logical AND (see 7.2) |
| `\|` in truth context | always bitwise | bitwise; chosen contextual boundary (D-TRUTH-SCOPE) |
| Undeclared name, first use followed by `(` | internal declaration (see 6) | implicit external |
| Shifts | zero fill | zero fill |
| `putchar` | two 8-bit slots high-first (inferred), suppress NUL/EOT and return argument (chosen; D-PUTCHAR-T) | writes up to 4 characters, deletes NUL and EOT, returns its argument |
| `printf` `%o` of negative values | `-` sign, then octal of the magnitude | full word in octal (`-1` → `777777777777`) |
| `getchar` at end of input | returns `*e` | returns `*e` |

## 3. Machine model  

### 3.1 Words  

- Memory is a **flat array of words**. Data addresses are **word indexes**.  
  `p+1` is the next word. Never implement byte addressing.  
- Store words as Go `int64`, normalized to the profile's word width after  
  every operation (two's complement wraparound, sign-extended for signed  
  comparison and printing).  
- **Shifts are zero-fill:** `>>` must shift the word as an *unsigned* value of  
  the profile's width, then normalize. Do not apply Go's `>>` to a  
  sign-extended `int64`. Shift counts that are negative or larger than the  
  word size are undefined in the manuals; produce a runtime error and document  
  it.  
- **R-ARITH:** for division/remainder cases left undefined by the manuals,  
  choose truncation toward zero and `a % b = a - (a / b)*b`. Division or  
  remainder by zero is a runtime error (`E_DIV_ZERO`). Minimum signed word  
  divided by -1 wraps to the minimum word; its remainder is zero. Normalize  
  the quotient after computing it.  
- Shift counts are interpreted as signed words. Counts 0 through W inclusive  
  are allowed; shifting by W returns zero for either direction. A negative  
  count or count greater than W is `E_SHIFT_COUNT`.  
- Numeric literals are accumulated without host overflow and must fit an  
  **unsigned W-bit word**; normalize the accepted bit pattern to signed  
  representation. Larger literals are compile errors (`E_LITERAL_RANGE`). This  
  unsigned-literal policy is chosen behavior, not a claim that the manuals  
  fully specify it. Unary minus is an operator, not part of a literal.  
- Arithmetic, bitwise operations and assignments preserve only the low W bits.  
  Include tests for 36-bit multiplication whose mathematical product exceeds  
  `int64`; use an implementation that preserves the correct low 36 bits.  
  Distinguish bit-pattern overflow from host-language panics.  

### 3.2 Characters and strings  

- A character constant holds 1 through N characters (N = 2 or 4), **packed and  
  right-adjusted** (both manuals). Zero-filled unused high slots are explicit  
  in Johnson and adopted for Thompson (D-CHAR-LAYOUT).  
- Within a word, the **first character is the higher-order one**. This is  
  inferred from Johnson’s packed-output and char examples, with tutorial  
  support; Thompson’s slot order is an explicit adopted policy  
  (D-CHAR-LAYOUT).  
- Strings are characters packed into consecutive words, terminated by `*e`. A  
  string's value is the address of its first word.  

### 3.3 Data addresses and code values — R-ADDRESS  

The following portable VM representation is a **chosen behavior**, replacing  
native code-address encodings. It applies to both profiles and must be  
recorded before implementation:  

- First obtain the unsigned W-bit pattern of a word. `thompson` data addresses  
  use that entire pattern; `johnson` data addresses use its low 18 bits.  
  Decode addresses before any Go indexing. In particular, a negative signed  
  word is not automatically an invalid Thompson pointer.  
- Address 0 is reserved and never allocated; dereferencing it is `E_ADDRESS`.  
  Memory capacity is at most 49,152 words (`thompson`, addresses below octal  
  `140000`) or 262,144 words (`johnson`, the 18-bit data address space).  
  Capacity counts the reserved word. These are VM limits, not historical  
  hardware claims.  
- Function and label values are stable numeric code tokens in a program-local  
  registry. For `thompson`, token i has unsigned pattern `3*2^14 + i`, for  
  `0 <= i < 2^14`. For `johnson`, token i has unsigned pattern  
  `3*2^34 + i*2^18`, for `0 <= i < 2^16`. Normalize stored tokens like all  
  other words. Exhausting the registry is a compile error.  
- Registry metadata distinguishes functions, builtins and labels. Calling  
  anything other than a registered function/builtin token is `E_CALL_TARGET`.  
  A goto target must be a registered label of the current function  
  (`E_GOTO_TARGET` otherwise). These checks concern numeric values, not hidden  
  provenance attached to words.  
- Label tokens identify a location in a function, not an activation record.  
  Within recursive calls they select that location in the **current  
  activation** of the owning function; they cannot restore an older frame.  
  Reject a label belonging to a different function. Document this  
  deterministic policy for historically undefined transfers.  
- Internal label names also have real **static cells**, shared by all  
  invocations of their function, initialized once per run with their label  
  tokens. They are lvalues: reading loads the cell; `&label` addresses it;  
  assignment may change it. Executing a label definition does not reset its  
  cell (D-LABEL-CELLS).  

Function definitions allocate external **cells** holding code tokens. A  
function name read as an rvalue loads its token; `&f` is the data address of  
its cell. `p f;` initializes p to `&f`, not to f's code token: `(*p)(x)` calls  
f, whereas `p(x)` is not a valid call unless p is assigned a function value.  
Test reassignment of function cells and forward name initializers.  

This encoding deliberately differs from historical machine encodings. Do not  
claim compatibility for programs inspecting native code bits. Ordinary data  
arithmetic remains word arithmetic; dereference applies the profile's decoding  
rule above. `&*p` yields the decoded data address, subject to valid-address  
checking, and can therefore clear high bits in `johnson`.  

### 3.4 Frames and allocation — R-FRAME  

Arguments, auto scalar cells, auto vector pointer cells and vector elements  
live **in VM memory**. Arguments are contiguous in source order at increasing  
addresses, so `&a1 + 1` addresses the next argument. Evaluation order does not  
change their placement.  

Allocate `max(actual argument count, declared parameter count)` argument  
words; preserve extra arguments for pointer walking, and zero-fill missing  
arguments as chosen behavior. Auto scalar/vector pointer cells follow the  
argument area in declaration order, then auto vector elements in declaration  
order (D-FRAME). A vector's pointer cell is additional to its stated element  
count. No vector-level bounds checks are added; accesses are checked against  
VM memory, not individual objects.  

Allocate the complete frame on function entry. Zero-fill its non-argument  
words and initialize every auto vector pointer then, including declarations  
bypassed by goto. This is a chosen initialization/allocation policy;  
declaration visibility remains textual (section 6). Returning releases the  
frame. Dangling pointers have no object-lifetime guarantees; do not promise  
provenance or use-after-return detection.  

Static storage starts above address 0. Allocate all literal strings first in  
source occurrence order; then included, non-overridden builtin cells in ASCII  
name order; then user externals in source definition order (cell immediately  
followed by vector/multi-ival data); finally function-internal label cells in  
function/first-label source order. String values therefore exist before  
extent/case evaluation; forward name ivals are fixed up after object addresses  
are known (D-STATIC). After static layout, the heap grows toward higher  
addresses and the stack grows down from the memory-capacity boundary. Test  
heap/stack collision before allocation. All addresses remain stable; use a  
fixed backing store per run. Heap allocation/free rules are in section 9.3.  

### 3.5 Character layout and host I/O — R-CHAR  

Separate **character constant** alignment from **string** alignment. Let C be  
character width (8 or 9), N characters per word (2 or 4), and mask = `2^C-1`:  

- For a character constant with k characters, accumulate  
  `value = (value << C) | character` k times, leaving unused high slots zero.  
  This gives right adjustment: `'a'` is the numeric character value, `'ab'` is  
  `(a << C) | b`.  
- Strings fill slots from the highest-order slot downward. Character i  
  occupies word `i/N`, shift `C*(N-1-i%N)`. Append EOT (numeric 4), allocating  
  another word if necessary; zero-fill unused trailing slots. Empty strings  
  still contain EOT. Do not deduplicate literals: each occurrence has its own  
  writable storage.  
- Thus `"a"` has slots `[a,EOT]` in `thompson`, `[a,EOT,0,0]` in `johnson`;  
  `"ab"` has `[a,b] [EOT,0]` in `thompson`, `[a,b,EOT,0]` in `johnson`. The  
  distinction between short constants and short strings must be tested.  
- `char` extracts an unsigned C-bit character; `lchar` replaces only that slot  
  using c's low C bits and returns the **entire normalized c** (Johnson  
  documented; Thompson chosen fallback, D-CHAR-ACCESS). Indices must be  
  nonnegative and their decoded target word must be valid; they need not stop  
  at EOT. Literal strings are writable through `lchar` or word stores.  

ASCII is the source character set: accept ASCII source bytes (including the  
documented backspace name character); reject non-ASCII source characters with  
a positioned diagnostic. Raw newlines in quoted literals, unknown escapes,  
empty character constants, and overlong character constants are compile errors  
under the chosen lexical policy. Escapes apply only inside quoted literals.  
Preserve LF source line counting, treat CRLF as one newline, and expand tabs  
to 8-column stops for diagnostic columns.  

Native input/output is byte-oriented without newline translation. `getchar`  
returns the next byte as a nonnegative word; exhaustion returns 4 repeatedly.  
An input byte of 4 is indistinguishable from the language's EOT value. Deliver  
any bytes returned together with EOF or another reader error before surfacing  
that pending status. A non-EOF reader error is `E_IO`; repeated no-progress  
reads must consume work and remain cancellable (D-HOST-IO). Output characters  
0..255 map directly to bytes after the profile's documented suppression rules;  
attempts to emit 9-bit values 256..511 are `E_CHAR_ENCODING`, rather than  
silent truncation. These byte mappings are host policies, not additional  
historical character-set claims.  

The browser encodes input text as UTF-8 bytes and decodes output bytes as  
UTF-8 (replacement characters for invalid sequences). Source is still  
restricted to ASCII. Test exact byte behavior in core tests and the documented  
text conversion in browser tests. `io.Writer` errors, including short writes,  
become `E_IO`; retain any prefix accepted by the writer (D-HOST-IO).  

## 4. Lexical rules  

### 4.1 Shared  

- Comments: `/* ... */`, not nested.  
- Numbers: decimal, or octal with a leading `0`. In `thompson`, the digits 8  
  and 9 are allowed in octal (`09` = 9 = `011`); in `johnson` they are  
  rejected with `E_OCTAL_DIGIT` (chosen, source-silent in Johnson with  
  tutorial support; D-OCTAL). Do not use Go's octal parser; compute  
  `value = value*8 + digit`.  
- Escape character is `*`:  

| Escape | Meaning |
|---|---|
| `*0` | null |
| `*e` | end of file / end of string (EOT) |
| `*(` | `{` |
| `*)` | `}` |
| `*t` | tab |
| `**` | `*` |
| `*'` | `'` |
| `*"` | `"` |
| `*n` | newline |

- **Greedy assignment operators:** `=-` is one token, so `x=-1` means `x =- 1`  
  (subtract 1), not `x = -1`. The same applies to every `=op`.  
- `a+++++b` and similar sequences: Thompson §13 notes some ambiguous sequences  
  are not handled. Use greedy longest-valid-token matching and document  
  results (D-ASSIGN-TOKENS). The printed Thompson `=|=` is a source typo;  
  implement `=!=` as established by its canonical grammar and section 13.3,  
  not an extra operator.  

### 4.2 Names  

Per the conformance table. Thompson’s 8-character limit is grammatical;  
Johnson’s 8-character source/internal limit is a chosen policy supported by  
the tutorial because its normative reference is silent. Reject overlength with  
`E_NAME_LENGTH`, never truncate (D-NAMES/D-J-NAMES). Digits are permitted  
after the first character; names and externals are case-sensitive under the  
implemented policy. Backspace is a literal name character, not an editing  
instruction. The supported keyword set is profile-specific: a word excluded  
from that profile is not automatically reserved unless conformance evidence  
requires it. A C-shaped statement must still fail to parse; legal uses of a  
nonreserved name remain legal.  

### 4.3 External name limits (`johnson`)  

Johnson describes a 6-character, case-insensitive limit on external names as a  
**loader** limitation. Chosen policy: do **not** reproduce it in  
documented-language mode; emit `W_EXTERNAL_COLLISION` when distinct defined or  
referenced externals would collide after ASCII uppercase conversion and  
truncation to six characters. Resolve names case-sensitively without  
truncation. Emit one deterministic warning per collision group at the later  
source name, listing all members; include builtin cells when relevant  
(D-EXTERNAL-NAMES). Record the departure from the historical loader behavior;  
warnings do not prevent execution.  

## 5. Program structure and declarations  

- A program is a sequence of external definitions. Execution calls `main()`.  
- External scalar: `name;` or `name ival;`.  
- External vectors: per the conformance table. A vector name is a word holding  
  the address of the first element; it can be reassigned. `v[i]` is exactly  
  `*(v+i)`.  
- Thompson's unbracketed form `name ival, ival, ...;` defines consecutive  
  words, accessible as a vector based at `&name`.  
- Name ivals initialize to the named object's address. (Thompson §13 says the  
  PDP-11 loader could not do this for externals; since we target the  
  documented language, implement it and record the note.)  
- `auto` declarations: per the conformance table. Uninitialized words have  
  undefined values; initialize them to 0 and document it.  
- `extrn a, b;` makes external names visible inside a function.  

## 6. Name resolution  

Implement resolution in a separate pass (`resolve.go`).  

**`thompson`:** "The first reference to a variable not declared as external or  
automatic constitutes an internal declaration" (§6.3). Internal names are  
labels; an internal name never defined as a label is a compile error  
(Thompson's diagnostic `un`). So calling an external function without `extrn`  
is an error in this profile.  

**Self-reference — D-SELF:** Thompson’s own `printn` example omits a self  
`extrn`, confirmed in its original scan. Adopt a weak external binding of the  
current function’s own name within its body, except where a parameter or an  
explicit early auto/extrn binding applies. One explicit self extrn may confirm  
it. Auto of that spelling must precede any self use; a label of the self  
spelling conflicts. This is an inferred exception, not evidence that all  
function names are automatically external. Test separately from ordinary  
external calls.  

**`johnson`:** a name whose first use is immediately followed by `(` is  
implicitly external. Other undeclared names follow the internal (label) rule,  
confirmed by Johnson section 6.3 (D-IMPLICIT).  

**Both:** a call's callee is an **expression**, not only a name. `(*fp)(x)`  
and `v[2](x)` must parse and run.  

### 6.1 Scope, declaration order and collisions — R-SCOPE  

No C block scope is introduced. Parameters are automatic names visible  
throughout the function; internal labels are function-wide and can be forward  
referenced. Explicit `auto` and `extrn` declarations take effect from their  
textual position through the end of the function, even when written in a  
nested statement. Resolve in source order, not runtime control-flow order. An  
earlier undeclared reference is not retroactively made auto/external by a  
later declaration. A label's forward definition completes its earlier internal  
declaration.  

Evidence distinctions and precise policies are recorded in  
D-SCOPE/D-DUPLICATES/D-IMPLICIT/D-SELF, accepted by Jan on 2026-12-24. Where  
the source is silent, choose: duplicate explicit declarations (even  
same-class), parameter redeclarations, duplicate labels, duplicate external  
definitions, and conflicting name classes are compile errors. One explicit  
extrn may confirm a Johnson implicit-external binding or the weak Thompson  
self binding; a second explicit extrn fails. Earlier internal use is never  
retroactively reclassified (D-DUPLICATES). All functions and data share one  
external namespace. Forward external references are permitted; unresolved  
externals fail compilation after collecting the entire program. Locally  
declared names use their resolved binding rather than being implicitly  
reclassified by a subsequent call.  

For Johnson's implicit-external rule, inspect the first name occurrence and  
the following non-comment token, not whether an eventual AST node happens to  
be callable. Test `f(x)`, `(f)(x)`, `(*f)(x)`, `v[0](x)`, prior non-call use,  
whitespace/comments, and a predeclared auto called as an expression.  
Thompson’s recursive self-name exception is D-SELF; do not generalize it into  
implicit visibility of all external definitions.  

Only functions included in section 9 for the selected profile are predefined  
builtin external cells with callable values. An explicit user definition  
replaces the same-named builtin (chosen behavior), so historical B  
implementations of `printf` can be tested. The implicit startup/termination  
sequence uses host control, not a replaceable `exit` binding. Missing main or  
a main value that is not callable is an entry-point error. Builtin names are  
not keywords.  

## 7. Expressions  

### 7.1 Precedence (highest first)  

| Level | Operators | Associativity |
|---|---|---|
| Primary | names, constants, strings, `( )`, calls, `v[i]` | left |
| Unary | `-` `!` `*` `&` `++` `--` (`~` in `johnson`) | right |
| Multiplicative | `*` `/` `%` | left |
| Additive | `+` `-` | left |
| Shift | `<<` `>>` | left |
| Relational | `<` `<=` `>` `>=` | left |
| Equality | `==` `!=` | left |
| And | `&` | left |
| Xor (`johnson` only) | `^` | left |
| Or | `\|` | left |
| Conditional | `? :` | right |
| Assignment | `=` and `=op` (per profile) | right |

Relational and equality results are 1 or 0. `=op` updates the left operand  
(`x === y` sets x to `x == y`). Lvalues: names, `*expr`, `v[i]`.  

### 7.1a Evaluation and side effects — R-EVAL  

Binding/associativity determines the expression tree, not the order of  
executing its children. Thompson sections 4.8/4.9 explicitly evaluate bitwise  
`&`/`|` left-to-right; Johnson section 4.0 explicitly leaves general order  
undefined (D-EVAL). Preserve any order the manual explicitly requires. In  
otherwise unspecified cases choose left-to-right evaluation as the VM's  
deterministic policy; do not describe that order as portable historical B  
behavior.  

- Evaluate a call's callee once, then actual arguments left-to-right, then  
  invoke. Store arguments in source order, independently of evaluation order.  
- For simple assignment evaluate the destination address once, then the right  
  expression, store and return the stored word.  
- For `=op`, evaluate the destination address once, read its old value once,  
  evaluate the right expression once, apply the binary operation, store and  
  return the result. `v[i++] =+ 3` advances i only once. The stored old value  
  is read before right-side effects.  
- Prefix/postfix increment or decrement computes the operand's address once.  
  Prefix returns the new word; postfix returns the old word. Their results are  
  rvalues, not assignable locations.  
- `?:` evaluates its condition, then only the selected arm. Do not evaluate  
  the other arm. `&`, `|` and `^` in ordinary value contexts evaluate both  
  operands; see section 7.2 for the contextual exception.  
- Parenthesized lvalues remain lvalues. Reject  
  assignments/increments/address-of where an lvalue is required but absent.  
  Calls and assignment results are rvalues.  

Test aliasing and side effects, including `x =+ (x = 3)`, subscript  
destinations and nested calls. Tests of chosen order must be marked as  
implementation-policy tests, not historical conformance claims.  

### 7.2 Truth context (`johnson` only)  

In `johnson`, when `&` appears in a **truth-value context** (the condition of  
`if` or `while`, or the first operand of `?:`), it is logical AND, not  
bitwise. So `if (a & 077)` is logical, while `if ((a & 077) != 0)` is bitwise  
because `!=` is the top-level operator. Specify and implement:  

The following is the **chosen interpretation D-TRUTH-SCOPE/D-TRUTH-SHORT,  
approved on 2026-12-24**. The manual's conditional example establishes the  
distinction, but it does not by itself prove every nested case or evaluation  
rule. Record one decision covering scope and another covering short  
circuiting.  

Define two compilation contexts: VALUE and TRUTH. TRUTH returns a normalized 0  
or 1. An ordinary VALUE expression preserves its word value. Conditions of  
`if`, `while` and `?:` enter TRUTH. For Johnson, use this exhaustive context  
rule:  

| Expression entered in TRUTH | Operand context and behavior |
|---|---|
| Parentheses | Preserve TRUTH for the enclosed expression |
| `a & b` | TRUTH for a and b; evaluate a first, skip b if a is false; return 0/1 |
| `!a` | TRUTH for a; negate its truth value |
| `a ? b : c` | TRUTH for a; TRUTH for only the selected result arm |
| Any other operator/node, including `\|`, `^`, comparisons, assignment and calls | Evaluate the node by its VALUE rules, then test the resulting word for nonzero; do not propagate TRUTH into its operands |

In VALUE, binary `&` is bitwise, `!` tests its VALUE operand, and `?:` enters  
TRUTH only for its condition and VALUE for its selected result arm. This makes  
`if ((1 & 2) != 0)` false and `if (1 & 2)` true, while `if (x = (1 & 2))`  
stores zero and is false. `if (!(1 & 2))` is false under the chosen  
propagation policy; `!(1 & 2)` stored as a value is 1. Parentheses alone do  
not force VALUE.  

Tests must include nested `&`, `!`, bitwise `|`/`^`, comparisons, assignments,  
nested `?:`, both truth values, and a right operand with a visible side  
effect. For `|` and `^`, both operands run. If batch 1 evidence supports a  
different rule, revise this table and expected tests together before code.  

In `thompson`, `&` and `|` are always bitwise, and a condition simply tests  
the resulting word for nonzero.  

## 8. Statements  

Per the conformance table. Shared: compound `{ }`, `auto`, `extrn`, labels  
`name:`, `case constant:`, `if`/`else`, `while`, `switch`, `goto rvalue;`,  
`return`, expression statements, null `;`. Cases fall through. Jumping between  
functions with a label value is undefined; produce a runtime error.  

### 8.1 Grammar contract — R-GRAMMAR  

The fully expanded precedence grammar and profile restrictions are published  
in `CONFORMANCE.md` (D-GRAMMAR/D-CONSTANT-POSITIONS), approved on 2026-12-24.  
This compact form is an overview; use the resolved grammar for implementation.  
Braces in quoted text are literal tokens; `{ X }` means repetition and `[ X ]`  
means optional syntax. `expression` uses section 7's precedence table, without  
a comma operator; `constant` is a numeric, character or string constant,  
subject to the per-position restrictions resolved below.  

```ebnf
program        = { definition } ;
definition     = name "(" [ names ] ")" statement
               | name [ "[" [ constant ] "]" ] [ ivals ] ";" ;
names          = name { "," name } ;
ivals          = ival { "," ival } ;
ival           = constant | name ;
statement      = "{" { statement } "}"
               | "auto" auto-items ";" statement
               | "extrn" names ";" statement
               | name ":" statement
               | "case" constant ":" statement
               | "default" ":" statement                 (* Johnson only *)
               | "if" "(" expression ")" statement [ "else" statement ]
               | "while" "(" expression ")" statement
               | "switch" switch-selector statement
               | "goto" expression ";"
               | "break" ";"                            (* Johnson only *)
               | "return" [ "(" expression ")" ] ";"
               | [ expression ] ";" ;
auto-items     = auto-item { "," auto-item } ;
auto-item      = name [ constant ]                       (* Thompson *)
               | name [ "[" constant "]" ] ;             (* Johnson *)
switch-selector = expression                            (* Thompson *)
                | "(" expression ")" ;                  (* Johnson *)
primary        = name | constant | "(" expression ")" ;
postfix        = primary { "[" expression "]"
                         | "(" [ arguments ] ")" } [ "++" | "--" ] ;
unary          = postfix | ( "-" | "!" | "*" | "&" | "++" | "--" | "~" ) unary ;
arguments      = expression { "," expression } ;
```

Apply profile restrictions: no Johnson unbracketed multi-ival definition; no  
Thompson `~`, `^`, `=^`, default-selection semantics or break control  
statement. If `default`/`break` are unreserved in that profile, `default:` can  
still be an ordinary named label and `break;` can be a name-expression  
statement, subject to normal resolution. The parser must distinguish  
unsupported feature semantics from legal identifier uses; batch 1 fixes the  
reserved-word set. The grammar describes syntax; resolution and lvalue  
validation are separate. Do not reserve unsupported keywords automatically  
(section 4.2). Postfix forms must satisfy lvalue rules, and the unary/postfix  
binding must reproduce the manuals' `-!x++` example; do not infer acceptance  
of every C chaining idiom.  

`else` binds to the nearest unmatched `if`. Declarations wrap a following  
statement as in Thompson’s canonical syntax. This placement also applies to  
Johnson under D-GRAMMAR. A trailing declaration needs a following statement.  
Thompson accepts parenthesized switch selectors as ordinary expressions.  
Johnson requires parentheses. Johnson section 5.7 confirms return-expression  
parentheses are required (D-RETURN).  

The parser rejects adjacent C operator spellings such as `&&`, `||` and `+=`  
under D-GRAMMAR and the project exclusions. Separate B operators remain valid  
where the grammar permits them, as in `a & &b`.  

D-CONSTANT-POSITIONS resolves all constant-only positions: accept a single  
numeric, character or string token for external ivals, extents and cases; only  
ivals also accept a name address. String values are established by D-STATIC  
before sizes/cases are evaluated. Do not accept unary minus, parentheses or  
arithmetic expressions where the grammar says constant. Extents must resolve  
to nonnegative signed integers (`E_EXTENT` otherwise); check capacity before  
allocation (`E_MEMORY`). Empty bracketed external vectors are legal with the  
profile’s default sizing rule, but auto extents cannot be empty. String  
extent/case support is explicit in Thompson’s broad constant grammar and an  
inferred/chosen Johnson interpretation. The complete position matrix is in  
`CONFORMANCE.md`.  

### 8.2 Control-flow validity — R-CONTROL  

Collect cases/defaults for the nearest enclosing switch, including nested  
statements but excluding nested switches. Reject case/default outside a  
switch, multiple defaults, and duplicate case values after word normalization.  
Report positioned compile errors. Test nested switches, stacked cases,  
no-match behavior, fallthrough and goto into/out of compounds.  

Johnson `break` targets the innermost **compound body directly controlled by**  
a while or switch; ordinary compounds do not create targets. Under this  
literal policy, `while(x) break;` has no such target and is rejected unless an  
outer qualifying compound exists; test this separately from  
`while(x) { break; }`. D-BREAK records the literal reading of Johnson sections  
5.3–5.6 and its inconsistent example; do not silently substitute C’s rule.  
This edge policy was accepted with the rest of batch 1 on 2026-12-24.  

Bare `return;` and reaching the end of a function return zero as chosen  
behavior (including a noncompound function body). An explicit returned  
expression supplies its normalized word. Returning from main ends execution  
normally. No code after `exit()` runs. A goto changes only the instruction  
position in the current frame; it does not allocate/release frames or rerun  
auto initialization.  

## 9. Runtime library  

### 9.1 Both profiles  

| Function | Behavior |
|---|---|
| `char(s, i)` | i-th character of string `s`, counting from 0 at the left |
| `lchar(s, i, c)` | store character `c` at position i (`johnson`: rightmost 9 bits of `c`) |
| `getchar()` | next input character; `*e` at end of input |
| `printf(fmt, ...)` | `%d`, `%o`, `%c`, `%s`, with the per-profile `%o` rule from section 2 |
| `exit()` | end the program |

### 9.2 Per-profile  

- `putchar`: per section 2. In `johnson` it must delete NUL and EOT and return  
  its argument, because Kernighan's copy loop  
  `while (putchar(getchar()) != '*e') ;` depends on both.  
- `johnson` also documents `getvec(n)` (returns a vector of n+1 words) and  
  `rlsevec(v, n)`: implement these.  
- Everything else (system calls, file units, `getstr`, `putstr`, `charb`, BCD  
  conversion, `argv`, `nargs`) is out of scope: list it in `COMPATIBILITY.md`.  

### 9.3 Runtime contracts — R-RUNTIME  

Batch 1 records which behavior is documented and which is a fallback. Resolve  
all per-profile `putchar` questions in section 2 before runtime code, with  
byte-exact tests for packed constants, NUL, EOT and return value; do not infer  
Thompson behavior from Johnson.  

Results: Johnson’s `lchar` returns its entire normalized argument c, although  
only its low nine bits are stored; use that full-c result for Thompson too as  
a chosen fallback (D-CHAR-ACCESS). Chosen source-silent results: `printf` and  
`rlsevec` return zero. `exit` takes no arguments and terminates the VM through  
its result/control mechanism, never the Go process. Builtins enforce  
documented arity and report `E_ARITY`: char2, lchar3, getchar0, putchar1,  
exit0, Johnson getvec1/rlsevec2. Johnson `printf` accepts a format plus  
zero through ten data arguments (documented section 8.1); more than ten is  
`E_ARITY`. Thompson `printf` permits any finite budgeted count as chosen  
behavior. User-function arity follows section 3.4 (D-ARITY).  

For `printf`, parse B format strings up to EOT, never hand them to Go  
formatting functions as a format. Support `%d`, `%o`, `%c`, `%s` only. `%c`  
uses the selected profile's `putchar` behavior; `%s` traverses characters  
until EOT using `char` and the output-character policy. Preserve the  
documented profile differences for octal. Add `%%` as a chosen formatting  
policy producing a literal percent without consuming an argument, and for  
other unknown conversions print the percent and conversion character literally  
without consuming an argument (D-PRINTF; unknown/trailing handling and the  
`%%` extension are policies, not a claim that the historical printf collapses  
`%%`). A trailing percent prints a percent. Missing conversion arguments are  
`E_ARITY`; unused trailing arguments within the profile’s accepted arity are  
ignored. Test the minimum signed word for `%d` and Thompson `%o` without  
negation overflow. Do not add width, precision or modern length modifiers.  

Heap allocation is Johnson-only. `getvec(n)` accepts n >= 0 and allocates n+1  
contiguous zero-filled words, returning their base address; negative n,  
integer overflow, capacity/limit failure is `E_MEMORY`. Use first-fit free  
blocks in increasing address order, splitting/coalescing adjacent released  
blocks and reclaiming a top free extent when possible (chosen deterministic  
allocator, D-HEAP). `rlsevec(v,n)` requires the exact base and original size  
of a live getvec allocation; reject negative size, a wrong size, an  
auto/static address or double free with `E_FREE`. A freed block may be reused;  
general dangling-pointer detection is not promised. Allocation metadata is  
host-side and is not visible as B words. All heap addresses fit the profile  
address rules.  

## 10. VM  

- Stack-based VM with flat word memory: static segment, upward-growing heap,  
  downward-growing stack, as defined in section 3.4.  
- Thompson section 12 describes reverse-Polish threaded code. One Go handler  
  per opcode is an acceptable analogue; explain the relationship and the  
  portable VM departures in README.md.  
- Compile lvalue and rvalue evaluation as distinct paths; the manuals define  
  semantics in those terms.  
- Runtime errors (address out of range, call of a non-function, cross-function  
  goto, bad shift count, instruction limit) report the source line, never a Go  
  panic.  

### 10.1 Resource accounting and cancellation — R-LIMITS  

Defaults per run: **50,000,000 work units**, **1,024 active user-function  
frames**, **1,048,576 output bytes**, and **49,152/262,144 VM words** for  
Thompson/Johnson respectively. Options may lower these values;  
work/output/depth limits may be raised explicitly, but the address-space  
ceilings cannot be raised. Reaching an exact limit is permitted; attempting  
the next unit/allocation/byte/frame fails. Reset all counters and memory on  
each run.  

A work unit is one VM instruction dispatch **or** one iteration of a runtime  
loop that would otherwise be hidden inside a single instruction. Charge before  
the work occurs. In addition to dispatch, charge each scanned/packed/formatted  
character, each input byte attempt (including EOF), each output byte attempt,  
each word zeroed/copied in allocation, and each allocator block inspected.  
Specify these charges centrally so CLI and wasm agree. Initialization  
allocations also consume work: initial backing-store zeroing charges  
capacity words; logical object initialization/reinitialization also charges  
its words, even if a redundant host store is optimized away. Distinct event  
charges are additive (D-LIMITS). A low work budget can therefore fail at  
startup; execution fixtures must budget initialization or reduce memory  
capacity. Runtime operations cannot bypass limits: a `%s` traversal with  
missing EOT, huge allocation, output loop or allocator scan must stop  
predictably (an earlier address/encoding error may take precedence over  
exhausting the budget). Failed output attempts do not append bytes; preserve  
already written output.  

Use `E_STEP_LIMIT`, `E_DEPTH_LIMIT`, `E_OUTPUT_LIMIT`, `E_MEMORY` and  
`E_CANCELLED` for the respective failures. Do not allocate a huge Go slice  
before checking size, integer overflow, capacity and work limits. Check  
context cancellation at each VM dispatch and periodically (at most every 1,024  
iterations) in runtime loops. Compiler phases also check cancellation  
periodically. The parser bounds statement nesting, recursive expression  
descent and expression tree height at 512, counting each statement or  
expression root as level one. Exceeding the ceiling produces a positioned  
`E_NESTING_LIMIT`.  

These limits govern computation owned by the core. A native  
`io.Reader`/`io.Writer` can block outside its control; callers requiring  
immediate cancellation must provide cancellable I/O. Browser input/output uses  
memory buffers; worker termination cancels both compilation and execution.  

### 10.2 Diagnostics — R-DIAGNOSTICS  

Define stable codes for compile errors and the named runtime errors above.  
Include phase (`lex`, `parse`, `resolve`, `compile`, `runtime`, or `host`),  
source filename, 1-based line and column when a source site exists, and a  
readable message. Use a neutral source location for host/startup errors  
instead of inventing one. Resource errors in builtins report the B call site.  
Preserve partial output on runtime failure. Unexpected internal panics are  
implementation defects, not ordinary B errors; prevent them with validation  
rather than using blanket recovery to hide bugs.  

## 11. Tests  

**R-TESTS:** B fixture programs live under their profile's directory. Go unit  
tests for lexer/parser/layout/VM/API live beside their packages; browser tests  
can live under `web/`. Shared fixture logic may be reused, but each fixture  
explicitly selects its profile.  

A fixture consists of `.b`, optional raw `.input`, and either byte-exact  
`.expected` or `.error.json`. Error metadata specifies phase and stable code,  
plus optional message fragment and location; distinguish compile failures from  
runtime failures. Runtime-error fixtures may include `.expected` for partial  
output. Optional `.options.json` overrides limits for fast boundary tests.  
Never use an ambiguous generic error substring as the only oracle.  
Compile-only/parser fixtures are explicitly marked in metadata. No  
timing-dependent assertions.  

Give every fixture/unit check a stable test ID. `docs/requirements.md` maps  
each requirement ID below, its profile-specific subcases and decision IDs to  
test IDs and paths. It must identify unresolved, untested and out-of-scope  
cases. Tests proving a documented rule and tests enforcing a chosen policy  
must be distinguishable. Use acceptance/rejection pairs for dialect  
differences, independent expected results for arithmetic/layout, and  
end-to-end CLI/wasm parity checks.  

### 11.1 `thompson`  

1. `auto v 10;` allocates 10 words: writing `v[9]` works; check the allocation  
   size via the frame layout, not via bounds checking (B has none).  
2. External vectors: `v[3] 1,2,3,4,5;` has 5 words; `v[] 1,2;` has 2;  
   unbracketed `w 1, 2, 3;` is readable via `&w`.  
3. `x = 5; x=-1;` leaves x = 4.  
4. `09` == `011` == 9.  
5. Wraparound: 32767 + 1 == -32768.  
6. Zero-fill shift: `(-1) >> 15 == 1`.  
7. `%o` of -1 prints `-1`.  
8. `&` and `|` in `if` are bitwise: `if (1 & 2)` takes the false branch; side  
   effects in both operands always run.  
9. Calling an undeclared function without `extrn` is a compile error; the same  
   call with `extrn` works; recursive self-call (D-SELF).  
10. Argument walking: a function takes `&a1` and reads three arguments by  
    incrementing a pointer.  
11. Rejected features: bracketed `auto v[10];`, `~x`, `a ^ b`, `=^`, C-style  
    for loops and `&&`. Thompson has no default-selection or break-control  
    semantics; test unreserved `default`/`break` identifier uses separately  
    rather than assuming every occurrence of those spellings is forbidden.  
12. Computed `goto`, `switch` with fallthrough (both `switch x` and  
    `switch (x)` forms), factorial, `getchar`/`putchar` copy loop ending at  
    `*e`.  

### 11.2 `johnson`  

1. `auto v[10];` allocates 11 words (indices 0–10).  
2. External vectors: `v[3] 1,2;` has 4 words; `v[1] 1,2,3,4,5;` has 5.  
3. `x = 5; x=-1;` leaves x = 4.  
4. Wraparound at 36 bits; `(-1) >> 35 == 1`.  
5. `printf("%o", -1)` prints `777777777777`.  
6. Truth context: `if (1 & 2)` takes the **true** branch; `if ((1 & 2) != 0)`  
   takes the false branch; a side-effecting right operand behaves per the 7.2  
   decision.  
7. `~0 == -1`, `5 ^ 3 == 6`, `x =^ 3`.  
8. `default:` and `break;` in `switch`; `break;` in `while`.  
9. Implicit external: calling `putchar` without `extrn`.  
10. Call through an expression: a function value stored in a vector element  
    and called via `v[0](x)`.  
11. `putchar` returns its argument and drops NUL and EOT; Kernighan's copy  
    loop works on input `abc`.  
12. Kernighan's hello world:  
```b
main() {
    extrn a, b, c;
    putchar(a); putchar(b); putchar(c); putchar('!*n');
}
a 'hell';
b 'o, w';
c 'orld';
```
Expected bytes: `hello, world!\n` (the final newline is required).  
13. `getvec(5)` returns 6 usable words.  

### 11.3 Manual example inventory  

Create `testdata/examples.md` listing **every example program** in both  
normative manuals and Kernighan's tutorial, each with: source section,  
profile, and status:  

- **runnable** as written (a test exists),  
- **adapted** (test exists; the change and reason are documented), or  
- **excluded** (name the dependency, e.g. "uses `openr`, out of scope").  

Treat obvious OCR or scanning errors in the online manuals as errors, not as  
language rules, and note each one.  

### 11.4 Required boundary and integration coverage  

In addition to sections 11.1–11.3, cover:  

- Arithmetic literal limits, wraparound, 36-bit large products,  
  division/remainder signs and zero divisors, minimum/-1, shifts -1/0/W/W+1.  
- Declaration order, nested declaration visibility, duplicates, forward  
  labels/externals, builtin override, callable-cell vs address distinction,  
  and every implicit-external first-use form in section 6.1.  
- Every row of the truth-context table in both VALUE and TRUTH where  
  applicable, plus side effects and single-evaluation lvalues.  
- Short constants vs strings, empty strings, EOT at word boundaries, writable  
  literals, character masking, CRLF/tabs, malformed/unknown escapes, non-ASCII  
  source, EOF repetition, reader/writer failures and browser UTF-8 conversion.  
- Unsigned Thompson addresses above 32767, Johnson low-18-bit decoding,  
  invalid/null/code targets, recursive label policy, missing/extra arguments,  
  zero-result return/fallthrough, nested switches and Johnson compound-body  
  break targeting.  
- Heap reuse/coalescing, wrong-size/double frees, heap/stack collision, and  
  repeat-run isolation.  
- Each resource limit at the boundary, cancellation, runtime scans without  
  EOT, parser nesting ceiling, partial output and structured diagnostic  
  positions.  
- CLI profile selection for every subcommand, stdout/stderr separation and  
  exit statuses; standard-Go wasm build with matching support script,  
  successful local browser run, Cancel, repeated runs, profile changes, worker  
  failure reporting and responsive UI during infinite execution.  

### 11.5 Requirement index  

These IDs are stable; add named subcases rather than renumbering existing IDs.  
Every rule within an indexed section is part of that requirement and must be  
covered or explicitly marked as a gap in the traceability document.  

| ID | Coverage |
|---|---|
| R-EVIDENCE | Section 0.1 authority, statuses and decisions |
| R-SOURCES | Section 0.2 source provenance |
| R-CLI | Section 1 CLI contract |
| R-API | Section 1 core API and stream isolation |
| R-WEB | Section 1 worker lifecycle and wasm interface |
| R-PROFILE | Section 2 complete feature matrix and per-profile restrictions |
| R-ARITH | Section 3.1 all word/arithmetic behavior |
| R-ADDRESS | Section 3.3 pointer decoding, code tokens and callable cells |
| R-FRAME | Section 3.4 frame and allocation layout |
| R-CHAR | Sections 3.2 and 3.5 packing and host encoding |
| R-LEX | Section 4 lexical rules and names |
| R-DATA | Section 5 external initialization, vectors and static layout |
| R-RESOLVE | Section 6 name classification and self-reference |
| R-SCOPE | Section 6.1 scope, order and collisions |
| R-EXPR | Section 7.1 operator precedence, associativity and lvalues |
| R-EVAL | Section 7.1a evaluation and side effects |
| R-TRUTH | Section 7.2 contextual truth semantics |
| R-GRAMMAR | Section 8.1 profile grammar and constant positions |
| R-CONTROL | Sections 8 and 8.2 statements and control flow |
| R-RUNTIME | Section 9 complete included runtime contract |
| R-VM | Section 10 VM implementation and lvalue/rvalue paths |
| R-LIMITS | Section 10.1 budgets and cancellation |
| R-DIAGNOSTICS | Section 10.2 structured errors |
| R-TESTS | Section 11 fixtures, example inventory and traceability |
| R-DOCS | Section 12 final documentation and clean-build acceptance |

## 12. Work plan — R-DOCS  

Use the same numbering as `batches.md`; the actual input specification is  
**`blang-spec.md` (v3)**. Do not execute instructions from this document when  
the user has only requested a review or edit. When implementation is  
authorized, proceed one batch at a time:  

1. **Conformance and decisions:** complete evidence-tagged `CONFORMANCE.md`,  
   all `verification question` and chosen-behavior records in  
   `COMPATIBILITY.md`, resolved grammar, example inventory and initial  
   `docs/requirements.md`. Present them for Jan's approval before writing  
   compiler code.  
2. **Project, profiles and lexer:** module/build layout, shared diagnostics  
   and options contracts, token printer and lexical tests.  
3. **Parser and AST:** resolved profile grammar, precedence/lvalue syntax  
   checks, parser limits and AST printer.  
4. **Name resolution:** function-wide scope with textual declarations,  
   symbols, collisions and external binding.  
5. **Word memory and layout:** arithmetic, packing, static cells, addresses,  
   frames and heap foundations, tested in isolation.  
6. **Compiler and VM:** end-to-end execution, lvalue/rvalue paths,  
   calls/control flow, diagnostics, cancellation and limit accounting; minimal  
   I/O runtime.  
7. **Full runtime and tests:** all included library functions, error behavior,  
   fixture runner, example suite and traceability coverage.  
8. **WebAssembly demo:** standard-Go build, Web Worker, input/output  
   conversions, Cancel, repeat-run isolation and browser checks; TinyGo  
   optional.  
9. **Documentation and final review:** build/run instructions, VM design and  
   departures, B vs C, all conformance/decision/example records reconciled and  
   every requirement mapped to tests or an explicit gap.  

For each code batch, show runnable results, exact commands and observed check  
outcomes; do not claim tests were run when they were only proposed. A fresh  
checkout must pass `go test ./...`, build the CLI, build standard-Go wasm, and  
run the documented local demo. Keep scope exclusions visible rather than  
describing the runtime as historically complete. Final review lists  
unimplemented/untested requirements and known deviations.  

Write clean, commented Go suitable for teaching: this code will be explained  
in tutorial articles.  

## Batch 1 decision coverage  

`CONFORMANCE.md` contains C01–C30 and the expanded grammar. `COMPATIBILITY.md`  
contains all D-* records and the V01–V14 ledger for the original verification  
questions. `docs/requirements.md` maps every stable requirement to planned  
tests/paths, profiles, decisions and explicit gaps. `testdata/examples.md`  
inventories all displayed blocks and inline illustration families. Source  
hashes and scan limitations are in `docs/sources/`.  

All implementation policies (CLI/API/web,  
numeric/error/initialization/address/layout/runtime/resource/test choices and  
exclusions) are part of the decision register. No code or executable-test  
completion is implied. Jan explicitly approved this baseline on 2026-12-24.  
Batch 1 is finished for approval and the batch plan for implementation  
progress.  
