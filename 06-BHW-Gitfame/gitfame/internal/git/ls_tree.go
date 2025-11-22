package git

import (
	"fmt"
	"os/exec"
	"strings"
)

func ListFiles(repository, revision string) ([]string, error) {
	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", revision)
	cmd.Dir = repository

	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git ls-tree failed: %w, output: %s",
			err, strings.TrimSpace(string(out)))
	}

	text := strings.TrimSpace(string(out))

	if text == "" {
		return nil, nil
	}

	lines := strings.Split(text, "\n")

	var files []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		files = append(files, line)
	}

	return files, nil
}
