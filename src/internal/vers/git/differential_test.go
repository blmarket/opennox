package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}

func silenceStderr(t *testing.T) {
	t.Helper()
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stderr
	os.Stderr = devNull
	t.Cleanup(func() {
		os.Stderr = orig
		devNull.Close()
	})
}

func TestDifferentialEnvOverrides(t *testing.T) {
	t.Setenv("GIT_SHA", "deadbeef")
	t.Setenv("GIT_TAG", "v1.2.3")

	if got := SHA(); got != "deadbeef" {
		t.Fatalf("SHA() = %q, want %q", got, "deadbeef")
	}
	if got := ShortSHA(); got != "deadbeef" {
		t.Fatalf("ShortSHA() = %q, want %q", got, "deadbeef")
	}
	vers, sha := Version()
	if vers != "v1.2.3" || sha != "" {
		t.Fatalf("Version() = (%q, %q), want (%q, %q)", vers, sha, "v1.2.3", "")
	}
	if got := FullVersion(); got != "v1.2.3" {
		t.Fatalf("FullVersion() = %q, want %q", got, "v1.2.3")
	}
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	val, ok := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if ok {
			_ = os.Setenv(key, val)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}

func TestDifferentialGitRepo(t *testing.T) {
	repo := t.TempDir()
	unsetEnv(t, "GIT_DIR")
	unsetEnv(t, "GIT_WORK_TREE")
	runGit(t, repo, "init")
	runGit(t, repo, "commit", "--allow-empty", "-m", "initial")

	t.Chdir(repo)
	t.Setenv("GIT_SHA", "")
	t.Setenv("GIT_TAG", "")

	fullSHA := SHA()
	shortSHA := ShortSHA()
	if len(fullSHA) < 40 {
		t.Fatalf("SHA() = %q, expected full 40-char hash", fullSHA)
	}
	if shortSHA == "" || !strings.HasPrefix(fullSHA, shortSHA) {
		t.Fatalf("ShortSHA() = %q is not a prefix of SHA() = %q", shortSHA, fullSHA)
	}

	// Untagged commit falls back to defVersion + shortSHA.
	vers, sha := Version()
	if vers != defVersion || sha != shortSHA {
		t.Fatalf("untagged Version() = (%q, %q), want (%q, %q)", vers, sha, defVersion, shortSHA)
	}
	if got, want := FullVersion(), defVersion+"-"+shortSHA; got != want {
		t.Fatalf("untagged FullVersion() = %q, want %q", got, want)
	}

	// Tagged commit returns tag name and empty sha.
	runGit(t, repo, "tag", "v9.8.7")
	vers, sha = Version()
	if !strings.Contains(vers, "v9.8.7") || sha != "" {
		t.Fatalf("tagged Version() = (%q, %q), want tag v9.8.7 and empty sha", vers, sha)
	}
	if got := FullVersion(); got != vers {
		t.Fatalf("tagged FullVersion() = %q, want %q", got, vers)
	}
}

func TestDifferentialNoGitRepo(t *testing.T) {
	nonRepo := t.TempDir()
	t.Chdir(nonRepo)
	unsetEnv(t, "GIT_DIR")
	unsetEnv(t, "GIT_WORK_TREE")
	t.Setenv("GIT_SHA", "")
	t.Setenv("GIT_TAG", "")
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(nonRepo))
	silenceStderr(t)

	if got := SHA(); got != "" {
		t.Fatalf("SHA() in non-repo = %q, want empty", got)
	}
	if got := ShortSHA(); got != "" {
		t.Fatalf("ShortSHA() in non-repo = %q, want empty", got)
	}
	vers, sha := Version()
	if vers != defVersion || sha != "" {
		t.Fatalf("Version() in non-repo = (%q, %q), want (%q, %q)", vers, sha, defVersion, "")
	}
	if got := FullVersion(); got != defVersion {
		t.Fatalf("FullVersion() in non-repo = %q, want %q", got, defVersion)
	}
}
