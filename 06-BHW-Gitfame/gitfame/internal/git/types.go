package git

type BlameChunk struct {
	CommitHash    string
	AuthorName    string
	CommitterName string
	Lines         int
	FilePath      string
}
