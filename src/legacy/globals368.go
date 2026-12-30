package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func nox_xxx_castFireball_52C790(id, owner, caster, source, args, level int32) int32 {
	name := (*int8)(*memmap.PtrPtr(0x587000, 258864+4*uintptr(level)))
	missile := nox_xxx_newObjectByTypeID_4E3810(name)
	if missile == nil {
		return 1
	}
	p := intPtr(source)
	dir := uint16(AsObjectP(p).Direction1)
	vec := AsPointf(memmap.PtrOff(0x587000, 194136+8*uintptr(dir)))
	dx, dy := float64(vec.X), float64(vec.Y)
	size := 2 * float64(AsObjectP(p).Shape.Circle.R)
	start := asObjectS((*nox_object_t)(p)).Pos()
	end := types.Ptf(float32(float64(start.X)+size*dx)+AsObjectP(p).VelVec.X, float32(float64(start.Y)+size*dy+float64(AsObjectP(p).VelVec.Y)))
	if !GetServer().S().MapTraceRayAt(start, end, nil, nil, 5) {
		end = start
	}
	nox_xxx_createAt_4DAA50(missile, (*nox_object_t)(p), float32(end.X), float32(end.Y))
	obj := asObjectS(missile)
	speed := GetServer().S().Balance.FloatInd("FireballSpeedCoeff", int(level)-1) * float64(obj.SpeedCur)
	obj.SpeedCur = float32(speed)
	obj.VelVec.X = float32(speed*dx) + AsObjectP(p).VelVec.X
	obj.VelVec.Y = float32(speed*dy + float64(AsObjectP(p).VelVec.Y))
	obj.Direction1 = server.Dir16(dir)
	obj.Direction2 = server.Dir16(dir)
	spellSound367(id, 0, (*nox_object_t)(intPtr(source)))
	return 1
}

func sub_52CA80(id, owner, caster, source int32) int32 {
	return placeTeleportMarker(id, caster, source, -1)
}

func sub_52CBD0(id, owner, caster, source int32) int32 {
	if id < 46 || id > 49 {
		return 0
	}
	return placeTeleportMarker(id, caster, source, int(id)-46)
}

func placeTeleportMarker(id, caster, source int32, slot int) int32 {
	glyph := glyphType367()
	p := intPtr(caster)
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return 1
	}
	origin := p
	if source != 0 && uint32(AsObjectP(intPtr(source)).TypeInd) == glyph {
		origin = intPtr(source)
	}
	pos := (*float2)(unsafe.Pointer(&AsObjectP(origin).PosVec))
	d := AsObjectP(p).UpdateData
	names := [4]string{"TeleportGlyph1", "TeleportGlyph2", "TeleportGlyph3", "TeleportGlyph4"}
	if slot < 0 {
		// Prefer a vacant slot, otherwise reuse the oldest marker. Equal frames
		// keep the first slot, including when every marker was placed this frame.
		slot = 0
		for i := range names {
			marker := unsafe.Pointer(asPlayerUpdate(d).Field29[i])
			if marker == nil {
				slot = i
				break
			}
			if AsObjectP(marker).Field34 < asPlayerUpdate(d).Field29[slot].Field34 {
				slot = i
			}
		}
	}
	ud := asPlayerUpdate(d)
	if marker := unsafe.Pointer(ud.Field29[slot]); marker != nil {
		nox_xxx_unitMove_4E7010((*nox_object_t)(marker), pos)
		ud.Field29[slot].Field34 = gameFrame()
	} else {
		obj := nox_xxx_newObjectByTypeID_4E3810(internCStr(names[slot]))
		ud.Field29[slot] = AsObjectP(unsafe.Pointer(obj))
		if obj == nil {
			spellSound367(id, 0, (*nox_object_t)(intPtr(caster)))
			return 1
		}
		nox_xxx_createAt_4DAA50(obj, (*nox_object_t)(p), pos.field_0, pos.field_4)
	}
	ud.MarkUses[slot] = 3
	spellSound367(id, 0, (*nox_object_t)(intPtr(caster)))
	return 1
}

func sub_52CCD0(id, owner, caster int32) int32 {
	var closest *nox_object_t
	best := float32(1e8)
	for obj := nox_server_getFirstObject_4DA790(); obj != nil; obj = nox_server_getNextObject_4DA7A0(obj) {
		if nox_xxx_unitHasThatParent_4EC4F0(obj, (*nox_object_t)(intPtr(caster))) == 0 || GoString(nox_xxx_getUnitName_4E39D0(obj)) != "Glyph" {
			continue
		}
		if d := sightDistanceSq((*server.Object)(intPtr(caster)), (*server.Object)(unsafe.Pointer(obj))); d < float64(best) {
			best = float32(d)
			closest = obj
		}
	}
	if closest == nil {
		return 0
	}
	spellSound367(id, 0, (*nox_object_t)(intPtr(caster)))
	nox_xxx_dieGlyph_54DF30(closest)
	return 1
}

func nox_xxx_castLock_52CE90(id, owner, caster, source int32) int32 {
	obj := (*nox_object_t)(intPtr(caster))
	center := asObjectS(obj).Pos()
	extent := types.Ptf(150, 150)
	dword_5d4594_2487708 = 0
	*memmap.PtrUint32(0x5D4594, 2487704) = math.Float32bits(1e8)
	GetServer().S().Map.EachObjInRect(types.Rectf{Min: center.Sub(extent), Max: center.Add(extent)}, func(it *server.Object) bool {
		sub_52CF90(int32(uintptr(it.CObj())), source)
		return true
	})
	door := int32(dword_5d4594_2487708)
	if door == 0 {
		return 0
	}
	p := intPtr(door)
	if holder := uint32(uintptr(unsafe.Pointer(AsObjectP(p).ObjOwner))); holder != 0 && holder != uint32(caster) {
		nox_xxx_netPriMsgToPlayer_4DA2C0(obj, internCStr("ExecSpel.c:DoorAlreadyLocked"), 0)
		return 0
	}
	AsObjectP(p).ObjOwner = AsObjectP(intPtr(caster))
	AsObjectP(p).Field34 = gameFrame() + 60*gameFPS()
	sub_52D060((*server.Object)(intPtr(door)), caster)
	spellSound367(id, 0, (*nox_object_t)(intPtr(door)))
	return 1
}

func sub_52CF90(unit, source int32) {
	p := intPtr(unit)
	if uint8(AsObjectP(p).ObjClass)&0x80 == 0 {
		return
	}
	dist := float32(sightDistanceSq((*server.Object)(intPtr(source)), (*server.Object)(p)))
	best := memmap.PtrFloat32(0x5D4594, 2487704)
	if dist > 150*150 || dist >= *best {
		return
	}
	delta := (*int2)(memmap.PtrOff(0x587000, 196184+8*uintptr((*server.DoorUpdateData)(AsObjectP(p).UpdateData).Angle)))
	start := asObjectS((*nox_object_t)(intPtr(source))).Pos()
	end := types.Ptf(AsObjectP(p).PosVec.X+float32(delta.field_0)*0.5, AsObjectP(p).PosVec.Y+float32(delta.field_4)*0.5)
	if GetServer().S().MapTraceRayAt(start, end, nil, nil, 0) {
		dword_5d4594_2487708 = uint32(unit)
		*best = dist
	}
}
