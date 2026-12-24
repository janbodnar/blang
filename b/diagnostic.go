package b

import "fmt"

// Phase identifies the operation that produced a diagnostic.
type Phase string

const (
	PhaseLex     Phase = "lex"
	PhaseParse   Phase = "parse"
	PhaseResolve Phase = "resolve"
	PhaseCompile Phase = "compile"
	PhaseRuntime Phase = "runtime"
	PhaseHost    Phase = "host"
)

// Code identifies a diagnostic independently of its message.
type Code string

const (
	CodeASCII               Code = "E_ASCII"
	CodeInvalidChar         Code = "E_INVALID_CHAR"
	CodeNameLength          Code = "E_NAME_LENGTH"
	CodeOctalDigit          Code = "E_OCTAL_DIGIT"
	CodeLiteralRange        Code = "E_LITERAL_RANGE"
	CodeEscape              Code = "E_ESCAPE"
	CodeCharConstant        Code = "E_CHAR_CONSTANT"
	CodeUnterminatedString  Code = "E_UNTERMINATED_STRING"
	CodeUnterminatedComment Code = "E_UNTERMINATED_COMMENT"
	CodeNewlineInLiteral    Code = "E_NEWLINE_IN_LITERAL"
	CodeSyntax              Code = "E_SYNTAX"
	CodeLValue              Code = "E_LVALUE"
	CodeNestingLimit        Code = "E_NESTING_LIMIT"
	CodeRedeclaration       Code = "E_REDECLARATION"
	CodeUndefinedInternal   Code = "E_UNDEFINED_INTERNAL"
	CodeUndefinedExternal   Code = "E_UNDEFINED_EXTERNAL"
	CodeEntry               Code = "E_ENTRY"
	CodeExtent              Code = "E_EXTENT"
	CodeCase                Code = "E_CASE"
	CodeDefault             Code = "E_DEFAULT"
	CodeBreak               Code = "E_BREAK"
	CodeCodeLimit           Code = "E_CODE_LIMIT"
	CodeMemory              Code = "E_MEMORY"
	CodeDivZero             Code = "E_DIV_ZERO"
	CodeShiftCount          Code = "E_SHIFT_COUNT"
	CodeAddress             Code = "E_ADDRESS"
	CodeCallTarget          Code = "E_CALL_TARGET"
	CodeGotoTarget          Code = "E_GOTO_TARGET"
	CodeCharEncoding        Code = "E_CHAR_ENCODING"
	CodeArity               Code = "E_ARITY"
	CodeBuiltin             Code = "E_BUILTIN"
	CodeFree                Code = "E_FREE"
	CodeStepLimit           Code = "E_STEP_LIMIT"
	CodeDepthLimit          Code = "E_DEPTH_LIMIT"
	CodeOutputLimit         Code = "E_OUTPUT_LIMIT"
	CodeCancelled           Code = "E_CANCELLED"
	CodeIO                  Code = "E_IO"
	CodeUsage               Code = "E_USAGE"
	CodeExternalCollision   Code = "W_EXTERNAL_COLLISION"
)

// Position is a source location with a zero-based byte offset and one-based
// line and column. The zero value means there is no source location.
type Position struct {
	Filename string `json:"filename,omitempty"`
	Offset   int    `json:"offset"`
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
}

// Diagnostic is the common representation for errors and warnings. Fatal
// diagnostics are returned as *Diagnostic errors.
type Diagnostic struct {
	Phase Phase `json:"phase"`
	Code  Code  `json:"code"`
	Position
	Message string `json:"message"`
}

func (d *Diagnostic) Error() string {
	detail := fmt.Sprintf("%s %s: %s", d.Phase, d.Code, d.Message)
	if d.Line == 0 {
		return detail
	}
	if d.Filename == "" {
		return fmt.Sprintf("%d:%d: %s", d.Line, d.Column, detail)
	}
	return fmt.Sprintf("%s:%d:%d: %s", d.Filename, d.Line, d.Column, detail)
}

func diagnostic(phase Phase, code Code, pos Position, message string) *Diagnostic {
	return &Diagnostic{Phase: phase, Code: code, Position: pos, Message: message}
}
