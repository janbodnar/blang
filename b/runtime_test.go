package b

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
)

func TestCharacterBuiltins(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		// Johnson packing, suppression and return are documented. Thompson
		// packing is inferred, and suppression/return follow D-PUTCHAR-T.
		program := compileExample(t, profile, `main() {
			extrn putchar;
			auto packed;
			packed = putchar('A*e'); putchar(0); putchar('BC'); putchar(4);
			return((packed == 'A*e') & (putchar('X') == 'X'));
		}`)
		var out bytes.Buffer
		result, err := Run(program, nil, &out, Options{MaxOutput: 4})
		if err != nil || result.Value != 1 || out.String() != "ABCX" {
			t.Fatalf("%s result %+v, output %q, err %v", profile, result, out.String(), err)
		}

		// D-HOST-IO: input bytes pass through without CRLF translation, and
		// the builtin returns EOT repeatedly without emitting that byte.
		program = compileExample(t, profile, `main() {
			extrn getchar,putchar;
			while (putchar(getchar()) != '*e') ;
			return(getchar()*10 + getchar());
		}`)
		out.Reset()
		input := []byte{255, '\r', '\n', 1}
		result, err = Run(program, bytes.NewReader(input), &out, Options{})
		if err != nil || result.Value != 44 || !bytes.Equal(out.Bytes(), input) {
			t.Fatalf("%s result %+v, output %q, err %v", profile, result, out.Bytes(), err)
		}

		out.Reset()
		result, err = Run(program, bytes.NewReader([]byte{'a', 4, 'b', 'c'}), &out, Options{})
		if err != nil || result.Value != 1079 || out.String() != "a" {
			t.Fatalf("%s byte EOT result %+v, output %q, err %v", profile, result, out.String(), err)
		}
	}
	program := compileExample(t, Johnson, `main() { extrn putchar; putchar('ABCD'); putchar(33536); }`)
	var out bytes.Buffer
	result, err := Run(program, nil, &out, Options{})
	requireDiagnostic(t, err, PhaseRuntime, CodeCharEncoding, Position{"sample.b", 48, 1, 49})
	if out.String() != "ABCDA" || result.Statistics.OutputBytes != 5 {
		t.Fatalf("retained prefix %q and stats %+v", out.String(), result.Statistics)
	}
}

func TestCharacterIOFailures(t *testing.T) {
	program := compileExample(t, Thompson, "main() { extrn getchar,putchar; putchar(getchar()); return(getchar()); }")
	pos := Position{"sample.b", 66, 1, 67}
	hostErr := errors.New("read failed")
	for _, last := range []error{io.EOF, hostErr} {
		t.Run(last.Error(), func(t *testing.T) {
			input := readFunc(func(p []byte) (int, error) {
				p[0] = 'a'
				return 1, last
			})
			var out bytes.Buffer
			result, err := Run(program, input, &out, Options{})
			if last == io.EOF {
				if err != nil || result.Value != 4 {
					t.Fatalf("EOF result %+v, err %v", result, err)
				}
			} else {
				requireDiagnostic(t, err, PhaseRuntime, CodeIO, pos)
			}
			if out.String() != "a" || result.Statistics.OutputBytes != 1 {
				t.Fatalf("reader prefix %q and stats %+v", out.String(), result.Statistics)
			}
		})
	}
	empty := readFunc(func([]byte) (int, error) { return 0, nil })
	_, err := Run(program, empty, nil, Options{MaxMemory: 32, MaxSteps: 60})
	requireDiagnostic(t, err, PhaseRuntime, CodeStepLimit, Position{"sample.b", 47, 1, 48})

	program = compileExample(t, Thompson, "main() { extrn putchar; putchar('ab'); }")
	for _, accepted := range []int{0, 1} {
		var out bytes.Buffer
		writer := writeFunc(func(p []byte) (int, error) {
			if p[0] == 'a' {
				return out.Write(p)
			}
			if accepted == 0 {
				return 0, nil
			}
			out.Write(p)
			return 1, errors.New("write failed after accepting byte")
		})
		result, err := Run(program, nil, writer, Options{})
		requireDiagnostic(t, err, PhaseRuntime, CodeIO, Position{"sample.b", 31, 1, 32})
		if result.Statistics.OutputBytes != int64(1+accepted) || out.String() != "ab"[:1+accepted] {
			t.Fatalf("writer prefix %q and stats %+v", out.String(), result.Statistics)
		}
	}
}

func TestExitResultAndIsolation(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			program := compileExample(t, profile, `main() {
				extrn getchar, stop;
				if (getchar() == 'x') return(1+stop());
				return(17);
			}
			stop() { extrn exit; exit(); return(9); }`)
			result, err := Run(program, bytes.NewBufferString("x"), nil, Options{})
			if err != nil || result.Value != 0 || result.Statistics.PeakDepth != 2 {
				t.Fatalf("exit result %+v, error %v", result, err)
			}
			result, err = Run(program, nil, nil, Options{})
			if err != nil || result.Value != 17 || result.Statistics.PeakDepth != 1 {
				t.Fatalf("second run result %+v, error %v", result, err)
			}
		})
	}
}

func TestPrintfCancellation(t *testing.T) {
	program := compileExample(t, Thompson, `main() { extrn printf; printf("%s","abc"); }`)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out bytes.Buffer
	writer := writeFunc(func(p []byte) (int, error) {
		cancel()
		return out.Write(p)
	})
	result, err := Run(program, nil, writer, Options{Context: ctx})
	var diag *Diagnostic
	if !errors.As(err, &diag) || diag.Code != CodeCancelled ||
		out.String() != "a" || result.Statistics.OutputBytes != 1 {
		t.Fatalf("result %+v, output %q, error %v", result, out.String(), err)
	}
}
