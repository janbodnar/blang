package b

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func resolveSource(t *testing.T, profile Profile, source string) (*Program, *Resolution) {
	t.Helper()
	program, err := Parse(nil, Source{Filename: "resolve.b", Text: source}, profile)
	if err != nil {
		t.Fatal(err)
	}
	result, err := Resolve(nil, program)
	if err != nil {
		t.Fatal(err)
	}
	return program, result
}

// An @ marker gives the expected error position. A missing marker expects a
// diagnostic without a source site.
func resolveError(t *testing.T, profile Profile, source string, code Code) {
	t.Helper()
	offset := strings.IndexByte(source, '@')
	program, err := Parse(nil, Source{Filename: "resolve.b", Text: strings.Replace(source, "@", "", 1)}, profile)
	if err != nil {
		t.Fatal(err)
	}
	result, err := Resolve(nil, program)
	var d *Diagnostic
	if result != nil || !errors.As(err, &d) || d.Phase != PhaseResolve || d.Code != code {
		t.Fatalf("want resolve %s, got %v", code, err)
	}
	want := Position{}
	if offset >= 0 {
		prefix := source[:offset]
		want = Position{Filename: "resolve.b", Offset: offset, Line: strings.Count(prefix, "\n") + 1, Column: offset - strings.LastIndexByte(prefix, '\n')}
	}
	if d.Position != want {
		t.Fatalf("diagnostic position = %#v, want %#v", d.Position, want)
	}
}

func usesOf(result *Resolution, name string) []*Binding {
	var uses []*Expression
	for expr := range result.Names {
		if expr.Token.Text == name {
			uses = append(uses, expr)
		}
	}
	sort.Slice(uses, func(i, j int) bool {
		return uses[i].Token.Position.Offset < uses[j].Token.Position.Offset
	})
	bindings := make([]*Binding, 0, len(uses))
	for _, expr := range uses {
		bindings = append(bindings, result.Names[expr])
	}
	return bindings
}

func wantUses(t *testing.T, result *Resolution, name string, want ...*Binding) {
	t.Helper()
	got := usesOf(result, name)
	if len(got) != len(want) {
		t.Fatalf("%s: got %d uses, want %d", name, len(got), len(want))
	}
	for i, binding := range got {
		if binding == nil || binding != want[i] {
			t.Fatalf("%s use %d = %#v, want %#v", name, i, binding, want[i])
		}
	}
}

func TestResolveThompsonSelfAndExtrn(t *testing.T) {
	// RESOLVE-SELF-T and RESOLVE-EXTRN-T.
	program, result := resolveSource(t, Thompson, `
printn(n,b) {
    extrn putchar;
    auto a;
    if (a=n/b) printn(a,b);
    putchar(n%b+'0');
}
main() { extrn printn; printn(123,10); }
`)
	printn := result.Externals["printn"]
	if printn.Definition != &program.Definitions[0] {
		t.Fatal("printn definition missing")
	}
	wantUses(t, result, "printn", printn, printn)
	wantUses(t, result, "putchar", result.Externals["putchar"])

	_, result = resolveSource(t, Thompson, "main() { &main; extrn main; (main)(); }")
	wantUses(t, result, "main", result.Entry, result.Entry)
	program, result = resolveSource(t, Thompson, "main() { auto main; main(); } f(f) f();")
	wantUses(t, result, "main", result.Functions[&program.Definitions[0]].Autos[0])
	wantUses(t, result, "f", result.Functions[&program.Definitions[1]].Parameters[0])
}

func TestResolveJohnsonFirstUse(t *testing.T) {
	// RESOLVE-FIRST-USE-J. A callable expression alone cannot imply external.
	for _, source := range []string{
		"main() f(1); f(x) return(x);",
		"main() f /* gap */ \n (1); f(x) return(x);",
		"main() { f(1); extrn f; (f)(2); } f(x) return(x);",
	} {
		_, result := resolveSource(t, Johnson, source)
		for _, binding := range usesOf(result, "f") {
			if binding != result.Externals["f"] {
				t.Fatalf("want external f for %q", source)
			}
		}
	}
	for _, source := range []string{
		"main() (@f)(1); f(x) return(x);",
		"main() (*@f)(1); f(x) return(x);",
		"main() @v[0](1); v[0];",
		"main() { @f; f(1); } f(x) return(x);",
	} {
		resolveError(t, Johnson, source, CodeUndefinedInternal)
	}
	program, result := resolveSource(t, Johnson, "main(p) { auto v[0], f; v[0](1); (f)(1); p(1); }")
	cells := result.Functions[&program.Definitions[0]]
	wantUses(t, result, "v", cells.Autos[0])
	wantUses(t, result, "f", cells.Autos[1])
	wantUses(t, result, "p", cells.Parameters[0])

	// Each first occurrence comes from a different child of an AST node.
	_, result = resolveSource(t, Johnson, "main() { f(0)+f; g(0)[g]; h(0) ? h : h; q(r(0),r); } f(x); g(x); h(x); q(x,y); r(x);")
	for name, count := range map[string]int{"f": 2, "g": 2, "h": 3, "q": 1, "r": 2} {
		want := make([]*Binding, count)
		for i := range want {
			want[i] = result.Externals[name]
		}
		wantUses(t, result, name, want...)
	}
}

func TestResolveScope(t *testing.T) {
	// SCOPE-ORDER, SCOPE-NESTED, SCOPE-FORWARD and DATA-LABEL-CELL.
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			source := "main(arg) { goto later; if (arg) { auto a,b; a=arg; extrn f; ; } else a=f(a); first: &later; later: later=first; goto later; } f(x) return(x); other() { later: goto later; }"
			program, result := resolveSource(t, profile, source)
			cells := result.Functions[&program.Definitions[0]]
			if len(cells.Parameters) != 1 || len(cells.Autos) != 2 || len(cells.Labels) != 2 {
				t.Fatalf("unexpected function cells: %#v", cells)
			}
			arg, a, b := cells.Parameters[0], cells.Autos[0], cells.Autos[1]
			first, later := cells.Labels[0], cells.Labels[1]
			otherLater := result.Functions[&program.Definitions[2]].Labels[0]
			if arg.Kind != BindParameter || arg.Name.Text != "arg" || a.Kind != BindAuto || a.Name.Text != "a" ||
				b.Kind != BindAuto || b.Name.Text != "b" || first.Kind != BindLabel || first.Name.Text != "first" ||
				later.Kind != BindLabel || later.Name.Text != "later" || later.Label.Label.Text != "later" ||
				later == otherLater || later.Name.Position.Offset != strings.Index(source, "later:") {
				t.Fatal("cells should follow declaration order and retain label identities per function")
			}
			wantUses(t, result, "a", a, a, a)
			wantUses(t, result, "arg", arg, arg)
			wantUses(t, result, "f", result.Externals["f"])
			wantUses(t, result, "later", later, later, later, later, otherLater)
			wantUses(t, result, "first", first)

			resolveError(t, profile, "main() { goto @missing; } other() missing: ;", CodeUndefinedInternal)
			resolveError(t, profile, "main() { x; auto @x; ; }", CodeRedeclaration)
			resolveError(t, profile, "main() { x; extrn @x; ; } x;", CodeRedeclaration)
			resolveError(t, profile, "main() if (x) auto @x; ;", CodeRedeclaration)
			resolveError(t, profile, "main() { if (0) { auto a; ; } auto @a; ; }", CodeRedeclaration)
		})
	}
}

func TestResolveConflictsAndUndefined(t *testing.T) {
	// SCOPE-COLLISIONS, RESOLVE-UNDEFINED, DIAG-CODES and DIAG-POSITION.
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			for _, source := range []string{
				"main(a,@a) ;",
				"main(a) { auto @a; ; }",
				"main(a) { extrn @a; ; } a;",
				"main(a) @a: ;",
				"main() { auto x,@x; ; }",
				"main() { extrn x; extrn @x; ; } x;",
				"main() { extrn x; auto @x; ; } x;",
				"main() { auto x; @x: ; }",
				"main() { x: ; @x: ; }",
				"main() { x: ; extrn @x; ; } x;",
				"main() { extrn x; @x: ; } x;",
				"main() ; x; @x() ;",
			} {
				resolveError(t, profile, source, CodeRedeclaration)
			}
			resolveError(t, profile, "main() { extrn @missing; ; }", CodeUndefinedExternal)
			resolveError(t, profile, "p @missing; main() ;", CodeUndefinedExternal)
			resolveError(t, profile, "main() { @a; b; }", CodeUndefinedInternal)
			program, err := Parse(nil, Source{"resolve.b", "main() {\r\n\tmissing;\r\n}"}, profile)
			if err != nil {
				t.Fatal(err)
			}
			_, err = Resolve(nil, program)
			var d *Diagnostic
			if !errors.As(err, &d) || d.Code != CodeUndefinedInternal ||
				d.Position != (Position{Filename: "resolve.b", Offset: 11, Line: 2, Column: 9}) {
				t.Fatalf("want resolve error at resolve.b:2:9, got %v", err)
			}
		})
	}
	resolveError(t, Thompson, "main() @f(); f() ;", CodeUndefinedInternal)
	resolveError(t, Thompson, "main() { extrn f; f(); } g() @f(); f() ;", CodeUndefinedInternal)
	resolveError(t, Thompson, "main() { main(); auto @main; ; }", CodeRedeclaration)
	resolveError(t, Thompson, "main() @main: ;", CodeRedeclaration)
	resolveError(t, Thompson, "main() { main(); extrn main; extrn @main; ; }", CodeRedeclaration)
	resolveError(t, Johnson, "main() @missing();", CodeUndefinedExternal)
	resolveError(t, Johnson, "main() { f(); @f: ; } f() ;", CodeRedeclaration)
	resolveError(t, Johnson, "main() { f(); auto @f; ; } f() ;", CodeRedeclaration)
	resolveError(t, Johnson, "main() { f(); extrn f; extrn @f; ; } f() ;", CodeRedeclaration)
}

func TestResolveInitializerBindings(t *testing.T) {
	// DATA-FORWARD and DATA-FUNCTION-CELL: these symbols denote cells.
	for _, profile := range []Profile{Thompson, Johnson} {
		program, result := resolveSource(t, profile, "p f; v[] p,char,7; main() { extrn p; (*p)(1); } f(x) return(x);")
		p, v := &program.Definitions[0], &program.Definitions[1]
		for token, name := range map[*Token]string{
			&p.Initializers[0]: "f",
			&v.Initializers[0]: "p",
			&v.Initializers[1]: "char",
		} {
			want := result.Externals[name]
			if want == nil || want.Kind != BindExternal || result.Initializers[token] != want {
				t.Fatalf("%s initializer did not resolve to its external cell", name)
			}
		}
		if len(result.Initializers) != 3 {
			t.Fatal("only name initializers should have bindings")
		}
		wantUses(t, result, "p", result.Externals["p"])
	}
}

func TestResolveBuiltinsAndEntry(t *testing.T) {
	// RESOLVE-BUILTIN, RESOLVE-EXCLUDED and ENTRY-POINT.
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			program, result := resolveSource(t, profile, "main() { extrn char, printf, exit; char(1,2); printf(); exit(); } char(s,i) return(i); printf() ; exit() ; f(putchar) putchar();")
			for i, name := range []string{"char", "printf", "exit"} {
				binding := result.Externals[name]
				if binding == nil || binding.Definition != &program.Definitions[i+1] {
					t.Fatalf("user definition did not replace %s", name)
				}
				wantUses(t, result, name, binding)
			}
			wantUses(t, result, "putchar", result.Functions[&program.Definitions[4]].Parameters[0])
			if result.Entry != result.Externals["main"] || result.Entry.Definition != &program.Definitions[0] {
				t.Fatal("wrong entry point")
			}

			_, result = resolveSource(t, profile, "main() ;")
			var builtins []string
			for name, binding := range result.Externals {
				if binding.Definition == nil {
					builtins = append(builtins, name)
				}
			}
			sort.Strings(builtins)
			want := []string{"char", "exit", "getchar", "lchar", "printf", "putchar"}
			if profile == Johnson {
				want = []string{"char", "exit", "getchar", "getvec", "lchar", "printf", "putchar", "rlsevec"}
			}
			if !reflect.DeepEqual(builtins, want) {
				t.Fatalf("builtin cells = %v, want %v", builtins, want)
			}
			for _, name := range []string{"getstr", "putstr", "charb", "argv", "nargs", "open", "bcd"} {
				resolveError(t, profile, "main() { extrn @"+name+"; ; }", CodeUndefinedExternal)
				resolveSource(t, profile, "main() { extrn "+name+"; "+name+"(); } "+name+"() ;")
			}
			resolveError(t, profile, "f() ;", CodeEntry)
			for _, source := range []string{"@main;", "@main 1;", "@main f; f() ;", "@main \"f\";", "@main[1] 0;"} {
				resolveError(t, profile, source, CodeEntry)
			}
		})
	}
	resolveError(t, Thompson, "main() { extrn @getvec; ; }", CodeUndefinedExternal)
	resolveError(t, Johnson, "@main 51539607553;", CodeEntry) // Within the range but off-stride.
	resolveSource(t, Thompson, "main 49152;")
	resolveSource(t, Thompson, "main 49152,0;")
	resolveSource(t, Johnson, "main 51539607552;")
}

func TestResolveJohnsonExternalCollision(t *testing.T) {
	// RESOLVE-COLLISION-WARN. Builtin names and the first source occurrence
	// of each distinct symbol determine group membership and location.
	source := "main() { extrn PRINTF, abcdef1; printf(); abcdef1(); }\n" +
		"abcdef2() ; PRINTF() ; abcdef1() ; AbCdEf3() ;"
	program, result := resolveSource(t, Johnson, source)
	if len(result.Warnings) != 2 {
		t.Fatalf("warnings = %v", result.Warnings)
	}
	for i, want := range []struct {
		name, members string
	}{
		{"PRINTF", "printf, PRINTF"},
		{"AbCdEf3", "abcdef1, abcdef2, AbCdEf3"},
	} {
		warning := result.Warnings[i]
		offset := strings.Index(source, want.name)
		if warning.Phase != PhaseResolve || warning.Code != CodeExternalCollision ||
			warning.Filename != "resolve.b" || warning.Offset != offset ||
			!strings.Contains(warning.Message, want.members) {
			t.Fatalf("warning %d = %v", i, warning)
		}
	}
	wantUses(t, result, "printf", result.Externals["printf"])
	if result.Externals["PRINTF"].Definition == nil ||
		result.Externals["printf"].Definition != nil ||
		result.Externals["abcdef1"] == result.Externals["abcdef2"] {
		t.Fatal("colliding externals must retain separate cells")
	}
	for range 10 {
		again, err := Resolve(nil, program)
		if err != nil || !reflect.DeepEqual(result.Warnings, again.Warnings) {
			t.Fatalf("warning order or positions changed: %v, %v", again, err)
		}
	}
	_, result = resolveSource(t, Thompson, "main() { extrn PRINTF; PRINTF(); } PRINTF() ;")
	if len(result.Warnings) != 0 {
		t.Fatalf("Thompson warnings = %v", result.Warnings)
	}
	_, result = resolveSource(t, Johnson, "main() { auto PRINTF; PRINTF(); }")
	if len(result.Warnings) != 0 {
		t.Fatalf("local names should not trigger loader warnings: %v", result.Warnings)
	}
}

func TestResolveCancellation(t *testing.T) {
	// CANCEL-COMPILE. Cancel before collecting externals and during traversal.
	for _, profile := range []Profile{Thompson, Johnson} {
		program, err := Parse(nil, Source{"resolve.b", "main() {\n" + strings.Repeat("0;\n", 300) + "}"}, profile)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		for _, ctx := range []context.Context{ctx, &cancelAfterChecks{Context: context.Background(), remaining: 100}} {
			result, err := Resolve(ctx, program)
			var d *Diagnostic
			if result != nil || !errors.As(err, &d) || d.Phase != PhaseResolve ||
				d.Code != CodeCancelled || d.Filename != "resolve.b" {
				t.Fatalf("want positioned resolver cancellation, got %v", err)
			}
		}
	}
}
