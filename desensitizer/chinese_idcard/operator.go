package chinese_idcard

import (
	"strings"

	"github.com/jiy1012/desensitization/desensitizer/internal/text"
)

const Type = "CHINESE_IDCARD"

type Operator struct{}

func (Operator) Desensitization(in any) (any, error) {
	s, err := text.Input(in)
	if err != nil {
		return nil, err
	}
	if s == "" {
		return "", nil
	}
	s = strings.TrimSpace(s)
	n := len(s)
	if n != 15 && n != 18 {
		return "****", nil
	}
	for i, c := range s {
		if i >= 3 && i < n-4 && c == '*' {
			continue
		}
		if i == 17 && (c == 'X' || c == 'x') {
			continue
		}
		if c < '0' || c > '9' {
			return "****", nil
		}
	}
	return s[:3] + strings.Repeat("*", n-7) + s[n-4:], nil
}
