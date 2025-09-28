//go:build !solution

package spacecollapse

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func CollapseSpaces(input string) string {
	var b strings.Builder
	b.Grow(len(input))

	prevSpace := false

	for i := 0; i < len(input); {
		r, size := utf8.DecodeRuneInString(input[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteString("\uFFFD")

			prevSpace = false
			i++

			continue
		}

		if unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteString(" ")

				prevSpace = true
			}

			i += size

			continue
		}

		b.WriteString(input[i : i+size])

		prevSpace = false

		i += size
	}

	return b.String()
}
