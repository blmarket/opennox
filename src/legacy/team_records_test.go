package legacy

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestTeamRecordLayout(t *testing.T) {
	var a memoryAllocation
	var b flagBallUpdate
	if unsafe.Sizeof(memorySummary{}) != 84 || unsafe.Offsetof(a.Next) != 4 || unsafe.Offsetof(a.Size) != 16 || unsafe.Offsetof(a.Name) != 20 {
		t.Fatal("memory report layout")
	}
	if unsafe.Offsetof(b.Start) != 8 || unsafe.Offsetof(b.Duration) != 20 || unsafe.Offsetof(b.ResetVelocity) != 24 {
		t.Fatal("flag ball layout")
	}
	if unsafe.Offsetof(server.Team{}.Field68) != 68 || unsafe.Offsetof(server.Team{}.Field_72) != 72 || unsafe.Offsetof(server.Player{}.CameraFollowObj) != 3628 {
		t.Fatal("team or camera layout")
	}
}
func TestTeamCreatePacket(t *testing.T) {
	team := server.Team{IDVal: 7, ColorInd: 3, Lessons: -2, Field68: 0x1234}
	for _, special := range []bool{false, true} {
		got := teamCreatePacket(&team, []uint16{0x1234, 0x5678}, special)
		want := []byte{196, 0, 7, 0, 0, 0, 0, 0, 0, 0, 254, 255, 255, 255, 0, 2, 3, 0x34, 0x34, 0x12, 0x78, 0x56}
		if special {
			want[14] = 1
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("team packet %x, want %x", got, want)
		}
	}
}
func TestResetPlayerEquipment(t *testing.T) {
	for _, keep := range []bool{false, true} {
		p := server.Player{ArmorEquip: 3, WeaponEquip: 4}
		for _, items := range [][]server.EquipmentData{p.Weapon[:], p.Armor[:]} {
			for i := range items {
				items[i].Field0 = 3
				items[i].Field20 = uint32(i + 1)
				items[i].Field4[3] = unsafe.Pointer(&p)
			}
		}
		resetPlayerEquipment(&p, keep)
		if keep && (p.ArmorEquip != 3 || p.WeaponEquip != 4) || !keep && (p.ArmorEquip != 0 || p.WeaponEquip != 0) {
			t.Fatal("incorrect equipment masks")
		}
		for _, items := range [][]server.EquipmentData{p.Weapon[:], p.Armor[:]} {
			for i, item := range items {
				if item != (server.EquipmentData{Field20: uint32(i + 1)}) {
					t.Errorf("slot %d reset incorrectly", i)
				}
			}
		}
	}
}

func TestMatchPlayerLayout(t *testing.T) {
	var r matchPlayer
	if unsafe.Sizeof(r) != 32 || unsafe.Offsetof(r.IP) != 12 || unsafe.Offsetof(r.Team) != 16 || unsafe.Offsetof(r.Class) != 20 || unsafe.Offsetof(r.Joined) != 21 || unsafe.Offsetof(r.Timestamp) != 24 || unsafe.Offsetof(r.Active) != 28 {
		t.Fatal("match record layout")
	}
	if unsafe.Offsetof(rankedListItem{}.Rank) != 8 {
		t.Fatal("signed list sort key moved")
	}
	var p server.Player
	p.SetField2096("abc")
	r.IP = 0x12345678
	r.setName(&p)
	if string(r.Name[:4]) != "abc\x00" || r.IP != 0x12345678 {
		t.Fatalf("record %+v", r)
	}
}

func TestFloorHalfMapEncoding(t *testing.T) {
	second := floorEdge{tileEdgeRef: tileEdgeRef{Tile: 5, Image: 6, Edge: 7, Variant: 8}}
	first := floorEdge{tileEdgeRef: tileEdgeRef{Tile: 1, Image: 2, Edge: 3, Variant: 4}, Next: &second}
	h := floorHalf{Tile: 42, Image: 12, Edges: &first}
	var got []byte
	write := func(p unsafe.Pointer, n int) { got = append(got, unsafe.Slice((*byte)(p), n)...) }
	h.writeToMap(write)
	want := make([]byte, 49)
	want[0], want[4], want[16] = 42, 12, 2
	for i := 0; i < 8; i++ {
		want[17+4*i] = byte(i + 1)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("floor bytes %x", got)
	}
	got = nil
	h.Edges = nil
	h.writeToMap(write)
	if len(got) != 17 || got[16] != 0 {
		t.Fatalf("empty list %x", got)
	}
}
