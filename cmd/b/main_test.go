package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"blang/b"
)

func TestTokensCLI(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.b")
	if err := os.WriteFile(file, []byte("x=-1\r\n\tbreak"), 0o600); err != nil {
		t.Fatal(err)
	}
	// CLI-PROFILE / CLI-STREAMS: lexical representation, with no B execution.
	for _, tc := range []struct {
		name    string
		flags   []string
		lexKind string
	}{
		{"default", nil, "name"},
		{"Thompson", []string{"--profile=thompson"}, "name"},
		{"Johnson", []string{"--profile=johnson"}, "break"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"tokens"}, tc.flags...)
			args = append(args, file)
			var stdout, stderr bytes.Buffer
			status := run(context.Background(), args, nil, &stdout, &stderr)
			want := "1:1\tname\t\"x\"\n1:2\t=-\t\"=-\"\n1:4\tinteger\t\"1\" 1\n2:9\t" +
				tc.lexKind + "\t\"break\"\n2:14\teof\t\"\"\n"
			if status != 0 || stderr.Len() != 0 || stdout.String() != want {
				t.Fatalf("status %d, stdout %q, stderr %q; want status 0 and stdout %q", status, &stdout, &stderr, want)
			}
		})
	}
}

func TestTokensCLIFailures(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "bad.b")
	if err := os.WriteFile(file, []byte("x 09"), 0o600); err != nil {
		t.Fatal(err)
	}
	// CLI-USAGE / CLI-EXIT / CLI-STREAMS: chosen status and stream contracts.
	for _, tc := range []struct {
		name string
		args []string
		code int
		text string
	}{
		{"lex error", []string{"tokens", "--profile=johnson", file}, 1, file + ":1:4: lex E_OCTAL_DIGIT"},
		{"missing file", []string{"tokens", filepath.Join(dir, "missing.b")}, 1, "host E_IO:"},
		{"no args", nil, 2, "host E_USAGE:"},
		{"unknown command", []string{"other", file}, 2, "host E_USAGE:"},
		{"no filename", []string{"tokens"}, 2, "host E_USAGE:"},
		{"empty profile", []string{"tokens", "--profile=", file}, 2, "host E_USAGE:"},
		{"unknown profile", []string{"tokens", "--profile=other", file}, 2, "host E_USAGE:"},
		{"unknown flag", []string{"tokens", "--unknown", file}, 2, "host E_USAGE:"},
		{"run-only flag", []string{"tokens", "--max-steps=1", file}, 2, "host E_USAGE:"},
		{"misordered flag", []string{"tokens", file, "--profile=johnson"}, 2, "host E_USAGE:"},
		{"duplicate flag", []string{"tokens", "--profile=thompson", "--profile=johnson", file}, 2, "host E_USAGE:"},
		{"extra filename", []string{"tokens", file, file}, 2, "host E_USAGE:"},
		{"stdin filename", []string{"tokens", "-"}, 2, "host E_USAGE:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			status := run(context.Background(), tc.args, nil, &stdout, &stderr)
			if status != tc.code || stdout.Len() != 0 || !strings.Contains(stderr.String(), tc.text) {
				t.Fatalf("status %d, stdout %q, stderr %q; want status %d, stderr containing %q",
					status, &stdout, &stderr, tc.code, tc.text)
			}
		})
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestTokensCLIOutputFailure(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.b")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	status := run(context.Background(), []string{"tokens", file}, nil, failingWriter{}, &stderr)
	if status != 1 || !strings.Contains(stderr.String(), "host E_IO: write failed") {
		t.Fatalf("status %d, stderr %q", status, &stderr)
	}
}

func TestASTCLI(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.b")
	if err := os.WriteFile(file, []byte("main() switch(1) { default: break; }"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, profile := range []b.Profile{b.Thompson, b.Johnson} {
		args := []string{"ast", file}
		want := b.StmtLabel
		if profile == b.Johnson {
			args = []string{"ast", "--profile=johnson", file}
			want = b.StmtDefault
		}
		var stdout, stderr bytes.Buffer
		if status := run(context.Background(), args, nil, &stdout, &stderr); status != 0 || stderr.Len() != 0 {
			t.Fatalf("status %d, stderr %q", status, &stderr)
		}
		var program b.Program
		if err := json.Unmarshal(stdout.Bytes(), &program); err != nil {
			t.Fatalf("invalid AST JSON: %v", err)
		}
		clause := program.Definitions[0].Body.Body.Statements[0]
		if program.Profile != profile || clause.Kind != want || clause.Position.Filename != file {
			t.Fatalf("unexpected AST: %s", &stdout)
		}
	}

	var stderr bytes.Buffer
	if status := run(context.Background(), []string{"ast", file}, nil, failingWriter{}, &stderr); status != 1 ||
		!strings.Contains(stderr.String(), "host E_IO: write failed") {
		t.Fatalf("status %d, stderr %q", status, &stderr)
	}
	if err := os.WriteFile(file, []byte("main() return 1;"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	stderr.Reset()
	if status := run(context.Background(), []string{"ast", file}, nil, &stdout, &stderr); status != 1 ||
		stdout.Len() != 0 || !strings.Contains(stderr.String(), file+":1:15: parse E_SYNTAX") {
		t.Fatalf("status %d, stdout %q, stderr %q", status, &stdout, &stderr)
	}
}

func TestRunAndDisCLI(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.b")
	source := `main() {
		extrn getchar, putchar;
		putchar(getchar());
		if (1 & 2) putchar('J'); else putchar('T');
		return(9);
	}`
	if err := os.WriteFile(file, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		command string
		flags   []string
		status  int
		stdout  string
		stderr  string
	}{
		{"run", nil, 0, "xT", ""},
		{"run", []string{"--profile=thompson", "--max-output=2"}, 0, "xT", ""},
		{"run", []string{"--max-output", "2", "--profile=johnson", "--max-memory=30", "--max-depth=1", "--max-steps=100"}, 0, "xJ", ""},
		{"run", []string{"--max-output=1"}, 1, "x", "runtime E_OUTPUT_LIMIT"},
		{"run", []string{"--max-steps=1"}, 1, "", "runtime E_STEP_LIMIT"},
		{"run", []string{"--max-memory=1"}, 1, "", "runtime E_MEMORY"},
		{"run", []string{"--profile=johnson", "--max-memory=262145"}, 2, "", "host E_USAGE"},
		{"run", []string{"--max-depth=0"}, 2, "", "host E_USAGE"},
		{"run", []string{"--max-output=-1"}, 2, "", "host E_USAGE"},
		{"run", []string{"--max-memory=9223372036854775808"}, 2, "", "host E_USAGE"},
		{"run", []string{"--max-steps=2", "--max-steps=3"}, 2, "", "host E_USAGE"},
		{"run", []string{"--profile=other"}, 2, "", "host E_USAGE"},
		{"dis", nil, 0, "binary", ""},
		{"dis", []string{"--profile=thompson"}, 0, "binary", ""},
		{"dis", []string{"--profile=johnson"}, 0, "jump-false", ""},
		{"dis", []string{"--max-steps=100"}, 2, "", "host E_USAGE"},
	} {
		var out, diagnostics bytes.Buffer
		args := append([]string{test.command}, test.flags...)
		args = append(args, file)
		status := run(context.Background(), args, strings.NewReader("x"), &out, &diagnostics)
		match := out.String() == test.stdout
		if test.command == "dis" && test.status == 0 {
			match = strings.HasPrefix(out.String(), "main:\n") && strings.Contains(out.String(), test.stdout)
		}
		if status != test.status || !match ||
			(test.stderr == "" && diagnostics.Len() != 0) || !strings.Contains(diagnostics.String(), test.stderr) {
			t.Fatalf("%v: status %d, stdout %q, stderr %q", args, status, &out, &diagnostics)
		}
	}
}

func TestExecutionCLIWarningsAndErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.b")
	for _, test := range []struct {
		source, command, stdout, diagnostic string
		status                              int
	}{
		{`SAME() return('x'); same() return('y'); main() putchar(SAME());`, "run", "x", "resolve W_EXTERNAL_COLLISION", 0},
		{`SAME() return('x'); same() return('y'); main() putchar(SAME());`, "dis", "SAME:\n", "resolve W_EXTERNAL_COLLISION", 0},
		{`main() { putchar('x'); return(1/0); }`, "run", "x", "runtime E_DIV_ZERO", 1},
		{`main() return(1/0);`, "dis", "main:\n", "", 0},
		{`main() case 1: ;`, "dis", "", "compile E_CASE", 1},
		{`main() case 1: ;`, "run", "", "compile E_CASE", 1},
	} {
		if err := os.WriteFile(file, []byte(test.source), 0o600); err != nil {
			t.Fatal(err)
		}
		var out, diagnostics bytes.Buffer
		status := run(context.Background(), []string{test.command, "--profile=johnson", file}, nil, &out, &diagnostics)
		match := out.String() == test.stdout
		if test.command == "dis" && test.status == 0 {
			match = strings.HasPrefix(out.String(), test.stdout)
		}
		if status != test.status || !match || !strings.Contains(diagnostics.String(), test.diagnostic) ||
			(test.diagnostic == "" && diagnostics.Len() != 0) {
			t.Fatalf("%s %q: status %d, stdout %q, stderr %q", test.command, test.source, status, &out, &diagnostics)
		}
	}
	for _, command := range []string{"run", "dis"} {
		if err := os.WriteFile(file, []byte("main() { extrn putchar; putchar('x'); }"), 0o600); err != nil {
			t.Fatal(err)
		}
		var diagnostics bytes.Buffer
		status := run(context.Background(), []string{command, file}, nil, failingWriter{}, &diagnostics)
		if status != 1 || !strings.Contains(diagnostics.String(), "E_IO: write failed") {
			t.Fatalf("%s: status %d, stderr %q", command, status, &diagnostics)
		}
	}
}

func TestCLIBuiltinExit(t *testing.T) {
	for _, profile := range []string{"thompson", "johnson"} {
		t.Run(profile, func(t *testing.T) {
			file := filepath.Join("..", "..", "testdata", profile, "EXIT-VM.b")
			var stdout, stderr bytes.Buffer
			status := run(context.Background(), []string{"run", "--profile=" + profile, file}, nil, &stdout, &stderr)
			if status != 0 || stdout.String() != "MF" || stderr.Len() != 0 {
				t.Fatalf("status %d, stdout %q, stderr %q", status, &stdout, &stderr)
			}
		})
	}
}
