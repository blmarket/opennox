package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// These offsets come from the native accesses in globals261 through globals272.
// Compare addresses inside a single record, including the nested vector fields.
func TestNativeObjectFields(t *testing.T) {
	var storage server.Object
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&storage)), unsafe.Sizeof(storage))
	obj := AsObjectP(unsafe.Pointer(&raw[0]))
	for _, field := range []struct {
		offset  int
		address unsafe.Pointer
	}{
		{4, unsafe.Pointer(&obj.TypeInd)}, {8, unsafe.Pointer(&obj.ObjClass)}, {12, unsafe.Pointer(&obj.ObjSubClass)}, {16, unsafe.Pointer(&obj.ObjFlags)},
		{36, unsafe.Pointer(&obj.NetCode)},
		{56, unsafe.Pointer(&obj.PosVec.X)}, {60, unsafe.Pointer(&obj.PosVec.Y)},
		{64, unsafe.Pointer(&obj.NewPos.X)}, {68, unsafe.Pointer(&obj.NewPos.Y)},
		{72, unsafe.Pointer(&obj.PrevPos.X)}, {76, unsafe.Pointer(&obj.PrevPos.Y)},
		{80, unsafe.Pointer(&obj.VelVec.X)}, {84, unsafe.Pointer(&obj.VelVec.Y)},
		{88, unsafe.Pointer(&obj.ForceVec.X)}, {92, unsafe.Pointer(&obj.ForceVec.Y)},
		{104, unsafe.Pointer(&obj.ZVal)}, {108, unsafe.Pointer(&obj.Field27)}, {112, unsafe.Pointer(&obj.Float28)},
		{120, unsafe.Pointer(&obj.Mass)}, {124, unsafe.Pointer(&obj.Direction1)}, {126, unsafe.Pointer(&obj.Direction2)},
		{176, unsafe.Pointer(&obj.Shape.Circle.R)}, {180, unsafe.Pointer(&obj.Shape.Circle.R2)},
		{508, unsafe.Pointer(&obj.ObjOwner)}, {520, unsafe.Pointer(&obj.Obj130)},
		{544, unsafe.Pointer(&obj.SpeedCur)}, {548, unsafe.Pointer(&obj.SpeedBase)}, {552, unsafe.Pointer(&obj.SpeedBonus)},
		{556, unsafe.Pointer(&obj.HealthData)}, {692, unsafe.Pointer(&obj.InitData)},
		{700, unsafe.Pointer(&obj.CollideData)}, {728, unsafe.Pointer(&obj.DeathData)}, {748, unsafe.Pointer(&obj.UpdateData)},
	} {
		if field.address != unsafe.Pointer(&raw[field.offset]) {
			t.Errorf("object field at %d moved", field.offset)
		}
	}
}

func TestTeleportCoordinates(t *testing.T) {
	var obj server.Object
	point := setTeleportPoint(&obj, -123, 456)
	if point.X != -123 || point.Y != 456 || unsafe.Offsetof(obj.Field41) != 164 || unsafe.Offsetof(obj.Field42) != 168 || obj.Field41 != 0xc2f60000 || obj.Field42 != 0x43e40000 {
		t.Fatal(point)
	}
}
func TestPlayerGate(t *testing.T) {
	var p server.Player
	data := server.PlayerUpdateData{Player: &p}
	for i := uint32(0); i < 4; i++ {
		p.Field4792 = i & 1
		data.Field79 = i & 2
		if playerInGate(&data) != (i == 3) {
			t.Fatal(i)
		}
	}
	if unsafe.Offsetof(data.Field79) != 316 || unsafe.Offsetof(p.Field4792) != 4792 || unsafe.Offsetof(p.Field4664) != 4664 || unsafe.Offsetof(p.Field4668) != 4668 || unsafe.Offsetof(p.Field4672) != 4672 || unsafe.Offsetof(p.Field4688) != 4688 {
		t.Fatal("player gate or score layout")
	}
}

func TestTeleportMarkSlots(t *testing.T) {
	var ud server.PlayerUpdateData
	if unsafe.Offsetof(ud.Field29) != 116 || unsafe.Offsetof(ud.MarkUses) != 156 || unsafe.Offsetof(ud.Field77) != 308 {
		t.Fatal("teleport layout")
	}
	for i := range ud.Field29 {
		ud.Field29[i] = &server.Object{}
		for id := uint32(121); id <= 126; id++ {
			if hasTeleportMark(&ud, id) != (int(id) == 122+i) {
				t.Fatal(i, id)
			}
		}
		ud.Field29[i] = nil
	}
	if hasTeleportMark(nil, 122) || hasTeleportMark(&ud, 0) {
		t.Fatal("invalid slot")
	}
}

func TestAnkhHistory(t *testing.T) {
	var h ankhHistory
	var e ankhEntry
	var p server.Player
	if unsafe.Sizeof(e) != 80 || unsafe.Offsetof(e.Class) != 50 || unsafe.Offsetof(e.Serial) != 51 || unsafe.Offsetof(e.Frame) != 76 || unsafe.Offsetof(h.Next) != 5120 || unsafe.Offsetof(p.Ankhs) != 4796 {
		t.Fatal("ankh layout")
	}
	for i := 0; i < 65; i++ {
		if h.next() != &h.Entries[i%64] {
			t.Fatal(i)
		}
	}
	if h.Next != 1 {
		t.Fatal(h.Next)
	}
	for i := uint32(1); i <= 6; i++ {
		rememberAnkh(&p, i)
	}
	if p.Ankhs != [5]uint32{1, 2, 3, 4, 5} {
		t.Fatal(p.Ankhs)
	}
}
