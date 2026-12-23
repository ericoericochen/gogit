package git

// TODO: make this a struct
type Branch interface {
	Name() string
	CommitID() string
	// Detached() bool
}

type gitBranch struct {
	name     string
	commitID string
}

func (b *gitBranch) Name() string {
	return b.name
}

func (b *gitBranch) CommitID() string {
	return b.commitID
}

func NewBranch(name string, commitID string) Branch {
	return &gitBranch{name: name, commitID: commitID}
}
