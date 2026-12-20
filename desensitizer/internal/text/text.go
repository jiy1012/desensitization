package text

import (
	"fmt"
	"reflect"
	"unicode/utf8"
)

// Input accepts strings and named string types. Never include the value in errors.
func Input(in any) (string, error) {
	s, ok := in.(string)
	if !ok {
		v := reflect.ValueOf(in)
		if v.Kind() != reflect.String {
			return "", fmt.Errorf("expected string, got %T", in)
		}
		s = v.String()
	}
	if !utf8.ValidString(s) {
		return "****", nil
	}
	return s, nil
}
