package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

//export nox_xxx_netSendFxAllCli_523030
func nox_xxx_netSendFxAllCli_523030(pos *C.float2, data unsafe.Pointer, size C.int) C.int {
	for unit := nox_xxx_getFirstPlayerUnit_4DA7C0(); unit != nil; unit = nox_xxx_getNextPlayerUnit_4DA7F0(unit) {
		camera := unsafe.Pointer(unit)
		pl := unitPlayerInfo(camera)
		if uint8(AsPlayerP(pl).Field3680)&3 != 0 {
			if watched := unsafe.Pointer(AsPlayerP(pl).CameraFollowObj); watched != nil {
				camera = watched
			}
		}
		x, y := float64(AsObjectP(camera).PosVec.X), float64(AsObjectP(camera).PosVec.Y)
		dx, dy := float64(AsPlayerP(pl).Field10)+50, float64(AsPlayerP(pl).Field12)+50
		// The original stores three edges as floats and compares the right
		// edge in double precision. Points directly on an edge are excluded.
		if pos.field_0 > C.float(x-dx) && float64(pos.field_0) < x+dx && pos.field_4 > C.float(y-dy) && pos.field_4 < C.float(y+dy) {
			nox_netlist_addToMsgListCli_40EBC0(int(AsPlayerP(pl).PlayerInd), 1, (*C.uchar)(data), int(size))
		}
	}
	return 0
}

func sendPointEffect(pos *C.float2, header []byte, trailer ...byte) C.int {
	data := pkt(header, uint16(nox_float2int(pos.field_0)), uint16(nox_float2int(pos.field_4)))
	data = append(data, trailer...)
	return nox_xxx_netSendFxAllCli_523030(pos, unsafe.Pointer(&data[0]), C.int(len(data)))
}

//export nox_xxx_netSendPointFx_522FF0
func nox_xxx_netSendPointFx_522FF0(op C.char, pos *C.float2) C.int {
	return sendPointEffect(pos, []byte{byte(op)})
}

//export sub_523150
func sub_523150(op, kind C.char, p *C.float) C.int {
	return sendPointEffect((*C.float2)(unsafe.Pointer(p)), []byte{byte(op), byte(kind)})
}

//export nox_xxx_netSparkExplosionFx_5231B0
func nox_xxx_netSparkExplosionFx_5231B0(p *C.float, arg C.char) C.int {
	return sendPointEffect((*C.float2)(unsafe.Pointer(p)), []byte{147}, byte(arg))
}

//export nox_xxx_sendGeneratorBreakFX_523200
func nox_xxx_sendGeneratorBreakFX_523200(p *C.float, arg C.char) {
	sendPointEffect((*C.float2)(unsafe.Pointer(p)), []byte{240, 25}, byte(arg))
}

//export nox_xxx_sendArrowTrapFX_5238A0
func nox_xxx_sendArrowTrapFX_5238A0(p *C.float, arg C.char) {
	sendPointEffect((*C.float2)(unsafe.Pointer(p)), []byte{161}, byte(arg))
}

//export nox_xxx_netSendVampFx_523270
func nox_xxx_netSendVampFx_523270(op C.char, coords *C.short, arg C.short) C.int {
	c := (*C.int4)(unsafe.Pointer(coords))
	x, y := uint16(c.field_8), uint16(c.field_C)
	pos := C.float2{field_0: C.float(x), field_4: C.float(y)}
	data := pkt([]byte{byte(op)}, uint16(c.field_0), uint16(c.field_4), x, y, uint16(arg))
	return nox_xxx_netSendFxAllCli_523030(&pos, unsafe.Pointer(&data[0]), C.int(len(data)))
}

//export nox_xxx_sendGeneratorSpawnFX_523830
func nox_xxx_sendGeneratorSpawnFX_523830(coords *C.int4, arg C.short) {
	pos := C.float2{field_0: C.float(coords.field_8), field_4: C.float(coords.field_C)}
	data := pkt([]byte{240, 16}, uint16(coords.field_0), uint16(coords.field_4), uint16(coords.field_8), uint16(coords.field_C), uint16(arg))
	nox_xxx_netSendFxAllCli_523030(&pos, unsafe.Pointer(&data[0]), C.int(len(data)))
}

//export nox_xxx_netSendShieldFx_523670
func nox_xxx_netSendShieldFx_523670(unit C.int, source *C.float) C.int {
	p := intPtr(unit)
	pos := (*C.float2)(unsafe.Pointer(&AsObjectP(p).PosVec))
	angle := C.int(int16(uint16(AsObjectP(p).Direction1)))
	if source != nil {
		src := (*C.float2)(unsafe.Pointer(source))
		delta := C.float2{field_0: pos.field_0 - src.field_0, field_4: pos.field_4 - src.field_4}
		angle = nox_xxx_math_509ED0(&delta)
	}
	data := pkt([]byte{128}, unitCode(p), byte(nox_xxx_math_509EA0(angle)))
	return nox_xxx_netSendFxAllCli_523030(pos, unsafe.Pointer(&data[0]), C.int(len(data)))
}

//export nox_xxx_netUpdateObjectSpecial_527E50
func nox_xxx_netUpdateObjectSpecial_527E50(player, obj *C.nox_object_t) C.int {
	ind := unitPlayer(unsafe.Pointer(player))
	if obj == nil || ind >= 32 {
		return 1
	}
	p := unsafe.Pointer(obj)
	flags := &AsObjectP(p).Field140[ind]
	if *flags&0xfff0000 == 0 {
		return 0
	}
	words := (*C.uint32_t)(p)
	if *flags&0x10000 != 0 {
		nox_xxx_netReportAnimFrame_4D81F0(ind, words)
		*flags &^= 0x10000
	}
	if *flags&0x20000 != 0 {
		if nox_xxx_unitIsEnemyTo_5330C0(player, obj) == 0 {
			nox_xxx_netReportUnitCurrentHP_4D8620(ind, words)
		}
		*flags &^= 0x20000
	}
	if *flags&0x40000 != 0 {
		nox_xxx_netReportObjHidden_4D8FD0(ind, words)
		*flags &^= 0x40000
	}
	if *flags&0x80000 != 0 {
		nox_xxx_netReportXStatus_4D8230(ind, words)
		*flags &^= 0x80000
	}
	if *flags&0x400000 != 0 {
		nox_xxx_netReportUnitHeight_4D9020(ind, obj)
		*flags &^= 0x400000
	}
	if *flags&0x800000 != 0 {
		nox_xxx_netReportEnchant_4D8F90(ind, words)
		*flags &^= 0x800000
	}
	if *flags&0x2000000 != 0 {
		nox_xxx_netReportTeamBase_4D92D0(ind, C.int(uintptr(p)))
		*flags &^= 0x2000000
	}
	if *flags&0x4000000 != 0 {
		nox_xxx_netSendReportNPC_4D93A0(ind, C.int(uintptr(p)))
		*flags &^= 0x4000000
	}
	return 1
}
