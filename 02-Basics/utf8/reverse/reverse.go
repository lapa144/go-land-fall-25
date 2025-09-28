//go:build !solution

package reverse

import "unicode/utf8"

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

	dst := make([]byte, n)

	for i := 0; i < len(input); {
		r, size := utf8.DecodeRuneInString(input[i:])
		if r == utf8.RuneError && size == 1 {
			n -= 3
			copy(dst[n:], "\uFFFD")

			i++
		} else {
			n -= size
			copy(dst[n:], input[i:i+size])
			i += size
		}
	}

	return string(dst)
}
