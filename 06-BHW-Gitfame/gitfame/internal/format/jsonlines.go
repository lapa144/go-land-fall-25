package format

import (
	"encoding/json"
	"fmt"
	"io"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

type jsonLinesFormatter struct{}

func (f *jsonLinesFormatter) WriteAll(w io.Writer, authors []stats.Author) error {
	for _, a := range authors {
		obj := jsonAuthor{
			Name:    a.Name,
			Lines:   a.Lines,
			Commits: a.Commits,
			Files:   a.Files,
		}

		data, err := json.Marshal(obj)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(w, string(data)); err != nil {
			return err
		}
	}

	return nil
}
