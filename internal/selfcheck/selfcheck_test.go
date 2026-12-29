package selfcheck

import (
	"context"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mad01/thismoon/kit/doctor"
	"github.com/mad01/worklog/internal/store"
)

// sandbox points the home, the config file and the store root at scratch
// paths, and returns the last two. Neither exists yet.
func sandbox(t *testing.T) (configPath, root string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", "")
	root = filepath.Join(dir, "store")
	t.Setenv("WORKLOG_DIR", root)
	return filepath.Join(dir, "config.yaml"), root
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// seed writes one item, which makes root a git repo with a commit.
func seed(t *testing.T, root string, remote store.Remote) {
	t.Helper()
	s := store.New(root)
	s.Now = func() time.Time { return time.Date(2026, 6, 17, 10, 0, 0, 0, time.UTC) }
	s.Remote = remote
	if _, err := s.Checkpoint("ABC-1", store.CheckpointInput{Where: "seeded"}); err != nil {
		t.Fatal(err)
	}
}

func collect(t *testing.T, configPath string) (doctor.Report, map[string]doctor.Result) {
	t.Helper()
	report := doctor.Collect(context.Background(), Checks(configPath))
	byName := make(map[string]doctor.Result, len(report.Checks))
	for _, r := range report.Checks {
		byName[r.Name] = r
	}
	return report, byName
}

func wantDetail(t *testing.T, r doctor.Result, status, detail string) {
	t.Helper()
	if r.Status != status || !strings.Contains(r.Detail, detail) {
		t.Errorf("result = %+v, want status %q and a detail containing %q", r, status, detail)
	}
}

func TestFreshMachinePassesAndWritesNothing(t *testing.T) {
	configPath, root := sandbox(t)

	report, got := collect(t, configPath)

	if !report.OK {
		t.Errorf("report = %+v, want a pass with no config and no store", report)
	}
	wantDetail(t, got["config-loads"], doctor.StatusSkipped, "defaults in use")
	wantDetail(t, got["store-git-repo"], doctor.StatusSkipped, "first write creates it")
	wantDetail(t, got["remote"], doctor.StatusSkipped, "none configured")
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("stat store root = %v, want it still missing", err)
	}
}

func TestHealthyLocalStore(t *testing.T) {
	configPath, root := sandbox(t)
	seed(t, root, store.Remote{})

	report, got := collect(t, configPath)

	if !report.OK {
		t.Errorf("report = %+v, want a pass", report)
	}
	wantDetail(t, got["store-git-repo"], doctor.StatusSkipped, "last commit ")
	wantDetail(t, got["store-items-load"], doctor.StatusSkipped, "items: 1")
}

func TestConfigFailures(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{name: "malformed", body: "scan: [", want: "parsing"},
		{
			name: "retired upstreams",
			body: "remote:\n  upstreams:\n    work: git@example.com:w.git\n",
			want: "remote.upstreams",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			configPath, _ := sandbox(t)
			write(t, configPath, tc.body)

			report, got := collect(t, configPath)

			if report.OK {
				t.Error("report.OK = true, want a failure")
			}
			wantDetail(t, got["config-loads"], doctor.StatusFail, tc.want)
		})
	}
}

func TestStoreFailures(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, root string)
		check string
		want  string
	}{
		{
			name:  "root is a file",
			setup: func(t *testing.T, root string) { write(t, root, "x") },
			check: "store-git-repo",
			want:  "not a directory",
		},
		{
			name: "not a git repo, though its parent is one",
			setup: func(t *testing.T, root string) {
				out, err := exec.Command("git", "init", filepath.Dir(root)).CombinedOutput()
				if err != nil {
					t.Fatalf("git init: %v: %s", err, out)
				}
				write(t, filepath.Join(root, "notes.txt"), "x")
			},
			check: "store-git-repo",
			want:  "not a git repo",
		},
		{
			name: "broken git dir",
			setup: func(t *testing.T, root string) {
				write(t, filepath.Join(root, ".git", "HEAD"), "garbage")
			},
			check: "store-git-repo",
			want:  "git rev-parse",
		},
		{
			name: "item that does not load",
			setup: func(t *testing.T, root string) {
				seed(t, root, store.Remote{})
				write(t, filepath.Join(root, "ABC-2", "CONTEXT.md"), "---\nstatus: [\n---\n")
			},
			check: "store-items-load",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			configPath, root := sandbox(t)
			tc.setup(t, root)

			report, got := collect(t, configPath)

			if report.OK {
				t.Error("report.OK = true, want a failure")
			}
			wantDetail(t, got[tc.check], doctor.StatusFail, tc.want)
		})
	}
}

func TestGitMissing(t *testing.T) {
	configPath, _ := sandbox(t)
	t.Setenv("PATH", t.TempDir())

	report, got := collect(t, configPath)

	if report.OK {
		t.Error("report.OK = true, want a failure without git")
	}
	wantDetail(t, got["git-on-path"], doctor.StatusFail, "git")
}

func TestRemoteIsReportedButNeverContacted(t *testing.T) {
	configPath, root := sandbox(t)
	// An unreachable URL with a credential in it: contacting it would fail, and
	// printing it would leak the token.
	const token = "made-up"
	remote := url.URL{
		Scheme: "https", User: url.UserPassword("user", token),
		Host: "unreachable.invalid", Path: "/w.git",
	}
	write(t, configPath, "remote:\n  url: "+remote.String()+"\n")

	report, got := collect(t, configPath)

	if !report.OK {
		t.Errorf("report = %+v, want a pass", report)
	}
	wantDetail(t, got["remote"], doctor.StatusSkipped, "nothing pushed from this store yet")
	if strings.Contains(got["remote"].Detail, token) {
		t.Errorf("detail %q leaks the remote URL", got["remote"].Detail)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("stat store root = %v, want no clone", err)
	}
}

func TestRemoteCountsUnpushedCommits(t *testing.T) {
	configPath, root := sandbox(t)
	bare := filepath.Join(t.TempDir(), "origin.git")
	if out, err := exec.Command("git", "init", "--bare", bare).CombinedOutput(); err != nil {
		t.Fatalf("git init --bare: %v: %s", err, out)
	}
	write(t, configPath, "remote:\n  url: "+bare+"\n  push: false\n")

	seed(t, root, store.Remote{URL: bare, Push: true})
	_, got := collect(t, configPath)
	wantDetail(t, got["remote"], doctor.StatusSkipped, "push off, not contacted; no unpushed commits")

	s := store.New(root)
	if _, err := s.Checkpoint("ABC-1", store.CheckpointInput{Note: "local only"}); err != nil {
		t.Fatal(err)
	}
	_, got = collect(t, configPath)
	wantDetail(t, got["remote"], doctor.StatusSkipped, "unpushed commits: 1")
}
