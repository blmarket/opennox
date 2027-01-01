//go:build linux && 386

package golden

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

//go:embed testdata/replay.S
var replayDriver []byte

// Replay runs the original playback and packet routines on a trusted test
// recording. The driver only supports map init, mouse, keepalive and exit.
func Replay(t *testing.T, recording []byte, last uint32) []byte {
	t.Helper()
	RequireData(t)
	exe, err := image()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range map[string][]byte{"game.bin": exe, "input.rep": recording, "driver.S": replayDriver} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(name string, args ...string) []byte {
		status, out := execute(t, dir, nil, name, args...)
		if status.Kind != "return" {
			t.Fatalf("%s %v: %q", name, status, out)
		}
		return out
	}
	run("as", "--32", "--defsym", fmt.Sprintf("last=%d", last), "-o", "driver.o", "driver.S")
	run("ld", "-m", "elf_i386", "--section-start=.original=0x400000", "--section-start=.globals=0x5b7000", "-o", "reference", "driver.o")
	return run(filepath.Join(dir, "reference"))
}
