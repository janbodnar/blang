package b

import "io"

// Statistics records accepted work and observable effects, including on failure.
type Statistics struct {
	WorkUnits   int64 `json:"workUnits"`
	PeakDepth   int64 `json:"peakDepth"`
	OutputBytes int64 `json:"outputBytes"`
}

// Result holds a normal entry return value and the statistics recorded up to
// completion or failure. Program output is written to the caller's writer.
type Result struct {
	Value      int64      `json:"value"`
	Statistics Statistics `json:"statistics"`
}

type continuation struct {
	fn *compiledFunction
	pc int
}

type vm struct {
	program *Executable
	memory  *memory
	fn      *compiledFunction
	pc      int
	values  []int64
	callers []continuation

	input      io.Reader
	inputError error
	output     io.Writer
	maxOutput  int64
	stats      Statistics
}

// Run executes a compiled program against fresh memory. A nil input is empty
// and a nil output discards bytes while still applying the output budget.
func Run(program *Executable, input io.Reader, output io.Writer, options Options) (Result, error) {
	if program == nil || program.layout == nil {
		return Result{}, diagnostic(PhaseHost, CodeUsage, Position{}, "expected a compiled program")
	}
	options, err := ResolveOptions(program.layout.profile, options)
	if err != nil {
		return Result{}, err
	}
	memory, err := newMemory(program.layout, options)
	if err != nil {
		var result Result
		if memory != nil {
			result.Statistics.WorkUnits = memory.work.spent
		}
		return result, err
	}
	if output == nil {
		output = io.Discard
	}
	machine := vm{
		program: program, memory: memory,
		input: input, output: output, maxOutput: options.MaxOutput,
	}
	value, err := machine.execute()
	machine.stats.WorkUnits = memory.work.spent
	return Result{Value: value, Statistics: machine.stats}, err
}

func (v *vm) execute() (int64, error) {
	entry := v.program.entry
	pos := entry.Name.Position
	word, err := v.memory.load(v.program.layout.addresses[entry], pos)
	if err != nil {
		return 0, err
	}
	target, ok := v.program.layout.code.lookup(word)
	if !ok || target.binding.Kind == BindLabel {
		return 0, diagnostic(PhaseRuntime, CodeEntry, pos, "main does not hold a callable value")
	}
	if err := v.invoke(target, nil, pos); err != nil {
		return 0, err
	}
	for v.fn != nil {
		ins := v.fn.code[v.pc]
		if err := v.memory.work.charge(1, ins.pos); err != nil {
			return 0, err
		}
		v.pc++
		if err := v.step(ins); err != nil {
			return 0, err
		}
	}
	return v.pop(), nil
}

func (v *vm) push(value int64) {
	v.values = append(v.values, value)
}

func (v *vm) pop() int64 {
	last := len(v.values) - 1
	word := v.values[last]
	v.values = v.values[:last]
	return word
}

func (v *vm) step(ins instruction) error {
	m := v.memory
	pos := ins.pos
	switch ins.op {
	case opPush:
		v.push(ins.word)
	case opLocal:
		v.push(m.machine.normalize(m.frame.address(ins.binding)))
	case opAddress:
		address, err := m.address(v.pop(), pos)
		if err != nil {
			return err
		}
		v.push(m.machine.normalize(address))
	case opLoad:
		word, err := m.load(v.pop(), pos)
		if err != nil {
			return err
		}
		v.push(word)
	case opStore:
		word, pointer := v.pop(), v.pop()
		if err := m.store(pointer, word, pos); err != nil {
			return err
		}
		v.push(word)
	case opDup:
		v.push(v.values[len(v.values)-1])
	case opDrop:
		v.pop()
	case opUnary:
		v.push(m.machine.unaryWord(ins.operator, v.pop()))
	case opBinary:
		right, left := v.pop(), v.pop()
		word, err := m.machine.binaryWord(ins.operator, left, right, pos)
		if err != nil {
			return err
		}
		v.push(word)
	case opUpdate:
		pointer := v.pop()
		old, err := m.load(pointer, pos)
		if err != nil {
			return err
		}
		delta := int64(1)
		if ins.operator == "--" {
			delta = -1
		}
		word := m.machine.normalize(old + delta)
		if err := m.store(pointer, word, pos); err != nil {
			return err
		}
		if ins.word != 0 {
			word = old
		}
		v.push(word)
	case opTruth:
		v.push(boolWord(v.pop() != 0))
	case opJump:
		v.pc = ins.index
	case opJumpFalse:
		if v.pop() == 0 {
			v.pc = ins.index
		}
	case opSwitch:
		next, ok := ins.dispatch.cases[v.pop()]
		if !ok {
			next = ins.dispatch.fallback
		}
		v.pc = next
	case opGoto:
		target, ok := v.program.layout.code.lookup(v.pop())
		if !ok || target.binding.Kind != BindLabel || v.program.functions[target.owner] != v.fn {
			return diagnostic(PhaseRuntime, CodeGotoTarget, pos, "goto requires a label of the current function")
		}
		v.pc = v.fn.labels[target.binding.Label]
	case opCall:
		callee := len(v.values) - ins.index - 1
		target, ok := v.program.layout.code.lookup(v.values[callee])
		if !ok || target.binding.Kind == BindLabel {
			return diagnostic(PhaseRuntime, CodeCallTarget, pos, "call requires a registered function value")
		}
		// invoke consumes the borrowed arguments before the operand slice
		// can be reused. User arguments are copied into B word memory.
		args := v.values[callee+1:]
		v.values = v.values[:callee]
		return v.invoke(target, args, pos)
	case opReturn:
		// The return word stays on the operand stack as the caller's result.
		m.popFrame()
		last := len(v.callers) - 1
		caller := v.callers[last]
		v.callers = v.callers[:last]
		v.fn, v.pc = caller.fn, caller.pc
	}
	return nil
}

func (v *vm) invoke(target codeTarget, args []int64, pos Position) error {
	if target.owner == nil {
		word, err := v.builtin(target.binding.Name.Text, args, pos)
		if err != nil {
			return err
		}
		v.push(word)
		return nil
	}
	fn := v.program.functions[target.owner]
	if _, err := v.memory.pushFrame(fn.frame, args, pos); err != nil {
		return err
	}
	v.stats.PeakDepth = max(v.stats.PeakDepth, v.memory.depth)
	v.callers = append(v.callers, continuation{fn: v.fn, pc: v.pc})
	v.fn, v.pc = fn, 0
	return nil
}
