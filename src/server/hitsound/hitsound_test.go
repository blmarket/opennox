package hitsound

import (
	"testing"

	"github.com/opennox/opennox/v1/common/sound"
)

func legacyImpact(a2, a3 uint16) (sound.ID, bool) {
	if int32(a2) <= 32 {
		if int32(a2) == 32 {
			if int32(a3) > 16 {
				if int32(a3) == 32 {
					return 848, true
				} else if int32(a3) == 0x2000 {
					return 868, true
				}
			} else if int32(a3) == 16 {
				return 858, true
			} else {
				switch a3 {
				case 1, 2, 4:
					return 863, true
				case 8:
					return 853, true
				default:
					return 0, false
				}
			}
		} else {
			switch a2 {
			case 1, 2, 4:
				if int32(a3) > 16 {
					if int32(a3) == 32 {
						return 852, true
					} else if int32(a3) == 0x2000 {
						return 872, true
					}
				} else if int32(a3) == 16 {
					return 862, true
				} else {
					switch a3 {
					case 1, 2, 4:
						return 867, true
					case 8:
						return 857, true
					default:
						return 0, false
					}
				}
			case 8:
				if int32(a3) > 16 {
					if int32(a3) == 32 {
						return 850, true
					} else if int32(a3) == 0x2000 {
						return 870, true
					}
				} else if int32(a3) == 16 {
					return 860, true
				} else {
					switch a3 {
					case 1, 2, 4:
						return 865, true
					case 8:
						return 855, true
					default:
						return 0, false
					}
				}
			case 0x10:
				if int32(a3) > 16 {
					if int32(a3) == 32 {
						return 851, true
					} else if int32(a3) == 0x2000 {
						return 871, true
					}
				} else if int32(a3) == 16 {
					return 861, true
				} else {
					switch a3 {
					case 1, 2, 4:
						return 866, true
					case 8:
						return 856, true
					default:
						return 0, false
					}
				}
			default:
				return 0, false
			}
		}
		return 0, false
	}
	if int32(a2) != 64 && int32(a2) != 1024 {
		if int32(a2) != 0x2000 {
			return 0, false
		}
		if int32(a3) > 16 {
			if int32(a3) == 32 {
				return 868, true
			}
			if int32(a3) != 0x2000 {
				return 0, false
			}
		} else if int32(a3) != 16 {
			switch a3 {
			case 1, 2, 4:
				return 872, true
			case 8:
				return 870, true
			default:
				return 0, false
			}
		}
		return 871, true
	}
	if int32(a3) > 16 {
		if int32(a3) == 32 {
			return 849, true
		} else if int32(a3) == 0x2000 {
			return 869, true
		}
	} else if int32(a3) == 16 {
		return 859, true
	} else {
		switch a3 {
		case 1, 2, 4:
			return 864, true
		case 8:
			return 854, true
		default:
			return 0, false
		}
	}
	return 0, false
}

func TestBreakable(t *testing.T) {
	cases := []struct {
		mat  uint16
		want sound.ID
		ok   bool
	}{
		{0x0, 0, false},
		{0x1, 0, false},
		{0x2, 0, false},
		{0x4, 0, false},
		{0x8, sound.SoundHitWoodBreakable, true},
		{0x10, sound.SoundHitMetalBreakable, true},
		{0x20, sound.SoundHitStoneBreakable, true},
		{0x40, sound.SoundHitEarthBreakable, true},
		{0x80, 0, false},
		{0x400, sound.SoundHitEarthBreakable, true},
		{0x1000, sound.SoundHitMagicBreakable, true},
		{0x2000, 0, false},
		{0x4000, 0, false},
		{0xffff, 0, false},
	}
	for _, tc := range cases {
		got, ok := Breakable(tc.mat)
		if got != tc.want || ok != tc.ok {
			t.Errorf("Breakable(0x%x) = (%v, %v), want (%v, %v)", tc.mat, got, ok, tc.want, tc.ok)
		}
	}
}

func TestImpactOrderAndKnownPairs(t *testing.T) {
	// Explicitly verify order sensitivity mentioned in plan.
	if got, ok := Impact(8, 32); !ok || got != 850 {
		t.Fatalf("Impact(8, 32) = (%d, %v), want (850, true)", got, ok)
	}
	if got, ok := Impact(32, 8); !ok || got != 853 {
		t.Fatalf("Impact(32, 8) = (%d, %v), want (853, true)", got, ok)
	}
	if got, ok := Impact(0x2000, 0x2000); !ok || got != 871 {
		t.Fatalf("Impact(0x2000, 0x2000) = (%d, %v), want (871, true)", got, ok)
	}
	if got, ok := Impact(64, 64); ok || got != 0 {
		t.Fatalf("Impact(64, 64) = (%d, %v), want (0, false)", got, ok)
	}

	candidates := []uint16{
		0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33,
		63, 64, 65, 128, 256, 512, 1024, 2048, 4096, 0x2000, 0x4000, 0x8000, 0xffff,
	}
	for _, a := range candidates {
		for _, b := range candidates {
			wantID, wantOK := legacyImpact(a, b)
			gotID, gotOK := Impact(a, b)
			if gotID != wantID || gotOK != wantOK {
				t.Errorf("Impact(%d, %d) = (%d, %v), want (%d, %v)", a, b, gotID, gotOK, wantID, wantOK)
			}
		}
	}
}
