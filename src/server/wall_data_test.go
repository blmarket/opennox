package server

import (
	"testing"
	"unsafe"
)

func TestSecretWallAndDoorLayout(t *testing.T) {
	var w SecretWallData
	if unsafe.Sizeof(w) != 32 || unsafe.Offsetof(w.Next) != 0 || unsafe.Offsetof(w.X) != 4 || unsafe.Offsetof(w.Y) != 8 || unsafe.Offsetof(w.Wall) != 12 ||
		unsafe.Offsetof(w.Delay) != 16 || unsafe.Offsetof(w.Flags) != 20 || unsafe.Offsetof(w.State) != 21 || unsafe.Offsetof(w.Progress) != 22 || unsafe.Offsetof(w.Ticks) != 24 || unsafe.Offsetof(w.Players) != 28 || unsafe.Offsetof(Wall{}.Tile1) != 1 {
		t.Fatal("secret wall offsets")
	}
	var door DoorUpdateData
	if unsafe.Offsetof(door.Lock) != 1 || unsafe.Offsetof(door.TargetAngle) != 4 || unsafe.Offsetof(door.Angle) != 12 || unsafe.Offsetof(door.Field48) != 48 {
		t.Fatal("door offsets")
	}
}
