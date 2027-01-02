package git

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Checks that initializing a repository creates the expected .gogit layout:
// objects/, refs/heads/, refs/tags/, HEAD pointing at refs/heads/main, and
// an empty index.
func TestInitRepo(t *testing.T) {
	dir := t.TempDir()

	if err := InitRepo(dir); err != nil {
		t.Fatalf("InitRepo(%q) returned error: %v", dir, err)
	}

	gogitDir := filepath.Join(dir, GOGIT_DIRNAME)

	requiredDirs := []string{
		gogitDir,
		filepath.Join(gogitDir, OBJECTS_DIRNAME),
		filepath.Join(gogitDir, "refs"),
		filepath.Join(gogitDir, REFS_HEADS_DIRNAME),
		filepath.Join(gogitDir, "refs/tags"),
	}
	for _, path := range requiredDirs {
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected directory %q to exist: %v", path, err)
			continue
		}
		if !info.IsDir() {
			t.Errorf("expected %q to be a directory", path)
		}
	}

	requiredFiles := []string{
		filepath.Join(gogitDir, "HEAD"),
		filepath.Join(gogitDir, "index"),
	}
	for _, path := range requiredFiles {
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected file %q to exist: %v", path, err)
			continue
		}
		if info.IsDir() {
			t.Errorf("expected %q to be a file", path)
		}
	}

	headPath := filepath.Join(gogitDir, "HEAD")
	headBytes, err := os.ReadFile(headPath)
	if err != nil {
		t.Fatalf("failed to read HEAD: %v", err)
	}
	if got, want := string(headBytes), "ref: refs/heads/main\n"; got != want {
		t.Errorf("HEAD contents = %q, want %q", got, want)
	}

	indexPath := filepath.Join(gogitDir, "index")
	indexFile, err := os.Open(indexPath)
	if err != nil {
		t.Fatalf("failed to open index: %v", err)
	}
	defer indexFile.Close()

	index, err := NewIndexDecoder(indexFile).Decode()
	if err != nil {
		t.Fatalf("failed to decode index: %v", err)
	}
	if index.NumEntries() != 0 {
		t.Errorf("empty repo index has %d entries, want 0", index.NumEntries())
	}
}

// Checks that HEAD is reported correctly in these cases:
//  1. A new repository is on main, has no commit yet, and is not detached
//  2. After a commit, HEAD is still on main, now at that commit, and is not detached
//  3. When HEAD refers to a commit directly, it is detached at that commit
func TestGetHead(t *testing.T) {
	dir := t.TempDir()
	if err := InitRepo(dir); err != nil {
		t.Fatalf("InitRepo(%q) returned error: %v", dir, err)
	}

	repo, err := NewRepoFromDir(dir)
	if err != nil {
		t.Fatalf("NewRepoFromDir(%q) returned error: %v", dir, err)
	}

	head, err := repo.GetHead()
	if err != nil {
		t.Fatalf("GetHead() on a new repository returned error: %v", err)
	}
	if head == nil {
		t.Fatal("GetHead() on a new repository returned nil")
	}
	if head.Branch == nil || *head.Branch != "main" {
		t.Errorf("new repository HEAD branch = %v, want main", head.Branch)
	}
	if head.CommitID != nil && *head.CommitID != "" {
		t.Errorf("new repository HEAD commit id = %q, want empty", *head.CommitID)
	}
	if head.Detached {
		t.Error("new repository HEAD is detached, want attached to main")
	}

	filePath := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(filePath, []byte("hello\n"), 0644); err != nil {
		t.Fatalf("failed to write %q: %v", filePath, err)
	}
	if err := repo.AddToIndex(filePath); err != nil {
		t.Fatalf("AddToIndex(%q) returned error: %v", filePath, err)
	}
	if err := repo.Commit("first commit"); err != nil {
		t.Fatalf("Commit() returned error: %v", err)
	}

	commitIDBytes, err := os.ReadFile(filepath.Join(dir, GOGIT_DIRNAME, REFS_HEADS_DIRNAME, "main"))
	if err != nil {
		t.Fatalf("failed to read refs/heads/main: %v", err)
	}
	commitID := string(commitIDBytes)

	head, err = repo.GetHead()
	if err != nil {
		t.Fatalf("GetHead() after commit returned error: %v", err)
	}
	if head == nil {
		t.Fatal("GetHead() after commit returned nil")
	}
	if head.Branch == nil || *head.Branch != "main" {
		t.Errorf("HEAD branch after commit = %v, want main", head.Branch)
	}
	if head.CommitID == nil || *head.CommitID != commitID {
		t.Errorf("HEAD commit id after commit = %v, want %q", head.CommitID, commitID)
	}
	if head.Detached {
		t.Error("HEAD after commit is detached, want attached to main")
	}

	headPath := filepath.Join(dir, GOGIT_DIRNAME, "HEAD")
	if err := os.WriteFile(headPath, []byte(commitID+"\n"), 0644); err != nil {
		t.Fatalf("failed to rewrite HEAD: %v", err)
	}

	head, err = repo.GetHead()
	if err != nil {
		t.Fatalf("GetHead() after rewriting HEAD returned error: %v", err)
	}
	if head == nil {
		t.Fatal("GetHead() after rewriting HEAD returned nil")
	}
	if !head.Detached {
		t.Error("HEAD is attached after being rewritten to a commit id, want detached")
	}
	if head.CommitID == nil || *head.CommitID != commitID {
		t.Errorf("detached HEAD commit id = %v, want %q", head.CommitID, commitID)
	}
}

// Checks that the last n commits are returned newest-first from the current
// HEAD. The repository history is a merge. Each arrow points to a parent:
//
//	      C
//	     / \
//	A - B   E
//	     \ /
//	      D
//
// A is the newest commit and the current tip. A's parent is B. B is a merge
// commit whose parents are C and D. C and D both have parent E. E is the
// oldest commit. C is newer than D, so when both can be chosen, C comes
// before D.
//
// The test asks for n = 1 through 5 and expects:
//  1. n = 1 returns A
//  2. n = 2 returns A, then B
//  3. n = 3 returns A, B, then C
//  4. n = 4 returns A, B, C, then D
//  5. n = 5 returns A, B, C, D, then E. E appears only once, even though
//     both C and D lead back to it
func TestGetLastNCommits(t *testing.T) {
	dir := t.TempDir()
	if err := InitRepo(dir); err != nil {
		t.Fatalf("InitRepo(%q) returned error: %v", dir, err)
	}

	repo, err := NewRepoFromDir(dir)
	if err != nil {
		t.Fatalf("NewRepoFromDir(%q) returned error: %v", dir, err)
	}

	tree := NewTree(&TreeData{})
	if err := repo.SaveObject(tree); err != nil {
		t.Fatalf("SaveObject(tree) returned error: %v", err)
	}

	baseTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	saveCommit := func(message string, parents []string, offset time.Duration) Commit {
		t.Helper()
		timestamp := baseTime.Add(offset)
		commit := NewCommit(&CommitData{
			Tree:    tree.ID(),
			Parents: parents,
			Author: Signature{
				Name:      "Test User",
				Email:     "test@example.com",
				Timestamp: timestamp,
			},
			Committer: Signature{
				Name:      "Test User",
				Email:     "test@example.com",
				Timestamp: timestamp,
			},
			Message: message,
		})
		if err := repo.SaveObject(commit); err != nil {
			t.Fatalf("SaveObject(commit %q) returned error: %v", message, err)
		}
		return commit
	}

	// History, newest to oldest: A -> B -> C/D -> E
	// B is the merge commit. E is the shared root.
	commitE := saveCommit("E", nil, 0)
	commitD := saveCommit("D", []string{commitE.ID()}, time.Hour)
	commitC := saveCommit("C", []string{commitE.ID()}, 2*time.Hour)
	commitB := saveCommit("B", []string{commitC.ID(), commitD.ID()}, 3*time.Hour)
	commitA := saveCommit("A", []string{commitB.ID()}, 4*time.Hour)

	mainRefPath := filepath.Join(dir, GOGIT_DIRNAME, REFS_HEADS_DIRNAME, "main")
	if err := os.WriteFile(mainRefPath, []byte(commitA.ID()), 0644); err != nil {
		t.Fatalf("failed to point main at commit A: %v", err)
	}

	history := []Commit{commitA, commitB, commitC, commitD, commitE}
	for n := 1; n <= 5; n++ {
		got, err := repo.GetLastNCommits(n)
		if err != nil {
			t.Errorf("GetLastNCommits(%d) returned error: %v", n, err)
			continue
		}
		want := history[:n]
		if len(got) != len(want) {
			t.Errorf("GetLastNCommits(%d) returned %d commits, want %d", n, len(got), len(want))
			continue
		}
		for i := range want {
			if got[i] == nil {
				t.Errorf("GetLastNCommits(%d)[%d] is nil, want %s", n, i, want[i].CommitData().Message)
				continue
			}
			if got[i].ID() != want[i].ID() {
				t.Errorf("GetLastNCommits(%d)[%d] = %s, want %s",
					n, i, got[i].CommitData().Message, want[i].CommitData().Message)
			}
		}
	}
}
