package legacy

import (
	"testing"
	"unsafe"
)

func TestQuickBarLayout(t *testing.T) {
	var b quickBar
	if unsafe.Sizeof(b) != 256 || unsafe.Sizeof(quickRow{}) != 40 || unsafe.Sizeof(quickSlot{}) != 8 || unsafe.Offsetof(quickSlot{}.Direction) != 4 || unsafe.Offsetof(b.Selected) != 200 || unsafe.Offsetof(b.Current) != 204 || unsafe.Offsetof(b.Base) != 208 || unsafe.Offsetof(b.Buttons) != 212 || unsafe.Offsetof(b.Icons) != 232 {
		t.Fatal("quickbar layout changed")
	}
	if unsafe.Pointer(trapBar()) != cmemmap(0x5D4594, 1047940, 256).ptr(0) {
		t.Fatal("trap bar address")
	}
	for i := range quickBars() {
		if unsafe.Pointer(&quickBars()[i]) != cmemmap(0x5D4594, 1048196+uintptr(256*i), 256).ptr(0) {
			t.Fatalf("bar %d address", i)
		}
	}
}

func TestQuickBarRows(t *testing.T) {
	var b quickBar
	for i := range b.Rows {
		b.selectRow(byte(i))
		if b.Current != &b.Rows[i] || b.Selected != byte(i) {
			t.Fatalf("row %d", i)
		}
		for j := range b.Current {
			slot := &b.Current[j]
			raw := (*[8]byte)(unsafe.Pointer(slot))
			raw[5], raw[7] = 33, 77
			slot.set(uint32(i*10+j), 1)
			if raw[0] != byte(i*10+j) || raw[4] != 1 || raw[5] != 33 || raw[7] != 77 {
				t.Fatalf("slot %d,%d: %v", i, j, raw)
			}
			slot.set(0, 0)
			if *raw != [8]byte{5: 33, 7: 77} {
				t.Fatalf("clear corrupted padding: %v", raw)
			}
		}
	}
	b.selectRow(255)
	if b.Current != &b.Rows[4] || b.Selected != 4 {
		t.Fatal("invalid selection changed row")
	}
}

func TestQuickBarAbilityLevels(t *testing.T) {
	cmemmap(0x5D4594, 1047764, 144).restored(t)
	buttons := abilityButtons()
	for i := range buttons {
		buttons[i] = abilityButton{ID: uint32(i), Immediate: 1, Field8: 2, Field12: 3, Level: 4, Frame: 5}
	}
	clearAbilityLevels()
	for i, b := range buttons {
		want := abilityButton{ID: uint32(i), Immediate: 1, Field8: 2, Field12: 3, Frame: 5}
		if i == 0 {
			want.Level = 4
		}
		if b != want {
			t.Errorf("ability %d: %+v", i, b)
		}
	}
	if unsafe.Sizeof(abilityButton{}) != 24 || unsafe.Offsetof(abilityButton{}.Level) != 16 || unsafe.Offsetof(quickBar{}.Flags) != 252 {
		t.Fatal("ability or quickbar layout changed")
	}
}
func TestQuickBarRelatedGuides(t *testing.T) {
	rows := cmemmap(0x587000, 132100, 24).restored(t)
	cmemmap(0x587000, 132124, 4).restored(t).setPtr(0, rows)
	for i, v := range []uint32{3, 9, 12, 0, 15, 0} {
		rows.set32(4*i, v)
	}
	if got := relatedGuides(3); len(got) != 2 || got[0] != 9 || got[1] != 12 {
		t.Fatal(got)
	}
	if got := relatedGuides(9); len(got) != 0 {
		t.Fatal(got)
	}
}
