package version

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func saveVersionState(t *testing.T) {
	t.Helper()
	origVersion := version
	origCommit := commit
	origTransport := http.DefaultClient.Transport
	origLatestVers := latest.vers
	t.Cleanup(func() {
		version = origVersion
		commit = origCommit
		http.DefaultClient.Transport = origTransport
		latest = struct {
			sync.Once
			vers string
		}{vers: origLatestVers}
	})
}

func resetLatestOnce() {
	latest = struct {
		sync.Once
		vers string
	}{}
}

func makeResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func TestDifferentialVersionInfo(t *testing.T) {
	saveVersionState(t)

	// Default dev build state.
	version = DefVersion
	commit = devCommit
	if Version() != DefVersion || Commit() != devCommit {
		t.Fatalf("defaults mismatch: %q %q", Version(), Commit())
	}
	if !IsDev() {
		t.Fatal("default version should be dev")
	}
	if got, want := ClientVersion(), DefVersion+" ("+devCommit+")"; got != want {
		t.Fatalf("ClientVersion() = %q, want %q", got, want)
	}
	LogVersion()

	// Release version with real commit.
	version = "v1.9.0"
	commit = "abc1234"
	if IsDev() {
		t.Fatal("release version with commit should not be dev")
	}
	if got := ClientVersion(); got != "v1.9.0" {
		t.Fatalf("release ClientVersion() = %q, want v1.9.0", got)
	}

	// Prerelease version with real commit is still dev.
	version = "v1.9.0-rc1"
	commit = "abc1234"
	if !IsDev() {
		t.Fatal("prerelease should be dev")
	}
	if got, want := ClientVersion(), "v1.9.0-rc1 (abc1234)"; got != want {
		t.Fatalf("prerelease ClientVersion() = %q, want %q", got, want)
	}

	// Non-semver version with real commit is dev.
	version = "custom"
	commit = "abc1234"
	if !IsDev() {
		t.Fatal("invalid semver should be dev")
	}
}

func TestDifferentialSemverHelpers(t *testing.T) {
	if !semverIsValid("v1.2.3") || !semverIsValid("v1.9.0-dev") {
		t.Fatal("expected valid semvers")
	}
	if semverIsValid("") || semverIsValid("1.2.3") || semverIsValid("invalid") {
		t.Fatal("expected invalid semvers")
	}

	if !semverIsDev("bad") || !semverIsDev("v1.0.0-alpha1") || semverIsDev("v1.0.0") {
		t.Fatal("semverIsDev mismatch")
	}

	if got := semverLatestFromList(nil); got != "" {
		t.Fatalf("empty list got %q, want empty", got)
	}
	if got := semverLatestFromList([]string{"latest", "main", "1.0.0"}); got != "" {
		t.Fatalf("all-invalid list got %q, want empty", got)
	}
	tags := []string{"latest", "v1.2.0", "v1.10.0-alpha1", "not-semver", "v1.9.5", "v1.10.0"}
	if got := semverLatestFromList(tags); got != "v1.10.0" {
		t.Fatalf("semverLatestFromList = %q, want v1.10.0", got)
	}
}

func TestDifferentialGithubClient(t *testing.T) {
	saveVersionState(t)
	ctx := context.Background()

	// getGithubToken error paths.
	var nilCtx context.Context
	if _, err := getGithubToken(nilCtx); err == nil {
		t.Fatal("getGithubToken(nil) should fail")
	}

	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New("dial failed")
	})
	if _, err := getGithubToken(ctx); err == nil || !strings.Contains(err.Error(), "dial failed") {
		t.Fatalf("expected transport error, got %v", err)
	}
	if _, err := latestGithub(ctx); err == nil || !strings.Contains(err.Error(), "github:") {
		t.Fatalf("expected wrapped github token error, got %v", err)
	}

	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return makeResponse(http.StatusInternalServerError, "err"), nil
	})
	if _, err := getGithubToken(ctx); err == nil || !strings.Contains(err.Error(), "status:") {
		t.Fatalf("expected status error, got %v", err)
	}

	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return makeResponse(http.StatusOK, "{invalid"), nil
	})
	if _, err := getGithubToken(ctx); err == nil {
		t.Fatal("expected JSON decode error for token")
	}

	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return makeResponse(http.StatusOK, `{"token":""}`), nil
	})
	if _, err := getGithubToken(ctx); err == nil || !strings.Contains(err.Error(), "cannot get Github token") {
		t.Fatalf("expected empty token error, got %v", err)
	}

	// getGithubLatestImage error paths.
	if _, err := getGithubLatestImage(nilCtx, "tok"); err == nil {
		t.Fatal("getGithubLatestImage(nil) should fail")
	}

	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New("tags dial failed")
	})
	if _, err := getGithubLatestImage(ctx, "tok"); err == nil || !strings.Contains(err.Error(), "tags dial failed") {
		t.Fatalf("expected tags transport error, got %v", err)
	}

	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return makeResponse(http.StatusUnauthorized, "nope"), nil
	})
	if _, err := getGithubLatestImage(ctx, "tok"); err == nil || !strings.Contains(err.Error(), "status:") {
		t.Fatalf("expected tags status error, got %v", err)
	}

	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return makeResponse(http.StatusOK, "[bad"), nil
	})
	if _, err := getGithubLatestImage(ctx, "tok"); err == nil {
		t.Fatal("expected JSON decode error for tags")
	}

	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return makeResponse(http.StatusOK, `{"tags":[]}`), nil
	})
	if _, err := getGithubLatestImage(ctx, "tok"); err == nil || !strings.Contains(err.Error(), "cannot get Github tags") {
		t.Fatalf("expected empty tags error, got %v", err)
	}

	// latestGithub failure on tags step after token succeeds.
	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/token" {
			return makeResponse(http.StatusOK, `{"token":"tok-1"}`), nil
		}
		return makeResponse(http.StatusBadGateway, ""), nil
	})
	if _, err := latestGithub(ctx); err == nil || !strings.Contains(err.Error(), "github:") {
		t.Fatalf("expected wrapped github tags error, got %v", err)
	}

	// Full success path verifying request URLs and headers.
	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "ghcr.io" {
			t.Fatalf("unexpected host: %q", r.URL.Host)
		}
		switch r.URL.Path {
		case "/token":
			if got := r.URL.Query().Get("scope"); got != "repository:opennox/opennox:pull" {
				t.Fatalf("unexpected scope: %q", got)
			}
			return makeResponse(http.StatusOK, `{"token":"secret-tok"}`), nil
		case "/v2/opennox/opennox/tags/list":
			if got := r.Header.Get("Authorization"); got != "Bearer secret-tok" {
				t.Fatalf("unexpected Authorization header: %q", got)
			}
			if got := r.Header.Get("Accept"); got != "application/vnd.oci.image.manifest.v1+json" {
				t.Fatalf("unexpected Accept header: %q", got)
			}
			return makeResponse(http.StatusOK, `{"tags":["latest","v1.8.0","v1.9.1","v1.9.0"]}`), nil
		default:
			t.Fatalf("unexpected path: %q", r.URL.Path)
			return nil, nil
		}
	})
	got, err := latestGithub(ctx)
	if err != nil || got != "v1.9.1" {
		t.Fatalf("latestGithub = (%q, %v), want (v1.9.1, nil)", got, err)
	}
}

func TestDifferentialLatestAndIsLatest(t *testing.T) {
	saveVersionState(t)

	// Success + sync.Once caching + IsLatest comparisons.
	resetLatestOnce()
	calls := 0
	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path == "/token" {
			return makeResponse(http.StatusOK, `{"token":"t"}`), nil
		}
		return makeResponse(http.StatusOK, `{"tags":["v1.8.0","v2.0.0"]}`), nil
	})
	if got := Latest(); got != "v2.0.0" {
		t.Fatalf("Latest() = %q, want v2.0.0", got)
	}
	if calls != 2 {
		t.Fatalf("expected 2 HTTP calls, got %d", calls)
	}
	if got := Latest(); got != "v2.0.0" || calls != 2 {
		t.Fatalf("Latest() did not cache result: got=%q calls=%d", got, calls)
	}

	version = "v1.9.0"
	if IsLatest() {
		t.Fatal("v1.9.0 should not be latest when Latest() == v2.0.0")
	}
	version = "v2.0.0"
	if !IsLatest() {
		t.Fatal("v2.0.0 should be latest when Latest() == v2.0.0")
	}
	version = "v2.1.0"
	if !IsLatest() {
		t.Fatal("v2.1.0 should be latest when Latest() == v2.0.0")
	}

	// Fallback path when remote check fails.
	resetLatestOnce()
	version = "v1.9.5"
	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New("offline")
	})
	if got := Latest(); got != "v1.9.5" {
		t.Fatalf("fallback Latest() = %q, want v1.9.5", got)
	}
	if !IsLatest() {
		t.Fatal("IsLatest() should be true on fallback to current version")
	}
}
