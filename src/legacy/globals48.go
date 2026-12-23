package legacy

import "C"
import "github.com/opennox/opennox/v1/common/memmap"

// Functions of frames, counts of walls, values of the generator of maps, and timers of objects,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

type objOwner48 struct {
	_     [508]byte
	Owner uint32
}

//export sub_52CE60
func sub_52CE60(a1 C.int) {
	// Sets the owner (of 2487716) and the timer (of 60 seconds) of the object, of the bit 0x80.
	p := intPtr(a1)
	if uint8(AsObjectP(p).ObjClass)&0x80 == 0 {
		return
	}
	(*objOwner48)(p).Owner = memmap.Uint32(0x5D4594, 2487716)
	AsObjectP(p).Field34 = gameFrame() + 60*gameFPS()
}

//export nox_xxx_frameCounterSetCopyToNextFrame_5281D0
func nox_xxx_frameCounterSetCopyToNextFrame_5281D0() C.int {
	*memmap.PtrUint32(0x5D4594, 2487684) = gameFrame() + 1
	return C.int(gameFrame() + 1)
}

//export nox_xxx_frameCounterSetCopy_5281E0
func nox_xxx_frameCounterSetCopy_5281E0() C.int {
	*memmap.PtrUint32(0x5D4594, 2487684) = gameFrame()
	return C.int(gameFrame())
}

//export nox_xxx_mapCountWallsMB_51DEA0
func nox_xxx_mapCountWallsMB_51DEA0(a1 C.int) C.int {
	// Takes the minimums of the coordinates (at 5 and 6) of the wall (at 2487252 and 2487256).
	w := asWallP(intPtr(a1))
	x, y := memmap.PtrUint32(0x5D4594, 2487252), memmap.PtrUint32(0x5D4594, 2487256)
	if int32(w.X5) < int32(*x) {
		*x = uint32(w.X5)
	}
	if int32(w.Y6) < int32(*y) {
		*y = uint32(w.Y6)
	}
	return C.int(w.Y6)
}

//export sub_526D50
func sub_526D50(a1 C.int) C.int {
	if a1 < 0 || a1 >= 15 {
		*memmap.PtrUint32(0x973F18, 35952) = 0
		return 0
	}
	*memmap.PtrUint32(0x973F18, 35952) = uint32(a1)
	return 1
}

//export sub_5239B0
func sub_5239B0(a1 C.int) C.int {
	return sub_523960(sub_523970(a1))
}
