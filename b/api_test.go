package b

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestOptions(t *testing.T) {
	// API-OPTIONS / LIMIT-MEMORY: project policy for defaults and validation.
	for _, tc := range []struct {
		profile Profile
		memory  int64
	}{
		{Thompson, 49_152},
		{Johnson, 262_144},
	} {
		t.Run(string(tc.profile), func(t *testing.T) {
			profile, err := ParseProfile(string(tc.profile))
			if err != nil || profile != tc.profile {
				t.Fatalf("ParseProfile = %q, %v", profile, err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			defaults, err := ResolveOptions(tc.profile, Options{})
			if err != nil || defaults != (Options{Context: context.Background(), MaxSteps: 50_000_000, MaxMemory: tc.memory, MaxDepth: 1024, MaxOutput: 1_048_576}) {
				t.Fatalf("defaults = %+v, %v", defaults, err)
			}
			for _, override := range []Options{
				{Context: ctx, MaxSteps: 1, MaxMemory: 1, MaxDepth: 1, MaxOutput: 1},
				{Context: ctx, MaxSteps: 50_000_001, MaxMemory: tc.memory, MaxDepth: 1025, MaxOutput: 1_048_577},
			} {
				resolved, err := ResolveOptions(tc.profile, override)
				if err != nil || resolved != override {
					t.Fatalf("overrides = %+v, %v, want %+v", resolved, err, override)
				}
			}
			for _, invalid := range []Options{
				{MaxSteps: -1}, {MaxMemory: -1}, {MaxDepth: -1}, {MaxOutput: -1},
				{MaxMemory: tc.memory + 1},
			} {
				_, err := ResolveOptions(tc.profile, invalid)
				requireDiagnostic(t, err, PhaseHost, CodeUsage, Position{})
			}
		})
	}
	for _, name := range []string{"", "Thompson", "unknown"} {
		_, err := ParseProfile(name)
		requireDiagnostic(t, err, PhaseHost, CodeUsage, Position{})
	}
}

func TestDiagnosticContract(t *testing.T) {
	// API-RESULT / DIAG-CODES / DIAG-POSITION for lex and host phases.
	_, err := Lex(nil, Source{Filename: "file.b", Text: "\r\n\t@"}, Thompson)
	requireDiagnostic(t, err, PhaseLex, CodeInvalidChar, Position{"file.b", 3, 2, 9})
	if !strings.HasPrefix(err.Error(), "file.b:2:9: lex E_INVALID_CHAR: ") {
		t.Fatal(err)
	}
	var d *Diagnostic
	if !errors.As(err, &d) {
		t.Fatal(err)
	}
	data, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	want := "{\"phase\":\"lex\",\"code\":\"E_INVALID_CHAR\",\"filename\":\"file.b\",\"offset\":3,\"line\":2,\"column\":9,\"message\":\"invalid source character '@'\"}"
	if string(data) != want {
		t.Fatalf("diagnostic JSON = %s, want %s", data, want)
	}
	_, err = Lex(nil, Source{Filename: "file.b"}, "other")
	requireDiagnostic(t, err, PhaseHost, CodeUsage, Position{})
}
