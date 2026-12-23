package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_251720;
extern uint32_t dword_5d4594_816368;
extern uint32_t dword_5d4594_816372;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the pushes of the levels of the musics and the pops of their musics, the ends of
// the pauses of the musics of the game, and the enables of the spells by their masks and the
// checks of the spells of the flag 8, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export sub_4137E0
func sub_4137E0() {
	// Ends the pause of the musics of the pause of the game (the flag at 251720), if any.
	if C.dword_5d4594_251720 != 0 {
		C.dword_5d4594_251720 = 0
		sub_43DBE0()
	}
}

//export sub_43DAD0
func sub_43DAD0() {
	// Pops the music (of 16 bytes) at the top of the current stack (of 6, at 815772, of the stacks
	// of the levels at 816372) of its depth at 816368 (of none as unsigned, as in C) as the next
	// music, and empties the stack.
	if C.dword_5d4594_816368 != 0 {
		C.dword_5d4594_816368--
		off := 815772 + 16*(uint32(C.dword_5d4594_816368)+6*uint32(C.dword_5d4594_816372))
		sub_43D9E0(memmap.PtrOff(0x5D4594, uintptr(off)))
	}
	C.dword_5d4594_816368 = 0
}

//export sub_43DB60
func sub_43DB60() C.int {
	// Pushes the current music on the current stack, and pushes the level (at 816372, of 3 at most
	// as a signed int) of the depth of the stack (stored at 816076 + 4 of the level, and emptied).
	// The new level, or 3.
	if int32(C.dword_5d4594_816372) < 3 {
		sub_43DA80()
		v1 := uint32(C.dword_5d4594_816372)
		v2 := uint32(C.dword_5d4594_816368)
		C.dword_5d4594_816368 = 0
		*memmap.PtrUint32(0x5D4594, uintptr(816076+4*v1)) = v2
		C.dword_5d4594_816372 = C.uint32_t(v1 + 1)
		return C.int(v1 + 1)
	}
	C.dword_5d4594_816372 = 3
	return 3
}

//export sub_4540E0
func sub_4540E0(a1 C.int) C.int {
	// Enables the spells 1 to 136 of their bits set in the mask a1, and disables the others.
	// Whether the spell 136 is known (of its enable or disable).
	var result C.int
	for v1 := 1; v1 < 137; v1++ {
		if sub_454000(a1, C.int(v1)) != 0 {
			result = C.int(bool2int(bool(nox_xxx_spellEnable_424B90(v1))))
		} else {
			result = C.int(bool2int(bool(nox_xxx_spellDisable_424BB0(v1))))
		}
	}
	return result
}

type spellSlot182 struct {
	Spell int32  // 0, 0
	_     uint32 // 1, 4
}

var _ = [1]struct{}{}[8-unsafe.Sizeof(spellSlot182{})]

//export sub_45F890
func sub_45F890() C.int {
	// Whether one of the 3 spells (of 8 bytes, of their indexes not none) at the pointer at
	// 1048144 has the flag 8.
	slots := unsafe.Slice((*spellSlot182)(intPtr(C.int(memmap.Uint32(0x5D4594, 1048144)))), 3)
	for v1 := range slots {
		if ind := slots[v1].Spell; ind != 0 && nox_xxx_spellFlags_424A70(int(ind))&8 == 8 {
			return 1
		}
	}
	return 0
}
