package desensitization

import (
	"testing"
	"unicode/utf8"
)

func TestRules(t *testing.T) {
	for _, tc := range []struct{ rule, input, want string }{
		{"PHONE", "13812345678", "138****5678"}, {"PHONE", "123", "****"}, {"PHONE", "123456", "****"}, {"PHONE", "1234567", "1****67"},
		{"EMAIL", "abc", "****"}, {"EMAIL", "a@b@c", "****"}, {"EMAIL", "ab@", "****"},
		{"EMAIL", "张三丰@example.com", "张*丰@example.com"}, {"EMAIL", "example@example.com", "ex***le@example.com"},
		{"CHINESE_NAME", "A", "*"}, {"CHINESE_NAME", "𠮷野家", "𠮷*家"}, {"CHINESE_NAME", "张三", "*三"},
		{"CHINESE_IDCARD", "123456789012345678 ", "123***********5678"}, {"CHINESE_IDCARD", "wrong", "****"},
		{"MASK", "中文测试", "****"}, {"MASK", "abcde", "****"}, {"MASK", "abcdef", "a****f"},
		{"MASK", "abcdefghijkl", "ab****kl"}, {"MASK", "abcdefghijklmnopqrstuvwxyz", "abcd****wxyz"}, {"EMPTY", "abc", ""},
	} {
		t.Run(tc.rule+tc.input, func(t *testing.T) {
			got, err := OperateByRule(tc.rule, tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestNested(t *testing.T) {
	type phone string
	type user struct {
		Phone phone `desensitization:"PHONE"`
	}
	const plain, masked = "13812345678", "138****5678"
	p := phone(plain)
	x := struct {
		P      *user
		Items  []any
		M      map[string]user
		Values [][]*phone `desensitization:"PHONE"`
	}{&user{plain}, []any{user{plain}}, map[string]user{"a": {plain}}, [][]*phone{{&p, nil}}}
	if err := Desensitization(&x); err != nil {
		t.Fatal(err)
	}
	if x.P.Phone != masked || x.Items[0].(user).Phone != masked || x.M["a"].Phone != masked || p != masked {
		t.Fatalf("missed nested field: %+v", x)
	}
}

func FuzzRules(f *testing.F) {
	for _, s := range []string{"", "A", "中文测试", "a@b", "\xff", "13812345678"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, rule := range []string{"EMAIL", "PHONE", "MASK", "CHINESE_NAME", "CHINESE_IDCARD", "EMPTY"} {
			v, err := OperateByRule(rule, s)
			if err != nil || !utf8.ValidString(v.(string)) {
				t.Fatalf("%s: invalid result %q, %v", rule, v, err)
			}
		}
	})
}
