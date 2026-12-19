package legacy

/*
#include <stdint.h>
#include <stddef.h>
#include <stdlib.h>
#include <string.h>
#include <stdio.h>
extern uint32_t dword_5d4594_2487672;
extern uint32_t dword_5d4594_2487676;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the starts of the blocks of the shields of the monsters, the skips of the scripts
// of the generation of the maps in their files, and the tables of the names of the prefabs, ported
// to Go. They keep their C names and signatures, for the C code that calls them.

// seekCur is SEEK_CUR of the C code (of stdio.h, which defs.h does not include), for
// nox_binfile_fseek_409050.
const seekCur = 1

func monsterAIStackAt(ud *server.MonsterUpdateData, idx int) unsafe.Pointer {
	if idx >= 0 {
		return unsafe.Pointer(&ud.AIStack[idx])
	}
	// Legacy C code indexes AIStack[-1] when AIStackInd == -1 (offset 528 = 552 - 24).
	return unsafe.Pointer(&(*[unsafe.Sizeof(*ud)]byte)(unsafe.Pointer(ud))[int(unsafe.Offsetof(ud.AIStack))+idx*int(unsafe.Sizeof(ud.AIStack[0]))])
}

//export nox_xxx_monsterShieldBlockStart_532070
func nox_xxx_monsterShieldBlockStart_532070(a1 C.int) C.char {
	// The update of the block of the shield of the monster a1, of the action of the top of its
	// stack (of the signed index at 544 of its data): of the end of the block at 4 of the action,
	// set to half a second (of the rate) past the frame for a missile its shield blocks. Past the
	// end it pops the action, and pushes the finish of the block (22) of the monsters of no bit
	// 0x10 of the subclass (at 12). Its result is the low byte of the end, of the subclass, or of
	// the pushed action.
	p := intPtr(a1)
	ud := (*server.MonsterUpdateData)(AsObjectP(p).UpdateData)
	v1 := monsterAIStackAt(ud, int(ud.AIStackInd))
	if nox_xxx_monsterTestBlockShield_533E70((*nox_object_t)(p)) != 0 {
		(*[2]uint32)(v1)[1] = gameFrame() + (gameFPS() >> 1)
	}
	v2 := (*[2]uint32)(v1)[1]
	if gameFrame() <= v2 {
		return C.char(v2)
	}
	nox_xxx_monsterPopAction_50A160((*nox_object_t)(p))
	res := uint8(AsObjectP(p).ObjSubClass)
	if res&0x10 == 0 {
		res = uint8(uintptr(pushAction(p, 22, "nox_xxx_monsterShieldBlockStart_532070")))
	}
	return C.char(res)
}

//export nox_xxx_mapgenMakeScript_502790
func nox_xxx_mapgenMakeScript_502790(a1 *C.FILE, a2 *C.char) C.int {
	// Skips a script of the generation of the maps in the file a1: its name (of its length first,
	// of 1024 bytes at most), its 4 bytes (read to a2), its count of the functions (the result),
	// and the functions: of their indexes (of the table of 268 bytes at 218640 of their counts
	// of the arguments and the types at 8 of 8 bytes), a byte after them, and their arguments (of
	// 4 bytes for the types 0 and 3 to 6, of 8 for 1, of a byte of the length and the bytes for 2
	// and 7, and of none for the others). (The reads that fail keep the values before, as the
	// variables of the stack of the C code.)
	var (
		v8, v7 int32
		v6, v9 uint8
		v10    [1024]byte
	)
	nox_binfile_fread_408E40((*C.char)(unsafe.Pointer(&v8)), 4, 1, a1)
	nox_binfile_fread_408E40((*C.char)(unsafe.Pointer(&v10[0])), 1, int(v8), a1)
	nox_binfile_fread_408E40(a2, 4, 1, a1)
	nox_binfile_fread_408E40((*C.char)(unsafe.Pointer(&v7)), 4, 1, a1)
	for i := int32(0); i < v7; i++ {
		nox_binfile_fread_408E40((*C.char)(unsafe.Pointer(&v6)), 1, 1, a1)
		nox_binfile_fseek_409050(a1, 1, seekCur)
		v5 := 268 * uintptr(v6)
		for v4 := uintptr(0); v4 < uintptr(memmap.Uint8(0x587000, 218640+v5)); v4++ {
			switch memmap.Uint32(0x587000, 218648+8*v4+v5) {
			case 0, 3, 4, 5, 6:
				nox_binfile_fseek_409050(a1, 4, seekCur)
			case 1:
				nox_binfile_fseek_409050(a1, 8, seekCur)
			case 2, 7:
				nox_binfile_fread_408E40((*C.char)(unsafe.Pointer(&v9)), 1, 1, a1)
				nox_binfile_fseek_409050(a1, int(v9), seekCur)
			}
		}
	}
	return C.int(v7)
}

//export sub_526950
func sub_526950() *C.char {
	// Makes the table of the names of the prefabs (at 2487672, of their count at 2487676; of 64
	// bytes: the names and their flags at 60) of the names of sub_5029F0 (of the count of
	// sub_502A20): of the bits of the flags of the letters (at 255032) in the third part of "-" of
	// the names (of strtok). Its result is the count as a pointer, the table of a count of none,
	// or nil for a table not allocated (of a count of none then).
	v0 := sub_502A20()
	C.dword_5d4594_2487676 = C.uint32_t(v0)
	result := C.calloc(C.size_t(v0), 64)
	C.dword_5d4594_2487672 = C.uint32_t(uintptr(result))
	if result == nil {
		C.dword_5d4594_2487676 = 0
		return nil
	}
	// (The count of the check of the C code is unsigned: of the negative ones, the allocs fail.)
	if C.dword_5d4594_2487676 == 0 {
		return (*C.char)(result)
	}
	// (The name is copied to a buffer of C memory for strtok, which keeps its place in it, as in
	// the buffer of the stack of the C code.)
	buf, free := alloc.New([256]C.char{})
	defer free()
	v8 := &buf[0]
	sep := internCStr("-")
	// (The C code reads the table at 2487672 again for the copies of the names and the entries past
	// the first: of the table allocated, which the loop does not change.)
	type prefabEntry248 struct {
		Name  [60]C.char
		Flags uint32
	}
	ents := unsafe.Slice((*prefabEntry248)(result), int(v0))
	for v7 := int32(0); ; {
		ent := &ents[v7]
		C.strcpy(v8, (*C.char)(intPtr(sub_5029F0(C.int(v7)))))
		C.strcpy(&ent.Name[0], v8)
		C.strtok(v8, sep)
		C.strtok(nil, sep)
		if v4 := C.strtok(nil, sep); v4 != nil {
			for v5 := uintptr(0); memmap.Uint8(0x587000, 255032+v5) != 0; v5++ {
				if C.strchr(v4, C.int(C.char(memmap.Uint8(0x587000, 255032+v5)))) != nil {
					ent.Flags |= 1 << v5
				}
			}
		}
		v7++
		if v7 >= int32(C.dword_5d4594_2487676) {
			return (*C.char)(unsafe.Pointer(uintptr(v7))) //pointeraudit:ignore The C return type carries the prefab count.
		}
	}
}
