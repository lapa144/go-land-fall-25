package main

import (
	"fmt"
	"os"
	"runtime"
)

type File struct {
	*os.File
}

func NewFile(name string) (*File, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	ff := &File{File: f}
	// Устанавливаем финализатор
	runtime.SetFinalizer(ff, func(f *File) {
		fmt.Printf("Finalizer: closing %s\n", f.Name())
		f.Close()
	})
	return ff, nil
}

func (f *File) Close() error {
	// Отменяем финализатор при явном close
	runtime.SetFinalizer(f, nil)
	fmt.Printf("Explicit close: %s\n", f.Name())
	return f.File.Close()
}

func main() {
	// START OMIT
	// Файл без явного close - закроется через finalizer
	f1, _ := NewFile("/dev/null")
	_ = f1

	// Файл с явным close
	f2, _ := NewFile("/dev/null")
	f2.Close()

	runtime.GC()
	runtime.GC()
	// END OMIT
}
