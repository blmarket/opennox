package legacy

import (
	"context"
	"log/slog"
	"testing"
	"unsafe"

	"github.com/opennox/libs/log"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// testLogHandler records the messages of a log to msgs.
type testLogHandler struct {
	msgs *[]any
}

func (h testLogHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h testLogHandler) Handle(_ context.Context, r slog.Record) error {
	*h.msgs = append(*h.msgs, r.Message)
	return nil
}

func (h testLogHandler) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h testLogHandler) WithGroup(string) slog.Handler { return h }

// Unit tests of C functions of the codes of the dynamic units of the packets, and the dialogs of
// the scripts. The expected values are those of the original C code.

func TestDynamicCodesDialogs(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	t.Cleanup(func() { s.Objs.List = nil })
	var calls []any
	// (The calls of the scripts of no functions log their errors.)
	oldLog := scriptLog
	scriptLog = log.NewSlog(slog.New(testLogHandler{msgs: &calls}))
	t.Cleanup(func() { scriptLog = oldLog })
	freeze := cmemmap(0x5D4594, 1567712, 4).restored(t)
	// The objects of the calls of the scripts.
	var objs testMems
	// A script function (of a virtual index, of its caller and trigger), and indexes of none.
	fn := s.NoxScriptVM.AsFuncIndex("test", func() {
		calls = append(calls, "script", objs.ref(uint32(uintptr(unsafe.Pointer(s.NoxScriptVM.Caller())))),
			objs.ref(uint32(uintptr(unsafe.Pointer(s.NoxScriptVM.Trigger())))))
	})
	scripts := []uint32{0xFFFFFFFF, uint32(fn), uint32(fn), 3, 0}
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		calls = nil
		// Objects of the server (of their codes at 36, extents at 40, and flags at 16).
		objs = nil
		for i, n := 0, r.IntN(5); i < n; i++ {
			o := newObject(t)
			o.set32(16, []uint32{0, 0x20, r.Uint32()}[r.IntN(3)])
			o.set32(36, r.Uint32())
			o.set32(40, uint32([]int{0, 1, 2, 0x10001, r.IntN(4)}[r.IntN(5)]))
			objs = append(objs, o)
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		var ret any
		switch r.IntN(3) {
		case 0:
			a1 := []uint32{0, 1, 0x7FFF, 0x8000, 0x8001, 0x8002, 0x18001, 0xFFFF, r.Uint32() & 0xFFFF, r.Uint32()}[r.IntN(10)]
			ret = ctest_nox_xxx_packetDynamicUnitCode_578B40(int32(a1))
		case 1:
			// The objects (of their classes at 8, flags at 16, and flags at 20), of the scripts of
			// the dialog of the second (at 2096 and 2100 of its data), or none.
			a1, a2, ud := newObject(t), newObject(t), newCmem(t, 2200)
			a1.set32(8, []uint32{0, 2, 4, 6, r.Uint32()}[r.IntN(5)])
			a1.set32(16, []uint32{0, 0x20, 0x8000, r.Uint32()}[r.IntN(4)])
			a2.set32(8, []uint32{0, 2, r.Uint32()}[r.IntN(3)])
			a2.set8(20, []uint8{0, 0x10, 0x20, uint8(r.Uint32())}[r.IntN(4)])
			a2.setPtr(748, ud)
			ud.set32(2096, scripts[r.IntN(len(scripts))])
			ud.set32(2100, scripts[r.IntN(len(scripts))])
			var p1, p2 unsafe.Pointer
			if r.IntN(6) != 0 {
				p1 = a1.ptr(0)
			}
			if r.IntN(6) != 0 {
				p2 = a2.ptr(0)
			}
			objs = testMems{a1, a2}
			ctest_nox_xxx_script_forcedialog_548CD0((*nox_object_t)(p1), (*nox_object_t)(p2))
		default:
			// The unit (of its class at 8 (of no monster), flags at 16, and its data: of its player at 276 (of the index at
			// 2064), and its partner at 284), and the partner (of its data: of the scripts at 2096
			// and 2100, and the kind of the answer at 2104), or none.
			unit, ud, pl := newObject(t), newCmem(t, 300), newCmem(t, 2068)
			unit.set32(8, []uint32{0, 4, r.Uint32() &^ 2}[r.IntN(3)])
			unit.set32(16, []uint32{0, 2, r.Uint32() &^ 2}[r.IntN(3)])
			freeze.set32(0, uint32(r.IntN(2)))
			unit.setPtr(748, ud)
			ud.setPtr(276, pl)
			pl.set8(2064, uint8([]int{0, 1, 31}[r.IntN(3)]))
			partner, pd := newObject(t), newCmem(t, 2200)
			partner.setPtr(748, pd)
			pd.set32(2096, scripts[r.IntN(len(scripts))])
			pd.set32(2100, scripts[r.IntN(len(scripts))])
			pd.set8(2104, uint8(r.IntN(3)))
			pd.set8(2105, uint8(r.Uint32()))
			if r.IntN(5) != 0 {
				ud.setPtr(284, partner)
			}
			objs = testMems{unit, partner}
			ctest_nox_xxx_scriptDialog_548D30((*nox_object_t)(unit.ptr(0)), int8(r.Uint32()))
			ret = []any{unit.u32(16), freeze.u32(0), testMems{partner}.ref(ud.u32(284)), pd[2104:2106].clone()}
		}
		res = append(res, ret, calls, nl.take(), net.sent())
	}
	require.Equal(t, "492fb016e420d79117e870c17740379ffcc5223d", hashResults(res...))
}
