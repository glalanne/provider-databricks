package scripts

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestCheckProviderUpdate(t *testing.T) {
	tests := []struct {
		tag, current, update string
	}{
		{"v1.2.10", "1.2.9", "true"},
		{"v1.2.10", "1.2.10", "false"},
		{"v1.2.9", "1.2.10", "false"},
		{"v2.0.0", "1.99.99", "true"},
		{"v01.2.3", "1.2.3", ""},
		{"v1.2.3-rc.1", "1.2.3", ""},
		{"v1.2.3", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.tag+"_"+tt.current, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "output")
			cmd := exec.CommandContext(t.Context(), "bash", "check-provider-update.sh", tt.tag, tt.current)
			cmd.Env = append(os.Environ(), "GITHUB_OUTPUT="+output)
			log, err := cmd.CombinedOutput()
			if (err == nil) != (tt.update != "") {
				t.Fatalf("check: %v\n%s", err, log)
			}
			if tt.update == "" {
				if _, err := os.Stat(output); !os.IsNotExist(err) {
					t.Fatal("invalid input produced output")
				}
				return
			}
			data, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			want := fmt.Sprintf("tag=%s\nversion=%s\nupdate=%s\n", tt.tag, strings.TrimPrefix(tt.tag, "v"), tt.update)
			if string(data) != want {
				t.Fatalf("output = %q, want %q", data, want)
			}
		})
	}
}

func TestPrepareUpstreamFork(t *testing.T) {
	dir := t.TempDir()
	upstream := filepath.Join(dir, "upstream")
	fork := filepath.Join(dir, "fork.git")
	work := filepath.Join(dir, "work")
	template := filepath.Join(dir, "xpprovider.go")
	output := filepath.Join(dir, "output")

	runGit(t, "init", "-b", "main", upstream)
	if err := os.WriteFile(filepath.Join(upstream, "README"), []byte("upstream\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, "-C", upstream, "add", "README")
	runGit(t, "-C", upstream, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "upstream")
	runGit(t, "-C", upstream, "tag", "v1.2.3")
	runGit(t, "clone", "--bare", upstream, fork)
	runGit(t, "clone", fork, work)
	if err := os.WriteFile(template, []byte("package xpprovider\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	prepare := func(tag string, wantSuccess bool) string {
		t.Helper()
		if err := os.WriteFile(output, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), "bash", "prepare-upstream-fork.sh", work, upstream, tag, template)
		cmd.Env = append(os.Environ(), "GITHUB_OUTPUT="+output)
		log, err := cmd.CombinedOutput()
		if (err == nil) != wantSuccess {
			t.Fatalf("prepare %s: %v\n%s", tag, err, log)
		}
		data, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(data))
	}

	got := prepare("v1.2.3", true)
	sha := runGit(t, "-C", work, "rev-parse", "HEAD")
	dateCmd := exec.CommandContext(t.Context(), "git", "-C", work, "show", "-s", "--date=format-local:%Y%m%d%H%M%S", "--format=%cd", "HEAD")
	dateCmd.Env = append(os.Environ(), "TZ=UTC")
	date, err := dateCmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("pseudo_version=v0.0.0-%s-%s", strings.TrimSpace(string(date)), sha[:12])
	if got != want {
		t.Fatalf("pseudo-version = %q, want %q", got, want)
	}
	if remoteSHA := runGit(t, "--git-dir", fork, "rev-parse", "refs/heads/upjet-1.2.3"); remoteSHA != sha {
		t.Fatalf("fork branch = %s, want %s", remoteSHA, sha)
	}
	if got := runGit(t, "-C", work, "show", "HEAD:xpprovider/xpprovider.go"); got != "package xpprovider" {
		t.Fatalf("xpprovider contents = %q", got)
	}
	if got := prepare("v1.2.3", true); got != want {
		t.Fatalf("retry returned %q, want %q", got, want)
	}

	runGit(t, "-C", upstream, "tag", "v1.2.4")
	upstreamSHA := runGit(t, "-C", upstream, "rev-parse", "HEAD")
	runGit(t, "--git-dir", fork, "update-ref", "refs/heads/upjet-1.2.4", upstreamSHA)
	if got := prepare("v1.2.4", false); got != "" {
		t.Fatalf("incompatible branch produced output %q", got)
	}
	if remoteSHA := runGit(t, "--git-dir", fork, "rev-parse", "refs/heads/upjet-1.2.4"); remoteSHA != upstreamSHA {
		t.Fatal("incompatible fork branch was modified")
	}
	if got := prepare("invalid", false); got != "" {
		t.Fatalf("invalid tag produced output %q", got)
	}
}
