package b

import (
	"context"
	"fmt"
	"strings"
)

// BindingKind describes the storage class of a resolved name. Parameters
// occupy automatic storage but are listed separately for frame layout.
type BindingKind string

const (
	BindExternal  BindingKind = "external"
	BindParameter BindingKind = "parameter"
	BindAuto      BindingKind = "auto"
	BindLabel     BindingKind = "label"
)

// Binding represents a cell. An external with no Definition is a builtin.
// Extent applies to automatic vectors, and Label marks a label's code location.
type Binding struct {
	Kind       BindingKind
	Name       Token
	Definition *Definition
	Extent     *Token
	Label      *Statement
}

// FunctionBindings lists frame and label cells in source declaration order.
type FunctionBindings struct {
	Parameters []*Binding
	Autos      []*Binding
	Labels     []*Binding
}

// Resolution annotates the parsed AST without modifying it. All references
// to the same cell share a Binding. Initializers refer to external cell
// addresses, including when the external is a function.
type Resolution struct {
	Externals    map[string]*Binding
	Functions    map[*Definition]*FunctionBindings
	Names        map[*Expression]*Binding
	Initializers map[*Token]*Binding
	Entry        *Binding
	Warnings     []*Diagnostic
	strings      []*Token // Literal occurrences in source order for static layout.
}

// Resolve binds names in a Program returned by Parse and returns the first
// fatal diagnostic. Nil context uses context.Background.
func Resolve(ctx context.Context, program *Program) (*Resolution, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	machine, err := program.Profile.machine()
	if err != nil {
		return nil, err
	}
	r := resolver{
		ctx: ctx,
		result: &Resolution{
			Externals:    make(map[string]*Binding),
			Functions:    make(map[*Definition]*FunctionBindings),
			Names:        make(map[*Expression]*Binding),
			Initializers: make(map[*Token]*Binding),
		},
	}
	if program.Profile == Johnson {
		r.collisions = &externalCollisions{
			seen:  make(map[string]bool),
			byKey: make(map[string]*collisionGroup),
		}
	}
	r.collectExternals(program)
	for i := range program.Definitions {
		def := &program.Definitions[i]
		if !r.check(def.Name.Position) {
			return nil, r.err
		}
		r.noteExternal(def.Name)
		r.noteString(def.Extent)
		if def.Kind == DefFunction {
			r.function(def, program.Profile)
			continue
		}
		for j := range def.Initializers {
			token := &def.Initializers[j]
			if !r.check(token.Position) {
				return nil, r.err
			}
			r.noteString(token)
			if token.Kind == TokenName {
				r.result.Initializers[token] = r.external(*token)
			}
		}
	}
	if !r.check(Position{}) {
		return nil, r.err
	}
	r.validateEntry(machine)
	if !r.check(Position{}) {
		return nil, r.err
	}
	if r.collisions != nil {
		for _, group := range r.collisions.groups {
			if !r.check(group.position) {
				return nil, r.err
			}
			if len(group.names) > 1 {
				r.result.Warnings = append(r.result.Warnings, diagnostic(
					PhaseResolve, CodeExternalCollision, group.position,
					"Johnson loader name collision: "+strings.Join(group.names, ", ")))
			}
		}
	}
	return r.result, nil
}

type resolver struct {
	ctx        context.Context
	result     *Resolution
	collisions *externalCollisions
	err        error
}

func (r *resolver) check(pos Position) bool {
	if r.err == nil {
		if err := r.ctx.Err(); err != nil {
			r.err = diagnostic(PhaseResolve, CodeCancelled, pos, err.Error())
		}
	}
	return r.err == nil
}

func (r *resolver) fail(code Code, token Token, message string) {
	r.err = diagnostic(PhaseResolve, code, token.Position, message)
}

func (r *resolver) collectExternals(program *Program) {
	externals := r.result.Externals
	for i := range program.Definitions {
		def := &program.Definitions[i]
		token := def.Name
		if !r.check(token.Position) {
			return
		}
		if externals[token.Text] != nil {
			r.fail(CodeRedeclaration, token, fmt.Sprintf("duplicate external definition of %q", token.Text))
			return
		}
		externals[token.Text] = &Binding{Kind: BindExternal, Name: token, Definition: def}
	}
	builtins := []string{"char", "exit", "getchar", "lchar", "printf", "putchar"}
	if program.Profile == Johnson {
		builtins = append(builtins, "getvec", "rlsevec")
	}
	for _, name := range builtins {
		if externals[name] == nil {
			token := Token{Kind: TokenName, Text: name}
			externals[name] = &Binding{Kind: BindExternal, Name: token}
			r.noteExternal(token)
		}
	}
}

func (r *resolver) external(token Token) *Binding {
	binding := r.result.Externals[token.Text]
	if binding == nil {
		r.fail(CodeUndefinedExternal, token, fmt.Sprintf("undefined external %q", token.Text))
		return nil
	}
	r.noteExternal(token)
	return binding
}

func (r *resolver) validateEntry(machine machineProfile) {
	entry := r.result.Externals["main"]
	if entry == nil {
		r.err = diagnostic(PhaseResolve, CodeEntry, Position{}, "missing entry point main")
		return
	}
	def := entry.Definition
	if def.Kind == DefFunction {
		r.result.Entry = entry
		return
	}
	// A numeric initializer can be a code token. The runtime must check its
	// actual registry entry once tokens have been assigned.
	if def.Kind != DefVector && len(def.Initializers) > 0 {
		token := def.Initializers[0]
		if (token.Kind == TokenInteger || token.Kind == TokenCharacter) && machine.isCodeTokenPattern(token.Word) {
			r.result.Entry = entry
			return
		}
	}
	r.fail(CodeEntry, def.Name, "entry point main cannot hold a callable value")
}

type collisionGroup struct {
	names    []string
	position Position
}

type externalCollisions struct {
	seen   map[string]bool
	byKey  map[string]*collisionGroup
	groups []*collisionGroup
}

func (r *resolver) noteString(token *Token) {
	if token != nil && token.Kind == TokenString {
		r.result.strings = append(r.result.strings, token)
	}
}

func (r *resolver) noteExternal(token Token) {
	c := r.collisions
	if c == nil || c.seen[token.Text] {
		return
	}
	c.seen[token.Text] = true
	key := token.Text
	if len(key) > 6 {
		key = key[:6]
	}
	key = strings.ToUpper(key)
	group := c.byKey[key]
	if group == nil {
		group = &collisionGroup{}
		c.byKey[key] = group
		c.groups = append(c.groups, group)
	}
	group.names = append(group.names, token.Text)
	group.position = token.Position
}

type localName struct {
	binding       *Binding
	explicitExtrn bool
}

type functionResolver struct {
	*resolver
	profile Profile
	self    *Definition
	cells   *FunctionBindings
	locals  map[string]localName
	forward []*Binding
}

func (r *resolver) function(def *Definition, profile Profile) {
	f := functionResolver{
		resolver: r, profile: profile, self: def,
		cells: &FunctionBindings{}, locals: make(map[string]localName),
	}
	r.result.Functions[def] = f.cells
	for _, token := range def.Parameters {
		if !r.check(token.Position) {
			return
		}
		binding := &Binding{Kind: BindParameter, Name: token}
		f.declare(binding)
		f.cells.Parameters = append(f.cells.Parameters, binding)
	}
	f.statement(def.Body)
	for _, binding := range f.forward {
		if !r.check(binding.Name.Position) {
			return
		}
		if binding.Label == nil {
			r.fail(CodeUndefinedInternal, binding.Name, fmt.Sprintf("undefined internal label %q", binding.Name.Text))
			return
		}
	}
}

func (f *functionResolver) declare(binding *Binding) {
	name := binding.Name
	if f.locals[name.Text].binding != nil {
		f.redeclare(name)
		return
	}
	f.locals[name.Text] = localName{binding: binding}
}

func (f *functionResolver) redeclare(token Token) {
	f.fail(CodeRedeclaration, token, fmt.Sprintf("conflicting declaration of %q", token.Text))
}

func (f *functionResolver) declareExternal(token Token) {
	prior := f.locals[token.Text]
	if prior.binding != nil && (prior.binding.Kind != BindExternal || prior.explicitExtrn) {
		f.redeclare(token)
		return
	}
	f.locals[token.Text] = localName{binding: f.external(token), explicitExtrn: true}
}

func (f *functionResolver) declareLabel(stmt *Statement) {
	name := *stmt.Label
	binding := f.locals[name.Text].binding
	if f.isWeakSelf(name.Text) || (binding != nil && (binding.Kind != BindLabel || binding.Label != nil)) {
		f.redeclare(name)
		return
	}
	if binding == nil {
		binding = &Binding{Kind: BindLabel}
		f.locals[name.Text] = localName{binding: binding}
	}
	binding.Name, binding.Label = name, stmt
	f.cells.Labels = append(f.cells.Labels, binding)
}

func (f *functionResolver) isWeakSelf(name string) bool {
	return f.profile == Thompson && name == f.self.Name.Text
}

func (f *functionResolver) bindName(expr *Expression) *Binding {
	token := expr.Token
	if prior := f.locals[token.Text].binding; prior != nil {
		return prior
	}
	var binding *Binding
	if f.isWeakSelf(token.Text) || (f.profile == Johnson && expr.FollowedByCall) {
		binding = f.external(token)
	} else {
		binding = &Binding{Kind: BindLabel, Name: token}
		f.forward = append(f.forward, binding)
	}
	f.locals[token.Text] = localName{binding: binding}
	return binding
}

func (f *functionResolver) statement(stmt *Statement) {
	if stmt == nil || !f.check(stmt.Position) {
		return
	}
	f.noteString(stmt.CaseValue)
	switch stmt.Kind {
	case StmtAuto:
		for _, item := range stmt.Autos {
			if !f.check(item.Name.Position) {
				return
			}
			f.noteString(item.Extent)
			binding := &Binding{Kind: BindAuto, Name: item.Name, Extent: item.Extent}
			f.declare(binding)
			f.cells.Autos = append(f.cells.Autos, binding)
		}
	case StmtExtrn:
		for _, token := range stmt.Externals {
			if !f.check(token.Position) {
				return
			}
			f.declareExternal(token)
		}
	case StmtLabel:
		f.declareLabel(stmt)
	case StmtCompound:
		for _, child := range stmt.Statements {
			f.statement(child)
			if f.err != nil {
				return
			}
		}
	}
	f.expression(stmt.Expression)
	f.statement(stmt.Body)
	f.statement(stmt.Else)
}

func (f *functionResolver) expression(expr *Expression) {
	if expr == nil || !f.check(expr.Token.Position) {
		return
	}
	switch expr.Kind {
	case ExprConstant:
		f.noteString(&expr.Token)
	case ExprName:
		f.result.Names[expr] = f.bindName(expr)
	case ExprGroup, ExprPrefix, ExprPostfix:
		f.expression(expr.Operand)
	case ExprSubscript:
		f.expression(expr.Base)
		f.expression(expr.Index)
	case ExprCall:
		f.expression(expr.Callee)
		for _, arg := range expr.Arguments {
			f.expression(arg)
			if f.err != nil {
				return
			}
		}
	case ExprBinary, ExprAssignment:
		f.expression(expr.Left)
		f.expression(expr.Right)
	case ExprConditional:
		f.expression(expr.Condition)
		f.expression(expr.Then)
		f.expression(expr.Else)
	}
}
