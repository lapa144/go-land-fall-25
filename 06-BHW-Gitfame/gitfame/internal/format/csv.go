package format

import (
	"encoding/csv"
	"io"
	"strconv"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

type csvFormatter struct{}

func (f *csvFormatter) WriteAll(w io.Writer, authors []stats.Author) error {
	writer := csv.NewWriter(w)

	if err := writer.Write([]string{"Name", "Lines", "Commits", "Files"}); err != nil {
		return err
	}

	for _, a := range authors {
		record := []string{
			a.Name,
			strconv.Itoa(a.Lines),
			strconv.Itoa(a.Commits),
			strconv.Itoa(a.Files),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	writer.Flush()

	return writer.Error()
}
