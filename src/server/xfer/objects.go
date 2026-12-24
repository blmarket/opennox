package xfer

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// XFerSpellPagePedestal implements nox_xxx_XFerSpellPagePedistal_4F4A20.
func (c *Codec) XFerSpellPagePedestal(obj *server.Object) int {
	saved := obj.Field34
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	c.rw(obj.CollideData, 4)
	return c.finishInventory(ver, obj, saved)
}

// XFerReadable implements nox_xxx_XFerReadable_4F4AB0.
func (c *Codec) XFerReadable(obj *server.Object) int {
	ptr := obj.UseData.Ptr
	saved := obj.Field34
	slen := uint32(cStrLen(ptr)) + 1
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	if ver >= 2 {
		c.rw(unsafe.Pointer(&slen), 4)
		if slen > 256 {
			return 0
		}
		c.rw(ptr, uintptr(slen))
	} else {
		c.rw(ptr, uintptr(slen))
	}
	if c.isReadOnly() {
		(*ReadableText)(ptr).Field256 = 0
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerExit implements nox_xxx_XFerExit_4F4B90.
func (c *Codec) XFerExit(obj *server.Object) int {
	ptr := obj.CollideData
	saved := obj.Field34
	slen := uint32(cStrLen(ptr)) + 1
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	dest := (*ExitDestination)(ptr)
	if ver >= 2 {
		c.rw(unsafe.Pointer(&slen), 4)
		if slen > uint32(len(dest.Name)) {
			return 0
		}
		c.rw(ptr, uintptr(slen))
	} else if c.isReadOnly() {
		for i := range dest.Name {
			c.rw(unsafe.Pointer(&dest.Name[i]), 1)
			if dest.Name[i] == 0 {
				break
			}
			if i == len(dest.Name)-1 {
				return 0
			}
		}
	} else {
		c.rw(ptr, uintptr(slen))
	}
	if ver >= 31 {
		c.rw(unsafe.Pointer(&dest.Pos.X), 4)
		c.rw(unsafe.Pointer(&dest.Pos.Y), 4)
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerDoor implements nox_xxx_XFerDoor_4F4CB0.
func (c *Codec) XFerDoor(obj *server.Object) int {
	ud := (*server.DoorUpdateData)(obj.UpdateData)
	saved := obj.Field34
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	var angle, lock, target int32
	if !c.isReadOnly() {
		angle = int32(ud.Angle)
		lock = int32(ud.Lock)
		target = int32(ud.TargetAngle)
	}
	c.rw(unsafe.Pointer(&angle), 4)
	c.rw(unsafe.Pointer(&lock), 4)
	if ver < 41 {
		target = angle
	} else {
		c.rw(unsafe.Pointer(&target), 4)
	}
	if c.isReadOnly() {
		ud.Angle = uint32(angle)
		ud.Direction = uint16((angle << 8) / 32)
		ud.TargetAngle = uint32(target)
		ud.InitialAngle = uint32(angle)
		dx, dy := c.h.DoorOffset(target)
		gx := int32(int64((float64(dx/2) + float64(obj.PosVec.X)) * 0.043478262))
		gy := int32(int64((float64(dy/2) + float64(obj.PosVec.Y)) * 0.043478262))
		c.h.DoorAttachWall(obj, gx, gy)
		ud.GridX = gx
		ud.GridY = gy
		ud.Lock = byte(lock)
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerTrigger implements nox_xxx_unitTriggerXfer_4F4E50.
func (c *Codec) XFerTrigger(obj *server.Object) int {
	ud := (*server.TriggerUpdateData)(obj.UpdateData)
	saved := obj.Field34
	ver := int16(61)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 61 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	var w, h int32
	if c.isReadOnly() {
		c.rw(unsafe.Pointer(&w), 4)
		c.rw(unsafe.Pointer(&h), 4)
		obj.Shape.Box.W = min(float32(w), 60)
		obj.Shape.Box.H = min(float32(h), 60)
	} else {
		w = int32(int64(obj.Shape.Box.W))
		h = int32(int64(obj.Shape.Box.H))
		c.rw(unsafe.Pointer(&w), 4)
		c.rw(unsafe.Pointer(&h), 4)
	}
	c.h.ShapeBoxCalc(&obj.Shape)
	if ver < 41 {
		var tmp [4]byte
		c.rw(unsafe.Pointer(&tmp[0]), 3)
		c.rw(unsafe.Pointer(&tmp[0]), 3)
		c.rw(unsafe.Pointer(&tmp[0]), 3)
	} else {
		for i := range ud.Colors {
			c.rw(unsafe.Pointer(&ud.Colors[i]), 1)
		}
	}
	c.rw(unsafe.Pointer(&ud.Field0), 4)
	if ver >= 3 {
		edit := obj.Field189
		var h2, h3, h4 *byte
		if edit != nil {
			h2 = &edit.Handlers[2][0]
			h3 = &edit.Handlers[3][0]
			h4 = &edit.Handlers[4][0]
		}
		c.ReadWriteScriptHandler(&ud.Second, h2)
		c.ReadWriteScriptHandler(&ud.Third, h3)
		if ver >= 31 {
			c.ReadWriteScriptHandler(&ud.First, h4)
		}
	} else {
		c.ReadLegacyScriptHandler(&ud.Second)
		c.ReadLegacyScriptHandler(&ud.Third)
	}
	if c.isReadOnly() && ver < 31 {
		for k := 0; k < 4; k++ {
			var n uint8
			c.rw(unsafe.Pointer(&n), 1)
			c.seekCur(4 * int64(n))
		}
	}
	c.rw(unsafe.Pointer(&ud.Field44), 4)
	c.rw(unsafe.Pointer(&ud.Field48), 4)
	if c.isReadOnly() {
		ud.Field52 = 0
		ud.Field53 = 0
	}
	if !c.isReadOnly() || ver >= 21 {
		c.rw(unsafe.Pointer(&ud.Field52), 1)
		c.rw(unsafe.Pointer(&ud.Field53), 1)
	}
	if ver >= 61 {
		c.rw(unsafe.Pointer(&ud.Field8), 1)
		c.rw(unsafe.Pointer(&ud.Field9), 1)
		c.rw(unsafe.Pointer(&obj.Field33), 4)
		if c.isReadOnly() {
			c.h.MarkObjAnimFrame(obj, obj.Field33)
		}
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerHole implements nox_xxx_XFerHole_4F51D0.
func (c *Codec) XFerHole(obj *server.Object) int {
	edit := obj.Field189
	dest := (*HoleDestination)(obj.CollideData)
	saved := obj.Field34
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	if ver < 42 {
		dest.Field24 = 0
	} else {
		c.rw(unsafe.Pointer(&dest.Field24), 4)
	}
	if ver < 41 {
		c.rw(unsafe.Pointer(&dest.X), 8)
		dest.Script.Func = -1
		dest.Script.Flags = 0
		dest.Field16 = 0
		dest.Field20 = 0
	} else {
		var h1 *byte
		if edit != nil {
			h1 = &edit.Handlers[1][0]
		}
		c.ReadWriteScriptHandler(&dest.Script, h1)
		c.rw(unsafe.Pointer(&dest.X), 8)
		c.rw(unsafe.Pointer(&dest.Field16), 4)
		c.rw(unsafe.Pointer(&dest.Field20), 2)
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerTransporter implements nox_xxx_XFerTransporter_4F5300.
func (c *Codec) XFerTransporter(obj *server.Object) int {
	link := (*TransporterLink)(obj.UpdateData)
	saved := obj.Field34
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	if c.isReadOnly() {
		c.rw(unsafe.Pointer(&link.Extent), 4)
	} else {
		var ext uint32
		if link.Target != nil {
			ext = link.Extent
		}
		c.rw(unsafe.Pointer(&ext), 4)
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerElevator implements nox_xxx_XFerElevator_4F53D0.
func (c *Codec) XFerElevator(obj *server.Object) int {
	ud := (*server.ElevatorUpdateData)(obj.UpdateData)
	saved := obj.Field34
	ver := int16(61)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 61 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	c.rw(unsafe.Pointer(&ud.Field_2), 4)
	if ver >= 41 {
		c.rw(unsafe.Pointer(&ud.Field_4), 4)
	}
	if ver >= 61 {
		c.rw(unsafe.Pointer(&ud.Field_3), 1)
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerElevatorShaft implements nox_xxx_XFerElevatorShaft_4F54A0.
func (c *Codec) XFerElevatorShaft(obj *server.Object) int {
	ud := (*server.ElevatorUpdateData)(obj.UpdateData)
	saved := obj.Field34
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	c.rw(unsafe.Pointer(&ud.Field_2), 4)
	return c.finishInventory(ver, obj, saved)
}

// XFerMover implements nox_xxx_XFerMover_4F5730.
func (c *Codec) XFerMover(obj *server.Object) int {
	ud := (*server.MoverUpdateData)(obj.UpdateData)
	saved := obj.Field34
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	c.rw(unsafe.Pointer(&ud.Field_1), 4)
	c.rw(unsafe.Pointer(&ud.Field_2), 4)
	c.rw(unsafe.Pointer(&ud.Field_8), 4)
	if ver >= 41 {
		c.rw(unsafe.Pointer(&ud.Field_0), 1)
		if c.isReadOnly() {
			c.rw(unsafe.Pointer(&ud.Field_4), 4)
			c.rw(unsafe.Pointer(&ud.Field_6), 4)
		} else {
			var val uint32
			if wp := (*server.Waypoint)(unsafe.Pointer(uintptr(ud.Field_3))); wp != nil {
				val = wp.Index
			}
			c.rw(unsafe.Pointer(&val), 4)
			val = 0
			if wp := (*server.Waypoint)(unsafe.Pointer(uintptr(ud.Field_5))); wp != nil {
				val = wp.Index
			}
			c.rw(unsafe.Pointer(&val), 4)
		}
	}
	if ver >= 42 {
		c.rw(unsafe.Pointer(&obj.SpeedBase), 4)
		c.rw(unsafe.Pointer(&obj.SpeedCur), 4)
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerGlyph implements nox_xxx_XFerGlyph_4F5890.
func (c *Codec) XFerGlyph(obj *server.Object) int {
	gd := (*server.GlyphInitData)(obj.InitData)
	saved := obj.Field34
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	if ver < 41 {
		var unused uint32
		c.rw(unsafe.Pointer(&unused), 4)
	}
	c.rw(unsafe.Pointer(&obj.Direction1), 1)
	c.rw(unsafe.Pointer(&gd.SpellArg.Pos.X), 4)
	c.rw(unsafe.Pointer(&gd.SpellArg.Pos.Y), 4)
	c.rw(unsafe.Pointer(&gd.SpellsCnt), 1)
	cnt := int(byte(gd.SpellsCnt))
	if cnt > len(gd.Spells) {
		return 0
	}
	if c.isReadOnly() {
		if ver < 31 {
			c.rw(unsafe.Pointer(&gd.Spells), 20)
		} else {
			var buf [256]byte
			for k := 0; k < cnt; k++ {
				var slen uint8
				c.rw(unsafe.Pointer(&slen), 1)
				c.rw(unsafe.Pointer(&buf[0]), uintptr(slen))
				buf[slen] = 0
				gd.Spells[k] = uint32(c.h.SpellIDByName(string(buf[:slen])))
			}
		}
		obj.Direction2 = obj.Direction1
		gd.SpellArg.Obj = nil
	} else {
		for k := 0; k < cnt; k++ {
			name := c.h.SpellNameByID(int(gd.Spells[k]))
			b := []byte(name)
			slen := uint8(len(b))
			c.rw(unsafe.Pointer(&slen), 1)
			if len(b) > 0 {
				c.rw(unsafe.Pointer(&b[0]), uintptr(slen))
			}
		}
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerInvLight implements nox_xxx_XFerInvLight_4F5AA0.
func (c *Codec) XFerInvLight(obj *server.Object) int {
	saved := obj.Field34
	var raw [140]byte
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	if !c.isReadOnly() {
		c.h.CopyLightFromDrawable(obj, &raw)
	}
	c.h.ReadWriteColorLight(&raw, ver, func(p unsafe.Pointer, n uint32) { c.rw(p, uintptr(n)) })
	if c.isReadOnly() {
		if ver < 2 {
			c.h.ClampLegacyLight(&raw)
		}
		if c.h.HasGameFlag(6291456) {
			copy(obj.Field189.Light[:], raw[:])
		}
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerSentry implements nox_xxx_XFerSentry_4F5E50.
func (c *Codec) XFerSentry(obj *server.Object) int {
	ud := (*SentryUpdate)(obj.UpdateData)
	saved := obj.Field34
	ver := int16(61)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 61 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	c.rw(unsafe.Pointer(&ud.Initial), 4)
	c.rw(unsafe.Pointer(&ud.Field8), 4)
	if c.isReadOnly() || c.h.HasGameFlag(0x200000) {
		ud.Current = ud.Initial
	}
	if ver >= 61 {
		c.rw(unsafe.Pointer(&ud.Current), 4)
	}
	return c.finishInventory(ver, obj, saved)
}
