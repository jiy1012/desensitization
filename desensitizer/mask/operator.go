package mask

import (
	"github.com/jiy1012/desensitization/desensitizer/internal/text"
)

const Type = "MASK"

type Operator struct{}

// Desensitization keeps at most one third of the characters, split evenly
// between head and tail and capped at four on each side. Strings shorter than
// six characters are fully hidden.
func (Operator) Desensitization(in any) (any, error) {
	s, err := text.Input(in)
	if err != nil {
		return nil, err
	}
	if s == "" {
		return "", nil
	}
	r := []rune(s)
	n := len(r)
	keep := min(n/6, 4)
	if keep == 0 {
		return "****", nil
	}
	return string(r[:keep]) + "****" + string(r[n-keep:]), nil
}
