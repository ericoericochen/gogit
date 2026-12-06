package gogit

import (
	"fmt"
	"time"
)

type Commit interface {
	Object
	Tree() string
	Parent() []string
	Author() Author
	Committer() Author
	Message() string
}

type commitObject struct {
	id        string
	tree      string
	parent    []string
	author    Author
	committer Author
	message   string
}

type Author struct {
	Name      string
	Email     string
	Timestamp time.Time
}

func (a Author) String() string {
	return fmt.Sprintf("%v <%v> %v %v",
		a.Name, a.Email, a.Timestamp.Unix(), a.Timestamp.Format("-0700"))
}

type CommitArgs struct {
	Parent   []string
	Tree     string
	Author   Author
	Commiter Author
	Message  string
}

func (c *commitObject) ID() string {
	return c.id
}

func (c *commitObject) ObjectType() ObjectType {
	return CommitType
}

func (c *commitObject) Tree() string {
	return c.tree
}

func (c *commitObject) Parent() []string {
	return c.parent
}

func (c *commitObject) Author() Author {
	return c.author
}

func (c *commitObject) Committer() Author {
	return c.committer
}

func (c *commitObject) Message() string {
	return c.message
}

func (c *commitObject) Bytes() []byte {
	return []byte(c.String())
}

func (c *commitObject) String() string {
	s := ""
	s += fmt.Sprintf("tree %v\n", c.tree)
	for _, parent := range c.parent {
		s += fmt.Sprintf("parent %v\n", parent)
	}
	s += fmt.Sprintf("author %v\n", c.author)
	s += fmt.Sprintf("committer %v\n\n", c.committer)
	s += c.message
	return s
}

func NewCommit(args *CommitArgs) Commit {
	commit := &commitObject{
		tree:      args.Tree,
		parent:    args.Parent,
		author:    args.Author,
		committer: args.Commiter,
		message:   args.Message,
	}
	objectID := computeObjectID(CommitType, commit.Bytes())
	commit.id = objectID
	return commit
}

func NewVerifiedCommit(objectID string, args *CommitArgs) Commit {
	return &commitObject{
		id:        objectID,
		tree:      args.Tree,
		parent:    args.Parent,
		author:    args.Author,
		committer: args.Commiter,
		message:   args.Message,
	}
}
