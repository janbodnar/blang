// Package b implements the Thompson and Johnson profiles of the B language.
package b

import "fmt"

// Profile selects the source dialect and target word representation.
type Profile string

const (
	Thompson Profile = "thompson"
	Johnson  Profile = "johnson"

	DefaultProfile = Thompson
)

// ParseProfile accepts the two exact, case-sensitive profile names.
func ParseProfile(name string) (Profile, error) {
	profile := Profile(name)
	if _, err := profile.machine(); err != nil {
		return "", err
	}
	return profile, nil
}

type machineProfile struct {
	wordBits       uint
	addressBits    uint
	codeIndexBits  uint
	characterBits  uint
	characterSlots int
	memoryWords    int64
	nameLimit      int
	dotInName      bool
	strictOctal    bool
	extraKeywords  []string
	extraOperators []string

	bareAutoExtent      bool
	bareSwitchSelector  bool
	unbracketedSequence bool
}

func (p Profile) machine() (machineProfile, error) {
	switch p {
	case Thompson:
		return machineProfile{
			wordBits: 16, addressBits: 16, codeIndexBits: 14, characterBits: 8, characterSlots: 2,
			memoryWords: 49_152, nameLimit: 8,
			bareAutoExtent: true, bareSwitchSelector: true, unbracketedSequence: true,
		}, nil
	case Johnson:
		return machineProfile{
			wordBits: 36, addressBits: 18, codeIndexBits: 16, characterBits: 9, characterSlots: 4,
			memoryWords: 262_144, nameLimit: 8,
			dotInName: true, strictOctal: true,
			extraKeywords: []string{"default", "break"}, extraOperators: []string{"~", "^", "=^"},
		}, nil
	default:
		return machineProfile{}, diagnostic(PhaseHost, CodeUsage, Position{},
			fmt.Sprintf("unknown profile %q (expected thompson or johnson)", p))
	}
}
