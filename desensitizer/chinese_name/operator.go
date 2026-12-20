package chinese_name

import (
	"strings"

	"github.com/jiy1012/desensitization/desensitizer/internal/text"
)

const Type = "CHINESE_NAME"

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
	switch n {
	case 1:
		return "*", nil
	case 2:
		return "*" + string(r[1]), nil
	}
	keep := 1
	if n >= 6 {
		keep = 2
	}
	return string(r[:keep]) + strings.Repeat("*", n-2*keep) + string(r[n-keep:]), nil
}
