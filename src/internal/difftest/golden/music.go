//go:build linux && 386

package golden

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

//go:embed testdata/music.S
var musicDriver []byte

type MusicOp uint32

const (
	MusicOpInit MusicOp = iota
	MusicOpSetNext
	MusicOpUpdate
	MusicOpTick
	MusicOpPause
	MusicOpUnpause
	MusicOpOverrideStart
	MusicOpOverrideEnd
	MusicOpSetEnabled
	MusicOpAdvanceTicks
	MusicOpStreamEOF
	MusicOpStreamPos
	MusicOpOpenFail
	MusicOpStop
)

// MusicStep is one fixed-width command executed by both Game.exe and Go.
type MusicStep struct {
	Op   MusicOp
	Arg0 uint32
	Arg1 uint32
	Arg2 uint32
	Arg3 uint32
}

// MusicSnapshot captures the music module state and AIL stream calls after each step.
type MusicSnapshot struct {
	State        uint32
	BlockIdx     uint32
	PauseCount   uint32
	Override     uint32
	Enabled      uint32
	CurIdx       uint32
	CurVol       uint32
	CurPos       uint32
	GetIdx       uint32
	GetVol       uint32
	GetPos       uint32
	Block0Idx    uint32
	Block0Vol    uint32
	Block0Pos    uint32
	Block0Loaded uint32
	Block1Idx    uint32
	Block1Vol    uint32
	Block1Pos    uint32
	Block1Loaded uint32
	StreamActive uint32
	StreamStatus uint32
	OpenCount    uint32
	CloseCount   uint32
	StartCount   uint32
	PauseCountSt uint32
	UnpauseCntSt uint32
	LastSetPos   uint32
	LastVolume   uint32
	LastPath     [32]byte
}

// Music executes Game.exe's original music routines (0x43D2D0..0x43DDB6) on steps
// and returns one MusicSnapshot per step.
func Music(t *testing.T, steps []MusicStep) []MusicSnapshot {
	t.Helper()
	RequireData(t)
	exe, err := image()
	if err != nil {
		t.Fatal(err)
	}
	var stepBuf bytes.Buffer
	if err := binary.Write(&stepBuf, binary.LittleEndian, steps); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range map[string][]byte{
		"game.bin":  exe,
		"steps.bin": stepBuf.Bytes(),
		"driver.S":  musicDriver,
	} {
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
	run("as", "--32", "-o", "driver.o", "driver.S")
	run("ld", "-m", "elf_i386",
		"--section-start=.original=0x400000",
		"--section-start=.gamedata=0x581000",
		"--section-start=.globals=0x5d5000",
		"-o", "reference", "driver.o")
	raw := run(filepath.Join(dir, "reference"))
	snaps := make([]MusicSnapshot, len(steps))
	wantBytes := binary.Size(MusicSnapshot{}) * len(steps)
	if len(raw) != wantBytes {
		t.Fatalf("music reference output size %d, want %d", len(raw), wantBytes)
	}
	if err := binary.Read(bytes.NewReader(raw), binary.LittleEndian, snaps); err != nil {
		t.Fatal(err)
	}
	return snaps
}
