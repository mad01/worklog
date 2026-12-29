package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// The methods here back `worklog doctor`. They only read: none of them
// initializes, clones, fetches or commits, unlike the write path in store.go.

// CheckRepo reports whether the store root is a git repo that git can read. It
// looks for .git in the root itself, so a store directory that merely sits
// inside another checkout does not pass.
func (s *Store) CheckRepo() error {
	if _, err := os.Stat(filepath.Join(s.Root, ".git")); err != nil {
		return fmt.Errorf("worklog: %s is not a git repo: %w", s.Root, err)
	}
	_, err := s.gitOut("rev-parse", "--git-dir")
	return err
}

// LastCommit returns the short hash and date of the store's newest commit, or
// "" for a repo with no commits yet.
func (s *Store) LastCommit() (string, error) {
	refs, err := s.gitOut("for-each-ref", "--count=1", "refs/heads")
	if err != nil || refs == "" {
		return "", err
	}
	return s.gitOut("log", "-1", "--format=%h %cs")
}

// Unpushed counts the commits the current branch has beyond its upstream, as
// of the last push or pull. It reads the local tracking ref and never contacts
// the remote. A branch with no upstream is an error.
func (s *Store) Unpushed() (int, error) {
	out, err := s.gitOut("rev-list", "--count", "@{upstream}..HEAD")
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(out)
}
