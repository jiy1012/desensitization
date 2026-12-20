package email

import (
	"strings"
	"unicode/utf8"

	"github.com/jiy1012/desensitization/desensitizer/internal/text"
)

const Type = "EMAIL"

type Operator struct{}

func (Operator) Desensitization(in any) (any, error) {
	s, err := text.Input(in)
	if err != nil {
		return nil, err
	}
	if s == "" {
		return "", nil
	}
	prefix, domain, ok := strings.Cut(s, "@")
	if !ok || prefix == "" || domain == "" || strings.Contains(domain, "@") || strings.ContainsAny(s, " \t\r\n") {
		return "****", nil
	}
	n := utf8.RuneCountInString(prefix)
	if n == 1 {
		return "*@" + domain, nil
	}
	if n == 2 {
		_, size := utf8.DecodeRuneInString(prefix)
		return prefix[:size] + "*@" + domain, nil
	}
	left, right := 0, len(prefix)
	keep := 1
	if n >= 6 {
		keep = 2
	}
	for i := 0; i < keep; i++ {
		_, first := utf8.DecodeRuneInString(prefix[left:])
		left += first
		_, last := utf8.DecodeLastRuneInString(prefix[:right])
		right -= last
	}
	return prefix[:left] + strings.Repeat("*", n-2*keep) + s[right:], nil
}
