package format

import (
	"encoding/json"
	"io"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

type jsonFormatter struct{}

type jsonAuthor struct {
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Commits int    `json:"commits"`
	Files   int    `json:"files"`
}

func (f *jsonFormatter) WriteAll(w io.Writer, authors []stats.Author) error {
	out := make([]jsonAuthor, 0, len(authors))

	for _, a := range authors {
		out = append(out, jsonAuthor{
			Name:    a.Name,
			Lines:   a.Lines,
			Commits: a.Commits,
			Files:   a.Files,
		})
	}

	data, err := json.Marshal(out)
	if err != nil {
		return err
	}

	_, err = w.Write(data)

	return err
}
