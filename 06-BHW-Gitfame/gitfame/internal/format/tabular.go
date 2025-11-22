package format

import (
	"fmt"
	"io"
	"text/tabwriter"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

type tabularFormatter struct{}

func (f *tabularFormatter) WriteAll(w io.Writer, authors []stats.Author) error {
	tw := tabwriter.NewWriter(w, 0, 0, 1, ' ', 0)

	if _, err := fmt.Fprintln(tw, "Name\tLines\tCommits\tFiles"); err != nil {
		return err
	}

	for _, a := range authors {
		if _, err := fmt.Fprintf(tw, "%s\t%d\t%d\t%d\n",
			a.Name, a.Lines, a.Commits, a.Files); err != nil {
			return err
		}
	}

	return tw.Flush()
}
