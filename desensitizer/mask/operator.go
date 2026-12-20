package mask

import (
	"github.com/jiy1012/desensitization/desensitizer/internal/text"
)

const Type = "MASK"

type Operator struct{}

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
	if n < 5 {
		return "****", nil
	}
	keep := 2
	if n >= 12 {
		keep = 4
	}
	return string(r[:keep]) + "****" + string(r[n-keep:]), nil
}
