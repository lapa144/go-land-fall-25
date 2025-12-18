//go:build !solution

package jsonlist

import (
	"encoding/json"
	"io"
	"reflect"
)

func Marshal(w io.Writer, slice interface{}) error {
	v := reflect.ValueOf(slice)
	if !v.IsValid() || (v.Kind() != reflect.Slice && v.Kind() != reflect.Array) {
		return &json.UnsupportedTypeError{Type: reflect.TypeOf(slice)}
	}

	enc := json.NewEncoder(w)
	for i := 0; i < v.Len(); i++ {
		if err := enc.Encode(v.Index(i).Interface()); err != nil {
			return err
		}
	}

	return nil
}

func Unmarshal(r io.Reader, slice interface{}) error {
	p := reflect.ValueOf(slice)
	if !p.IsValid() || p.Kind() != reflect.Ptr || p.IsNil() || p.Elem().Kind() != reflect.Slice {
		return &json.UnsupportedTypeError{Type: reflect.TypeOf(slice)}
	}

	sv := p.Elem()
	sv.SetLen(0)

	dec := json.NewDecoder(r)
	elemType := sv.Type().Elem()

	for {
		var target reflect.Value
		if elemType.Kind() == reflect.Ptr {
			target = reflect.New(elemType.Elem())
		} else {
			target = reflect.New(elemType)
		}

		err := dec.Decode(target.Interface())
		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}

		if elemType.Kind() == reflect.Ptr {
			sv.Set(reflect.Append(sv, target))
		} else {
			sv.Set(reflect.Append(sv, target.Elem()))
		}
	}

	return nil
}
