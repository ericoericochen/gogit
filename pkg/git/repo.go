package git

import (
	"bytes"
	"compress/zlib"
	"container/heap"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const GOGIT_DIRNAME = ".gogit"
const OBJECTS_DIRNAME = "objects"
const REFS_HEADS_DIRNAME = "refs/heads"
const REF_PREFIX = "ref: refs/heads/"

// Errors
var ErrObjectNotFound = errors.New("ErrObjectNotFound")
var ErrCommitNotFound = errors.New("ErrCommitNotFound")

type Repo interface {
	Dir() string                          // directory of the repo, the parent directory of the ".gogit" folder
	SaveObject(object Object) error       // save the object to the object store
	GetObject(oid string) (Object, error) // get the object from the object store by id
	GetCommit(oid string) (Commit, error) // get the commit by oid
	AddToIndex(path string) error         // add a file to the index TODO: support multiple files
	Commit(message string) error          // make a commit
	GetCurrentBranch() (Branch, error)
	Checkout(id string) error // checkout a commit
	GetHead() (*Head, error)  // get the HEAD of the repo
	GetLastNCommits(n int) ([]Commit, error)
	// GetCommit(oid string) (Commit, error)
}

// Implementation of Repo
type gitRepo struct {
	dir string
}

// Public Methods
func (r *gitRepo) Dir() string {
	return r.dir
}

func (r *gitRepo) SaveObject(object Object) error {
	// save the object at .gogit/objects/id[:2]/id[2:]
	objectID := object.ID()
	objectDir := filepath.Join(r.objectsDir(), objectID[:2])
	objectPath := filepath.Join(objectDir, objectID[2:])
	if err := os.MkdirAll(objectDir, 0755); err != nil {
		return err
	}

	// zlib compress the object and write to the file
	f, err := os.Create(objectPath)
	defer f.Close()
	if err != nil {
		return err
	}
	encoded := object.Marshal()
	w := zlib.NewWriter(f)
	defer w.Close()
	if _, err := w.Write(encoded); err != nil {
		return err
	}

	return nil
}

func (r *gitRepo) GetObject(oid string) (Object, error) {
	objectPath := filepath.Join(r.objectsDir(), oid[:2], oid[2:])
	f, err := os.Open(objectPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrObjectNotFound
		}
		return nil, err
	}
	defer f.Close()
	reader, err := zlib.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	b, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	buf := bytes.NewReader(b)
	decoder := NewObjectDecoder(buf)
	object, err := decoder.Decode(oid)
	return object, err
}

func (r *gitRepo) GetCommit(oid string) (Commit, error) {
	object, err := r.GetObject(oid)
	if err != nil {
		return nil, err
	}
	commit, ok := object.(Commit)
	if !ok {
		return nil, ErrCommitNotFound
	}
	return commit, nil
}

func (r *gitRepo) AddToIndex(path string) error {
	// TODO: assume for now path points to a file
	// resolve path to absolute path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	// check if file lives under the repo dir
	if !strings.HasPrefix(absPath, r.dir) {
		return fmt.Errorf("fatal: %v: '%v' is outside repository at '%v'", path, path, r.dir)
	}

	// create the blob object
	f, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	object := NewBlob(&BlobData{Data: f})

	// save the object to the object store
	err = r.SaveObject(object)
	if err != nil {
		return err
	}

	// add to the index
	// create the index entry
	fileName, err := filepath.Rel(r.dir, absPath)
	if err != nil {
		return err
	}
	info, err := os.Stat(absPath)
	if err != nil {
		return err
	}
	entry := NewIndexEntryFromFileInfo(fileName, object.ID(), info)

	// add the file to the index
	index, err := r.loadIndex()
	if err != nil {
		return err
	}
	index.Add(entry)

	// save the index
	err = r.saveIndex(index)
	if err != nil {
		return err
	}
	return err
}

func (r *gitRepo) Commit(message string) error {
	// construct tree graph
	index, err := r.loadIndex()
	if err != nil {
		return err
	}
	treeGraph := newTreeGraphFromIndex(index)
	fmt.Println(treeGraph)

	// save all the tree objects
	for _, tree := range treeGraph.trees {
		r.SaveObject(tree)
	}

	// TODO: read the commit of the current branch
	// read the previous commit object id
	var parent []string
	refFilePath := filepath.Join(r.refsDir(), "main")
	refBytes, err := os.ReadFile(refFilePath)
	if err == nil {
		parent = append(parent, string(refBytes))
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	// TODO: replace these with global git config
	// create commit object and save it
	// get the previous commit object id
	timestamp := time.Now()
	author := Signature{
		Name:      "Eric Chen",
		Email:     "ericchen9025@gmail.com",
		Timestamp: timestamp,
	}
	committer := Signature{
		Name:      "Eric Chen",
		Email:     "ericchen9025@gmail.com",
		Timestamp: timestamp,
	}
	commit := NewCommit(&CommitData{
		Tree:      treeGraph.rootObjectID,
		Parents:   parent,
		Author:    author,
		Committer: committer,
		Message:   message,
	})
	fmt.Println(commit.ID())

	// save the commit object
	err = r.SaveObject(commit)
	if err != nil {
		return err
	}

	// get the current branch
	branch, err := r.getCurrentBranch()
	if err != nil {
		return err
	}

	// update the branch ref to point to the latest commit
	err = r.setCommitIdOnBranch(branch, commit.ID())
	if err != nil {
		return err
	}

	return nil
}

func (r *gitRepo) GetCurrentBranch() (Branch, error) {
	headPath := filepath.Join(r.internalDir(), "HEAD")
	data, err := os.ReadFile(headPath)
	if err != nil {
		return nil, err
	}
	ref := string(data)
	if strings.HasPrefix(ref, "ref: refs/heads/") {
		name := strings.TrimSpace(ref[16:])
		commitID, err := r.getCommitIDForBranch(name)
		if err != nil {
			return nil, err
		}
		return NewBranch(name, commitID), nil
	}
	return nil, nil
}

func (r *gitRepo) Checkout(id string) error {
	return nil
}

func (r *gitRepo) GetHead() (*Head, error) {
	// read the head file
	headData, err := os.ReadFile(r.headPath())
	if err != nil {
		return nil, err
	}
	headStr := strings.TrimSpace(string(headData))

	var branchPtr *string
	var commitIdPtr *string
	var detached bool

	if strings.HasPrefix(headStr, REF_PREFIX) {
		detached = false
		// get the branch
		branch, _ := strings.CutPrefix(headStr, REF_PREFIX)
		branchPtr = &branch

		// get the commit id at the branch
		commitId, err := r.getCommitIDForBranch(branch)
		if err != nil && !errors.Is(err, ErrNoCommitIdForBranch) {
			return nil, err
		}

		if commitId != "" {
			commitIdPtr = &commitId
		}
	} else {
		detached = true
		// points to commit id
		commitIdPtr = &headStr
	}

	// check if it is a commit id or references a branchx
	head := &Head{
		Branch:   branchPtr,
		CommitID: commitIdPtr,
		Detached: detached,
	}

	return head, nil
}

func (r *gitRepo) GetLastNCommits(n int) ([]Commit, error) {
	// commit ids we have visited so far
	visitedCommits := map[string]bool{}

	// heap to keep track of commits in queue
	// popped commit is the lastest commit
	commitHeap := &commitHeap{}
	heap.Init(commitHeap)
	commits := []Commit{}

	// get the commit at head
	head, err := r.GetHead()
	if err != nil {
		return nil, err
	}

	// no commit id
	if head.CommitID == nil {
		return commits, nil
	}

	// get the commit
	tipCommit, err := r.GetCommit(*head.CommitID)
	if err != nil {
		return nil, err
	}

	visitedCommits[tipCommit.ID()] = true
	heap.Push(commitHeap, tipCommit)

	// graph traversal to get commits
	for {
		commit := heap.Pop(commitHeap).(Commit)
		commits = append(commits, commit)

		// if num commits is at `n` stop
		if len(commits) == n {
			break
		}

		// get the parents of the commit
		for _, parentId := range commit.CommitData().Parents {
			// skip commits that have are enqueued
			if _, visited := visitedCommits[parentId]; visited {
				continue
			}
			parentCommit, err := r.GetCommit(parentId)
			if err != nil {
				return nil, err
			}
			visitedCommits[parentCommit.ID()] = true
			heap.Push(commitHeap, parentCommit)
		}

		// break if the heap is empty
		if len(*commitHeap) == 0 {
			break
		}
	}

	return commits, nil
}

// Private methods
func (r *gitRepo) internalDir() string {
	return filepath.Join(r.dir, GOGIT_DIRNAME)
}

func (r *gitRepo) objectsDir() string {
	return filepath.Join(r.internalDir(), OBJECTS_DIRNAME)
}

func (r *gitRepo) refsDir() string {
	return filepath.Join(r.internalDir(), REFS_HEADS_DIRNAME)
}

func (r *gitRepo) indexPath() string {
	return filepath.Join(r.internalDir(), "index")
}

func (r *gitRepo) headPath() string {
	return filepath.Join(r.internalDir(), "HEAD")
}

func (r *gitRepo) getCurrentBranch() (string, error) {
	headPath := filepath.Join(r.internalDir(), "HEAD")
	data, err := os.ReadFile(headPath)
	if err != nil {
		return "", err
	}
	ref := string(data)
	parts := strings.Split(ref, "/")
	branch := strings.TrimSpace(parts[len(parts)-1])
	return branch, nil
}

var ErrNoCommitIdForBranch = errors.New("ErrNoCommitIdForBranch")

func (r *gitRepo) getCommitIDForBranch(name string) (string, error) {
	refPath := filepath.Join(r.refsDir(), name)
	data, err := os.ReadFile(refPath)

	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrNoCommitIdForBranch
		}
		return "", err
	}
	commitID := string(data)
	return commitID, nil
}

func (r *gitRepo) setCommitIdOnBranch(branch string, commitId string) error {
	branchPath := filepath.Join(r.refsDir(), branch)
	err := os.WriteFile(branchPath, []byte(commitId), 0644)
	return err
}

func (r *gitRepo) loadIndex() (Index, error) {
	indexPath := r.indexPath()
	file, err := os.Open(indexPath)
	if err != nil {
		return nil, err
	}
	decoder := NewIndexDecoder(file)
	index, err := decoder.Decode()
	if err != nil {
		return nil, err
	}
	return index, nil
}

func (r *gitRepo) saveIndex(index Index) error {
	indexPath := r.indexPath()
	if err := os.WriteFile(indexPath, MarshalIndex(index), 0644); err != nil {
		return err
	}
	return nil
}

var NoRepoAtPathError = errors.New("no repo at path error")

// Get the current repository at the current working directory
func NewRepoFromDir(path string) (Repo, error) {
	if !isDir(path) {
		return nil, NoRepoAtPathError
	}
	return newRepoFromDir(path)
}

// TODO: make this iterative
func newRepoFromDir(path string) (Repo, error) {
	// check if there is a .gogit directory
	// if not recursively go to the parent dir until we get to the repo
	// or we reach the root dir and there does not exist a repo
	gogitDir := filepath.Join(path, GOGIT_DIRNAME)
	gogitDirExists := isDir(gogitDir)

	if !gogitDirExists {
		if path == "/" {
			return nil, NoRepoAtPathError
		}
		parentDir := filepath.Dir(path)
		return newRepoFromDir(parentDir)
	}

	// initialize the repo
	repo := &gitRepo{
		dir: path,
	}

	return repo, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func InitRepo(dir string) error {
	// initialize the .gogit directory with objects/, refs/heads, refs/tags, index and HEAD
	ggitDir := filepath.Join(dir, GOGIT_DIRNAME)
	objectsDir := filepath.Join(ggitDir, "objects")
	refsHeadsDir := filepath.Join(ggitDir, "refs/heads")
	refsTagsDir := filepath.Join(ggitDir, "refs/tags")

	if err := os.MkdirAll(objectsDir, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(refsHeadsDir, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(refsTagsDir, 0755); err != nil {
		return err
	}

	// write index file
	indexFile := filepath.Join(ggitDir, "index")
	index := NewIndex()
	if err := os.WriteFile(indexFile, MarshalIndex(index), 0644); err != nil {
		return err
	}

	// write ref: refs/heads/main to HEAD
	headFile := filepath.Join(ggitDir, "HEAD")
	headContent := []byte("ref: refs/heads/main\n")
	if err := os.WriteFile(headFile, headContent, 0644); err != nil {
		return err
	}

	fmt.Println(fmt.Sprintf("Initialized empty %v repository in %v", GOGIT_DIRNAME, dir))

	return nil
}
