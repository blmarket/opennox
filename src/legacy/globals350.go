package legacy

/*
#include <stdlib.h>
#include "GAME1.h"
*/
import "C"
import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func g350XferInvFinish(ver int16, obj unsafe.Pointer, saved136 uint32) C.int {
	if AsObjectP(obj).Field34 == 0 || nox_crypt_IsReadOnly() != 1 ||
		nox_xxx_xfer_4F3E30(C.ushort(ver), (*C.nox_object_t)(obj), C.int(AsObjectP(obj).Field34)) != 0 {
		AsObjectP(obj).Field34 = saved136
		return 1
	}
	return 0
}

//export nox_xxx_XFerSpellPagePedistal_4F4A20
func nox_xxx_XFerSpellPagePedistal_4F4A20(a1 C.int) C.int {
	v1 := intPtr(a1)
	obj := AsObjectP(v1)
	v2 := obj.Field34
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	g349RW(obj.CollideData, 4)
	return g350XferInvFinish(ver, v1, v2)
}

//export nox_xxx_XFerReadable_4F4AB0
func nox_xxx_XFerReadable_4F4AB0(a1 C.int) C.int {
	v1 := intPtr(a1)
	obj := AsObjectP(v1)
	v2 := obj.UseData.Ptr
	v3 := obj.Field34
	v5 := uint32(alloc.StrLen((*byte)(v2))) + 1
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	if ver >= 2 {
		g349RW(unsafe.Pointer(&v5), 4)
		if v5 > 256 {
			return 0
		}
		g349RW(v2, uintptr(v5))
	} else {
		g349RW(v2, uintptr(v5))
	}
	if nox_crypt_IsReadOnly() == 1 {
		(*readableText)(v2).Field256 = 0
	}
	return g350XferInvFinish(ver, v1, v3)
}

//export nox_xxx_XFerExit_4F4B90
func nox_xxx_XFerExit_4F4B90(a1 C.int) C.int {
	v1 := intPtr(a1)
	obj := AsObjectP(v1)
	v2 := obj.CollideData
	v3 := obj.Field34
	v6 := uint32(alloc.StrLen((*byte)(v2))) + 1
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	dest := (*exitDestination)(v2)
	if ver >= 2 {
		g349RW(unsafe.Pointer(&v6), 4)
		if v6 > uint32(len(dest.Name)) {
			return 0
		}
		g349RW(v2, uintptr(v6))
	} else if nox_crypt_IsReadOnly() == 1 {
		for i := range dest.Name {
			g349RW(unsafe.Pointer(&dest.Name[i]), 1)
			if dest.Name[i] == 0 {
				break
			}
			if i == len(dest.Name)-1 {
				return 0
			}
		}
	} else {
		g349RW(v2, uintptr(v6))
	}
	if ver >= 31 {
		g349RW(unsafe.Pointer(&dest.Pos.X), 4)
		g349RW(unsafe.Pointer(&dest.Pos.Y), 4)
	}
	return g350XferInvFinish(ver, v1, v3)
}

//export nox_xxx_XFerDoor_4F4CB0
func nox_xxx_XFerDoor_4F4CB0(a1 C.int) C.int {
	v1 := intPtr(a1)
	obj := AsObjectP(v1)
	v2 := (*server.DoorUpdateData)(obj.UpdateData)
	v10 := obj.Field34
	v7 := int16(60)
	g349RW(unsafe.Pointer(&v7), 2)
	if v7 > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(v7)) == 0 {
		return 0
	}
	var angle, v8, v6 int32
	if nox_crypt_IsReadOnly() == 0 {
		angle = int32(v2.Angle)
		v8 = int32(v2.Lock)
		v6 = int32(v2.TargetAngle)
	}
	g349RW(unsafe.Pointer(&angle), 4)
	g349RW(unsafe.Pointer(&v8), 4)
	if v7 < 41 {
		v6 = angle
	} else {
		g349RW(unsafe.Pointer(&v6), 4)
	}
	if nox_crypt_IsReadOnly() == 1 {
		v2.Angle = uint32(angle)
		v2.Direction = uint16((angle << 8) / 32)
		v2.TargetAngle = uint32(v6)
		v2.InitialAngle = uint32(angle)
		v9x := memmap.Int32(0x587000, 196184+uintptr(8*v6)) / 2
		v4 := int32(int64((float64(v9x) + float64(obj.PosVec.X)) * 0.043478262))
		v9y := memmap.Int32(0x587000, 196188+uintptr(8*v6)) / 2
		v5 := int32(int64((float64(v9y) + float64(obj.PosVec.Y)) * 0.043478262))
		nox_xxx_doorAttachWall_410360(C.int(uintptr(v1)), C.int(v4), C.int(v5))
		v2.GridX = v4
		v2.GridY = v5
		v2.Lock = byte(v8)
	}
	return g350XferInvFinish(v7, v1, v10)
}

//export nox_xxx_unitTriggerXfer_4F4E50
func nox_xxx_unitTriggerXfer_4F4E50(a1 C.float) C.int {
	v1 := unsafe.Pointer(uintptr(math.Float32bits(float32(a1))))
	obj := AsObjectP(v1)
	v2 := (*server.TriggerUpdateData)(obj.UpdateData)
	v13 := obj.Field34
	v11 := int16(61)
	g349RW(unsafe.Pointer(&v11), 2)
	if v11 > 61 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(v11)) == 0 {
		return 0
	}
	var w, h int32
	if nox_crypt_IsReadOnly() != 0 {
		g349RW(unsafe.Pointer(&w), 4)
		g349RW(unsafe.Pointer(&h), 4)
		obj.Shape.Box.W = min(float32(w), 60)
		obj.Shape.Box.H = min(float32(h), 60)
	} else {
		w = int32(int64(obj.Shape.Box.W))
		h = int32(int64(obj.Shape.Box.H))
		g349RW(unsafe.Pointer(&w), 4)
		g349RW(unsafe.Pointer(&h), 4)
	}
	nox_shape_box_calc((*C.nox_shape)(unsafe.Pointer(&obj.Shape)))
	if v11 < 41 {
		var tmp [4]byte
		g349RW(unsafe.Pointer(&tmp[0]), 3)
		g349RW(unsafe.Pointer(&tmp[0]), 3)
		g349RW(unsafe.Pointer(&tmp[0]), 3)
	} else {
		for i := range v2.Colors {
			g349RW(unsafe.Pointer(&v2.Colors[i]), 1)
		}
	}
	g349RW(unsafe.Pointer(&v2.Field0), 4)
	if v11 >= 3 {
		v7 := obj.Field189
		var v8, v9, v10 *C.char
		if v7 != nil {
			v8 = (*C.char)(unsafe.Pointer(&v7.Handlers[2][0]))
			v9 = (*C.char)(unsafe.Pointer(&v7.Handlers[3][0]))
			v10 = (*C.char)(unsafe.Pointer(&v7.Handlers[4][0]))
		}
		nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Pointer(&v2.Second))), v8)
		nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Pointer(&v2.Third))), v9)
		if v11 >= 31 {
			nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Pointer(&v2.First))), v10)
		}
	} else {
		sub_4F5540(C.int(uintptr(unsafe.Pointer(&v2.Second))))
		sub_4F5540(C.int(uintptr(unsafe.Pointer(&v2.Third))))
	}
	if nox_crypt_IsReadOnly() == 1 && v11 < 31 {
		for k := 0; k < 4; k++ {
			var n uint8
			g349RW(unsafe.Pointer(&n), 1)
			nox_xxx_cryptSeekCur_40E0A0(4 * int(n))
		}
	}
	g349RW(unsafe.Pointer(&v2.Field44), 4)
	g349RW(unsafe.Pointer(&v2.Field48), 4)
	if nox_crypt_IsReadOnly() == 1 {
		v2.Field52 = 0
		v2.Field53 = 0
	}
	if nox_crypt_IsReadOnly() == 0 || v11 >= 21 {
		g349RW(unsafe.Pointer(&v2.Field52), 1)
		g349RW(unsafe.Pointer(&v2.Field53), 1)
	}
	if v11 >= 61 {
		g349RW(unsafe.Pointer(&v2.Field8), 1)
		g349RW(unsafe.Pointer(&v2.Field9), 1)
		g349RW(unsafe.Pointer(&obj.Field33), 4)
		if nox_crypt_IsReadOnly() == 1 {
			nox_xxx_servMarkObjAnimFrame_4E4880(C.int(uintptr(v1)), C.int(obj.Field33))
		}
	}
	return g350XferInvFinish(v11, v1, v13)
}

//export nox_xxx_XFerHole_4F51D0
func nox_xxx_XFerHole_4F51D0(a1 C.int) C.int {
	v1 := intPtr(a1)
	obj := AsObjectP(v1)
	v2 := obj.Field189
	v3 := (*holeDestination)(obj.CollideData)
	v6 := obj.Field34
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	if ver < 42 {
		v3.Field24 = 0
	} else {
		g349RW(unsafe.Pointer(&v3.Field24), 4)
	}
	if ver < 41 {
		g349RW(unsafe.Pointer(&v3.X), 8)
		v3.Script.Func = -1
		v3.Script.Flags = 0
		v3.Field16 = 0
		v3.Field20 = 0
	} else {
		var v5 *C.char
		if v2 != nil {
			v5 = (*C.char)(unsafe.Pointer(&v2.Handlers[1][0]))
		}
		nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Pointer(&v3.Script))), v5)
		g349RW(unsafe.Pointer(&v3.X), 8)
		g349RW(unsafe.Pointer(&v3.Field16), 4)
		g349RW(unsafe.Pointer(&v3.Field20), 2)
	}
	return g350XferInvFinish(ver, v1, v6)
}

//export nox_xxx_XFerTransporter_4F5300
func nox_xxx_XFerTransporter_4F5300(a1 C.int) C.int {
	v1 := intPtr(a1)
	obj := AsObjectP(v1)
	v2 := (*transporterLink)(obj.UpdateData)
	v3 := obj.Field34
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	if nox_crypt_IsReadOnly() != 0 {
		g349RW(unsafe.Pointer(&v2.Extent), 4)
	} else {
		v5 := uint32(0)
		if v2.Target != nil {
			v5 = v2.Extent
		}
		g349RW(unsafe.Pointer(&v5), 4)
	}
	return g350XferInvFinish(ver, v1, v3)
}

//export nox_xxx_XFerElevator_4F53D0
func nox_xxx_XFerElevator_4F53D0(a1 C.int) C.int {
	v1 := intPtr(a1)
	obj := AsObjectP(v1)
	v2 := (*server.ElevatorUpdateData)(obj.UpdateData)
	v3 := obj.Field34
	ver := int16(61)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 61 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	g349RW(unsafe.Pointer(&v2.Field_2), 4)
	if ver >= 41 {
		g349RW(unsafe.Pointer(&v2.Field_4), 4)
	}
	if ver >= 61 {
		g349RW(unsafe.Pointer(&v2.Field_3), 1)
	}
	return g350XferInvFinish(ver, v1, v3)
}

//export nox_xxx_XFerElevatorShaft_4F54A0
func nox_xxx_XFerElevatorShaft_4F54A0(a1 C.int) C.int {
	v1 := intPtr(a1)
	obj := AsObjectP(v1)
	v2 := (*server.ElevatorUpdateData)(obj.UpdateData)
	v3 := obj.Field34
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	g349RW(unsafe.Pointer(&v2.Field_2), 4)
	return g350XferInvFinish(ver, v1, v3)
}

//export sub_4F5540
func sub_4F5540(a1 C.int) C.int {
	res := C.int(nox_crypt_IsReadOnly())
	if nox_crypt_IsReadOnly() == 1 {
		v2 := nox_xxx_mapgenGetSomeFile_426A60()
		nox_xxx_mapgenMakeScript_502790(v2, (*C.char)(intPtr(a1)))
		if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
			res = 1
		} else {
			res = 0
			(*server.ScriptCallback)(intPtr(a1)).Func = -1
		}
	}
	return res
}

//export nox_xxx_XFerMover_4F5730
func nox_xxx_XFerMover_4F5730(a1 C.int) C.int {
	v1 := intPtr(a1)
	obj := AsObjectP(v1)
	v2 := (*server.MoverUpdateData)(obj.UpdateData)
	v3 := obj.Field34
	v7 := int16(60)
	g349RW(unsafe.Pointer(&v7), 2)
	if v7 > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(v7)) == 0 {
		return 0
	}
	g349RW(unsafe.Pointer(&v2.Field_1), 4)
	g349RW(unsafe.Pointer(&v2.Field_2), 4)
	g349RW(unsafe.Pointer(&v2.Field_8), 4)
	if v7 >= 41 {
		g349RW(unsafe.Pointer(&v2.Field_0), 1)
		if nox_crypt_IsReadOnly() != 0 {
			g349RW(unsafe.Pointer(&v2.Field_4), 4)
			g349RW(unsafe.Pointer(&v2.Field_6), 4)
		} else {
			val := uint32(0)
			if v5 := (*server.Waypoint)(unsafe.Pointer(uintptr(v2.Field_3))); v5 != nil {
				val = v5.Index
			}
			g349RW(unsafe.Pointer(&val), 4)
			val = 0
			if v6 := (*server.Waypoint)(unsafe.Pointer(uintptr(v2.Field_5))); v6 != nil {
				val = v6.Index
			}
			g349RW(unsafe.Pointer(&val), 4)
		}
	}
	if v7 >= 42 {
		g349RW(unsafe.Pointer(&obj.SpeedBase), 4)
		g349RW(unsafe.Pointer(&obj.SpeedCur), 4)
	}
	return g350XferInvFinish(v7, v1, v3)
}

//export nox_xxx_XFerGlyph_4F5890
func nox_xxx_XFerGlyph_4F5890(a1 C.int) C.int {
	v1 := intPtr(a1)
	obj := AsObjectP(v1)
	v13 := (*server.GlyphInitData)(obj.InitData)
	v14 := obj.Field34
	v12 := int16(60)
	g349RW(unsafe.Pointer(&v12), 2)
	if v12 > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(v12)) == 0 {
		return 0
	}
	if v12 < 41 {
		var v15 uint32
		g349RW(unsafe.Pointer(&v15), 4)
	}
	g349RW(unsafe.Pointer(&obj.Direction1), 1)
	g349RW(unsafe.Pointer(&v13.SpellArg.Pos.X), 4)
	g349RW(unsafe.Pointer(&v13.SpellArg.Pos.Y), 4)
	g349RW(unsafe.Pointer(&v13.SpellsCnt), 1)
	cnt := int(byte(v13.SpellsCnt))
	if cnt > len(v13.Spells) {
		return 0
	}
	if nox_crypt_IsReadOnly() == 1 {
		if v12 < 31 {
			g349RW(unsafe.Pointer(&v13.Spells), 20)
		} else {
			var v16 [256]byte
			for k := 0; k < cnt; k++ {
				var slen uint8
				g349RW(unsafe.Pointer(&slen), 1)
				g349RW(unsafe.Pointer(&v16[0]), uintptr(slen))
				v16[slen] = 0
				v13.Spells[k] = uint32(nox_xxx_spellNameToN_4243F0((*C.char)(unsafe.Pointer(&v16[0]))))
			}
		}
		obj.Direction2 = obj.Direction1
		v13.SpellArg.Obj = nil
	} else {
		for k := 0; k < cnt; k++ {
			sp := nox_xxx_spellNameByN_424870(int(v13.Spells[k]))
			slen := uint8(alloc.StrLen((*byte)(unsafe.Pointer(sp))))
			g349RW(unsafe.Pointer(&slen), 1)
			g349RW(unsafe.Pointer(sp), uintptr(slen))
		}
	}
	return g350XferInvFinish(v12, v1, v14)
}

//export nox_xxx_XFerInvLight_4F5AA0
func nox_xxx_XFerInvLight_4F5AA0(a1 *C.int) C.int {
	p1 := unsafe.Pointer(a1)
	obj := AsObjectP(p1)
	v5 := obj.Field34
	var light client.Drawable
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&light.LightFlags)), len(server.ObjectEditData{}.Light))
	v3 := int16(60)
	g349RW(unsafe.Pointer(&v3), 2)
	if v3 > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(p1), C.int(v3)) == 0 {
		return 0
	}
	if nox_crypt_IsReadOnly() == 0 {
		var v2 *nox_drawable
		if bool(C.nox_common_gameFlags_check_40A5C0(6291456)) {
			for cur := sub_45A060(); cur != nil; cur = nox_drawable_next_45A070(cur) {
				if asDrawable(cur).NetCode32 == obj.Extent {
					v2 = cur
					break
				}
			}
		} else {
			if (obj.ObjClass & 0x20400000) != 0 {
				v2 = nox_xxx_netSpriteByCodeStatic_45A720(int(obj.Extent))
			} else {
				v2 = nox_xxx_netSpriteByCodeDynamic_45A6F0(int(obj.NetCode))
			}
			if v2 == nil {
				C.abort()
			}
		}
		if v2 != nil {
			copy(raw, unsafe.Slice((*byte)(unsafe.Pointer(&asDrawable(v2).LightFlags)), len(raw)))
		}
	}
	readColorLight(&light, v3, func(p unsafe.Pointer, n uint32) { g349RW(p, uintptr(n)) })
	if nox_crypt_IsReadOnly() == 1 {
		if v3 < 2 && (light.LightIntensity > 63 || float64(int32(light.LightIntensityU16))*memmap.Float64(0x581450, 9752) > memmap.Float64(0x581450, 9744)) {
			sub_484CE0(C.int(uintptr(unsafe.Pointer(&light.LightFlags))), 63.0)
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(6291456)) {
			copy(obj.Field189.Light[:], raw)
		}
	}
	return g350XferInvFinish(v3, p1, v5)
}

//export nox_xxx_XFerSentry_4F5E50
func nox_xxx_XFerSentry_4F5E50(a1 C.int) C.int {
	v1 := intPtr(a1)
	obj := AsObjectP(v1)
	v2 := (*sentryUpdate)(obj.UpdateData)
	v3 := obj.Field34
	ver := int16(61)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 61 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	g349RW(unsafe.Pointer(&v2.Initial), 4)
	g349RW(unsafe.Pointer(&v2.Field8), 4)
	if nox_crypt_IsReadOnly() == 1 || bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) {
		v2.Current = v2.Initial
	}
	if ver >= 61 {
		g349RW(unsafe.Pointer(&v2.Current), 4)
	}
	return g350XferInvFinish(ver, v1, v3)
}
