package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func TestMapTransferLayout(t *testing.T) {
	var obj server.Object
	var link transporterLink
	var elevator server.ElevatorUpdateData
	var hole holeDestination
	var exit exitDestination
	var mover server.MoverUpdateData
	var glyph server.GlyphInitData
	if unsafe.Offsetof(obj.Extent) != 40 || unsafe.Offsetof(obj.ScriptIDVal) != 44 || unsafe.Offsetof(obj.CollideData) != 700 || unsafe.Offsetof(obj.InitData) != 692 || unsafe.Offsetof(obj.UpdateData) != 748 {
		t.Fatal("object transfer layout changed")
	}
	if unsafe.Offsetof(link.Target) != 12 || unsafe.Offsetof(link.Extent) != 16 || unsafe.Offsetof(elevator.Target) != 4 || unsafe.Offsetof(elevator.Field_2) != 8 || unsafe.Offsetof(hole.X) != 8 || unsafe.Offsetof(hole.Y) != 12 || unsafe.Offsetof(exit.Pos) != 80 || unsafe.Offsetof(mover.Field_2) != 8 || unsafe.Offsetof(mover.Field_8) != 32 || unsafe.Offsetof(glyph.SpellArg)+unsafe.Offsetof(glyph.SpellArg.Pos) != 28 {
		t.Fatal("map link layout changed")
	}
	obj.Extent = 0xffffffff
	assignMapExtent(&obj, 123)
	if obj.ScriptIDVal != -1 || mapTargetExtent(&obj) != 123 || mapTargetExtent(nil) != 0 {
		t.Fatal("map extent changed")
	}
	pos := types.Pointf{X: 30.5, Y: -24.25}
	translateMapPoint(&pos, -46, 23)
	if pos.X != -15.5 || pos.Y != -1.25 {
		t.Fatal(pos)
	}
}

func TestMapChoiceGrouping(t *testing.T) {
	names := []string{"Castle1", "short", "cAsTLe2", "other", "SHORT"}
	want := []uint32{1, 2, 1, 3, 2}
	choices := make([]mapChoice, len(names))
	if unsafe.Sizeof(choices[0]) != 32 || unsafe.Offsetof(choices[0].Name) != 4 {
		t.Fatal("map choice layout changed")
	}
	for i, name := range names {
		copy(choices[i].Name[:], name)
	}
	groupMapChoices(choices)
	for i, m := range choices {
		if m.Group != want[i] {
			t.Errorf("map %q got group %d", names[i], m.Group)
		}
	}
	buf := [8]byte{'a', 'b', 'c'}
	if !appendMapSuffix(buf[:], []byte(".map\x00")) || string(buf[:]) != "abc.map\x00" {
		t.Fatal(buf)
	}
	if appendMapSuffix(buf[:], []byte("x\x00")) || string(buf[:]) != "abc.map\x00" {
		t.Fatal("overflow")
	}
}

func TestMapTransferExtraFields(t *testing.T) {
	var trigger server.TriggerUpdateData
	var door server.DoorUpdateData
	var hole holeDestination
	if unsafe.Offsetof(trigger.First) != 12 || unsafe.Offsetof(trigger.Second) != 20 || unsafe.Offsetof(trigger.Third) != 28 || unsafe.Offsetof(trigger.Field44) != 44 || unsafe.Offsetof(trigger.Field48) != 48 || unsafe.Offsetof(trigger.Field52) != 52 || unsafe.Offsetof(trigger.Colors) != 54 || unsafe.Sizeof(trigger) != 60 {
		t.Fatal("trigger layout")
	}
	if unsafe.Offsetof(door.InitialAngle) != 8 || unsafe.Offsetof(door.GridX) != 16 || unsafe.Offsetof(door.GridY) != 20 || unsafe.Offsetof(door.Direction) != 40 {
		t.Fatal("door layout")
	}
	if unsafe.Offsetof(hole.Script) != 0 || unsafe.Offsetof(hole.Field16) != 16 || unsafe.Offsetof(hole.Field20) != 20 || unsafe.Offsetof(hole.Field24) != 24 || unsafe.Offsetof(readableText{}.Field256) != 256 || unsafe.Offsetof(sentryUpdate{}.Initial) != 4 || unsafe.Offsetof(sentryUpdate{}.Field8) != 8 {
		t.Fatal("collision or update layout")
	}
}
