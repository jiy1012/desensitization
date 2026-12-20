package desensitization

import (
	"errors"
	"reflect"
	"strings"
	"sync"

	"github.com/jiy1012/desensitization/desensitizer/chinese_idcard"
	"github.com/jiy1012/desensitization/desensitizer/chinese_name"
	"github.com/jiy1012/desensitization/desensitizer/email"
	"github.com/jiy1012/desensitization/desensitizer/empty"
	"github.com/jiy1012/desensitization/desensitizer/mask"
	"github.com/jiy1012/desensitization/desensitizer/phone"
)

var desensitizers = map[string]Desensitizer{
	email.Type: email.Operator{}, phone.Type: phone.Operator{},
	chinese_name.Type: chinese_name.Operator{}, chinese_idcard.Type: chinese_idcard.Operator{},
	empty.Type: empty.Operator{}, mask.Type: mask.Operator{},
}
var mu sync.RWMutex

type Desensitizer interface{ Desensitization(in any) (any, error) }

// RegisterDesensitizer registers or replaces a rule. Operators must be safe for concurrent use.
func RegisterDesensitizer(name string, op Desensitizer) error {
	if strings.TrimSpace(name) == "" || op == nil {
		return errors.New("invalid desensitizer name or operator")
	}
	v := reflect.ValueOf(op)
	switch v.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if v.IsNil() {
			return errors.New("nil desensitizer")
		}
	}
	mu.Lock()
	defer mu.Unlock()
	desensitizers[name] = op
	return nil
}

func lookupDesensitizer(name string) (Desensitizer, error) {
	mu.RLock()
	op, ok := desensitizers[name]
	mu.RUnlock()
	if !ok {
		return nil, ErrTypeNotFound
	}
	return op, nil
}

func OperateByRule(name string, in any) (any, error) {
	op, err := lookupDesensitizer(name)
	if err != nil {
		return nil, err
	}
	return op.Desensitization(in)
}
