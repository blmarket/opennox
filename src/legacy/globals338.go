package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_2.h"
#include "GAME4_3.h"

static inline uintptr_t g338_xfer_trigger(void) { return (uintptr_t)nox_xxx_unitTriggerXfer_4F4E50; }
static inline uintptr_t g338_xfer_monster(void) { return (uintptr_t)nox_xxx_XFerMonster_528DB0; }
static inline uintptr_t g338_xfer_hole(void) { return (uintptr_t)nox_xxx_XFerHole_4F51D0; }
static inline uintptr_t g338_xfer_mongen(void) { return (uintptr_t)nox_xxx_XFerMonsterGen_4F7130; }

static inline void g338_call_death_cb(void* fn, uint32_t* a1) {
	((void (*)(uint32_t*))fn)(a1);
}

static inline uint32_t g338_get_3835348(void) { extern uint32_t dword_5d4594_3835348; return dword_5d4594_3835348; }
static inline void g338_set_3835352(uint32_t v) { extern uint32_t dword_5d4594_3835352; dword_5d4594_3835352 = v; }
static inline uint32_t g338_get_3835356(void) { extern uint32_t dword_5d4594_3835356; return dword_5d4594_3835356; }
static inline uint32_t g338_get_3835360(void) { extern uint32_t dword_5d4594_3835360; return dword_5d4594_3835360; }
static inline int32_t g338_get_2487248(void) { extern uint32_t dword_5d4594_2487248; return (int32_t)dword_5d4594_2487248; }
static inline void g338_set_2487248(uint32_t v) { extern uint32_t dword_5d4594_2487248; dword_5d4594_2487248 = v; }
static inline uintptr_t g338_get_2650668_row(int idx) {
	extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
	return (uintptr_t)ptr_5D4594_2650668[idx];
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func g338RenameCb(v4 unsafe.Pointer, ev int, a1, a2, a3 C.int) {
	s := nox_script_objCallbackName_508CB0((*nox_object_t)(v4), ev)
	if s != nil && C.strlen(s) != 0 {
		ns := sub_5435C0(C.int(uintptr(unsafe.Pointer(s))), a1, a2, a3)
		sub_509120((*C.uint32_t)(v4), C.int(ev), ns)
	}
}

//export sub_542BF0
func sub_542BF0(a1, a2, a3 C.int) *C.char {
	xTrig := uintptr(C.g338_xfer_trigger())
	xMon := uintptr(C.g338_xfer_monster())
	xHole := uintptr(C.g338_xfer_hole())
	xGen := uintptr(C.g338_xfer_mongen())

	for v3 := sub_5049D0(); v3 != nil; v3 = unsafe.Pointer(uintptr(uint32(sub_5049E0(C.int(uintptr(v3)))))) {
		v4 := unsafe.Pointer(uintptr(*(*uint32)(v3)))
		if uint32(AsObjectP(v4).ObjFlags)&0x80000000 != 0 {
			if nm := uintptr(uint32(uintptr(AsObjectP(v4).IDPtr))); nm != 0 {
				v5 := sub_543620(C.int(nm), a1)
				v6 := C.realloc(unsafe.Pointer(nm), C.strlen(v5)+1)
				*(*uint32)(v4) = uint32(uintptr(v6))
				C.strcpy((*C.char)(v6), v5)
			}
			g338RenameCb(v4, 14, a1, a2, a3)
			v10 := nox_xxx_getUnitName_4E39D0((*nox_object_t)(v4))
			v11 := uintptr(nox_objectTypeGetXfer(v10))
			switch v11 {
			case xTrig:
				g338RenameCb(v4, 1, a1, a2, a3)
				g338RenameCb(v4, 2, a1, a2, a3)
				g338RenameCb(v4, 0, a1, a2, a3)
			case xMon:
				for _, ev := range []int{3, 5, 4, 6, 7, 8, 9, 10, 11} {
					g338RenameCb(v4, ev, a1, a2, a3)
				}
			case xHole:
				g338RenameCb(v4, 12, a1, a2, a3)
			case xGen:
				for _, ev := range []int{15, 16, 18, 17} {
					g338RenameCb(v4, ev, a1, a2, a3)
				}
			}
			AsObjectP(v4).ObjFlags = object.Flags(uint32(AsObjectP(v4).ObjFlags) & 0x7FFFFFFF)
		}
	}
	var res unsafe.Pointer
	for wp := nox_xxx_waypointGetList_579860(); wp != nil; wp = (*nox_waypoint_t)(unsafe.Pointer(uintptr(uint32(nox_xxx_waypointNext_579870(C.int(uintptr(unsafe.Pointer(wp)))))))) {
		p := unsafe.Pointer(wp)
		w := asWaypoint(p)
		if int32(w.Flags) < 0 {
			namePtr := &wp.name[0]
			if C.strlen(namePtr) > 0 {
				C.strcpy(namePtr, sub_543620(C.int(uintptr(unsafe.Pointer(namePtr))), a1))
			}
			w.Flags &^= 0x80000000
		}
		res = p
	}
	_ = res
	return nil
}

//export sub_5435C0
func sub_5435C0(a1, a2, a3, a4 C.int) *C.char {
	buf := memmap.PtrOff(0x5D4594, 2489164)
	copy(unsafe.Slice((*byte)(buf), 32), "ERROR_NAME_TOO_LONG!\x00")
	return (*C.char)(buf)
}

//export sub_543620
func sub_543620(a1, a2 C.int) *C.char {
	buf := memmap.PtrOff(0x5D4594, 2489164)
	copy(unsafe.Slice((*byte)(buf), 32), "ERROR_NAME_TOO_LONG!\x00")
	return (*C.char)(buf)
}

//export sub_543680
func sub_543680(a1 *C.float) C.int {
	if C.g338_get_3835356() == 255 {
		return 1
	}
	a2, freeA2 := alloc.New(C.float2{})
	defer freeA2()
	res := nox_xxx_mapGenFixCoords_4D3D90((*C.float2)(unsafe.Pointer(a1)), a2)
	if res != 0 {
		tile, freeV4 := alloc.New(tilePlacement{})
		defer freeV4()
		v3, freeV3 := alloc.New(C.int2{})
		defer freeV3()
		tile.Image = memmap.Uint32(0x973F18, 35912)
		C.g338_set_3835352(1)
		tile.Variation = uint32(C.g338_get_3835348())
		tile.Field24 = uint32(C.g338_get_3835356())
		tile.Field28 = uint32(C.g338_get_3835360())
		v3.field_0 = C.int(int64(a2.field_0))
		v3.field_4 = C.int(int64(a2.field_4))
		res = sub_5437E0(&v3.field_0, C.int(uintptr(unsafe.Pointer(tile))), 46)
		C.g338_set_3835352(0)
	}
	return res
}

//export sub_5437E0
func sub_5437E0(a1 *C.int, a2, a3 C.int) C.int {
	pt := (*C.int2)(unsafe.Pointer(a1))
	v3 := float64(int32(pt.field_0)) + 11.5
	v6 := float64(int32(pt.field_4)) + 11.5
	v5 := int32(int64(v3 * 0.021739131))
	v7 := int32(int64(v6 * 0.021739131))
	v8 := int32(int64(v3)) % 46
	*memmap.PtrUint32(0x973F18, 22200) = 0
	v9 := int32(int64(float32(v6))) % 46
	C.g338_set_2487248(0)

	var v11 C.int
	if v5 <= 0 || v5 >= 127 || v7 <= 0 || v7 >= 127 {
		v11 = a3
	} else if v8 <= v9 {
		if int32(a3)-v8 <= v9 {
			row := uintptr(C.g338_get_2650668_row(C.int(v5)))
			v11 = unsafe.Slice((*C.obj_5D4594_2650668_t)(unsafe.Pointer(row)), v7+1)[v7].field_6
			sub_51DD50(C.int(v5), C.int(v7), 2, v11)
		} else {
			v13 := v5 - 1
			row := uintptr(C.g338_get_2650668_row(C.int(v13)))
			v11 = unsafe.Slice((*C.obj_5D4594_2650668_t)(unsafe.Pointer(row)), v7+1)[v7].field_1
			sub_51DD50(C.int(v13), C.int(v7), 1, v11)
		}
	} else if int32(a3)-v8 <= v9 {
		row := uintptr(C.g338_get_2650668_row(C.int(v5)))
		v11 = unsafe.Slice((*C.obj_5D4594_2650668_t)(unsafe.Pointer(row)), v7+1)[v7].field_1
		sub_51DD50(C.int(v5), C.int(v7), 1, v11)
	} else {
		row := uintptr(C.g338_get_2650668_row(C.int(v5)))
		v11 = unsafe.Slice((*C.obj_5D4594_2650668_t)(unsafe.Pointer(row)), v7+1)[v7-1].field_6
		sub_51DD50(C.int(v5), C.int(v7-1), 2, v11)
	}

	for v16 := int32(0); v16 < int32(C.g338_get_2487248()); v16++ {
		off := uintptr(16204 + 12*v16)
		v19 := C.int(memmap.Int32(0x973F18, off-4))
		v20 := C.int(memmap.Int32(0x973F18, off))
		v18 := memmap.Int32(0x973F18, off+4)
		if v18&2 != 0 {
			sub_51DD50(v19, v20, 1, v11)
			sub_51DD50(v19, v20+1, 1, v11)
			sub_51DD50(v19-1, v20, 1, v11)
			sub_51DD50(v19-1, v20+1, 1, v11)
		} else if v18&1 != 0 {
			sub_51DD50(v19+1, v20, 2, v11)
			sub_51DD50(v19+1, v20-1, 2, v11)
			sub_51DD50(v19, v20, 2, v11)
			sub_51DD50(v19, v20-1, 2, v11)
		}
	}

	o1, freeO1 := alloc.New(C.uint32_t(0))
	defer freeO1()
	o2, freeO2 := alloc.New(C.uint32_t(0))
	defer freeO2()
	o3, freeO3 := alloc.New(C.uint32_t(0))
	defer freeO3()
	for sub_51DE30(o1, o2, o3) != 0 {
		x := C.int(*o1)
		y := C.int(*o2)
		f := uint32(*o3)
		if f&2 != 0 {
			sub_543BC0(x, y, 1, v11, a2, 1)
			sub_543BC0(x, y+1, 1, v11, a2, 4)
			sub_543BC0(x-1, y, 1, v11, a2, 3)
			sub_543BC0(x-1, y+1, 1, v11, a2, 6)
			sub_543BC0(x, y-1, 2, v11, a2, 0)
			sub_543BC0(x+1, y, 2, v11, a2, 2)
			sub_543BC0(x-1, y, 2, v11, a2, 5)
			sub_543BC0(x, y+1, 2, v11, a2, 7)
		} else if f&1 != 0 {
			sub_543BC0(x+1, y, 2, v11, a2, 4)
			sub_543BC0(x+1, y-1, 2, v11, a2, 1)
			sub_543BC0(x, y, 2, v11, a2, 6)
			sub_543BC0(x, y-1, 2, v11, a2, 3)
			sub_543BC0(x, y-1, 1, v11, a2, 0)
			sub_543BC0(x+1, y, 1, v11, a2, 2)
			sub_543BC0(x-1, y, 1, v11, a2, 5)
			sub_543BC0(x, y+1, 1, v11, a2, 7)
		}
	}
	if memmap.Uint32(0x973F18, 22200) == 0 {
		return 1
	}
	return 0
}

//export nox_xxx_mobActionFlee_544760
func nox_xxx_mobActionFlee_544760(a1 C.int) C.char {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	ud := (*server.MonsterUpdateData)(AsObjectP(p1).UpdateData)
	v1 := uintptr(unsafe.Pointer(ud))
	if nox_xxx_monsterIsMoveing_534320(a1) == 0 {
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
	}
	top := int(ud.AIStackInd)
	if v4 := uintptr(unsafe.Pointer(asMonsterUpdate(unsafe.Pointer(v1)).CurrentEnemy)); v4 != 0 {
		ud.AIStack[top].Args[0] = uintptr(math.Float32bits(AsObjectP(unsafe.Pointer(v4)).PosVec.X))
		ud.AIStack[top].Args[1] = uintptr(math.Float32bits(AsObjectP(unsafe.Pointer(v4)).PosVec.Y))
		v5 := uintptr(unsafe.Pointer(asMonsterUpdate(unsafe.Pointer(v1)).CurrentEnemy))
		v6 := float64(AsObjectP(unsafe.Pointer(v5)).PosVec.X) - float64(AsObjectP(p1).PosVec.X)
		v7 := float64(AsObjectP(unsafe.Pointer(v5)).PosVec.Y) - float64(AsObjectP(p1).PosVec.Y)
		rad := float64(asMonsterUpdate(unsafe.Pointer(v1)).FleeRange)
		if rad*rad > v7*v7+v6*v6 && s.Frame()-asMonsterUpdate(unsafe.Pointer(v1)).Field70 > s.TickRate()>>1 {
			asMonsterUpdate(unsafe.Pointer(v1)).Field2 = 0
		}
		if nox_xxx_monsterCanCast_534300((*C.nox_object_t)(p1)) != 0 &&
			C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(p1), 29) == 0 &&
			sub_534400(a1) == 0 && sub_534440(a1) == 0 {
			var v8 C.int
			if nox_xxx_checkMobAction_50A0D0((*nox_object_t)(p1), 6) != 0 {
				v8 = nox_xxx_mobCastRelated_541050(a1)
			} else {
				v8 = nox_xxx_monsterBuffSelf_540B90(a1)
			}
			if v8 == 0 && C.nox_xxx_unitCanInteractWith_5370E0((*C.nox_object_t)(p1), (*C.nox_object_t)(unsafe.Pointer(uintptr(unsafe.Pointer(asMonsterUpdate(unsafe.Pointer(v1)).CurrentEnemy)))), 0) != 0 {
				nox_xxx_monsterCastOffensive_540F20(a1, C.int(uint32(uintptr(unsafe.Pointer(asMonsterUpdate(unsafe.Pointer(v1)).CurrentEnemy)))))
			}
		}
	}
	v9 := s.Frame()
	if asMonsterUpdate(unsafe.Pointer(v1)).Field2 != 0 && s.Frame()-asMonsterUpdate(unsafe.Pointer(v1)).Field70 > 2*s.TickRate() {
		asMonsterUpdate(unsafe.Pointer(v1)).Field2 = 0
		v9 = s.Frame()
	}
	doMove := asMonsterUpdate(unsafe.Pointer(v1)).Field2 != 0 || v9-asMonsterUpdate(unsafe.Pointer(v1)).Field70 <= 10
	if !doMove {
		v11 := nox_xxx_generateRetreatPath_50CA00(unsafe.Pointer(&ud.Path[0]), 32, (*nox_object_t)(p1), (*C.float2)(unsafe.Pointer(&ud.AIStack[top].Args[0])))
		asMonsterUpdate(unsafe.Pointer(v1)).Field2 = uint32(v11)
		asMonsterUpdate(unsafe.Pointer(v1)).Field70 = s.Frame()
		asMonsterUpdate(unsafe.Pointer(v1)).Field67 = 0
		if v11 > 1 {
			doMove = true
		} else {
			ud.AIStack[top].Args[0] = uintptr(math.Float32bits(AsObjectP(p1).PosVec.X))
			v2 := math.Float32bits(AsObjectP(p1).PosVec.Y)
			ud.AIStack[top].Args[1] = uintptr(v2)
			return C.char(v2)
		}
	}
	if nox_xxx_creatureActuallyMove_50D3B0((*C.float)(p1)) != 0 {
		asMonsterUpdate(unsafe.Pointer(v1)).Field2 = 0
	}
	return nox_xxx_monsterMoveAudio_534030(a1)
}

//export nox_xxx_mobActionDead1_544D80
func nox_xxx_mobActionDead1_544D80(a1 *C.uint32_t) C.char {
	p1 := unsafe.Pointer(a1)
	s := GetServer().S()
	v1 := AsObjectP(p1).UpdateData
	if AsObjectP(p1).Field131 == 14 && uint32(AsObjectP(p1).ObjSubClass)&0x10000 != 0 {
		nox_xxx_createReleasedSoul_544E60(C.int(uintptr(p1)))
	}
	AsObjectP(p1).VelVec.Y = 0
	AsObjectP(p1).VelVec.X = 0
	AsObjectP(p1).ForceVec.Y = 0
	AsObjectP(p1).ForceVec.X = 0
	AsObjectP(p1).Pos24.Y = 0
	AsObjectP(p1).Pos24.X = 0
	if v2 := asMonsterUpdate(v1).MonsterDef.DeadFunc232; v2 != nil {
		C.g338_call_death_cb(v2, a1)
	}
	if nox_xxx_unitIsZombie_534A40(C.int(uintptr(p1))) != 0 {
		v3 := int(int32(float32(s.Balance.FloatInd("ZombieDeadDuration", 0))))
		v4 := int(int32(float32(s.Balance.FloatInd("ZombieDeadDuration", 1))))
		asMonsterUpdate(v1).Field123 = uint32(nox_common_randomInt_415FA0(v3, v4))
		v5 := uint32(AsObjectP(p1).ObjFlags) | 0x10
		AsObjectP(p1).ObjFlags = object.Flags(v5)
		return C.char(v5)
	}
	v5 := uint32(AsObjectP(p1).ObjFlags)
	if nox_xxx_unitIsZombie_534A40(C.int(uintptr(p1))) == 0 {
		v5 |= 0x18
	} else {
		v5 |= 0x10
	}
	AsObjectP(p1).ObjFlags = object.Flags(v5)
	return C.char(v5)
}

//export nox_xxx_createReleasedSoul_544E60
func nox_xxx_createReleasedSoul_544E60(a1 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	v1 := int(memmap.Uint32(0x5D4594, 2489456))
	if v1 == 0 {
		v1 = GetServer().S().Types.IndByID("ReleasedSoul")
		*memmap.PtrUint32(0x5D4594, 2489456) = uint32(v1)
	}
	if v3 := nox_xxx_newObjectWithTypeInd_4E3450(v1); v3 != nil {
		p3 := unsafe.Pointer(v3)
		nox_xxx_createAt_4DAA50(v3, nil, C.float(AsObjectP(p1).PosVec.X), C.float(AsObjectP(p1).PosVec.Y))
		v4 := AsObjectP(p1).Direction1
		AsObjectP(p3).Direction2 = v4
		AsObjectP(p3).Direction1 = v4
	}
}
