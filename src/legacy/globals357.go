package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_mapGenMakeSpellbook_5220E0
func nox_xxx_mapGenMakeSpellbook_5220E0(theme C.int, name *C.char) *C.uint32_t {
	p := intPtr(theme)
	count := C.int((*[275]uint32)(p)[274])
	if count == 0 {
		return nil
	}
	s := GetServer().S()
	obj := s.NewObjectByTypeID("SpellBook")
	if obj == nil {
		return nil
	}
	var spell C.char
	if GoString(name) == "*" {
		i := nox_xxx_mapGenRandFunc_526AC0(0, count-1)
		type spellbookTheme357 struct {
			_      [548]byte
			Spells [137]uint32
		}
		spell = C.char(byte((*spellbookTheme357)(p).Spells[i]))
	} else {
		spell = C.char(nox_xxx_mapGenSpellIdByName_51E1D0(name))
		if spell == 0 {
			// Objects come from the server pool, including rejected spellbooks.
			s.Objs.FreeObject(obj)
			return nil
		}
	}
	nox_xxx_mapGenFinishSpellbook_527DB0(C.int(uintptr(unsafe.Pointer(obj))), spell)
	return (*C.uint32_t)(unsafe.Pointer(obj))
}

//export sub_524660
func sub_524660(a, b C.float) C.int {
	return C.int(bool2int(math.Abs(float64(a-b)) < memmap.Float64(0x581450, 10432)))
}

//export sub_522CA0
func sub_522CA0(r *C.nox_mapgen_room_t, p *C.float) C.char {
	if int(r.points_cnt) < len(r.points) {
		pt := *(*C.float2)(unsafe.Pointer(p))
		for _, v := range r.points[:r.points_cnt] {
			if sub_524660(v.field_0, pt.field_0) != 0 && sub_524660(v.field_4, pt.field_4) != 0 {
				return 1
			}
		}
		r.points[r.points_cnt] = pt
		r.points_cnt++
	}
	return C.char(r.points_cnt)
}

//export sub_523E30
func sub_523E30(kind, width, length C.int) *C.nox_mapgen_room_t {
	var w, h C.int
	switch kind {
	case 2, 3:
		w, h = max(1, width), length
	case 4, 5:
		w, h = length, max(1, width)
	}
	r := nox_xxx_mapGenMakeRoomStruct_521940(w, h)
	if r != nil {
		r.kind = C.uint32_t(kind)
	}
	return r
}

//export nox_xxx_mapGenMakeHall_523EC0
func nox_xxx_mapGenMakeHall_523EC0(theme, kind, width C.int) *C.nox_mapgen_room_t {
	p := intPtr(theme)
	length := nox_xxx_mapGenRandFunc2_526B00(C.int((*[3]uint32)(p)[1]), C.int((*[3]uint32)(p)[2]))
	return sub_523E30(kind, width, length)
}
