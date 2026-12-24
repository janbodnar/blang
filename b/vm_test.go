package b

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func compileExample(t *testing.T, profile Profile, source string) *Executable {
	t.Helper()
	program, err := Compile(Source{Filename: "sample.b", Text: source}, profile, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return program
}

func TestVMPrograms(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			for _, test := range []struct {
				name, source, output string
				want                 int64
			}{
				// VM-EXEC and EXPR-ASSIGN: documented recursion and B's =- token.
				{"factorial", `fact(n) if (n <= 1) return(1); else return(n*fact(n-1));
main() { extrn fact; auto x; x = 6; x=-1; return(fact(x)); }`, "", 120},
				{"printn", `printn(n) {
  extrn putchar;
  if (n >= 10) printn(n/10);
  putchar('0'+n%10);
}
main() { extrn printn; printn(12345); }`, "12345", 0},
				// FRAME-ARGS and D-FRAME: contiguous arguments, extras and zero fill.
				{"arguments", `walk(a,b) { auto z; return(a + 10*b + 100 * *(&a+2) + z); }
miss(a,b) return(b);
main() { extrn walk,miss; return(walk(1,2,3) + miss(1)); }`, "", 321},
				// DATA-FUNCTION-CELL: name ival is an address. Calls read the cell.
				{"indirect calls", `p f;
v[1];
f(x) return(x+1);
g(x) return(x+2);
main() {
  extrn p,v,f,g;
  auto a,b;
  v[0] = f;
  a = v[0](3);
  b = (*p)(3);
  f = g;
  return(100*a + 10*b + f(3));
}`, "", 445},
				// EVAL-ALIAS and EVAL-DESTINATION: D-EVAL's chosen sequencing.
				{"lvalue effects", `v[2];
main() {
  extrn v;
  auto i,x,y,z;
  x = 7; x =+ (x = 3);
  v[i++] =+ 3;
  y = (++(v[0]));
  z = (*(&v[0]))--;
  return(x*1000 + i*100 + y*10 + z + v[0]);
}`, "", 10147},
				{"conditional effects", `main() {
  auto x,y;
  y = 0 ? (x=9) : ++x;
  y =+ (1 ? ++x : (x=9));
  return(10*x+y);
}`, "", 23},
				// Callee runs first, arguments next from left to right, then call.
				{"call order", `log;
mark(x) { extrn log; log = 10*log+x; return(x); }
f(a,b) { extrn mark; mark(4); return(10*a+b); }
choose() { extrn mark,f; mark(1); return(f); }
main() {
  extrn choose,mark,log;
  auto x,y;
  x = choose()(mark(2),mark(3));
  if (log != 1234) return(99);
  log = 0;
  y = mark(5)-mark(6);
  return(100*y+log+x);
}`, "", -21},
				// GOTO-RECURSION: a token saved by the caller selects the
				// label in the current activation, per D-GOTO-ACTIVATION.
				{"recursive goto", `saved;
f(n) {
  extrn saved;
  auto value;
  value = n + 4;
  if (n) { saved = skip; return(f(0) + value); }
  goto saved;
  return(99);
  skip: return(value);
}
main() { extrn f; return(f(1)); }`, "", 9},
				// DATA-LABEL-CELL: goto can enter and leave ordinary compounds.
				{"computed goto", `main() {
  auto x;
  first = inner;
  goto first;
  first: return(99);
  { inner: x = 7; goto done; }
  done: return(x);
}`, "", 7},
				{"label cell persists", `main() {
  auto x;
  (&first)[0] = done;
  first: ++x;
  if (x == 1) goto first;
  done: return(x);
}`, "", 1},
				{"switch nesting", `main() {
  auto x;
  switch (2) {
    case 1: x = 99;
    case 2: case 4: x =+ 2;
    switch (3) { case 2: x = 99; case 3: x =+ 3; }
    case 7: x =+ 7;
  }
  switch (8) { case 1: x = 99; }
  switch (2) { if (0) { case 2: x =+ 2; } }
  return(x);
}`, "", 14},
				{"value switch selector", `main() {
  switch (1 & 2) { case 0: return(1); case 1: return(9); }
}`, "", 1},
				{"string case relocation", `main() { switch ("a") { case "a": return(9); } return(2); }`, "", 2},
				{"bare and fallthrough", `bare() return;
fall() 9;
main() { extrn bare,fall; return(bare()+fall()); }`, "", 0},
				{"builtin override", `putchar(x) return(x+1);
exit() return(99);
main() { extrn putchar,exit; return(putchar(6)); }`, "", 7},
			} {
				t.Run(test.name, func(t *testing.T) {
					program := compileExample(t, profile, test.source)
					var out bytes.Buffer
					result, err := Run(program, nil, &out, Options{})
					if err != nil || result.Value != test.want || out.String() != test.output {
						t.Fatalf("result %+v, output %q, err %v, want %d and %q", result, out.String(), err, test.want, test.output)
					}
				})
			}
		})
	}
}

func TestVMTruthContexts(t *testing.T) {
	// The root distinction is documented in Johnson. Nested propagation,
	// short circuiting and chosen sequencing use D-TRUTH-SCOPE/D-TRUTH-SHORT.
	for _, test := range []struct {
		name, body  string
		johnson     int64
		thompson    int64
		johnsonOnly bool
	}{
		{"grouped nested and", `if (((1 & 2) & 4)) return(1); return(0);`, 1, 0, false},
		{"negation in truth", `if (!(1 & 2)) return(1); return(0);`, 0, 1, false},
		{"negation in value", `return(!(1 & 2));`, 1, 1, false},
		{"comparison boundary", `if ((1 & 2) != 0) return(1); return(0);`, 0, 0, false},
		{"assignment boundary", `auto x; if (x = (1 & 2)) return(9); return(x);`, 0, 0, false},
		{"call boundary", `extrn id; if (id(1 & 2)) return(1); return(0);`, 0, 0, false},
		{"and skips false RHS", `auto x; if (0 & ++x) return(9); return(x);`, 0, 1, false},
		{"and evaluates true RHS", `auto x; if (2 & ++x) return(10+x); return(x);`, 11, 1, false},
		{"or evaluates RHS", `auto x; if (1 | (0 & ++x)) return(x); return(9);`, 1, 1, false},
		{"xor evaluates RHS", `auto x; if (1 ^ (0 & ++x)) return(x); return(9);`, 1, 0, true},
		{"conditional truth arms", `if ((1 & 2) ? (2 & 4) : (4 & 8)) return(1); return(0);`, 1, 0, false},
		{"conditional truth false arm", `if (0 ? (0 & 2) : (4 & 8)) return(1); return(0);`, 1, 0, false},
		{"conditional nested truth", `if (1 ? (1 ? (2 & 4) : 0) : 0) return(1); return(0);`, 1, 0, false},
		{"conditional value arms", `return((1 & 2) ? ((2 & 4) + 1) : ((4 & 8) + 2));`, 1, 2, false},
		{"and in value", `auto x; return((0 & ++x) + x);`, 1, 1, false},
		{"while truth", `auto x; while ((1 & 2) & (x < 3)) ++x; return(x);`, 3, 0, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, profile := range []Profile{Thompson, Johnson} {
				want := test.johnson
				if profile == Thompson {
					if test.johnsonOnly {
						continue
					}
					want = test.thompson
				}
				program := compileExample(t, profile, "id(x) return(x); main() {"+test.body+"}")
				result, err := Run(program, nil, nil, Options{MaxSteps: 300_000})
				if err != nil || result.Value != want {
					t.Fatalf("%s result %d, err %v, want %d", profile, result.Value, err, want)
				}
			}
		})
	}
}

func TestVMSwitchAndBreak(t *testing.T) {
	for _, test := range []struct {
		body string
		want int64
	}{
		{`auto x; while (1) { { ++x; break; } } return(x);`, 1},
		{`while (1) { while (1) break; return(9); } return(4);`, 4},
		{`switch (1) { case 1: while (1) break; return(9); } return(4);`, 4},
		{`auto x; while (1) {
			switch (1) { case 1: ++x; break; default: x=9; }
			x =+ 2; break;
		} return(x);`, 3},
		{`switch (3) { case 2: return(2); default: return(4); }`, 4},
	} {
		program := compileExample(t, Johnson, "main() {"+test.body+"}")
		result, err := Run(program, nil, nil, Options{MaxSteps: 300_000})
		if err != nil || result.Value != test.want {
			t.Fatalf("%s: result %d, err %v, want %d", test.body, result.Value, err, test.want)
		}
	}
}

func TestVMTargetAndAddressDiagnostics(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		for _, test := range []struct {
			source string
			code   Code
			site   string
		}{
			{`main() { auto p; p(); }`, CodeCallTarget, "();"},
			{`main() { auto p; p=lab; p(); lab: ; }`, CodeCallTarget, "();"},
			{`f() return(1); p f; main() { extrn p; p(); }`, CodeCallTarget, "();"},
			{`main() goto 0;`, CodeGotoTarget, "goto"},
			{`main() { extrn main; goto main; }`, CodeGotoTarget, "goto"},
			{`f() { lab: return(lab); } main() { extrn f; goto f(); }`, CodeGotoTarget, "goto"},
			{`main() return(&*0);`, CodeAddress, "*0"},
			{`main() { *0 = 1/0; }`, CodeAddress, "*0"},
			{`main() return(1/0);`, CodeDivZero, "/0"},
			{`main() return(1 << 37);`, CodeShiftCount, "<<"},
			{`main() { extrn putchar; putchar(); }`, CodeArity, "();"},
			{`main() { extrn getchar; getchar(1); }`, CodeArity, "(1)"},
		} {
			program := compileExample(t, profile, test.source)
			_, err := Run(program, nil, nil, Options{})
			offset := strings.Index(test.source, test.site)
			requireDiagnostic(t, err, PhaseRuntime, test.code, Position{"sample.b", offset, 1, offset + 1})
		}
	}
}

func TestVMNumericEntryAndAddresses(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		machine, _ := profile.machine()
		// With the non-overridden builtin cells first, f is the first user token.
		count := uint64(6)
		address := "(-32764)" // Thompson unsigned address 32772.
		if profile == Johnson {
			count = 8
			address = "262148" // Johnson low 18 bits yield address 4.
		}
		pattern := machine.codeBase() | count<<machine.codeShift()
		valid := compileExample(t, profile, fmt.Sprintf("main %d; f() return(7);", pattern))
		result, err := Run(valid, nil, nil, Options{})
		if err != nil || result.Value != 7 {
			t.Fatalf("%s numeric entry %+v, %v", profile, result, err)
		}
		invalid := compileExample(t, profile, fmt.Sprintf("main %d;", machine.wordMask() & ^((1<<machine.codeShift())-1)))
		_, err = Run(invalid, nil, nil, Options{})
		requireDiagnostic(t, err, PhaseRuntime, CodeEntry, Position{"sample.b", 0, 1, 1})

		program := compileExample(t, profile, fmt.Sprintf("main() { *%s = 41; return((&*%s == &*%s) + *%s); }",
			address, address, address, address))
		result, err = Run(program, nil, nil, Options{})
		if err != nil || result.Value != 42 {
			t.Fatalf("%s pointer result %+v, %v", profile, result, err)
		}
		if profile == Johnson {
			program = compileExample(t, profile, "main() return(&*262148);")
			result, err = Run(program, nil, nil, Options{})
			if err != nil || result.Value != 4 {
				t.Fatalf("canonical Johnson address %+v, %v", result, err)
			}
		}
	}
}

func TestVMRunIsolationAndLimits(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		program := compileExample(t, profile, `x;
f(n) if(n) return(f(n-1)); else return(7);
main() { extrn x, f, putchar; putchar('ab'); return(f(++x)); }`)
		var out bytes.Buffer
		options := Options{MaxMemory: 40}
		reference, err := Run(program, nil, &out, options)
		if err != nil || reference.Value != 7 || out.String() != "ab" || reference.Statistics.PeakDepth != 3 {
			t.Fatalf("reference run %+v, output %q, err %v", reference, out.String(), err)
		}
		options.MaxSteps = reference.Statistics.WorkUnits
		options.MaxOutput = 2
		options.MaxDepth = 3
		out.Reset()
		repeated, err := Run(program, nil, &out, options)
		if err != nil || repeated != reference || out.String() != "ab" {
			t.Fatalf("equal-budget rerun %+v, output %q, err %v", repeated, out.String(), err)
		}
		for _, test := range []struct {
			options Options
			code    Code
			output  string
		}{
			{Options{MaxMemory: 40, MaxSteps: options.MaxSteps - 1}, CodeStepLimit, "ab"},
			{Options{MaxDepth: 2}, CodeDepthLimit, "ab"},
			{Options{MaxOutput: 1}, CodeOutputLimit, "a"},
			{Options{MaxMemory: int64(len(program.layout.image)) + 2}, CodeMemory, "ab"},
		} {
			out.Reset()
			result, err := Run(program, nil, &out, test.options)
			var diag *Diagnostic
			if !errors.As(err, &diag) || diag.Code != test.code || diag.Phase != PhaseRuntime ||
				diag.Filename != "sample.b" || out.String() != test.output || result.Statistics.OutputBytes != int64(out.Len()) {
				t.Fatalf("options %+v: result %+v, output %q, err %v, want %s and %q", test.options, result, out.String(), err, test.code, test.output)
			}
		}
	}
}

func TestVMInfiniteExecutionAndCancellation(t *testing.T) {
	program := compileExample(t, Thompson, "main() while(1) ;")
	_, err := Run(program, nil, nil, Options{MaxMemory: 32, MaxSteps: 100})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Code != CodeStepLimit || diag.Line != 1 {
		t.Fatalf("infinite run: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = Compile(Source{"cancel.b", "main() ;"}, Thompson, Options{Context: ctx})
	var compileDiag *Diagnostic
	if !errors.As(err, &compileDiag) || compileDiag.Code != CodeCancelled {
		t.Fatalf("cancelled compile: %v", err)
	}
	_, err = Run(program, nil, nil, Options{Context: ctx})
	requireDiagnostic(t, err, PhaseRuntime, CodeCancelled, Position{})

	ioProgram := compileExample(t, Thompson, `main() { extrn getchar; getchar(); }`)
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	input := readFunc(func([]byte) (int, error) {
		cancel()
		return 0, nil
	})
	_, err = Run(ioProgram, input, io.Discard, Options{Context: ctx})
	requireDiagnostic(t, err, PhaseRuntime, CodeCancelled, Position{"sample.b", 31, 1, 32})
}

type readFunc func([]byte) (int, error)

func (f readFunc) Read(p []byte) (int, error) { return f(p) }

type writeFunc func([]byte) (int, error)

func (f writeFunc) Write(p []byte) (int, error) { return f(p) }

func TestVMCompoundAssignmentValues(t *testing.T) {
	// EXPR-ASSIGN: compare both the assignment result and the stored word.
	for _, profile := range []Profile{Thompson, Johnson} {
		for _, test := range []struct {
			op   string
			want int64
		}{
			{"=", 2}, {"=+", 9}, {"=-", 5}, {"=*", 14}, {"=/", 3}, {"=%", 1},
			{"=&", 2}, {"=|", 7}, {"=^", 5}, {"=<<", 28}, {"=>>", 1},
			{"===", 0}, {"=!=", 1}, {"=<", 0}, {"=<=", 0}, {"=>", 1}, {"=>=", 1},
		} {
			if test.op == "=^" && profile == Thompson {
				continue
			}
			source := fmt.Sprintf("main() { auto x,y; x=7; y=(x%s2); return(100*y+x); }", test.op)
			program := compileExample(t, profile, source)
			result, err := Run(program, nil, nil, Options{MaxMemory: 32})
			if err != nil || result.Value != 101*test.want {
				t.Fatalf("%s %s: result %+v, err %v, want %d", profile, test.op, result, err, 101*test.want)
			}
		}
	}
}

func TestVMGotoFrameInitialization(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		declaration := "auto v 1;"
		if profile == Johnson {
			declaration = "auto v[1];"
		}
		program := compileExample(t, profile, "main() { goto inside; { "+declaration+" inside: v[0] =+ 6; return(v[0]); } }")
		result, err := Run(program, nil, nil, Options{MaxMemory: 32})
		if err != nil || result.Value != 6 || result.Statistics.PeakDepth != 1 {
			t.Fatalf("%s result %+v, err %v", profile, result, err)
		}
	}
}

func TestVMCancellationAfterOutput(t *testing.T) {
	program := compileExample(t, Thompson, "main() { extrn putchar; putchar('x'); while (1) ; }")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out bytes.Buffer
	writer := writeFunc(func(p []byte) (int, error) {
		cancel()
		return out.Write(p)
	})
	result, err := Run(program, nil, writer, Options{Context: ctx})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Code != CodeCancelled || diag.Line != 1 ||
		out.String() != "x" || result.Statistics.OutputBytes != 1 {
		t.Fatalf("result %+v, output %q, err %v", result, out.String(), err)
	}
}

func TestVMUnavailableBuiltin(t *testing.T) {
	program := compileExample(t, Thompson, "main() { extrn printf; printf(\"x\"); }")
	_, err := Run(program, nil, nil, Options{})
	requireDiagnostic(t, err, PhaseRuntime, CodeBuiltin, Position{"sample.b", 29, 1, 30})
}
