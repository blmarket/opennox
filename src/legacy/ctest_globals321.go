package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

var (
	g321TextBuf [64]uint16
	g321SetBuf  [64]uint16
	g321Item0   = [16]uint16{'A', 'l', 'i', 'c', 'e', 0}
	g321Item1   = [16]uint16{'B', 'o', 'b', 0}
	g321SelArr  = [4]int32{-1, -1, -1, -1}
	g321CallLog [64]int32
	g321CallCnt int32
)

var g321StubField94Ptr = ccall.Register("g321_stub_field94", func(a *ccall.Args) ccall.Ret {
	win := (*nox_window)(a.Ptr(0))
	msg := a.Int32(1)
	a3 := a.UPtr(2)
	if g321CallCnt < 60 {
		if win != nil {
			g321CallLog[g321CallCnt] = win.id
		} else {
			g321CallLog[g321CallCnt] = -1
		}
		g321CallCnt++
		g321CallLog[g321CallCnt] = msg
		g321CallCnt++
	}
	if msg == 16413 {
		return ccall.RetPtr(unsafe.Pointer(&g321TextBuf[0]))
	}
	if msg == 16414 {
		if a3 != 0 {
			nox_wcscpy(&g321SetBuf[0], (*uint16)(a.Ptr(2)))
		} else {
			g321SetBuf[0] = 0
		}
		return ccall.RetInt(1)
	}
	if msg == 16404 {
		return ccall.RetPtr(unsafe.Pointer(&g321SelArr[0]))
	}
	if msg == 16406 {
		if a3 == 0 {
			return ccall.RetPtr(unsafe.Pointer(&g321Item0[0]))
		}
		return ccall.RetPtr(unsafe.Pointer(&g321Item1[0]))
	}
	return ccall.RetInt(0)
})

func g321Sub4533D0(a1, a2, a3, a4 int32) int32 {
	return sub_4533D0(a1, a2, a3, a4)
}

func g321GuiServerAccessLoad(a1 int32) int32 {
	return nox_xxx_guiServerAccessLoad_4541D0(a1)
}

func g321WindowAccessProc(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return nox_xxx_windowAccessProc_454BA0(a1, a2, (*int32)(a3), a4)
}

func g321Sub455770() int32 {
	return sub_455770()
}

func g321Sub455800() unsafe.Pointer {
	return unsafe.Pointer(sub_455800())
}

func g321Sub455950(a1 unsafe.Pointer) {
	sub_455950((*uint16)(a1))
}

func g321Sub4559B0(a1 unsafe.Pointer) int32 {
	return sub_4559B0((*uint16)(a1))
}

func g321Sub456500() int32 {
	return sub_456500()
}

func g321AttachStub(w unsafe.Pointer) {
	(*nox_window)(w).field_94 = (*[0]byte)(g321StubField94Ptr)
}

func g321SetStubText(s string) {
	for i := 0; i < len(s) && i < 63; i++ {
		g321TextBuf[i] = uint16(s[i])
	}
	n := len(s)
	if n > 63 {
		n = 63
	}
	g321TextBuf[n] = 0
}

func g321GetSetBuf() []uint16 {
	var out []uint16
	for i := 0; i < 64 && g321SetBuf[i] != 0; i++ {
		out = append(out, g321SetBuf[i])
	}
	return out
}

func g321SetSel(vals ...int32) {
	for i := 0; i < 4; i++ {
		if i < len(vals) {
			g321SelArr[i] = vals[i]
		} else {
			g321SelArr[i] = -1
		}
	}
}

func g321ResetLog() {
	g321CallCnt = 0
}

func g321GetLog() []int32 {
	n := int(g321CallCnt)
	out := make([]int32, n)
	copy(out, g321CallLog[:n])
	return out
}

func g321GetAccessState() ([]byte, []byte) {
	p1 := unsafe.Pointer(sub_416630())
	p2 := sub_416640()
	b1 := unsafe.Slice((*byte)(p1), 16)
	b2 := unsafe.Slice((*byte)(p2), 112)
	return b1, b2
}

func g321SetAccessGlobals(root, w520, w528, w532, w536, w540, w556, w576, w580, w584, w588 uint32) {
	dword_5d4594_1045516 = root
	dword_5d4594_1045520 = w520
	dword_5d4594_1045528 = w528
	dword_5d4594_1045532 = w532
	dword_5d4594_1045536 = w536
	dword_5d4594_1045540 = w540
	dword_5d4594_1045556 = w556
	dword_5d4594_1045576 = w576
	dword_5d4594_1045580 = w580
	dword_5d4594_1045584 = w584
	dword_5d4594_1045588 = w588
}

func g321Get596() uint32 {
	return dword_5d4594_1045596
}

func g321SetAudioOff() {
	dword_5d4594_1045432 = 0
}

func g321Set4533D0Globals(v460, v464, v468 uint32) {
	dword_5d4594_1045460 = v460
	dword_5d4594_1045464 = v464
	dword_5d4594_1045468 = v468
}

func g321Set456500Globals(v684, v688, v692 uint32) {
	dword_5d4594_1045684 = v684
	dword_5d4594_1045688 = v688
	dword_5d4594_1045692 = v692
}
