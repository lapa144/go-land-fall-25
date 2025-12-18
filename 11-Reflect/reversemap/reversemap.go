//go:build !solution

package reversemap

import "reflect"

func ReverseMap(forward interface{}) interface{} {
	v := reflect.ValueOf(forward)
	if !v.IsValid() || v.Kind() != reflect.Map {
		panic("forward must be a map")
	}

	t := v.Type()
	k := t.Key()
	e := t.Elem()

	if !e.Comparable() {
		panic("map value type is not comparable")
	}

	rt := reflect.MapOf(e, k)

	if v.IsNil() {
		return reflect.Zero(rt).Interface()
	}

	res := reflect.MakeMapWithSize(rt, v.Len())

	it := v.MapRange()
	for it.Next() {
		res.SetMapIndex(it.Value(), it.Key())
	}

	return res.Interface()
}
