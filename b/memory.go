package b

import "context"

// workBudget is shared by memory operations, instruction dispatch
// and builtins. A failed charge leaves the spent count at the last accepted
// event. Each charge is also a cancellation checkpoint.
type workBudget struct {
	ctx   context.Context
	limit int64
	spent int64
}

func (w *workBudget) check(pos Position) error {
	if err := w.ctx.Err(); err != nil {
		return diagnostic(PhaseRuntime, CodeCancelled, pos, err.Error())
	}
	return nil
}

func (w *workBudget) charge(units int64, pos Position) error {
	if err := w.check(pos); err != nil {
		return err
	}
	if units > w.limit-w.spent {
		return diagnostic(PhaseRuntime, CodeStepLimit, pos, "work limit exceeded")
	}
	w.spent += units
	return nil
}

type memory struct {
	machine machineProfile
	words   []int64
	work    workBudget
	heapEnd int64
	stack   int64

	depth, maxDepth int64
	frame           *activeFrame

	heapEnabled bool
	live        map[int64]int64 // Base to allocated word count.
	free        *freeBlock      // Sorted by increasing base address.
}

type freeBlock struct {
	base, size int64
	next       *freeBlock
}

// On a budget failure during initialization, the returned memory retains the
// work already charged. Its word store is only usable on success.
func newMemory(layout *staticLayout, options Options) (*memory, error) {
	options, err := ResolveOptions(layout.profile, options)
	if err != nil {
		return nil, err
	}
	staticEnd := int64(len(layout.image)) + 1
	if staticEnd > options.MaxMemory {
		return nil, diagnostic(PhaseRuntime, CodeMemory, Position{}, "static layout exceeds memory budget")
	}
	m := &memory{
		machine:     layout.code.machine,
		work:        workBudget{ctx: options.Context, limit: options.MaxSteps},
		heapEnd:     staticEnd,
		stack:       options.MaxMemory,
		maxDepth:    options.MaxDepth,
		heapEnabled: layout.profile == Johnson,
	}
	if err := m.work.charge(options.MaxMemory, Position{}); err != nil {
		return m, err
	}
	if err := m.work.charge(staticEnd-1, Position{}); err != nil {
		return m, err
	}
	m.words = make([]int64, options.MaxMemory)
	copy(m.words[1:], layout.image)
	if m.heapEnabled {
		m.live = make(map[int64]int64)
	}
	return m, nil
}

func (m *memory) decodeAddress(word int64) int64 {
	mask := (uint64(1) << m.machine.addressBits) - 1
	return int64(uint64(word) & mask)
}

func (m *memory) checkAddress(address int64, pos Position) (int64, error) {
	if address <= 0 || address >= int64(len(m.words)) {
		return 0, diagnostic(PhaseRuntime, CodeAddress, pos, "word address outside memory")
	}
	return address, nil
}

// address checks a B pointer and returns the canonical host word index. When
// exposing this index to B as an &* result, normalize it as a word.
func (m *memory) address(pointer int64, pos Position) (int64, error) {
	return m.checkAddress(m.decodeAddress(pointer), pos)
}

func (m *memory) load(pointer int64, pos Position) (int64, error) {
	address, err := m.address(pointer, pos)
	if err != nil {
		return 0, err
	}
	return m.words[address], nil
}

func (m *memory) store(pointer, value int64, pos Position) error {
	address, err := m.address(pointer, pos)
	if err != nil {
		return err
	}
	m.words[address] = m.machine.normalize(value)
	return nil
}

func (m *memory) characterAddress(pointer, index int64, pos Position) (int64, int64, error) {
	slots := int64(m.machine.characterSlots)
	base := m.decodeAddress(pointer)
	offset := index / slots
	// Check the offset before addition, without wrapping out-of-range word
	// indexes into unrelated memory.
	if index < 0 || offset >= int64(len(m.words))-base {
		return 0, 0, diagnostic(PhaseRuntime, CodeAddress, pos, "character index outside memory")
	}
	address, err := m.checkAddress(base+offset, pos)
	return address, index % slots, err
}

func (m *memory) char(pointer, index int64, pos Position) (int64, error) {
	address, slot, err := m.characterAddress(pointer, index, pos)
	if err != nil {
		return 0, err
	}
	if err := m.work.charge(1, pos); err != nil {
		return 0, err
	}
	value := uint64(m.words[address]) >> m.machine.characterShift(slot)
	return int64(value & m.machine.characterMask()), nil
}

func (m *memory) lchar(pointer, index, value int64, pos Position) (int64, error) {
	address, slot, err := m.characterAddress(pointer, index, pos)
	if err != nil {
		return 0, err
	}
	if err := m.work.charge(1, pos); err != nil {
		return 0, err
	}
	m.words[address] = m.machine.setCharacter(m.words[address], slot, value)
	return m.machine.normalize(value), nil
}

type activeFrame struct {
	layout    *frameLayout
	base      int64
	arguments int64
	caller    *activeFrame
}

func (f *activeFrame) address(binding *Binding) int64 {
	offset := f.layout.offsets[binding]
	if binding.Kind == BindAuto {
		offset += f.arguments
	}
	return f.base + offset
}

// pushFrame takes already normalized arguments in source order. The copy
// gives the callee its own cells while preserving extras for pointer walks.
func (m *memory) pushFrame(layout *frameLayout, args []int64, pos Position) (*activeFrame, error) {
	if m.depth == m.maxDepth {
		return nil, diagnostic(PhaseRuntime, CodeDepthLimit, pos, "call depth limit exceeded")
	}
	arguments := max(layout.parameters, int64(len(args)))
	if arguments > m.stack-m.heapEnd-layout.autoWords {
		return nil, diagnostic(PhaseRuntime, CodeMemory, pos, "frame collides with static storage or heap")
	}
	size := arguments + layout.autoWords
	if err := m.work.charge(size+int64(len(layout.vectors)), pos); err != nil {
		return nil, err
	}
	base := m.stack - size
	copy(m.words[base:], args)
	clear(m.words[base+int64(len(args)) : m.stack])
	autoBase := base + arguments
	for i, vector := range layout.vectors {
		if i%1024 == 0 {
			if err := m.work.check(pos); err != nil {
				return nil, err
			}
		}
		m.words[autoBase+vector.cell] = m.machine.normalize(autoBase + vector.elements)
	}
	frame := &activeFrame{layout: layout, base: base, arguments: arguments, caller: m.frame}
	m.stack, m.frame = base, frame
	m.depth++
	return frame, nil
}

func (m *memory) popFrame() {
	frame := m.frame
	m.stack = frame.base + frame.arguments + frame.layout.autoWords
	m.frame = frame.caller
	m.depth--
}

func (m *memory) getvec(n int64, pos Position) (int64, error) {
	if !m.heapEnabled || n < 0 || n >= int64(len(m.words)) {
		return 0, diagnostic(PhaseRuntime, CodeMemory, pos, "invalid heap vector size")
	}
	size := n + 1
	for link := &m.free; *link != nil; link = &(*link).next {
		block := *link
		if err := m.work.charge(1, pos); err != nil {
			return 0, err
		}
		if block.size < size {
			continue
		}
		base := block.base
		if err := m.initializeHeap(base, size, pos); err != nil {
			return 0, err
		}
		if block.size == size {
			*link = block.next
		} else {
			block.base += size
			block.size -= size
		}
		return base, nil
	}
	if size > m.stack-m.heapEnd {
		return 0, diagnostic(PhaseRuntime, CodeMemory, pos, "heap vector collides with stack")
	}
	base := m.heapEnd
	if err := m.initializeHeap(base, size, pos); err != nil {
		return 0, err
	}
	m.heapEnd += size
	return base, nil
}

func (m *memory) initializeHeap(base, size int64, pos Position) error {
	if err := m.work.charge(size, pos); err != nil {
		return err
	}
	clear(m.words[base : base+size])
	m.live[base] = size
	return nil
}

func (m *memory) rlsevec(pointer, n int64, pos Position) (int64, error) {
	base := m.decodeAddress(pointer)
	released := base
	size, live := m.live[base]
	if !live || size-1 != n {
		return 0, diagnostic(PhaseRuntime, CodeFree, pos, "free requires a live heap vector base and original size")
	}
	link := &m.free
	var previous *freeBlock
	var previousLink **freeBlock
	for *link != nil {
		if err := m.work.charge(1, pos); err != nil {
			return 0, err
		}
		if (*link).base > base {
			break
		}
		previous, previousLink = *link, link
		link = &previous.next
	}
	if err := m.work.check(pos); err != nil {
		return 0, err
	}
	next := *link
	if previous != nil && previous.base+previous.size == base {
		base = previous.base
		size += previous.size
		link = previousLink
	}
	if next != nil && base+size == next.base {
		size += next.size
		next = next.next
	}
	delete(m.live, released)
	if base+size == m.heapEnd {
		m.heapEnd = base
		*link = next
	} else {
		*link = &freeBlock{base: base, size: size, next: next}
	}
	return 0, nil
}
