package hitsound

import "github.com/opennox/opennox/v1/common/sound"

func Breakable(material uint16) (sound.ID, bool) {
	switch material {
	case 0x8:
		return sound.SoundHitWoodBreakable, true
	case 0x10:
		return sound.SoundHitMetalBreakable, true
	case 0x20:
		return sound.SoundHitStoneBreakable, true
	case 0x40, 0x400:
		return sound.SoundHitEarthBreakable, true
	case 0x1000:
		return sound.SoundHitMagicBreakable, true
	default:
		return 0, false
	}
}

func materialClassA(m uint16) (int, bool) {
	switch m {
	case 32:
		return 0, true
	case 64, 1024:
		return 1, true
	case 8:
		return 2, true
	case 16:
		return 3, true
	case 1, 2, 4:
		return 4, true
	case 0x2000:
		return 5, true
	default:
		return 0, false
	}
}

func materialClassB(m uint16) (int, bool) {
	switch m {
	case 32:
		return 0, true
	case 8:
		return 1, true
	case 16:
		return 2, true
	case 1, 2, 4:
		return 3, true
	case 0x2000:
		return 4, true
	default:
		return 0, false
	}
}

// impactTable maps [materialClassA][materialClassB] to the impact sound ID.
var impactTable = [6][5]sound.ID{
	// a = 32
	{848, 853, 858, 863, 868},
	// a = 64, 1024
	{849, 854, 859, 864, 869},
	// a = 8
	{850, 855, 860, 865, 870},
	// a = 16
	{851, 856, 861, 866, 871},
	// a = 1, 2, 4
	{852, 857, 862, 867, 872},
	// a = 0x2000
	{868, 870, 871, 872, 871},
}

func Impact(a, b uint16) (sound.ID, bool) {
	ia, ok := materialClassA(a)
	if !ok {
		return 0, false
	}
	ib, ok := materialClassB(b)
	if !ok {
		return 0, false
	}
	return impactTable[ia][ib], true
}
