package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that get and set values of maps and quests (kinds of maps, treasures,
// tiles, and books of creatures and spells). The expected values are those of the original C
// code.

func TestMapQuestGetters(t *testing.T) {
	s := newTestServer(t)
	// (The game flags of the kinds of maps: of the main package, not set for the tests.)
	old := Nox_mapToGameFlags
	Nox_mapToGameFlags = func(v int) noxflags.GameFlag { return noxflags.GameFlag(uint32(v)*7 ^ 0x55) }
	t.Cleanup(func() { Nox_mapToGameFlags = old })
	var vals []cmem
	for _, m := range [][2]int{{1523072, 4}, {1548508, 4}, {1548528, 4}, {1556104, 64}} {
		vals = append(vals, cmemmap(0x5D4594, uintptr(m[0]), m[1]).restored(t))
	}
	// A table (of 10, of 8 bytes) at 191836, and a value at 202028: not loaded for the tests.
	for _, m := range [][2]int{{191836, 8 * 10}, {202028, 4}} {
		vals = append(vals, cmemmap(0x587000, uintptr(m[0]), m[1]).restored(t))
	}
	vals = append(vals, cmemmap(0x973F18, 35912, 72).restored(t))
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		setGameFlags(t, []noxflags.GameFlag{0, 4096, noxflags.GameFlag(r.Uint32())}[r.IntN(3)])
		for _, m := range vals {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		kind := int32([]int{0, 37, 38, 39, 40, 41, 111, 112, 113, 114, 115, int(r.Uint32())}[r.IntN(12)])
		var ret any
		switch r.IntN(29) {
		case 0:
			ret = ctest_sub_4CFE00()
		case 1:
			m := newCmem(t, 1400)
			m.set32(1392, r.Uint32())
			ret = ctest_nox_xxx_mapGetTypeMB_4CFFA0((*mapHeader52)(m.ptr(0)))
		case 2:
			m := newCmem(t, 32)
			m.set32(28, r.Uint32())
			ret = ctest_sub_4CFFC0((*mapListItem52)(intPtr(m.addr(0))))
		case 3:
			ret = ctest_sub_4D0C70(int32(r.IntN(10)))
		case 4:
			ctest_sub_4D15C0()
		case 5:
			ret = ctest_nox_xxx_scavengerTreasureMax_4D1600()
		case 6:
			ctest_sub_4D1610()
		case 7:
			src := newCmem(t, 72)
			for i := range src {
				src[i] = uint8(r.Uint32())
			}
			ctest_nox_xxx_tileInitdataClear_4D3C50(src.ptr(0))
		case 8:
			ret = memOff(0x973F18, unsafe.Pointer(ctest_sub_4D3C70()))
		case 9:
			ret = memOff(0x587000, unsafe.Pointer(ctest_nox_xxx_getRandMapName_4D4310()))
		case 10:
			ret = memOff(0x973F18, unsafe.Pointer(ctest_sub_4D6940()))
		case 11:
			ret = memOff(0x973F18, unsafe.Pointer(ctest_sub_4D6950()))
		case 12:
			ret = ctest_nox_xxx_isQuest_4D6F50()
		case 13:
			ret = ctest_sub_4D6F70()
		case 14:
			ret = ctest_sub_4D6FA0()
		case 15:
			ret = ctest_sub_4D7300()
		case 16:
			ret = ctest_sub_4D7430()
		case 17:
			ret = ctest_sub_4D75E0()
		case 18:
			ret = ctest_sub_4D76F0()
		case 19:
			ret = ctest_nox_xxx_bookCreatureTest_4D70C0(kind)
		case 20:
			ret = ctest_sub_4D7100(kind)
		case 21:
			ret = ctest_nox_game_getQuestStage_4E3CC0()
		case 22:
			ctest_nox_game_setQuestStage_4E3CD0(int32(r.Uint32()))
		case 23:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_4E8310()))
		case 24:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_4E8320(uint8(r.Uint32()))))
		case 25:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_4E8E50()))
		default:
			o := newObject(t)
			o.set32(552, r.Uint32())
			o.set32(556, []uint32{0, 1, 0x1000000, r.Uint32()}[r.IntN(4)])
			o.set32(560, r.Uint32())
			o.set32(536, s.Frame()-uint32([]int{0, 1, 2, 3, int(r.Uint32())}[r.IntN(5)]))
			ret = ctest_sub_4E6BD0((*server.Object)(intPtr(o.addr(0))))
		}
		res = append(res, ret)
		for _, m := range vals {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "414dc52bada6c98f309e6a58b07a9e5de6ca72c6", hashResults(res...))
}
