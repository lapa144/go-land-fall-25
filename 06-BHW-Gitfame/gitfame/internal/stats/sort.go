package stats

import (
	"sort"
	"strings"
)

func SortAuthors(authors []Author, orderBy string) {
	sort.Slice(authors, func(i, j int) bool {
		a := authors[i]
		b := authors[j]

		var (
			a1, b1 int
			a2, b2 int
			a3, b3 int
		)

		switch orderBy {
		case "commits":
			a1, b1 = a.Commits, b.Commits
			a2, b2 = a.Lines, b.Lines
			a3, b3 = a.Files, b.Files
		case "files":
			a1, b1 = a.Files, b.Files
			a2, b2 = a.Lines, b.Lines
			a3, b3 = a.Commits, b.Commits
		default:
			a1, b1 = a.Lines, b.Lines
			a2, b2 = a.Commits, b.Commits
			a3, b3 = a.Files, b.Files
		}

		if a1 != b1 {
			return a1 > b1
		}

		if a2 != b2 {
			return a2 > b2
		}

		if a3 != b3 {
			return a3 > b3
		}

		return strings.Compare(a.Name, b.Name) < 0
	})
}
