package stats

import (
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/git"
)

type Author struct {
	Name    string
	Lines   int
	Commits int
	Files   int
}

type Collector struct {
	authors map[string]*authorAccumulator
}

type authorAccumulator struct {
	name    string
	lines   int
	commits map[string]struct{}
	files   map[string]struct{}
}

func NewCollector() *Collector {
	return &Collector{
		authors: make(map[string]*authorAccumulator),
	}
}

func (c *Collector) AddChunk(chunk git.BlameChunk, useCommitter bool) {
	name := chunk.AuthorName
	if useCommitter && chunk.CommitterName != "" {
		name = chunk.CommitterName
	}

	if name == "" {
		name = "unknown"
	}

	a, ok := c.authors[name]
	if !ok {
		a = &authorAccumulator{
			name:    name,
			commits: make(map[string]struct{}),
			files:   make(map[string]struct{}),
		}
		c.authors[name] = a
	}

	a.lines += chunk.Lines
	a.commits[chunk.CommitHash] = struct{}{}
	a.files[chunk.FilePath] = struct{}{}
}

func (c *Collector) Authors() []Author {
	result := make([]Author, 0, len(c.authors))

	for _, a := range c.authors {
		author := Author{
			Name:    a.name,
			Lines:   a.lines,
			Commits: len(a.commits),
			Files:   len(a.files),
		}
		result = append(result, author)
	}

	return result
}
