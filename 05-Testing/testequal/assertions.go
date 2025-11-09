//go:build !solution

package testequal

<<<<<<< HEAD
func AssertEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) bool {
	t.Helper()

	if eq(expected, actual) {
		return true
	}

	t.Errorf("not equal:\n\texpected: %v\n\tactual  : %v", expected, actual)

	if len(msgAndArgs) > 0 {
		if fmtStr, ok := msgAndArgs[0].(string); ok {
			t.Errorf(fmtStr, msgAndArgs[1:]...)
		} else {
			t.Errorf("%v", msgAndArgs...)
		}
	} else {
		t.Errorf("message : ")
	}

	return false
}

func AssertNotEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) bool {
	t.Helper()

	if !eq(expected, actual) {
		return true
	}

	t.Errorf("equal:\n\texpected: %v\n\tactual  : %v", expected, actual)

	if len(msgAndArgs) > 0 {
		if fmtStr, ok := msgAndArgs[0].(string); ok {
			t.Errorf(fmtStr, msgAndArgs[1:]...)
		} else {
			t.Errorf("%v", msgAndArgs...)
		}
	} else {
		t.Errorf("message : ")
	}

	return false
}

func RequireEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) {
	t.Helper()

	if !AssertEqual(t, expected, actual, msgAndArgs...) {
		t.FailNow()
	}
}

func RequireNotEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) {
	t.Helper()

	if !AssertNotEqual(t, expected, actual, msgAndArgs...) {
		t.FailNow()
	}
}

func eq(a, b interface{}) bool {
	switch ea := a.(type) {
	case string:
		eb, ok := b.(string)
		return ok && ea == eb

	case int:
		eb, ok := b.(int)
		return ok && ea == eb
	case int8:
		eb, ok := b.(int8)
		return ok && ea == eb
	case int16:
		eb, ok := b.(int16)
		return ok && ea == eb
	case int32:
		eb, ok := b.(int32)
		return ok && ea == eb
	case int64:
		eb, ok := b.(int64)
		return ok && ea == eb

	case uint:
		eb, ok := b.(uint)
		return ok && ea == eb
	case uint8:
		eb, ok := b.(uint8)
		return ok && ea == eb
	case uint16:
		eb, ok := b.(uint16)
		return ok && ea == eb
	case uint32:
		eb, ok := b.(uint32)
		return ok && ea == eb
	case uint64:
		eb, ok := b.(uint64)
		return ok && ea == eb

	case []int:
		eb, ok := b.([]int)
		if !ok {
			return false
		}

		if (ea == nil) != (eb == nil) {
			return false
		}

		if ea == nil {
			return true
		}

		if len(ea) != len(eb) {
			return false
		}

		for i := range ea {
			if ea[i] != eb[i] {
				return false
			}
		}

		return true

	case []byte:
		eb, ok := b.([]byte)
		if !ok {
			return false
		}

		if (ea == nil) != (eb == nil) {
			return false
		}

		if ea == nil {
			return true
		}

		if len(ea) != len(eb) {
			return false
		}

		for i := range ea {
			if ea[i] != eb[i] {
				return false
			}
		}

		return true

	case map[string]string:
		eb, ok := b.(map[string]string)
		if !ok {
			return false
		}

		if (ea == nil) != (eb == nil) {
			return false
		}

		if ea == nil {
			return true
		}

		if len(ea) != len(eb) {
			return false
		}

		for k, v := range ea {
			if eb[k] != v {
				return false
			}
		}

		return true
	}

	return false
=======
// AssertEqual checks that expected and actual are equal.
//
// Marks caller function as having failed but continues execution.
//
// Returns true iff arguments are equal.
func AssertEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) bool {
	panic("implement me")
}

// AssertNotEqual checks that expected and actual are not equal.
//
// Marks caller function as having failed but continues execution.
//
// Returns true iff arguments are not equal.
func AssertNotEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) bool {
	panic("implement me")
}

// RequireEqual does the same as AssertEqual but fails caller test immediately.
func RequireEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) {
	panic("implement me")
}

// RequireNotEqual does the same as AssertNotEqual but fails caller test immediately.
func RequireNotEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) {
	panic("implement me")
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}
