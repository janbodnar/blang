package b

import (
	"context"
	"fmt"
)

// Parse lexes and parses a complete B source file. It returns the first fatal
// diagnostic. A nil ctx uses context.Background.
func Parse(ctx context.Context, source Source, profile Profile) (*Program, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	tokens, err := Lex(ctx, source, profile)
	if err != nil {
		return nil, err
	}
	return parseTokens(ctx, tokens, profile)
}

func parseTokens(ctx context.Context, tokens []Token, profile Profile) (*Program, error) {
	machine, err := profile.machine()
	if err != nil {
		return nil, err
	}
	p := parser{context: ctx, tokens: tokens, machine: machine}
	program := &Program{Profile: profile, Definitions: []Definition{}}
	p.checkContext()
	for p.kind() != TokenEOF {
		program.Definitions = append(program.Definitions, p.definition())
	}
	p.checkContext()
	if p.err != nil {
		return nil, p.err
	}
	return program, nil
}

type parser struct {
	context context.Context
	tokens  []Token
	machine machineProfile
	index   int
	err     error
}

func (p *parser) definition() Definition {
	def := Definition{Kind: DefScalar, Name: p.expect(TokenName)}
	if p.accept("(") {
		def.Kind = DefFunction
		if p.kind() != ")" {
			def.Parameters = p.names()
		}
		p.expect(")")
		def.Body = p.statement(1)
		return def
	}
	if p.accept("[") {
		def.Kind = DefVector
		if p.kind() != "]" {
			def.Extent = p.constant()
		}
		p.expect("]")
	}
	if p.kind() != ";" && p.err == nil {
		def.Initializers = append(def.Initializers, p.initializer())
		for p.kind() == "," {
			if def.Kind == DefScalar && !p.machine.unbracketedSequence {
				p.fail(CodeSyntax, p.current(), "unbracketed Johnson objects allow only one initializer")
				break
			}
			if def.Kind == DefScalar {
				def.Kind = DefSequence
			}
			p.take()
			def.Initializers = append(def.Initializers, p.initializer())
		}
	}
	p.expect(";")
	return def
}

func (p *parser) names() []Token {
	names := []Token{p.expect(TokenName)}
	for p.accept(",") {
		names = append(names, p.expect(TokenName))
	}
	return names
}

func (p *parser) initializer() Token {
	if p.kind() == TokenName {
		return p.take()
	}
	return *p.constant()
}

func isConstant(kind TokenKind) bool {
	return kind == TokenInteger || kind == TokenCharacter || kind == TokenString
}

func (p *parser) constant() *Token {
	token := p.current()
	if isConstant(p.kind()) {
		p.take()
	} else {
		p.fail(CodeSyntax, token, "expected a numeric, character or string constant")
	}
	return &token
}

func (p *parser) autoItems() []AutoItem {
	var items []AutoItem
	for {
		item := AutoItem{Name: p.expect(TokenName)}
		if p.machine.bareAutoExtent {
			if isConstant(p.kind()) {
				item.Extent = p.constant()
			}
		} else if p.accept("[") {
			item.Extent = p.constant()
			p.expect("]")
		}
		items = append(items, item)
		if !p.accept(",") {
			return items
		}
	}
}

func (p *parser) statement(depth int) *Statement {
	if p.err != nil || !p.nesting(depth, p.current()) {
		return nil
	}
	stmt := &Statement{Position: p.current().Position}
	switch p.kind() {
	case "{":
		stmt.Kind = StmtCompound
		p.take()
		for p.kind() != "}" && p.kind() != TokenEOF {
			stmt.Statements = append(stmt.Statements, p.statement(depth+1))
		}
		p.expect("}")
	case "auto":
		stmt.Kind = StmtAuto
		p.take()
		stmt.Autos = p.autoItems()
		p.expect(";")
		stmt.Body = p.statement(depth + 1)
	case "extrn":
		stmt.Kind = StmtExtrn
		p.take()
		stmt.Externals = p.names()
		p.expect(";")
		stmt.Body = p.statement(depth + 1)
	case "case":
		stmt.Kind = StmtCase
		p.take()
		stmt.CaseValue = p.constant()
		p.expect(":")
		stmt.Body = p.statement(depth + 1)
	case "default":
		stmt.Kind = StmtDefault
		p.take()
		p.expect(":")
		stmt.Body = p.statement(depth + 1)
	case "if", "while", "switch":
		stmt.Kind = StatementKind(p.take().Kind)
		if stmt.Kind == StmtSwitch && p.machine.bareSwitchSelector {
			stmt.Expression = p.expression(precAssignment, 1)
		} else {
			stmt.Expression = p.parenthesizedExpression(1)
		}
		stmt.Body = p.statement(depth + 1)
		if stmt.Kind == StmtIf && p.accept("else") {
			stmt.Else = p.statement(depth + 1)
		}
	case "goto":
		stmt.Kind = StmtGoto
		p.take()
		stmt.Expression = p.expression(precAssignment, 1)
		p.expect(";")
	case "break":
		stmt.Kind = StmtBreak
		p.take()
		p.expect(";")
	case "return":
		stmt.Kind = StmtReturn
		p.take()
		if p.kind() != ";" {
			stmt.Expression = p.parenthesizedExpression(1)
		}
		p.expect(";")
	case ";":
		stmt.Kind = StmtNull
		p.take()
	default:
		if p.kind() == TokenName && p.tokens[p.index+1].Kind == ":" {
			stmt.Kind = StmtLabel
			label := p.take()
			stmt.Label = &label
			p.expect(":")
			stmt.Body = p.statement(depth + 1)
		} else {
			stmt.Kind = StmtExpression
			stmt.Expression = p.expression(precAssignment, 1)
			p.expect(";")
		}
	}
	return stmt
}

func (p *parser) parenthesizedExpression(depth int) *Expression {
	p.expect("(")
	expr := p.expression(precAssignment, depth)
	p.expect(")")
	return expr
}

const (
	precAssignment = iota + 1
	precConditional
	precOr
	precXor
	precAnd
	precEquality
	precRelation
	precShift
	precAdd
	precProduct
	precPrefix
)

func precedence(kind TokenKind) int {
	switch kind {
	case "=", "=|", "=&", "===", "=!=", "=<", "=<=", "=>", "=>=", "=<<", "=>>",
		"=+", "=-", "=%", "=*", "=/", "=^":
		return precAssignment
	case "?":
		return precConditional
	case "|":
		return precOr
	case "^":
		return precXor
	case "&":
		return precAnd
	case "==", "!=":
		return precEquality
	case "<", "<=", ">", ">=":
		return precRelation
	case "<<", ">>":
		return precShift
	case "+", "-":
		return precAdd
	case "*", "/", "%":
		return precProduct
	}
	return 0
}

func (p *parser) expression(minPrecedence, depth int) *Expression {
	if p.err != nil || !p.nesting(depth, p.current()) {
		return nil
	}
	left := p.operand(depth)
	for binding := precedence(p.kind()); binding >= minPrecedence; binding = precedence(p.kind()) {
		op := p.take()
		if p.rejectCOperator(op) {
			return nil
		}
		if binding == precConditional {
			middle := p.expression(precAssignment, depth+1)
			p.expect(":")
			right := p.expression(precConditional, depth+1)
			left = p.node(Expression{
				Kind: ExprConditional, Token: op, Condition: left, Then: middle, Else: right,
			}, left, middle, right)
			continue
		}

		kind, rightPrecedence := ExprBinary, binding+1
		if binding == precAssignment {
			p.requireLValue(op, left)
			kind, rightPrecedence = ExprAssignment, binding
		}
		right := p.expression(rightPrecedence, depth+1)
		left = p.node(Expression{Kind: kind, Token: op, Left: left, Right: right}, left, right)
	}
	return left
}

func (p *parser) operand(depth int) *Expression {
	token := p.take()
	var expr *Expression
	switch token.Kind {
	case "-", "!", "*", "&", "++", "--", "~":
		if p.rejectCOperator(token) {
			return nil
		}
		operand := p.expression(precPrefix, depth+1)
		switch token.Kind {
		case "&", "++", "--":
			p.requireLValue(token, operand)
		}
		return p.node(Expression{Kind: ExprPrefix, Token: token, Operand: operand}, operand)
	case "(":
		inner := p.expression(precAssignment, depth+1)
		p.expect(")")
		expr = p.node(Expression{Kind: ExprGroup, Token: token, Operand: inner}, inner)
	case TokenName:
		expr = p.node(Expression{Kind: ExprName, Token: token, FollowedByCall: p.kind() == "("})
	case TokenInteger, TokenCharacter, TokenString:
		expr = p.node(Expression{Kind: ExprConstant, Token: token})
	default:
		p.fail(CodeSyntax, token, fmt.Sprintf("expected an expression, found %s", describe(token)))
		return nil
	}
	return p.postfix(expr, depth)
}

func (p *parser) postfix(expr *Expression, depth int) *Expression {
	for {
		switch p.kind() {
		case "[":
			open := p.take()
			index := p.expression(precAssignment, depth+1)
			p.expect("]")
			expr = p.node(Expression{Kind: ExprSubscript, Token: open, Base: expr, Index: index}, expr, index)
		case "(":
			open := p.take()
			var args []*Expression
			if p.kind() != ")" {
				for {
					args = append(args, p.expression(precAssignment, depth+1))
					if !p.accept(",") {
						break
					}
				}
			}
			p.expect(")")
			expr = p.node(Expression{Kind: ExprCall, Token: open, Callee: expr, Arguments: args}, expr)
		case "++", "--":
			op := p.take()
			p.requireLValue(op, expr)
			if p.kind() == "++" || p.kind() == "--" {
				p.fail(CodeLValue, p.current(), "the result of a postfix increment or decrement is not an lvalue")
			}
			return p.node(Expression{Kind: ExprPostfix, Token: op, Operand: expr}, expr)
		default:
			return expr
		}
	}
}

// node bounds the height of trees built by loops as well as recursive forms.
func (p *parser) node(expr Expression, children ...*Expression) *Expression {
	if p.err != nil {
		return nil
	}
	for _, child := range children {
		expr.height = max(expr.height, child.height)
	}
	for i, arg := range expr.Arguments {
		if i%256 == 0 {
			p.checkContext()
			if p.err != nil {
				return nil
			}
		}
		expr.height = max(expr.height, arg.height)
	}
	expr.height++
	if !p.nesting(expr.height, expr.Token) {
		return nil
	}
	return &expr
}

func (p *parser) requireLValue(op Token, expr *Expression) {
	if p.err == nil && !expr.IsLValue() {
		p.fail(CodeLValue, op, fmt.Sprintf("%s requires an lvalue", op.Text))
	}
}

// The lexer preserves historical token kinds. At the grammar boundary, an
// adjacent C-only operator spelling is rejected without reserving any names.
func (p *parser) rejectCOperator(op Token) bool {
	next := p.current()
	if next.Position.Offset != op.Position.Offset+len(op.Text) {
		return false
	}
	switch op.Text + next.Text {
	case "&&", "||", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>=":
		p.fail(CodeSyntax, op, fmt.Sprintf("unsupported C operator %q", op.Text+next.Text))
		return true
	}
	return false
}

func (p *parser) nesting(depth int, token Token) bool {
	if depth <= ParserNestingLimit {
		return true
	}
	p.fail(CodeNestingLimit, token, fmt.Sprintf("parser nesting exceeds %d levels", ParserNestingLimit))
	return false
}

func (p *parser) current() Token { return p.tokens[p.index] }

func (p *parser) kind() TokenKind {
	if p.err != nil {
		return TokenEOF
	}
	return p.current().Kind
}

func (p *parser) take() Token {
	token := p.current()
	if p.kind() != TokenEOF {
		p.index++
		if p.index%256 == 0 {
			p.checkContext()
		}
	}
	return token
}

func (p *parser) accept(kind TokenKind) bool {
	if p.kind() != kind {
		return false
	}
	p.take()
	return true
}

func (p *parser) expect(kind TokenKind) Token {
	token := p.current()
	if !p.accept(kind) {
		p.fail(CodeSyntax, token, fmt.Sprintf("expected %q, found %s", kind, describe(token)))
	}
	return token
}

func describe(token Token) string {
	if token.Kind == TokenEOF {
		return "end of file"
	}
	return fmt.Sprintf("%q", token.Text)
}

func (p *parser) checkContext() {
	if err := p.context.Err(); err != nil {
		p.fail(CodeCancelled, p.current(), err.Error())
	}
}

func (p *parser) fail(code Code, token Token, message string) {
	if p.err == nil {
		p.err = diagnostic(PhaseParse, code, token.Position, message)
	}
}
