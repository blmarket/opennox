package legacy

import (
	"reflect"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestListboxRuntimeLayout(t *testing.T) {
	check := func(v any, size uintptr, offsets ...uintptr) {
		typ := reflect.TypeOf(v)
		if typ.Size() != size || typ.NumField() != len(offsets) {
			t.Fatalf("%s layout %d fields %d bytes", typ, typ.NumField(), typ.Size())
		}
		for i, off := range offsets {
			if f := typ.Field(i); f.Offset != off {
				t.Errorf("%v.%s offset %d want %d", typ, f.Name, f.Offset, off)
			}
		}
	}
	check(listBoxState{}, 56, 0, 2, 4, 8, 12, 16, 20, 24, 28, 32, 36, 40, 44, 46, 48, 52, 54)
	check(gui.ScrollListBoxData{}, 56, 0, 2, 4, 8, 12, 16, 20, 24, 28, 32, 36, 40, 44, 46, 48, 52, 54)
	check(listBoxRow{}, 524, 0, 4, 516, 520, 521)
	check(gui.ScrollListBoxItem{}, 524, 0, 4, 516, 520)
	var entry Nox_gui_server_ent_t
	if unsafe.Offsetof(entry.Field_11_0) != 44 || unsafe.Offsetof(entry.Field_11_2) != 46 || unsafe.Offsetof(entry.AddrBuf) != 12 || unsafe.Offsetof(entry.PortVal) != 109 || unsafe.Offsetof(entry.ServerNameBuf) != 120 || unsafe.Offsetof(entry.PingVal) != 96 {
		t.Fatal("lobby server layout changed")
	}
	entry.PortVal = [2]byte{0x34, 0x12}
	if entry.Port() != 0x1234 {
		t.Fatal(entry.Port())
	}
}

func TestListboxSelectionCapacity(t *testing.T) {
	for _, n := range []int{1, 2, 4, 32} {
		data, free := alloc.Make([]int32{}, n+2)
		defer free()
		data[0], data[n+1] = 123, 456
		state := listBoxState{Capacity: uint16(n), Multi: 1, Selection: int32(uintptr(unsafe.Pointer(&data[1])))}
		state.resetSelections()
		for i := 0; i < n; i++ {
			state.toggleSelection(int32(i))
		}
		for i, v := range data[1 : n+1] {
			if int32(i) != v {
				t.Fatal(data)
			}
		}
		state.toggleSelection(0)
		for i, v := range data[1:n] {
			if int32(i+1) != v {
				t.Fatal(data)
			}
		}
		if data[n] != -1 || data[n+1] != 456 || data[0] != 123 {
			t.Fatal(data)
		}
	}
}
func TestListboxRowsAndEvents(t *testing.T) {
	win, free := alloc.NewT[gui.Window]()
	defer free()
	state, freeState := alloc.New(listBoxState{})
	defer freeState()
	rows, freeRows := alloc.Make([]listBoxRow{}, 4)
	defer freeRows()
	win.WidgetData = unsafe.Pointer(state)
	*state = listBoxState{Capacity: 3, Used: 3, Cursor: 3, VisibleHeight: 80, Items: &rows[0], Selection: 2}
	for i := range rows {
		rows[i].Text[0] = uint16(65 + i)
		rows[i].Height = byte(10 + i)
		rows[i].Color = uint32(100 + i)
	}
	event := func(ev, arg uint32) int32 {
		return ctest_nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(unsafe.Pointer(win)), ev, arg, 0)
	}
	if uint32(event(0x4016, 2)) != uint32(uintptr(unsafe.Pointer(&rows[2].Text[0]))) || event(0x4016, 3) != 0 {
		t.Fatal("text address")
	}
	event(0x400e, 1)
	if state.Used != 2 || state.Cursor != 2 || state.Selection != 1 || state.TotalHeight != 24 || rows[0].Bottom != 11 || rows[1].Bottom != 24 || rows[1].Text[0] != 'C' || rows[1].Color != 102 || rows[2] != (listBoxRow{}) {
		t.Fatal("deleting a row", state)
	}
	event(0x400f, 0)
	if state.Selection != -1 || state.Used != 0 || state.TotalHeight != 0 || !slices.Equal(rows[:3], make([]listBoxRow, 3)) || rows[3].Color != 103 {
		t.Fatal("clearing rows", state)
	}
}
