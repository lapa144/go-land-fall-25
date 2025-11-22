package git

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
)

func BlameFile(repository, revision, path string) ([]BlameChunk, error) {
	cmd := exec.Command("git", "blame", "--porcelain", revision, "--", path)
	cmd.Dir = repository

	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git blame failed for %s: %w, output: %s",
			path, err, strings.TrimSpace(string(out)))
	}

	scanner := bufio.NewScanner(strings.NewReader(string(out)))

	var (
		chunks            []BlameChunk
		cur               *BlameChunk
		authorByCommit    = make(map[string]string)
		committerByCommit = make(map[string]string)
	)

	for scanner.Scan() {
		line := scanner.Text()

		if isBlameHeader(line) {
			if cur != nil {
				chunks = append(chunks, *cur)
			}

			hash := parseHeaderHash(line)
			cur = &BlameChunk{
				CommitHash: hash,
				Lines:      1,
				FilePath:   path,
			}

			if name, ok := authorByCommit[hash]; ok {
				cur.AuthorName = name
			}

			if name, ok := committerByCommit[hash]; ok {
				cur.CommitterName = name
			}

			continue
		}

		if cur == nil {
			continue
		}

		switch {
		case strings.HasPrefix(line, "author "):
			name := strings.TrimSpace(strings.TrimPrefix(line, "author "))
			cur.AuthorName = name
			authorByCommit[cur.CommitHash] = name
		case strings.HasPrefix(line, "committer "):
			name := strings.TrimSpace(strings.TrimPrefix(line, "committer "))
			cur.CommitterName = name
			committerByCommit[cur.CommitHash] = name
		case strings.HasPrefix(line, "\t"):
			chunks = append(chunks, *cur)
			cur = nil
		default:
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading git blame output failed for %s: %w", path, err)
	}

	if cur != nil {
		chunks = append(chunks, *cur)
	}

	return chunks, nil
}

func isBlameHeader(line string) bool {
	if strings.HasPrefix(line, "\t") {
		return false
	}

	fields := strings.Fields(line)
	if len(fields) < 3 {
		return false
	}

	hash := fields[0]
	if len(hash) < 8 || len(hash) > 40 {
		return false
	}

	for _, r := range hash {
		if !isHexChar(r) {
			return false
		}
	}

	return true
}

func isHexChar(r rune) bool {
	return (r >= '0' && r <= '9') ||
		(r >= 'a' && r <= 'f') ||
		(r >= 'A' && r <= 'F')
}

func parseHeaderHash(line string) string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return ""
	}

	return fields[0]
}
