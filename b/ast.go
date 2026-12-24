package b

// Program is the parsed source for one profile, in source order.
type Program struct {
	Profile     Profile      `json:"profile"`
	Definitions []Definition `json:"definitions"`
}

type DefinitionKind string

const (
	DefScalar   DefinitionKind = "scalar"
	DefVector   DefinitionKind = "vector"
	DefSequence DefinitionKind = "sequence" // Thompson's unbracketed multi-ival object.
	DefFunction DefinitionKind = "function"
)

// Definition holds a function or an external data object. A vector's nil
// Extent represents empty brackets. Initializers preserve literal and name tokens.
type Definition struct {
	Kind         DefinitionKind `json:"kind"`
	Name         Token          `json:"name"`
	Extent       *Token         `json:"extent,omitempty"`
	Initializers []Token        `json:"initializers,omitempty"`
	Parameters   []Token        `json:"parameters,omitempty"`
	Body         *Statement     `json:"body,omitempty"`
}

// AutoItem is one automatic declaration. A nil Extent denotes a scalar.
type AutoItem struct {
	Name   Token  `json:"name"`
	Extent *Token `json:"extent,omitempty"`
}

type StatementKind string

const (
	StmtCompound   StatementKind = "compound"
	StmtAuto       StatementKind = "auto"
	StmtExtrn      StatementKind = "extrn"
	StmtLabel      StatementKind = "label"
	StmtCase       StatementKind = "case"
	StmtDefault    StatementKind = "default"
	StmtIf         StatementKind = "if"
	StmtWhile      StatementKind = "while"
	StmtSwitch     StatementKind = "switch"
	StmtGoto       StatementKind = "goto"
	StmtBreak      StatementKind = "break"
	StmtReturn     StatementKind = "return"
	StmtExpression StatementKind = "expression"
	StmtNull       StatementKind = "null"
)

// Statement uses Body for a controlled or wrapped statement and Else for an
// if's alternative. Compound children and declarations retain source order.
type Statement struct {
	Kind       StatementKind `json:"kind"`
	Position   Position      `json:"position"`
	Statements []*Statement  `json:"statements,omitempty"`
	Autos      []AutoItem    `json:"autos,omitempty"`
	Externals  []Token       `json:"externals,omitempty"`
	Label      *Token        `json:"label,omitempty"`
	CaseValue  *Token        `json:"caseValue,omitempty"`
	Expression *Expression   `json:"expression,omitempty"`
	Body       *Statement    `json:"body,omitempty"`
	Else       *Statement    `json:"else,omitempty"`
}

type ExpressionKind string

const (
	ExprName        ExpressionKind = "name"
	ExprConstant    ExpressionKind = "constant"
	ExprGroup       ExpressionKind = "group"
	ExprPrefix      ExpressionKind = "prefix"
	ExprPostfix     ExpressionKind = "postfix"
	ExprSubscript   ExpressionKind = "subscript"
	ExprCall        ExpressionKind = "call"
	ExprBinary      ExpressionKind = "binary"
	ExprAssignment  ExpressionKind = "assignment"
	ExprConditional ExpressionKind = "conditional"
)

// Expression holds the children applicable to Kind. Token identifies the
// name, literal, operator or opening delimiter. FollowedByCall records whether
// a name is immediately followed by a "(" token for Johnson name resolution.
type Expression struct {
	Kind           ExpressionKind `json:"kind"`
	Token          Token          `json:"token"`
	FollowedByCall bool           `json:"followedByCall,omitempty"`
	Operand        *Expression    `json:"operand,omitempty"`
	Left           *Expression    `json:"left,omitempty"`
	Right          *Expression    `json:"right,omitempty"`
	Base           *Expression    `json:"base,omitempty"`
	Index          *Expression    `json:"index,omitempty"`
	Callee         *Expression    `json:"callee,omitempty"`
	Arguments      []*Expression  `json:"arguments,omitempty"`
	Condition      *Expression    `json:"condition,omitempty"`
	Then           *Expression    `json:"then,omitempty"`
	Else           *Expression    `json:"else,omitempty"`
	height         int
}

// IsLValue reports whether the parsed expression has B's syntactic lvalue form.
func (expr *Expression) IsLValue() bool {
	switch expr.Kind {
	case ExprName, ExprSubscript:
		return true
	case ExprPrefix:
		return expr.Token.Kind == "*"
	case ExprGroup:
		return expr.Operand.IsLValue()
	}
	return false
}
