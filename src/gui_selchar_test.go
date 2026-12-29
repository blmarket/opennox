package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func TestCharacterListWheelSync(t *testing.T) {
	oldClient, oldList, oldNames, oldStyle := noxClient, winCharList, winCharListNames, winCharListStyle
	defer func() {
		noxClient, winCharList, winCharListNames, winCharListStyle = oldClient, oldList, oldNames, oldStyle
	}()
	r := new(noxrender.NoxRender)
	g := gui.New(r)
	noxClient = &Client{Client: &client.Client{GUI: g}, r: &NoxRender{NoxRender: r}}
	winCharList = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 400, 233, nox_xxx_windowSelCharProc_4A5710)
	defer g.DestroyAll()

	// Match selchar.wnd with a partially visible last row, without loading game fonts or saves.
	const rows, pitch = 22, 14
	const wheelUp, wheelDown = 19, 20
	column := func(x, width int) *gui.Window {
		draw := &gui.WindowData{Style: gui.StyleScrollListBox, Window: winCharList}
		opts := &gui.ScrollListBoxData{Count: rows, Field_5: 1}
		w := legacy.Nox_gui_newScrollListBox_4A4310(winCharList, gui.StatusEnabled|gui.StatusOneLine, x, 0, width, 233, draw, opts)
		d := (*gui.ScrollListBoxData)(w.WidgetData)
		d.Field_11_0, d.Field_11_1, d.Field_10 = rows, rows, rows*pitch
		items := unsafe.Slice(d.Items, rows)
		for i := range items {
			row := &items[i]
			row.Text[0], row.Field_0, row.Field_130 = 'X', uint32((i+1)*pitch), pitch-1
		}
		w.Func94(gui.AsWindowEvent(0x4013, 0, 0))
		return w
	}
	winCharListNames, winCharListStyle = column(0, 130), column(130, 270)
	left := (*gui.ScrollListBoxData)(winCharListNames.WidgetData)
	right := (*gui.ScrollListBoxData)(winCharListStyle.WidgetData)
	for _, source := range []*gui.Window{winCharListNames, winCharListStyle} {
		wheel := func(event, want int) {
			t.Helper()
			source.Func93(gui.AsWindowEvent(event, 0, 0))
			if left.Field_12 != int32(want) || right.Field_12 != int32(want) || left.Field_13_1 != right.Field_13_1 {
				t.Fatalf("wheel %d: want row %d in both columns, got rows %d/%d and offsets %d/%d", event, want, left.Field_12, right.Field_12, left.Field_13_1, right.Field_13_1)
			}
		}
		for i := 1; i < rows; i++ {
			wheel(wheelDown, i)
		}
		if left.Field_13_1 == 0 {
			t.Fatal("list did not scroll")
		}
		for i := rows - 2; i >= 0; i-- {
			wheel(wheelUp, i)
		}
		if left.Field_13_1 != 0 {
			t.Fatal("list did not return to the top")
		}
	}
}
