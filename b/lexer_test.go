package b

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func lex(t *testing.T, profile Profile, text string) []Token {
	t.Helper()
	tokens, err := Lex(nil, Source{Filename: "test.b", Text: text}, profile)
	if err != nil {
		t.Fatal(err)
	}
	return tokens
}

func tokenKinds(tokens []Token) []TokenKind {
	kinds := make([]TokenKind, len(tokens))
	for i, token := range tokens {
		kinds[i] = token.Kind
	}
	return kinds
}

func requireDiagnostic(t *testing.T, err error, phase Phase, code Code, position Position) {
	t.Helper()
	var d *Diagnostic
	if !errors.As(err, &d) || d.Phase != phase || d.Code != code || d.Position != position || d.Message == "" {
		t.Fatalf("diagnostic = %#v (%v), want %s %s at %+v", d, err, phase, code, position)
	}
}

func rejectLex(t *testing.T, profile Profile, text string, code Code, offset, line, column int) {
	t.Helper()
	tokens, err := Lex(nil, Source{Filename: "test.b", Text: text}, profile)
	if tokens != nil {
		t.Fatalf("unexpected tokens on failure: %v", tokens)
	}
	requireDiagnostic(t, err, PhaseLex, code, Position{"test.b", offset, line, column})
}

func TestLexerOperators(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			// LEX-ASSIGN: documented operators with the scan correction for =!=.
			assignments := "= =| =& === =!= =< =<= => =>= =<< =>> =+ =- =% =* =/"
			if profile == Johnson {
				assignments += " =^"
			}
			for _, spelling := range strings.Fields(assignments) {
				t.Run(spelling, func(t *testing.T) {
					tokens := lex(t, profile, "x"+spelling+"1")
					want := []TokenKind{TokenName, TokenKind(spelling), TokenInteger, TokenEOF}
					if got := tokenKinds(tokens); !reflect.DeepEqual(got, want) ||
						tokens[1].Text != spelling || tokens[1].Position.Column != 2 ||
						tokens[2].Position.Column != 2+len(spelling) {
						t.Fatalf("tokens = %+v, want %v with exact spelling and columns", tokens, want)
					}
				})
			}

			// LEX-GREEDY: policy for adjacent operators. Reversed C assignments
			// and the printed =|= typo never form single operators.
			for _, tc := range []struct {
				source string
				want   []TokenKind
			}{
				{"x = -1", []TokenKind{TokenName, "=", "-", TokenInteger}},
				{"a+++b", []TokenKind{TokenName, "++", "+", TokenName}},
				{"a+++++b", []TokenKind{TokenName, "++", "++", "+", TokenName}},
				{"x=|=1", []TokenKind{TokenName, "=|", "=", TokenInteger}},
				{"x+=1", []TokenKind{TokenName, "+", "=", TokenInteger}},
				{"x&&y||z", []TokenKind{TokenName, "&", "&", TokenName, "|", "|", TokenName}},
				{"( ) [ ] { } , ; : ? < <= > >= << >> == != ! % * / & | - --",
					[]TokenKind{"(", ")", "[", "]", "{", "}", ",", ";", ":", "?", "<", "<=", ">", ">=", "<<", ">>", "==", "!=", "!", "%", "*", "/", "&", "|", "-", "--"}},
			} {
				got := tokenKinds(lex(t, profile, tc.source))
				if want := append(tc.want, TokenEOF); !reflect.DeepEqual(got, want) {
					t.Fatalf("%q: got %v, want %v", tc.source, got, want)
				}
			}
		})
	}

	// C18/C19/C20: documented Johnson spellings; absent from Thompson.
	if got := tokenKinds(lex(t, Johnson, "~ ^ =^")); !reflect.DeepEqual(got, []TokenKind{"~", "^", "=^", TokenEOF}) {
		t.Fatal(got)
	}
	rejectLex(t, Thompson, "~", CodeInvalidChar, 0, 1, 1)
	rejectLex(t, Thompson, "^", CodeInvalidChar, 0, 1, 1)
	rejectLex(t, Thompson, "=^", CodeInvalidChar, 1, 1, 2)
}

func TestLexerNamesAndKeywords(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			// LEX-KEYWORDS: manual keyword sets, with unsupported words
			// remaining available as names according to the project policy.
			keywords := "auto extrn case if else while switch goto return"
			if profile == Johnson {
				keywords += " default break"
			}
			tokens := lex(t, profile, keywords)
			for i, word := range strings.Fields(keywords) {
				if tokens[i].Kind != TokenKind(word) || tokens[i].Text != word {
					t.Fatalf("%q: got %+v", word, tokens[i])
				}
			}

			// LEX-NAME-T and LEX-NAME-J: documented alphabet; eight
			// characters is documented for Thompson and a policy for Johnson.
			names := "_a a9 \bb Ab Abcdefg8 RETURN int for static printf auto1"
			if profile == Johnson {
				names += " .x x. ."
			} else {
				names += " default break"
			}
			tokens = lex(t, profile, names)
			for i, name := range strings.Fields(names) {
				if tokens[i].Kind != TokenName || tokens[i].Text != name {
					t.Fatalf("%q: got %+v", name, tokens[i])
				}
			}
			if got := tokenKinds(lex(t, profile, "9Ab")); !reflect.DeepEqual(got, []TokenKind{TokenInteger, TokenName, TokenEOF}) {
				t.Fatal(got)
			}
			rejectLex(t, profile, "abcdefghi", CodeNameLength, 0, 1, 1)
		})
	}
	rejectLex(t, Thompson, "x.y", CodeInvalidChar, 1, 1, 2)
}

func TestLexerNumbers(t *testing.T) {
	// LEX-OCTAL: documented Thompson digits, chosen Johnson rejection.
	thompson := lex(t, Thompson, "09 011 08 010 077")
	for i, want := range []int64{9, 9, 8, 8, 63} {
		if got := thompson[i].Word; got != want {
			t.Fatalf("Thompson octal %d = %d, want %d", i, got, want)
		}
	}
	johnson := lex(t, Johnson, "011 010 077")
	for i, want := range []int64{9, 8, 63} {
		if got := johnson[i].Word; got != want {
			t.Fatalf("Johnson octal %d = %d, want %d", i, got, want)
		}
	}
	rejectLex(t, Johnson, "08", CodeOctalDigit, 1, 1, 2)
	rejectLex(t, Johnson, "09", CodeOctalDigit, 1, 1, 2)

	// LEX-RANGE: policy for unsigned word bit patterns and overflow.
	for _, tc := range []struct {
		profile     Profile
		inRange     string
		outOfRange  []string
		minimumWord int64
	}{
		{Thompson, "0 32768 65535 0177777", []string{"65536", "0200000"}, -32768},
		{Johnson, "0 34359738368 68719476735 0777777777777", []string{"68719476736", "01000000000000"}, -34359738368},
	} {
		t.Run(string(tc.profile), func(t *testing.T) {
			tokens := lex(t, tc.profile, tc.inRange)
			for i, want := range []int64{0, tc.minimumWord, -1, -1} {
				if tokens[i].Kind != TokenInteger || tokens[i].Word != want {
					t.Fatalf("%q: word = %d, want %d", tokens[i].Text, tokens[i].Word, want)
				}
			}
			for _, input := range append(tc.outOfRange, strings.Repeat("7", 4096), "0"+strings.Repeat("7", 4096)) {
				rejectLex(t, tc.profile, input, CodeLiteralRange, 0, 1, 1)
			}
			line := lex(t, tc.profile, strings.Repeat("0", 4096)+"1")
			if line[0].Word != 1 {
				t.Fatal("leading zeros changed literal value")
			}
		})
	}
}

func TestLexerQuotedLiterals(t *testing.T) {
	// LEX-ESCAPES: manual escape spellings, in both quote styles.
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			escapes := []string{"*0", "*e", "*(", "*)", "*t", "**", "*'", "*\"", "*n"}
			want := "\x00\x04{}\t*'\"\n"
			for i, escape := range escapes {
				char := lex(t, profile, "'"+escape+"'")[0]
				if char.Kind != TokenCharacter || char.Word != int64(want[i]) {
					t.Fatalf("%q: got %+v, want %d", escape, char, want[i])
				}
			}
			stringsSource := "\"" + strings.Join(escapes, "") + "\" \"\" \"/**x**/\\\""
			stringsTokens := lex(t, profile, stringsSource)
			for i, expected := range []string{want, "", "/*x*/\\"} {
				if stringsTokens[i].Kind != TokenString || stringsTokens[i].Characters != expected {
					t.Fatalf("string %d: got %+v, want %q", i, stringsTokens[i], expected)
				}
			}
			if got := tokenKinds(lex(t, profile, "*n *0")); !reflect.DeepEqual(got, []TokenKind{"*", TokenName, "*", TokenInteger, TokenEOF}) {
				t.Fatal(got)
			}
		})
	}

	// CHAR-PACK / CHAR-WIDTH: right adjustment and project slot order.
	for _, tc := range []struct {
		profile Profile
		literal string
		want    int64
	}{
		{Thompson, "'AB'", 0x4142},
		{Johnson, "'ABCD'", 65*134217728 + 66*262144 + 67*512 + 68},
		{Thompson, "'A*0'", 0x4100},
		{Johnson, "'A*0'", 65 * 512},
	} {
		token := lex(t, tc.profile, tc.literal)[0]
		if token.Word != tc.want {
			t.Fatalf("%s %s = %d, want %d", tc.profile, tc.literal, token.Word, tc.want)
		}
	}
}

func TestLexerMalformed(t *testing.T) {
	// LEX-MALFORMED / LEX-ASCII: diagnostic policy and quote/comment rules.
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			for _, tc := range []struct {
				text string
				code Code
				at   int
			}{
				{"''", CodeCharConstant, 0},
				{"'*x'", CodeEscape, 1},
				{"\"*x\"", CodeEscape, 1},
				{"\"*", CodeEscape, 1},
				{"'A", CodeUnterminatedString, 0},
				{"\"A", CodeUnterminatedString, 0},
				{"/*/", CodeUnterminatedComment, 0},
				{"'A\nB'", CodeNewlineInLiteral, 2},
				{"\"A\r\nB\"", CodeNewlineInLiteral, 2},
				{"\"*\n\"", CodeNewlineInLiteral, 2},
				{"x\x00", CodeInvalidChar, 1},
				{"\x1b", CodeInvalidChar, 0},
				{"\x7f", CodeInvalidChar, 0},
				{"/*\x00*/", CodeInvalidChar, 2},
				{"'é'", CodeASCII, 1},
				{"\"*é\"", CodeASCII, 2},
				{"é", CodeASCII, 0},
				{"/*é*/", CodeASCII, 2},
			} {
				rejectLex(t, profile, tc.text, tc.code, tc.at, 1, tc.at+1)
			}
		})
	}
	rejectLex(t, Thompson, "'abc'", CodeCharConstant, 0, 1, 1)
	rejectLex(t, Johnson, "'abcde'", CodeCharConstant, 0, 1, 1)
}

func TestLexerPositions(t *testing.T) {
	// LEX-POSITION: project tab and line-ending rules; backspace is a name byte.
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			tokens := lex(t, profile, "a\r\n\tb\b=-1\n/*/*/\rc\f\v\t;")
			want := []struct {
				kind                 TokenKind
				offset, line, column int
			}{
				{TokenName, 0, 1, 1},
				{TokenName, 4, 2, 9},
				{"=-", 6, 2, 11},
				{TokenInteger, 8, 2, 13},
				{TokenName, 16, 4, 1},
				{";", 20, 4, 9},
				{TokenEOF, 21, 4, 10},
			}
			if len(tokens) != len(want) {
				t.Fatalf("tokens = %+v", tokens)
			}
			for i, expected := range want {
				if tokens[i].Kind != expected.kind || tokens[i].Position != (Position{"test.b", expected.offset, expected.line, expected.column}) {
					t.Errorf("token %d = %+v, want %+v", i, tokens[i], expected)
				}
			}
			rejectLex(t, profile, "\r\n\t@", CodeInvalidChar, 3, 2, 9)
			rejectLex(t, profile, "a\tx\té", CodeASCII, 4, 1, 17)
		})
	}
}

type checkpointContext struct {
	context.Context
	cancel func()
	checks int
}

func (c *checkpointContext) Err() error {
	c.checks++
	if c.checks == 3 {
		c.cancel()
	}
	return c.Context.Err()
}

func TestLexerCancellation(t *testing.T) {
	// CANCEL-COMPILE: cancellation within a single long token or comment.
	for _, profile := range []Profile{Thompson, Johnson} {
		for _, prefix := range []string{"/*", "\"", "0", " "} {
			ctx, cancel := context.WithCancel(context.Background())
			checkpoint := &checkpointContext{Context: ctx, cancel: cancel}
			body := prefix + strings.Repeat("0", 4096)
			if prefix == " " {
				body = strings.Repeat(" ", 4096)
			}
			_, err := Lex(checkpoint, Source{Filename: "long.b", Text: body}, profile)
			cancel()
			requireDiagnostic(t, err, PhaseLex, CodeCancelled, Position{"long.b", 1024, 1, 1025})
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Lex(ctx, Source{Filename: "test.b", Text: "@"}, Thompson)
	requireDiagnostic(t, err, PhaseLex, CodeCancelled, Position{"test.b", 0, 1, 1})
}
