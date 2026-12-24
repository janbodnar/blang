# Source provenance — batch 1  

Retrieved 2026-12-24 UTC. Checksums describe the exact downloaded HTTP  
response bodies, including any site-injected scripts; a later retrieval can  
differ without a change to the manual. The machine-readable manifest is  
[retrieval.json](retrieval.json).  

No source snapshots, scans or large extracts are redistributed in this  
package: the pages carry Lucent copyright notices and no redistribution grant  
was established. Temporary research copies were used to read all three  
documents and compute the hashes. Only provenance and our own analysis are  
deliverables.  

| Key | Title / author | Authority / date |
|---|---|---|
| T | Users’ Reference to B — Ken Thompson | Normative Thompson; original memorandum January 7, 1972; DMR HTML rendition July 1997 |
| J | Users’ Reference to B on MH-TSS — S. C. Johnson | Normative Johnson; part of CSTR #8, January 1973, per DMR’s [introduction](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/bintro.html); individual writing date not established |
| K | A Tutorial Introduction to the Language B — B. W. Kernighan | Examples/background; same report; never overrides J |

All numbered sections, appendices, displayed code and inline descriptions in  
T/J/K were read. “Section 8.2” is duplicated in J; distinguish “Useful  
Routines” from “Other Functions.” Original section numbering errors are  
preserved in locators rather than silently renumbering history.  

## Retrieved objects  

| Object | URL | Retrieved UTC | Bytes | SHA-256 |
|---|---|---|---|---|
| kbman | [source](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/kbman.html) | 2026-12-24T18:04:11.053215+00:00 | 44208 | `9e3b5d202aa6f9cde8c5be95240bad56ec887e0f3f2dd157c21d3ffd05e90c78` |
| bref | [source](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/bref.html) | 2026-12-24T18:04:11.150516+00:00 | 60927 | `70aad8c1751361e8b74d67add8bb4b15b3ddbfd8a8dee9b5844ccdcae3c73d4d` |
| btut | [source](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/btut.html) | 2026-12-24T18:04:11.222174+00:00 | 51429 | `af6c6c3ebe64fbf611cfa6caf341abd44dacdcd607c4e81e73e477fb9bb2730d` |
| kbman-scan | [source](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/kbman.pdf) | 2026-12-24T18:04:56.181077+00:00 | 996971 | `69a07bac59df60a714c861475273d61c6173a50638ecb29044849170b5afce88` |
| bref-pdf | [source](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/bref.pdf) | 2026-12-24T18:06:12.720813+00:00 | 49202 | `abb82757c5b2ca5c3289667120105ed775686b1b4d094ed2b1129cb44c4bbbb5` |
| btut-pdf | [source](https://www.nokia.com/bell-labs/about/dennis-m-ritchie/btut.pdf) | 2026-12-24T18:06:13.113419+00:00 | 43774 | `3445ee48e03cdeb92543a787a732d5c2586105797f7c3c57810402b303036193` |

## Scan and rendition checks  

- T PDF is a scanned original with printed pages and a cover. Visually  
  inspected PDF page 14 (printed 12), pages 23–24 (printed 21–22), and page 25  
  (printed 23, continuation of printf). Confirmed the assignment-list typo  
  occurs on the original page; confirmed the missing self `extrn`; confirmed  
  `j=0` and balanced `%s` loop in the original `printf`, which the HTML loses.  
- J PDF (19 pages) and K PDF (17 pages) are typeset/OCR renditions, despite  
  the older introduction’s description of scanned images. They are not  
  independent original scans. Visually inspected J PDF pages 8 and 14 and K  
  PDF page 15. Their repetition of an error does not establish an  
  original-paper rule. No original page-image edition of J/K was located in  
  this bounded source review.  
- J/K suspected errors are therefore labeled interpretation or example repair,  
  never scan-confirmed correction. None is needed to invent a new operator or  
  override unambiguous prose.  
- Retrieval without a browser user agent initially returned HTTP 403; retry  
  with a standard browser user agent succeeded for every listed object. Local  
  `pdftotext -layout` succeeded. The bundled `pdftoppm` failed due to a GLIBC  
  version mismatch; `/usr/bin/pdftoppm` rendered the inspected pages  
  successfully.  

## Errata register (separate from implementation departures)  

| ID | Source / location | Finding | Treatment / confidence |
|---|---|---|---|
| E-T-ASSIGN | T §4.11; scan PDF14/printed12 | Printed list has `=\|=` where inequality assignment is expected | Original print inconsistency; canonical assign grammar and §13.3 support `=!=`; D-ASSIGN-TOKENS |
| E-T-PRINTF | T §9.3; scan PDF24/printed22 | HTML loses `j=0` in `%s`, mangles quote glyphs, zero/ten, and loop parentheses | Scan-confirmed restoration for example tests; do not “fix” the language to parse OCR artifacts |
| E-T-WHILE | T §5.3 | HTML loop desugaring ends with `]` | Grammar-template transcription issue; use closing compound brace; not a new token |
| E-T-IMPL | T §12 assignment-handler comment | Comment says assignment returns an lvalue while §4.11 and code’s pushed result show rvalue | Prefer normative expression definition; documentation inconsistency, not assignable assignment results |
| E-J-LABEL | J §6.3; rendition PDF8 | Label punctuation rendered as semicolon | Interpret colon from actual labels in §5.6/§9; inferred repair, original scan unavailable |
| E-J-FUNC | J §7.3 | Stray leading parenthesis in definition template | Ignore template typo; prose/examples establish name(args) statement |
| E-J-ASSIGN | J §4.12 | Scrambled simple-assignment and x=*10 comparison prose | Use stated operand/result rules and clear examples; not a distinct assignment syntax |
| E-J-BREAK | J §5.6 | Second break’s stated destination is inconsistent with displayed brace/label placement | Record conflict; use repeated compound-body prose (D-BREAK), not the malformed fragment as an exact oracle |
| E-J-CONVERT | J §9.2 (second §9 program) | O/0, C/c, comment ends, j=-1 and s/sign errors | Planned adapted example: zero, lowercase c, close comments, `j = -1`, `sign = 1`; semantic repairs explicit, not established scan corrections |
| E-J-LOWER | J §9.3 | lchar arguments separated by tildes | Planned commas; inferred transcription repair |
| E-J-SNIDE | J §9.4 | Broken printf quote/argument boundary | Planned proper string delimiter and argument list; omit unit redirection only in a separately labeled adaptation |
| E-K-ZERO | K §18/20 | o/0 and V/v inconsistencies in character packing/sum fragments | Planned zero/lowercase v; inferred example repairs |
| E-K-STRING | K §23 | b’s string closing delimiter mangled | Planned closing double quote; inferred repair |
| E-K-GETSTR | K §25 | i used uninitialized | Add `i=0` in adapted implementation; latent example defect, not permission to depend on undefined historical auto contents |
| E-K-FLIP | K §31; rendition PDF15 | Pointer swap saves *y and then overwrites *x with *y | As-printed behavior is not a swap; test as a counterexample and separately adapt to save *x. This is a semantic example repair, not a proven OCR error |
| E-K-UNIT | K §28 vs J §8.1 | Tutorial’s default output unit differs from J | J wins; units excluded from selected runtime, conflict still recorded |

The examples inventory links these errata to planned adaptations. No full  
manual text or protected edition is bundled.  

## Batch 3 example sources  

The parser check used fresh HTML responses from the same three Nokia URLs on  
2026-12-24 UTC. Each response had the expected PRE block count and the check  
exercised the inventoried source by ordinal. These hashes identify the Batch 3  
response bodies.  

| Object | Bytes | SHA-256 |
|---|---|---|
| kbman | 44201 | `7e0cc134ccaa0efe6fa0f09d0970a33e2e795aa42aabe02c6e668a4a95c876af` |
| bref | 60919 | `51e6693842475c23792939acd4aad640e4c11b346356b888a38757a0f193aeb8` |
| btut | 51422 | `3556ea1b64df2f783b33edf01d35a29cdf8ceb08b44358216ece087dca141b83` |
