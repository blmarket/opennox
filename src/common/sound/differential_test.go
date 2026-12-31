package sound

import (
	"strconv"
	"testing"
)

func TestDifferentialSoundIDs(t *testing.T) {
	if len(soundNames) == 0 {
		t.Fatalf("soundNames is empty")
	}

	// SoundNone special case.
	if got := SoundNone.String(); got != "NULL" {
		t.Fatalf("SoundNone.String() = %q, want %q", got, "NULL")
	}
	if got := SoundNone.GoString(); got != "sound.SoundNone" {
		t.Fatalf("SoundNone.GoString() = %q, want %q", got, "sound.SoundNone")
	}
	if got := ByName("NULL"); got != SoundNone {
		t.Fatalf("ByName(\"NULL\") = %d, want SoundNone", got)
	}

	// Every valid sound ID round-trips through String(), GoString(), and ByName().
	for i, name := range soundNames {
		id := ID(i)
		if got := id.String(); got != name {
			t.Fatalf("ID(%d).String() = %q, want %q", i, got, name)
		}
		if got := ByName(name); got != id {
			t.Fatalf("ByName(%q) = %d, want %d", name, got, id)
		}
		if i > 0 {
			wantGo := "sound.Sound" + name
			if got := id.GoString(); got != wantGo {
				t.Fatalf("ID(%d).GoString() = %q, want %q", i, got, wantGo)
			}
		}
	}

	// Unknown name maps to SoundNone (0).
	if got := ByName("NoSuchSoundName"); got != SoundNone {
		t.Fatalf("ByName(unknown) = %d, want SoundNone", got)
	}

	// Out-of-bounds IDs (negative and >= len(soundNames)) format cleanly without panicking.
	oob := []struct {
		id   ID
		want string
	}{
		{ID(-1), "sound.ID(-1)"},
		{ID(-42), "sound.ID(-42)"},
		{ID(len(soundNames)), "sound.ID(" + strconv.Itoa(len(soundNames)) + ")"},
		{ID(99999), "sound.ID(99999)"},
	}
	for _, tc := range oob {
		if got := tc.id.String(); got != tc.want {
			t.Errorf("ID(%d).String() = %q, want %q", tc.id, got, tc.want)
		}
		if got := tc.id.GoString(); got != tc.want {
			t.Errorf("ID(%d).GoString() = %q, want %q", tc.id, got, tc.want)
		}
	}
}
