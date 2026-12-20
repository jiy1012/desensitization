package desensitization

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

type contact struct {
	Phone string `json:"phone" desensitization:"PHONE"`
}

type profile struct {
	Email string `json:"email" desensitization:"EMAIL"`
}

type embeddedUser struct {
	contact
	*profile
	Name string `json:"name"`
}

func TestUnexportedEmbeddedStruct(t *testing.T) {
	u := embeddedUser{contact{"13812345678"}, &profile{"example@example.com"}, "user"}
	if err := Desensitization(&u); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); strings.Contains(got, "13812345678") || strings.Contains(got, "example@") ||
		!strings.Contains(got, "138****5678") || !strings.Contains(got, "ex***le@example.com") {
		t.Fatalf("embedded fields leaked: %s", got)
	}
	// A nil embedded pointer is skipped.
	if err := Desensitization(&embeddedUser{}); err != nil {
		t.Fatal(err)
	}
}

func TestEmptyClearsAnyType(t *testing.T) {
	s := "secret"
	x := struct {
		N   int       `desensitization:"EMPTY"`
		T   time.Time `desensitization:"EMPTY"`
		P   *string   `desensitization:"EMPTY"`
		C   contact   `desensitization:"EMPTY"`
		Any any       `desensitization:"EMPTY"`
		F   []float64 `desensitization:"EMPTY"`
	}{42, time.Now(), &s, contact{"13812345678"}, 7, []float64{1.5}}
	if err := Desensitization(&x); err != nil {
		t.Fatal(err)
	}
	if x.N != 0 || !x.T.IsZero() || s != "" || x.C.Phone != "" || x.Any != 0 || x.F[0] != 0 {
		t.Fatalf("not cleared: %+v", x)
	}
}

func TestRejectIntegerResultForString(t *testing.T) {
	if err := RegisterDesensitizer("TEST_INT", testRule(func(any) (any, error) { return 0, nil })); err != nil {
		t.Fatal(err)
	}
	x := struct {
		S string `desensitization:"TEST_INT"`
	}{"secret"}
	if err := Desensitization(&x); !errors.Is(err, ErrInvalidResult) {
		t.Fatalf("got %v, field %q", err, x.S)
	}
}
