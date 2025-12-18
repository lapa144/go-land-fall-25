//go:build !solution

package excelwriter

import (
	"encoding"
	"encoding/json"
	"errors"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

type Writer interface {
	WriteRow(r any) error
}

type cellKind uint8

const (
	kindNone cellKind = iota
	kindText
	kindNumber
	kindBool
)

var textMarshalerType = reflect.TypeOf((*encoding.TextMarshaler)(nil)).Elem()

type writer struct {
	f     *excelize.File
	sheet string

	nextRow int

	cols  map[string]int
	nCols int

	styles map[int]int
}

func New(f *excelize.File) Writer {
	sheets := f.GetSheetList()

	sheet := "Sheet1"
	if len(sheets) > 0 {
		sheet = sheets[0]
	} else {
		_, _ = f.NewSheet(sheet)
	}

	return &writer{
		f:       f,
		sheet:   sheet,
		nextRow: 2,
		cols:    make(map[string]int),
		styles:  make(map[int]int),
	}
}

func (w *writer) WriteRow(r any) error {
	if r == nil {
		return errors.New("excelwriter: nil row")
	}

	v := reflect.ValueOf(r)

	for v.IsValid() && v.Kind() == reflect.Interface {
		if v.IsNil() {
			return errors.New("excelwriter: nil row")
		}

		v = v.Elem()
	}

	if v.IsValid() && v.Kind() == reflect.Ptr && v.IsNil() {
		return errors.New("excelwriter: nil pointer row")
	}

	for v.IsValid() && v.Kind() == reflect.Ptr {
		v = v.Elem()
		for v.IsValid() && v.Kind() == reflect.Interface {
			if v.IsNil() {
				return nil
			}

			v = v.Elem()
		}
	}

	if !v.IsValid() {
		return errors.New("excelwriter: nil row")
	}

	wrote := 0

	var err error

	switch v.Kind() {
	case reflect.Struct:
		wrote, err = w.writeStruct(v, w.nextRow)
	case reflect.Map:
		wrote, err = w.writeMap(v, w.nextRow)
	default:
		return &json.UnsupportedTypeError{Type: v.Type()}
	}

	if err != nil {
		return err
	}

	if wrote > 0 {
		w.nextRow++
	}

	return nil
}

func (w *writer) ensureCol(name string) (int, error) {
	if idx, ok := w.cols[name]; ok {
		return idx, nil
	}

	w.nCols++
	idx := w.nCols
	w.cols[name] = idx

	cell, err := excelize.CoordinatesToCellName(idx, 1)
	if err != nil {
		return 0, err
	}

	if err := w.f.SetCellStr(w.sheet, cell, name); err != nil {
		return 0, err
	}

	return idx, nil
}

func (w *writer) styleForNumFmt(numfmt int) (int, error) {
	if numfmt == 0 {
		return 0, nil
	}

	if id, ok := w.styles[numfmt]; ok {
		return id, nil
	}

	id, err := w.f.NewStyle(&excelize.Style{NumFmt: numfmt})
	if err != nil {
		return 0, err
	}

	w.styles[numfmt] = id

	return id, nil
}

func parseTag(sf reflect.StructField) (string, int, bool, error) {
	def := strings.ToLower(sf.Name)

	tag, ok := sf.Tag.Lookup("xlsx")
	if !ok {
		return def, 0, false, nil
	}

	tag = strings.TrimSpace(tag)
	if tag == "-" {
		return "", 0, true, nil
	}

	name := def
	numfmt := 0

	parts := strings.Split(tag, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}

		if p == "-" {
			return "", 0, true, nil
		}

		if strings.HasPrefix(p, "numfmt:") {
			n, err := strconv.Atoi(strings.TrimPrefix(p, "numfmt:"))
			if err != nil {
				return "", 0, false, err
			}

			numfmt = n

			continue
		}

		name = p
	}

	return name, numfmt, false, nil
}

func (w *writer) writeStruct(v reflect.Value, row int) (int, error) {
	t := v.Type()
	wrote := 0

	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)

		name, numfmt, skip, err := parseTag(sf)
		if err != nil {
			return 0, err
		}

		if skip {
			continue
		}

		fv := v.Field(i)
		if fv.IsValid() && (fv.Kind() == reflect.Func || fv.Kind() == reflect.Chan) {
			continue
		}

		col, err := w.ensureCol(name)
		if err != nil {
			return 0, err
		}

		val, kind, ok, isNum, err := encodeCellValue(fv)
		if err != nil {
			return 0, err
		}

		if !ok {
			continue
		}

		cell, err := excelize.CoordinatesToCellName(col, row)
		if err != nil {
			return 0, err
		}

		if err := setCell(w.f, w.sheet, cell, val, kind); err != nil {
			return 0, err
		}

		wrote++

		if numfmt != 0 && isNum {
			styleID, err := w.styleForNumFmt(numfmt)
			if err != nil {
				return 0, err
			}

			if err := w.f.SetCellStyle(w.sheet, cell, cell, styleID); err != nil {
				return 0, err
			}
		}
	}

	return wrote, nil
}

func (w *writer) writeMap(v reflect.Value, row int) (int, error) {
	mt := v.Type()

	kt := mt.Key()
	if kt.Kind() != reflect.String && !kt.Implements(textMarshalerType) {
		return 0, &json.UnsupportedTypeError{Type: mt}
	}

	type entry struct {
		key string
		val reflect.Value
	}

	iter := v.MapRange()
	entries := make([]entry, 0, v.Len())

	newColsSet := make(map[string]struct{})

	for iter.Next() {
		k := iter.Key()

		key, err := mapKeyToString(k)
		if err != nil {
			return 0, err
		}

		if _, ok := w.cols[key]; !ok {
			newColsSet[key] = struct{}{}
		}

		entries = append(entries, entry{key: key, val: iter.Value()})
	}

	newCols := make([]string, 0, len(newColsSet))
	for c := range newColsSet {
		newCols = append(newCols, c)
	}

	sort.Strings(newCols)

	for _, c := range newCols {
		if _, err := w.ensureCol(c); err != nil {
			return 0, err
		}
	}

	sort.Slice(entries, func(i, j int) bool { return entries[i].key < entries[j].key })

	wrote := 0

	for _, e := range entries {
		col := w.cols[e.key]

		val, kind, ok, _, err := encodeCellValue(e.val)
		if err != nil {
			return 0, err
		}

		if !ok {
			continue
		}

		cell, err := excelize.CoordinatesToCellName(col, row)
		if err != nil {
			return 0, err
		}

		if err := setCell(w.f, w.sheet, cell, val, kind); err != nil {
			return 0, err
		}

		wrote++
	}

	return wrote, nil
}

func setCell(f *excelize.File, sheet, cell string, val any, kind cellKind) error {
	switch kind {
	case kindText:
		s, _ := val.(string)
		return f.SetCellStr(sheet, cell, s)
	case kindBool, kindNumber:
		return f.SetCellValue(sheet, cell, val)
	default:
		return nil
	}
}

func mapKeyToString(k reflect.Value) (string, error) {
	if !k.IsValid() {
		return "", errors.New("excelwriter: invalid map key")
	}

	if k.Kind() == reflect.String {
		return k.String(), nil
	}

	if !k.CanInterface() {
		return "", &json.UnsupportedTypeError{Type: k.Type()}
	}

	tm, ok := k.Interface().(encoding.TextMarshaler)
	if !ok {
		return "", &json.UnsupportedTypeError{Type: k.Type()}
	}

	b, err := tm.MarshalText()
	if err != nil {
		return "", err
	}

	return string(b), nil
}

func asTextMarshaler(v reflect.Value) (encoding.TextMarshaler, bool) {
	if !v.IsValid() {
		return nil, false
	}

	if v.CanInterface() {
		if tm, ok := v.Interface().(encoding.TextMarshaler); ok {
			return tm, true
		}
	}

	if v.CanAddr() && v.Addr().CanInterface() {
		if tm, ok := v.Addr().Interface().(encoding.TextMarshaler); ok {
			return tm, true
		}
	}

	return nil, false
}

func encodeCellValue(v reflect.Value) (any, cellKind, bool, bool, error) {
	for v.IsValid() && v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil, kindNone, false, false, nil
		}

		v = v.Elem()
	}

	for v.IsValid() && v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, kindNone, false, false, nil
		}

		v = v.Elem()
		for v.IsValid() && v.Kind() == reflect.Interface {
			if v.IsNil() {
				return nil, kindNone, false, false, nil
			}

			v = v.Elem()
		}
	}

	if !v.IsValid() {
		return nil, kindNone, false, false, nil
	}

	if v.Kind() == reflect.Func || v.Kind() == reflect.Chan {
		return nil, kindNone, false, false, nil
	}

	if tm, ok := asTextMarshaler(v); ok {
		b, err := tm.MarshalText()
		if err != nil {
			return nil, kindNone, false, false, err
		}

		return string(b), kindText, true, false, nil
	}

	switch v.Kind() {
	case reflect.String:
		return v.String(), kindText, true, false, nil
	case reflect.Bool:
		return v.Bool(), kindBool, true, false, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), kindNumber, true, true, nil
	case reflect.Uint,
		reflect.Uint8,
		reflect.Uint16,
		reflect.Uint32,
		reflect.Uint64,
		reflect.Uintptr:
		return float64(v.Uint()), kindNumber, true, true, nil
	case reflect.Float32, reflect.Float64:
		return v.Float(), kindNumber, true, true, nil
	case reflect.Struct, reflect.Map, reflect.Slice, reflect.Array:
		if !v.CanInterface() {
			return nil, kindNone, false, false, nil
		}

		b, err := json.Marshal(v.Interface())
		if err != nil {
			return nil, kindNone, false, false, err
		}

		return string(b), kindText, true, false, nil
	default:
		if !v.CanInterface() {
			return nil, kindNone, false, false, nil
		}

		b, err := json.Marshal(v.Interface())
		if err != nil {
			return nil, kindNone, false, false, err
		}

		return string(b), kindText, true, false, nil
	}
}
