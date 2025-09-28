//go:build !solution

package reverse

import (
	"strings"
	"unicode/utf8"
)

func Reverse(input string) string {
	n := 0

	for i := 0; i < len(input); {
		r, size := utf8.DecodeRuneInString(input[i:])
		if r == utf8.RuneError && size == 1 {
			n += 3
			i++
		} else {
			n += size

			i += size
		}
	}

	var b strings.Builder
	b.Grow(n)

	for i := len(input); i > 0; {
		r, size := utf8.DecodeLastRuneInString(input[:i])
		if r == utf8.RuneError && size == 1 {
			b.WriteString("\uFFFD")

			i--
		} else {
			b.WriteString(input[i-size : i])
			i -= size
		}
	}

	return b.String()
}
