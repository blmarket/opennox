package legacy

import (
	"testing"
	"unsafe"
)

func TestMenuAnimation(t *testing.T) {
	a := menuAnimation{ShowMin: 20, ShowMax: 30, HideMin: 2, HideMax: 4, Remaining: 1}
	if unsafe.Sizeof(a) != 48 || unsafe.Offsetof(a.Image) != 4 || unsafe.Offsetof(a.Hidden) != 16 || unsafe.Offsetof(a.Remaining) != 36 || unsafe.Offsetof(a.Blink) != 40 || unsafe.Offsetof(a.Cooldown) != 44 {
		t.Fatal("menu animation layout")
	}
	var lines []int
	rand := func(lo, hi, line int) uint32 { lines = append(lines, line); return uint32(hi) }
	a.tick(rand)
	if a.Hidden != 1 || a.Remaining != 4 || lines[0] != 199 {
		t.Fatal(a)
	}
	for range 4 {
		a.tick(rand)
	}
	if a.Hidden != 0 || a.Remaining != 30 || a.Cooldown != 90 || lines[1] != 211 || lines[2] != 214 {
		t.Fatal(a)
	}
	a.Cooldown = 1
	a.tick(rand)
	if a.Blink != 8 || lines[3] != 228 || lines[4] != 229 {
		t.Fatal(a)
	}
	a.tick(rand)
	if a.Blink != 7 || a.Cooldown != 120 || lines[5] != 180 {
		t.Fatal(a)
	}
}
func TestGeneratorAnimation(t *testing.T) {
	var a generatorAnimation
	if unsafe.Offsetof(a.Images) != 4 || unsafe.Offsetof(a.Count) != 24 || unsafe.Offsetof(a.Delay) != 29 || unsafe.Offsetof(a.Kind) != 36 {
		t.Fatal("generator layout")
	}
	frames := [2]unsafe.Pointer{unsafe.Pointer(&a.Count), unsafe.Pointer(&a.Delay)}
	a.Images[3] = &frames[0]
	a.Count[3] = 2
	if a.image(3, 1) != frames[1] || a.image(3, -1) != nil || a.image(3, 2) != nil || a.image(4, 0) != nil {
		t.Fatal("generator frame")
	}
}
