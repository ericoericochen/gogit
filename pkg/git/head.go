package git

type Head struct {
	Branch   *string // branch if the HEAD references a branch
	CommitID *string // the commit id the HEAD references if it exists
	Detached bool    // true if the HEAD directly references a commit id / is in detached mode
}
