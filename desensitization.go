package desensitization

import (
	"errors"
	"fmt"
	"reflect"
	"sync"

	"github.com/jiy1012/desensitization/desensitizer/empty"
)

var (
	ErrInvalidResult = errors.New("invalid desensitizer result")
	ErrCycle         = errors.New("cyclic reference during desensitization")
	ErrDepth         = errors.New("desensitization reference depth exceeds 10000")
)

// maxDepth limits nested pointers, interfaces, slices and maps. Structs and
// arrays are not counted because their nesting is bounded by the type itself.
const maxDepth = 10000

// Desensitization modifies obj in place. On error, discard the partially processed result.
func Desensitization(obj any) error {
	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Struct || v.Kind() == reflect.Array {
		return ErrParamsShouldBePtr
	}
	return walk(v, "", nil, 0)
}

type fieldInfo struct {
	index      int
	name, rule string
}

var fieldsByType sync.Map // reflect.Type -> []fieldInfo; never cache operator instances.

func fieldsFor(t reflect.Type) []fieldInfo {
	if f, ok := fieldsByType.Load(t); ok {
		return f.([]fieldInfo)
	}
	var fields []fieldInfo
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		// encoding/json promotes fields of unexported embedded structs, so they
		// must be traversed as well. Their exported fields remain settable.
		if !f.IsExported() && !isEmbeddedStruct(f) {
			continue
		}
		rule := f.Tag.Get(TagKey)
		if rule == "" && !needsTraversal(f.Type.Kind()) {
			continue
		}
		fields = append(fields, fieldInfo{i, f.Name, rule})
	}
	actual, _ := fieldsByType.LoadOrStore(t, fields)
	return actual.([]fieldInfo)
}

func isEmbeddedStruct(f reflect.StructField) bool {
	if !f.Anonymous {
		return false
	}
	t := f.Type
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Kind() == reflect.Struct
}

// Track only active ancestors, not siblings that happen to share storage.
type ancestor struct {
	typ    reflect.Type
	ptr    uintptr
	length int
	parent *ancestor
}

func walk(v reflect.Value, rule string, path *ancestor, depth int) error {
	switch v.Kind() {
	case reflect.Invalid:
		return nil
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface:
		if depth++; depth > maxDepth {
			return ErrDepth
		}
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map:
		if v.IsNil() {
			return nil
		}
		current := ancestor{typ: v.Type(), ptr: v.Pointer(), parent: path}
		if v.Kind() == reflect.Slice {
			current.length = v.Len()
		}
		for p := path; p != nil; p = p.parent {
			if p.ptr == current.ptr && p.typ == current.typ && p.length == current.length {
				return ErrCycle
			}
		}
		path = &current
	}
	switch v.Kind() {
	case reflect.Pointer:
		return walk(v.Elem(), rule, path, depth)
	case reflect.Interface:
		if v.IsNil() {
			return nil
		}
		elem := v.Elem()
		switch elem.Kind() {
		case reflect.Pointer, reflect.Map, reflect.Slice:
			return walk(elem, rule, path, depth)
		}
		if !v.CanSet() {
			return ErrParamsShouldBePtr
		}
		tmp := reflect.New(elem.Type()).Elem()
		tmp.Set(elem)
		if err := walk(tmp, rule, path, depth); err != nil {
			return err
		}
		v.Set(tmp)
	case reflect.Struct:
		if rule != "" {
			return processField(v, rule)
		}
		for _, f := range fieldsFor(v.Type()) {
			if err := walk(v.Field(f.index), f.rule, path, depth); err != nil {
				return fmt.Errorf("%s: %w", f.name, err)
			}
		}
	case reflect.Slice, reflect.Array:
		if rule == "" && !needsTraversal(v.Type().Elem().Kind()) {
			return nil
		}
		for i := 0; i < v.Len(); i++ {
			if err := walk(v.Index(i), rule, path, depth); err != nil {
				return fmt.Errorf("[%d]: %w", i, err)
			}
		}
	case reflect.Map:
		if rule == "" && !needsTraversal(v.Type().Elem().Kind()) {
			return nil
		}
		it := v.MapRange()
		for it.Next() {
			key := it.Key()
			// NaN keys cannot be updated by SetMapIndex.
			if !key.Equal(key) {
				return errors.New("cannot update non-reflexive map key")
			}
			elem := reflect.New(v.Type().Elem()).Elem()
			elem.SetIterValue(it)
			if err := walk(elem, rule, path, depth); err != nil {
				return fmt.Errorf("map value: %w", err)
			}
			v.SetMapIndex(key, elem)
		}
	default:
		if rule != "" {
			return processField(v, rule)
		}
	}
	return nil
}

func needsTraversal(k reflect.Kind) bool {
	switch k {
	case reflect.Struct, reflect.Array, reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice:
		return true
	}
	return false
}

func isInteger(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return true
	}
	return false
}

func processField(field reflect.Value, rule string) error {
	if !field.CanSet() {
		return ErrParamsShouldBePtr
	}
	op, err := lookupDesensitizer(rule)
	if err != nil {
		return err
	}
	// The built-in EMPTY rule clears fields of any type, such as int or time.Time.
	if _, ok := op.(empty.Operator); ok {
		field.SetZero()
		return nil
	}
	result, err := op.Desensitization(field.Interface())
	if err != nil {
		return err
	}
	value := reflect.ValueOf(result)
	if !value.IsValid() {
		return ErrInvalidResult
	}
	// Go converts integers to strings as runes, e.g. 0 becomes "\x00".
	if field.Kind() == reflect.String && isInteger(value.Kind()) {
		return fmt.Errorf("%w: integer %T to %s", ErrInvalidResult, result, field.Type())
	}
	if value.Type().AssignableTo(field.Type()) {
		field.Set(value)
		return nil
	}
	if !value.CanConvert(field.Type()) {
		return fmt.Errorf("%w: %T to %s", ErrInvalidResult, result, field.Type())
	}
	field.Set(value.Convert(field.Type()))
	return nil
}
