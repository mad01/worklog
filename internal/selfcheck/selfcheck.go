// Package selfcheck builds the check list behind `worklog doctor`. Every check
// reads local state only: nothing is written, cloned or fetched, and the
// configured remote is never contacted.
package selfcheck

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"

	"github.com/mad01/thismoon/kit/doctor"
	"github.com/mad01/worklog/internal/config"
	"github.com/mad01/worklog/internal/store"
)

// Checks returns the doctor checks for the config file at configOverride (the
// --config flag or $WORKLOG_CONFIG; empty means the default path) and the
// store root this machine resolves.
func Checks(configOverride string) []doctor.Check {
	return []doctor.Check{
		{Name: "config-loads", Run: func(context.Context) error {
			return checkConfig(configOverride)
		}},
		{Name: "git-on-path", Run: func(context.Context) error {
			return checkGit()
		}},
		{Name: "store-git-repo", Run: func(context.Context) error {
			return withStore(checkRepo)
		}},
		{Name: "store-items-load", Run: func(context.Context) error {
			return withStore(checkItems)
		}},
		{Name: "remote", Run: func(context.Context) error {
			return checkRemote(configOverride)
		}},
	}
}

func loadConfig(override string) (config.Config, string, error) {
	path, err := config.Path(override)
	if err != nil {
		return config.Config{}, "", err
	}
	cfg, err := config.Load(path)
	return cfg, path, err
}

func checkConfig(override string) error {
	cfg, path, err := loadConfig(override)
	switch {
	case err != nil:
		return err
	case !config.Exists(path):
		return doctor.Skip("no file at " + path + ", defaults in use")
	case cfg.Remote.RetiredUpstreams():
		return fmt.Errorf("%s sets remote.upstreams, which is no longer read, so nothing is "+
			"pushed; set remote.url to the upstream for this machine", path)
	}
	return doctor.Skip(path)
}

func checkGit() error {
	path, err := exec.LookPath("git")
	if err != nil {
		return fmt.Errorf("every write commits with git: %w", err)
	}
	return doctor.Skip(path)
}

// withStore runs check on the store at the resolved root. A root that does not
// exist is a fresh machine, not a fault: the first write creates it.
func withStore(check func(*store.Store) error) error {
	s, err := store.NewDefault()
	if err != nil {
		return err
	}
	info, err := os.Stat(s.Root)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return doctor.Skip("no store at " + s.Root + " yet, the first write creates it")
	case err != nil:
		return err
	case !info.IsDir():
		return fmt.Errorf("the store root %s is not a directory", s.Root)
	}
	return check(s)
}

func checkRepo(s *store.Store) error {
	if err := s.CheckRepo(); err != nil {
		return err
	}
	last, err := s.LastCommit()
	if err != nil {
		return err
	}
	if last == "" {
		return doctor.Skip(s.Root + ", no commits yet")
	}
	return doctor.Skip(s.Root + ", last commit " + last)
}

func checkItems(s *store.Store) error {
	items, err := s.List("", "")
	if err != nil {
		return err
	}
	return doctor.Skip(fmt.Sprintf("items: %d", len(items)))
}

// checkRemote reports the upstream without contacting it. The URL stays out of
// the output, because an https remote can carry a token.
func checkRemote(override string) error {
	cfg, _, err := loadConfig(override)
	if err != nil {
		return doctor.Skip("unknown, the config did not load")
	}
	if cfg.Remote.URL == "" {
		return doctor.Skip("none configured, the store stays on this machine")
	}
	push := "on"
	if !cfg.Remote.PushEnabled() {
		push = "off"
	}
	return doctor.Skip(fmt.Sprintf("configured, push %s, not contacted; %s", push, unpushed()))
}

// unpushed describes how far the store is ahead of its upstream, as of the
// last push or pull.
func unpushed() string {
	const unknown = "nothing pushed from this store yet"
	s, err := store.NewDefault()
	if err != nil {
		return unknown
	}
	n, err := s.Unpushed()
	switch {
	case err != nil:
		return unknown
	case n == 0:
		return "no unpushed commits"
	}
	return fmt.Sprintf("unpushed commits: %d, run 'worklog sync'", n)
}
