package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func installFakeCxgo(t *testing.T, script string) {
	t.Helper()
	binDir := t.TempDir()
	cxgoPath := filepath.Join(binDir, "cxgo")
	if err := os.WriteFile(cxgoPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake cxgo: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func setupSampleRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	writeTestFile(t, filepath.Join(root, "gonox", "csrc.go"), `package gonox
var cGlobal = cUsedByVar
var cUnusedVar = 1
func cUsedByVar() {}
func cCalled() {
	nox_malloc()
	cCallee()
	ExportedLegacy()
}
func cCallee() {}
func cUnused() {}
func nox_malloc() {}
`)
	// Non-.go file and nested subdir inside gonox to test scanDir filtering.
	writeTestFile(t, filepath.Join(root, "gonox", "notes.txt"), "ignored")
	writeTestFile(t, filepath.Join(root, "gonox", "subdir", "ignored.go"), "package ignored\n")

	writeTestFile(t, filepath.Join(root, "gonoxh", "chead.go"), `package gonoxh
func cCalled() {
	_ = 1
}
func cHeaderOnly()
`)

	writeTestFile(t, filepath.Join(root, "src", "legacy", "leg.go"), `package legacy

//export ExportedLegacy
func ExportedLegacy() {
	C.cCalled()
	C.nox_malloc()
	legacy.ExportedLegacy()
	getObj().Method()
}

//export UnusedExport
func UnusedExport() {}

// regular doc comment, not a cgo export
func internalLegacy() {
	legacy.ExportedLegacy()
	legacy.internalLegacy()
}
`)

	writeTestFile(t, filepath.Join(root, "src", "main.go"), `package main

type Client struct{}
type Server struct{}
type Pair[A, B any] struct{}

func (c *Client) Tick() {
	legacy.ExportedLegacy()
	C.cCalled()
	C.nox_malloc()
	getObj().Method()
}

func (s Server) Run() {
	legacy.internalLegacy()
}

func (p Pair[A, B]) Swap() {}

func topFunc() {
	legacy.ExportedLegacy()
}
`)
	return root
}

func readCSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("read csv %s: %v", path, err)
	}
	return recs
}

func TestDifferentialRunEndToEnd(t *testing.T) {
	origLogOut := log.Writer()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(origLogOut) })

	origNoTrans := *fNoTranslate
	t.Cleanup(func() { *fNoTranslate = origNoTrans })

	installFakeCxgo(t, "#!/bin/sh\nmkdir -p gonox gonoxh\nexit 0\n")

	root := setupSampleRepo(t)
	*fNoTranslate = true
	if err := run(root); err != nil {
		t.Fatalf("run(noconv=true) failed: %v", err)
	}

	nodes := readCSV(t, filepath.Join(root, "callgraph_nodes.csv"))
	edges := readCSV(t, filepath.Join(root, "callgraph_edges.csv"))

	if len(nodes) < 2 || nodes[0][0] != "ID" || nodes[0][3] != "Type" {
		t.Fatalf("unexpected nodes header: %v", nodes)
	}
	nodeTypes := make(map[string]string)
	for _, row := range nodes[1:] {
		if _, dup := nodeTypes[row[0]]; dup {
			t.Fatalf("duplicate node %q", row[0])
		}
		nodeTypes[row[0]] = row[3]
	}
	wantNodes := map[string]string{
		"C.cCalled":             "cgo",
		"C.cHeaderOnly":         "cgo",
		"legacy.ExportedLegacy": "legacy",
		"legacy.internalLegacy": "legacy",
		"main.Client.Tick":      "client",
		"main.Server.Run":       "server",
		"main.Pair.Swap":        "main",
		"main.topFunc":          "main",
	}
	for id, wantTyp := range wantNodes {
		if got := nodeTypes[id]; got != wantTyp {
			t.Errorf("node %q type = %q, want %q", id, got, wantTyp)
		}
	}

	edgeSet := make(map[string]bool)
	for _, row := range edges[1:] {
		edgeSet[row[0]+"->"+row[1]] = true
	}
	wantEdges := []string{
		"C.ExportedLegacy->legacy.ExportedLegacy",
		"C.cCalled->C.cCallee",
		"C.cCalled->C.ExportedLegacy",
		"legacy.ExportedLegacy->C.cCalled",
		"legacy.ExportedLegacy->legacy.ExportedLegacy",
		"main.Client.Tick->C.cCalled",
		"main.Client.Tick->legacy.ExportedLegacy",
		"main.topFunc->legacy.ExportedLegacy",
	}
	for _, e := range wantEdges {
		if !edgeSet[e] {
			t.Errorf("missing expected edge %q", e)
		}
	}
	if edgeSet["C.cCalled->C.nox_malloc"] {
		t.Error("ignored C function nox_malloc should not produce an edge")
	}

	// Also exercise the cxgo translation branch (*fNoTranslate = false).
	root2 := t.TempDir()
	writeTestFile(t, filepath.Join(root2, "src", "legacy", "l.go"), "package legacy\nfunc F() {}\n")
	writeTestFile(t, filepath.Join(root2, "src", "m.go"), "package main\nfunc M() {}\n")
	*fNoTranslate = false
	if err := run(root2); err != nil {
		t.Fatalf("run(noconv=false) failed: %v", err)
	}
}

func TestDifferentialMainAndHelpers(t *testing.T) {
	origLogOut := log.Writer()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(origLogOut) })

	origDir := *fDir
	origNoTrans := *fNoTranslate
	origExit := osExit
	origStderr := os.Stderr
	t.Cleanup(func() {
		*fDir = origDir
		*fNoTranslate = origNoTrans
		osExit = origExit
		os.Stderr = origStderr
	})

	// nodeType covers all branches including default "other".
	if got := nodeType("unknown.Symbol"); got != "other" {
		t.Fatalf("nodeType(other) = %q", got)
	}
	if isCgoExport(nil) {
		t.Fatal("isCgoExport(nil) should be false")
	}

	// execIn success and error paths.
	if err := execIn(t.TempDir(), "sh", "-c", "exit 0"); err != nil {
		t.Fatalf("execIn success failed: %v", err)
	}
	if err := execIn(t.TempDir(), "sh", "-c", "exit 1"); err == nil {
		t.Fatal("execIn expected error on exit 1")
	}

	// main() success path.
	installFakeCxgo(t, "#!/bin/sh\nexit 0\n")
	root := setupSampleRepo(t)
	*fDir = root
	*fNoTranslate = true
	exitCode := 0
	osExit = func(code int) { exitCode = code }
	main()
	if exitCode != 0 {
		t.Fatalf("main() success exited with %d", exitCode)
	}

	// main() error path (missing ./src).
	*fDir = t.TempDir()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stderr = w
	main()
	w.Close()
	os.Stderr = origStderr
	var errBuf bytes.Buffer
	_, _ = io.Copy(&errBuf, r)
	r.Close()
	if exitCode != 1 {
		t.Fatalf("main() error exited with %d, want 1", exitCode)
	}
	if !strings.Contains(errBuf.String(), "missing ./src") {
		t.Fatalf("unexpected stderr: %q", errBuf.String())
	}
}

func TestDifferentialRunErrorPaths(t *testing.T) {
	origLogOut := log.Writer()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(origLogOut) })

	origNoTrans := *fNoTranslate
	origAbs := filepathAbs
	origOpen := openFile
	t.Cleanup(func() {
		*fNoTranslate = origNoTrans
		filepathAbs = origAbs
		openFile = origOpen
	})
	*fNoTranslate = true

	// 1. Missing ./src.
	if err := run(t.TempDir()); err == nil || !strings.Contains(err.Error(), "missing ./src") {
		t.Fatalf("expected missing ./src error, got %v", err)
	}

	// 2. Missing cxgo in PATH.
	rootNoCxgo := t.TempDir()
	_ = os.MkdirAll(filepath.Join(rootNoCxgo, "src"), 0o755)
	t.Run("missing_cxgo", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		if err := run(rootNoCxgo); err == nil || !strings.Contains(err.Error(), "cxgo is not installed") {
			t.Fatalf("expected cxgo error, got %v", err)
		}
	})

	installFakeCxgo(t, "#!/bin/sh\nexit 0\n")

	// 3. filepathAbs error.
	filepathAbs = func(string) (string, error) { return "", errors.New("abs boom") }
	if err := run(rootNoCxgo); err == nil || !strings.Contains(err.Error(), "abs boom") {
		t.Fatalf("expected abs error, got %v", err)
	}
	filepathAbs = origAbs

	// 4. Cannot create callgraph_nodes.csv (is a directory).
	rootNodesErr := setupSampleRepo(t)
	_ = os.MkdirAll(filepath.Join(rootNodesErr, "callgraph_nodes.csv"), 0o755)
	if err := run(rootNodesErr); err == nil {
		t.Fatal("expected error creating callgraph_nodes.csv")
	}

	// 5. Cannot create callgraph_edges.csv (is a directory).
	rootEdgesErr := setupSampleRepo(t)
	_ = os.MkdirAll(filepath.Join(rootEdgesErr, "callgraph_edges.csv"), 0o755)
	if err := run(rootEdgesErr); err == nil {
		t.Fatal("expected error creating callgraph_edges.csv")
	}

	// 6. Missing gonox (pass 1 cdir error).
	rootNoCdir := setupSampleRepo(t)
	_ = os.RemoveAll(filepath.Join(rootNoCdir, "gonox"))
	if err := run(rootNoCdir); err == nil {
		t.Fatal("expected error for missing gonox")
	}

	// 7. Missing gonoxh (pass 1 hdir error).
	rootNoHdir := setupSampleRepo(t)
	_ = os.RemoveAll(filepath.Join(rootNoHdir, "gonoxh"))
	if err := run(rootNoHdir); err == nil {
		t.Fatal("expected error for missing gonoxh")
	}

	// 8. Missing src/legacy (pass 1 legacydir error).
	rootNoLegacy := setupSampleRepo(t)
	_ = os.RemoveAll(filepath.Join(rootNoLegacy, "src", "legacy"))
	if err := run(rootNoLegacy); err == nil {
		t.Fatal("expected error for missing src/legacy")
	}

	// 9. Parse error in src (pass 1 godir error + parser.ParseFile error).
	rootBadGo := setupSampleRepo(t)
	writeTestFile(t, filepath.Join(rootBadGo, "src", "broken.go"), "package main\nfunc broken( {\n")
	if err := run(rootBadGo); err == nil {
		t.Fatal("expected parse error for broken.go")
	}

	// 10. Pass 2 cdir openFile error (5th openFile call: pass1 has 4 files: csrc, chead, leg, main).
	rootPass2 := setupSampleRepo(t)
	calls := 0
	openFile = func(name string) (*os.File, error) {
		calls++
		if calls == 5 {
			return nil, errors.New("pass2 cdir open boom")
		}
		return origOpen(name)
	}
	if err := run(rootPass2); err == nil || !strings.Contains(err.Error(), "pass2 cdir open boom") {
		t.Fatalf("expected pass2 cdir error, got %v", err)
	}

	// 11. Pass 2 godir openFile error (7th openFile call: csrc, chead, leg, main, csrc, leg, main).
	calls = 0
	openFile = func(name string) (*os.File, error) {
		calls++
		if calls == 7 {
			return nil, errors.New("pass2 godir open boom")
		}
		return origOpen(name)
	}
	if err := run(rootPass2); err == nil || !strings.Contains(err.Error(), "pass2 godir open boom") {
		t.Fatalf("expected pass2 godir error, got %v", err)
	}
	openFile = origOpen
}
