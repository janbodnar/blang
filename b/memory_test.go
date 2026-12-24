package b

import (
	"context"
	"math"
	"slices"
	"testing"
)

func testMemory(t *testing.T, layout *staticLayout, options Options) *memory {
	t.Helper()
	m, err := newMemory(layout, options)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func loadWord(t *testing.T, m *memory, pointer int64) int64 {
	t.Helper()
	word, err := m.load(pointer, Position{})
	if err != nil {
		t.Fatal(err)
	}
	return word
}

func storeWord(t *testing.T, m *memory, pointer, value int64) {
	t.Helper()
	if err := m.store(pointer, value, Position{}); err != nil {
		t.Fatal(err)
	}
}

func TestAddressDecoding(t *testing.T) {
	// ADDRESS-DECODE/IDENTITY/INVALID, including chosen address caps.
	for _, test := range []struct {
		profile                    Profile
		pointer, address, capacity int64
	}{
		{Thompson, -25536, 40000, 49152},
		{Johnson, 5<<18 | 40000, 40000, 262144},
	} {
		t.Run(string(test.profile), func(t *testing.T) {
			layout, _ := layoutSource(t, test.profile, "main() ;")
			m := testMemory(t, layout, Options{})
			pos := Position{Line: 3, Column: 1}
			addr, err := m.address(test.pointer, pos)
			if err != nil || addr != test.address {
				t.Fatalf("decoded pointer = %d, %v", addr, err)
			}
			storeWord(t, m, test.pointer, 73)
			if loadWord(t, m, addr) != 73 || loadWord(t, m, test.pointer) != 73 {
				t.Fatal("data address and pointer do not identify the same word")
			}
			for _, pointer := range []int64{0, test.capacity} {
				_, err := m.load(pointer, pos)
				expectDiagnostic(t, err, PhaseRuntime, CodeAddress, pos)
			}
			storeWord(t, m, test.capacity-1, 21)
		})
	}
}

func TestStringLayoutAndAccess(t *testing.T) {
	for _, test := range []struct {
		profile  Profile
		slots    int64
		boundary string
		words    []int64
		mask     int64
	}{
		{Thompson, 2, "ab", []int64{0x0400, 0x6104, 0x6162, 0x0400, 0x6104}, 255},
		{Johnson, 4, "abcd", []int64{4 << 27, 'a'<<27 | 4<<18, 'a'<<27 | 'b'<<18 | 'c'<<9 | 'd', 4 << 27, 'a'<<27 | 4<<18}, 511},
	} {
		t.Run(string(test.profile), func(t *testing.T) {
			layout, r := layoutSource(t, test.profile, `empty ""; a "a"; b "`+test.boundary+`"; same "a"; c 'a'; main() ;`)
			m := testMemory(t, layout, Options{MaxMemory: 40})
			if !slices.Equal(m.words[1:6], test.words) {
				t.Fatalf("STRING-LAYOUT got %v, want %v", m.words[1:6], test.words)
			}
			a := loadWord(t, m, layout.addresses[r.Externals["a"]])
			b := loadWord(t, m, layout.addresses[r.Externals["b"]])
			c := loadWord(t, m, layout.addresses[r.Externals["c"]])
			if a != 2 || b != 3 || c != 'a' {
				t.Fatal("CHAR-PACK: constant differs from right-adjusted 'a' or string address is wrong")
			}
			same := loadWord(t, m, layout.addresses[r.Externals["same"]])
			pos := Position{Filename: "mem.b", Line: 2, Column: 3}
			char := func(base, index int64) int64 {
				t.Helper()
				got, err := m.char(base, index, pos)
				if err != nil {
					t.Fatal(err)
				}
				return got
			}
			if char(b, test.slots-1) != int64(test.boundary[len(test.boundary)-1]) ||
				char(b, test.slots) != 4 || char(b, test.slots+1) != 0 {
				t.Fatal("CHAR-ACCESS: incorrect last slot, boundary EOT or padding")
			}
			// STRING-MUTABLE/LCHAR-RETURN: access can continue past EOT,
			// and packed storage masks only the addressed character.
			if result, err := m.lchar(b, test.slots+1, 1024+test.mask, pos); err != nil || result != 1024+test.mask ||
				char(b, test.slots+1) != test.mask || char(b, test.slots) != 4 {
				t.Fatalf("lchar returned %d, %v or changed the wrong slot", result, err)
			}
			storeWord(t, m, a, 0)
			if char(a, 0) != 0 || char(same, 0) != 'a' {
				t.Fatal("mutating one literal affected a distinct occurrence")
			}
			for _, index := range []int64{-1, 2 * test.slots, math.MaxInt64} {
				_, err := m.char(39, index, pos)
				expectDiagnostic(t, err, PhaseRuntime, CodeAddress, pos)
			}
			_, err := m.char(0, 0, pos)
			expectDiagnostic(t, err, PhaseRuntime, CodeAddress, pos)
		})
	}
}

func TestFrameMemory(t *testing.T) {
	for _, profile := range []Profile{Thompson, Johnson} {
		t.Run(string(profile), func(t *testing.T) {
			auto := "auto s, v 2, w 1;"
			firstLength := int64(2)
			if profile == Johnson {
				auto = "auto s, v[2], w[1];"
				firstLength = 3
			}
			layout, r := layoutSource(t, profile, "main(a,b) { goto ready; "+auto+" ready: ; }")
			def := r.Entry.Definition
			cells := r.Functions[def]
			plan := layout.frames[def]
			position := Position{Line: 4, Column: 6}
			m := testMemory(t, layout, Options{MaxMemory: 60, MaxDepth: 2})
			expectedStack := m.stack
			args := []int64{11, 22, 33}
			f, err := m.pushFrame(plan, args, position)
			if err != nil {
				t.Fatal(err)
			}
			// FRAME-ARGS and FRAME-LAYOUT. Chosen frame placement
			// preserves the documented argument order and call-by-value.
			a := f.address(cells.Parameters[0])
			for i, value := range args {
				if loadWord(t, m, a+int64(i)) != value {
					t.Fatalf("argument %d lost", i)
				}
			}
			if f.address(cells.Parameters[1]) != a+1 || f.address(cells.Autos[0]) != a+3 {
				t.Fatal("frame slots are not in source order")
			}
			storeWord(t, m, a, 99)
			if args[0] != 11 {
				t.Fatal("argument cell aliases host argument")
			}
			// FRAME-GOTO-INIT checks the frame at entry, before executing
			// any declaration or goto. Control transfer is tested later.
			v := loadWord(t, m, f.address(cells.Autos[1]))
			w := loadWord(t, m, f.address(cells.Autos[2]))
			if v != a+6 || w != v+firstLength || loadWord(t, m, v) != 0 {
				t.Fatal("vector auto was not initialized at frame entry")
			}
			storeWord(t, m, v+firstLength-1, 42)
			label := cells.Labels[0]
			labelAddress := layout.addresses[label]
			storeWord(t, m, labelAddress, 72)
			inner, err := m.pushFrame(plan, []int64{5}, position)
			if err != nil {
				t.Fatal(err)
			}
			if inner.base >= f.base || loadWord(t, m, inner.address(cells.Parameters[1])) != 0 ||
				loadWord(t, m, v+firstLength-1) != 42 || loadWord(t, m, labelAddress) != 72 {
				t.Fatal("nested frame overwrote caller or changed static label state")
			}
			_, err = m.pushFrame(plan, nil, position)
			expectDiagnostic(t, err, PhaseRuntime, CodeDepthLimit, position)
			storeWord(t, m, inner.address(cells.Autos[0]), 8)
			m.popFrame()
			reused, err := m.pushFrame(plan, nil, position)
			if err != nil || reused.base != inner.base || loadWord(t, m, reused.address(cells.Autos[0])) != 0 {
				t.Fatalf("reused frame not cleared: %v", err)
			}
			m.popFrame()
			m.popFrame()
			if m.stack != expectedStack || m.depth != 0 {
				t.Fatal("stack was not released")
			}
			fresh := testMemory(t, layout, Options{MaxMemory: 60})
			if loadWord(t, fresh, labelAddress) == 72 {
				t.Fatal("run state leaked into static image")
			}
		})
	}
}

func allocateVector(t *testing.T, m *memory, n, want int64) {
	t.Helper()
	base, err := m.getvec(n, Position{})
	if base != want || err != nil {
		t.Fatalf("getvec(%d) = %d, %v; want %d", n, base, err, want)
	}
}

func releaseVector(t *testing.T, m *memory, pointer, n int64) {
	t.Helper()
	result, err := m.rlsevec(pointer, n, Position{})
	if result != 0 || err != nil {
		t.Fatalf("rlsevec(%d, %d) = %d, %v", pointer, n, result, err)
	}
}

func TestHeapReuseAndFree(t *testing.T) {
	layout, _ := layoutSource(t, Johnson, "main() ;")
	m := testMemory(t, layout, Options{MaxMemory: 40})
	base := m.heapEnd
	// HEAP-SIZE and HEAP-REUSE: documented inclusive extent, chosen
	// first-fit splitting/coalescing and initialization on reuse.
	allocateVector(t, m, 2, base)
	allocateVector(t, m, 1, base+3)
	allocateVector(t, m, 2, base+5)
	allocateVector(t, m, 0, base+8)
	storeWord(t, m, base+2, 102)
	storeWord(t, m, base+8, 77)
	releaseVector(t, m, base+5, 2)
	releaseVector(t, m, base, 2)
	allocateVector(t, m, 0, base)
	allocateVector(t, m, 1, base+1)
	if loadWord(t, m, base+2) != 0 {
		t.Fatal("reused words were not cleared")
	}
	releaseVector(t, m, base+1, 1)
	releaseVector(t, m, base+3, 1) // Coalesces both neighbors.
	allocateVector(t, m, 6, base+1)
	if loadWord(t, m, base+8) != 77 {
		t.Fatal("unrelated live allocation changed")
	}
	pos := Position{Filename: "alloc.b", Line: 3, Column: 4}
	for _, bad := range [][2]int64{{base + 1, 5}, {base + 2, 6}, {base + 1, -1}, {base - 1, 0}, {0, 0}} {
		_, err := m.rlsevec(bad[0], bad[1], pos)
		expectDiagnostic(t, err, PhaseRuntime, CodeFree, pos)
	}
	releaseVector(t, m, base+1, 6)
	_, err := m.rlsevec(base+1, 6, pos)
	expectDiagnostic(t, err, PhaseRuntime, CodeFree, pos)
	releaseVector(t, m, base+8|2<<18, 0) // Johnson address decoding.
	if m.heapEnd != base+1 || m.free != nil {
		t.Fatal("heap did not reclaim the coalesced top")
	}
	releaseVector(t, m, base, 0)
	if m.heapEnd != base {
		t.Fatal("empty heap did not return to its original base")
	}
	for _, n := range []int64{-1, math.MaxInt64, 40} {
		_, err := m.getvec(n, pos)
		expectDiagnostic(t, err, PhaseRuntime, CodeMemory, pos)
	}
}

func TestMemoryAndWorkLimits(t *testing.T) {
	layout, r := layoutSource(t, Johnson, "main(a,b) ;")
	plan := layout.frames[r.Entry.Definition]
	staticWords := int64(len(layout.image))
	pos := Position{Line: 2, Column: 1}
	_, err := newMemory(layout, Options{MaxMemory: staticWords})
	expectDiagnostic(t, err, PhaseRuntime, CodeMemory, Position{})
	capacity := staticWords + 6
	_, err = newMemory(layout, Options{MaxMemory: capacity, MaxSteps: capacity + staticWords - 1})
	expectDiagnostic(t, err, PhaseRuntime, CodeStepLimit, Position{})
	m := testMemory(t, layout, Options{MaxMemory: capacity, MaxSteps: capacity + staticWords + 5})
	base := m.heapEnd
	allocateVector(t, m, 2, base)
	if _, err := m.pushFrame(plan, nil, pos); err != nil {
		t.Fatal(err)
	}
	if m.heapEnd != m.stack || m.work.spent != m.work.limit {
		t.Fatal("exact memory and work limits should be allowed")
	}
	_, err = m.getvec(0, pos)
	expectDiagnostic(t, err, PhaseRuntime, CodeMemory, pos)
	_, err = m.pushFrame(plan, nil, pos)
	expectDiagnostic(t, err, PhaseRuntime, CodeMemory, pos)
	m.popFrame()
	_, err = m.getvec(0, pos)
	expectDiagnostic(t, err, PhaseRuntime, CodeStepLimit, pos)
	if m.heapEnd != base+3 || len(m.live) != 1 {
		t.Fatal("failed allocation changed the heap")
	}
	// The free-list scan is charged separately from initialization.
	m = testMemory(t, layout, Options{MaxMemory: capacity, MaxSteps: capacity + staticWords + 5})
	allocateVector(t, m, 1, base)
	allocateVector(t, m, 0, base+2)
	releaseVector(t, m, base, 1)
	_, err = m.getvec(1, pos)
	expectDiagnostic(t, err, PhaseRuntime, CodeStepLimit, pos)
	if m.work.spent != m.work.limit-1 || m.free.base != base || m.free.size != 2 || len(m.live) != 1 {
		t.Fatal("inspection must count without consuming the uninitialized block")
	}
}

func TestHeapScanCancellation(t *testing.T) {
	layout, _ := layoutSource(t, Johnson, "main() ;")
	m := testMemory(t, layout, Options{MaxMemory: 40})
	base := m.heapEnd
	for i := int64(0); i < 7; i++ {
		allocateVector(t, m, 0, base+i)
	}
	for i := int64(0); i < 6; i += 2 {
		releaseVector(t, m, base+i, 0)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m.work.ctx = &checkpointContext{Context: ctx, cancel: cancel}
	before := m.work.spent
	pos := Position{Line: 3, Column: 2}
	_, err := m.getvec(1, pos)
	expectDiagnostic(t, err, PhaseRuntime, CodeCancelled, pos)
	if m.work.spent != before+2 || m.heapEnd != base+7 || m.free.base != base || len(m.live) != 4 {
		t.Fatal("cancellation during third inspection changed free or live blocks")
	}
}

func TestMemoryCancellation(t *testing.T) {
	layout, _ := layoutSource(t, Johnson, "main() ;")
	ctx, cancel := context.WithCancel(context.Background())
	m := testMemory(t, layout, Options{Context: ctx, MaxMemory: 25})
	cancel()
	pos := Position{Filename: "mem.b", Line: 3, Column: 5}
	_, err := m.getvec(0, pos)
	expectDiagnostic(t, err, PhaseRuntime, CodeCancelled, pos)
	_, err = newMemory(layout, Options{Context: ctx})
	expectDiagnostic(t, err, PhaseRuntime, CodeCancelled, Position{})
}
