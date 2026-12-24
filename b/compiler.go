package b

import (
	"context"
	"fmt"
	"io"
)

// Executable holds bytecode and the initial memory image for a B program.
// It is immutable after compilation and can be run repeatedly or concurrently.
type Executable struct {
	layout    *staticLayout
	functions map[*Definition]*compiledFunction
	order     []*compiledFunction
	entry     *Binding
	warnings  []*Diagnostic
}

// Warnings returns a copy of the compile diagnostics that permit execution.
func (p *Executable) Warnings() []Diagnostic {
	warnings := make([]Diagnostic, len(p.warnings))
	for i, warning := range p.warnings {
		warnings[i] = *warning
	}
	return warnings
}

type opcode string

const (
	opPush      opcode = "push"
	opLocal     opcode = "local"
	opAddress   opcode = "address"
	opLoad      opcode = "load"
	opStore     opcode = "store"
	opDup       opcode = "dup"
	opDrop      opcode = "drop"
	opUnary     opcode = "unary"
	opBinary    opcode = "binary"
	opUpdate    opcode = "update"
	opTruth     opcode = "truth"
	opJump      opcode = "jump"
	opJumpFalse opcode = "jump-false"
	opSwitch    opcode = "switch"
	opGoto      opcode = "goto"
	opCall      opcode = "call"
	opReturn    opcode = "return"
)

type instruction struct {
	op       opcode
	pos      Position
	operator TokenKind
	word     int64
	index    int // Branch PC or argument count.
	binding  *Binding
	dispatch *switchTable
}

type compiledFunction struct {
	name   string
	frame  *frameLayout
	code   []instruction
	labels map[*Statement]int
}

type caseTarget struct {
	word int64
	pc   int
}

type switchTable struct {
	cases    map[int64]int
	order    []caseTarget
	fallback int
}

// Compile parses, resolves and compiles source for the selected profile.
// Options validates the shared limits and supplies the compilation context.
// A separate Run call sets the execution limits.
func Compile(source Source, profile Profile, options Options) (*Executable, error) {
	options, err := ResolveOptions(profile, options)
	if err != nil {
		return nil, err
	}
	ctx := options.Context
	program, err := Parse(ctx, source, profile)
	if err != nil {
		return nil, err
	}
	resolved, err := Resolve(ctx, program)
	if err != nil {
		return nil, err
	}
	layout, err := buildLayout(ctx, program, resolved)
	if err != nil {
		return nil, err
	}
	executable := &Executable{
		layout: layout, functions: make(map[*Definition]*compiledFunction),
		entry: resolved.Entry, warnings: resolved.Warnings,
	}
	for i := range program.Definitions {
		def := &program.Definitions[i]
		frame := layout.frames[def]
		if frame == nil {
			continue
		}
		fn := &compiledFunction{name: def.Name.Text, frame: frame, labels: make(map[*Statement]int)}
		c := compiler{ctx: ctx, layout: layout, resolved: resolved, fn: fn}
		c.statement(def.Body)
		c.emit(instruction{op: opPush, pos: def.Name.Position})
		c.emit(instruction{op: opReturn, pos: def.Name.Position})
		if c.err != nil {
			return nil, c.err
		}
		executable.functions[def] = fn
		executable.order = append(executable.order, fn)
	}
	return executable, nil
}

// Disassemble writes a deterministic, source-positioned listing without
// executing the program.
func (p *Executable) Disassemble(output io.Writer) error {
	write := func(format string, args ...any) error {
		line := fmt.Sprintf(format, args...)
		n, err := io.WriteString(output, line)
		if err == nil && n != len(line) {
			err = io.ErrShortWrite
		}
		if err != nil {
			return diagnostic(PhaseHost, CodeIO, Position{}, err.Error())
		}
		return nil
	}
	for _, fn := range p.order {
		if err := write("%s:\n", fn.name); err != nil {
			return err
		}
		for pc, ins := range fn.code {
			if err := write("  %04d  %-10s %s\n", pc, ins.op, ins.operands()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (ins instruction) operands() string {
	pos := fmt.Sprintf("@%d:%d", ins.pos.Line, ins.pos.Column)
	switch ins.op {
	case opPush:
		return fmt.Sprintf("%d %s", ins.word, pos)
	case opLocal:
		return fmt.Sprintf("%s %s", ins.binding.Name.Text, pos)
	case opUnary, opBinary:
		return fmt.Sprintf("%s %s", ins.operator, pos)
	case opUpdate:
		form := "prefix"
		if ins.word != 0 {
			form = "postfix"
		}
		return fmt.Sprintf("%s %s %s", ins.operator, form, pos)
	case opJump, opJumpFalse, opCall:
		return fmt.Sprintf("%d %s", ins.index, pos)
	case opSwitch:
		return fmt.Sprintf("%v otherwise:%d %s", ins.dispatch.order, ins.dispatch.fallback, pos)
	}
	return pos
}

type compiler struct {
	ctx      context.Context
	layout   *staticLayout
	resolved *Resolution
	fn       *compiledFunction
	switches *switchTable
	breaks   *[]int
	err      error
}

func (c *compiler) check(pos Position) bool {
	if c.err == nil {
		if err := c.ctx.Err(); err != nil {
			c.err = diagnostic(PhaseCompile, CodeCancelled, pos, err.Error())
		}
	}
	return c.err == nil
}

func (c *compiler) emit(ins instruction) int {
	pc := len(c.fn.code)
	c.fn.code = append(c.fn.code, ins)
	return pc
}

func (c *compiler) patch(pc int) {
	c.fn.code[pc].index = len(c.fn.code)
}

func (c *compiler) statement(stmt *Statement) {
	if stmt == nil || !c.check(stmt.Position) {
		return
	}
	pos := stmt.Position
	switch stmt.Kind {
	case StmtCompound:
		for _, child := range stmt.Statements {
			c.statement(child)
			if c.err != nil {
				return
			}
		}
	case StmtAuto, StmtExtrn:
		c.statement(stmt.Body)
	case StmtLabel:
		c.fn.labels[stmt] = len(c.fn.code)
		c.statement(stmt.Body)
	case StmtCase, StmtDefault:
		c.caseClause(stmt)
	case StmtIf:
		c.truth(stmt.Expression)
		otherwise := c.emit(instruction{op: opJumpFalse, pos: pos})
		c.statement(stmt.Body)
		if stmt.Else == nil {
			c.patch(otherwise)
			return
		}
		end := c.emit(instruction{op: opJump, pos: pos})
		c.patch(otherwise)
		c.statement(stmt.Else)
		c.patch(end)
	case StmtWhile:
		start := len(c.fn.code)
		c.truth(stmt.Expression)
		end := c.emit(instruction{op: opJumpFalse, pos: pos})
		breaks := c.controlBody(stmt.Body)
		c.emit(instruction{op: opJump, pos: pos, index: start})
		c.patch(end)
		for _, pc := range breaks {
			c.patch(pc)
		}
	case StmtSwitch:
		c.value(stmt.Expression)
		table := &switchTable{cases: make(map[int64]int), fallback: -1}
		c.emit(instruction{op: opSwitch, pos: pos, dispatch: table})
		outer := c.switches
		c.switches = table
		breaks := c.controlBody(stmt.Body)
		c.switches = outer
		if table.fallback < 0 {
			table.fallback = len(c.fn.code)
		}
		for _, pc := range breaks {
			c.patch(pc)
		}
	case StmtBreak:
		if c.breaks == nil {
			c.err = diagnostic(PhaseCompile, CodeBreak, pos, "break requires an enclosing while or switch compound body")
			return
		}
		*c.breaks = append(*c.breaks, c.emit(instruction{op: opJump, pos: pos}))
	case StmtGoto:
		c.value(stmt.Expression)
		c.emit(instruction{op: opGoto, pos: pos})
	case StmtReturn:
		if stmt.Expression == nil {
			c.emit(instruction{op: opPush, pos: pos})
		} else {
			c.value(stmt.Expression)
		}
		c.emit(instruction{op: opReturn, pos: pos})
	case StmtExpression:
		c.value(stmt.Expression)
		c.emit(instruction{op: opDrop, pos: pos})
	}
}

// A noncompound body inherits the outer break target. Ordinary compounds and
// case clauses never create targets of their own.
func (c *compiler) controlBody(body *Statement) []int {
	var breaks []int
	outer := c.breaks
	if body.Kind == StmtCompound {
		c.breaks = &breaks
	}
	c.statement(body)
	c.breaks = outer
	return breaks
}

func (c *compiler) caseClause(stmt *Statement) {
	table := c.switches
	pc := len(c.fn.code)
	if stmt.Kind == StmtDefault {
		if table == nil || table.fallback >= 0 {
			c.err = diagnostic(PhaseCompile, CodeDefault, stmt.Position, "default requires a switch and must be unique within it")
			return
		}
		table.fallback = pc
	} else {
		if table == nil {
			c.err = diagnostic(PhaseCompile, CodeCase, stmt.Position, "case outside a switch")
			return
		}
		word := c.layout.constant(stmt.CaseValue)
		if _, exists := table.cases[word]; exists {
			c.err = diagnostic(PhaseCompile, CodeCase, stmt.Position, fmt.Sprintf("duplicate case value %d", word))
			return
		}
		table.cases[word] = pc
		table.order = append(table.order, caseTarget{word: word, pc: pc})
	}
	c.statement(stmt.Body)
}

// address emits an lvalue path, leaving its checked, canonical address on the
// operand stack. In particular a destination is checked before RHS evaluation.
func (c *compiler) address(expr *Expression) {
	pos := expr.Token.Position
	if !c.check(pos) {
		return
	}
	switch expr.Kind {
	case ExprName:
		binding := c.resolved.Names[expr]
		if binding.Kind == BindAuto || binding.Kind == BindParameter {
			c.emit(instruction{op: opLocal, pos: pos, binding: binding})
		} else {
			word := c.layout.code.machine.normalize(c.layout.addresses[binding])
			c.emit(instruction{op: opPush, pos: pos, word: word})
		}
	case ExprGroup:
		c.address(expr.Operand)
	case ExprPrefix:
		c.value(expr.Operand)
		c.emit(instruction{op: opAddress, pos: pos})
	case ExprSubscript:
		c.value(expr.Base)
		c.value(expr.Index)
		c.emit(instruction{op: opBinary, pos: pos, operator: "+"})
		c.emit(instruction{op: opAddress, pos: pos})
	}
}

func (c *compiler) value(expr *Expression) {
	pos, operator := expr.Token.Position, expr.Token.Kind
	if !c.check(pos) {
		return
	}
	switch expr.Kind {
	case ExprName, ExprSubscript:
		c.address(expr)
		c.emit(instruction{op: opLoad, pos: pos})
	case ExprConstant:
		c.emit(instruction{op: opPush, pos: pos, word: c.layout.constant(&expr.Token)})
	case ExprGroup:
		c.value(expr.Operand)
	case ExprPrefix:
		switch operator {
		case "*":
			c.address(expr)
			c.emit(instruction{op: opLoad, pos: pos})
		case "&":
			c.address(expr.Operand)
		case "++", "--":
			c.address(expr.Operand)
			c.emit(instruction{op: opUpdate, pos: pos, operator: operator})
		default:
			c.value(expr.Operand)
			c.emit(instruction{op: opUnary, pos: pos, operator: operator})
		}
	case ExprPostfix:
		c.address(expr.Operand)
		c.emit(instruction{op: opUpdate, pos: pos, operator: operator, word: 1})
	case ExprCall:
		c.value(expr.Callee)
		for _, argument := range expr.Arguments {
			c.value(argument)
			if c.err != nil {
				return
			}
		}
		c.emit(instruction{op: opCall, pos: pos, index: len(expr.Arguments)})
	case ExprBinary:
		c.value(expr.Left)
		c.value(expr.Right)
		c.emit(instruction{op: opBinary, pos: pos, operator: operator})
	case ExprAssignment:
		c.address(expr.Left)
		if operator != "=" {
			c.emit(instruction{op: opDup, pos: pos})
			c.emit(instruction{op: opLoad, pos: pos})
		}
		c.value(expr.Right)
		if operator != "=" {
			c.emit(instruction{op: opBinary, pos: pos, operator: operator[1:]})
		}
		c.emit(instruction{op: opStore, pos: pos})
	case ExprConditional:
		c.conditional(expr, c.value)
	}
}

func (c *compiler) conditional(expr *Expression, arm func(*Expression)) {
	pos := expr.Token.Position
	c.truth(expr.Condition)
	otherwise := c.emit(instruction{op: opJumpFalse, pos: pos})
	arm(expr.Then)
	end := c.emit(instruction{op: opJump, pos: pos})
	c.patch(otherwise)
	arm(expr.Else)
	c.patch(end)
}

// truth leaves exactly one boolean word. Only the Johnson operators below
// propagate truth context to their children.
func (c *compiler) truth(expr *Expression) {
	pos := expr.Token.Position
	if !c.check(pos) {
		return
	}
	if c.layout.profile == Johnson {
		switch {
		case expr.Kind == ExprGroup:
			c.truth(expr.Operand)
			return
		case expr.Kind == ExprConditional:
			c.conditional(expr, c.truth)
			return
		case expr.Kind == ExprPrefix && expr.Token.Kind == "!":
			c.truth(expr.Operand)
			c.emit(instruction{op: opUnary, pos: pos, operator: "!"})
			return
		case expr.Kind == ExprBinary && expr.Token.Kind == "&":
			c.truth(expr.Left)
			c.emit(instruction{op: opDup, pos: pos})
			end := c.emit(instruction{op: opJumpFalse, pos: pos})
			c.emit(instruction{op: opDrop, pos: pos})
			c.truth(expr.Right)
			c.patch(end)
			return
		}
	}
	c.value(expr)
	c.emit(instruction{op: opTruth, pos: pos})
}
