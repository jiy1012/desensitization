package desensitization

import (
	"errors"
	"sync"
	"testing"
)

type testRule func(any) (any, error)

func (r testRule) Desensitization(v any) (any, error) { return r(v) }

func TestErrors(t *testing.T) {
	if err := Desensitization(TestCommonFields{}); !errors.Is(err, ErrParamsShouldBePtr) {
		t.Fatal(err)
	}
	for _, op := range []Desensitizer{nil, testRule(nil), (*testRule)(nil)} {
		if RegisterDesensitizer("BAD", op) == nil {
			t.Fatal("accepted nil rule")
		}
	}
	if RegisterDesensitizer(" ", testRule(func(any) (any, error) { return nil, nil })) == nil {
		t.Fatal("accepted blank name")
	}
	for _, val := range []any{nil, struct{}{}} {
		if err := RegisterDesensitizer("INVALID", testRule(func(any) (any, error) { return val, nil })); err != nil {
			t.Fatal(err)
		}
		x := struct {
			S string `desensitization:"INVALID"`
		}{"secret"}
		if err := Desensitization(&x); !errors.Is(err, ErrInvalidResult) {
			t.Fatal(err)
		}
	}
	x := struct {
		S string `desensitization:"UNKNOWN"`
	}{}
	if err := Desensitization(&x); !errors.Is(err, ErrTypeNotFound) {
		t.Fatal(err)
	}
	if _, err := OperateByRule("PHONE", 123); err == nil {
		t.Fatal("accepted number")
	}
}

func TestCycles(t *testing.T) {
	type node struct{ Next *node }
	n := &node{}
	n.Next = n
	m := map[string]any{}
	m["self"] = m
	s := make([]any, 1)
	s[0] = s
	for _, v := range []any{n, m, s} {
		if err := Desensitization(v); !errors.Is(err, ErrCycle) {
			t.Fatalf("%T: %v", v, err)
		}
	}
	// Each list node costs one level, so long lists stay below the limit.
	n = nil
	for i := 0; i < 5000; i++ {
		n = &node{n}
	}
	if err := Desensitization(n); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < maxDepth; i++ {
		n = &node{n}
	}
	if err := Desensitization(n); !errors.Is(err, ErrDepth) {
		t.Fatal(err)
	}
}

func TestContainers(t *testing.T) {
	x := struct {
		A [2]any         `desensitization:"PHONE"`
		M map[string]any `desensitization:"PHONE"`
	}{[2]any{"13812345678", nil}, map[string]any{"a": "13812345678"}}
	for i := 0; i < 2; i++ {
		if err := Desensitization(&x); err != nil {
			t.Fatal(err)
		}
		if x.A[0] != "138****5678" || x.M["a"] != "138****5678" {
			t.Fatal(x)
		}
	}
	var obj any = TestCommonFields{Phone: "13812345678"}
	ptr := &obj
	if err := Desensitization(&ptr); err != nil || obj.(TestCommonFields).Phone != "138****5678" {
		t.Fatal(obj, err)
	}
}

func TestConcurrentRegistration(t *testing.T) {
	type item struct {
		S string `desensitization:"TEST_CHANGE"`
	}
	set := func(s string) {
		if err := RegisterDesensitizer("TEST_CHANGE", testRule(func(any) (any, error) { return s, nil })); err != nil {
			t.Error(err)
		}
	}
	check := func(want string) {
		x := item{}
		if err := Desensitization(&x); err != nil || x.S == "" || (want != "" && x.S != want) {
			t.Error(x, err)
		}
	}
	set("first")
	check("first")
	set("second")
	check("second")
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				set("third")
				check("")
			}
		}()
	}
	wg.Wait()
}
