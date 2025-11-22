package app

import (
	"context"
	"fmt"
	"io"
	"strings"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/configs"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/filter"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/format"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/git"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

type Config struct {
	Repository   string
	Revision     string
	OrderBy      string
	UseCommitter bool
	Format       string

	Extensions []string
	Languages  []string
	Exclude    []string
	RestrictTo []string
}

func Run(_ context.Context, cfg Config, stdout, stderr io.Writer) error {
	files, err := git.ListFiles(cfg.Repository, cfg.Revision)
	if err != nil {
		return fmt.Errorf("file listing failed: %w", err)
	}

	langExts, unknownLangs := configs.ExtensionsForLanguages(cfg.Languages)
	if len(unknownLangs) > 0 {
		_, _ = fmt.Fprintf(stderr, "warning: unknown languages: %s\n",
			strings.Join(unknownLangs, ", "))
	}

	filtered := filter.Files(
		files,
		cfg.Extensions,
		langExts,
		cfg.Exclude,
		cfg.RestrictTo,
	)

	collector := stats.NewCollector()

	for _, path := range filtered {
		chunks, blameErr := git.BlameFile(cfg.Repository, cfg.Revision, path)
		if blameErr != nil {
			return fmt.Errorf("git blame failed for %s: %w", path, blameErr)
		}

		if len(chunks) == 0 {
			last, lastErr := git.LastChange(cfg.Repository, cfg.Revision, path)
			if lastErr != nil {
				return fmt.Errorf("git log failed for %s: %w", path, lastErr)
			}

			if last != nil {
				collector.AddChunk(*last, cfg.UseCommitter)
			}

			continue
		}

		for _, ch := range chunks {
			collector.AddChunk(ch, cfg.UseCommitter)
		}
	}

	authors := collector.Authors()
	stats.SortAuthors(authors, cfg.OrderBy)

	formatter, err := format.New(cfg.Format)
	if err != nil {
		return err
	}

	if err := formatter.WriteAll(stdout, authors); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}

	return nil
}
