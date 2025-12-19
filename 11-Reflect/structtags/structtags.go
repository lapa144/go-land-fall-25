//go:build !solution

package structtags

import (
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

type fieldMeta struct {
	idx      int
	kind     reflect.Kind
	isSlice  bool
	elemKind reflect.Kind
}

type typeInfo struct {
	fields map[string]fieldMeta
}

var typeCache sync.Map

func getTypeInfo(t reflect.Type) *typeInfo {
	if v, ok := typeCache.Load(t); ok {
		return v.(*typeInfo)
	}

	m := make(map[string]fieldMeta, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.PkgPath != "" {
			continue
		}

		name := sf.Tag.Get("http")
		if name == "" {
			name = strings.ToLower(sf.Name)
		}

		ft := sf.Type
		if ft.Kind() == reflect.Slice {
			m[name] = fieldMeta{idx: i, kind: ft.Kind(), isSlice: true, elemKind: ft.Elem().Kind()}
		} else {
			m[name] = fieldMeta{idx: i, kind: ft.Kind()}
		}
	}

	ti := &typeInfo{fields: m}
	actual, _ := typeCache.LoadOrStore(t, ti)

	return actual.(*typeInfo)
}

func Unpack(req *http.Request, ptr interface{}) error {
	if err := req.ParseForm(); err != nil {
		return err
	}

	v := reflect.ValueOf(ptr).Elem()
	ti := getTypeInfo(v.Type())

	for name, values := range req.Form {
		meta, ok := ti.fields[name]
		if !ok {
			continue
		}

		f := v.Field(meta.idx)

		if meta.isSlice {
			f.SetLen(0)

			n := len(values)
			if n == 0 {
				continue
			}

			f.Grow(n)
			f.SetLen(n)

			for i := 0; i < n; i++ {
				if err := populateKind(meta.elemKind, f.Index(i), values[i]); err != nil {
					return fmt.Errorf("%s: %v", name, err)
				}
			}

			continue
		}

		for _, s := range values {
			if err := populateKind(meta.kind, f, s); err != nil {
				return fmt.Errorf("%s: %v", name, err)
			}
		}
	}

	return nil
}

func populateKind(k reflect.Kind, v reflect.Value, value string) error {
	switch k {
	case reflect.String:
		v.SetString(value)
		return nil
	case reflect.Bool:
		b, err := strconv.ParseBool(value)
		if err != nil {
			return err
		}

		v.SetBool(b)

		return nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return err
		}

		v.SetInt(i)

		return nil
	default:
		return fmt.Errorf("unsupported kind %s", v.Type())
	}
}
