package legacy

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of the variadic C functions: the line messages to a player or to all of them, the
// texts of the windows, the logs of the AI and of the network, and the prints to the files. The
// expected values are those of the original C code.

// lineMsg376 is the message of a line of text (of the flags at 3), in chars or wchar2_t.
func lineMsg376(flags byte, text string, wide bool) []byte {
	msg := []byte{0xA8, 0, 0, flags, 0, 0, 0, 0, byte(len([]rune(text)) + 1), 0, 0}
	for _, c := range text {
		if wide {
			msg = append(msg, byte(c), byte(c>>8))
		} else {
			msg = append(msg, byte(c))
		}
	}
	if wide {
		return append(msg, 0, 0)
	}
	return append(msg, 0)
}

func TestSendLineMessage376(t *testing.T) {
	s := newTestServer(t)
	nl := newTestNetList(t, s)
	obj, _, pl := newTestPlayerUnit(t)
	pl.set8(2064, 3)

	// Not of a unit, or not of a player.
	require.Equal(t, int32(0), ctest376SendLine(nil, wstr375(t, "hi")))
	obj.set8(8, 2)
	require.Equal(t, obj.addr(0), ctest376SendLine(obj.ptr(0), wstr375(t, "hi")))
	require.Empty(t, nl.take())

	obj.set8(8, 4)
	require.Equal(t, int32(1), ctest376SendLine(obj.ptr(0), wstr375(t, "%s has %d gold"), wstr375(t, "Jack"), 42))
	require.Equal(t, []any{3, 1, lineMsg376(2, "Jack has 42 gold", false)}, nl.take())

	// C string processing stops at the first NUL, including for encoding selection.
	require.Equal(t, int32(1), ctest376SendLine(obj.ptr(0), wstr375(t, "hi%cŁ"), 0))
	require.Equal(t, []any{3, 1, lineMsg376(2, "hi", false)}, nl.take())

	// Of chars above 0xFF, it sends the wchar2_t.
	require.Equal(t, int32(1), ctest376SendLine(obj.ptr(0), wstr375(t, "Łódź %S"), cstr375(t, "x")))
	require.Equal(t, []any{3, 1, lineMsg376(4, "Łódź x", true)}, nl.take())

	// Of the length of the text in a byte.
	long := make([]byte, 300)
	for i := range long {
		long[i] = 'a' + byte(i%26)
	}
	require.Equal(t, int32(1), ctest376SendLine(obj.ptr(0), wstr375(t, string(long[:250]))))
	require.Equal(t, []any{3, 1, lineMsg376(2, string(long[:250]), false)}, nl.take())
}

func TestPrintToAll376(t *testing.T) {
	s := newTestServer(t)
	nl := newTestNetList(t, s)
	t.Cleanup(s.Players.ResetAll)
	s.Players.ResetAll()

	// Of no players.
	require.Equal(t, int32(0), ctest376PrintToAll(0, wstr375(t, "hello")))
	require.Empty(t, nl.take())

	// Of players, of units or not.
	for i, code := range []int{1, 5, 7} {
		pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
		pi.set8(2064, uint8(code))
		if code == 5 {
			continue
		}
		unit := newObject(t)
		unit.set32(8, 4)
		ud := newCmem(t, 280)
		ud.setPtr(276, pi)
		unit.setPtr(748, ud)
		pi.setPtr(2056, unit)
	}
	require.Equal(t, int32(0), ctest376PrintToAll(0x10, wstr375(t, "%d%%"), 75))
	var exp []any
	for _, code := range []int{1, 7} {
		exp = append(exp, code, 1, lineMsg376(0x12, "75%", false))
	}
	require.Equal(t, exp, nl.take())

	require.Equal(t, int32(0), ctest376PrintToAll(-1, wstr375(t, "%s"), wstr375(t, "ĄĘ")))
	exp = nil
	for _, code := range []int{1, 7} {
		exp = append(exp, code, 1, lineMsg376(0xFF, "ĄĘ", true))
	}
	require.Equal(t, exp, nl.take())
}

func TestSub46DC30(t *testing.T) {
	tg := newTestGUI(t)
	buf := cmemmap(0x5D4594, 1089000, 1024).restored(t)
	var calls []any
	w := tg.g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 20, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if raw, ok := ev.(*gui.RawEvent); ok {
			calls = append(calls, int(raw.Event), uint32(raw.Arg1), uint32(raw.Arg2))
		}
		return gui.RawEventResp(7)
	})
	require.Equal(t, int32(1), ctest376Sub46DC30(w.C(), 0x83, wstr375(t, "%s: %d"), wstr375(t, "score"), -5))
	require.Equal(t, []any{16397, uint32(buf.addr(0)), uint32(0x83)}, calls)
	require.Equal(t, "score: -5", wstr375Read(buf.ptr(0)))
}

func TestAiDebugPrintf376(t *testing.T) {
	buf := cmemmap(0x5D4594, 2487996, 256).restored(t)
	buf[0] = 0
	old := noxflags.HasEngine(noxflags.EngineShowAI)
	t.Cleanup(func() {
		if old {
			noxflags.SetEngine(noxflags.EngineShowAI)
		} else {
			noxflags.UnsetEngine(noxflags.EngineShowAI)
		}
	})
	noxflags.UnsetEngine(noxflags.EngineShowAI)
	ctest376AiDebug(cstr375(t, "%d: %s(#%d) lost\n"), 10, cstr375(t, "Bat"), 3)
	require.Equal(t, byte(0), buf[0])
	noxflags.SetEngine(noxflags.EngineShowAI)
	ctest376AiDebug(cstr375(t, "%d: %s(#%d) lost\n"), 10, cstr375(t, "Bat"), 3)
	require.Equal(t, "10: Bat(#3) lost\n", GoStringP(buf.ptr(0)))
}

func TestNetLogPrintf376(t *testing.T) {
	buf := cmem(ctest376LogBuf()).restored(t)
	var logs []string
	old := NetworkLogPrint
	NetworkLogPrint = func(str string) { logs = append(logs, str) }
	t.Cleanup(func() { NetworkLogPrint = old })
	ctest376NetLog(cstr375(t, "%s:%d %x"), cstr375(t, "host"), 18590, uint32(0xAB))
	require.Equal(t, "host:18590 ab", GoStringP(buf.ptr(0)))
	require.Equal(t, []string{"host:18590 ab"}, logs)
}

func TestFsFprintf376(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.txt")
	w := newCmem(t, 8)
	w.set16(0, 'A')
	w.set16(2, 'B')
	res := ctest376Fprintf(cstr375(t, path),
		[]any{cstr375(t, "%s\n"), cstr375(t, "first")},
		[]any{cstr375(t, "%s"), cstr375(t, "0\n")},
		[]any{cstr375(t, "\n%s\n"), cstr375(t, "second")},
		[]any{cstr375(t, "%d|%5d|%-3d|%x\n"), -1, 42, 7, uint32(0xFFFFFFFF)},
	)
	require.Equal(t, []int32{6, 2, 8, 22}, res)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "first\n0\n\nsecond\n-1|   42|7  |ffffffff\n", string(data))
}

func TestFsFprintfWide376(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.txt")
	w := newCmem(t, 8)
	w.set16(0, 'A')
	w.set16(2, 'B')
	res := ctest376Fprintf(cstr375(t, path), []any{cstr375(t, "%S\n"), w.ptr(0)})
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	// The C code (of glibc) read %S as a string of 32-bit wchar_t, so it failed on the wchar2_t
	// string, and wrote nothing. The Go code writes the wchar2_t string, as the original code did.
	require.Equal(t, []int32{3}, res)
	require.Equal(t, "AB\n", string(data))
}

func TestFsFprintf376Bytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.txt")
	res := ctest376Fprintf(cstr375(t, path),
		[]any{cstr375(t, "%3c|%4.2s|%s"), 0xff, cstr375(t, "éx"), nil},
	)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "  \xff|  é|(null)", string(data))
	require.Equal(t, []int32{15}, res)
}

func TestFsFprintf376Numeric(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.txt")
	ctest376Fprintf(cstr375(t, path),
		[]any{cstr375(t, "%g|%+u|%#x|%#.0o|%f"), 1.23456789, 42, 0, 0, math.Inf(1)},
		[]any{cstr375(t, "|%#08X|%+.0d|%-6.3i|%.3s|%#.3g"), 42, 0, -7, nil, 1.5},
	)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "1.23457|42|0|0|inf|0X00002A|+|-007  ||1.50", string(data))
}

func TestFsFprintf376DynamicFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.txt")
	ctest376Fprintf(cstr375(t, path),
		[]any{cstr375(t, "%*.*s|%.*d|%.*G|%E|%F"), -5, 2, cstr375(t, "abc"), -1, 7, 3, 12345.0, 1.5, math.Inf(-1)},
	)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "ab   |7|1.23E+04|1.500000E+00|-INF", string(data))
}
