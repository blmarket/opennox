package hitsound

import (
	"testing"

	"github.com/opennox/opennox/v1/common/sound"
)

func TestDifferentialBreakable(t *testing.T) {
	expected := map[uint16]sound.ID{
		0x8:    sound.SoundHitWoodBreakable,
		0x10:   sound.SoundHitMetalBreakable,
		0x20:   sound.SoundHitStoneBreakable,
		0x40:   sound.SoundHitEarthBreakable,
		0x400:  sound.SoundHitEarthBreakable,
		0x1000: sound.SoundHitMagicBreakable,
	}

	// Exhaustively check all 65536 uint16 material values.
	for m := 0; m <= 0xffff; m++ {
		mat := uint16(m)
		got, ok := Breakable(mat)
		want, wantOK := expected[mat]
		if ok != wantOK || got != want {
			t.Fatalf("Breakable(0x%x) = (%v, %v), want (%v, %v)", mat, got, ok, want, wantOK)
		}
	}
}

func TestDifferentialImpact(t *testing.T) {
	// Verify every valid (classA, classB) combination against the exact sound ID matrix.
	classAGroups := [][]uint16{
		{32},
		{64, 1024},
		{8},
		{16},
		{1, 2, 4},
		{0x2000},
	}
	classBGroups := [][]uint16{
		{32},
		{8},
		{16},
		{1, 2, 4},
		{0x2000},
	}
	wantMatrix := [6][5]sound.ID{
		{848, 853, 858, 863, 868},
		{849, 854, 859, 864, 869},
		{850, 855, 860, 865, 870},
		{851, 856, 861, 866, 871},
		{852, 857, 862, 867, 872},
		{868, 870, 871, 872, 871},
	}

	for ia, groupA := range classAGroups {
		for _, a := range groupA {
			for ib, groupB := range classBGroups {
				for _, b := range groupB {
					got, ok := Impact(a, b)
					if !ok || got != wantMatrix[ia][ib] {
						t.Errorf("Impact(0x%x, 0x%x) = (%d, %v), want (%d, true)", a, b, got, ok, wantMatrix[ia][ib])
					}
				}
			}
		}
	}

	// Verify order sensitivity and asymmetry: 64 and 1024 are valid as A but invalid as B.
	if got, ok := Impact(8, 32); !ok || got != 850 {
		t.Fatalf("Impact(8, 32) = (%d, %v), want (850, true)", got, ok)
	}
	if got, ok := Impact(32, 8); !ok || got != 853 {
		t.Fatalf("Impact(32, 8) = (%d, %v), want (853, true)", got, ok)
	}
	for _, earth := range []uint16{64, 1024} {
		if got, ok := Impact(earth, 32); !ok || got != 849 {
			t.Fatalf("Impact(%d, 32) = (%d, %v), want (849, true)", earth, got, ok)
		}
		if got, ok := Impact(32, earth); ok || got != 0 {
			t.Fatalf("Impact(32, %d) = (%d, %v), want (0, false)", earth, got, ok)
		}
	}

	// Invalid A materials fail even when B is valid.
	invalidA := []uint16{0, 3, 5, 7, 9, 12, 31, 33, 63, 65, 128, 256, 512, 0x1000, 0x4000, 0xffff}
	for _, a := range invalidA {
		if got, ok := Impact(a, 32); ok || got != 0 {
			t.Errorf("Impact(0x%x, 32) = (%d, %v), want (0, false)", a, got, ok)
		}
	}

	// Invalid B materials fail even when A is valid.
	invalidB := []uint16{0, 3, 5, 64, 128, 1024, 0x1000, 0x4000, 0xffff}
	for _, b := range invalidB {
		if got, ok := Impact(32, b); ok || got != 0 {
			t.Errorf("Impact(32, 0x%x) = (%d, %v), want (0, false)", b, got, ok)
		}
	}
}
