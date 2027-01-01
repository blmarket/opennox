package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func saveBuildGlobals(t *testing.T) {
	t.Helper()
	origOut := *fOut
	origSrc := *fSrc
	origOS := *fOS
	origSafe := *fSafe
	origGo := *fGo
	origVerbose := *fVerbose
	origDefTargets := append([]string(nil), defTargets...)
	origExit := exitFunc
	origArgs := append([]string(nil), os.Args...)
	t.Cleanup(func() {
		*fOut = origOut
		*fSrc = origSrc
		*fOS = origOS
		*fSafe = origSafe
		*fGo = origGo
		*fVerbose = origVerbose
		defTargets = origDefTargets
		exitFunc = origExit
		os.Args = origArgs
	})
}

func makeFakeGo(t *testing.T) (scriptPath string, logPath string) {
	t.Helper()
	dir := t.TempDir()
	logPath = filepath.Join(dir, "invocations.log")
	scriptPath = filepath.Join(dir, "fake-go.sh")
	script := "#!/bin/sh\n" +
		"printf 'GOOS=%s|GOARCH=%s|CGO=%s|CC=%s|CC_FOR=%s|CXX_FOR=%s|GOTMPDIR=%s|ARGS=%s\\n' " +
		"\"$GOOS\" \"$GOARCH\" \"$CGO_ENABLED\" \"$CC\" \"$CC_FOR_TARGET\" \"$CXX_FOR_TARGET\" \"$GOTMPDIR\" \"$*\" >> " +
		"'" + logPath + "'\n" +
		"exit \"${FAKE_GO_EXIT:-0}\"\n"
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	return scriptPath, logPath
}

func readLogLines(t *testing.T, logPath string) []string {
	t.Helper()
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

func TestDifferentialBuildLinuxAndAliases(t *testing.T) {
	saveBuildGlobals(t)
	fakeGo, logPath := makeFakeGo(t)
	outDir := t.TempDir()

	*fOut = outDir
	*fSrc = ""
	*fOS = runtime.GOOS
	*fSafe = false
	*fGo = fakeGo
	*fVerbose = false

	// Default linux targets: opennox, opennox-hd, opennox-server.
	if err := build(nil); err != nil {
		t.Fatalf("build(nil) failed: %v", err)
	}
	lines := readLogLines(t, logPath)
	if len(lines) != 3 {
		t.Fatalf("expected 3 invocations, got %d: %v", len(lines), lines)
	}
	if !strings.Contains(lines[0], "CGO=1|") || !strings.Contains(lines[0], "-o "+filepath.Join(outDir, BinOpenNox)+" ./cmd/opennox") {
		t.Fatalf("unexpected opennox line: %s", lines[0])
	}
	if !strings.Contains(lines[1], "CGO=1|") || !strings.Contains(lines[1], "-tags highres") {
		t.Fatalf("unexpected opennox-hd line: %s", lines[1])
	}
	if !strings.Contains(lines[2], "CGO=0|") || !strings.Contains(lines[2], "-tags server") {
		t.Fatalf("unexpected opennox-server line: %s", lines[2])
	}

	// Explicit target aliases including debug targets.
	aliases := []string{BinReplay, "server", "client", "client-hd", "hd", "client-debug", "client-hd-debug", BinOpenNoxDebug, BinOpenNoxHDDebug}
	if err := build(aliases); err != nil {
		t.Fatalf("build(aliases) failed: %v", err)
	}
	lines = readLogLines(t, logPath)
	if len(lines) != 3+len(aliases) {
		t.Fatalf("expected %d total invocations, got %d", 3+len(aliases), len(lines))
	}

	// Unsupported target returns error.
	if err := build([]string{"bogus-target"}); err == nil || !strings.Contains(err.Error(), "unsupported target") {
		t.Fatalf("expected unsupported target error, got %v", err)
	}
}

func TestDifferentialBuildWindowsCrossAndOptions(t *testing.T) {
	saveBuildGlobals(t)
	fakeGo, logPath := makeFakeGo(t)
	outDir := t.TempDir()
	absSrc := filepath.Join(t.TempDir(), "srcroot")
	tmpBase := t.TempDir()
	t.Setenv("TMPDIR", tmpBase)
	t.Setenv("CC", "")
	t.Setenv("CC_FOR_TARGET", "")
	t.Setenv("CXX_FOR_TARGET", "")

	*fOut = outDir
	*fSrc = absSrc
	*fOS = "windows"
	*fSafe = true
	*fGo = fakeGo
	*fVerbose = true

	// Windows default build appends debug targets (total 5) and applies cross-compile, GUI, safe, verbose flags.
	if err := build(nil); err != nil {
		t.Fatalf("windows build(nil) failed: %v", err)
	}
	lines := readLogLines(t, logPath)
	if len(lines) != 5 {
		t.Fatalf("expected 5 windows invocations, got %d: %v", len(lines), lines)
	}
	wantWork := filepath.Join(tmpBase, "go-opennox-build")
	// opennox: GUI + CGO + safe + verbose + .exe + absolute src
	if !strings.Contains(lines[0], "GOOS=windows|GOARCH=386|CGO=1|CC=i686-w64-mingw32-gcc|CC_FOR=i686-w64-mingw32-gcc|CXX_FOR=i686-w64-mingw32-g++|GOTMPDIR="+wantWork+"|") {
		t.Fatalf("unexpected windows env: %s", lines[0])
	}
	if !strings.Contains(lines[0], "-H windowsgui") || !strings.Contains(lines[0], "-tags safe,guiapp") ||
		!strings.Contains(lines[0], "-work -x") || !strings.Contains(lines[0], "-o "+filepath.Join(outDir, "opennox.exe")+" "+filepath.Join(absSrc, "cmd", "opennox")) {
		t.Fatalf("unexpected windows opennox args: %s", lines[0])
	}
	// opennox-server: CGO=0 (no mingw env), no windowsgui
	if !strings.Contains(lines[2], "CGO=0|CC=|") || strings.Contains(lines[2], "windowsgui") {
		t.Fatalf("unexpected windows server line: %s", lines[2])
	}

	// goBuild with nil opts and pre-suffixed .exe name.
	*fSafe = false
	*fVerbose = false
	if err := goBuild("opennox", "custom.exe", nil); err != nil {
		t.Fatalf("goBuild(nil opts) failed: %v", err)
	}
	lines = readLogLines(t, logPath)
	last := lines[len(lines)-1]
	if !strings.Contains(last, "CGO=0|") || !strings.Contains(last, "-o "+filepath.Join(outDir, "custom.exe")+" ") || strings.Contains(last, ".exe.exe") {
		t.Fatalf("unexpected nil-opts line: %s", last)
	}
}

func TestDifferentialGoBuildErrorPaths(t *testing.T) {
	saveBuildGlobals(t)
	fakeGo, _ := makeFakeGo(t)
	*fOut = t.TempDir()
	*fSrc = ""
	*fOS = runtime.GOOS
	*fSafe = false
	*fGo = fakeGo

	// 1. Verbose os.RemoveAll error: TMPDIR is a regular file so filepath.Join(file, "go-opennox-build") yields ENOTDIR.
	*fVerbose = true
	notADir := filepath.Join(t.TempDir(), "file-as-tmpdir")
	if err := os.WriteFile(notADir, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", notADir)
	if err := goBuild("opennox", "opennox", &buildOpts{}); err == nil {
		t.Fatal("expected os.RemoveAll error when TMPDIR is a regular file")
	}

	// 2. Verbose os.MkdirAll error: TMPDIR is a read-only directory without go-opennox-build.
	roDir := filepath.Join(t.TempDir(), "ro-tmpdir")
	if err := os.MkdirAll(roDir, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(roDir, 0755) })
	t.Setenv("TMPDIR", roDir)
	if err := goBuild("opennox", "opennox", &buildOpts{}); err == nil {
		t.Fatal("expected os.MkdirAll error when TMPDIR is read-only")
	}

	// 3. os.Getwd error: working directory removed and PWD cleared.
	*fVerbose = false
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	deadDir := filepath.Join(t.TempDir(), "vanish")
	if err := os.MkdirAll(deadDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(deadDir); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PWD", "")
	if err := os.RemoveAll(deadDir); err != nil {
		t.Fatal(err)
	}
	if err := goBuild("opennox", "opennox", nil); err == nil {
		t.Fatal("expected os.Getwd error in removed directory")
	}
	if err := os.Chdir(origWD); err != nil {
		t.Fatal(err)
	}
}

func TestDifferentialDoAndMain(t *testing.T) {
	saveBuildGlobals(t)
	fakeGo, logPath := makeFakeGo(t)

	// Direct do() success and error paths.
	if err := do(fakeGo, "version"); err != nil {
		t.Fatalf("do() failed: %v", err)
	}
	lines := readLogLines(t, logPath)
	if len(lines) != 1 || !strings.HasSuffix(lines[0], "|ARGS=version") {
		t.Fatalf("unexpected do() log: %v", lines)
	}
	t.Setenv("FAKE_GO_EXIT", "1")
	if err := do(fakeGo, "fail"); err == nil {
		t.Fatal("expected do() to return error on non-zero exit")
	}
	t.Setenv("FAKE_GO_EXIT", "0")

	// main() success path.
	exitCalled := false
	exitCode := 0
	exitFunc = func(code int) {
		exitCalled = true
		exitCode = code
	}
	os.Args = []string{"noxbuild", "-o", t.TempDir(), "-s", "", "-os", runtime.GOOS, "-go", fakeGo, "-safe=false", "-v=false", "server"}
	main()
	if exitCalled {
		t.Fatalf("main() unexpectedly called exitFunc(%d) on success", exitCode)
	}

	// main() error path calls exitFunc(1).
	os.Args = []string{"noxbuild", "-go", fakeGo, "nonexistent-target"}
	main()
	if !exitCalled || exitCode != 1 {
		t.Fatalf("main() error path: exitCalled=%v exitCode=%d, want true, 1", exitCalled, exitCode)
	}
}
