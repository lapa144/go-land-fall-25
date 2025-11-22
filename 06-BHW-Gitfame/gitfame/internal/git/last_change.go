package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func LastChange(repository, revision, path string) (*BlameChunk, error) {
	cmd := exec.Command(
		"git",
		"log",
		"-1",
		"--format=%H%x00%an%x00%cn",
		revision,
		"--",
		path,
	)
	cmd.Dir = repository

	out, err := cmd.CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "fatal:") {
			return nil, nil
		}

		return nil, fmt.Errorf("git log failed for %s: %w, output: %s",
			path, err, strings.TrimSpace(string(out)))
	}

	out = bytes.TrimSpace(out)
	if len(out) == 0 {
		return nil, nil
	}

	parts := bytes.SplitN(out, []byte{0}, 3)
	chunk := &BlameChunk{
		Lines:    0,
		FilePath: path,
	}

	if len(parts) > 0 {
		chunk.CommitHash = string(parts[0])
	}

	if len(parts) > 1 {
		chunk.AuthorName = string(parts[1])
	}

	if len(parts) > 2 {
		chunk.CommitterName = string(parts[2])
	}

	return chunk, nil
}
