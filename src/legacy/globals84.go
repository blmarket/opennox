package legacy

/*
#include <stddef.h>
#include <stdlib.h>
#include <string.h>
#include "nox_wchar.h"
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that fit summons in a grid, set the modes of teams of the client, find drawables in
// tables, and send teams, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

// summonSize is the columns and rows of the summons of the size a2 (of 1, 2 and 4, or else a2 by
// a2).
func summonSize(a2 int32) (cols, rows int32) {
	switch a2 {
	case 1:
		return 1, 1
	case 2:
		return 1, 2
	case 4:
		return 2, 2
	}
	return a2, a2
}

// summonCell is the offset of the cell (row, col) of the grid (of 2 words a column) at 1321180.
func summonCell(row, col int32) uintptr {
	return uintptr(int32(1321180) + 4*(row+2*col))
}

//export sub_4C30C0
func sub_4C30C0(a1 *C.int, a2 C.int) C.int {
	// Whether the cells (of the size a2) at the cell a1 (of a column and a row) are free; the C
	// code checks the first column of them, for every row.
	cols, rows := summonSize(int32(a2))
	p := unsafe.Slice(a1, 2)
	v4 := int32(p[1])
	v5 := v4 + rows
	if v4 >= v5 {
		return 1
	}
	v6 := int32(p[0])
	v7 := v6 + cols
	for {
		v8 := int32(p[0])
		if v6 < v7 {
			free := false
			for off := summonCell(v4, v6); memmap.Uint32(0x5D4594, off) == 0; off += 8 {
				v8++
				if v8 >= v7 {
					free = true
					break
				}
			}
			if !free {
				return 0
			}
		}
		v4++
		if v4 >= v5 {
			return 1
		}
	}
}

//export sub_4C3030
func sub_4C3030(a1 *C.int, a2, a3 C.int) C.int {
	// Sets the cells (of the size a2) at the cell a1 to a3.
	cols, rows := summonSize(int32(a2))
	p := unsafe.Slice(a1, 2)
	res := rows
	v5 := int32(p[1])
	if v5 < v5+rows {
		for {
			v6 := int32(p[0])
			if int32(p[0]) < int32(p[0])+cols {
				for off := summonCell(v5, v6); ; off += 8 {
					*memmap.PtrUint32(0x5D4594, off) = uint32(a3)
					v6++
					if v6 >= cols+int32(p[0]) {
						break
					}
				}
			}
			v5++
			res = int32(p[1]) + rows
			if v5 >= res {
				break
			}
		}
	}
	return C.int(res)
}

//export sub_4C2FD0
func sub_4C2FD0(a1 C.int) C.int {
	// Fits the summon a1 (of a size at 20) in the first of the 4 cells (of 8 bytes, at 184456) of
	// it, and sets them to it (at 12); or the size.
	p := intPtr(a1)
	cell := &(*struct {
		_    [12]byte
		Cell [2]C.int
	})(p).Cell[0]
	for i := 0; ; {
		size := (*[21]uint8)(p)[20]
		(*[5]uint32)(p)[3] = memmap.Uint32(0x587000, uintptr(184456+8*i))
		(*[5]uint32)(p)[4] = memmap.Uint32(0x587000, uintptr(184460+8*i))
		if sub_4C30C0(cell, C.int(size)) != 0 {
			break
		}
		res := (*[21]uint8)(p)[20]
		i += int(res)
		if i >= 4 {
			return C.int(res)
		}
	}
	return sub_4C3030(cell, C.int((*[21]uint8)(p)[20]), a1)
}

//export sub_4705F0
func sub_4705F0(a1, a2 C.char, a3 C.short) C.char {
	// Sets the modes of the teams (at 1090128 for a2 of 1, at 1090130 for 2): 0 for a1 of 0 and 2,
	// a3 for 1.
	var off uintptr
	switch a2 {
	case 1:
		off = 1090128
	case 2:
		off = 1090130
	default:
		return a2
	}
	switch a1 {
	case 0, 2:
		*memmap.PtrUint16(0x5D4594, off) = 0
	case 1:
		*memmap.PtrUint16(0x5D4594, off) = uint16(a3)
		if a2 == 1 {
			return C.char(a3)
		}
	}
	return a1
}

//export sub_49C520
func sub_49C520(a1p *nox_drawable) C.int {
	// Whether the drawable is of the 96 at 1303924, or of the ones (of their count at 1304308) at
	// 1303540.
	a1 := uint32(uintptr(unsafe.Pointer(a1p)))
	for off := uintptr(1303924); off < 1304308; off += 4 {
		if memmap.Uint32(0x5D4594, off) == a1 {
			return 1
		}
	}
	for i := int32(0); i < memmap.Int32(0x5D4594, 1304308); i++ {
		if memmap.Uint32(0x5D4594, uintptr(1303540+4*i)) == a1 {
			return 1
		}
	}
	return 0
}

//export sub_4197C0
func sub_4197C0(a1 *C.wchar2_t, a2 C.int) {
	// Sends the team a1 (of its name, and fields at 52) to the player a2.
	if a1 == nil {
		return
	}
	p := unsafe.Pointer(a1)
	n := uint8(C.nox_wcslen(a1))
	size := 2*int(n) + 18
	buf := C.calloc(1, C.size_t(size))
	*(*uint16)(buf) = 196
	binary.LittleEndian.PutUint32((*[6]byte)(buf)[2:], uint32(uint8(asTeamP(p).IDVal)))
	binary.LittleEndian.PutUint32((*[10]byte)(buf)[6:], (*[16]uint32)(p)[15])
	binary.LittleEndian.PutUint32((*[14]byte)(buf)[10:], uint32(asTeamP(p).Lessons))
	(*[18]uint8)(buf)[14] = uint8(bool2int(bool(nox_common_gameFlags_check_40A5C0(512))))
	(*[18]uint8)(buf)[15] = n
	(*[18]uint8)(buf)[16] = (*[57]uint8)(p)[56]
	(*[18]uint8)(buf)[17] = (*[69]uint8)(p)[68]
	copy(unsafe.Slice((*byte)(buf), size)[18:], unsafe.Slice((*byte)(p), 2*int(n)))
	nox_xxx_netSendPacket1_4E5390(a2, C.int(uintptr(buf)), C.int(size), 0, 1)
	C.free(buf)
}
