package empty

const Type = "EMPTY"

type Operator struct{}

// Desensitization returns an empty string when called through OperateByRule.
// Struct tags using EMPTY set the field to its zero value, so the rule also
// works for non-string fields such as int or time.Time.
func (Operator) Desensitization(any) (any, error) {
	return "", nil
}
