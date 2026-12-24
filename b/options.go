package b

import (
	"context"
	"fmt"
)

const (
	DefaultMaxSteps  = 50_000_000
	DefaultMaxDepth  = 1_024
	DefaultMaxOutput = 1_048_576

	// ParserNestingLimit bounds statement nesting, expression recursion and
	// the height of expression trees built by the parser.
	ParserNestingLimit = 512
)

// Options supplies cancellation and per-run budgets. A nil Context uses
// context.Background. A zero budget uses the profile's default. Explicit
// budgets must be positive, and MaxMemory may not exceed the profile's cap.
type Options struct {
	Context   context.Context
	MaxSteps  int64 // Work units, including VM instructions and runtime loop work.
	MaxMemory int64 // VM words, including address zero.
	MaxDepth  int64 // Simultaneously active user-function frames.
	MaxOutput int64 // Output bytes.
}

// ResolveOptions fills in defaults and validates budgets without allocating
// execution state. An invalid profile or budget returns a host diagnostic.
func ResolveOptions(profile Profile, options Options) (Options, error) {
	machine, err := profile.machine()
	if err != nil {
		return Options{}, err
	}

	limits := []struct {
		name         string
		value        *int64
		defaultValue int64
	}{
		{"MaxSteps", &options.MaxSteps, DefaultMaxSteps},
		{"MaxMemory", &options.MaxMemory, machine.memoryWords},
		{"MaxDepth", &options.MaxDepth, DefaultMaxDepth},
		{"MaxOutput", &options.MaxOutput, DefaultMaxOutput},
	}
	for _, limit := range limits {
		switch {
		case *limit.value < 0:
			return Options{}, diagnostic(PhaseHost, CodeUsage, Position{},
				fmt.Sprintf("%s must be positive when supplied", limit.name))
		case *limit.value == 0:
			*limit.value = limit.defaultValue
		}
	}
	if options.MaxMemory > machine.memoryWords {
		return Options{}, diagnostic(PhaseHost, CodeUsage, Position{},
			fmt.Sprintf("MaxMemory exceeds the %s limit of %d words", profile, machine.memoryWords))
	}
	if options.Context == nil {
		options.Context = context.Background()
	}
	return options, nil
}
