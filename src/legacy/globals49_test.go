package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Unit tests of C functions that get values of the server and of the game (names, rules, settings,
// and lists of users). The expected values are those of the original C code.

// memOff is the offset of the pointer p in the blob (modulo 2^32).
func memOff(blob uintptr, p unsafe.Pointer) uint32 {
	return uint32(uintptr(p) - uintptr(memmap.PtrOff(blob, 0)))
}

func TestGameGetters(t *testing.T) {
	s := newTestServer(t)
	vals := cmemmap(0x5D4594, 3452, 140).restored(t)
	slots := cmemmap(0x5D4594, 371364, 344).restored(t)
	// Tables (of flags) at 4704, and values at 4660: not loaded for the tests.
	tables := cmemmap(0x587000, 4652, 80).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		s.SetTickRate(uint32([]int{0, 1, 30, 60}[r.IntN(4)]))
		setGameFlags(t, []noxflags.GameFlag{0, 4096, 0x40000, 0x41000, noxflags.GameFlag(r.Uint32())}[r.IntN(5)])
		for _, m := range []cmem{vals, slots, tables} {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		for i := 4704 - 4652; i < 4728-4652; i += 4 {
			if r.IntN(3) == 0 {
				tables.set32(i, []uint32{0, 0x10, 0x17F0, 0x400}[r.IntN(4)])
			}
		}
		// (A frame of 20 seconds ago, or about.)
		fps := s.TickRate()
		vals.set32(3520-3452, s.Frame()-[]uint32{0, 19 * fps, 20*fps - 1, 20 * fps, 20*fps + 1, uint32(r.IntN(3000))}[r.IntN(6)])
		// Lists (of allowed and banned users) at 371364 and 371500: empty (of the head), or of
		// an item.
		var items testMems
		for _, off := range []int{0, 371500 - 371364} {
			head := cmemAt(slots.ptr(off), 12)
			if r.IntN(2) == 0 {
				head.setPtr(0, head)
				head.setPtr(8, head)
				continue
			}
			it := newCmem(t, 64)
			it.set32(8, []uint32{0, r.Uint32()}[r.IntN(2)])
			head.setPtr(0, it)
			items = append(items, it)
		}
		// (A slot of the settings: the C code checks the bounds of its memory.)
		slots.set32(371688-371364, uint32(r.IntN(4)))
		slot := int32(r.IntN(4))
		v := int32([]uint32{0, 1, 0x10, 0x17F0, 0x400, r.Uint32()}[r.IntN(6)])
		var ret any
		switch r.IntN(27) {
		case 0:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_nox_server_currentMapGetFilename_409B30()))
		case 1:
			ret = memOff(0x85B3FC, unsafe.Pointer(ctest_nox_xxx_mapGetMapName_409B40()))
		case 2:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_409B80()))
		case 3:
			ret = ctest_nox_xxx_servGetPlrLimit_409FA0()
		case 4:
			ret = ctest_nox_xxx_servGamedataGet_40A020(int16(v))
		case 5:
			ret = ctest_sub_40A180(int16(v))
		case 6:
			ret = ctest_sub_40A220()
		case 7:
			ctest_nox_xxx_set3512_40A340(v)
		case 8:
			ret = ctest_nox_xxx_get3512_40A350()
		case 9:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_nox_xxx_serverOptionsGetServername_40A4C0()))
		case 10:
			pass := newCmem(t, 64)
			setWstr(pass, 0, []string{"", "a", "secret", "a longer password"}[r.IntN(4)])
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_nox_xxx_sysopSetPass_40A610(pass.ptr(0))))
		case 11:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_nox_xxx_sysopGetPass_40A630()))
		case 12:
			ret = ctest_sub_40A6B0()
		case 13:
			ret = ctest_sub_40AA00()
		case 14:
			ret = ctest_sub_40AA20()
		case 15:
			ret = ctest_sub_40AA40()
		case 16:
			ret = ctest_nox_xxx_checkGameFlagPause_413A50()
		case 17:
			ret = ctest_sub_416580()
		case 18:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_nox_xxx_cliGamedataGet_416590(slot)))
		case 19:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_4165B0()))
		case 20:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_416630()))
		case 21:
			ret = ctest_sub_416650()
		case 22:
			ret = ctest_sub_4169C0()
		case 23:
			ret = ctest_nox_server_doPlayersAutoRespawn_40A5F0()
		case 24:
			ret = append(items, slots).ref(uint32(uintptr(ctest_sub_4168E0())))
		case 25:
			ret = append(items, slots).ref(uint32(uintptr(ctest_sub_416900())))
		default:
			ret = memOff(0x5D4594, unsafe.Pointer(ctest_sub_4165D0(slot)))
		}
		// (Of the settings, but the pointers of the lists.)
		sl := cmem(slots.clone())
		for _, off := range []int{0, 8, 371500 - 371364, 371500 - 371364 + 8} {
			sl.set32(off, 0)
		}
		res = append(res, ret, vals.clone(), []byte(sl), tables.clone())
	}
	require.Equal(t, "96a30a7866dcf3932dfd8e4bcf265b9055339a64", hashResults(res...))
}
