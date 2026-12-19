package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"
)

// Functions that play sounds: of engaging modifiers, the deaths of potions and imp eggs, the hits
// of objects, the pickups of ankhs, and the materials of items, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

// engageSound marks the effect (at 440) of the object a2, and plays its sound.
func engageSound(a2 C.int, flag uint8, snd int32) {
	p := intPtr(a2)
	(*[441]uint8)(p)[440] = uint8(AsObjectP(p).Field110) | flag
	nox_xxx_aud_501960(snd, (*nox_object_t)(p), 0, 0)
}

//export sub_4DFB50
func sub_4DFB50(a1, a2 C.int) { engageSound(a2, 8, 75) }

//export sub_4DFD10
func sub_4DFD10(a1, a2 C.int) { engageSound(a2, 1, 102) }

//export nox_xxx_buff_4DFD80
func nox_xxx_buff_4DFD80(a1, a2 C.int) { engageSound(a2, 4, 106) }

//export nox_xxx_checkPoisonProtectEnch_4DFDE0
func nox_xxx_checkPoisonProtectEnch_4DFDE0(a1, a2 C.int) { engageSound(a2, 2, 110) }

//export sub_4E0140
func sub_4E0140(a1, a2 C.int) { engageSound(a2, 0x20, 123) }

//export nox_xxx_diePotion_54CBB0
func nox_xxx_diePotion_54CBB0(a1 C.int) {
	nox_xxx_aud_501960(753, (*nox_object_t)(intPtr(a1)), 0, 0)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
}

//export nox_xxx_dieImpEgg_54CAE0
func nox_xxx_dieImpEgg_54CAE0(a1 C.int) C.int {
	// Plays the sound of the death, and marks the egg (at 16).
	p := intPtr(a1)
	nox_xxx_aud_501960(764, (*nox_object_t)(p), 0, 0)
	v := uint32(AsObjectP(p).ObjFlags) | 0x40
	AsObjectP(p).ObjFlags = object.Flags(v)
	return C.int(v)
}

// hitSound plays the sound of the hits of the object a1, if its last one (at 136) is older than
// the frames.
func hitSound(a1 C.int, frames uint32, snd func() int32) {
	p := intPtr(a1)
	if gameFrame() > AsObjectP(p).Field34+frames {
		AsObjectP(p).Field34 = gameFrame()
		nox_xxx_aud_501960(snd(), (*nox_object_t)(p), 0, 0)
	}
}

//export sub_4EAAA0
func sub_4EAAA0(a1 C.int) {
	hitSound(a1, 3, func() int32 { return 281 })
}

//export sub_4EAAD0
func sub_4EAAD0(a1, a2 C.int) {
	// Of the object a2 of the class 4, and the sound of the table at 700.
	if a2 != 0 && (*[9]uint8)(intPtr(a2))[8]&4 != 0 {
		hitSound(a1, 30, func() int32 { return int32(*(*uint32)(AsObjectP(intPtr(a1)).CollideData)) })
	}
}

//export sub_4F3DD0
func sub_4F3DD0(a1, a2 C.int) C.int {
	// Picks up the ankh a2 (by the player a1, of a count at 320 of its data).
	p := intPtr(a1)
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return 0
	}
	ud := AsObjectP(p).UpdateData
	(*[81]uint32)(ud)[80] = (*[81]uint32)(ud)[80] + 1
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a2)))
	nox_xxx_aud_501960(1004, (*nox_object_t)(p), 0, 0)
	return 1
}

// materialSound plays the sound (of the 3) of the class (at 8) or material (at 24) of the item p,
// for the object a1.
func materialSound(a1 C.int, p *nox_object_t, sounds [3]int32) {
	if (*[3]uint32)(unsafe.Pointer(p))[2]&0x1000 != 0 {
		nox_xxx_aud_501960(sounds[0], (*nox_object_t)(intPtr(a1)), 0, 0)
	} else if m := (*[13]uint16)(unsafe.Pointer(p))[12]; m&0x10 != 0 {
		nox_xxx_aud_501960(sounds[1], (*nox_object_t)(intPtr(a1)), 0, 0)
	} else if m&8 != 0 {
		nox_xxx_aud_501960(sounds[2], (*nox_object_t)(intPtr(a1)), 0, 0)
	}
}

//export sub_53A6C0
func sub_53A6C0(a1 C.int, item *nox_object_t) {
	if a1 != 0 && item != nil {
		materialSound(a1, item, [3]int32{830, 842, 844})
	}
}

//export sub_53AAB0
func sub_53AAB0(a1 C.int) {
	if a1 != 0 {
		materialSound(a1, (*nox_object_t)(intPtr(a1)), [3]int32{831, 843, 845})
	}
}
