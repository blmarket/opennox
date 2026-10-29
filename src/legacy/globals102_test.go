package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the updates of toggles (of their sounds, frames and script
// callbacks), and the sounds of elevators. The expected values are those of the original C code.

// testScriptCall is a call of a script callback, of the addresses of its callback and objects.
type testScriptCall struct {
	b, caller, trigger uintptr
	event              server.ScriptEventType
}

func (s *testScript) ScriptCallback(b *server.ScriptCallback, caller, trigger *server.Object, ev server.ScriptEventType) unsafe.Pointer {
	s.calls = append(s.calls, testScriptCall{uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(caller)), uintptr(unsafe.Pointer(trigger)), ev})
	return nil
}

// refs are the calls of the script callbacks, of their addresses as refs of ms.
func (s *testScript) refs(ms testMems) []any {
	var res []any
	for _, c := range s.calls {
		res = append(res, ms.ref(uint32(c.b)), ms.ref(uint32(c.caller)), ms.ref(uint32(c.trigger)), c.event)
	}
	s.calls = s.calls[:0]
	return res
}

func TestUpdateToggleElevatorSounds(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	vm := newTestScript(t, s)
	setTestTypes(t, s, "Wolf", "Chest")
	inds := []uint16{uint16(s.Types.ByID("Wolf").Ind2()), uint16(s.Types.ByID("Chest").Ind2())}
	sounds := []uint32{0, 5, 236, 874}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32() & 0xFFFFFF)
		s.SetTickRate(uint32([]int{1, 30, 60}[r.IntN(3)]))
		snd.evs = snd.evs[:0]
		// A toggle (of a type and server, of the classes of the marks), of its flags at 16 (on, of
		// 0x1000000), its frame at 136, and its data at 748: of flags at 0, a value at 4, its state
		// at 8, callbacks at 20 and 28, and sounds at 36 and 40.
		o := newObject(t)
		setObjServer(t, o, s)
		o.set16(4, inds[r.IntN(2)])
		o.set32(8, []uint32{0, 0x400000, 4, r.Uint32()}[r.IntN(4)])
		o.set32(16, []uint32{0, 0x1000000, r.Uint32()}[r.IntN(3)])
		o.set32(12, []uint32{0, 2, 0x20, 0x40, 0x60, r.Uint32()}[r.IntN(6)])
		o.set16(24, []uint16{0, 8, 16, 32, 64, uint16(r.Uint32())}[r.IntN(6)])
		o.set32(132, r.Uint32())
		o.set32(136, s.Frame()+uint32([]int{-1, 0, 1}[r.IntN(3)]))
		o.set32(148, r.Uint32())
		o.set32(152, r.Uint32()&^1)
		for k := 0; k < 32; k++ {
			o.set32(560+4*k, r.Uint32())
		}
		data := newCmem(t, 44)
		data.set32(0, uint32(r.IntN(16))|r.Uint32()&0xFFFFFF00)
		data.set32(4, r.Uint32()&0xFFFFFF)
		data[8] = uint8([]int{0, 1, 3, 5, r.IntN(256)}[r.IntN(5)])
		data.set32(36, sounds[r.IntN(len(sounds))])
		data.set32(40, sounds[r.IntN(len(sounds))])
		o.setPtr(748, data)
		mems := testMems{o, data}
		var ret any
		if r.IntN(3) != 0 {
			ret = ctest_nox_xxx_updateToggle_53B060(o.ptr(0))
		} else {
			ctest_nox_xxx_elevatorAud_53B490(o.addr(0), int32(r.IntN(2)))
		}
		res = append(res, ret, o.u32(132), o.u32(136), o.u32(152), o[560:692].clone(), data.clone(), snd.take(mems), vm.refs(mems))
	}
	require.Equal(t, "c6871488a663fea3d59bad5d6febc77a7ff431c6", hashResults(res...))
}
