package git

import (
	"os"
	"path/filepath"
	"testing"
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
