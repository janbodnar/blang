package b

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func layoutSource(t *testing.T, profile Profile, source string) (*staticLayout, *Resolution) {
	t.Helper()
	program, resolved := resolveSource(t, profile, source)
	layout, err := buildLayout(nil, program, resolved)
	if err != nil {
		t.Fatal(err)
	}
	return layout, resolved
}

func TestStaticLayout(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			source := `p f; z; v[3] p, 2, "a", 4, 5; empty[];
				s "a"; main() { dest: ; } f() { dest: ; } char() ;`
			if profile == Thompson {
				source += " seq 1, p, 3;"
			}
			layout, resolved := layoutSource(t, profile, source)
			address := func(name string) int64 { return layout.addresses[resolved.Externals[name]] }
			word := func(addr int64) int64 { return layout.image[addr-1] }

			// DATA-STATIC-ORDER: chosen ordering. Overridden char is
			// placed as a user function. Equal strings occupy distinct cells.
			builtins := []string{"exit", "getchar", "lchar", "printf", "putchar"}
			if profile == Johnson {
				builtins = []string{"exit", "getchar", "getvec", "lchar", "printf", "putchar", "rlsevec"}
			}
			for i, name := range builtins {
				if got := address(name); got != int64(i+3) {
					t.Errorf("%s at %d, want %d", name, got, i+3)
				}
				target, ok := layout.code.lookup(word(address(name)))
				if !ok || target.binding != resolved.Externals[name] || target.owner != nil {
					t.Fatalf("invalid builtin registry target %s: %+v", name, target)
				}
			}
			p := int64(len(builtins) + 3)
			if address("p") != p || address("z") != p+1 || address("v") != p+2 ||
				address("empty") != p+8 || word(address("z")) != 0 {
				t.Fatal("external cells were not placed or initialized in source order")
			}
			v := address("v")
			if word(v) != v+1 || !slices.Equal(layout.image[v:v+5], []int64{p, 2, 1, 4, 5}) {
				t.Fatalf("wrong vector pointer or contents at %d: %v", v, layout.image)
			}
			empty := address("empty")
			wantS := empty + 1
			if profile == Johnson {
				wantS++
				if word(empty+1) != 0 {
					t.Fatal("empty Johnson vector element is not zero")
				}
			}
			if word(empty) != empty+1 || address("s") != wantS || word(wantS) != 2 {
				t.Fatal("empty vector size or string initializer is wrong")
			}
			// DATA-FUNCTION-CELL: forward name ivals resolve to a
			// function's data cell. Its stored value is a distinct token.
			f := address("f")
			target, ok := layout.code.lookup(word(f))
			if word(p) != f || word(f) == f || !ok || target.owner != resolved.Externals["f"].Definition {
				t.Fatal("name ival did not identify function cell")
			}
			last := address("char")
			if profile == Thompson {
				last += 3
				seq := address("seq")
				if seq != address("char")+1 || !slices.Equal(layout.image[seq-1:seq+2], []int64{1, p, 3}) {
					t.Fatal("Thompson sequence must begin at its cell")
				}
			}
			for i, name := range []string{"main", "f"} {
				owner := resolved.Externals[name].Definition
				label := resolved.Functions[owner].Labels[0]
				addr := layout.addresses[label]
				target, ok := layout.code.lookup(word(addr))
				if addr != last+int64(i)+1 || !ok || target.owner != owner || target.binding != label {
					t.Fatal("label cell or owning function is wrong")
				}
			}
		})
	}
}

func TestVectorLengths(t *testing.T) {
	tests := []struct {
		profile                 Profile
		auto                    string
		ext, frame, emptyOffset int64
	}{
		{Thompson, "auto v 10, empty 0;", 3, 12, 12},
		{Johnson, "auto v[10], empty[0];", 4, 14, 13},
	}
	for _, test := range tests {
		t.Run(string(test.profile), func(t *testing.T) {
			layout, r := layoutSource(t, test.profile, "v[3] 1,2; z; main() { "+test.auto+" ; }")
			v := layout.addresses[r.Externals["v"]]
			z := layout.addresses[r.Externals["z"]]
			if z-v-1 != test.ext || !slices.Equal(layout.image[v:z-1], append([]int64{1, 2}, make([]int64, test.ext-2)...)) {
				t.Fatal("external vector extent or zero tail is wrong")
			}
			def := r.Entry.Definition
			m := testMemory(t, layout, Options{MaxMemory: 100})
			frame, err := m.pushFrame(layout.frames[def], nil, Position{})
			if err != nil {
				t.Fatal(err)
			}
			autos := r.Functions[def].Autos
			if int64(len(m.words))-frame.base != test.frame ||
				loadWord(t, m, frame.address(autos[0])) != frame.base+2 ||
				loadWord(t, m, frame.address(autos[1])) != frame.base+test.emptyOffset {
				t.Fatal("auto vector pointer cells and data have incorrect extents")
			}
		})
	}
}

func TestStringConstantPositions(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			auto := `auto a "d";`
			extra := int64(0)
			if profile == Johnson {
				auto = `auto a["d"];`
				extra = 1
			}
			layout, r := layoutSource(t, profile, `v[""]; main() { extrn f; switch("b") {
				case "c": `+auto+` ; case "c": f("e", "f"); } } f(a,b) ;`)
			want := []string{"", "b", "c", "d", "c", "e", "f"}
			if len(r.strings) != len(want) {
				t.Fatalf("got %d strings, want %d", len(r.strings), len(want))
			}
			for i, token := range r.strings {
				if token.Characters != want[i] || layout.constant(token) != int64(i+1) {
					t.Errorf("string %d: got %q at %d", i, token.Characters, layout.constant(token))
				}
			}
			v := layout.addresses[r.Externals["v"]]
			main := layout.addresses[r.Entry]
			if main-v != 2+extra || layout.frames[r.Entry.Definition].autoWords != 5+extra {
				t.Fatal("string addresses were not evaluated as vector extents")
			}
		})
	}
}

func TestLayoutErrors(t *testing.T) {
	for _, test := range []struct {
		profile Profile
		source  string
		marker  string
		code    Code
	}{
		{Thompson, "v[65535]; main() ;", "65535", CodeExtent},
		{Johnson, "main() { auto a[68719476735]; ; }", "68719476735", CodeExtent},
		{Johnson, "v[262143]; main() ;", "v", CodeMemory},
		{Johnson, "main() { auto a[262143]; ; }", "262143", CodeMemory},
		// A Thompson string address in the signed upper half can be a
		// pointer but cannot serve as a nonnegative vector extent.
		{Thompson, `padding "` + strings.Repeat("x", 65534) + `"; v[""]; main() ;`, `""`, CodeExtent},
	} {
		t.Run(fmt.Sprintf("%s/%s/%s", test.profile, test.code, test.marker), func(t *testing.T) {
			program, r := resolveSource(t, test.profile, test.source)
			pos := strings.Index(test.source, test.marker)
			layout, err := buildLayout(nil, program, r)
			expectDiagnostic(t, err, PhaseCompile, test.code,
				Position{Filename: "resolve.b", Offset: pos, Line: 1, Column: pos + 1})
			if layout != nil {
				t.Fatal("failed layout returned an image")
			}
		})
	}
	program, r := resolveSource(t, Thompson, "main() ;")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := buildLayout(ctx, program, r)
	expectDiagnostic(t, err, PhaseCompile, CodeCancelled, Position{})
}

func TestCodeRegistry(t *testing.T) {
	for _, test := range []struct {
		profile           Profile
		count             int
		first, last, step int64
	}{
		{Thompson, 16384, -16384, -1, 1},
		{Johnson, 65536, -17179869184, -262144, 262144},
	} {
		t.Run(string(test.profile), func(t *testing.T) {
			p, _ := test.profile.machine()
			reg := codeRegistry{machine: p}
			binding := &Binding{}
			if _, ok := reg.lookup(test.first); ok {
				t.Fatal("unregistered token accepted")
			}
			for i := 0; i < test.count; i++ {
				if err := reg.register(binding, nil); err != nil {
					t.Fatal(err)
				}
			}
			if reg.token(0) != test.first || reg.token(1)-reg.token(0) != test.step || reg.token(test.count-1) != test.last {
				t.Fatal("wrong code token bounds or stride")
			}
			if target, ok := reg.lookup(test.last); !ok || target.binding != binding {
				t.Fatal("registered numeric token was not found")
			}
			if _, ok := reg.lookup(test.first - 1); ok {
				t.Fatal("pattern below registry base accepted")
			}
			if test.profile == Johnson {
				if _, ok := reg.lookup(test.first + 1); ok {
					t.Fatal("misaligned Johnson token accepted")
				}
			}
			expectDiagnostic(t, reg.register(binding, nil), PhaseCompile, CodeCodeLimit, Position{})
		})
	}
}
