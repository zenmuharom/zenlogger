package zenlogger

import "testing"

type namedString string

// A value whose Kind is String but whose type is not string (MaskType, or a
// slice of ZenField, which carries one) used to panic on value.(string).
func TestNamedStringValuesDoNotPanic(t *testing.T) {
	l := NewZenlogger()
	l.Info("named", ZenField{Key: "a", Value: namedString("hello")})
	l.Info("nested fields", ZenField{Key: "request", Value: []ZenField{
		{Key: "url", Value: "http://example.test"},
		{Key: "body", Value: `{"password":"p"}`},
	}})
}
