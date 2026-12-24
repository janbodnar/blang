package b

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func parseOK(t *testing.T, profile Profile, source string) *Program {
	t.Helper()
	program, err := Parse(nil, Source{Filename: "test.b", Text: source}, profile)
	if err != nil {
		t.Fatal(err)
	}
	return program
}

func parseError(t *testing.T, profile Profile, source string, code Code, where string) {
	t.Helper()
	program, err := Parse(nil, Source{"test.b", source}, profile)
	d, ok := err.(*Diagnostic)
	if program != nil || !ok || d.Phase != PhaseParse || d.Code != code ||
		d.Filename != "test.b" || d.Line < 1 || d.Column < 1 ||
		d.Offset < 0 || d.Offset > len(source) ||
		!strings.HasPrefix(source[d.Offset:], where) {
		t.Fatalf("Parse(%q) = %v, %v; want positioned parse %s at %q", source, program, err, code, where)
	}
}

func TestParseGrammar(t *testing.T) {
	// PARSE-GRAMMAR, PARSE-DECLARATION and RETURN-FORMS.
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			program := parseOK(t, profile, `
a;
b a;
v[] 42, 'x', "data", b;
w[3];
f(a,b) return(a);
g() {
	auto n;
	extrn v,f;
	n = f(v[0], b);
	while(n) {
		again: if(n) if(a) goto *(v+n); else --n;
	}
	switch (n) { case 0: case 'x': goto again; }
	return;
	;
}
`)
			def := program.Definitions
			if len(def) != 6 || def[0].Kind != DefScalar || def[1].Initializers[0].Kind != TokenName ||
				def[2].Kind != DefVector || def[2].Extent != nil || len(def[2].Initializers) != 4 ||
				def[3].Extent.Word != 3 || len(def[4].Parameters) != 2 || def[4].Body.Kind != StmtReturn {
				t.Fatalf("unexpected definitions: %+v", def)
			}
			body := def[5].Body.Statements
			decl := body[0]
			if decl.Kind != StmtAuto || decl.Autos[0].Name.Text != "n" || decl.Body.Kind != StmtExtrn ||
				len(decl.Body.Externals) != 2 || decl.Body.Body.Kind != StmtExpression {
				t.Fatalf("declarations must wrap the next statement: %+v", decl)
			}
			outer := body[1].Body.Statements[0].Body
			if outer.Kind != StmtIf || outer.Else != nil || outer.Body.Else.Kind != StmtExpression ||
				outer.Body.Body.Kind != StmtGoto || outer.Body.Body.Expression.Token.Text != "*" {
				t.Fatalf("unexpected dangling else or goto: %+v", outer)
			}
			cases := body[2].Body.Statements[0]
			if cases.Kind != StmtCase || cases.Body.Kind != StmtCase || cases.Body.CaseValue.Text != "'x'" ||
				body[3].Kind != StmtReturn || body[3].Expression != nil || body[4].Kind != StmtNull {
				t.Fatalf("unexpected switch or return: %+v", body)
			}
			parseOK(t, profile, "empty(); main(){ x=1; auto a; ; extrn f; ; }")
			parseOK(t, profile, "")
			parseError(t, profile, "main(){ auto n; }", CodeSyntax, "}")
			parseError(t, profile, "main(){ extrn f; }", CodeSyntax, "}")
			parseError(t, profile, "main() return 1;", CodeSyntax, "1")
			parseError(t, profile, "main() x\ny;", CodeSyntax, "y")
			parseError(t, profile, "main(a,) ;", CodeSyntax, ")")
		})
	}
}

func TestParseDialect(t *testing.T) {
	for _, tc := range []struct {
		source string
		accept Profile
		reject Profile
		code   Code
		at     string
	}{
		{"main() auto v 10; ;", Thompson, Johnson, CodeSyntax, "10"},
		{"main() auto v[10]; ;", Johnson, Thompson, CodeSyntax, "["},
		{"data 1,2;", Thompson, Johnson, CodeSyntax, ","},
		{"main() switch 1 { case 1: ; }", Thompson, Johnson, CodeSyntax, "1"},
		{"main() switch(1) { default: break; }", Thompson, "", "", ""},
		{"main() switch(1) { default: break; }", Johnson, "", "", ""},
	} {
		t.Run(string(tc.accept)+"/"+tc.source, func(t *testing.T) {
			parseOK(t, tc.accept, tc.source)
			if tc.reject != "" {
				parseError(t, tc.reject, tc.source, tc.code, tc.at)
			}
		})
	}
	for _, op := range []string{"~", "^", "=^"} {
		source := "main() x" + op + "y;"
		if op == "~" {
			source = "main() ~y;"
		}
		parseOK(t, Johnson, source)
		_, err := Parse(nil, Source{Text: source}, Thompson)
		if d, ok := err.(*Diagnostic); !ok || d.Phase != PhaseLex || d.Code != CodeInvalidChar {
			t.Fatalf("want Thompson lexer to reject %q, got %v", op, err)
		}
	}
	const source = "main() switch(1) { default: break; }"
	tLabel := parseOK(t, Thompson, source).Definitions[0].Body.Body.Statements[0]
	jDefault := parseOK(t, Johnson, source).Definitions[0].Body.Body.Statements[0]
	if tLabel.Kind != StmtLabel || tLabel.Body.Kind != StmtExpression ||
		jDefault.Kind != StmtDefault || jDefault.Body.Kind != StmtBreak {
		t.Fatal("expected ordinary Thompson names and Johnson control syntax")
	}
}

func TestParseConstantPositions(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		auto := "main() auto v %s; ;"
		if profile == Johnson {
			auto = "main() auto v[%s]; ;"
		}
		for _, form := range []string{"x %s;", "x[%s];", auto, "main() switch(0) { case %s: ; }"} {
			for _, literal := range []string{"0", "'A'", `"s"`} {
				parseOK(t, profile, fmt.Sprintf(form, literal))
			}
			for _, invalid := range []string{"-1", "(1)", "1+2"} {
				site := invalid
				if invalid == "1+2" {
					site = "+2"
				} else if form == "x %s;" && invalid == "(1)" {
					// An opening parenthesis after the name starts a function definition.
					site = "1)"
				}
				parseError(t, profile, fmt.Sprintf(form, invalid), CodeSyntax, site)
			}
		}
		parseOK(t, profile, "x target; v[] target;")
		for _, form := range []string{"x[%s];", auto, "main() switch(0) { case %s: ; }"} {
			parseError(t, profile, fmt.Sprintf(form, "name"), CodeSyntax, "name")
		}
	}
	parseError(t, Johnson, "main() auto v[]; ;", CodeSyntax, "]")
	parseError(t, Thompson, "main() auto v[]; ;", CodeSyntax, "[")
	// Signed bit patterns are valid constant tokens. Extent validity and case
	// relocation belong to the compile/layout stage.
	parseOK(t, Thompson, "x 65535; v[65535]; main() switch 0 { case 65535: ; }")
	parseOK(t, Johnson, "x 68719476735; v[68719476735]; main() switch(0) { case 68719476735: ; }")
}

func expressionShape(expr *Expression) string {
	switch expr.Kind {
	case ExprPrefix:
		return fmt.Sprintf("(%s %s)", expr.Token.Text, expressionShape(expr.Operand))
	case ExprPostfix:
		return fmt.Sprintf("(%s %s)", expressionShape(expr.Operand), expr.Token.Text)
	case ExprBinary, ExprAssignment:
		return fmt.Sprintf("(%s %s %s)", expr.Token.Text, expressionShape(expr.Left), expressionShape(expr.Right))
	case ExprConditional:
		return fmt.Sprintf("(? %s %s %s)", expressionShape(expr.Condition), expressionShape(expr.Then), expressionShape(expr.Else))
	case ExprGroup:
		return fmt.Sprintf("(group %s)", expressionShape(expr.Operand))
	case ExprSubscript:
		return fmt.Sprintf("(index %s %s)", expressionShape(expr.Base), expressionShape(expr.Index))
	case ExprCall:
		parts := []string{"call", expressionShape(expr.Callee)}
		for _, arg := range expr.Arguments {
			parts = append(parts, expressionShape(arg))
		}
		return "(" + strings.Join(parts, " ") + ")"
	default:
		return expr.Token.Text
	}
}

func TestParsePrecedence(t *testing.T) {
	cases := []struct{ input, want string }{
		{"a=b=c?d=e:f?g:h", "(= a (= b (? c (= d e) (? f g h))))"},
		{"a?b:(c=d)", "(? a b (group (= c d)))"},
		{"a|b&c==d<e<<f+g*h", "(| a (& b (== c (< d (<< e (+ f (* g h)))))))"},
		{"a/b%c-d+e", "(+ (- (% (/ a b) c) d) e)"},
		{"a>>b<<c>=d>e!=f==g", "(== (!= (> (>= (<< (>> a b) c) d) e) f) g)"},
		{"-!x++", "(- (! (x ++)))"},
		{"--v[1]", "(-- (index v 1))"},
		{"*&v[1]--", ""}, // Address-of requires an lvalue.
		{"(*fp)(x)[1](y,z)", "(call (index (call (group (* fp)) x) 1) y z)"},
		{"v[2](x)", "(call (index v 2) x)"},
		{"f()(x)", "(call (call f) x)"},
	}
	for _, profile := range []Profile{Thompson, Johnson} {
		for _, tc := range cases {
			t.Run(string(profile)+"/"+tc.input, func(t *testing.T) {
				source := "main() " + tc.input + ";"
				if tc.want == "" {
					parseError(t, profile, source, CodeLValue, "&")
					return
				}
				expr := parseOK(t, profile, source).Definitions[0].Body.Expression
				if got := expressionShape(expr); got != tc.want {
					t.Fatalf("got %s; want %s", got, tc.want)
				}
			})
		}
		for _, op := range strings.Fields("= =| =& === =!= =< =<= => =>= =<< =>> =+ =- =% =* =/") {
			expr := parseOK(t, profile, "main() x"+op+"y;").Definitions[0].Body.Expression
			if expr.Kind != ExprAssignment || expr.Token.Text != op {
				t.Fatalf("want assignment %s; got %+v", op, expr)
			}
		}
		parseError(t, profile, "main() a?b:c=d;", CodeLValue, "=d")
	}
	expr := parseOK(t, Johnson, "main() ~a|b^c^d&e;").Definitions[0].Body.Expression
	if got := expressionShape(expr); got != "(| (~ a) (^ (^ b c) (& d e)))" {
		t.Fatalf("wrong Johnson precedence: %s", got)
	}
}

func TestParseLValues(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		parseOK(t, profile, "main(){ (x)=1; *p=2; v[0]++; &(*p); --(x); x & &y; x&/* address */&y; }")
		for _, tc := range []struct{ input, at string }{
			{"1=x", "="}, {"(x+y)=z", "="}, {"f(x)=z", "="}, {"&(x+y)", "&"},
			{"++1", "++"}, {"f()++", "++"}, {"x++--", "--"}, {"++x++", "++"},
			{"(x=y)=z", "=z"},
		} {
			parseError(t, profile, "main() "+tc.input+";", CodeLValue, tc.at)
		}
	}
}

func TestParseNameCallLookahead(t *testing.T) {
	program := parseOK(t, Johnson, "main(){ f /* comment */ (x); (f)(x); (*f)(x); v[0](x); }")
	stmts := program.Definitions[0].Body.Statements
	if !stmts[0].Expression.Callee.FollowedByCall ||
		stmts[1].Expression.Callee.Operand.FollowedByCall ||
		stmts[2].Expression.Callee.Operand.Operand.FollowedByCall ||
		stmts[3].Expression.Callee.Base.FollowedByCall {
		t.Fatal("name metadata must reflect token lookahead, including through comments")
	}
}

func TestParseRejectC(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		parseOK(t, profile, "int; struct; main(){ auto for,do,continue; for=1; do(); continue; }")
		for _, tc := range []struct{ input, at string }{
			{"int x;", "x"}, {"struct x { y; }", "x"}, {"for(i=0;i<2;++i) f();", ";"},
			{"do f(); while(1);", "f"}, {"continue label;", "label"},
			{"x&&y;", "&&"}, {"x||y;", "||"}, {"x+=1;", "+="},
			{"(x,y);", ","},
		} {
			parseError(t, profile, "main(){"+tc.input+"}", CodeSyntax, tc.at)
		}
		for _, source := range []string{"#define X 0", "main() x=1.5;"} {
			if _, err := Parse(nil, Source{Text: source}, profile); err == nil {
				t.Fatalf("%s accepted unsupported %q", profile, source)
			}
		}
	}
}

func TestParserLimits(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		for _, tc := range []struct{ name, unit, center, end string }{
			{"compound", "{", ";", "}"},
			{"declaration", "auto x;", ";", ""},
			{"unary", "!", "x;", ""},
			{"group", "(", "x", ")"},
			{"assignment", "x=", "x;", ""},
			{"conditional", "x?y:", "x;", ""},
			{"left fold", "x+", "x;", ""},
			{"postfix call", "", "x", "()"},
		} {
			t.Run(string(profile)+"/"+tc.name, func(t *testing.T) {
				makeSource := func(n int) string {
					source := "main() " + strings.Repeat(tc.unit, n) + tc.center + strings.Repeat(tc.end, n)
					if tc.name == "group" || tc.name == "postfix call" {
						source += ";"
					}
					return source
				}
				parseOK(t, profile, makeSource(ParserNestingLimit-1))
				parseError(t, profile, makeSource(ParserNestingLimit), CodeNestingLimit, "")
			})
		}
	}
}

type cancelAfterChecks struct {
	context.Context
	remaining int
}

func (c *cancelAfterChecks) Err() error {
	c.remaining--
	if c.remaining <= 0 {
		return context.Canceled
	}
	return nil
}

func TestParserCancellation(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		source := Source{"cancel.b", strings.Repeat("x;\n", 300)}
		tokens, err := Lex(nil, source, profile)
		if err != nil {
			t.Fatal(err)
		}
		ctx := &cancelAfterChecks{Context: context.Background(), remaining: 2}
		program, err := parseTokens(ctx, tokens, profile)
		d, ok := err.(*Diagnostic)
		if program != nil || !ok || d.Code != CodeCancelled || d.Phase != PhaseParse ||
			d.Position != (Position{Filename: source.Filename, Offset: 384, Line: 129, Column: 1}) {
			t.Fatalf("want positioned parser cancellation during token traversal; got %v, %v", program, err)
		}
	}
}

func TestParserDiagnosticPosition(t *testing.T) {
	source := Source{"pos.b", "main(){\r\n\t(1)=x;\r\n}"}
	_, err := Parse(nil, source, Thompson)
	d, ok := err.(*Diagnostic)
	if !ok || d.Phase != PhaseParse || d.Code != CodeLValue ||
		d.Position != (Position{"pos.b", 13, 2, 12}) {
		t.Fatalf("unexpected diagnostic: %v", err)
	}
}
