package b

const endOfText = 4

func (p machineProfile) wordMask() uint64 {
	return (uint64(1) << p.wordBits) - 1
}

func (p machineProfile) signedWord(bits uint64) int64 {
	// Shifting through the host sign bit sign-extends the low word bits.
	shift := 64 - p.wordBits
	return int64(bits<<shift) >> shift
}

func (p machineProfile) normalize(word int64) int64 {
	return p.signedWord(uint64(word))
}

// unaryWord implements the arithmetic and logical unary operators. The
// compiler selects the operand context before applying the operator.
func (p machineProfile) unaryWord(op TokenKind, value int64) int64 {
	switch op {
	case "-":
		return p.normalize(-value)
	case "!":
		return boolWord(p.normalize(value) == 0)
	case "~":
		return p.normalize(^value)
	default:
		panic("unexpected unary word operator: " + string(op))
	}
}

// binaryWord consumes values after evaluation. Short-circuiting and assignment
// are compiler concerns. Relational operators compare signed words.
func (p machineProfile) binaryWord(op TokenKind, left, right int64, pos Position) (int64, error) {
	left, right = p.normalize(left), p.normalize(right)
	switch op {
	case "+":
		return p.normalize(left + right), nil
	case "-":
		return p.normalize(left - right), nil
	case "*":
		// Unsigned host multiplication preserves the low word bits even
		// when the full mathematical product exceeds the host width.
		return p.signedWord(uint64(left) * uint64(right)), nil
	case "&":
		return left & right, nil
	case "|":
		return left | right, nil
	case "^":
		return left ^ right, nil
	case "==":
		return boolWord(left == right), nil
	case "!=":
		return boolWord(left != right), nil
	case "<":
		return boolWord(left < right), nil
	case "<=":
		return boolWord(left <= right), nil
	case ">":
		return boolWord(left > right), nil
	case ">=":
		return boolWord(left >= right), nil
	case "/", "%":
		if right == 0 {
			return 0, diagnostic(PhaseRuntime, CodeDivZero, pos, "division by zero")
		}
		if op == "%" {
			return left % right, nil
		}
		return p.normalize(left / right), nil
	case "<<", ">>":
		if right < 0 || right > int64(p.wordBits) {
			return 0, diagnostic(PhaseRuntime, CodeShiftCount, pos, "shift count outside word width")
		}
		bits := uint64(left) & p.wordMask()
		if op == ">>" {
			return p.signedWord(bits >> uint(right)), nil
		}
		return p.signedWord(bits << uint(right)), nil
	default:
		panic("unexpected binary word operator: " + string(op))
	}
}

func boolWord(value bool) int64 {
	if value {
		return 1
	}
	return 0
}

func (p machineProfile) characterMask() uint64 {
	return (uint64(1) << p.characterBits) - 1
}

func (p machineProfile) characterShift(slot int64) uint {
	return uint(int64(p.characterSlots)-1-slot) * p.characterBits
}

func (p machineProfile) stringWords(characters string) int64 {
	// There is always a slot for the implicit EOT, even at a word boundary.
	return int64(len(characters)/p.characterSlots + 1)
}

func (p machineProfile) setCharacter(word int64, slot int64, value int64) int64 {
	shift := p.characterShift(slot)
	mask := p.characterMask()
	return p.signedWord((uint64(word) & ^(mask << shift)) | (uint64(value)&mask)<<shift)
}

func (p machineProfile) codeBase() uint64 {
	return uint64(3) << (p.wordBits - 2)
}

func (p machineProfile) codeShift() uint {
	return p.wordBits - 2 - p.codeIndexBits
}

func (p machineProfile) codeIndex(word int64) (int, bool) {
	bits := uint64(word) & p.wordMask()
	base := p.codeBase()
	shift := p.codeShift()
	stride := uint64(1) << shift
	return int((bits - base) >> shift), bits >= base && (bits-base)%stride == 0
}

func (p machineProfile) isCodeTokenPattern(word int64) bool {
	_, ok := p.codeIndex(word)
	return ok
}
