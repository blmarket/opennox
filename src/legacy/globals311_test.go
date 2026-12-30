package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles311(t *testing.T) {
	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	writeI32 := func(v int32) { writeU32(uint32(v)) }

	_ = newTestServer(t)

	// 1. sub_4A2560, sub_4A25C0, sub_4A2610
	{
		pt, freePt := alloc.Make([]uint32{}, 2)
		defer freePt()
		pt[0], pt[1] = 100, 100

		head, freeH := alloc.Make([]byte{}, 64)
		defer freeH()
		n1, freeN1 := alloc.Make([]byte{}, 64)
		defer freeN1()
		n2, freeN2 := alloc.Make([]byte{}, 64)
		defer freeN2()
		*(*int16)(unsafe.Pointer(&n1[44])) = 101
		*(*int16)(unsafe.Pointer(&n1[46])) = 101
		*(*int16)(unsafe.Pointer(&n2[44])) = 5000
		*(*int16)(unsafe.Pointer(&n2[46])) = 5000

		writeI32(ctest_sub_4A2560((*int2)(unsafe.Pointer(&pt[0])), (*Nox_gui_server_ent_t)(unsafe.Pointer(&n1[0]))))
		writeI32(ctest_sub_4A2560((*int2)(unsafe.Pointer(&pt[0])), (*Nox_gui_server_ent_t)(unsafe.Pointer(&n2[0]))))

		ctest311_list_clear((*nox_list_item_t)(unsafe.Pointer(&head[0])))
		writeI32(ctest_sub_4A25C0((*int2)(unsafe.Pointer(&pt[0])), (*nox_list_item_t)(unsafe.Pointer(&head[0]))))

		ctest311_list_append((*nox_list_item_t)(unsafe.Pointer(&head[0])), (*nox_list_item_t)(unsafe.Pointer(&n1[0])))
		ctest311_list_append((*nox_list_item_t)(unsafe.Pointer(&head[0])), (*nox_list_item_t)(unsafe.Pointer(&n2[0])))
		writeI32(ctest_sub_4A25C0((*int2)(unsafe.Pointer(&pt[0])), (*nox_list_item_t)(unsafe.Pointer(&head[0]))))

		// sub_4A2610 with far point -> 0 matches, returns dword_5d4594_1307716
		orig16 := ctest311_get_1307716()
		orig20 := ctest311_get_1307720()
		defer func() {
			ctest311_set_1307716(orig16)
			ctest311_set_1307720(orig20)
		}()
		ctest311_set_1307716(0x1234)
		pt[0], pt[1] = 2000, 2000
		writeI32(ctest_sub_4A2610(0, (*int2)(unsafe.Pointer(&pt[0])), (*nox_list_item_t)(unsafe.Pointer(&head[0]))))
		writeU32(ctest311_get_1307720())
	}

	// 2. Listbox functions
	{
		win, freeWin := alloc.Make([]byte{}, 512)
		defer freeWin()
		sdata, freeSD := alloc.Make([]byte{}, 128)
		defer freeSD()
		items, freeItems := alloc.Make([]byte{}, 4*524)
		defer freeItems()

		// Link win->widget_data = sdata, sdata->items = items, sdata->count = 4
		*(*uint32)(unsafe.Pointer(&win[32])) = uint32(uintptr(unsafe.Pointer(&sdata[0])))
		*(*uint32)(unsafe.Pointer(&sdata[0])) = 4 // count
		*(*uint32)(unsafe.Pointer(&sdata[24])) = uint32(uintptr(unsafe.Pointer(&items[0])))
		*(*int16)(unsafe.Pointer(&sdata[44])) = 3  // field_11_0 (3 items)
		*(*int16)(unsafe.Pointer(&sdata[46])) = 3  // field_11_1
		*(*int32)(unsafe.Pointer(&sdata[48])) = -1 // field_12 (selected)
		*(*int16)(unsafe.Pointer(&sdata[52])) = 40 // field_13_0 (visible height)
		*(*int16)(unsafe.Pointer(&sdata[54])) = 0  // field_13_1 (scroll top)

		// Set item heights (+520) and non-empty text (+4)
		for i := 0; i < 3; i++ {
			off := i * 524
			*(*uint16)(unsafe.Pointer(&items[off+4])) = uint16('A' + i)
			*(*uint16)(unsafe.Pointer(&items[off+6])) = 0
			items[off+520] = 10
		}

		// nox_xxx_wndListBox_4A3A70 -> computes cumulative y offsets and field_10
		ctest_nox_xxx_wndListBox_4A3A70((*gui.Window)(unsafe.Pointer(&win[0])))
		writeU32(*(*uint32)(unsafe.Pointer(&items[0])))
		writeU32(*(*uint32)(unsafe.Pointer(&items[524])))
		writeU32(*(*uint32)(unsafe.Pointer(&items[2*524])))
		writeU32(*(*uint32)(unsafe.Pointer(&sdata[40])))

		// nox_xxx_wndListBox_4A2D10
		ctest_nox_xxx_wndListBox_4A2D10((*gui.Window)(unsafe.Pointer(&win[0])), 1, 1)
		writeU32(uint32(*(*int16)(unsafe.Pointer(&sdata[54]))))
		ctest_nox_xxx_wndListBox_4A2D10((*gui.Window)(unsafe.Pointer(&win[0])), -5, 1)
		writeU32(uint32(*(*int16)(unsafe.Pointer(&sdata[54]))))

		// nox_xxx_wndListboxProcPre_4A30D0
		writeI32(ctest_nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(unsafe.Pointer(&win[0])), 0x4013, 1, 0))
		writeI32(ctest_nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(unsafe.Pointer(&win[0])), 0x4014, 0, 0))
		writeI32(ctest_nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(unsafe.Pointer(&win[0])), 0x4013, 99, 0))
		writeI32(ctest_nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(unsafe.Pointer(&win[0])), 0x4014, 0, 0))
		// get text out of bounds -> 0
		writeI32(ctest_nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(unsafe.Pointer(&win[0])), 0x4016, 99, 0))
		// set cursor (16402)
		writeI32(ctest_nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(unsafe.Pointer(&win[0])), 16402, 2, 0))
		writeU32(uint32(*(*int16)(unsafe.Pointer(&sdata[46]))))
		// remove item 1 (0x400E)
		writeI32(ctest_nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(unsafe.Pointer(&win[0])), 0x400E, 1, 0))
		writeU32(uint32(*(*int16)(unsafe.Pointer(&sdata[44]))))
		// clear (0x400F)
		writeI32(ctest_nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(unsafe.Pointer(&win[0])), 0x400F, 0, 0))
		writeU32(uint32(*(*int16)(unsafe.Pointer(&sdata[44]))))

		// nox_xxx_wndListboxProcWithoutData10_4A28E0 & WithData10_4A2DE0
		writeI32(ctest_nox_xxx_wndListboxProcWithoutData10_4A28E0(unsafe.Pointer(&win[0]), 5, 0, 0))
		writeI32(ctest_nox_xxx_wndListboxProcWithoutData10_4A28E0(unsafe.Pointer(&win[0]), 8, 0, 0))
		writeI32(ctest_nox_xxx_wndListboxProcWithoutData10_4A28E0(unsafe.Pointer(&win[0]), 999, 0, 0))
		writeI32(ctest_nox_xxx_wndListboxProcWithData10_4A2DE0(uintptr(unsafe.Pointer(&win[0])), 17, 0, 0))
		writeI32(ctest_nox_xxx_wndListboxProcWithData10_4A2DE0(uintptr(unsafe.Pointer(&win[0])), 19, 0, 0))
		writeI32(ctest_nox_xxx_wndListboxProcWithData10_4A2DE0(uintptr(unsafe.Pointer(&win[0])), 999, 0, 0))

		// nox_xxx_wndListboxInit_4A3C00 (nil window)
		ctest_nox_xxx_wndListboxInit_4A3C00(0, nil)
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "66c7bdbcfa0d2d3dcc86bd153ad716a0d7fe8e5e"
	if got != want {
		t.Fatalf("hash mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}

func TestListBoxCountExcludesLineHeight(t *testing.T) {
	const itemSize = 524
	win := newCmem(t, 512)
	data := newCmem(t, 56)
	win.setPtr(32, data)
	data.set16(0, 1) // count
	data.set16(2, 1) // line_height

	t.Run("text bounds", func(t *testing.T) {
		items := newCmem(t, 2*itemSize)
		data.setPtr(24, items)
		text := func(index uint32) uint32 {
			return uint32(ctest_nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(win.ptr(0)), 0x4016, index, 0))
		}
		if got, want := text(0), uint32(uintptr(items.ptr(4))); got != want {
			t.Errorf("text(0) = %#x, want %#x", got, want)
		}
		if got := text(1); got != 0 {
			t.Errorf("text(1) = %#x, want null for index equal to count", got)
		}
	})

	t.Run("clear bounds", func(t *testing.T) {
		// A 32-bit read of count includes line_height and yields 65537.
		// Back the entire erroneous write so it fails an assertion safely.
		items := newCmem(t, (1+1<<16)*itemSize)
		data.setPtr(24, items)
		items.set8(itemSize-1, 0xaa)
		items.set8(itemSize, 0xbb)
		ctest_nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(win.ptr(0)), 0x400F, 1, 0)
		if got := items.u8(itemSize - 1); got != 0 {
			t.Errorf("last byte of item = %#x, want zero after clear", got)
		}
		if got := items.u8(itemSize); got != 0xbb {
			t.Errorf("byte past item = %#x, want unchanged 0xbb", got)
		}
	})
}
