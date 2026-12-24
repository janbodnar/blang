package b

import (
	"errors"
	"math/big"
	"testing"
)

func expectDiagnostic(t *testing.T, err error, phase Phase, code Code, pos Position) {
	t.Helper()
	var d *Diagnostic
	if !errors.As(err, &d) || d.Phase != phase || d.Code != code || d.Position != pos {
		t.Fatalf("want %s %s at %+v, got %v", phase, code, pos, err)
	}
}

func TestWordArithmetic(t *testing.T) {
	profiles := []struct {
		profile Profile
		width   int64
		minimum int64
		maximum int64
	}{
		{Thompson, 16, -32768, 32767},
		{Johnson, 36, -34359738368, 34359738367},
	}
	for _, spec := range profiles {
		t.Run(string(spec.profile), func(t *testing.T) {
			p, _ := spec.profile.machine()
			// WORD-WIDTH/WRAP/COMPARE and ARITH-SHIFT, including the
			// policy boundaries at the word width and outside the range.
			for _, test := range []struct {
				op                TokenKind
				left, right, want int64
			}{
				{"+", spec.maximum, 1, spec.minimum},
				{"-", spec.minimum, 1, spec.maximum},
				{"-", 5, 1, 4},
				{"&", -1, 3, 3},
				{"|", 2, 1, 3},
				{"^", 5, 3, 6},
				{"<", spec.minimum, spec.maximum, 1},
				{"<=", spec.minimum, spec.minimum, 1},
				{">", spec.minimum, spec.maximum, 0},
				{">=", spec.maximum, spec.minimum, 1},
				{"==", spec.minimum, spec.maximum + 1, 1},
				{"!=", 0, 0, 0},
				{"<<", 1, spec.width - 1, spec.minimum},
				{">>", -1, spec.width - 1, 1},
				{">>", -1, 1, spec.maximum},
				{"<<", -1, 0, -1}, {">>", -1, 0, -1},
				{"<<", -1, spec.width, 0}, {">>", -1, spec.width, 0},
				// ARITH-DIV and ARITH-MIN. Inexact signed results
				// and minimum/-1 are approved policies.
				{"/", 12, 3, 4}, {"%", 12, 3, 0},
				{"/", 7, 3, 2}, {"%", 7, 3, 1},
				{"/", -7, 3, -2}, {"%", -7, 3, -1},
				{"/", 7, -3, -2}, {"%", 7, -3, 1},
				{"/", -7, -3, 2}, {"%", -7, -3, -1},
				{"/", spec.minimum, -1, spec.minimum}, {"%", spec.minimum, -1, 0},
			} {
				got, err := p.binaryWord(test.op, test.left, test.right, Position{})
				if err != nil || got != test.want {
					t.Errorf("%d %s %d = %d, %v; want %d", test.left, test.op, test.right, got, err, test.want)
				}
			}
			pos := Position{Filename: "arith.b", Line: 3, Column: 4}
			for _, op := range []TokenKind{"<<", ">>"} {
				for _, count := range []int64{-1, spec.width + 1} {
					_, err := p.binaryWord(op, 1, count, pos)
					expectDiagnostic(t, err, PhaseRuntime, CodeShiftCount, pos)
				}
			}
			for _, op := range []TokenKind{"/", "%"} {
				_, err := p.binaryWord(op, 3, 0, pos)
				expectDiagnostic(t, err, PhaseRuntime, CodeDivZero, pos)
			}
			if p.unaryWord("-", spec.minimum) != spec.minimum || p.unaryWord("!", 0) != 1 ||
				p.unaryWord("!", spec.minimum) != 0 || p.unaryWord("~", 0) != -1 {
				t.Fatal("unary normalization or value test failed")
			}
		})
	}
}

func TestWordProduct(t *testing.T) {
	// WORD-PRODUCT. The arbitrary-precision oracle has no host-width wrap.
	p, _ := Johnson.machine()
	modulus := big.NewInt(68_719_476_736)
	for _, values := range [][2]int64{
		{34_359_738_367, 34_359_738_367},
		{-34_359_738_363, 34_359_738_367},
		{-32_345_678_912, -31_234_567_891},
	} {
		exact := new(big.Int).Mul(big.NewInt(values[0]), big.NewInt(values[1]))
		if exact.IsInt64() {
			t.Fatal("test product fits int64")
		}
		want := new(big.Int).Mod(exact, modulus).Int64()
		if want >= 34_359_738_368 {
			want -= modulus.Int64()
		}
		got, err := p.binaryWord("*", values[0], values[1], Position{})
		if err != nil || got != want {
			t.Errorf("%v product = %d, %v; want %d", values, got, err, want)
		}
	}
}
