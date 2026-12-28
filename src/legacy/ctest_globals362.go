package legacy

import "unsafe"

func g362Grid(x, y int) int {
	pt := [2]uint32{uint32(x), uint32(y)}
	return int(sub_527450(&pt[0]))
}
func g362World(p unsafe.Pointer) int { return int(sub_527380((*float32)(p))) }
