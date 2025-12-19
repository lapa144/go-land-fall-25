//go:build !solution

package illegal

import (
	"reflect"
	"unsafe"
)

func SetPrivateField(obj interface{}, name string, value interface{}) {
	v := reflect.ValueOf(obj)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		panic("obj must be non-nil pointer")
	}

	s := v.Elem()
	if s.Kind() != reflect.Struct {
		panic("obj must point to struct")
	}

	st := s.Type()

	sf, ok := st.FieldByName(name)
	if !ok {
		panic("field not found")
	}

	base := unsafe.Pointer(s.UnsafeAddr())
	fp := unsafe.Pointer(uintptr(base) + sf.Offset)

	fv := reflect.NewAt(sf.Type, fp).Elem()

	val := reflect.ValueOf(value)
	if !val.IsValid() {
		panic("invalid value")
	}

	if !val.Type().AssignableTo(sf.Type) {
		if val.Type().ConvertibleTo(sf.Type) {
			val = val.Convert(sf.Type)
		} else {
			panic("value type mismatch")
		}
	}

	fv.Set(val)
}
