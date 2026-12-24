package b

import (
	"bytes"
	"strings"
	"testing"
)

func TestCompileControlDiagnostics(t *testing.T) {
	// SWITCH-INVALID and BREAK-BARE apply the approved control policies.
	for _, test := range []struct {
		profile Profile
		body    string
		code    Code
		site    string
	}{
		{Thompson, "case 1: ;", CodeCase, "case"},
		{Johnson, "case 1: ;", CodeCase, "case"},
		{Johnson, "default: ;", CodeDefault, "default"},
		{Thompson, "switch(0) { case 65535: ; case 0177777: ; }", CodeCase, "case 0177777"},
		{Johnson, "switch (0) { case 68719476735: ; case 0777777777777: ; }", CodeCase, "case 0777777777777"},
		{Johnson, "switch (0) { default: ; default: return; }", CodeDefault, "default: return"},
		{Johnson, "while(1) break;", CodeBreak, "break"},
		{Johnson, "switch (1) case 1: break;", CodeBreak, "break"},
		{Johnson, "{ break; }", CodeBreak, "break"},
	} {
		source := "main() {\n\t" + test.body + "\n}"
		_, err := Compile(Source{"bad.b", source}, test.profile, Options{})
		offset := strings.Index(source, test.site)
		requireDiagnostic(t, err, PhaseCompile, test.code, Position{"bad.b", offset, 2, offset - strings.Index(source, "\t") + 8})
	}
}

func TestDisassembleSwitch(t *testing.T) {
	program := compileExample(t, Johnson, "main() switch(1) { case 1: return(2); default: return(3); }")
	var first, second bytes.Buffer
	if err := program.Disassemble(&first); err != nil {
		t.Fatal(err)
	}
	if err := program.Disassemble(&second); err != nil {
		t.Fatal(err)
	}
	if first.String() != second.String() || !strings.Contains(first.String(), "switch     [{1 2}] otherwise:4 @1:8") {
		t.Fatalf("unexpected disassembly %q and %q", first.String(), second.String())
	}
	short := writeFunc(func([]byte) (int, error) { return 0, nil })
	requireDiagnostic(t, program.Disassemble(short), PhaseHost, CodeIO, Position{})
}
