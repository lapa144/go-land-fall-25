package main

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func main() {
	// Получение информации о процессе
	pid := unix.Getpid()
	fmt.Printf("Process ID: %d\n", pid)

	// Получение информации о пользователе
	uid := unix.Getuid()
	gid := unix.Getgid()
	fmt.Printf("User ID: %d, Group ID: %d\n", uid, gid)

	// Работа с файлами через unix
	fd, err := unix.Open("testfile.txt", unix.O_RDWR|unix.O_CREAT, 0644)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer unix.Close(fd)
	defer os.Remove("testfile.txt")

	// Запись в файл
	data := []byte("Hello from x/sys/unix!\n")
	n, err := unix.Write(fd, data)
	if err != nil {
		fmt.Printf("Error writing: %v\n", err)
		return
	}
	fmt.Printf("Written %d bytes\n", n)
}
