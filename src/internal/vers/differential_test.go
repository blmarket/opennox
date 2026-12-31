package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func captureOutput(t *testing.T, fn func()) (stdout, stderr string) {
	t.Helper()
	origOut, origErr := os.Stdout, os.Stderr
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		rOut.Close()
		wOut.Close()
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = wOut, wErr
	defer func() {
		os.Stdout, os.Stderr = origOut, origErr
		rOut.Close()
		rErr.Close()
	}()

	fn()

	wOut.Close()
	wErr.Close()
	outBytes, err := io.ReadAll(rOut)
	if err != nil {
		t.Fatal(err)
	}
	errBytes, err := io.ReadAll(rErr)
	if err != nil {
		t.Fatal(err)
	}
	return string(outBytes), string(errBytes)
}

func saveFlags(t *testing.T) {
	t.Helper()
	origArgs := os.Args
	origNoNL := *fNoNewLine
	origOut := *fOut
	origExit := osExit
	t.Cleanup(func() {
		os.Args = origArgs
		*fNoNewLine = origNoNL
		*fOut = origOut
		osExit = origExit
	})
}

func TestDifferentialRunCommands(t *testing.T) {
	saveFlags(t)
	t.Setenv("GIT_SHA", "abc1234")
	t.Setenv("GIT_TAG", "v1.9.0")

	if err := run(nil); err == nil || !strings.Contains(err.Error(), "at least one argument") {
		t.Fatalf("run(nil) = %v, want argument error", err)
	}
	if err := run([]string{"unknown"}); err == nil || !strings.Contains(err.Error(), "unsupported command") {
		t.Fatalf("run(unknown) = %v, want unsupported command error", err)
	}

	cases := []struct {
		name     string
		tag      string
		args     []string
		noNL     bool
		outFlag  string
		wantOut  string
		wantFile string
	}{
		{name: "commit_nl", tag: "v1.9.0", args: []string{"commit"}, noNL: false, outFlag: "", wantOut: "abc1234\n"},
		{name: "sha_nonl", tag: "v1.9.0", args: []string{"sha"}, noNL: true, outFlag: "-", wantOut: "abc1234"},
		{name: "version", tag: "v1.9.0", args: []string{"version"}, noNL: false, outFlag: "", wantOut: "v1.9.0\n"},
		{name: "vers", tag: "v1.9.0", args: []string{"vers"}, noNL: true, outFlag: "", wantOut: "v1.9.0"},
		{name: "full_tagged", tag: "v1.9.0", args: []string{"full"}, noNL: false, outFlag: "", wantOut: "v1.9.0\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GIT_TAG", tc.tag)
			*fNoNewLine = tc.noNL
			*fOut = tc.outFlag
			var runErr error
			gotOut, gotErr := captureOutput(t, func() {
				runErr = run(tc.args)
			})
			if runErr != nil {
				t.Fatalf("run(%v) unexpected error: %v", tc.args, runErr)
			}
			if gotErr != "" {
				t.Fatalf("unexpected stderr: %q", gotErr)
			}
			if gotOut != tc.wantOut {
				t.Fatalf("stdout = %q, want %q", gotOut, tc.wantOut)
			}
		})
	}

	t.Run("write_file", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "version.txt")
		*fOut = outPath
		*fNoNewLine = false
		if err := run([]string{"full"}); err != nil {
			t.Fatalf("run(full) to file: %v", err)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "v1.9.0" {
			t.Fatalf("file content = %q, want %q", string(data), "v1.9.0")
		}
	})
}

func TestDifferentialMain(t *testing.T) {
	saveFlags(t)
	t.Setenv("GIT_SHA", "cafebabe")
	t.Setenv("GIT_TAG", "v2.0.0")

	t.Run("success", func(t *testing.T) {
		exitCalled := false
		osExit = func(code int) { exitCalled = true }
		*fNoNewLine = false
		*fOut = ""
		os.Args = []string{"vers", "-n", "commit"}
		gotOut, gotErr := captureOutput(t, func() {
			main()
		})
		if exitCalled {
			t.Fatal("unexpected osExit call on valid command")
		}
		if gotErr != "" {
			t.Fatalf("unexpected stderr: %q", gotErr)
		}
		if gotOut != "cafebabe" {
			t.Fatalf("stdout = %q, want %q", gotOut, "cafebabe")
		}
	})

	t.Run("error_exits_1", func(t *testing.T) {
		exitCode := 0
		osExit = func(code int) { exitCode = code }
		*fNoNewLine = false
		*fOut = ""
		os.Args = []string{"vers", "badcmd"}
		gotOut, gotErr := captureOutput(t, func() {
			main()
		})
		if exitCode != 1 {
			t.Fatalf("exitCode = %d, want 1", exitCode)
		}
		if gotOut != "" {
			t.Fatalf("unexpected stdout: %q", gotOut)
		}
		if !strings.Contains(gotErr, "unsupported command") {
			t.Fatalf("stderr = %q, want unsupported command", gotErr)
		}
	})
}
