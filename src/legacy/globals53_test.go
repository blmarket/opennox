package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that set values of maps and quests (and of their frames), and get
// angles of directions, times of moves of monsters, and values of the server. The expected values
// are those of the original C code.

func TestMapQuestSetters(t *testing.T) {
	s := newTestServer(t)
	var vals []cmem
	for _, m := range [][2]int{{1523072, 4}, {1548428, 52}, {1548484, 4}, {1556104, 200}, {1563072, 4}, {2388656, 8}} {
		vals = append(vals, cmemmap(0x5D4594, uintptr(m[0]), m[1]).restored(t))
	}
	// Tables (of kinds of maps, and of angles of directions) at 191836 and 230056, and the name
	// at 197860: not loaded for the tests.
	kinds := cmemmap(0x587000, 191836, 56).restored(t)
	vals = append(vals, kinds, cmemmap(0x587000, 230056-36, 72).restored(t))
	name := cmemmap(0x587000, 197860, 64).restored(t)
	vals = append(vals, name, cmemmap(0x973F18, 35972, 4).restored(t))
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		s.SetTickRate(uint32([]int{0, 1, 30, 60}[r.IntN(4)]))
		for _, m := range vals {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		for i := 0; i < len(kinds); i += 8 {
			kinds.set32(i, []uint32{0, 1, 2, 4, 0x10, 0x20, r.Uint32()}[r.IntN(7)])
		}
		v := int32([]uint32{0, 1, 2, 3, 4, 0x10, 0x30, r.Uint32()}[r.IntN(8)])
		var ret any
		switch r.IntN(22) {
		case 0:
			ret = ctest_nox_xxx_mathDirection4ToAngle_509E90(int32(r.IntN(41) - 20))
		case 1:
			d := newCmem(t, 8)
			d.set32(0, uint32(r.IntN(3)-1))
			d.set32(4, uint32(r.IntN(3)-1))
			ret = ctest_nox_xxx_xferDirectionToAngle_509E00((*xfer.Int2)(d.ptr(0)))
		case 2:
			ret = ctest_nox_xxx_getQuestStage_51A930()
		case 3:
			ret = ctest_sub_51A950()
		case 4:
			// An object of links (of an object and a byte, at 92), and another object.
			o := newCmem(t, 480)
			n := []int{0, 1, 5, 30, 31, r.IntN(256)}[r.IntN(6)]
			o[476] = uint8(n)
			other := newObject(t)
			for i := 0; i < n && i < 31; i++ {
				o.set32(92+8*i, []uint32{uint32(other.addr(0)), r.Uint32()}[r.IntN(2)])
				o[96+8*i] = []uint8{cmemmap(0x973F18, 35972, 1)[0], uint8(r.Uint32())}[r.IntN(2)]
			}
			a2 := []int32{other.addr(0), o.addr(0), int32(r.Uint32())}[r.IntN(3)]
			ret = ctest_sub_51D2C0((*server.Waypoint)(intPtr(o.addr(0))), (*server.Waypoint)(intPtr(a2)))
			// (Of the links, but the address of the other object.)
			links := cmem(o.clone())
			for i := 92; i < 476; i += 8 {
				if links.u32(i) == uint32(other.addr(0)) {
					links.set32(i, 0xEEEEEEEE)
				}
			}
			res = append(res, []byte(links))
		case 5:
			ud := newCmem(t, 512)
			ud.set32(508, s.Frame()-uint32([]int{0, 1, 89, 90, 91, 179, 180, int(r.Uint32())}[r.IntN(8)]))
			o := newObject(t)
			o.setPtr(748, ud)
			ret = ctest_nox_xxx_mobGetMoveAttemptTime_534810((*nox_object_t)(o.ptr(0)))
		case 6:
			ret = ctest_nox_xxx_mapLoadRequired_4DCC80()
		case 7:
			ret = ctest_sub_4CFDF0(v)
		case 8:
			ret = ctest_sub_4D0D90(v)
		case 9:
			ret = ctest_sub_4D0D50(v)
		case 10:
			ret = ctest_sub_4D0DC0(v, int32(r.Uint32()))
		case 11:
			str := newCstr(t, []string{"", "a", "map01", "a longer name of a map"}[r.IntN(4)])
			ret = ctest_sub_4D42E0(str.ptr(0))
		case 12:
			ret = ctest_nox_xxx_setQuest_4D6F60(v)
		case 13:
			ret = ctest_sub_4D6F80(v)
		case 14:
			ret = ctest_sub_4D7440(v)
		case 15:
			ret = ctest_sub_4D75F0(v)
		case 16:
			ret = ctest_sub_4D76E0(v)
		case 17:
			ret = ctest_sub_4D79A0(int8(r.IntN(32)))
		case 18:
			ret = ctest_sub_4D7A60(int32(r.IntN(32)))
		case 19:
			ret = ctest_sub_4D7B40()
		case 20:
			ret = ctest_nox_xxx_mapLoadOrSaveMB_4DCC70(v)
		default:
			ctest_sub_4D0DA0()
		}
		res = append(res, ret)
		for _, m := range vals {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "1b6faedd00139c1c972f71256398d66b9ff60e23", hashResults(res...))
}
