# Batch 1 review — approved  

Prepared 2026-12-24. **Jan approved this package on 2026-12-24 by replying  
“approved” in chat.** At approval, Batch 1 had created the review documents.  
See the [batch plan](batches.md) for current implementation progress.  

## Review documents  

- [CONFORMANCE.md](CONFORMANCE.md): 30 feature rows with per-profile evidence,  
  exact tokens, expanded grammar, constant-position matrix, resolution and  
  truth-context contracts.  
- [COMPATIBILITY.md](COMPATIBILITY.md): 53 stable decisions, all 14 original  
  verification topics, historical departures, excluded libraries and  
  diagnostic vocabulary.  
- [Source provenance](docs/sources/README.md): all three manuals, six  
  source-body hashes, retrieval dates, scan/rendition distinctions and  
  separate errata.  
- [Example inventory](testdata/examples.md): all 185 displayed blocks,  
  including every complete/partial program; inline illustration families, host  
  exclusions and planned adaptations.  
- [Requirement/test mapping](docs/requirements.md): all 25 requirements, 138  
  planned rule-test groups, plus individual example-test plans. Nothing is  
  mislabeled as a passing language test.  
- [Synchronized specification](blang-spec.md) and [batch plan](batches.md):  
  spec v3 batch-1 revision; batch 1 Finished is Yes following acceptance.  

## Material findings and approved choices  

| Topic | Approved resolution | Evidence / confidence |
|---|---|---|
| Johnson lchar result | Return entire c, store only low9 bits; adopt full-c return in Thompson too | J explicitly documented; T fallback chosen (D-CHAR-ACCESS). Corrects earlier masked-result spec |
| Johnson printf count | Format plus at most10 data arguments | J explicitly documented (D-ARITY). Corrects an unlimited-variadic reading of the spec |
| Thompson recursive self name | Weak external binding for the current function only, with explicit-local exceptions | Inferred reconciliation of prose vs scan-confirmed printn example (D-SELF) |
| Thompson putchar | Two high-first8-bit slots; suppress NUL/EOT and return original word | Packing inferred; suppression/result chosen, unlike J’s explicit contract (D-PUTCHAR-T) |
| Johnson name length / octal8–9 | Source names at most8 chars; reject invalid octal digits; full case-sensitive names plus historic-loader collision warning | Normative source silent on internal length/invalid digits; tutorial supports chosen limits (D-J-NAMES/D-OCTAL/D-EXTERNAL-NAMES) |
| Johnson nested truth / short circuit | Preserve approved VALUE/TRUTH table, propagate through !/selected conditional arm, short circuit TRUTH & only | Root distinction documented; nesting/order chosen (D-TRUTH-SCOPE/D-TRUTH-SHORT) |
| Johnson break | Literal nearest compound-body target controlled by while/switch; bare-body edge case does not acquire a C loop target | Repeated prose supports literal interpretation; printed example inconsistency recorded (D-BREAK) |
| Constant positions | Single numeric/char/string token, no extra signed-expression syntax; strings retain address values even in extent/case positions | Preserves T’s broad constant grammar; J generalized interpretation explicit (D-CONSTANT-POSITIONS) |
| Static layout / label lvalues | Strings allocated first, then builtin/user/label cells; labels have shared static assignable cells | Portable addresses/layout chosen; internal storage/name-lvalue rules supported by manuals (D-STATIC/D-LABEL-CELLS) |
| Runtime safety / budgets | Deterministic errors, zero initialization, bounded VM; count backing-store and logical object initialization work | Implementation policy, not hardware fidelity (D-LIMITS). Small work limits can fail before the first instruction |

Other earlier implementation defaults are retained and explicitly registered:  
arithmetic boundaries, code tokens and decoded pointers, frame layout/missing  
arguments, host bytes/UTF-8, formatting fallbacks (including the deliberate %%  
extension), heap checks, CLI/API/web and test contracts. The complete decision  
register, rather than only this summary, is the accepted approval scope.  

Thompson’s original scan confirmed its assignment-list typo, the omitted  
recursive self declaration, and HTML omissions in printf. Johnson/Kernighan  
linked PDFs are OCR/typeset renditions, so their suspected errors are not  
claimed as original-scan confirmations. Adaptations are explicitly planned,  
not silently applied to history.  

## Verification  

Ran the delivered checker against the complete package, with the six  
downloaded source bodies available for hash verification:  

```sh
python3 outputs/batch1/docs/check_batch1.py --source-dir work/batch1
```

Observed: PASS for all eight Markdown documents (tables, fences and local  
links), all25 requirements,53 decisions,30 feature rows,14 verification  
topics,138 planned rule-test groups, the complete185-block example manifest  
and all six SHA-256 digests. That pre-approval run recorded approval pending  
and all nine Finished cells No; no Go code or executable-test completion is  
claimed. Final installed-file equality is checked separately after saving the  
project copies.  

From the project directory, the portable structural/traceability check is:  

```sh
python3 docs/check_batch1.py
```

Without `--source-dir`, the checker validates provenance metadata but  
explicitly skips rechecking the unavailable source bodies. To recheck hashes,  
provide the directory holding the six exact retrieved responses;  
website-injected scripts can change between retrievals. The checker was rerun  
successfully after Batch 1 approval, when Batch 1 was marked finished and  
batches 2–9 were open. It now checks that finished batches form a contiguous  
sequence.  

No `go test` or build was run: compiler implementation is outside batch 1.  
Source retrieval initially encountered a sandbox DNS failure, then HTTP403  
without a browser user agent; retrieval with a browser user agent succeeded  
for all six objects. `pdftotext -layout` succeeded. The bundled PDF renderer  
failed its GLIBC requirement; system `/usr/bin/pdftoppm` successfully rendered  
the inspected pages. These research-tool failures did not leave a required  
source inaccessible.  

## Acceptance record  

The batch plan’s batch1 **Done when** explicitly requires: “Jan has read and  
accepted the decisions.” Jan fulfilled this gate with the chat reply  
“approved”. **Approval date: 2026-12-24.** All 53 decisions and the  
synchronized conformance/grammar baseline are accepted. Batch 1 was marked  
finished upon approval.  

The date and status are synchronized in the conformance/decision records,  
specification, requirement map and batch plan. These accepted artifacts are  
the input to batch 2. Acceptance closes batch 1; starting another batch  
follows Jan’s instruction.  
