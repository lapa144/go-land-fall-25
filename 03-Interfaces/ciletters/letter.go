//go:build !solution

package ciletters

import (
	"bytes"
	_ "embed"
	"strings"
	"text/template"
)

//go:embed letter.tmpl
var letterTpl string

func indent(n int, s string) string {
	prefix := strings.Repeat(" ", n)

	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}

	return strings.Join(lines, "\n")
}

func lines(s string) []string { return strings.Split(strings.TrimRight(s, "\n"), "\n") }

func last(ss []string, n int) []string {
	if n <= 0 || len(ss) <= n {
		return ss
	}

	return ss[len(ss)-n:]
}

func join(ss []string, sep string) string { return strings.Join(ss, sep) }

func short(s string) string {
	if len(s) <= 8 {
		return s
	}

	return s[:8]
}

func lastTen(s string) []string { return last(lines(s), 10) }

func plus(a, b int) int { return a + b }

func LenOfJob(js []Job) int { return len(js) }

func MakeLetter(n *Notification) (string, error) {
	funcs := template.FuncMap{
		"indent":   indent,
		"lines":    lines,
		"last":     last,
		"join":     join,
		"short":    short,
		"lastTen":  lastTen,
		"plus":     plus,
		"LenOfJob": LenOfJob,
	}

	t, err := template.New("letter").Funcs(funcs).Parse(letterTpl)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, n); err != nil {
		return "", err
	}

	return buf.String(), nil
}
