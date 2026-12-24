package b

import (
	"context"
	"fmt"
	"slices"
)

type codeTarget struct {
	// Binding distinguishes functions, builtins and labels. Owner is the
	// function containing a label or the definition of a user function.
	binding *Binding
	owner   *Definition
}

type codeRegistry struct {
	machine machineProfile
	targets []codeTarget
}

func (r *codeRegistry) register(binding *Binding, owner *Definition) error {
	if len(r.targets) == 1<<r.machine.codeIndexBits {
		return diagnostic(PhaseCompile, CodeCodeLimit, binding.Name.Position, "code token registry is full")
	}
	r.targets = append(r.targets, codeTarget{binding: binding, owner: owner})
	return nil
}

func (r *codeRegistry) token(index int) int64 {
	return r.machine.signedWord(r.machine.codeBase() | uint64(index)<<r.machine.codeShift())
}

func (r *codeRegistry) lookup(word int64) (codeTarget, bool) {
	index, ok := r.machine.codeIndex(word)
	if !ok || index >= len(r.targets) {
		return codeTarget{}, false
	}
	return r.targets[index], true
}

type staticLayout struct {
	profile Profile
	// image holds addresses 1 through len(image), excluding reserved zero.
	image     []int64
	addresses map[*Binding]int64
	strings   map[*Token]int64
	frames    map[*Definition]*frameLayout
	code      codeRegistry
}

func (l *staticLayout) constant(token *Token) int64 {
	if token.Kind == TokenString {
		return l.code.machine.normalize(l.strings[token])
	}
	return token.Word
}

type layoutBuilder struct {
	*staticLayout
	ctx  context.Context
	next int64
}

// buildLayout consumes a parsed program and its resolution. It checks sizes
// before allocating the image and resolves name ivals after all cells exist.
func buildLayout(ctx context.Context, program *Program, resolved *Resolution) (*staticLayout, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	machine, err := program.Profile.machine()
	if err != nil {
		return nil, err
	}
	b := layoutBuilder{
		staticLayout: &staticLayout{
			profile:   program.Profile,
			addresses: make(map[*Binding]int64),
			strings:   make(map[*Token]int64),
			frames:    make(map[*Definition]*frameLayout),
			code:      codeRegistry{machine: machine},
		},
		ctx: ctx, next: 1,
	}
	if err := b.place(program, resolved); err != nil {
		return nil, err
	}
	b.image = make([]int64, b.next-1)
	if err := b.initialize(program, resolved); err != nil {
		return nil, err
	}
	if err := b.check(Position{}); err != nil {
		return nil, err
	}
	return b.staticLayout, nil
}

func (b *layoutBuilder) check(pos Position) error {
	if err := b.ctx.Err(); err != nil {
		return diagnostic(PhaseCompile, CodeCancelled, pos, err.Error())
	}
	return nil
}

func (b *layoutBuilder) reserve(size int64, pos Position) (int64, error) {
	if err := b.check(pos); err != nil {
		return 0, err
	}
	if size > b.code.machine.memoryWords-b.next {
		return 0, diagnostic(PhaseCompile, CodeMemory, pos, "static layout exceeds address space")
	}
	base := b.next
	b.next += size
	return base, nil
}

func (b *layoutBuilder) place(program *Program, resolved *Resolution) error {
	if err := b.check(Position{}); err != nil {
		return err
	}
	for _, token := range resolved.strings {
		base, err := b.reserve(b.code.machine.stringWords(token.Characters), token.Position)
		if err != nil {
			return err
		}
		b.strings[token] = base
	}
	var builtins []string
	for name, binding := range resolved.Externals {
		if err := b.check(binding.Name.Position); err != nil {
			return err
		}
		if binding.Definition == nil {
			builtins = append(builtins, name)
		}
	}
	slices.Sort(builtins)
	for _, name := range builtins {
		if err := b.placeCode(resolved.Externals[name], nil); err != nil {
			return err
		}
	}
	for i := range program.Definitions {
		def := &program.Definitions[i]
		binding := resolved.Externals[def.Name.Text]
		if def.Kind == DefFunction {
			if err := b.placeCode(binding, def); err != nil {
				return err
			}
			continue
		}
		size := max(1, int64(len(def.Initializers)))
		// Scalars and Thompson sequences store their first ival in the
		// cell itself. Bracketed vectors reserve a separate pointer cell.
		if def.Kind == DefVector {
			extent, err := b.vectorLength(def.Extent)
			if err != nil {
				return err
			}
			size = 1 + max(extent, int64(len(def.Initializers)))
		}
		base, err := b.reserve(size, def.Name.Position)
		if err != nil {
			return err
		}
		b.addresses[binding] = base
	}
	for i := range program.Definitions {
		def := &program.Definitions[i]
		if err := b.check(def.Name.Position); err != nil {
			return err
		}
		if fn := resolved.Functions[def]; fn != nil {
			for _, label := range fn.Labels {
				if err := b.placeCode(label, def); err != nil {
					return err
				}
			}
			frame, err := b.planFrame(def, fn)
			if err != nil {
				return err
			}
			b.frames[def] = frame
		}
	}
	return nil
}

func (b *layoutBuilder) placeCode(binding *Binding, owner *Definition) error {
	if err := b.check(binding.Name.Position); err != nil {
		return err
	}
	if err := b.code.register(binding, owner); err != nil {
		return err
	}
	base, err := b.reserve(1, binding.Name.Position)
	if err != nil {
		return err
	}
	b.addresses[binding] = base
	return nil
}

func (b *layoutBuilder) vectorLength(token *Token) (int64, error) {
	var extent int64
	if token != nil {
		extent = b.constant(token)
		if extent < 0 {
			return 0, diagnostic(PhaseCompile, CodeExtent, token.Position, "vector extent must be nonnegative")
		}
	}
	if b.profile == Johnson {
		extent++
	}
	return extent, nil
}

func (b *layoutBuilder) initialize(program *Program, resolved *Resolution) error {
	machine := b.code.machine
	for _, token := range resolved.strings {
		base := b.strings[token]
		characters := token.Characters
		for i := 0; i <= len(characters); i++ {
			if i%1024 == 0 {
				if err := b.check(token.Position); err != nil {
					return err
				}
			}
			value := int64(endOfText)
			if i < len(characters) {
				value = int64(characters[i])
			}
			index := base - 1 + int64(i/machine.characterSlots)
			slot := int64(i % machine.characterSlots)
			b.image[index] = machine.setCharacter(b.image[index], slot, value)
		}
	}
	for index, target := range b.code.targets {
		if err := b.check(target.binding.Name.Position); err != nil {
			return err
		}
		b.image[b.addresses[target.binding]-1] = b.code.token(index)
	}
	for i := range program.Definitions {
		def := &program.Definitions[i]
		if err := b.check(def.Name.Position); err != nil {
			return err
		}
		base := b.addresses[resolved.Externals[def.Name.Text]]
		if def.Kind == DefVector {
			b.image[base-1] = machine.normalize(base + 1)
			base++
		}
		for j := range def.Initializers {
			token := &def.Initializers[j]
			if err := b.check(token.Position); err != nil {
				return err
			}
			value := b.constant(token)
			if token.Kind == TokenName {
				value = b.addresses[resolved.Initializers[token]]
			}
			b.image[base-1+int64(j)] = machine.normalize(value)
		}
	}
	return nil
}

type frameLayout struct {
	parameters int64
	autoWords  int64 // Includes the scalar and vector pointer cells.
	offsets    map[*Binding]int64
	vectors    []autoVector
}

type autoVector struct {
	cell     int64
	elements int64
}

func (b *layoutBuilder) planFrame(def *Definition, fn *FunctionBindings) (*frameLayout, error) {
	frame := &frameLayout{
		parameters: int64(len(fn.Parameters)),
		autoWords:  int64(len(fn.Autos)),
		offsets:    make(map[*Binding]int64),
	}
	maxWords := b.code.machine.memoryWords - 1
	tooLarge := func(pos Position) error {
		return diagnostic(PhaseCompile, CodeMemory, pos,
			fmt.Sprintf("frame for %q exceeds address space", def.Name.Text))
	}
	if frame.autoWords > maxWords-frame.parameters {
		return nil, tooLarge(def.Name.Position)
	}
	for i, binding := range fn.Parameters {
		if err := b.check(binding.Name.Position); err != nil {
			return nil, err
		}
		frame.offsets[binding] = int64(i)
	}
	for i, binding := range fn.Autos {
		if err := b.check(binding.Name.Position); err != nil {
			return nil, err
		}
		frame.offsets[binding] = int64(i)
		if binding.Extent == nil {
			continue
		}
		length, err := b.vectorLength(binding.Extent)
		if err != nil {
			return nil, err
		}
		if length > maxWords-frame.parameters-frame.autoWords {
			return nil, tooLarge(binding.Extent.Position)
		}
		frame.vectors = append(frame.vectors, autoVector{cell: int64(i), elements: frame.autoWords})
		frame.autoWords += length
	}
	return frame, nil
}
