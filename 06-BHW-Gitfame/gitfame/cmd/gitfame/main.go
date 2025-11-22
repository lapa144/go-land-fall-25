package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/pflag"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/app"
)

func main() {
	cfg, err := parseFlags()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	ctx := context.Background()

	if err := app.Run(ctx, cfg, os.Stdout, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func parseFlags() (app.Config, error) {
	var cfg app.Config

	flagRepository := pflag.String("repository", ".", "Path to git repository")
	flagRevision := pflag.String("revision", "HEAD", "Git revision to analyze")

	flagOrderBy := pflag.String("order-by", "lines", "Sort key: lines|commits|files")
	flagFormat := pflag.String("format", "tabular", "Output format: tabular|csv|json|json-lines")
	flagUseCommitter := pflag.Bool("use-committer", false, "Use committer instead of author")

	flagExtensions := pflag.StringSlice("extensions", nil, "File extensions filter, e.g. .go,.md")
	flagLanguages := pflag.StringSlice("languages", nil, "Languages filter, e.g. go,markdown")
	flagExclude := pflag.StringSlice("exclude", nil, "Glob patterns to exclude files")
	flagRestrictTo := pflag.StringSlice("restrict-to", nil, "Glob patterns to restrict files to")

	pflag.Parse()

	switch *flagOrderBy {
	case "lines", "commits", "files":
	default:
		return cfg, fmt.Errorf(
			"invalid --order-by: %s (expected lines|commits|files)",
			*flagOrderBy,
		)
	}

	switch *flagFormat {
	case "tabular", "csv", "json", "json-lines":
	default:
		return cfg, fmt.Errorf(
			"invalid --format: %s (expected tabular|csv|json|json-lines)",
			*flagFormat,
		)
	}

	cfg = app.Config{
		Repository:   *flagRepository,
		Revision:     *flagRevision,
		OrderBy:      *flagOrderBy,
		UseCommitter: *flagUseCommitter,
		Format:       *flagFormat,

		Extensions: *flagExtensions,
		Languages:  *flagLanguages,
		Exclude:    *flagExclude,
		RestrictTo: *flagRestrictTo,
	}

	return cfg, nil
}
