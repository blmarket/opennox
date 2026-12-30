package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func nox_xxx_netSendFxAllCli_523030(pos *float2, data unsafe.Pointer, size int32) int32 {
	for unit := nox_xxx_getFirstPlayerUnit_4DA7C0(); unit != nil; unit = nox_xxx_getNextPlayerUnit_4DA7F0(unit) {
		camera := unsafe.Pointer(unit)
		pl := unitPlayerInfo((*server.Object)(camera))
		if uint8(pl.Field3680)&3 != 0 {
			if watched := unsafe.Pointer(pl.CameraFollowObj); watched != nil {
				camera = watched
			}
		}
		x, y := float64(AsObjectP(camera).PosVec.X), float64(AsObjectP(camera).PosVec.Y)
		dx, dy := float64(pl.Field10)+50, float64(pl.Field12)+50
		// The original stores three edges as floats and compares the right
		// edge in double precision. Points directly on an edge are excluded.
		if pos.field_0 > float32(x-dx) && float64(pos.field_0) < x+dx && pos.field_4 > float32(y-dy) && pos.field_4 < float32(y+dy) {
			nox_netlist_addToMsgListCli_40EBC0(int(pl.PlayerInd), 1, (*uint8)(data), int(size))
		}
	}
	return 0
}

func sendPointEffect(pos *float2, header []byte, trailer ...byte) int32 {
	data := pkt(header, uint16(nox_float2int(pos.field_0)), uint16(nox_float2int(pos.field_4)))
	data = append(data, trailer...)
	return nox_xxx_netSendFxAllCli_523030(pos, unsafe.Pointer(&data[0]), int32(len(data)))
}

func nox_xxx_netSendPointFx_522FF0(op int8, pos *float2) int32 {
	return sendPointEffect(pos, []byte{byte(op)})
}

func sub_523150(op, kind int8, p *float32) int32 {
	return sendPointEffect((*float2)(unsafe.Pointer(p)), []byte{byte(op), byte(kind)})
}

func nox_xxx_netSparkExplosionFx_5231B0(p *float32, arg int8) int32 {
	return sendPointEffect((*float2)(unsafe.Pointer(p)), []byte{147}, byte(arg))
}

func nox_xxx_sendGeneratorBreakFX_523200(p *float32, arg int8) {
	sendPointEffect((*float2)(unsafe.Pointer(p)), []byte{240, 25}, byte(arg))
}

func nox_xxx_sendArrowTrapFX_5238A0(p *float32, arg int8) {
	sendPointEffect((*float2)(unsafe.Pointer(p)), []byte{161}, byte(arg))
}

func nox_xxx_netSendVampFx_523270(op int8, coords *int4, arg int16) int32 {
	c := coords
	x, y := uint16(c.field_8), uint16(c.field_C)
	pos := float2{field_0: float32(x), field_4: float32(y)}
	data := pkt([]byte{byte(op)}, uint16(c.field_0), uint16(c.field_4), x, y, uint16(arg))
	return nox_xxx_netSendFxAllCli_523030(&pos, unsafe.Pointer(&data[0]), int32(len(data)))
}

func nox_xxx_sendGeneratorSpawnFX_523830(coords *int4, arg int16) {
	pos := float2{field_0: float32(coords.field_8), field_4: float32(coords.field_C)}
	data := pkt([]byte{240, 16}, uint16(coords.field_0), uint16(coords.field_4), uint16(coords.field_8), uint16(coords.field_C), uint16(arg))
	nox_xxx_netSendFxAllCli_523030(&pos, unsafe.Pointer(&data[0]), int32(len(data)))
}

func nox_xxx_netSendShieldFx_523670(unit int32, source *float32) int32 {
	p := intPtr(unit)
	pos := (*float2)(unsafe.Pointer(&AsObjectP(p).PosVec))
	angle := int32(int16(uint16(AsObjectP(p).Direction1)))
	if source != nil {
		src := (*float2)(unsafe.Pointer(source))
		delta := float2{field_0: pos.field_0 - src.field_0, field_4: pos.field_4 - src.field_4}
		angle = nox_xxx_math_509ED0(&delta)
	}
	data := pkt([]byte{128}, unitCode((*nox_object_t)(p)), byte(nox_xxx_math_509EA0(angle)))
	return nox_xxx_netSendFxAllCli_523030(pos, unsafe.Pointer(&data[0]), int32(len(data)))
}

func nox_xxx_netUpdateObjectSpecial_527E50(player, obj *nox_object_t) int32 {
	ind := unitPlayer((*server.Object)(unsafe.Pointer(player)))
	if obj == nil || ind >= 32 {
		return 1
	}
	p := unsafe.Pointer(obj)
	flags := &AsObjectP(p).Field140[ind]
	if *flags&0xfff0000 == 0 {
		return 0
	}
	words := (*uint32)(p)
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
		nox_xxx_netReportTeamBase_4D92D0(ind, int32(uintptr(p)))
		*flags &^= 0x2000000
	}
	if *flags&0x4000000 != 0 {
		nox_xxx_netSendReportNPC_4D93A0(ind, (*server.Object)(p))
		*flags &^= 0x4000000
	}
	return 1
}
