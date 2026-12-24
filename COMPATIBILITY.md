# Compatibility and decision register — batch 1  

**Status: approved by Jan on 2026-12-24.** Created 2026-12-24 against spec v3,  
batch-1 revision. Implementation and test status are recorded in  
[the requirement and test mapping](docs/requirements.md). Jan’s chat reply  
“approved” accepts all 53 records below, including entries confirming  
documented rules.  

Source keys:  
[T: Thompson](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/kbman.html),  
[J: Johnson](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/bref.html),  
[K: Kernighan tutorial](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/btut.html).  
T and J are normative for their own profiles; K supplies examples and  
supporting evidence only. Section references below use these keys. Retrieval  
details and scan limitations are in  
[source provenance](docs/sources/README.md).  

## Approved baseline  

The material corrections to the prior spec are: Johnson `lchar` returns full  
`c`; Johnson `printf` has at most ten data arguments; all remaining  
verification markers now point to records; internal labels receive real static  
lvalue cells; constant-only positions retain string constants with  
deterministic literal-first layout. The remaining uncertain history is  
represented by explicit policies, especially Thompson self-recursion/putchar,  
Johnson name length/octal, and nested truth/short-circuit rules. Approval  
accepts these policies, not a claim that uncertain history has become proven.  

Approval date: **2026-12-24**. Evidence: Jan’s explicit chat reply “approved”.  
The approved Batch 1 decisions remain the baseline.  

## D-AUTHORITY — both  

**Evidence status:** chosen behavior.  

**Evidence:** Project scope; spec 0–0.2.  

**Approved behavior:** Manual > approved records > implementation defaults.  
Implement documented operators and external-address initializers despite  
Thompson’s listed interpreter/loader omissions. This package was accepted by  
Jan on 2026-12-24; later corrections follow the recorded evidence/conflict  
process.  

**Rationale / limits:** Targets a documented language, not an emulator of  
toolchain defects. Conflicting new evidence reopens the affected decision.  

**Requirements:** R-EVIDENCE R-SOURCES R-DOCS. **Planned tests:**  
DOC-AUTHORITY DOC-TRACE. All planned; none run.  

## D-WORD — both  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T/J §3, §4.3–4.9/4.10. Fixed word widths documented; overflow  
representation not fully specified.  

**Approved behavior:** Use signed, normalized two’s-complement 16/36-bit  
words, low-W-bit arithmetic, signed comparisons and unsigned zero-fill shifts.  
Compute large 36-bit products without losing the low 36 bits.  

**Rationale / limits:** Width and zero-fill are conformance facts; wraparound  
and the portable representation are chosen policies.  

**Requirements:** R-PROFILE R-ARITH. **Planned tests:** WORD-WIDTH WORD-WRAP  
WORD-PRODUCT WORD-COMPARE. All planned; none run.  

## D-DIVISION — both  

**Evidence status:** chosen behavior.  

**Evidence:** T/J §4.3: nonpositive rounding/remainder partly undefined.  

**Approved behavior:** Division truncates toward zero; remainder satisfies  
a=q*b+r. Zero divisor: E_DIV_ZERO. min/-1 returns min, remainder zero.  

**Rationale / limits:** Deterministic extension of the documented  
positive/exact cases.  

**Requirements:** R-ARITH. **Planned tests:** ARITH-DIV ARITH-DIV-ZERO  
ARITH-MIN. All planned; none run.  

## D-SHIFT — both  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T §4.5; J §4.5. Counts greater than W or negative undefined.  

**Approved behavior:** Allow 0..W; a shift by W is zero. Reject negative or >W  
with E_SHIFT_COUNT, using the normalized signed count.  

**Rationale / limits:** Zero-fill and valid range are documented; error  
handling is chosen.  

**Requirements:** R-ARITH. **Planned tests:** ARITH-SHIFT. All planned; none  
run.  

## D-LITERAL — both  

**Evidence status:** chosen behavior.  

**Evidence:** T/J §4.1: maximum storable word, signed-vs-unsigned bound  
unspecified.  

**Approved behavior:** Accept integers 0..2^W-1, normalize to signed words;  
E_LITERAL_RANGE otherwise. Unary minus is separate syntax. Accumulate without  
host overflow.  

**Rationale / limits:** Accepts every word pattern without allowing silent  
overflow.  

**Requirements:** R-LEX R-ARITH. **Planned tests:** LEX-RANGE.  

## D-CHAR-WIDTH — both  

**Evidence status:** inferred; documented.  

**Evidence:** T §3, canonical constant grammar, §4.1 and §9.2; J §8.2 lchar.  

**Approved behavior:** Thompson uses two 8-bit slots; Johnson uses four 9-bit  
slots. ASCII character codes, EOT=4.  

**Rationale / limits:** T’s 8-bit packing is inferred from 16-bit words and  
two-character constants, not explicitly stated as an 8-bit field rule. J’s  
nine bits are explicit.  

**Requirements:** R-PROFILE R-CHAR. **Planned tests:** CHAR-WIDTH CHAR-PACK.  

## D-CHAR-LAYOUT — both  

**Evidence status:** documented; inferred; chosen behavior.  

**Evidence:** T/J §4.1; J §8.1 putchar and §8.2 char; K §23–24 supporting.  

**Approved behavior:** Constants are right adjusted, first character in the  
higher occupied slot. Strings start at the highest slot, end with EOT,  
zero-fill unused slots, and get another word if EOT crosses a boundary. Each  
literal occurrence has distinct writable static storage.  

**Rationale / limits:** Right adjustment/EOT documented; slot order inferred  
from library examples; exact padding, literal uniqueness and writability are  
chosen where not explicit.  

**Requirements:** R-CHAR R-DATA. **Planned tests:** CHAR-PACK STRING-LAYOUT  
STRING-MUTABLE.  

## D-CHAR-ACCESS — both  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T §8; J §8.2.  

**Approved behavior:** char(s,i) returns the unsigned slot; lchar stores only  
low C bits. Require i>=0, checked target address, no EOT or object-boundary  
stopping rule. Johnson lchar returns the entire normalized c, not its masked  
character. Thompson lchar also returns c as a chosen fallback.  

**Rationale / limits:** Corrects spec v3’s masked return, which conflicts with  
J. Preserve full c even when its high bits are discarded from storage.  

**Requirements:** R-CHAR R-RUNTIME. **Planned tests:** CHAR-ACCESS  
LCHAR-RETURN. All planned; none run.  

## D-NAMES — thompson  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T canonical name grammar; character-set section.  

**Approved behavior:** First letter/underscore/backspace; subsequent positions  
also digits. At most eight ASCII characters. Reject longer names with  
E_NAME_LENGTH; never truncate.  

**Rationale / limits:** Eight-character grammar is explicit; error code and  
rejecting rather than truncating implement that grammar.  

**Requirements:** R-PROFILE R-LEX. **Planned tests:** LEX-NAME-T.  

## D-J-NAMES — johnson  

**Evidence status:** documented; chosen behavior.  

**Evidence:** J §2.2 has name characters but no internal length bound; K §4  
says one to eight. J §12.3 covers external loader limits.  

**Approved behavior:** Allow dot in addition to Thompson’s alphabet. Choose an  
eight-character internal/source-name limit, E_NAME_LENGTH above it, without  
truncation. Preserve case-sensitive full spelling.  

**Rationale / limits:** Length is a source-silent policy in the normative  
source, supported by the tutorial, not promoted to a Johnson fact.  

**Requirements:** R-PROFILE R-LEX. **Planned tests:** LEX-NAME-J.  

## D-EXTERNAL-NAMES — johnson  

**Evidence status:** chosen behavior; historical departure.  

**Evidence:** J §12.3.  

**Approved behavior:** Do not merge externals by case or six-character  
prefixes. Emit W_EXTERNAL_COLLISION for distinct defined/referenced externals  
colliding under ASCII-uppercase + first-six conversion, including builtin  
cells. Warn once per collision group at the later source name; list all  
members deterministically.  

**Rationale / limits:** The modern portable linker intentionally differs from  
the GCOS loader.  

**Requirements:** R-LEX R-RESOLVE. **Planned tests:** RESOLVE-COLLISION-WARN.  
Resolver tests passed.  

## D-OCTAL — both  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T §4.1 explicitly allows 8/9 in octal; J §4.1 is silent on  
invalid base-eight digits; K §5 explicitly excludes them.  

**Approved behavior:** Thompson accumulates value*8+digit even for 8/9:  
09=011=9. Johnson rejects any 8/9 in a leading-zero number with E_OCTAL_DIGIT.  

**Rationale / limits:** Johnson policy follows normal base-eight reading plus  
tutorial support; do not infer the Thompson exception across profiles.  

**Requirements:** R-LEX R-PROFILE. **Planned tests:** LEX-OCTAL.  

## D-KEYWORDS — both  

**Evidence status:** documented; inferred; unsupported.  

**Evidence:** T canonical statements; J §2.2 and §5–6; project scope for  
C-only syntax.  

**Approved behavior:** T reserves auto extrn case if else while switch goto  
return. J additionally reserves default break. All lowercase only. Library  
names and C-only names are ordinary identifiers when lexically valid. Reject  
unsupported C constructions, not those names in legal B positions.  

**Rationale / limits:** T has no default/break control semantics in its  
grammar. Thus default: may be a named T label and break; an ordinary name  
expression.  

**Requirements:** R-PROFILE R-LEX R-GRAMMAR. **Planned tests:** LEX-KEYWORDS  
PARSE-DIALECT PARSE-C-REJECT.  

## D-LEX-POLICY — both  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T character-set section and §13.1; J §2.2 and §12.1.  

**Approved behavior:** Non-nested /* */ comments; exact nine listed escapes  
only. Reject non-ASCII source, raw LF/CR in quoted literals, unknown escapes,  
empty/overlong char constants, unterminated quotes/comments and otherwise  
illegal source bytes. Outside literals whitespace is space, tab, LF, CR, FF,  
VT; CRLF counts once and tab stops are 8 columns. Backspace in a name advances  
one diagnostic column.  

**Rationale / limits:** ASCII/escapes documented; rejection, whitespace  
details and positions are portable lexer policies. Reserved ASCII controls  
other than whitespace/backspace are illegal outside literals.  

**Requirements:** R-LEX R-DIAGNOSTICS. **Planned tests:** LEX-ESCAPES  
LEX-MALFORMED LEX-POSITION LEX-ASCII.  

## D-ASSIGN-TOKENS — both  

**Evidence status:** documented; inferred correction; chosen behavior.  

**Evidence:** T canonical assign/binary grammar, §4.11, §13.3; J §4.12. Scan T  
PDF p14 (printed p12).  

**Approved behavior:** T: = =| =& === =!= =< =<= => =>= =<< =>> =+ =- =% =*  
=/. J adds =^. Longest valid token at each position, preserving whitespace:  
x=-1 is decrement-by-one assignment. Do not accept =|= as another operator.  

**Rationale / limits:** T’s =|= typo is present in the scan, not caused by  
HTML OCR; canonical grammar and §13.3 establish =!=. Greedy tokenization is  
chosen for historic lexer glitches; a+++++b becomes a ++ ++ + b then fails  
parser/lvalue validation.  

**Requirements:** R-PROFILE R-LEX R-EXPR. **Planned tests:** LEX-ASSIGN  
LEX-GREEDY EXPR-ASSIGN.  

## D-EXT-DEFS — both  

**Evidence status:** documented; unsupported.  

**Evidence:** T §7.1–7.3; J §7.1–7.3.  

**Approved behavior:** Scalar: name; or name ival;. T additionally permits  
multiple unbracketed ivals occupying consecutive cells from &name. J rejects  
that multi-ival form. Name ivals hold target-cell addresses, including forward  
references; constants include strings. External function cells initially hold  
callable code tokens.  

**Rationale / limits:** Implements documented initialization despite Thompson  
§13.4’s loader limitation.  

**Requirements:** R-DATA R-PROFILE. **Planned tests:** DATA-EXTERNAL  
DATA-FORWARD DATA-FUNCTION-CELL. All planned; none run.  

## D-VECTORS — both  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T §6.2, §7.2; J §6.2, §7.2.  

**Approved behavior:** T auto v n has n elements; J auto v[n] has n+1.  
External element count T=max(n,ivals); J=max(n+1,ivals), absent external n  
means zero. Pointer cell is extra and assignable. No auto scalar initializer.  
T zero-element vectors allowed; their base can be one-past, with no promise of  
an accessible element.  

**Rationale / limits:** Do not accidentally add object bounds checks. Missing  
external-vector data and other undefined storage are handled by D-ZERO.  

**Requirements:** R-DATA R-FRAME R-PROFILE. **Planned tests:** DATA-VECTOR-T  
DATA-VECTOR-J FRAME-VECTOR. All planned; none run.  

## D-CONSTANT-POSITIONS — both  

**Evidence status:** documented; inferred; chosen behavior.  

**Evidence:** T canonical constant/ival/statement grammar; T/J §4.1, §6.2,  
§7.1–7.2, §5.4.  

**Approved behavior:** A constant-only position accepts one numeric, character  
or string token, not unary minus, parentheses, a name (except name ivals), or  
an arbitrary expression. Allow strings wherever the grammar says constant;  
their value is their static word address. An extent must evaluate to a  
nonnegative signed word and fit memory, otherwise E_EXTENT/E_MEMORY. Empty  
brackets allowed only for external vectors, not autos.  

**Rationale / limits:** Avoids silently narrowing T’s explicit constant  
grammar. J shares constant forms; allowing its strings in extent/case  
positions is an inferred/generalizing policy, not an explicit example.  
D-STATIC makes string-address extents noncircular.  

**Requirements:** R-GRAMMAR R-DATA R-CONTROL. **Planned tests:**  
PARSE-CONSTANT-POSITIONS DATA-STRING-EXTENT. All planned; none run.  

## D-STATIC — both  

**Evidence status:** chosen behavior.  

**Evidence:** Source silent on portable layout; T/J §6–7 establish storage  
classes.  

**Approved behavior:** Allocate literal strings first in source occurrence  
order; then builtin cells (ASCII name order, omitting overridden names); then  
user externals in source definition order (cell followed immediately by vector  
data/multi-ivals); then per-function internal-label cells in  
function/first-label source order. Address 0 unused. Resolve forward ivals  
after addresses are known. Check total layout before allocating.  

**Rationale / limits:** String constants have addresses before evaluating all  
extents/cases, including strings in function bodies. These numeric layout  
choices are not historic-address compatibility.  

**Requirements:** R-DATA R-ADDRESS. **Planned tests:** DATA-STATIC-ORDER  
DATA-STRING-EXTENT. All planned; none run.  

## D-SELF — thompson  

**Evidence status:** inferred; chosen behavior.  

**Evidence:** T §6.3 conflicts with the omission of extrn printn in §9.1;  
original scan p23 (printed p21) confirms omission.  

**Approved behavior:** Treat the current function’s own name as a weak  
external binding in its body, except where a parameter or an explicit  
auto/extrn binding of that spelling applies. A later explicit extrn of the  
self name is permitted once; an auto declaration must precede any self-name  
use. Other functions still require extrn.  

**Rationale / limits:** Smallest exception that supports the manual’s  
recursive example; not proof of a generally implicit-external Thompson rule.  
Explicit self-label definitions conflict with the function binding.  

**Requirements:** R-RESOLVE R-SCOPE. **Planned tests:** RESOLVE-SELF-T  
RESOLVE-EXTRN-T. Resolver tests passed.  

## D-IMPLICIT — johnson  

**Evidence status:** documented; chosen behavior.  

**Evidence:** J §6.1 and §6.3.  

**Approved behavior:** On first unresolved name use, following non-comment  
token ( qualifies it as external; otherwise internal. Parentheses/comments do  
not change token adjacency: f(x) and f /*x*/ (x) qualify; (f)(x), (*f)(x),  
`v[0](x)` do not on first use. A prior auto/parameter binding remains local  
even when called.  

**Rationale / limits:** Token lookahead implements “immediately followed”  
consistently; all remaining uncompleted internals are errors.  

**Requirements:** R-RESOLVE R-SCOPE. **Planned tests:** RESOLVE-FIRST-USE-J.  
Resolver tests passed.  

## D-SCOPE — both  

**Evidence status:** documented; inferred; chosen behavior.  

**Evidence:** T §6, canonical statement grammar, diagnostics rd/un; J §6.  

**Approved behavior:** Parameters are visible throughout the function.  
Auto/extrn declarations apply from textual declaration to function end,  
including declarations nested in statements. No C block scope. Internal labels  
are function-wide and forward references allowed. Declarations do not  
reclassify earlier unresolved uses.  

**Rationale / limits:** J explicitly gives function-end visibility; T supports  
declaration-before-use and internal function locality. The combined precise  
traversal policy is an inference/choice.  

**Requirements:** R-SCOPE R-RESOLVE. **Planned tests:** SCOPE-ORDER  
SCOPE-NESTED SCOPE-FORWARD. Resolver tests passed. Frame and execution checks  
follow.  

## D-DUPLICATES — both  

**Evidence status:** chosen behavior.  

**Evidence:** T diagnostics rd; J diagnostics via K Appendix A; exact  
collision cases mostly silent.  

**Approved behavior:** Reject duplicate explicit declarations (including  
same-class), parameter/label/external definitions, and conflicting classes;  
E_REDECLARATION. One explicit extrn may confirm a Johnson implicit external or  
the weak T self binding; a second explicit extrn fails. Global data/functions  
share one namespace. Unresolved externals: E_UNDEFINED_EXTERNAL; unresolved  
internals: E_UNDEFINED_INTERNAL.  

**Rationale / limits:** Makes repeated declarations deterministic while  
preserving ordinary implicit-external confirmation. Never reclassify earlier  
internal use by a later extrn/auto.  

**Requirements:** R-SCOPE R-RESOLVE. **Planned tests:** SCOPE-COLLISIONS  
RESOLVE-UNDEFINED. Resolver tests passed.  

## D-LABEL-CELLS — both  

**Evidence status:** documented; inferred; chosen behavior.  

**Evidence:** T §4.1 names, §6.0/6.3; J §4.1, §6.0/6.3.  

**Approved behavior:** Each function’s label names have shared static internal  
cells initialized once per run to label tokens. Label names are lvalues;  
&label addresses the cell, reading label loads its current word, and  
assignment to it is allowed. A label definition does not reinitialize a cell  
when executed.  

**Rationale / limits:** Storage classes and name lvalues are documented; exact  
VM allocation and initialization timing are chosen. Cells shared across  
recursive activations; label tokens select current activation only.  

**Requirements:** R-ADDRESS R-DATA R-SCOPE. **Planned tests:** DATA-LABEL-CELL  
GOTO-LABEL-MUTATION. All planned; none run.  

## D-BUILTINS — both  

**Evidence status:** chosen behavior; unsupported.  

**Evidence:** Project runtime subset; T §7–8; J §7–8.  

**Approved behavior:** Predefine only included builtins as external cells,  
accessible via normal profile resolution. One user external definition  
overrides a same-named builtin. Use host startup/termination, independent of  
replaceable exit. main must exist and hold a callable function token; E_ENTRY  
otherwise. Builtins are not keywords.  

**Rationale / limits:** Allows B definitions of printf/char to replace  
portable implementations; excluded libraries are not silently supplied.  

**Requirements:** R-RESOLVE R-RUNTIME R-API. **Planned tests:**  
RESOLVE-BUILTIN ENTRY-POINT. Resolver tests passed. Runtime entry and  
overrides follow.  

## D-ADDRESS — both  

**Evidence status:** documented; chosen behavior; historical departure.  

**Evidence:** T §3 and §12 word lvalues; J §3 low-18-bit addresses and §11  
code/data layout.  

**Approved behavior:** Decode unsigned 16-bit data addresses for T, unsigned  
low 18 bits for J. Address 0 invalid. Capacity <=49152/262144 words including  
reserved word; accesses outside backing store are E_ADDRESS. &*p returns  
decoded checked address. No object/provenance checks.  

**Rationale / limits:** Retains J decoding but substitutes bounded VM memory  
for machine memory; high-bit &* identity is intentionally canonicalized.  

**Requirements:** R-ADDRESS. **Planned tests:** ADDRESS-DECODE ADDRESS-INVALID  
ADDRESS-IDENTITY. All planned; none run.  

## D-CODE-TOKENS — both  

**Evidence status:** chosen behavior; historical departure.  

**Evidence:** T §12; J §11.  

**Approved behavior:** Stable program-local registry: T unsigned  
token=3*2^14+i (i<2^14); J=3*2^34+i*2^18 (i<2^16). Normalize stored words.  
Distinguish functions/builtins/labels. Exhaustion: E_CODE_LIMIT. Wrong call:  
E_CALL_TARGET; invalid/foreign-function goto: E_GOTO_TARGET. No hidden  
provenance.  

**Rationale / limits:** Separates numeric code values from valid data space;  
native code bits and assembly interoperability are excluded.  

**Requirements:** R-ADDRESS R-VM. **Planned tests:** CODE-TOKENS CALL-TARGET  
GOTO-TARGET. All planned; none run.  

## D-GOTO-ACTIVATION — both  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T §5.5 prohibits transfers outside current function level; J  
§5.5 warns about cross-function/invocation disaster.  

**Approved behavior:** Goto may only select a label belonging to the current  
function, in its current activation; never restore an earlier frame. It  
changes instruction position only, with no auto reinitialization.  
Passing/storing a label token does not preserve an activation.  

**Rationale / limits:** Safe deterministic treatment of historic invalid  
transfers; ordinary goto across compound boundaries remains legal.  

**Requirements:** R-ADDRESS R-CONTROL. **Planned tests:** GOTO-RECURSION  
GOTO-COMPOUND. All planned; none run.  

## D-FRAME — both  

**Evidence status:** documented; chosen behavior; historical departure.  

**Evidence:** T §7.3, §9.3, §12; J §7.3, §11.  

**Approved behavior:** Arguments contiguous in increasing source order;  
reserve max(actual,formal) cells, preserve extras and zero missing arguments.  
Allocate arguments then all auto scalar/vector pointer cells in declaration  
order, then auto vector elements in declaration order. Frames grow down, heap  
grows up after static data; test collision first. Fixed backing store, stable  
addresses. VM metadata is host-side.  

**Rationale / limits:** Argument order/call-by-value and automatic lifetime  
documented; exact layout, stack direction and missing-argument zero-fill are  
VM policies. &a1+1 accesses argument 2, not host metadata.  

**Requirements:** R-FRAME R-DATA. **Planned tests:** FRAME-ARGS FRAME-LAYOUT  
FRAME-COLLISION. All planned; none run.  

## D-ZERO — both  

**Evidence status:** chosen behavior.  

**Evidence:** T/J §6–7: some uninitialized storage undefined; uninitialized  
external scalar zero is explicit in §7.1.  

**Approved behavior:** Zero all unspecified external-vector/multi-ival tails,  
autos, missing arguments, fresh heap allocations and unused literal slots.  
Allocate all autos and vector pointers at entry even if declarations bypassed.  
Reset everything each run; released stack/heap storage has no lifetime  
guarantees.  

**Rationale / limits:** Determinism rather than emulation of stale memory.  
Textual visibility remains separate from allocation timing.  

**Requirements:** R-FRAME R-DATA R-RUNTIME. **Planned tests:** DATA-ZERO  
FRAME-GOTO-INIT RUN-RESET. All planned; none run.  

## D-EVAL — both  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T §4.8/4.9 explicitly evaluates & and | left-to-right; T §4.1  
calls unspecified; J §4.0/4.1 general order undefined.  

**Approved behavior:** Otherwise choose callee first, arguments and binary  
operands left-to-right; ?: evaluates only selected arm. Destination address  
once, before RHS; compound assignment old value read once before RHS.  
Prefix/postfix address evaluated once and result rvalue. Parenthesized lvalues  
remain lvalues.  

**Rationale / limits:** Preserves explicit T order. Chosen single-evaluation  
destination semantics do not expand compound assignment into duplicated  
textual lvalues.  

**Requirements:** R-EVAL R-EXPR. **Planned tests:** EVAL-ORDER  
EVAL-DESTINATION EVAL-ALIAS EXPR-LVALUE. All planned; none run.  

## D-TRUTH-SCOPE — johnson  

**Evidence status:** documented; chosen behavior.  

**Evidence:** J §12.4 documents logical & in if/while/?: truth context; §4.2,  
§4.8–4.11 cover ordinary operators, not every nested contextual case.  

**Approved behavior:** Use spec §7.2’s full table: parentheses preserve TRUTH;  
& operands TRUTH; ! operand TRUTH; ?: condition and selected arm TRUTH. All  
other nodes evaluate in VALUE then booleanize (including |,^,comparison,assignment,call).  
In VALUE, ! operand VALUE and ?: only condition TRUTH.  

**Rationale / limits:** Root distinction documented; propagation through ! and  
selected ?: arms is explicitly a approved policy interpretation. | and ^ stay  
bitwise.  

**Requirements:** R-TRUTH. **Planned tests:** TRUTH-ROOT TRUTH-PROPAGATION  
TRUTH-BOUNDARIES. All planned; none run.  

## D-TRUTH-SHORT — johnson  

**Evidence status:** chosen behavior.  

**Evidence:** J §12.4 optimized conditional transfers suggests but does not  
explicitly promise short circuit order.  

**Approved behavior:** In TRUTH a&b evaluates a first and skips b if false. In  
VALUE both are evaluated bitwise. | and ^ always evaluate both VALUE operands.  

**Rationale / limits:** Makes optimized logical-AND interpretation concrete  
without claiming a historically guaranteed side-effect order.  

**Requirements:** R-TRUTH R-EVAL. **Planned tests:** TRUTH-SIDE-EFFECTS. All  
planned; none run.  

## D-TRUTH-T — thompson  

**Evidence status:** documented.  

**Evidence:** T §4.2, §4.8/4.9, §5.2/5.3.  

**Approved behavior:** All & and | are bitwise, both operands evaluated  
left-to-right, in every context. Conditions test nonzero. ! always evaluates  
its ordinary value operand.  

**Rationale / limits:** No transfer of the J nasties rule to T.  

**Requirements:** R-TRUTH. **Planned tests:** TRUTH-THOMPSON. All planned;  
none run.  

## D-GRAMMAR — both  

**Evidence status:** documented; inferred; chosen behavior.  

**Evidence:** T canonical syntax and §4–7; J §4–7.  

**Approved behavior:** Use CONFORMANCE’s reconciled grammar. auto/extrn wrap a  
following statement; standalone trailing declarations are rejected (use ; as a  
following null statement). Nearest unmatched if owns else. Calls/subscripts  
chain left-to-right; unary/postfix enforce lvalues and -!x++ binding. No comma  
operator. Conditional middle arm accepts a full expression; final arm is  
conditional unless parenthesized. Relational/equality ties associate left.  

**Parser detail:** Adjacent C operator spellings such as `&&`, `||` and `+=`  
are rejected at the grammar boundary. Whitespace or a comment separates B  
operators, so `x & &y` still parses as bitwise and with address-of on the  
right.  

**Rationale / limits:** Declaration wrapping explicit in T; adopted for J  
where declaration placement is not formally enumerated. Tutorial’s “all  
declarations before executable” restriction is not promoted over J’s broader  
function-scope rule.  

**Requirements:** R-GRAMMAR R-EXPR. **Planned tests:** PARSE-GRAMMAR  
PARSE-DECLARATION PARSE-PRECEDENCE. All planned; none run.  

## D-RETURN — both  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T §5.6; J §5.7.  

**Approved behavior:** Require return; or return(expression);. Reject return  
expression;. Bare return and fallthrough from any function-body statement  
return zero. Returning main ends normally.  

**Rationale / limits:** Parentheses documented for both. Zero default chosen  
because returned value is not specified; J documents implicit return at  
closing brace.  

**Requirements:** R-CONTROL R-GRAMMAR. **Planned tests:** RETURN-FORMS  
RETURN-ZERO. All planned; none run.  

## D-BREAK — johnson  

**Evidence status:** documented; inferred; chosen behavior.  

**Evidence:** J §5.3–5.6 explicitly describes compound bodies; example’s  
second break illustration appears inconsistent with brace/label placement.  

**Approved behavior:** Break targets nearest compound body directly controlled  
by while/switch; unrelated compounds ignored. while(x) break; has no new  
target, and is rejected if no outer qualifying compound exists. Do not  
silently use C loop targeting.  

**Rationale / limits:** Literal reading of repeated prose retained; record  
example inconsistency rather than treating it as proof of the C rule.  

**Requirements:** R-CONTROL R-PROFILE. **Planned tests:** BREAK-COMPOUND  
BREAK-BARE BREAK-NESTED. All planned; none run.  

## D-CASES — both  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T/J §5.4; J default documented.  

**Approved behavior:** Switch evaluates selector once, falls through, no-match  
skips body unless J default. Bind case/default to nearest switch across  
ordinary nested statements, excluding nested switches. Reject outside-switch  
cases, duplicate normalized values and multiple defaults with  
E_CASE/E_DEFAULT. T default named labels do not select defaults.  

**Rationale / limits:** Rejects ambiguous/invalid dispatch tables rather than  
choosing an undefined comparison order. String case constants compare their  
relocated numeric word addresses.  

**Requirements:** R-CONTROL R-GRAMMAR. **Planned tests:** SWITCH-DISPATCH  
SWITCH-NESTED SWITCH-INVALID. All planned; none run.  

## D-PUTCHAR-T — thompson  

**Evidence status:** inferred; chosen behavior.  

**Evidence:** T §8 says character output but not packing/suppression/result;  
§9.2 ends with a two-newline constant (scan p23).  

**Approved behavior:** Output both 8-bit slots high-to-low, skip NUL and EOT,  
and return original normalized argument. Packed output inferred from §9.2;  
suppression and return are source-silent choices.  

**Rationale / limits:** Allows multi-character constants while preventing zero  
padding and EOF from becoming unwanted bytes. Do not describe the complete  
contract as documented Thompson behavior.  

**Requirements:** R-RUNTIME R-CHAR. **Planned tests:** PUTCHAR-T  
PUTCHAR-SUPPRESS PUTCHAR-RETURN COPY-EOF. All planned; none run.  

## D-PUTCHAR-J — johnson  

**Evidence status:** documented.  

**Evidence:** J §8.1.  

**Approved behavior:** Output four 9-bit slots high-to-low; delete NUL/EOT;  
return original normalized argument.  

**Rationale / limits:** Directly documented, unlike T. Host handling of >255  
is D-HOST-IO.  

**Requirements:** R-RUNTIME R-CHAR. **Planned tests:** PUTCHAR-J  
PUTCHAR-SUPPRESS PUTCHAR-RETURN COPY-EOF. All planned; none run.  

## D-HOST-IO — both  

**Evidence status:** documented; chosen behavior; historical departure.  

**Evidence:** T §8 getchar; J §8.1. Host adaptation is project policy.  

**Approved behavior:** Native getchar reads raw bytes, EOF=4 repeatedly, no  
newline translation; actual byte4 indistinguishable from sentinel. Preserve  
bytes returned with a simultaneous reader error before surfacing pending  
error; non-EOF errors E_IO. Short writes/writer errors E_IO, retaining already  
accepted bytes. Output slots 0..255 map directly to bytes after NUL/EOT  
suppression; J 256..511 raises E_CHAR_ENCODING. No historical line buffering  
or unit selection.  

**Rationale / limits:** Portable byte I/O and honest partial output. Reader  
(n>0,EOF) bytes are delivered before EOF; repeated no-progress reads must  
consume work and remain cancellable.  

**Requirements:** R-CHAR R-RUNTIME R-API. **Planned tests:** IO-BYTES IO-EOF  
IO-ERROR IO-NINE-BIT. All planned; none run.  

## D-PRINTF — both  

**Evidence status:** documented; chosen behavior; historical departure.  

**Evidence:** T §8 and §9.3; J §8.1.  

**Approved behavior:** Implement d/o/c/s, no width/precision/modifiers. Signed  
decimal both; T negative octal is sign+magnitude, J full unsigned word. %c  
uses putchar; %s traverses until EOT then uses the output-character policy.  
Parse internally. Unknown %x is literal without consuming an argument,  
trailing % literal. %% emits one percent as an explicit extension, differing  
from literal historical fallback. Missing conversion args E_ARITY; unused  
supplied args ignored within arity cap. Return zero.  

**Rationale / limits:** Documented conversions/octal remain separate from  
formatting fallback policy; minimum signed word prints without signed-negation  
overflow.  

**Requirements:** R-RUNTIME. **Planned tests:** PRINTF-CONVERSIONS  
PRINTF-OCTAL PRINTF-FALLBACK PRINTF-MIN. All planned; none run.  

## D-ARITY — both  

**Evidence status:** documented; chosen behavior.  

**Evidence:** T §8 library signatures; J §8.1–8.2 printf allows 0..10 data  
arguments.  

**Approved behavior:** char2, lchar3, getchar0, putchar1, exit0; J  
getvec1/rlsevec2. E_ARITY for builtin violations. J printf accepts format plus  
0..10 data args; above ten E_ARITY. T printf accepts any finite count fitting  
execution budgets (chosen). User-function extra/missing follows D-FRAME. lchar  
returns c, printf and rlsevec zero; exit terminates VM, no os.Exit.  

**Rationale / limits:** Corrects any reading of the earlier spec that would  
ignore J’s documented ten-data-argument bound. T §9.3’s sample has nine named  
data parameters but §8 signature is open ended.  

**Requirements:** R-RUNTIME R-API. **Planned tests:** RUNTIME-ARITY  
RUNTIME-RESULTS EXIT-VM. All planned; none run.  

## D-HEAP — johnson  

**Evidence status:** documented; chosen behavior.  

**Evidence:** J second §8.2 (“Other Functions”).  

**Approved behavior:** getvec(n>=0) allocates n+1 zeroed contiguous words;  
E_MEMORY for negative size/capacity/overflow. First-fit over increasing  
addresses, split/coalesce free blocks; reclaim top free extent when possible.  
rlsevec exact live base and original n, else E_FREE including  
negative/wrong-size/nonheap/doublefree. Return zero. Metadata host-side, no  
live provenance on ordinary word accesses.  

**Rationale / limits:** Count is documented; allocation algorithm, zeroing and  
safe errors replace historical undefined behavior.  

**Requirements:** R-RUNTIME R-FRAME R-LIMITS. **Planned tests:** HEAP-SIZE  
HEAP-REUSE HEAP-FREE HEAP-COLLISION. All planned; none run.  

## D-EXCLUSIONS — both  

**Evidence status:** unsupported.  

**Evidence:** Explicit project scope, spec §0 and §9.2; not historical  
nonexistence.  

**Approved behavior:** Exclude OS/file units, system calls, argv/nargs,  
printn/putnumb as builtins, other string/BCD libraries and native  
assembly/Fortran linkage. B source definitions of such names remain possible;  
unresolved excluded symbols produce ordinary external errors. No  
historical-mode switch, C syntax, floating point or byte addressing.  

**Rationale / limits:** The runtime is a selected subset, not a historically  
complete library. Full lists appear below.  

**Requirements:** R-PROFILE R-RUNTIME R-DOCS. **Planned tests:**  
RESOLVE-EXCLUDED PARSE-C-REJECT. All planned; none run.  

## D-VM — both  

**Evidence status:** chosen behavior; historical departure.  

**Evidence:** T §12 reverse-Polish threaded code; J §11 native GMAP.  

**Approved behavior:** Portable stack VM, separate lvalue/rvalue compilation,  
explicit frames/data and callable-token dispatch. No emulation of machine  
instructions, assembler labels or historical interpreter bugs. No blanket  
panic recovery to convert implementation defects into B errors.  

**Rationale / limits:** Pedagogical Go implementation; J native compiler  
environment is deliberately replaced.  

**Requirements:** R-VM R-DOCS. **Planned tests:** VM-EXEC VM-LVALUE  
VM-NO-PANIC. All planned; none run.  

## D-LIMITS — both  

**Evidence status:** chosen behavior.  

**Evidence:** Project scope; spec §10.1.  

**Approved behavior:** Per run defaults: 50,000,000 work, 1024 user frames,  
1,048,576 output bytes, memory 49152/262144 words including zero. Positive  
overrides; address caps fixed. Exact boundary allowed, next unit fails. Charge  
dispatch and every hidden runtime loop iteration, scanned/packed/formatted  
character, byte attempt (EOF included), initialized/copied word, allocator  
block inspected. Initial backing-store zeroing charges capacity words; logical  
object initialization/reinitialization also charges its words, even if an  
optimization avoids a redundant host store. Compiler parser nesting 512.  
Validate before allocating.  

**Rationale / limits:** Portable termination/resource contracts, not  
historical limits. Reused/free words cannot evade initialization accounting. A  
low work budget can fail at startup; fixtures needing VM execution must budget  
initialization or reduce memory capacity. Charges for distinct events are  
additive.  

**Parser detail:** The statement and expression roots each count as one level.  
The ceiling applies to recursive descent and the expression trees built by  
iterative binary and postfix parsing.  

**Requirements:** R-LIMITS. **Planned tests:** LIMIT-WORK LIMIT-DEPTH  
LIMIT-OUTPUT LIMIT-MEMORY LIMIT-PARSER LIMIT-HIDDEN.  

## D-CANCEL — both  

**Evidence status:** chosen behavior.  

**Evidence:** Project scope; spec §1 and §10.1.  

**Approved behavior:** context checks every dispatch and <=1024 runtime  
iterations; compiler phases periodically and nesting bounded. E_CANCELLED.  
Native blocking I/O requires cancellable streams. Web worker  
termination/recreation cancels compilation and execution. Fresh counters/state  
every run.  

**Rationale / limits:** Work owned by core is bounded; do not promise to  
interrupt a blocked caller-supplied native stream.  

**Requirements:** R-LIMITS R-API R-WEB. **Planned tests:** CANCEL-COMPILE  
CANCEL-RUNTIME WEB-CANCEL RUN-RESET.  

## D-DIAGNOSTICS — both  

**Evidence status:** chosen behavior; historical departure.  

**Evidence:** T diagnostics; J §13; spec §10.2.  

**Approved behavior:** Stable codes/phases, filename and 1-based position when  
meaningful; neutral host position otherwise. Partial output retained; builtin  
failures use callsite. Runtime code precedence: cancellation at check point,  
then work charge, then operation validation/output-budget/writer checks.  
Compile phase first fatal error wins in deterministic source traversal; no  
promised recovery count.  

**Rationale / limits:** Replaces historic two-letter approximate diagnostics  
with useful portable records; resource contention tests avoid assuming a  
stronger global error priority.  

**Requirements:** R-DIAGNOSTICS R-LIMITS. **Planned tests:** DIAG-CODES  
DIAG-POSITION DIAG-PARTIAL.  

## D-CLI — both  

**Evidence status:** chosen behavior.  

**Evidence:** Project scope; spec §1.  

**Approved behavior:** tokens/ast/dis/run, --profile before filename, default  
T. run supports positive max-steps/memory/depth/output; reject unknown  
flags/profiles/missing files. Source file distinct from stdin runtime input.  
stdout requested representation/program output only; stderr diagnostics.  
Status0 normal/exit,1 compile/runtime/I/O,2 usage.  

**Rationale / limits:** Explicit user-facing contract before implementation.  

**Requirements:** R-CLI. **Planned tests:** CLI-PROFILE CLI-USAGE CLI-STREAMS  
CLI-EXIT.  

## D-API — both  

**Evidence status:** chosen behavior.  

**Evidence:** Project scope; spec §1.  

**Approved behavior:** Go1.22+, standard library; core Compile and Run  
separation, io.Reader/io.Writer and context, structured  
diagnostics/warnings/statistics. No process/browser API in core; js/wasm entry  
isolated for native builds. Exact exported Go types settled in batch2 with  
docs.  

**Rationale / limits:** Implementation naming can remain flexible without  
leaving behavior unspecified.  

**Requirements:** R-API R-VM. **Planned tests:** API-ISOLATION API-RESULT  
API-OPTIONS BUILD-NATIVE.  

## D-WEB — both  

**Evidence status:** chosen behavior.  

**Evidence:** Project scope; spec §1 and §3.5.  

**Approved behavior:** bRun(source,input,profile,options?) returns  
serializable result incl partial output. ASCII source; UTF-8 input bytes and  
UTF-8 output decode with replacement. Worker only; one run at time, clear  
stale results, report startup failures, recreate after Cancel. Standard-Go  
js/wasm and matching wasm_exec.js required; HTTP serve. TinyGo optional.  

**Rationale / limits:** Parity uses shared ASCII fixtures, with browser text  
encoding tested separately.  

**Requirements:** R-WEB R-CHAR. **Planned tests:** WEB-RUN WEB-UTF8 WEB-WORKER  
WEB-CANCEL WEB-PARITY BUILD-WASM. All planned; none run.  

## D-TESTS — both  

**Evidence status:** chosen behavior.  

**Evidence:** Project scope; spec §11.  

**Approved behavior:** Stable test IDs; exact bytes; .error.json phase/code  
plus optional position, .options.json limits, partial-output oracles and  
explicit compile-only metadata. Unit tests beside packages; B fixtures in  
profile dirs, browser tests web/. Separate conformance from policy checks;  
every example has planned status now and actual status only once a test  
exists.  

**Rationale / limits:** No executable tests exist at batch1. Later green tests  
do not alone prove historical completeness.  

**Requirements:** R-TESTS R-DOCS. **Planned tests:** DOC-TRACE FIXTURE-RUNNER  
EXAMPLE-COVERAGE. All planned; none run.  

## Original verification-marker ledger  

Every substantive `[VERIFY]` occurrence in the pre-batch v3 spec is covered  
below; repeated mentions share a V-ID. Generic instructions mentioning the  
marker are not unresolved questions. The synchronized spec uses decision IDs  
at the former question sites.  

| ID | Original location / question | Records | Proposed resolution |
|---|---|---|---|
| V01 | §2 character width | D-CHAR-WIDTH | T8 inferred; J9 documented |
| V02 | §2 Thompson name length/error | D-NAMES | 8 grammar; reject rather than truncate |
| V03 | §2 Johnson name length | D-J-NAMES D-EXTERNAL-NAMES | 8 chosen; loader departure explicit |
| V04 | §2 Johnson octal8/9 | D-OCTAL | reject chosen; normative source silent |
| V05 | §2 T string ivals | D-EXT-DEFS D-CONSTANT-POSITIONS | allowed by constant grammar |
| V06 | §2 J string ivals | D-EXT-DEFS D-CONSTANT-POSITIONS | allowed, §4.1/7.1 and tutorial examples |
| V07 | §2/8.1 J return parentheses | D-RETURN | required |
| V08 | §2 T assignment list | D-ASSIGN-TOKENS | 16; printed inequality typo recorded |
| V09 | §2 J assignment list | D-ASSIGN-TOKENS | 17 incl =^ |
| V10 | §2 J truth \| | D-TRUTH-SCOPE | ordinary bitwise; chosen contextual boundary |
| V11 | §2/9 T putchar | D-PUTCHAR-T | packed inferred; suppression/return chosen |
| V12 | §6/6.1/11.1 T self reference | D-SELF | weak self binding, not all externals |
| V13 | §6 J other undeclared uses | D-IMPLICIT | internal per J6.3 |
| V14 | §8.1 constant-only strings/signs/extents | D-CONSTANT-POSITIONS D-STATIC | single constant including strings; no minus/expression; external empty only |

## Excluded historical runtime facilities  

The exclusion is project scope, never a claim that the historical  
implementation lacked the facility. These names are not reserved; user B  
definitions can supply ordinary functions/data with the same spelling.  

- T §8: chdir, chmod, chown, close, creat, ctime, execl, execv, fork, fstat,  
  getuid, gtty, link, mkdir, open, printn (builtin only), read, seek, setuid,  
  stat, stty, time, unlink, wait, write, and predefined argv. printn may be  
  provided by the manual’s B function in tests.  
- J §8.1: rd.unit/wr.unit routing, openr, openw, getstr, putstr, system,  
  close, flush/reread, ioerrors, filesystem/catalog permissions, host commands  
  and buffering. §8.2 Useful Routines: charb, lcharb, ascbcd, bcdasc, concat,  
  getarg. §8.2 Other Functions: nargs. K additionally discusses putnumb and  
  callf/Fortran/GMAP interop; no such builtins are supplied.  
- Historical assembler/loader pipelines, exact machine-code tokens, PDP  
  register conventions, GCOS/UNIX system calls, diagnostic table capacities  
  and faulty interpreter operators are not emulated. Johnson code generation  
  is a VM replacement, not a GCOS native compiler.  
- No TinyGo guarantee, historical-mode flag or additional modern-C syntax.  
  Excluded examples remain visible in the inventory; replacing their I/O in an  
  adaptation does not count as running the historical example unchanged.  

## Source coverage and acceptance  

Every chosen policy in spec sections 0–12 is covered by the records above and  
the requirement subcases. The ledger records every verification question. Jan  
accepted the baseline decisions on 2026-12-24. The  
[requirement mapping](docs/requirements.md) records current verification  
results.  

## Approved stable diagnostic vocabulary (D-DIAGNOSTICS)  

These are API/fixture contracts, not historical two-letter codes. Additional  
specific codes may be added with traceability, but do not rename a listed code  
without updating spec, records and tests. A code can occur in more than one  
phase where indicated. Filename/line/column are populated only when a source  
site exists; startup/CLI errors use a neutral host location. Invalid character  
indices use E_ADDRESS; extents which are syntactically expressions fail  
E_SYNTAX before extent evaluation.  

| Phase | Codes | Meaning |
|---|---|---|
| lex | E_ASCII, E_INVALID_CHAR, E_NAME_LENGTH, E_OCTAL_DIGIT, E_LITERAL_RANGE | Illegal source character, malformed token/name or numeric bound |
| lex | E_ESCAPE, E_CHAR_CONSTANT, E_UNTERMINATED_STRING, E_UNTERMINATED_COMMENT, E_NEWLINE_IN_LITERAL | Quoted-literal/comment/escape failure; empty or overlong char constants use E_CHAR_CONSTANT |
| parse | E_SYNTAX, E_LVALUE, E_NESTING_LIMIT | Grammar, required lvalue or parser ceiling |
| resolve | E_REDECLARATION, E_UNDEFINED_INTERNAL, E_UNDEFINED_EXTERNAL, E_ENTRY | Name/class/definition/entry validation; runtime noncallable entry also E_ENTRY |
| compile | E_EXTENT, E_CASE, E_DEFAULT, E_BREAK, E_CODE_LIMIT | Invalid evaluated size, switch/case/default/break validity or code registry exhaustion |
| compile or runtime | E_MEMORY | Static layout, frame or heap allocation capacity/overflow; negative getvec size uses E_MEMORY |
| runtime | E_DIV_ZERO, E_SHIFT_COUNT, E_ADDRESS, E_CALL_TARGET, E_GOTO_TARGET | Invalid arithmetic/address/control use |
| runtime | E_CHAR_ENCODING, E_ARITY, E_FREE | Host character mapping, builtin argument count or heap release validation |
| runtime | E_STEP_LIMIT, E_DEPTH_LIMIT, E_OUTPUT_LIMIT | Next work unit/frame/output byte exceeds budget |
| active phase | E_CANCELLED | Context cancellation during compile or run; no source position invented |
| runtime or host | E_IO | Supplied stream failure or source-file/startup I/O failure; partial accepted output preserved |
| host | E_USAGE | Invalid CLI command/profile/flags/limits (status2); API options/profile validation uses a structured host diagnostic |
| resolve warning | W_EXTERNAL_COLLISION | Johnson historical-loader alias warning; does not merge bindings or fail execution |

Parser syntax checks precede later resolution/compile checks. Runtime checks  
are at the operation’s actual source site. When several failures could apply,  
cancellation at the checkpoint is tested first, then the required work charge,  
then operation-specific validation/budget/I/O; do not make a blanket global  
priority promise. Work charges for distinct  
dispatch/loop/character/byte/word/allocator events are additive. Initial  
capacity-word zeroing and logical object initialization are accounted  
separately, even if redundant host writes are optimized out.  
