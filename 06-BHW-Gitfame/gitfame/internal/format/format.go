package format

import (
	"fmt"
	"io"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

// Formatter отвечает за вывод списка авторов в заданном формате.
type Formatter interface {
	WriteAll(w io.Writer, authors []stats.Author) error
}

func New(name string) (Formatter, error) {
	switch name {
	case "tabular":
		return &tabularFormatter{}, nil
	case "csv":
		return &csvFormatter{}, nil
	case "json":
		return &jsonFormatter{}, nil
	case "json-lines":
		return &jsonLinesFormatter{}, nil
	default:
		return nil, fmt.Errorf("unknown format: %s", name)
	}
}
