# Manual and tutorial example inventory — batch 1  

“Planned runnable” means intended unchanged source program, and “planned  
adapted” means a harness, correction or dependency substitution is required.  
These labels track the eventual fixture suites. The parser-only verification  
is recorded under [Progress](#progress).  

Sources:  
[T: Thompson](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/kbman.html)  
(`thompson`),  
[J: Johnson](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/bref.html)  
(`johnson`),  
[K: Kernighan, A Tutorial Introduction to the Language B](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/btut.html)  
(`johnson`, background/examples only). Source hashes/errata:  
[provenance](../docs/sources/README.md).  

To make omissions auditable, every HTML PRE block is listed, including syntax  
templates, host commands and output displays which are excluded as  
non-programs. Ordinals refer to PRE elements in the exact hashed HTML bodies,  
not future page layout. All complete programs and incomplete function examples  
are individually identified. Inline expressions are language illustrations,  
grouped below rather than misrepresented as independently runnable programs.  
No full manual source is redistributed.  

Planned fixture path for each TEST-EX-T-nnn is  
`testdata/thompson/manual-t-nnn.b`, with J/K under  
`testdata/johnson/manual-j-nnn.b` or `manual-k-nnn.b`. Negative and parse-only  
fixtures use explicit metadata, and harness-only observations may also need Go  
layout tests. The TEST-EX IDs identify those planned fixtures. Each source  
section heading identifies its profile.  

## T — thompson (36 displayed blocks)  

| Example ID | Source section | Description | Status | Dependencies / adaptations / oracle | Planned test ID |
|---|---|---|---|---|---|
| EX-T-001 | Syntax | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-002 | Canonical Syntax | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-003 | Comments and Character Sets | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-004 | 3.0 values and Lvalues | Expression-valued callee | planned adapted | Add main, declarations, function/vector setup; test both conditional selections. | TEST-EX-T-004 |
| EX-T-005 | 3.0 values and Lvalues | Indirect access | planned adapted | Add initialized cell and pointer; retain case as printed only when a matching name is declared. | TEST-EX-T-005 |
| EX-T-006 | 3.0 values and Lvalues | Address-of expression | planned adapted | Add initialized cell and an assertion of its load through the address. | TEST-EX-T-006 |
| EX-T-007 | 4.11 Assignment Operators | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-008 | 5.1 Conditional Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-009 | 5.1 Conditional Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-010 | 5.1 Conditional Statement | Conditional desugaring sketch | planned adapted | Replace metavariable statements and temporary name with explicit harness; compare both condition outcomes. | TEST-EX-T-010 |
| EX-T-011 | 5.3 While Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-012 | 5.3 While Statement | While desugaring sketch | planned adapted | Replace metavariables and closing-bracket transcription typo, add loop harness; E-T-WHILE. | TEST-EX-T-012 |
| EX-T-013 | 5.4 Switch Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-014 | 5.4 Switch Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-015 | 5.5 Goto Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-016 | 5.6 Return Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-017 | 5.6 Return Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-018 | 6.1 External Declaration | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-019 | 6/2  Automatic Declaration | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-020 | 6.3 Internal Declaration | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-021 | 7.0 External Definitions | Implicit startup sketch | planned adapted | Test main entry/termination via host, not by inserting hidden calls into source. | TEST-EX-T-021 |
| EX-T-022 | 7.1 Simple Definition | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-023 | 7.2 Vector Definitions | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-024 | 7.3 Function Definitions | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-025 | 9.1 | Recursive printn function | planned adapted | Preserve function; add main and externally declared call harness, test0 and bases2/8/10. D-SELF; scan confirms omitted self extrn. | TEST-EX-T-025 |
| EX-T-026 | 9.2 | Four-thousand-digit e-minus-two program | planned runnable | Complete program planned unchanged. Use explicit high work budget (initial plan 1,000,000,000) and independently generated high-precision digit/spacing oracle; default50m may be insufficient. Check packed final newlines. | TEST-EX-T-026 |
| EX-T-027 | 9.3 | B implementation of printf | planned adapted | Restore scan-confirmed quote/zero/ten/parenthesis transcription and missing j=0; add printn and main. Test supplied B printf rather than builtin, with bounded data arity and argument walking. E-T-PRINTF. | TEST-EX-T-027 |
| EX-T-028 | 10.0 Usage | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-029 | 10.0 Usage | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-030 | 10.0 Usage | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-031 | 10.0 Usage | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-032 | 10.0 Usage | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-033 | 10.0 Usage | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-034 | 12.0 Implementation and Debugging | Threaded-code arithmetic illustration | planned adapted | Shorten illustrative automatic (over eight characters), declare names and use B numeric syntax to test addition/assignment; assembler instructions excluded. PDP assembler decimal notation is not a B floating literal. | TEST-EX-T-034 |
| EX-T-035 | 13.0 Nasties | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-T-036 | Diagnostics | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |

## J — johnson (62 displayed blocks)  

| Example ID | Source section | Description | Status | Dependencies / adaptations / oracle | Planned test ID |
|---|---|---|---|---|---|
| EX-J-001 | 2.0 Syntax | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-002 | 2.2 Comments and Character Sets | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-003 | 3.0 Rvalues and Lvalues | Call with arithmetic/subscript argument | planned adapted | Add functions, cells, vector and main; deterministic values. | TEST-EX-J-003 |
| EX-J-004 | 3.0 Rvalues and Lvalues | Simple assignment | planned adapted | Add declared cells and assertion. | TEST-EX-J-004 |
| EX-J-005 | 3.0 Rvalues and Lvalues | Three illegal lvalue examples | planned adapted | Three negative compile fixtures, with surrounding declarations to isolate lvalue diagnostics. | TEST-EX-J-005 |
| EX-J-006 | 3.0 Rvalues and Lvalues | Absolute word-address store | planned adapted | Add a declared source value; core memory harness validates address3 store without assuming an OS address map. | TEST-EX-J-006 |
| EX-J-007 | 4.0 Expression Evaluation | Unspecified function-call order | planned adapted | Add functions with visible effects; tag left-to-right result as policy, not historical conformance. | TEST-EX-J-007 |
| EX-J-008 | 5.2 Conditional Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-009 | 5.2 Conditional Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-010 | 5.2 Conditional Statement | Minimum by if/else | planned adapted | Add scalar declarations, both branches and output assertion. | TEST-EX-J-010 |
| EX-J-011 | 5.3 While Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-012 | 5.3 While Statement | Countdown call loop | planned adapted | Add i and counting function; expect ten calls and post-loop i=-1. | TEST-EX-J-012 |
| EX-J-013 | 5.3 While Statement | Sentinel vector search | planned adapted | Add initialized vector and initial i; assert found index. | TEST-EX-J-013 |
| EX-J-014 | 5.4 Switch Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-015 | 5.4 Switch Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-016 | 5.4 Switch Statement | Switch fallthrough fragment | planned adapted | Wrap x/y/z with initialized values; test a/b/no-match paths. | TEST-EX-J-016 |
| EX-J-017 | 5.4 Switch Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-018 | 5.5 Goto Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-019 | 5.6 Break Statement | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-020 | 5.6 Break Statement | Nested while/switch break sketch | planned adapted | Replace ellipsis with finite harness and repair brace/label placement explicitly to match compound-body prose. Retain printed destination inconsistency in provenance; E-J-BREAK. Separate literal-policy edge tests. | TEST-EX-J-020 |
| EX-J-021 | 5.7 Return Statement | Bare return fragment | planned adapted | Add function/main and test chosen zero return. | TEST-EX-J-021 |
| EX-J-022 | 5.7 Return Statement | Value return fragment | planned adapted | Replace metavariable expression with deterministic value; add function/main. | TEST-EX-J-022 |
| EX-J-023 | 6.1 External Declaration | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-024 | 6.2 Automatic Declaration | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-025 | 6.2 Automatic Declaration | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-026 | 6.2 Automatic Declaration | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-027 | 6.3 Internal Declaration | Label-definition typo | planned adapted | Negative semicolon-as-label check plus adapted colon label in a function. E-J-LABEL; do not treat printed typo as alternate syntax. | TEST-EX-J-027 |
| EX-J-028 | 7.0 External Definitions | Implicit startup sketch | planned adapted | Host entry/termination test; no VM dependency on replaceable exit cell. | TEST-EX-J-028 |
| EX-J-029 | 7.1 Simple Definition | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-030 | 7.1 Simple Definition | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-031 | 7.2 Vector Definitions | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-032 | 7.3 Function Definitions | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-033 | 7.3 Function Definitions | Minimum function | planned adapted | Preserve min; add main and calls for lesser/equal/greater cases. | TEST-EX-J-033 |
| EX-J-034 | 8.1 Input/Output Routines | Line-copy loop | planned adapted | Add main; finite input including newline; output includes delimiter newline. Separate EOF-copy subset from EX-J-043. | TEST-EX-J-034 |
| EX-J-035 | 8.1 Input/Output Routines | Getstr/putstr line-copy fragment | excluded | Excluded getstr/putstr builtins; a supplied B implementation would require a separately labeled adaptation. | — |
| EX-J-036 | 8.1 Input/Output Routines | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-037 | 8.1 Input/Output Routines | Four-conversion printf call | planned adapted | Add main; exact line including newline. Same example repeated by EX-K-084. | TEST-EX-J-037 |
| EX-J-038 | 8.1 Input/Output Routines | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-039 | 8.1 Input/Output Routines | Formatted filesystem command | excluded | Excluded wr.unit/system/filesystem facilities; no command is run. | — |
| EX-J-040 | 8.1 Input/Output Routines | I/O error-mode call | excluded | Excluded ioerrors runtime; syntax can be covered by ordinary call parser tests without claiming runtime support. | — |
| EX-J-041 | 8.2 Useful Routines | Argument scanner calls | excluded | Excluded getarg builtin; no executable example promised. | — |
| EX-J-042 | 8.2 Useful Routines | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-043 | 9.1 (unnumbered) | Command-line-driven file copier | excluded | Excluded reread/getstr/getarg/openr/openw and MH-TSS command-line units. Keep unmodified program excluded; see EX-J-043A subset. | — |
| EX-J-044 | 9.2 (unnumbered) | Comma-separated signed integer conversion | planned adapted | Add main/vector and correct O/0, C/c, comment ends, j = -1 spacing and sign = 1. Test negatives, spaces, delimiters and syntax error; semantic repairs recorded E-J-CONVERT. | TEST-EX-J-044 |
| EX-J-045 | 9.3 | In-place lowercase function | planned adapted | Repair lchar commas, add writable input/main; mixed-case and nonletter assertions. E-J-LOWER. | TEST-EX-J-045 |
| EX-J-046 | 9.4 | Error-message table and unit-saving function | excluded | Excluded wr.unit redirection; broken printf delimiter recorded E-J-SNIDE. See separate EX-J-046A stdout-only adaptation; vector-of-strings syntax still covered. | — |
| EX-J-047 | 10.0 Compiling and executing programs in MH-TSS | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-048 | 10.0 Compiling and executing programs in MH-TSS | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-049 | 10.0 Compiling and executing programs in MH-TSS | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-050 | 10.0 Compiling and executing programs in MH-TSS | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-051 | 10.0 Compiling and executing programs in MH-TSS | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-052 | 10.0 Compiling and executing programs in MH-TSS | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-053 | 11.0 Advanced Topics | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-054 | 11.0 Advanced Topics | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-055 | 11.0 Advanced Topics | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-056 | 11.0 Advanced Topics | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-057 | 11.0 Advanced Topics | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-058 | 11.0 Advanced Topics | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-059 | 11.0 Advanced Topics | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-060 | 12.0 Nasties | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-J-061 | 12.0 Nasties | Truth-context AND example | planned adapted | Add main/declarations/label and test nonzero low-bit mismatch. D-TRUTH-SCOPE. | TEST-EX-J-061 |
| EX-J-062 | 12.0 Nasties | Explicit bitwise comparison boundary | planned adapted | Correct O to0; same harness as61, distinguish zero bit-pattern from logical truth. | TEST-EX-J-062 |

## K — johnson (87 displayed blocks)  

| Example ID | Source section | Description | Status | Dependencies / adaptations / oracle | Planned test ID |
|---|---|---|---|---|---|
| EX-K-001 | 2. General Layout of Programs | Three-function program skeleton | planned adapted | Replace placeholder statements with null bodies; parse program, exercise main; do not infer useful runtime behavior from placeholders. | TEST-EX-K-001 |
| EX-K-002 | 3. Compiling and Running B Programs | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-003 | 3. Compiling and Running B Programs | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-004 | 4.  A Working B Program; Variables | Sum of three scalars | planned adapted | Add the tutorial’s putnumb definition from §30 (not an extra builtin); expect6. | TEST-EX-K-004 |
| EX-K-005 | 5. Arithmetic; Octal Numbers | Remainder assignment | planned adapted | Add main, declarations, positive operands and semicolon. | TEST-EX-K-005 |
| EX-K-006 | 6. Characters; putchar; Newline | Packed greeting program | planned runnable | Complete program planned unchanged; expect greeting plus newline. | TEST-EX-K-006 |
| EX-K-007 | 6. Characters; putchar; Newline | Character uppercase arithmetic | planned adapted | Add scalar and main; assert ASCII offset result. | TEST-EX-K-007 |
| EX-K-008 | 7. External Variables | External-variable hello world | planned runnable | Complete program planned unchanged; exact hello-world bytes with final newline. | TEST-EX-K-008 |
| EX-K-009 | 8. Functions | Two-argument helper hello world | planned runnable | Complete program planned unchanged; exact hello-world bytes. | TEST-EX-K-009 |
| EX-K-010 | 8. Functions | Literal-argument helper call | planned adapted | Remove explanatory placeholder, add put2char definition/main and expected packed output. | TEST-EX-K-010 |
| EX-K-011 | 9. Input; getchar | One-character input/output program | planned runnable | Complete program planned unchanged; one known input byte; EOF handled separately by runtime tests. | TEST-EX-K-011 |
| EX-K-012 | 10. Relational Operators | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-013 | 11 if; goto; Labels; Comments | Goto-driven line copier | planned runnable | Complete program planned unchanged; finite input ending newline; assert full line copy. | TEST-EX-K-013 |
| EX-K-014 | 11 if; goto; Labels; Comments | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-015 | 12. Compound Statements | Compound interchange fragment | planned adapted | Add declared scalars/main; cover taken/not-taken branches. | TEST-EX-K-015 |
| EX-K-016 | 13. Function Nesting | Nested input/output with saved result | planned adapted | Wrap loop in main with c; input ending newline. | TEST-EX-K-016 |
| EX-K-017 | 13. Function Nesting | Nested input/output without saved result | planned adapted | Wrap label/conditional in main; input ending newline. | TEST-EX-K-017 |
| EX-K-018 | 14. While statement; Assignment within an Expression | While-driven line copier | planned adapted | Add main/c; delimiter newline intentionally not printed. | TEST-EX-K-018 |
| EX-K-019 | 14. While statement; Assignment within an Expression | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-020 | 14. While statement; Assignment within an Expression | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-021 | 14. While statement; Assignment within an Expression | Chained assignment/calls | planned adapted | Add functions, declarations and semicolon; order assertions are policy tests. | TEST-EX-K-021 |
| EX-K-022 | 14. While statement; Assignment within an Expression | Assignment-precedence counterexample | planned adapted | Add main/c and semicolon; assert0/1 rather than input byte. | TEST-EX-K-022 |
| EX-K-023 | 15. More on Whiles; Null Statement; exit | Blank-to-newline conversion program | planned runnable | Complete program planned unchanged; bounded input with terminating newline; test exit path and repeated spaces. | TEST-EX-K-023 |
| EX-K-024 | 15. More on Whiles; Null Statement; exit | Infinite-loop skeleton | planned adapted | Replace placeholder by null statement; expect E_STEP_LIMIT with small budget. | TEST-EX-K-024 |
| EX-K-025 | 16. Else Clause; Conditional expressions | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-026 | 16. Else Clause; Conditional expressions | If/else minimum fragment | planned adapted | Add declarations/main and both branch oracles. | TEST-EX-K-026 |
| EX-K-027 | 16. Else Clause; Conditional expressions | Else-if ladder skeleton | planned adapted | Replace placeholder conditions/bodies with explicit constants/effects, assert one branch. | TEST-EX-K-027 |
| EX-K-028 | 16. Else Clause; Conditional expressions | Conditional-expression minimum | planned adapted | Add declarations/main; compare both arms. | TEST-EX-K-028 |
| EX-K-029 | 17. Unary Operators | Newline character counter | planned adapted | Wrap in main and report k; terminating newline is not counted. | TEST-EX-K-029 |
| EX-K-030 | 17. Unary Operators | Postfix increment expression | planned adapted | Add initialized k, main and semicolon; assert old result/new cell. | TEST-EX-K-030 |
| EX-K-031 | 17. Unary Operators | Prefix increment assignment | planned adapted | Add initialized k/x, main and semicolon. | TEST-EX-K-031 |
| EX-K-032 | 17. Unary Operators | Postfix increment assignment | planned adapted | Add initialized k/x, main and semicolon. | TEST-EX-K-032 |
| EX-K-033 | 18. Bit Operators | Four-character packing loop | planned adapted | Correct o to0, declare c/i and main; finite four-byte input; E-K-ZERO. | TEST-EX-K-033 |
| EX-K-034 | 18. Bit Operators | Complement/mask expression | planned adapted | Add initialized x/y/main and semicolon. | TEST-EX-K-034 |
| EX-K-035 | 18. Bit Operators | Low-bit mask assignment | planned adapted | Add initialized x/main and semicolon. | TEST-EX-K-035 |
| EX-K-036 | 19. Assignment operators | Subtract assignment with spacing | planned adapted | Add initialized x/main and semicolon. | TEST-EX-K-036 |
| EX-K-037 | 19. Assignment operators | Simple assignment of negative value | planned adapted | Add initialized x/main and semicolon. | TEST-EX-K-037 |
| EX-K-038 | 19. Assignment operators | Repeated subtract-assignment example | planned adapted | Separate coverage row; reuse same fixture oracle as36 without claiming a second test exists. | TEST-EX-K-038 |
| EX-K-039 | 19. Assignment operators | Unspaced subtract assignment | planned adapted | Add initialized x/main and semicolon; lexer contrast with37. | TEST-EX-K-039 |
| EX-K-040 | 19. Assignment operators | Shift-then-or assignment | planned adapted | Add operands/main and semicolon; choose values separating it from41. | TEST-EX-K-040 |
| EX-K-041 | 19. Assignment operators | Shift-count expression compound assignment | planned adapted | Same operands as40; verify lower binding strength of assignment. | TEST-EX-K-041 |
| EX-K-042 | 19. Assignment operators | Compound-assignment packing loop | planned adapted | Add c/i/main; compare resulting packed word with33. | TEST-EX-K-042 |
| EX-K-043 | 20. Vectors | Auto-vector declaration | planned adapted | Wrap in function with following null statement; verify11 element words plus pointer cell. | TEST-EX-K-043 |
| EX-K-044 | 20. Vectors | Vector-summing loop | planned adapted | Correct o/0,V/v; add vector/extent/main; E-K-ZERO. | TEST-EX-K-044 |
| EX-K-045 | 20. Vectors | Sentinel vector search | planned adapted | Initialize vector; wrap fragment/main and assert index. | TEST-EX-K-045 |
| EX-K-046 | 21. External Vectors | Vector extrn declaration | planned adapted | Provide external definition/main and following statement. | TEST-EX-K-046 |
| EX-K-047 | 21. External Vectors | External vector definition | planned adapted | Add main/extrn and layout check. | TEST-EX-K-047 |
| EX-K-048 | 21. External Vectors | Initialized external vector | planned adapted | Add main/extrn, verify first five values and chosen zero tail. | TEST-EX-K-048 |
| EX-K-049 | 22. Addressing | Pointer-aliasing illustration | planned adapted | Replace placeholders with concrete assignments; add main and assert both pointers see new vector data. | TEST-EX-K-049 |
| EX-K-050 | 22. Addressing | Subscript/indirection identities | planned adapted | Convert the three prose equations into assertion fixtures with declared vector. | TEST-EX-K-050 |
| EX-K-051 | 23. Strings | String-literal illustration | planned adapted | Wrap as expression/argument and verify packed layout; not a whole program. | TEST-EX-K-051 |
| EX-K-052 | 23. Strings | String with implicit EOT | planned adapted | Add main and inspect six characters including sentinel. | TEST-EX-K-052 |
| EX-K-053 | 23. Strings | Escaped double-quote string | planned adapted | Add main/printf and expected quote bytes. | TEST-EX-K-053 |
| EX-K-054 | 23. Strings | String-valued static initializers | planned adapted | Repair closing delimiter of b; add main/extrn and string/vector checks; E-K-STRING. | TEST-EX-K-054 |
| EX-K-055 | 23. Strings | String-copy function | planned adapted | Preserve function body (sl is its consistent parameter spelling); add main and destination storage, test EOT copying. | TEST-EX-K-055 |
| EX-K-056 | 24. Return statement | Multi-statement B char function | planned adapted | Provide main; user definition overrides char builtin. Assert indices0..4 against independent expected slots. | TEST-EX-K-056 |
| EX-K-057 | 24. Return statement | Single-statement B char function | planned adapted | Same harness as56; tests noncompound function body. | TEST-EX-K-057 |
| EX-K-058 | 25. Other String Functions | B getstr function | planned adapted | Add i=0 explicitly, main and writable buffer; finite newline input. B implementation supplied by source, not a new builtin; E-K-GETSTR. | TEST-EX-K-058 |
| EX-K-059 | 25. Other String Functions | Getstr/putstr line-copy fragment | planned adapted | Add main and B getstr/putstr definitions; putstr is otherwise out of scope. Use adapted initialized getstr from58. | TEST-EX-K-059 |
| EX-K-060 | 26. Switch statement; break | Text-editor switch fragment | planned adapted | Add c/main and deterministic print/subs/delete/error stub functions, finite input; retain goto pr semantics and stacked cases. | TEST-EX-K-060 |
| EX-K-061 | 26. Switch statement; break | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-062 | 26. Switch statement; break | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-063 | 28. Lots More on IO | File input-unit call | excluded | Excluded openr/filesystem runtime. | — |
| EX-K-064 | 28. Lots More on IO | File output-unit call | excluded | Excluded openw/filesystem runtime. | — |
| EX-K-065 | 28. Lots More on IO | Prompt/flush/read fragment | excluded | Excluded putstr/flush/getstr I/O buffering; no unchanged runtime test promised. | — |
| EX-K-066 | 28. Lots More on IO | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-067 | 28. Lots More on IO | Command-line reread fragment | excluded | Excluded reread and historical command-line retrieval. | — |
| EX-K-068 | 29. System Call from TSS | System command invocation | excluded | Excluded system/external command execution. | — |
| EX-K-069 | 29. System Call from TSS | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-070 | 29. System Call from TSS | Formatted system-unit command | excluded | Excluded wr.unit/system execution; malformed delimiter also noted, no invocation promised. | — |
| EX-K-071 | 30. Recursion | Recursive decimal putnumb function | planned adapted | Preserve function; add main and test0/positive values; library function not assumed predefined. | TEST-EX-K-071 |
| EX-K-072 | 31. Argument Passing for Functions | By-value swap counterexample | planned adapted | Add main and unchanged-arguments oracle; program illustrates failure intentionally. | TEST-EX-K-072 |
| EX-K-073 | 31. Argument Passing for Functions | Address arguments to flip | planned adapted | Use pointer-swap harness; distinguish printed defective body from repaired swap (74). | TEST-EX-K-073 |
| EX-K-074 | 31. Argument Passing for Functions | Printed pointer-swap defect | planned adapted | Test printed body yields both original y values, then a separately labeled repair saving *x exchanges them. Add main. E-K-FLIP; not a scan-confirmed fix. | TEST-EX-K-074 |
| EX-K-075 | 32. Calling Fortran and GMAP Subroutines from B Programs | Foreign-function call template | excluded | Excluded callf/Fortran/GMAP interop. | — |
| EX-K-076 | 32. Calling Fortran and GMAP Subroutines from B Programs | Illegal address-of-constant foreign call | planned adapted | Compile-only negative fixture isolating &0 lvalue error; do not execute external callf. | TEST-EX-K-076 |
| EX-K-077 | 32. Calling Fortran and GMAP Subroutines from B Programs | Addressable time-call workaround | excluded | Excluded callf/itimez host dependency; ordinary pointer passing covered elsewhere. | — |
| EX-K-078 | 32. Calling Fortran and GMAP Subroutines from B Programs | Foreign floating-result counterexample | excluded | Excluded callf/sin and foreign result conventions. | — |
| EX-K-079 | 32. Calling Fortran and GMAP Subroutines from B Programs | Foreign explicit-output call | excluded | Excluded callf/sin2; ordinary address arguments covered elsewhere. | — |
| EX-K-080 | 32. Calling Fortran and GMAP Subroutines from B Programs | Fortran wrapper function | excluded | Excluded non-B Fortran code/interoperability. | — |
| EX-K-081 | Appendix A: B Compiler Diagnostics | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-082 | Appendix B:  Escape Sequences and Typography | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-083 | Appendix C: printf for Formatted IO | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-084 | Appendix C: printf for Formatted IO | Four-conversion printf call | planned adapted | Wrap in main; duplicate of J §8.1 example, exact output/newline. | TEST-EX-K-084 |
| EX-K-085 | Appendix C: printf for Formatted IO | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |
| EX-K-086 | Appendix C: printf for Formatted IO | Formatted filesystem command | excluded | Excluded wr.unit/system/filesystem side effects; no command is run. | — |
| EX-K-087 | Appendix D: Binding Strength of Operators | Syntax, reference, output or toolchain display | excluded (non-program) | Not an executable B example: grammar/metanotation, signature/template, escape/operator/diagnostic table, displayed output, or historical host/assembly command. Language rule is covered by requirement tests; toolchain/interoperability is excluded. | — |

## Explicit subset adaptations (additional to unchanged exclusions)  

| ID | Source / profile | Status | Adaptation and planned oracle | Planned test |
|---|---|---|---|---|
| EX-J-043A | J §9.1, johnson | planned adapted | Extract only the final standard-input/output EOF-copy loop into main; no file/command-line setup. Input abc -> output abc, sentinel suppressed. Does not test historical file copying. | TEST-EX-J-043A; testdata/johnson/manual-j-043a.b |
| EX-J-046A | J §9.4, johnson | planned adapted | Preserve message vector and repaired printf call; remove saving/setting/restoring wr.unit, add main calling errno0..5. Tests table/string formatting, not unit routing. | TEST-EX-J-046A; testdata/johnson/manual-j-046a.b |

## Inline illustrations and completeness boundary  

The PRE-block manifest above covers every displayed complete/partial program.  
Inline code not in PRE blocks is also accounted for by these grouped planned  
rule tests; snippets containing metavariables are not standalone program  
sources:  

| Source spans | Inline illustration families | Planned rule tests |
|---|---|---|
| T §3–4.2 | lvalue/rvalue identities, alternate subscript order, nested/expression callees, unary and postfix results | EXPR-LVALUE PARSE-PRECEDENCE ADDRESS-IDENTITY EVAL-DESTINATION |
| T §4.3–4.11 | arithmetic, shifts, chained conditional/assignments and compound operators | ARITH-DIV ARITH-SHIFT EXPR-ASSIGN PARSE-PRECEDENCE |
| T §5–7 | statement/declaration/definition templates and storage-class references | PARSE-GRAMMAR SCOPE-ORDER DATA-EXTERNAL DATA-VECTOR-T |
| T §8, §13 | library call signatures, argv, ambiguous operator runs and missing opcodes | RUNTIME-ARITY RESOLVE-EXCLUDED LEX-GREEDY EXPR-ASSIGN; OS libraries/argv excluded |
| J §3–4.12 | lvalues/addresses, call examples (including function vector), increments, arithmetic, shifts, conditionals and assignments | EXPR-LVALUE ADDRESS-DECODE PARSE-PRECEDENCE ARITH-DIV ARITH-SHIFT EXPR-ASSIGN |
| J §5–7 | statement/storage-class/definition forms and call-by-value | PARSE-GRAMMAR SCOPE-ORDER FRAME-ARGS DATA-EXTERNAL |
| J §8.1–8.2 | char/lchar examples, packed output, EOF, allocation sizes | CHAR-ACCESS LCHAR-RETURN PUTCHAR-J IO-EOF HEAP-SIZE; charb/BCD/concat/getarg/unit facilities excluded |
| J §11–12 | native calling sequence, colliding names, ambiguous operators, contextual AND | native GMAP excluded; RESOLVE-COLLISION-WARN LEX-GREEDY TRUTH-ROOT |
| K §4–10 | name limits, arithmetic/octal, character output, argument/call variants, comparisons | LEX-NAME-J LEX-OCTAL CHAR-PACK RUNTIME-ARITY WORD-COMPARE |
| K §11–19 | labels/conditions, compound bodies, nested calls, assignment precedence, increment results, masks/shift assignments | PARSE-GRAMMAR GOTO-COMPOUND PARSE-PRECEDENCE EVAL-ORDER EXPR-ASSIGN |
| K §20–26 | vector aliasing, nested subscripts, string constants, char/lchar, return, switch cases | DATA-VECTOR-J DATA-FORWARD STRING-LAYOUT STRING-MUTABLE CHAR-ACCESS RETURN-FORMS SWITCH-DISPATCH |
| K §28–32 | file/unit/system/foreign-call conventions, pointer arguments, recursion | host/foreign facilities excluded; FRAME-ARGS RESOLVE-FIRST-USE-J EXPR-LVALUE; complete functions inventoried above |
| K appendices | diagnostics, escapes, printf, precedence and omitted index | DIAG-CODES LEX-ESCAPES PRINTF-CONVERSIONS PARSE-PRECEDENCE; no omitted-index tests claimed |

Examples with host dependencies are not silently called runnable. A B  
definition of an excluded library name may be supplied in an explicitly  
adapted example, as for getstr/putstr/putnumb; that does not expand the  
builtin subset. Error repairs remain distinct from deterministic VM policy;  
original-paper confirmation is claimed only where the actual scan was  
inspected.  

## Progress  

Batch 3 checked all 92 planned entries in 96 parser cases. The check extracts  
the inventoried HTML blocks and passes them to `b ast` in the appropriate  
profile. The runnable blocks are passed through as retrieved. The  
[example check](../docs/check_batch3_examples.py) records the source repairs  
and syntax harnesses for the adapted blocks. It writes temporary B inputs and  
removes them after the check.  

- EX-J-005 and EX-K-076 account for four positioned `E_LVALUE` cases.  
- EX-J-027 checks that the printed semicolon form parses as an expression  
  statement and the colon repair parses as a label.  
- EX-T-021 and EX-J-028 wrap the startup sketches as ordinary statements for  
  this syntax check. Their future runtime assertions still target host entry  
  and termination.  
- EX-K-074 checks both the printed body and the pointer-swap repair. Their  
  behavioral difference awaits execution.  

Batch 7 still owns the executable fixtures and their output oracles. In  
particular, EX-T-026 parsed with its original `n` value of 2000, and its  
execution test still needs the raised budget and independent digit oracle.  
