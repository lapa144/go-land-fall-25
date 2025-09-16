package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := string([]byte{0xff, 0xfe, 'A'}) // два невалидных байта + 'A'
	t := string([]rune(s))

	fmt.Printf("s: len=%d, valid=%v\n", len(s), utf8.ValidString(s)) // 3, false
	fmt.Printf("t: len=%d, valid=%v\n", len(t), utf8.ValidString(t)) // 7, true
	fmt.Printf("%q -> %q\n", s, t)                                   // "\xff\xfeA" -> "��A"
}
