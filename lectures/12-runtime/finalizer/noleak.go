package main

import (
	"fmt"
	"os"
	"runtime"
	"time"
)

func openFile() {
	f, err := os.Open("/dev/null")
	if err != nil {
		panic(err)
	}
	// Забыли закрыть файл!
	// Но os.File использует SetFinalizer
	fmt.Printf("Opened file: %v\n", f.Name())
	_ = f
}

func main() {
	for i := 0; i < 3; i++ {
		openFile()
		runtime.GC() // Принудительный GC
		time.Sleep(100 * time.Millisecond)
	}
	// Файлы будут закрыты финализатором
	fmt.Println("Done")
	time.Sleep(time.Second)
}
