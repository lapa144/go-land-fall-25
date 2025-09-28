//go:build !solution

package speller

import "strings"

var ones = []string{
	"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine",
	"ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen",
	"sixteen", "seventeen", "eighteen", "nineteen",
}

var tens = []string{
	"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety",
}

func spellUnder100(n int) string {
	switch {
	case n == 0:
		return ""
	case n < 20:
		return ones[n]
	default:
		t := tens[n/10]
		if n%10 == 0 {
			return t
		}

		return t + "-" + ones[n/10]
	}
}

func spellUnder1000(n int) string {
	parts := make([]string, 0, 3)
	if n >= 100 {
		parts = append(parts, ones[n/100], "hundred")
		n %= 100
	}

	if tail := spellUnder100(n); tail != "" {
		parts = append(parts, tail)
	}

	return strings.Join(parts, " ")
}

func Spell(n int64) string {
	if n == 0 {
		return "zero"
	}

	neg := n < 0

	if neg {
		n = -n
	}

	blocks := []struct {
		value int
		name  string
	}{
		{int((n / 1_000_000_000) % 1000), "billion"},
		{int((n / 1_000_000) % 1000), "million"},
		{int((n / 1_000) % 1000), "thousand"},
		{int(n % 1000), ""},
	}
	parts := make([]string, 0, 8)

	for i, b := range blocks {
		if b.value == 0 {
			continue
		}

		chunk := spellUnder1000(b.value)

		if blocks[i].name != "" {
			parts = append(parts, chunk, blocks[i].name)
		} else {
			parts = append(parts, chunk)
		}
	}

	out := strings.Join(parts, " ")
	if neg {
		out = "minus " + out
	}

	return out
}
