//go:build !solution

package testequal

import (
	"bytes"
	"fmt"
	"reflect"
)

// AssertEqual checks that expected and actual are equal.
// Marks caller function as having failed but continues execution.
// Returns true iff arguments are equal.
func AssertEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) bool {
	t.Helper()

	supported, eq := equalSupported(expected, actual)

	ok := supported && eq
	if !ok {
		t.Errorf("not equal:\n\texpected: %v\n\tactual  : %v%s",
			expected, actual, formatUserMsg(msgAndArgs...))
	}

	return ok
}

// AssertNotEqual checks that expected and actual are not equal.
// Marks caller function as having failed but continues execution.
// Returns true iff arguments are not equal.
func AssertNotEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) bool {
	t.Helper()

	supported, eq := equalSupported(expected, actual)

	ok := !supported || !eq
	if !ok {
		t.Errorf("equal:\n\texpected: %v\n\tactual  : %v%s",
			expected, actual, formatUserMsg(msgAndArgs...))
	}

	return ok
}

// RequireEqual does the same as AssertEqual but fails caller test immediately.
func RequireEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) {
	t.Helper()

	if !AssertEqual(t, expected, actual, msgAndArgs...) {
		t.FailNow()
	}
}

// RequireNotEqual does the same as AssertNotEqual but fails caller test immediately.
func RequireNotEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) {
	t.Helper()

	if !AssertNotEqual(t, expected, actual, msgAndArgs...) {
		t.FailNow()
	}
}

func formatUserMsg(msgAndArgs ...interface{}) string {
	if len(msgAndArgs) == 0 {
		return ""
	}

	if format, ok := msgAndArgs[0].(string); ok {
		if len(msgAndArgs) > 1 {
			return "\n\tmessage : " + fmt.Sprintf(format, msgAndArgs[1:]...)
		}

		return "\n\tmessage : " + format
	}

	return "\n\tmessage : " + fmt.Sprint(msgAndArgs...)
}

// equalSupported returns (supported, equal) for a restricted set of types.
// Unsupported types are treated as "not equal" for AssertEqual and "not equal (success)" for AssertNotEqual.
func equalSupported(a, b interface{}) (bool, bool) {
	if a == nil || b == nil {
		return true, a == b
	}

	ta, tb := reflect.TypeOf(a), reflect.TypeOf(b)
	if ta != tb {
		return false, false
	}

	switch va := a.(type) {
	case int:
		return true, va == b.(int)
	case int8:
		return true, va == b.(int8)
	case int16:
		return true, va == b.(int16)
	case int32:
		return true, va == b.(int32)
	case int64:
		return true, va == b.(int64)
	case uint8:
		return true, va == b.(uint8)
	case uint16:
		return true, va == b.(uint16)
	case uint32:
		return true, va == b.(uint32)
	case uint64:
		return true, va == b.(uint64)
	case string:
		return true, va == b.(string)

	case []int:
		vb := b.([]int)
		if (va == nil) != (vb == nil) {
			return true, false
		}

		if len(va) != len(vb) {
			return true, false
		}

		for i := range va {
			if va[i] != vb[i] {
				return true, false
			}
		}

		return true, true

	case []byte:
		vb := b.([]byte)
		if (va == nil) != (vb == nil) {
			return true, false
		}

		return true, bytes.Equal(va, vb)

	case map[string]string:
		vb := b.(map[string]string)
		if (va == nil) != (vb == nil) {
			return true, false
		}

		if len(va) != len(vb) {
			return true, false
		}

		for k, v := range va {
			v2, ok := vb[k]
			if !ok || v2 != v {
				return true, false
			}
		}

		return true, true
	}

	return false, false
}
