package b

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fixtureError struct {
	Phase   Phase  `json:"phase"`
	Code    Code   `json:"code"`
	Line    *int   `json:"line"`
	Column  *int   `json:"column"`
	Message string `json:"message"`
}

func TestFixtures(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		dir := filepath.Join("..", "testdata", string(profile))
		t.Run(string(profile), func(t *testing.T) {
			files, err := filepath.Glob(filepath.Join(dir, "*.b"))
			if err != nil || len(files) == 0 {
				t.Fatalf("no fixtures in %s: %v", dir, err)
			}
			for _, file := range files {
				name := strings.TrimSuffix(filepath.Base(file), ".b")
				t.Run(name, func(t *testing.T) {
					runFixture(t, profile, file)
				})
			}
		})
	}
}

func runFixture(t *testing.T, profile Profile, file string) {
	t.Helper()
	source, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	stem := strings.TrimSuffix(file, ".b")
	input := fixtureFile(t, stem+".input")
	expected := fixtureFile(t, stem+".expected")
	var wantError fixtureError
	hasError := fixtureJSON(t, stem+".error.json", &wantError)
	if hasError && (wantError.Phase == "" || wantError.Code == "") {
		t.Fatal("error oracle requires phase and code")
	}
	if !hasError && expected == nil {
		t.Fatal("fixture requires an output or error oracle")
	}
	var options Options
	fixtureJSON(t, stem+".options.json", &options)
	var output bytes.Buffer
	program, err := Compile(Source{Filename: file, Text: string(source)}, profile, options)
	if err == nil {
		_, err = Run(program, bytes.NewReader(input), &output, options)
	}
	if hasError {
		var got *Diagnostic
		if !errors.As(err, &got) || got.Phase != wantError.Phase || got.Code != wantError.Code {
			t.Fatalf("error = %v, want %s %s", err, wantError.Phase, wantError.Code)
		}
		if wantError.Line != nil && got.Line != *wantError.Line ||
			wantError.Column != nil && got.Column != *wantError.Column ||
			!strings.Contains(got.Message, wantError.Message) {
			t.Fatalf("diagnostic = %+v, want metadata from %s.error.json", got, stem)
		}
	} else if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(output.Bytes(), expected) {
		t.Fatalf("output (%d bytes) = %.120q, want (%d bytes) %.120q",
			output.Len(), output.Bytes(), len(expected), expected)
	}
}

func fixtureFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func fixtureJSON(t *testing.T, path string, value any) bool {
	t.Helper()
	data := fixtureFile(t, path)
	if data == nil {
		return false
	}
	parser := json.NewDecoder(bytes.NewReader(data))
	parser.DisallowUnknownFields()
	if err := parser.Decode(value); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if _, err := parser.Token(); err != io.EOF {
		t.Fatalf("%s: expected one JSON value", path)
	}
	return true
}
