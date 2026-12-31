package difftest

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

var (
	originalCommand  = exec.Command
	openOriginalFile = func(name string) (io.WriteCloser, error) {
		return os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	}
)

// Original compares one output line per input with the initial C implementation.
// By default the reference comes from a committed recording. The live mode
// also checks the recording against the C binary, without writing to it.
func Original(t *testing.T, driver, recording string, cases map[string]string) {
	t.Helper()
	if len(cases) == 0 {
		t.Fatal("no original cases")
	}
	inputs := make([]string, 0, len(cases))
	for input := range cases {
		inputs = append(inputs, input)
	}
	slices.Sort(inputs)
	mode := os.Getenv("NOX_DIFF_ORIGINAL")
	var live []string
	switch mode {
	case "":
	case "live", "record":
		cmd := originalCommand("python3", "../../scripts/oldest.py", "--run", driver)
		cmd.Stdin = strings.NewReader(strings.Join(inputs, "\n") + "\n")
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("original C driver: %v", err)
		}
		live = strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
		if len(live) != len(inputs) {
			t.Fatalf("original returned %d results for %d inputs", len(live), len(inputs))
		}
	default:
		t.Fatalf("unknown NOX_DIFF_ORIGINAL mode %q", mode)
	}
	if mode == "record" {
		var data strings.Builder
		for i, input := range inputs {
			fmt.Fprintf(&data, "%s = %s\n", input, live[i])
		}
		f, err := openOriginalFile(recording)
		if err != nil {
			t.Fatal(err)
		}
		_, err = io.WriteString(f, data.String())
		if closeErr := f.Close(); err != nil || closeErr != nil {
			t.Fatalf("writing reference: %v, close: %v", err, closeErr)
		}
	}
	data, err := os.ReadFile(recording)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != len(inputs) {
		t.Fatalf("%d recorded cases, %d current inputs", len(lines), len(inputs))
	}
	for i, input := range inputs {
		key, want, ok := strings.Cut(lines[i], " = ")
		if !ok || key != input {
			t.Fatalf("%s:%d: expected input %q, found %q", recording, i+1, input, key)
		}
		if live != nil && live[i] != want {
			t.Errorf("%s: recording %s differs from original C %s", input, want, live[i])
			want = live[i]
		}
		if got := cases[input]; got != want {
			t.Errorf("%s: original C %s, current Go %s", input, want, got)
		}
	}
	t.Logf("compared %d original cases", len(inputs))
}
