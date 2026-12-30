package legacy

import (
	"image"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the times (of the ticks of the platform) of the timeouts, the starts
// and the sounds, the repeats of the keys, the positions of the mouse, and the spells of the
// phonemes. The expected values are those of the original C code.

// testMousePos are the changes of the position of the mouse of the test client.
var testMousePos []any

// ChangeMousePos records the change of the position of the mouse of the client, of the test.
func (c *testClient) ChangeMousePos(pos image.Point, abs bool) {
	testMousePos = append(testMousePos, pos.X, pos.Y, abs)
}

func TestTimesKeysMouse(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	var ticks uint64
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { PlatformTicks = oldTicks })
	var keys []any
	keyDown := false
	oldKey := Sub_416120
	Sub_416120 = func(key byte) bool { keys = append(keys, key); return keyDown }
	t.Cleanup(func() { Sub_416120 = oldKey })
	t.Cleanup(func() { testMousePos = nil })
	timeout := cmemmap(0x5D4594, 3468, 8).restored(t)
	start := cmemmap(0x5D4594, 811908, 8).restored(t)
	cvt := cmemmap(0x5D4594, 2523788, 8).restored(t)
	arr := cvar(ctestvar_nox_windows_arr_1093036()).restored(t)
	spell := cmemmap(0x5D4594, 1303504, 16).restored(t)
	defs := cvar(ctestvar_dword_5d4594_1303508()).restored(t)
	tree := s.Spells.PhonemeTree().C()
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		s.SetTickRate([]uint32{1, 30, 60, 101, r.Uint32() | 1}[r.IntN(5)])
		ticks = []uint64{0, 1, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, 0x100000005, r.Uint64()}[r.IntN(7)]
		keys, keyDown, testMousePos = nil, r.IntN(2) == 0, nil
		for i := range timeout {
			timeout[i] = uint8(r.Uint32())
		}
		var ret any
		switch r.IntN(8) {
		case 0:
			ret = ctest_sub_40A230()
		case 1:
			ret = ctest_sub_40A310(int32([]int{0, 1, -1, 60000, int(r.Uint32())}[r.IntN(5)]))
		case 2:
			ret = ctest_nox_xxx_initTime_435570()
		case 3:
			// The sound (of the fields at 28, 32 and 288).
			a3 := newCmem(t, 296)
			for i := range a3 {
				a3[i] = uint8(r.Uint32())
			}
			a4 := []int64{0, 1, -1, 1 << 40, int64(r.Uint64())}[r.IntN(5)]
			ret = []any{ctest_sub_452690((*soundInstance)(intPtr(a3.addr(0))), a4, int32(r.Uint32())), a3.clone()}
		case 4:
			cvt.set32(0, r.Uint32())
			cvt.set32(4, r.Uint32())
			ret = ctest_nox_xxx___Getcvt_57B180()
		case 5:
			// The fields 1 and 2 of the window 4 of the array (the same, or not).
			arr.set32(84, []uint32{0, 1, 100, r.Uint32()}[r.IntN(4)])
			arr.set32(88, arr.u32(84))
			if r.IntN(3) != 0 {
				arr.set32(88, r.Uint32())
			}
			ret = []any{ctest_sub_472080(), arr.u32(84), arr.u32(88), keys}
		case 6:
			ctest_nox_client_setMousePos_430B10(int32(r.IntN(1024)-10), int32(r.Uint32()))
			ret = testMousePos
		default:
			for i := range spell {
				spell[i] = uint8(r.Uint32())
			}
			defs.set32(0, r.Uint32())
			p := ctest_sub_49BB80(int8(r.Uint32()))
			// (Of the tree of the phonemes of the server, of its pointer.)
			ret = []any{p == tree, defs.u32(0) == uint32(uintptr(tree)), spell.clone()}
		}
		res = append(res, ret, timeout.clone(), start.clone())
	}
	require.Equal(t, "6ec2d4ee054f2db529875bacc09bf3d330ab9599", hashResults(res...))
}
