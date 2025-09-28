//go:build !solution

package varfmt

import (
	"fmt"
	"strconv"
	"strings"
)

func Sprintf(format string, args ...interface{}) string {
	var b strings.Builder

	strArgs := make([]string, len(args))

	for i, a := range args {
		strArgs[i] = fmt.Sprint(a)
	}

	c := 0
	i := 0

	for i < len(format) {
		if format[i] == '{' {
			if i+1 < len(format) && format[i+1] == '}' {
				b.WriteString(strArgs[c])
				c++
				i += 2
			} else {
				j := i + 1
				for format[j] != '}' {
					j++
				}

				inner := format[i+1 : j]
				idx, _ := strconv.Atoi(inner)

				b.WriteString(strArgs[idx])

				c++
				i = j + 1
			}
		} else {
			b.WriteByte(format[i])
			i++
		}
	}

	return b.String()
}
