package b

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Source supplies B text and an optional filename for diagnostics.
type Source struct {
	Filename string
	Text     string
}

// TokenKind identifies a literal, a name, EOF, or an exact keyword or symbol.
type TokenKind string

const (
	TokenEOF       TokenKind = "eof"
	TokenName      TokenKind = "name"
	TokenInteger   TokenKind = "integer"
	TokenCharacter TokenKind = "character"
	TokenString    TokenKind = "string"
)

// Token carries the original spelling, its starting position, and any decoded
// value. Word holds the signed integer or packed character constant. Characters
// holds the decoded bytes of a string, before layout adds its implicit EOT.
type Token struct {
	Kind       TokenKind `json:"kind"`
	Position   Position  `json:"position"`
	Text       string    `json:"text"`
	Word       int64     `json:"word,omitempty"`
	Characters string    `json:"characters,omitempty"`
}

// Lex returns the complete token stream including EOF. The first fatal
// diagnostic ends tokenization. A nil ctx uses context.Background.
func Lex(ctx context.Context, source Source, profile Profile) ([]Token, error) {
	machine, err := profile.machine()
	if err != nil {
		return nil, err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	l := lexer{
		text: source.Text, context: ctx, machine: machine,
		position: Position{Filename: source.Filename, Line: 1, Column: 1},
	}
	if err := l.checkContext(); err != nil {
		return nil, err
	}
	var tokens []Token
	for {
		token, err := l.next()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
		if token.Kind == TokenEOF {
			return tokens, nil
		}
	}
}

type lexer struct {
	text      string
	context   context.Context
	machine   machineProfile
	position  Position
	nextCheck int
}

func (l *lexer) next() (Token, error) {
	for l.position.Offset < len(l.text) {
		remaining := l.text[l.position.Offset:]
		if space(remaining[0]) {
			if err := l.advance(); err != nil {
				return Token{}, err
			}
			continue
		}
		if strings.HasPrefix(remaining, "/*") {
			if err := l.comment(); err != nil {
				return Token{}, err
			}
			continue
		}
		return l.token(remaining)
	}
	if err := l.checkContext(); err != nil {
		return Token{}, err
	}
	return Token{Kind: TokenEOF, Position: l.position}, nil
}

func (l *lexer) token(remaining string) (Token, error) {
	start := l.position
	var token Token
	var err error
	switch first := remaining[0]; {
	case l.nameStart(first):
		token, err = l.name()
	case digit(first):
		token, err = l.number()
	case first == '\'' || first == '"':
		token, err = l.quoted(first)
	default:
		token, err = l.symbol(remaining)
	}
	if err != nil {
		return Token{}, err
	}
	token.Position = start
	token.Text = l.text[start.Offset:l.position.Offset]
	return token, nil
}

func (l *lexer) nameStart(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' ||
		c == '_' || c == '\b' || c == '.' && l.machine.dotInName
}

func (l *lexer) name() (Token, error) {
	start := l.position
	for l.position.Offset < len(l.text) {
		c := l.text[l.position.Offset]
		if !l.nameStart(c) && !digit(c) {
			break
		}
		if l.position.Offset-start.Offset == l.machine.nameLimit {
			return Token{}, diagnostic(PhaseLex, CodeNameLength, start,
				fmt.Sprintf("names may contain at most %d characters", l.machine.nameLimit))
		}
		if err := l.advance(); err != nil {
			return Token{}, err
		}
	}
	name := l.text[start.Offset:l.position.Offset]
	switch name {
	case "auto", "extrn", "case", "if", "else", "while", "switch", "goto", "return":
		return Token{Kind: TokenKind(name)}, nil
	}
	if slices.Contains(l.machine.extraKeywords, name) {
		return Token{Kind: TokenKind(name)}, nil
	}
	return Token{Kind: TokenName}, nil
}

func (l *lexer) number() (Token, error) {
	start := l.position
	base := uint64(10)
	if l.text[start.Offset] == '0' {
		base = 8
	}
	var value uint64
	mask := l.machine.wordMask()
	for l.position.Offset < len(l.text) {
		c := l.text[l.position.Offset]
		if !digit(c) {
			break
		}
		d := uint64(c - '0')
		if base == 8 && d >= 8 && l.machine.strictOctal {
			return Token{}, diagnostic(PhaseLex, CodeOctalDigit, l.position,
				fmt.Sprintf("digit %c is invalid in an octal literal", c))
		}
		// Check before multiplying, even for literals longer than a host integer.
		if value > (mask-d)/base {
			return Token{}, diagnostic(PhaseLex, CodeLiteralRange, start,
				fmt.Sprintf("integer literal exceeds the unsigned %d-bit word range", l.machine.wordBits))
		}
		value = value*base + d
		if err := l.advance(); err != nil {
			return Token{}, err
		}
	}
	return Token{Kind: TokenInteger, Word: l.machine.signedWord(value)}, nil
}

func (l *lexer) quoted(quote byte) (Token, error) {
	start := l.position
	if err := l.advance(); err != nil {
		return Token{}, err
	}
	var decoded strings.Builder
	var packed uint64
	count := 0
	for l.position.Offset < len(l.text) {
		if l.text[l.position.Offset] == quote {
			if err := l.advance(); err != nil {
				return Token{}, err
			}
			if quote == '"' {
				return Token{Kind: TokenString, Characters: decoded.String()}, nil
			}
			if count == 0 {
				return Token{}, diagnostic(PhaseLex, CodeCharConstant, start, "empty character constant")
			}
			return Token{Kind: TokenCharacter, Word: l.machine.signedWord(packed)}, nil
		}
		c, err := l.quotedByte()
		if err != nil {
			return Token{}, err
		}
		if quote == '"' {
			decoded.WriteByte(c)
			continue
		}
		count++
		if count > l.machine.characterSlots {
			return Token{}, diagnostic(PhaseLex, CodeCharConstant, start,
				fmt.Sprintf("character constants may hold at most %d characters", l.machine.characterSlots))
		}
		packed = packed<<l.machine.characterBits | uint64(c)
	}
	return Token{}, diagnostic(PhaseLex, CodeUnterminatedString, start, "unterminated quoted literal")
}

func (l *lexer) quotedByte() (byte, error) {
	start := l.position
	c := l.text[start.Offset]
	escaped := c == '*'
	if escaped {
		if err := l.advance(); err != nil {
			return 0, err
		}
		if l.position.Offset == len(l.text) {
			return 0, diagnostic(PhaseLex, CodeEscape, start, "incomplete escape")
		}
		c = l.text[l.position.Offset]
	}
	if c == '\r' || c == '\n' {
		return 0, diagnostic(PhaseLex, CodeNewlineInLiteral, l.position, "raw newline in quoted literal")
	}
	if c >= 128 {
		return 0, l.invalidByte(c)
	}
	if escaped {
		// The columns in these two strings are the escape spelling and value.
		index := strings.IndexByte("0e()t*'\"n", c)
		if index < 0 {
			return 0, diagnostic(PhaseLex, CodeEscape, start, fmt.Sprintf("unknown escape *%c", c))
		}
		c = "\x00\x04{}\t*'\"\n"[index]
	}
	return c, l.advance()
}

func (l *lexer) comment() error {
	start := l.position
	// The caller matched the opener, so neither of these bytes is a newline.
	if err := l.advance(); err != nil {
		return err
	}
	if err := l.advance(); err != nil {
		return err
	}
	for l.position.Offset < len(l.text) {
		remaining := l.text[l.position.Offset:]
		if strings.HasPrefix(remaining, "*/") {
			if err := l.advance(); err != nil {
				return err
			}
			return l.advance()
		}
		c := remaining[0]
		if c >= 128 || c == 127 || c < ' ' && c != '\b' && !space(c) {
			return l.invalidByte(c)
		}
		if err := l.advance(); err != nil {
			return err
		}
	}
	return diagnostic(PhaseLex, CodeUnterminatedComment, start, "unterminated comment")
}

func (l *lexer) symbol(remaining string) (Token, error) {
	// All supported symbols and operators are at most three bytes long.
	for width := min(3, len(remaining)); width > 0; width-- {
		spelling := remaining[:width]
		if commonSymbol(spelling) || slices.Contains(l.machine.extraOperators, spelling) {
			for range width {
				if err := l.advance(); err != nil {
					return Token{}, err
				}
			}
			return Token{Kind: TokenKind(spelling)}, nil
		}
	}
	return Token{}, l.invalidByte(remaining[0])
}

func commonSymbol(spelling string) bool {
	switch spelling {
	case "(", ")", "[", "]", "{", "}", ",", ";", ":", "?",
		"+", "-", "*", "/", "%", "&", "|", "!", "<", ">", "++", "--",
		"==", "!=", "<=", ">=", "<<", ">>",
		"=", "=|", "=&", "===", "=!=", "=<", "=<=", "=>", "=>=", "=<<", "=>>",
		"=+", "=-", "=%", "=*", "=/":
		return true
	}
	return false
}

func digit(c byte) bool {
	return c >= '0' && c <= '9'
}

func space(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\r', '\f', '\v':
		return true
	}
	return false
}

func (l *lexer) invalidByte(c byte) error {
	if c >= 128 {
		return diagnostic(PhaseLex, CodeASCII, l.position,
			fmt.Sprintf("source must be ASCII (found byte 0x%02x)", c))
	}
	return diagnostic(PhaseLex, CodeInvalidChar, l.position,
		fmt.Sprintf("invalid source character %q", c))
}

// advance consumes one source character or a CRLF pair. Columns count tab
// stops rather than bytes, while Offset always indexes the original text.
func (l *lexer) advance() error {
	if l.position.Offset >= l.nextCheck {
		if err := l.checkContext(); err != nil {
			return err
		}
		l.nextCheck = l.position.Offset + 1024
	}
	c := l.text[l.position.Offset]
	l.position.Offset++
	switch c {
	case '\r', '\n':
		if c == '\r' && l.position.Offset < len(l.text) && l.text[l.position.Offset] == '\n' {
			l.position.Offset++
		}
		l.position.Line++
		l.position.Column = 1
	case '\t':
		l.position.Column += 8 - (l.position.Column-1)%8
	default:
		l.position.Column++
	}
	return nil
}

func (l *lexer) checkContext() error {
	if err := l.context.Err(); err != nil {
		return diagnostic(PhaseLex, CodeCancelled, l.position, err.Error())
	}
	return nil
}
