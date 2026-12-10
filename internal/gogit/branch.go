package gogit

type Branch interface {
	Name() string
	CommitID() string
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
