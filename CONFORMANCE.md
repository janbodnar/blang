# Conformance and resolved grammar  

**Status: approved by Jan on 2026-12-24 and reviewed in Batch 9.** The  
matrix records the authority for each profile rule. The  
[requirement map](docs/requirements.md) records execution results and limits.  

Source keys:  
[T: Thompson](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/kbman.html),  
[J: Johnson](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/bref.html),  
[K: Kernighan tutorial](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/btut.html).  
T and J are normative for their own profiles; K supplies examples and  
supporting evidence only. Section references below use these keys. Retrieval  
details and scan limitations are in  
[source provenance](docs/sources/README.md).  

## Feature matrix (R-PROFILE)  

Every cell identifies its evidence. “Unsupported” describes syntax/semantics  
or project scope, not an automatic reserved-word spelling. Mixed cells  
explicitly distinguish documented facts from policies. Each C-row is a stable  
subcase of R-PROFILE; decisions are defined in  
[COMPATIBILITY.md](COMPATIBILITY.md), tests in  
[docs/requirements.md](docs/requirements.md).  

| ID | Feature | thompson | johnson | Records | Planned tests |
|---|---|---|---|---|---|
| C01 | Word width | 16 (documented, T §3) | 36 (documented, J §3) | D-WORD | WORD-WIDTH |
| C02 | Character slots / constant length | 2 (documented, T canonical grammar/§4.1) | 4 (documented, J §4.1) | D-CHAR-WIDTH | CHAR-WIDTH |
| C03 | Character field width | 8 (inferred from C01/C02; policy) | 9 (documented, J §8.2) | D-CHAR-WIDTH | CHAR-WIDTH CHAR-PACK |
| C04 | Name alphabet | letter/_/backspace, later digits (documented, T character-set/canonical grammar) | same plus dot (documented, J §2.2) | D-NAMES D-J-NAMES | LEX-NAME-T LEX-NAME-J |
| C05 | Name length | 8 (documented grammar); reject above8 (chosen error policy) | 8 (chosen; J source silent, K §4 supporting); no truncation; loader collision warning is a chosen departure from J §12.3 | D-NAMES D-J-NAMES D-EXTERNAL-NAMES | LEX-NAME-T LEX-NAME-J RESOLVE-COLLISION-WARN |
| C06 | Octal 8/9 | accepted, 09=011 (documented, T §4.1) | rejected (chosen; J silent, K §5 supporting) | D-OCTAL | LEX-OCTAL |
| C07 | Auto vector syntax | auto v 10; (documented, T §6.2) | auto v[10]; (documented, J §6.2) | D-VECTORS | DATA-VECTOR-T DATA-VECTOR-J |
| C08 | Auto vector extent | n elements (documented, T §6.2) | n+1 elements (documented, J §6.2) | D-VECTORS | FRAME-VECTOR |
| C09 | Auto scalar initializer | unsupported by T canonical/§6.2; following constant means vector size | unsupported by J §6.2 forms | D-VECTORS | PARSE-DIALECT |
| C10 | External vector forms | v[n] ivals; v[] ivals; unbracketed multi-ivals separate (documented, T §7.1/7.2) | bracketed vectors only; unbracketed multi-ivals unsupported by J §7.1/7.2 forms | D-EXT-DEFS D-VECTORS | DATA-EXTERNAL PARSE-DIALECT |
| C11 | External element count | max(n,ivals); absent n=0 (documented, T §7.2) | max(n+1,ivals); absent n=0 (documented, J §7.2) | D-VECTORS | DATA-VECTOR-T DATA-VECTOR-J |
| C12 | Initializer forms | constant incl string, or address of name (documented, T grammar/§7.1) | same (documented J §4.1/§7.1; K §23 examples supporting) | D-EXT-DEFS D-CONSTANT-POSITIONS | PARSE-CONSTANT-POSITIONS DATA-FORWARD |
| C13 | Switch syntax | switch expression statement (documented, T §5.4); parentheses accepted as expression | switch (expression) statement (documented, J §5.4) | D-GRAMMAR | PARSE-DIALECT SWITCH-DISPATCH |
| C14 | default selection | unsupported by T canonical statements; spelling chosen unreserved, ordinary label possible | supported (documented, J §5.4) | D-KEYWORDS D-CASES | LEX-KEYWORDS SWITCH-DISPATCH |
| C15 | break control | unsupported by T canonical statements; spelling chosen unreserved | compound-body exit (documented J §5.3–5.6); literal edge-case targeting is inferred/chosen | D-KEYWORDS D-BREAK | BREAK-COMPOUND BREAK-BARE BREAK-NESTED |
| C16 | Return forms | return; / return(expr); (documented, T §5.6) | same, parentheses required (documented, J §5.7) | D-RETURN | RETURN-FORMS |
| C17 | Computed goto | supported (documented, T §5.5) | supported (documented, J §5.5) | D-GOTO-ACTIVATION | GOTO-COMPOUND GOTO-RECURSION |
| C18 | Unary operators | - ! * & ++ -- (documented, T §4.2); ~ unsupported | same plus ~ (documented, J §4.2) | D-ASSIGN-TOKENS D-GRAMMAR | PARSE-DIALECT PARSE-PRECEDENCE |
| C19 | Binary XOR | unsupported by T canonical binary list | ^ between & and \| (documented, J §4.9) | D-ASSIGN-TOKENS | EXPR-ASSIGN PARSE-PRECEDENCE |
| C20 | Assignment tokens | 16 including simple = (documented T canonical grammar/§4.11/§13.3; printed typo corrected by inference) | 17, adding =^ (documented, J §4.12) | D-ASSIGN-TOKENS | LEX-ASSIGN EXPR-ASSIGN |
| C21 | & in truth context | always bitwise (documented, T §4.8) | logical & at truth root (documented J §12.4); nesting and short-circuit policies chosen | D-TRUTH-T D-TRUTH-SCOPE D-TRUTH-SHORT | TRUTH-THOMPSON TRUTH-ROOT TRUTH-PROPAGATION TRUTH-SIDE-EFFECTS |
| C22 | \| in truth context | bitwise (documented, T §4.9) | bitwise (documented J §4.10); chosen contextual boundary, no J §12.4 exception for \| | D-TRUTH-T D-TRUTH-SCOPE | TRUTH-BOUNDARIES |
| C23 | Undeclared first call | internal => undefined error unless label (documented T §6.3); weak self binding inferred exception from §9.1 | implicit external if next token is ( (documented J §6.1); other uses internal (documented §6.3) | D-SELF D-IMPLICIT | RESOLVE-SELF-T RESOLVE-EXTRN-T RESOLVE-FIRST-USE-J |
| C24 | Shifts | zero-fill (documented, T §4.5) | zero-fill (documented, J §4.5) | D-SHIFT | ARITH-SHIFT |
| C25 | putchar packing | two slots (inferred T §9.2); suppression and return chosen; T §8 terse description insufficient | four slots, delete NUL/EOT, return argument (documented J §8.1) | D-PUTCHAR-T D-PUTCHAR-J | PUTCHAR-T PUTCHAR-J PUTCHAR-SUPPRESS PUTCHAR-RETURN |
| C26 | Negative %o | minus + magnitude (documented by T §9.3 algorithm, with scan-restored syntax) | full unsigned36 bit word (documented J §8.1 example) | D-PRINTF | PRINTF-OCTAL PRINTF-MIN |
| C27 | EOF | EOT4 (documented T §8); repeated EOF host policy | EOT4 including repeated EOF (documented J §8.1); byte stream host policy | D-HOST-IO | IO-EOF COPY-EOF |
| C28 | lchar result | full c (chosen; T §8 result silent) | full c (documented J §8.2), stored slot low9 only | D-CHAR-ACCESS | LCHAR-RETURN |
| C29 | printf data-argument bound | unbounded within VM limits (chosen; T §8 open-ended signature, §9.3 sample nine formals) | 0..10 (documented J §8.1) | D-ARITY | RUNTIME-ARITY |
| C30 | Internal labels | static lvalue cells shared by invocations (documented T §6; VM layout chosen) | static lvalue cells (documented J §6; punctuation repaired by inference) | D-LABEL-CELLS | DATA-LABEL-CELL GOTO-LABEL-MUTATION |

## Exact lexical contracts  

Keywords T: `auto extrn case if else while switch goto return`. J adds  
`default break`. All lowercase; case-sensitive names; no builtin is a keyword.  
Johnson length8 and rejection of octal8/9 are policies, not facts extracted  
from an otherwise silent reference. Name alphabet includes literal ASCII  
backspace; J additionally allows dot. Character constants hold 1..2 / 1..4  
decoded characters; strings may be empty. Comment nesting is absent; the first  
closing delimiter ends the comment. The shared nine escapes are the ones in  
spec §4.1, with no backslash escapes.  

Assignment list T: `=`, `=|`, `=&`, `===`, `=!=`, `=<`, `=<=`, `=>`, `=>=`,  
`=<<`, `=>>`, `=+`, `=-`, `=%`, `=*`, `=/`. J also `=^`. Recognize the longest  
valid token, not C’s reversed compound assignments. `x=-1` is  
subtract-assignment; `x = -1` is simple assignment of a negated value. Maximal  
operator runs may contain multiple valid tokens; parser/lvalue validation  
rejects invalid resulting expressions. Thompson’s printed `=|=` is a source  
typo, not a 17th operator.  

## Reconciled grammar (R-GRAMMAR)  

Notation: quoted symbols are terminals; square brackets mean optional; braces  
mean repetition; `|` between productions means alternatives. Profile  
constraints following the grammar are mandatory. `integer`, `character`,  
`string` and `name` are lexer tokens, including range validation. No newline,  
implicit semicolon or comma operator.  

```ebnf
program      = { definition } ;
definition   = name "(" [ names ] ")" statement
             | name [ "[" [ constant ] "]" ] [ ivals ] ";" ;
names        = name { "," name } ;
ivals        = ival { "," ival } ;
ival         = constant | name ;
constant     = integer | character | string ;

statement    = "{" { statement } "}"
             | "auto" auto-items ";" statement
             | "extrn" names ";" statement
             | name ":" statement
             | "case" constant ":" statement
             | "default" ":" statement
             | "if" "(" expression ")" statement [ "else" statement ]
             | "while" "(" expression ")" statement
             | "switch" selector statement
             | "goto" expression ";"
             | "break" ";"
             | "return" [ "(" expression ")" ] ";"
             | [ expression ] ";" ;
auto-items   = auto-item { "," auto-item } ;
auto-item    = name [ constant ] ;             (* T *)
auto-item    = name [ "[" constant "]" ] ;     (* J *)
selector     = expression ;                   (* T *)
selector     = "(" expression ")" ;           (* J *)

expression   = assignment ;
assignment   = conditional [ assign-op assignment ] ;
conditional  = inclusive [ "?" expression ":" conditional ] ;
inclusive    = exclusive { "|" exclusive } ;
exclusive    = conjunction { "^" conjunction } ;  (* J *)
exclusive    = conjunction ;                     (* T *)
conjunction  = equality { "&" equality } ;
equality     = relation { ( "==" | "!=" ) relation } ;
relation     = shift { ( "<" | "<=" | ">" | ">=" ) shift } ;
shift        = additive { ( "<<" | ">>" ) additive } ;
additive     = product { ( "+" | "-" ) product } ;
product      = unary { ( "*" | "/" | "%" ) unary } ;
unary        = postfix
             | ( "-" | "!" | "*" | "&" | "++" | "--" | "~" ) unary ;
postfix      = primary { "[" expression "]" | "(" [ arguments ] ")" }
               [ "++" | "--" ] ;
primary      = name | constant | "(" expression ")" ;
arguments    = expression { "," expression } ;
assign-op    = "=" | "=|" | "=&" | "===" | "=!=" | "=<" | "=<="
             | "=>" | "=>=" | "=<<" | "=>>" | "=+" | "=-" | "=%"
             | "=*" | "=/" | "=^" ;
```

Profile and semantic constraints:  

1. T does not have `~`, `^`, `=^`, `default` selection or `break` control. In  
   T `default`/`break` tokenize as names, so valid ordinary label/name uses  
   remain possible. J accepts those operators/statements. T/J each use only  
   their own auto-item/selector productions.  
2. The broad definition production is constrained: J unbracketed objects have  
   at most one ival; T may have several. Empty brackets are only external. A  
   function may have any one statement as body, including a noncompound  
   return. No auto scalar initializer.  
3. Names, dereference results and subscripts are lvalues; parentheses preserve  
   that property. `&`, assignment and inc/dec check lvalue operands  
   separately. Calls, arithmetic, assignments and inc/dec results are rvalues.  
   This rejects chained postfix increments even if their tokens can be formed.  
   `-!x++` binds `-(!(x++))`.  
4. Repetition levels associate left; assignment and conditional associate  
   right. The conditional middle arm accepts an expression; its final arm is  
   conditional unless parentheses explicitly include an assignment. This is  
   the chosen precise precedence reading of the manuals, not an inferred  
   evaluation order. Relational/equality chaining associates left as a chosen  
   tie rule where the manuals do not spell it out. `else` binds nearest  
   unmatched `if`.  
5. Declarations wrap the following statement; a declaration at the end of a  
   compound must be followed by an explicit null statement to fit that  
   production. J adoption of this placement is a chosen grammar policy;  
   function-scope visibility does not imply C block scope. Do not copy the  
   tutorial’s stricter stylistic declaration placement as normative syntax.  
6. Case/default must belong to a switch; duplicate normalized  
   constants/defaults are compile errors. Case collection crosses nested  
   ordinary statements but excludes nested switches. Goto into/out of  
   compounds does not recreate autos. J break targeting follows D-BREAK’s  
   literal compound-body policy, including the bare-loop-body edge case.  
7. Unsupported C tokens and constructions have clear diagnostics. C-only words  
   remain legal ordinary names. Adjacent `&&`, `||` and C compound assignment  
   spellings are rejected, while separate B tokens such as `a & &b` follow the  
   grammar. Both profiles require parentheses in `return(expr);`.  

### Constant-only positions  

| Position | Numeric / character | String | Name | Unary minus / arithmetic expression | Empty extent |
|---|---|---|---|---|---|
| External scalar/vector ival | Yes, stored normalized value | Yes, string address | Yes, target cell address | No | Not applicable |
| External vector extent | Yes, nonnegative signed value | Yes, nonnegative static address | No | No | Yes: T zero elements before ivals; J one before ivals |
| Auto vector extent | Yes, nonnegative signed value | Yes, nonnegative static address | No | No | No |
| Case label | Yes, normalized value | Yes, static string address | No | No | Not applicable |

T’s canonical `constant` includes strings, so do not narrow it to numeric  
tokens. For J the same interpretation is an explicit inferred/policy choice  
(D-CONSTANT-POSITIONS). Literal-first static layout (D-STATIC) resolves string  
addresses before sizes and case tables. String occurrences are unique, so  
separately written equal strings need not compare equal. No constant-folding  
extension is implied. A negative signed bit pattern is a legal  
initializer/case but not a legal extent; use an unsigned word literal for such  
bit patterns rather than an extra signed-literal grammar.  

## Resolution and scope contract  

Resolve in textual order. Parameters bind at function start; auto/extrn apply  
from declaration through function end. Internal labels are function-wide. An  
earlier unresolved internal is not retroactively made auto/external. Duplicate  
explicit declarations/classes fail, with the narrow confirmation exceptions in  
D-DUPLICATES. T current-function weak external binding (D-SELF) is inferred  
from the recursive example, not global visibility of all functions. J  
first-use token lookahead is required, not an AST-call heuristic. Builtin  
names follow the same rules as other externals.  

| First unresolved J form | Result |
|---|---|
| `f(x)` | external |
| `f /*comment*/ (x)` | external |
| `(f)(x)` | internal unless previously declared; f is followed by `)` |
| `(*f)(x)` | internal unless previously declared |
| `v[0](x)` | v internal unless previously declared; followed by `[` |
| Earlier non-call `f;`, then `f(x)` | internal retained; unresolved unless label |
| Previously declared auto/parameter `f`, then `f(x)` | local binding retained; runtime callable-token check |

Label cells are static lvalues shared across calls. Assignment can change a  
label cell; reading it yields its current token/word. A label token belongs to  
a function location, and goto uses only that function’s current activation  
(D-LABEL-CELLS/D-GOTO-ACTIVATION).  

## Johnson VALUE / TRUTH contract  

J §12.4 directly establishes logical `&` at a truth root and the comparison  
boundary. The remainder is the concrete approved interpretation, D-TRUTH-SCOPE  
and D-TRUTH-SHORT. T uses ordinary VALUE evaluation then nonzero testing  
throughout.  

| Node entered in J TRUTH | Operand context | Result / order |
|---|---|---|
| Parentheses | TRUTH | Preserve enclosed truth result |
| `a & b` | TRUTH for both | a first; skip b if false; boolean result |
| `!a` | TRUTH | Negate truth result |
| `a ? b : c` | TRUTH condition and selected arm | Only selected arm evaluated |
| Everything else, including `\|`, `^`, comparison, assignment, call | Whole node evaluated as VALUE | Test word !=0; do not propagate TRUTH into children |

In VALUE, `&` is bitwise, `!` tests its VALUE operand, and `?:` enters TRUTH  
only for its condition, VALUE for selected arm. Oracles: J condition `1&2`  
true; `(1&2)!=0` false; `!(1&2)` as a VALUE equals1, but as a TRUTH root is  
false under the approved propagation; assignment `x=(1&2)` stores0 and is  
false. `|`/`^` evaluate both operands and stop TRUTH propagation.  

## Runtime subset and results  

| Function | T | J | Evidence / policy |
|---|---|---|---|
| char(s,i) | unsigned8-bit slot | unsigned9-bit slot | T §8 / J §8.2; bounds/negative-index errors chosen |
| lchar(s,i,c) | store low8, return full c | store low9, return full c | T return chosen; J return explicitly documented |
| getchar() | next byte, EOF4 | next byte, EOF4 | historical EOF documented, byte-host adapter chosen |
| putchar(c) | two slots; suppress0/4; return c | four slots; suppress0/4; return c | T packing inferred and suppression/result chosen; J documented |
| printf(fmt,...) | any budgeted count; return0 | at most10 data args; return0 | bound J §8.1; result/fallback policies chosen |
| exit() | VM termination | VM termination | language termination documented; host mechanism chosen |
| getvec(n) | excluded | n+1 zeroed words | J count documented, allocator/zero policy chosen |
| rlsevec(v,n) | excluded | exact live allocation, return0 | J function documented, checks/result chosen |

Formatting details, host bytes, safe failures, limits, frame layout,  
CLI/API/web and source/toolchain departures are individually recorded in  
COMPATIBILITY; they are part of the accepted baseline even though not repeated  
as historical feature-matrix facts.  

## Approval record  

All original verification questions have approved answers; every  
implementation default is assigned to a decision record. Historical  
uncertainty remains explicitly labeled. Approval date: **2026-12-24**. Jan  
explicitly replied “approved” in chat before compiler implementation began.  
Evidence labels retain the distinction between historical interpretations and  
approved implementation policy.  
