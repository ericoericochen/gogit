package git

// Heap to keep track of the latest commit.
// A priority queue with the highest priority assigned to the latest commit.
type commitHeap []Commit

func (h commitHeap) Len() int { return len(h) }

func (h commitHeap) Less(i, j int) bool {
	// newer timestamp is "smaller" so it stays at the top
	return h[i].CommitData().Committer.Timestamp.After(
		h[j].CommitData().Committer.Timestamp,
	)
}

func (h commitHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *commitHeap) Push(x any) {
	*h = append(*h, x.(Commit))
}

func (h *commitHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}
