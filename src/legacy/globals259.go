package legacy

import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the animations of the actions of the NPCs, the updates of the doors, the updates of
// the actions of the monsters (of their targets), the phonemes of the spells, and the next
// waypoints of the roams of the monsters, ported to Go. They keep their C names and signatures,
// for the C code (and the updates of the objects) that calls them.

//export nox_xxx_unitNPCActionToAnim_533D00
func nox_xxx_unitNPCActionToAnim_533D00(a1 C.int) *C.uchar {
	// The animation of the action of the top (the signed byte at 544, of the stack of 24 bytes at
	// 552) of the monster a1. Of the NPCs (of the flag 0x10 at 12): the animation at 2487964 (of
	// 16 bytes, all zeroed, of the low bytes of the first and the last frames at 2487973 and
	// 2487974), of the frames of the animations of the players (nox_xxx_animPlayerGetFrameRange_4F9F90,
	// 0 of the other actions): of the attacks (16 and 17), of the state of the weapons at 2056
	// (sub_4FA280, of its bits 2 and up) or of the byte at 2068; 21 of the actions 18 to 20; 1 of
	// 30; 2 of 31; 40 of 21; and of 23, 30 of the weapons 0x7FF8000, else 47. Else of the 16 bytes
	// of the animation of its action (nox_xxx_mobActionToAnimation_533790) of its animations at
	// 476, or none.
	p := intPtr(a1)
	ud := AsObjectP(p).UpdateData
	if uint8(AsObjectP(p).ObjSubClass)&0x10 == 0 {
		if t := asMonsterUpdate(ud).Field119; t != nil {
			idx := uint32(nox_xxx_mobActionToAnimation_533790(a1))
			return (*C.uchar)(unsafe.Pointer(&unsafe.Slice(&t[0], idx+1)[idx]))
		}
		return nil
	}
	var first, last C.int
	switch currentMonsterAction(ud).Action {
	case 16, 17:
		var v4 C.int
		if w := asMonsterUpdate(ud).Field514 & 0xFFFFFFFC; w != 0 {
			v4 = sub_4FA280(C.int(w))
		} else {
			v4 = C.int(uint8(asMonsterUpdate(ud).Field517))
		}
		nox_xxx_animPlayerGetFrameRange_4F9F90(int(v4), &first, &last)
	case 18, 19, 20:
		nox_xxx_animPlayerGetFrameRange_4F9F90(21, &first, &last)
	case 30:
		nox_xxx_animPlayerGetFrameRange_4F9F90(1, &first, &last)
	case 31:
		nox_xxx_animPlayerGetFrameRange_4F9F90(2, &first, &last)
	case 21:
		nox_xxx_animPlayerGetFrameRange_4F9F90(40, &first, &last)
	case 23:
		if asMonsterUpdate(ud).Field514&0x7FF8000 != 0 {
			nox_xxx_animPlayerGetFrameRange_4F9F90(30, &first, &last)
		} else {
			nox_xxx_animPlayerGetFrameRange_4F9F90(47, &first, &last)
		}
	}
	*memmap.PtrUint32(0x5D4594, 2487968) = 0
	*memmap.PtrUint32(0x5D4594, 2487964) = 0
	*memmap.PtrUint32(0x5D4594, 2487972) = 0
	*memmap.PtrUint32(0x5D4594, 2487976) = 0
	*memmap.PtrUint8(0x5D4594, 2487973) = uint8(first)
	*memmap.PtrUint8(0x5D4594, 2487974) = uint8(last)
	return (*C.uchar)(memmap.PtrOff(0x5D4594, 2487964))
}

//export nox_xxx_updateDoor_53AC50
func nox_xxx_updateDoor_53AC50(a1 C.int) C.char {
	// Updates the door a1, of its data (of its states at 4, 8 and 12: the closed one, the current
	// one and the target one; and of the frame of the start of its move at 44). Of the closed door
	// opening: of its sound of the open (of its subclass at 12: 245 or 241 of the flag 4, of the
	// flag 8 of the byte at 24; 247 of the flag 1; 1014 of the flag 0x1000; else 237). Of the door
	// closing: of its sound of the close (246 or 243, 248, 1015 or 239), and its remove from the
	// updatable objects. Then of a new target, its sync and its current state set to it; and of the
	// flag 0x1000000 at 16, past half a second (of the frames, unsigned, of half the rate, signed)
	// and not closed, its turn (sub_548860) by 2 of a target 16 states or more after the closed
	// one (modulo 32), else by -2, and its add to the objects of collides or updates. It is the low
	// byte of the target, or of that add.
	p := intPtr(a1)
	obj := (*nox_object_t)(p)
	ud := AsObjectP(p).UpdateData
	v2, v3 := (*server.DoorUpdateData)(ud).InitialAngle, (*server.DoorUpdateData)(ud).TargetAngle
	if v2 == v3 {
		if (*server.DoorUpdateData)(ud).Angle != v3 {
			v4 := uint32(AsObjectP(p).ObjSubClass)
			switch {
			case v4&4 != 0:
				if uint8(AsObjectP(p).Material)&8 != 0 {
					nox_xxx_aud_501960(245, obj, 0, 0)
				} else {
					nox_xxx_aud_501960(241, obj, 0, 0)
				}
			case v4&1 != 0:
				nox_xxx_aud_501960(247, obj, 0, 0)
			case v4&0x1000 != 0:
				nox_xxx_aud_501960(1014, obj, 0, 0)
			default:
				nox_xxx_aud_501960(237, obj, 0, 0)
			}
		}
	} else if (*server.DoorUpdateData)(ud).Angle == v3 {
		v5 := uint32(AsObjectP(p).ObjSubClass)
		switch {
		case v5&4 != 0:
			if uint8(AsObjectP(p).Material)&8 != 0 {
				nox_xxx_aud_501960(246, obj, 0, 0)
			} else {
				nox_xxx_aud_501960(243, obj, 0, 0)
			}
		case v5&1 != 0:
			nox_xxx_aud_501960(248, obj, 0, 0)
		case v5&0x1000 != 0:
			nox_xxx_aud_501960(1015, obj, 0, 0)
		default:
			nox_xxx_aud_501960(239, obj, 0, 0)
		}
		nox_xxx_unitRemoveFromUpdatable_4DA920(obj)
	}
	v6 := (*server.DoorUpdateData)(ud).Angle
	if (*server.DoorUpdateData)(ud).InitialAngle != v6 {
		nox_xxx_unitNeedSync_4E44F0(obj)
		v6 = (*server.DoorUpdateData)(ud).Angle
		(*server.DoorUpdateData)(ud).InitialAngle = v6
	}
	if uint32(AsObjectP(p).ObjFlags)&0x1000000 != 0 && gameFrame()-(*server.DoorUpdateData)(ud).Field44 > uint32(int32(gameFPS())>>1) {
		if v7 := (*server.DoorUpdateData)(ud).TargetAngle; v6 != v7 {
			d := int32(v6 - v7)
			if d < 0 {
				d += 0x20
			}
			if d >= 16 {
				sub_548860(a1, 2)
			} else {
				sub_548860(a1, -2)
			}
			return nox_xxx_unitHasCollideOrUpdateFn_537610(obj)
		}
	}
	return C.char(v6)
}

//export nox_xxx_mobAction_50A910
func nox_xxx_mobAction_50A910(a1p *nox_object_t) C.int {
	// Updates the targets of the actions of the stack of the monster a1p (of 24 bytes at 552, from
	// the top, the signed byte at 544, to the bottom; none of a top below 0, which is the result,
	// else 0). It first clears the object at 1216 of the flags 0x8020 (at 16). Of each action: its
	// arguments of objects (of the table at 230388 of the counts and the kinds of the arguments of
	// the actions, of 8 bytes from 4; of a count of 0 none, of a negative count the first only)
	// cleared of the destroyed ones (sub_509FF0); then its position (at 4 and 8) set to the one (at
	// 56 and 60) of its target at 12, of the actions 3; of 7 and 8, of the target seen
	// (nox_xxx_unitCanInteractWith_5370E0) or of an action 3 of the stack, else its target
	// cleared; of 0xF, of the enemy at 1196; and of 0x11, of the target seen.
	a1 := unsafe.Pointer(a1p)
	ud := AsObjectP(a1).UpdateData
	if v2 := asMonsterUpdate(ud).Field304; v2 != 0 && uint32(AsObjectP(intPtr(C.int(v2))).ObjFlags)&0x8020 != 0 {
		asMonsterUpdate(ud).Field304 = 0
	}
	top := C.int(int8(uint8(asMonsterUpdate(ud).AIStackInd)))
	if top < 0 {
		return top
	}
	pos := func(act *server.AIStackItem, t uint32) {
		act.Args[0] = uintptr(math.Float32bits(AsObjectP(intPtr(C.int(t))).PosVec.X))
		act.Args[1] = uintptr(math.Float32bits(AsObjectP(intPtr(C.int(t))).PosVec.Y))
	}
	type actionArg259 struct {
		Val, Pad uint32
	}
	mud := (*server.MonsterUpdateData)(ud)
	for i := top; i >= 0; i-- {
		act := &mud.AIStack[i]
		if cnt := memmap.Int32(0x587000, uintptr(230388+16*act.Action)); cnt != 0 {
			n := cnt
			if n < 1 {
				n = 1
			}
			args := unsafe.Slice((*actionArg259)(unsafe.Pointer(&act.Args[0])), int(n))
			for v5 := uint32(0); ; {
				if memmap.Uint32(0x587000, uintptr(230392+4*(v5+4*act.Action))) == 1 && args[v5].Val != 0 {
					sub_509FF0(C.int(uintptr(unsafe.Pointer(&args[v5].Val))))
				}
				v5++
				if int32(v5) >= memmap.Int32(0x587000, uintptr(230388+16*act.Action)) {
					break
				}
			}
		}
		switch act.Action {
		case 3:
			if t := uint32(act.Args[2]); t != 0 {
				pos(act, t)
			}
		case 7, 8:
			if t := uint32(act.Args[2]); t != 0 {
				if nox_xxx_unitCanInteractWith_5370E0(a1p, (*nox_object_t)(intPtr(C.int(t))), 0) != 0 ||
					nox_xxx_checkMobAction_50A0D0(a1p, 3) != 0 {
					pos(act, uint32(act.Args[2]))
				} else {
					act.Args[2] = 0
				}
			}
		case 0xF:
			if t := uint32(uintptr(unsafe.Pointer(asMonsterUpdate(ud).CurrentEnemy))); t != 0 {
				pos(act, t)
			}
		case 0x11:
			if t := uint32(act.Args[2]); t != 0 && nox_xxx_unitCanInteractWith_5370E0(a1p, (*nox_object_t)(intPtr(C.int(t))), 0) != 0 {
				pos(act, uint32(act.Args[2]))
			}
		}
	}
	return 0
}

// phoneme4FE1C0 is the phoneme of the gesture a2 (0 to 3 and 5 to 8, else 0): of 186 to 193, or of
// 194 to 201 for the second set.
func phoneme4FE1C0(a2 C.char, second bool) C.int {
	var v C.int
	switch a2 {
	case 0:
		v = 193
	case 1:
		v = 186
	case 2:
		v = 187
	case 3:
		v = 192
	case 5:
		v = 188
	case 6:
		v = 191
	case 7:
		v = 190
	case 8:
		v = 189
	default:
		return 0
	}
	if second {
		v += 8
	}
	return v
}

//export nox_xxx_spellGetPhoneme_4FE1C0
func nox_xxx_spellGetPhoneme_4FE1C0(a1 C.int, a2 C.char) C.int {
	// The phoneme of the gesture a2 of the caster of the net code a1: of the first set, of a
	// caster of no flag 4 of its class (of its object on the host, of the byte at 8 objects past it,
	// of the pointer arithmetic of the C code; else of its drawable, at 112); else of its player
	// (none for none), of the second set of the byte at 2252.
	if nox_common_gameFlags_check_40A5C0(1) {
		type objStride259 struct {
			Data [unsafe.Sizeof(nox_object_t{})]byte
		}
		obj := unsafe.Pointer(nox_server_getObjectFromNetCode_4ECCB0(a1))
		if unsafe.Slice((*objStride259)(obj), 9)[8].Data[0]&4 == 0 {
			return phoneme4FE1C0(a2, false)
		}
	} else if uint32(AsDrawableP(unsafe.Pointer(nox_xxx_netSpriteByCodeDynamic_45A6F0(int(a1)))).ObjClass)&4 == 0 {
		return phoneme4FE1C0(a2, false)
	}
	pl := unsafe.Pointer(nox_common_playerInfoGetByID_417040(int(a1)))
	if pl == nil {
		return 0
	}
	return phoneme4FE1C0(a2, AsPlayerP(pl).Info().IsFemale())
}

//export sub_545C60
func sub_545C60(a1, a2 C.int, a3 C.uchar) C.int {
	// The next waypoint of the roam of the monster (of its data a1: of the ring of its 16 last
	// waypoints at 300, and its index at 364) from the waypoint a2 (of its links at 92, of 8 bytes,
	// and their count at 476, of 32 at most): a random one (nox_common_randomInt_415FA0) of its
	// links of the flags a3 (sub_547EE0) not in the ring; else the first of the ring after its index
	// (of the 16 slots from the next one, wrapping at 16) linked to a2 and of the flags a3; else 0.
	p, wp := intPtr(a1), intPtr(a2)
	if asWaypoint(wp).PointsCnt != 0 {
		var cands [32]C.int
		n := 0
		for i := 0; i < int(asWaypoint(wp).PointsCnt); i++ {
			v6 := C.int(uint32(uintptr(unsafe.Pointer(asWaypoint(wp).Points[i].Waypoint))))
			if sub_547EE0(v6, a3) == 0 {
				continue
			}
			k := 0
			for k < 16 && uint32(v6) != monsterWaypoints(p)[k] {
				k++
			}
			if k == 16 {
				cands[n] = v6
				n++
			}
		}
		if n != 0 {
			return cands[nox_common_randomInt_415FA0(0, n-1)]
		}
	}
	for v9 := int32(0); v9 < 16; v9++ {
		v10 := int32(asMonsterUpdate(p).Field91)
		v11 := v10 + v9 + 1
		if v11 >= 16 {
			v11 = v10 + v9 - 15
		}
		// The native code wraps only once. An out-of-range cursor
		// can select a neighboring word in the update block.
		v12 := unsafe.Slice((*uint32)(p), unsafe.Sizeof(*asMonsterUpdate(p))/4)[75+v11]
		if v12 == 0 {
			continue
		}
		v14 := int32(asWaypoint(wp).PointsCnt)
		v13 := int32(0)
		for v13 < v14 && v12 != uint32(uintptr(unsafe.Pointer(asWaypoint(wp).Points[int(v13)].Waypoint))) {
			v13++
		}
		if v13 != v14 && sub_547EE0(C.int(v12), a3) != 0 {
			return C.int(v12)
		}
	}
	return 0
}
