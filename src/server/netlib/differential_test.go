package netlib

import "testing"

func TestDifferentialRecvFlagsHas(t *testing.T) {
	// Verify documented bit values and pairwise disjointness.
	if RecvCanRead != 0x1 || RecvNoHooks != 0x2 || RecvJustOne != 0x4 {
		t.Fatalf("unexpected flag bit values: CanRead=0x%x NoHooks=0x%x JustOne=0x%x", RecvCanRead, RecvNoHooks, RecvJustOne)
	}
	if RecvCanRead&RecvNoHooks != 0 || RecvCanRead&RecvJustOne != 0 || RecvNoHooks&RecvJustOne != 0 {
		t.Fatalf("RecvFlags constants must be pairwise disjoint")
	}

	all := RecvCanRead | RecvNoHooks | RecvJustOne
	cases := []struct {
		name  string
		flags RecvFlags
		mask  RecvFlags
		want  bool
	}{
		{"zero_has_zero", 0, 0, false},
		{"zero_has_canread", 0, RecvCanRead, false},
		{"zero_has_nohooks", 0, RecvNoHooks, false},
		{"zero_has_justone", 0, RecvJustOne, false},
		{"zero_has_all", 0, all, false},
		{"canread_has_canread", RecvCanRead, RecvCanRead, true},
		{"canread_has_nohooks", RecvCanRead, RecvNoHooks, false},
		{"canread_has_zero", RecvCanRead, 0, false},
		{"nohooks_has_nohooks", RecvNoHooks, RecvNoHooks, true},
		{"justone_has_justone", RecvJustOne, RecvJustOne, true},
		{"pair_has_first", RecvCanRead | RecvJustOne, RecvCanRead, true},
		{"pair_has_second", RecvCanRead | RecvJustOne, RecvJustOne, true},
		{"pair_misses_third", RecvCanRead | RecvJustOne, RecvNoHooks, false},
		{"single_has_multi_overlap", RecvNoHooks, RecvCanRead | RecvNoHooks, true},
		{"single_misses_multi_disjoint", RecvJustOne, RecvCanRead | RecvNoHooks, false},
		{"all_has_all", all, all, true},
		{"high_bit_overlap", RecvFlags(0x80), RecvFlags(0x80), true},
		{"high_bit_disjoint", RecvFlags(0x80), all, false},
	}

	for _, tc := range cases {
		if got := tc.flags.Has(tc.mask); got != tc.want {
			t.Errorf("%s: RecvFlags(0x%x).Has(0x%x) = %v, want %v", tc.name, tc.flags, tc.mask, got, tc.want)
		}
		// Symmetry invariant: Has tests bitwise overlap (v&v2 != 0).
		if rev := tc.mask.Has(tc.flags); rev != tc.want {
			t.Errorf("%s: symmetry failed: RecvFlags(0x%x).Has(0x%x) = %v, want %v", tc.name, tc.mask, tc.flags, rev, tc.want)
		}
	}
}
