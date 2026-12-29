package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the messages of the trades, spells and abilities of the client, the
// marks of the sequences of the inputs, the frees of the buffers of the maps, the timeouts of the
// keys, and the shows and hides of the windows of the characters. The expected values are those of
// the original C code.

// testInputSeq is the sequence of the inputs of the test client.
var testInputSeq uint = 1

// GetInputSeq is the sequence of the inputs of the client, of the test.
func (c *testClient) GetInputSeq() uint { return testInputSeq }

func TestClientTradesSpellsKeys(t *testing.T) {
	s := newTestServer(t)
	nl := newTestNetList(t, s)
	tg := newTestGUI(t)
	tg.asClient(t)
	t.Cleanup(func() { testInputSeq = 1 })
	cursor := cmemmap(0x5D4594, 1096672, 4).restored(t)
	trade := cvar(ctestvar_dword_5d4594_1098620()).restored(t)
	sell := cvar(ctestvar_dword_5d4594_1098616()).restored(t)
	spell := cmemmap(0x5D4594, 1047916, 12).restored(t)
	abil := cvar(ctestvar_dword_5d4594_1047936()).restored(t)
	abil2 := cvar(ctestvar_dword_5d4594_1047932()).restored(t)
	seqOff := cmemmap(0x5D4594, 1049476, 4).restored(t)
	seq := cmemmap(0x5D4594, 1049492, 4).restored(t)
	buf1 := cvar(ctestvar_dword_5d4594_1193348()).restored(t)
	buf2 := cvar(ctestvar_dword_5d4594_1193360()).restored(t)
	arr := cvar(ctestvar_nox_windows_arr_1093036()).restored(t)
	chars := cvar(ctestvar_dword_5d4594_1321216()).restored(t)
	mode := cmemmap(0x5D4594, 1197304, 4).restored(t)
	var keys []byte
	oldKey := InputSetKeyTimeoutLegacy
	InputSetKeyTimeoutLegacy = func(key byte) { keys = append(keys, key) }
	t.Cleanup(func() { InputSetKeyTimeoutLegacy = oldKey })
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		keys = nil
		cursor.set32(0, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
		var ret any
		switch r.IntN(8) {
		case 0:
			trade.set32(0, uint32(r.IntN(3)))
			ret = []any{ctest_sub_479820(int32(r.Uint32()), int16(r.Uint32())), trade.u32(0)}
		case 1:
			sell.set32(0, uint32(r.IntN(3)))
			a4 := int32([]int{0, 1, 2, -1, 0x100, int(r.Uint32())}[r.IntN(6)])
			ret = []any{ctest_sub_479690(int32(r.Uint32()), int16(r.Uint32()), int16(r.Uint32()), a4), sell.u32(0)}
		case 2:
			// The spell (of its word, or none, and the byte at 8).
			for i := range spell {
				spell[i] = uint8(r.Uint32())
			}
			if r.IntN(3) == 0 {
				spell.set32(0, 0)
			}
			ctest_nox_xxx_guiSpellTargetClickCheckSend_45DBB0()
			ret = spell.clone()
		case 3:
			abil.set32(0, []uint32{0, 1, 5, 255, r.Uint32()}[r.IntN(5)])
			abil2.set32(0, uint32(r.IntN(3)))
			ret = []any{ctest_sub_4611B0(), abil.u32(0), abil2.u32(0)}
		case 4:
			seqOff.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			seq.set32(0, r.Uint32())
			testInputSeq = uint([]uint32{0, 1, r.Uint32()}[r.IntN(3)])
			ctest_sub_460630()
			ret = seq.u32(0)
		case 5:
			// The buffers (freed by the C code), or none.
			buf1.set32(0, 0)
			if r.IntN(2) == 0 {
				buf1.setPtr(0, newOwned(4))
			}
			var m cmem
			mp := uint32(0)
			if r.IntN(2) == 0 {
				m = newOwned(8)
				mp = uint32(m.addr(0))
			}
			buf2.setPtr(0, m)
			ctest_sub_431380()
			// (The second stays, freed.)
			ret = []any{buf1.u32(0), buf2.u32(0) == mp}
			buf2.set32(0, 0)
		case 6:
			for i := 80; i < 100; i += 4 {
				v := r.Uint32()
				if i == 80 {
					arr.set32(i, 0)
					continue
				}
				arr.set32(i, v)
			}
			a1 := int32(r.IntN(3))
			a2 := a1
			if r.IntN(2) == 0 {
				a2 = int32(r.Uint32())
			}
			r6 := ctest_sub_470D20(a1, a2)
			var snap [20]byte
			copy(snap[:], arr[80:100])
			arr.set32(80, 0)
			ret = []any{r6, append([]byte(nil), snap[:]...), keys}
		default:
			chars.set32(0, 0)
			if r.IntN(4) != 0 {
				chars.set32(0, tg.add(nil, 0, []uint32{0, 0x10, 0x8, 0x18}[r.IntN(4)]))
			}
			mode.set32(0, r.Uint32())
			ret = []any{ctest_sub_48D4B0(int32([]int{0, 1, 2, -1}[r.IntN(4)])), mode.u32(0)}
		}
		res = append(res, ret, nl.take(), tg.state())
	}
	// Expected hash reflects keeping nox_windows_arr_1093036[4].win nil (GC-scanned pointer field).
	require.Equal(t, "1d9857023c3f4cd5a54498f0f7fdfd0b22ac0827", hashResults(res...))
}
