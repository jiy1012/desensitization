package phone

import (
	"github.com/jiy1012/desensitization/desensitizer/internal/text"
)

const Type = "PHONE"

type Operator struct{}

func (Operator) Desensitization(in any) (any, error) {
	s, err := text.Input(in)
	if err != nil {
		return nil, err
	}
	if s == "" {
		return "", nil
	}
	n := len(s)
	// Short numbers would expose most digits, so hide them entirely.
	if n < 7 {
		return "****", nil
	}
	start := n/2 - 2
	for i := 0; i < n; i++ {
		if i >= start && i < start+4 && s[i] == '*' {
			continue
		}
		if s[i] < '0' || s[i] > '9' {
			return "****", nil
		}
	}
	return s[:start] + "****" + s[start+4:], nil
}
