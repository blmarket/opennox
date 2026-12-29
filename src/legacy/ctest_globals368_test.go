package legacy

import "unsafe"

func door368() unsafe.Pointer { return unsafe.Pointer(&dword_5d4594_2487708) }
func lock368(p int32) int     { return int(nox_xxx_castLock_52CE90(0, 0, int32(p), int32(p))) }
func fireball368(p int32, level int) int {
	return int(nox_xxx_castFireball_52C790(0, 0, int32(p), int32(p), 0, int32(level)))
}
func mark368(p, source int32, id int) int {
	if id == 0 {
		return int(sub_52CA80(0, 0, int32(p), int32(source)))
	}
	return int(sub_52CBD0(int32(id), 0, int32(p), int32(source)))
}
func detonate368(p int32) int { return int(sub_52CCD0(0, 0, int32(p))) }
