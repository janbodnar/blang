package b

import (
	"errors"
	"fmt"
	"io"
	"strconv"
)

func (v *vm) builtin(name string, args []int64, pos Position) (int64, error) {
	want := 0
	switch name {
	case "getchar", "exit":
	case "putchar", "getvec":
		want = 1
	case "char", "rlsevec":
		want = 2
	case "lchar":
		want = 3
	case "printf":
		return 0, v.printf(args, pos)
	default:
		return 0, diagnostic(PhaseRuntime, CodeBuiltin, pos, fmt.Sprintf("unknown builtin %q", name))
	}
	if len(args) != want {
		return 0, diagnostic(PhaseRuntime, CodeArity, pos,
			fmt.Sprintf("%s expects %d arguments", name, want))
	}
	switch name {
	case "char":
		return v.memory.char(args[0], args[1], pos)
	case "lchar":
		return v.memory.lchar(args[0], args[1], args[2], pos)
	case "getchar":
		return v.getchar(pos)
	case "putchar":
		return args[0], v.putchar(args[0], pos)
	case "getvec":
		return v.memory.getvec(args[0], pos)
	case "rlsevec":
		return v.memory.rlsevec(args[0], args[1], pos)
	case "exit":
		// The dispatch loop ends and returns the zero result pushed by invoke.
		v.fn = nil
		return 0, nil
	}
	panic("unhandled builtin: " + name)
}

func (v *vm) printf(args []int64, pos Position) error {
	if len(args) == 0 {
		return diagnostic(PhaseRuntime, CodeArity, pos, "printf requires a format")
	}
	if v.program.layout.profile == Johnson && len(args) > 11 {
		return diagnostic(PhaseRuntime, CodeArity, pos, "printf accepts at most ten data arguments")
	}
	format, data := args[0], args[1:]
	for index := int64(0); ; index++ {
		c, err := v.memory.char(format, index, pos)
		if err != nil || c == endOfText {
			return err
		}
		if c != '%' {
			if err := v.emitByte(uint64(c), pos); err != nil {
				return err
			}
			continue
		}
		index++
		c, err = v.memory.char(format, index, pos)
		if err != nil {
			return err
		}
		switch c {
		case 'd', 'o', 'c', 's':
			if len(data) == 0 {
				return diagnostic(PhaseRuntime, CodeArity, pos, "missing printf conversion argument")
			}
			if err := v.printConversion(c, data[0], pos); err != nil {
				return err
			}
			data = data[1:]
		default:
			if err := v.emitByte('%', pos); err != nil {
				return err
			}
			if c == endOfText {
				return nil
			}
			if c != '%' {
				if err := v.emitByte(uint64(c), pos); err != nil {
					return err
				}
			}
		}
	}
}

func (v *vm) printConversion(conversion, value int64, pos Position) error {
	var number string
	switch conversion {
	case 'c':
		return v.putchar(value, pos)
	case 's':
		for index := int64(0); ; index++ {
			c, err := v.memory.char(value, index, pos)
			if err != nil || c == endOfText {
				return err
			}
			if err := v.emitByte(uint64(c), pos); err != nil {
				return err
			}
		}
	case 'd':
		number = strconv.FormatInt(value, 10)
	case 'o':
		if v.program.layout.profile == Johnson {
			number = strconv.FormatUint(uint64(value)&v.memory.machine.wordMask(), 8)
		} else {
			number = strconv.FormatInt(value, 8)
		}
	}
	for i := 0; i < len(number); i++ {
		if err := v.memory.work.charge(1, pos); err != nil {
			return err
		}
		if err := v.emitByte(uint64(number[i]), pos); err != nil {
			return err
		}
	}
	return nil
}

func (v *vm) getchar(pos Position) (int64, error) {
	var buffer [1]byte
	for {
		if err := v.memory.work.charge(1, pos); err != nil {
			return 0, err
		}
		if v.input == nil || errors.Is(v.inputError, io.EOF) {
			return endOfText, nil
		}
		if v.inputError != nil {
			return 0, diagnostic(PhaseRuntime, CodeIO, pos, v.inputError.Error())
		}
		n, err := v.input.Read(buffer[:])
		v.inputError = err
		if n > 0 {
			return int64(buffer[0]), nil
		}
		if errors.Is(err, io.EOF) {
			return endOfText, nil
		}
		if err != nil {
			return 0, diagnostic(PhaseRuntime, CodeIO, pos, err.Error())
		}
	}
}

func (v *vm) putchar(word int64, pos Position) error {
	machine := v.memory.machine
	for slot := 0; slot < machine.characterSlots; slot++ {
		if err := v.memory.work.charge(1, pos); err != nil {
			return err
		}
		character := (uint64(word) >> machine.characterShift(int64(slot))) & machine.characterMask()
		if character == 0 || character == endOfText {
			continue
		}
		if err := v.emitByte(character, pos); err != nil {
			return err
		}
	}
	return nil
}

func (v *vm) emitByte(character uint64, pos Position) error {
	if character > 255 {
		return diagnostic(PhaseRuntime, CodeCharEncoding, pos, "character is outside the host byte range")
	}
	if v.stats.OutputBytes == v.maxOutput {
		return diagnostic(PhaseRuntime, CodeOutputLimit, pos, "output byte limit exceeded")
	}
	if err := v.memory.work.charge(1, pos); err != nil {
		return err
	}
	n, err := v.output.Write([]byte{byte(character)})
	if n == 1 {
		v.stats.OutputBytes++
	}
	if err == nil && n != 1 {
		err = io.ErrShortWrite
	}
	if err != nil {
		return diagnostic(PhaseRuntime, CodeIO, pos, err.Error())
	}
	return nil
}
