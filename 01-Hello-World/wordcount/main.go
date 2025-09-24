//go:build !solution

package main

import (
	"fmt"
	"os"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	argsWithoutProg := os.Args[1:]
	m := make(map[string]int)

	for _, arg := range argsWithoutProg {
		dat, err := os.ReadFile(arg)
		s := string(dat)

		check(err)

		for _, line := range strings.Split(s, "\n") {
			m[line]++
		}
	}

	for key, value := range m {
		if value > 1 {
			fmt.Printf("%d\t%s\n", value, key)
		}
	}
}
