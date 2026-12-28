package git

import (
	"fmt"
	"time"
)

type Commit interface {
	Object
	CommitData() *CommitData
}

type CommitData struct {
	Tree      string
	Parents   []string
	Author    Signature
	Committer Signature
	Message   string
}

// Signature of the author / committer.
// Contains the name, email, and timestamp.
type Signature struct {
	Name      string
	Email     string
	Timestamp time.Time
}

func (s Signature) String() string {
	return fmt.Sprintf("%v <%v> %v %v",
		s.Name, s.Email, s.Timestamp.Unix(), s.Timestamp.Format("-0700"))
}

func (c *CommitData) ObjectType() ObjectType {
	return CommitType
}

func (c *CommitData) Bytes() []byte {
	return []byte(c.String())
}

func (c *CommitData) String() string {
	s := ""
	s += fmt.Sprintf("tree %v\n", c.Tree)
	for _, parent := range c.Parents {
		s += fmt.Sprintf("parent %v\n", parent)
	}
	s += fmt.Sprintf("author %v\n", c.Author)
	s += fmt.Sprintf("committer %v\n\n", c.Committer)
	s += c.Message
	return s
}

// Implementation of Commit
type gitCommit struct {
	id   string
	data *CommitData
}

func (c *gitCommit) ID() string {
	return c.id
}

func (c *gitCommit) ObjectType() ObjectType {
	return c.Data().ObjectType()
}

func (c *gitCommit) Data() ObjectData {
	return c.data
}

func (c *gitCommit) CommitData() *CommitData {
	return c.data
}

func (c *gitCommit) Marshal() []byte {
	return getObjectBytes(c.ObjectType(), c.Data().Bytes())
}

func NewCommit(data *CommitData) Commit {
	oid := GetObjectID(data)
	commit := NewVerifiedCommit(oid, data)
	return commit
}

func NewVerifiedCommit(oid string, data *CommitData) Commit {
	return &gitCommit{
		id:   oid,
		data: data,
	}
}
