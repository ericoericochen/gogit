package git

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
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

// Decoder
type CommitDecoder struct {
	b []byte
}

func NewCommitDecoder(b []byte) *CommitDecoder {
	return &CommitDecoder{b: b}
}

func (cd *CommitDecoder) Decode(oid string) (Commit, error) {
	s := string(cd.b)
	parts := strings.Split(s, "\n\n")
	body := parts[0]
	message := parts[1]

	var tree string
	parents := []string{}
	var author Signature
	var committer Signature
	var err error

	for _, line := range strings.Split(body, "\n") {
		fmt.Println(line)
		if strings.HasPrefix(line, "tree") {
			tree, _ = strings.CutPrefix(line, "tree ")
		} else if strings.HasPrefix(line, "parent ") {
			parent, _ := strings.CutPrefix(line, "parent ")
			parents = append(parents, parent)
		} else if strings.HasPrefix(line, "author") {
			sig, _ := strings.CutPrefix(line, "author ")
			author, err = parseSignature(sig)
			if err != nil {
				return nil, err
			}
		} else if strings.HasPrefix(line, "committer") {
			sig, _ := strings.CutPrefix(line, "committer ")
			committer, err = parseSignature(sig)
			if err != nil {
				return nil, err
			}
		}
	}

	commit := NewVerifiedCommit(oid, &CommitData{
		Tree:      tree,
		Parents:   parents,
		Author:    author,
		Committer: committer,
		Message:   message,
	})

	return commit, nil
}

var signaturePattern = regexp.MustCompile(`^(.+) <([^>]+)> (\d+) ([+-]\d{4})$`)

func parseSignature(s string) (Signature, error) {
	matches := signaturePattern.FindStringSubmatch(s)
	if matches == nil {
		return Signature{}, fmt.Errorf("malformed signature: %v", s)
	}
	unix, err := strconv.ParseInt(matches[3], 10, 64)
	if err != nil {
		return Signature{}, err
	}
	zoneTime, err := time.Parse("-0700", matches[4])
	if err != nil {
		return Signature{}, err
	}
	_, offset := zoneTime.Zone()
	return Signature{
		Name:      matches[1],
		Email:     matches[2],
		Timestamp: time.Unix(unix, 0).In(time.FixedZone(matches[4], offset)),
	}, nil
}
