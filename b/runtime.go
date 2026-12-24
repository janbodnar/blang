package b

import (
	"errors"
	"fmt"
	"io"
)

// Batch 6 provides character I/O. The remaining registered builtin cells are
// reserved for the runtime library so their numeric tokens stay stable.
func (v *vm) builtin(name string, args []int64, pos Position) (int64, error) {
	switch name {
	case "getchar":
		if len(args) != 0 {
			return 0, diagnostic(PhaseRuntime, CodeArity, pos, "getchar expects zero arguments")
		}
		return v.getchar(pos)
	case "putchar":
		if len(args) != 1 {
			return 0, diagnostic(PhaseRuntime, CodeArity, pos, "putchar expects one argument")
		}
		return args[0], v.putchar(args[0], pos)
	default:
		return 0, diagnostic(PhaseRuntime, CodeBuiltin, pos, fmt.Sprintf("builtin %q is unavailable in this batch", name))
	}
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
