package xfer

import (
	"io"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

func (c *Codec) isReadOnly() bool {
	return c.h.CryptFile().ReadOnly()
}

func (c *Codec) rw(p unsafe.Pointer, n uintptr) int {
	if n == 0 {
		return 1
	}
	buf := unsafe.Slice((*byte)(p), int(n))
	_, err := c.h.CryptFile().ReadWrite(buf)
	if err != nil {
		return 0
	}
	return 1
}

func (c *Codec) readMaybeAlign(p unsafe.Pointer, n uintptr) {
	buf := unsafe.Slice((*byte)(p), int(n))
	c.h.CryptFile().ReadMaybeAlign(buf)
}

func (c *Codec) seekCur(off int64) {
	c.h.CryptFile().Seek(off, io.SeekCurrent)
}

func (c *Codec) finishInventory(ver int16, obj *server.Object, savedField34 uint32) int {
	if obj.Field34 == 0 || !c.isReadOnly() || c.ReadInventory(uint16(ver), obj, int(obj.Field34)) != 0 {
		obj.Field34 = savedField34
		return 1
	}
	return 0
}

// ReadInventory implements nox_xxx_xfer_4F3E30.
func (c *Codec) ReadInventory(ver uint16, holder *server.Object, count int) int {
	if count <= 0 {
		return 1
	}
	for i := 0; i < count; i++ {
		var typeID uint16
		if ver < 0x3C {
			var slen uint8
			var nameBuf [256]byte
			c.rw(unsafe.Pointer(&slen), 1)
			c.rw(unsafe.Pointer(&nameBuf[0]), uintptr(slen))
			nameBuf[slen] = 0
			typeID = uint16(c.h.ObjectTypeIDByName(string(nameBuf[:slen])))
			if typeID == 0 {
				return 0
			}
		} else {
			var tocID uint16
			c.rw(unsafe.Pointer(&tocID), 2)
			typeID = uint16(c.h.ObjectTOCtoTypeID(tocID))
			if typeID == 0 {
				return 0
			}
		}
		var crc uint32
		c.readMaybeAlign(unsafe.Pointer(&crc), 4)
		item := c.h.NewObjectWithTypeInd(int(typeID))
		if item == nil {
			return 0
		}
		if c.h.CallObjectXFer(item) == 0 {
			return 0
		}
		prevFirst := holder.InvFirstItem
		item.Field125 = nil
		item.InvNextItem = prevFirst
		if prevFirst != nil {
			prevFirst.Field125 = item
		}
		holder.InvFirstItem = item
		item.InvHolder = holder
	}
	return 1
}

// PlaceLoadedObject implements nox_xxx_servMapLoadPlaceObj_4F3F50.
func (c *Codec) PlaceLoadedObject(obj, parent *server.Object, offset *Int2) int {
	if c.h.HasGameFlag(0x400000) || c.h.UnitDefDd10(int(obj.TypeInd)) != 0 {
		if offset != nil {
			wall := c.h.MapWallSize()
			obj.PosVec.X = float32(float64(obj.PosVec.X) - float64(23*wall.X) + float64(offset.X) - 11.0)
			obj.PosVec.Y = float32(float64(obj.PosVec.Y) - float64(23*wall.Y) + float64(offset.Y) - 11.0)
		}
		if c.h.HasGameFlag(0x400000) {
			c.h.AddObjectToPendingList(obj)
			return 1
		}
		if c.h.HasGameFlag(0x200000) || c.h.UnitDefAllowPlace(int(obj.TypeInd)) {
			c.h.CreateObjectAt(obj, parent, obj.PosVec.X, obj.PosVec.Y)
			return 1
		}
		for it := obj.InvFirstItem; it != nil; {
			next := it.InvNextItem
			c.h.FreeObject(it)
			it = next
		}
		obj.InvFirstItem = nil
		c.h.FreeObject(obj)
		return 0
	}
	for it := obj.InvFirstItem; it != nil; {
		next := it.InvNextItem
		c.h.FreeObject(it)
		it = next
	}
	c.h.FreeObject(obj)
	return 0
}

// ReadObjectOldVer implements nox_xxx_readObjectOldVer_4F4170.
func (c *Codec) ReadObjectOldVer(obj *server.Object, subVer, ver int32) int {
	ro := c.isReadOnly()
	if ro {
		obj.Field34 = 0
	}
	c.rw(unsafe.Pointer(&obj.Extent), 4)
	origFlags := uint32(obj.ObjFlags)
	savedFlags := origFlags & 0x11408162
	c.rw(unsafe.Pointer(&savedFlags), 4)
	kept := origFlags & 0xEEBF7E9D
	if (origFlags & 0x40) != 0 {
		kept |= 0x40
	}
	obj.ObjFlags = object.Flags(kept | savedFlags)
	if ro {
		if (savedFlags & 0x1000000) != 0 {
			c.h.ObjectSetOn(obj)
		} else {
			c.h.ObjectSetOff(obj)
		}
	}
	if ro {
		if ver < 40 || subVer < 4 {
			var ipos [2]int32
			c.rw(unsafe.Pointer(&ipos[0]), 8)
			obj.PosVec.X = float32(float64(ipos[0]))
			obj.PosVec.Y = float32(float64(ipos[1]))
		} else {
			c.rw(unsafe.Pointer(&obj.PosVec.X), 4)
			c.rw(unsafe.Pointer(&obj.PosVec.Y), 4)
		}
		obj.NewPos = obj.PosVec
	} else {
		c.rw(unsafe.Pointer(&obj.PosVec.X), 4)
		c.rw(unsafe.Pointer(&obj.PosVec.Y), 4)
	}
	if ver >= 10 {
		slen := uint8(cStrLen(obj.IDPtr))
		c.rw(unsafe.Pointer(&slen), 1)
		if ro && slen != 0 {
			p := c.h.Calloc(1, uintptr(slen)+1)
			obj.IDPtr = p
			if p == nil {
				return 0
			}
		}
		strPtr := obj.IDPtr
		c.rw(strPtr, uintptr(slen))
		if strPtr != nil {
			unsafe.Slice((*byte)(strPtr), int(slen)+1)[int(slen)] = 0
		}
	}
	if ver >= 20 {
		c.rw(unsafe.Pointer(&obj.TeamVal.ID), 1)
	}
	if ver >= 30 {
		var invCnt uint8
		for it := obj.InvFirstItem; it != nil; it = it.InvNextItem {
			invCnt++
		}
		c.rw(unsafe.Pointer(&invCnt), 1)
		if ro {
			obj.Field34 = uint32(invCnt)
		}
	}
	if ver >= 40 {
		c.rw(unsafe.Pointer(&obj.ScriptIDVal), 4)
		if obj.ScriptIDVal == 0 && ro && !c.h.HasGameFlag(0x200000) && !c.h.HasGameFlag(0x400000) {
			obj.ScriptIDVal = c.h.NextObjectScriptID()
		}
		if subVer >= 2 {
			var cnt uint16
			for own := obj.Field129; own != nil; own = own.Field128 {
				if (uint8(own.ObjFlags)&0x20) == 0 && c.h.UnitDefAllowOwned(int(own.TypeInd)) {
					cnt++
				}
			}
			if subVer < 5 {
				cnt32 := uint32(cnt)
				c.rw(unsafe.Pointer(&cnt32), 4)
				cnt = uint16(cnt32)
			} else {
				c.rw(unsafe.Pointer(&cnt), 2)
			}
			if ro {
				for i := uint16(0); i < cnt; i++ {
					var ownedID int32
					c.rw(unsafe.Pointer(&ownedID), 4)
					if !c.h.HasGameFlag(0x200000) && !c.h.HasGameFlag(0x400000) {
						c.h.AddOwnedScriptRef(int32(obj.ScriptIDVal), ownedID)
					}
				}
			} else {
				for own := obj.Field129; own != nil; own = own.Field128 {
					if (uint8(own.ObjFlags)&0x20) == 0 && c.h.UnitDefAllowOwned(int(own.TypeInd)) {
						c.rw(unsafe.Pointer(&own.ScriptIDVal), 4)
					}
				}
			}
		}
		if subVer >= 3 {
			xs := obj.Field5 & 0x5E
			c.rw(unsafe.Pointer(&xs), 4)
			c.h.UnitUnsetXStatus(obj, 94)
			c.h.UnitSetXStatus(obj, xs)
		}
	}
	return 1
}

// ReadWriteObjData implements nox_xxx_mapReadWriteObjData_4F4530.
func (c *Codec) ReadWriteObjData(obj *server.Object, ver int32) int {
	savedField34 := int32(obj.Field34)
	ro := c.isReadOnly()
	var subVer int16
	if ver >= 40 || !ro {
		v := int16(64)
		c.rw(unsafe.Pointer(&v), 2)
		subVer = v
		if subVer > 64 {
			return 0
		}
	}
	if ver < 40 || subVer < 61 {
		return c.ReadObjectOldVer(obj, int32(subVer), ver)
	}
	if ro {
		obj.Field34 = 0
	}
	c.rw(unsafe.Pointer(&obj.Extent), 4)
	c.rw(unsafe.Pointer(&obj.ScriptIDVal), 4)
	if obj.ScriptIDVal == 0 && ro && !c.h.HasGameFlag(0x200000) && !c.h.HasGameFlag(0x400000) {
		obj.ScriptIDVal = c.h.NextObjectScriptID()
	}
	if ro {
		if subVer < 4 {
			var ipos [2]int32
			c.rw(unsafe.Pointer(&ipos[0]), 8)
			obj.PosVec.X = float32(float64(ipos[0]))
			obj.PosVec.Y = float32(float64(ipos[1]))
		} else {
			c.rw(unsafe.Pointer(&obj.PosVec.X), 4)
			c.rw(unsafe.Pointer(&obj.PosVec.Y), 4)
		}
		obj.NewPos = obj.PosVec
	} else {
		c.rw(unsafe.Pointer(&obj.PosVec.X), 4)
		c.rw(unsafe.Pointer(&obj.PosVec.Y), 4)
	}
	var hasExt uint8
	if c.h.HasExtendedObjData(obj) {
		hasExt = 1
	}
	c.rw(unsafe.Pointer(&hasExt), 1)
	if hasExt == 0 {
		return 1
	}
	origFlags := uint32(obj.ObjFlags)
	savedFlags := origFlags & 0x11408162
	c.rw(unsafe.Pointer(&savedFlags), 4)
	kept := origFlags & 0xEEBF7E9D
	if (origFlags & 0x40) != 0 {
		kept |= 0x40
	}
	obj.ObjFlags = object.Flags(kept | savedFlags)
	if ro {
		if (savedFlags & 0x1000000) != 0 {
			c.h.ObjectSetOn(obj)
		} else {
			c.h.ObjectSetOff(obj)
		}
	}
	slen := uint8(cStrLen(obj.IDPtr))
	c.rw(unsafe.Pointer(&slen), 1)
	if ro && slen != 0 {
		p := c.h.Calloc(1, uintptr(slen)+1)
		obj.IDPtr = p
		if p == nil {
			return 0
		}
	}
	strPtr := obj.IDPtr
	c.rw(strPtr, uintptr(slen))
	if strPtr != nil {
		unsafe.Slice((*byte)(strPtr), int(slen)+1)[int(slen)] = 0
	}
	c.rw(unsafe.Pointer(&obj.TeamVal.ID), 1)
	var invCnt uint8
	for it := obj.InvFirstItem; it != nil; it = it.InvNextItem {
		invCnt++
	}
	c.rw(unsafe.Pointer(&invCnt), 1)
	if ro {
		obj.Field34 = uint32(invCnt)
	}
	var cnt uint16
	for own := obj.Field129; own != nil; own = own.Field128 {
		if (uint8(own.ObjFlags)&0x20) == 0 && c.h.UnitDefAllowOwned(int(own.TypeInd)) {
			cnt++
		}
	}
	c.rw(unsafe.Pointer(&cnt), 2)
	if ro {
		for i := uint16(0); i < cnt; i++ {
			var ownedID int32
			c.rw(unsafe.Pointer(&ownedID), 4)
			if !c.h.HasGameFlag(0x200000) && !c.h.HasGameFlag(0x400000) {
				c.h.AddOwnedScriptRef(int32(obj.ScriptIDVal), ownedID)
			}
		}
	} else {
		for own := obj.Field129; own != nil; own = own.Field128 {
			if (uint8(own.ObjFlags)&0x20) == 0 && c.h.UnitDefAllowOwned(int(own.TypeInd)) {
				c.rw(unsafe.Pointer(&own.ScriptIDVal), 4)
			}
		}
	}
	xs := obj.Field5 & 0x5E
	c.rw(unsafe.Pointer(&xs), 4)
	c.h.UnitUnsetXStatus(obj, 94)
	c.h.UnitSetXStatus(obj, xs)
	if subVer >= 63 {
		var nameDst *byte
		if obj.Field189 != nil {
			nameDst = &obj.Field189.Handlers[0][0]
		}
		if res := c.ReadWriteScriptHandler(&obj.ScriptPickup, nameDst); res == 0 {
			return res
		}
	}
	if subVer >= 64 {
		delta := savedField34 - int32(c.h.GameFrame())
		c.rw(unsafe.Pointer(&delta), 4)
		if delta > 0 && ro && (uint32(obj.ObjFlags)&0x400000) != 0 {
			obj.Field32 = uint32(delta)
		}
	}
	return 1
}

// ReadLegacyScriptHandler implements sub_4F5540.
func (c *Codec) ReadLegacyScriptHandler(cb *server.ScriptCallback) int {
	if !c.isReadOnly() {
		return 0
	}
	c.h.ReadLegacyScript(cb)
	if c.h.HasGameFlag(0x400000) {
		return 1
	}
	cb.Func = -1
	return 0
}

// ReadWriteScriptHandler implements nox_xxx_xferReadScriptHandler_4F5580.
func (c *Codec) ReadWriteScriptHandler(cb *server.ScriptCallback, nameBuf *byte) int {
	ver := int32(1)
	c.rw(unsafe.Pointer(&ver), 2)
	if int16(ver) > 1 {
		return 0
	}
	var slen uint32
	if c.isReadOnly() {
		c.rw(unsafe.Pointer(&slen), 4)
		if slen >= 0x400 {
			return 0
		}
		var tmp [1024]byte
		c.rw(unsafe.Pointer(&tmp[0]), uintptr(slen))
		if slen != 0 {
			n := 0
			for n < len(tmp)-1 && tmp[n] != 0 {
				n++
			}
			if c.h.HasGameFlag(0x600000) {
				if nameBuf != nil {
					dst := unsafe.Slice(nameBuf, n+1)
					copy(dst, tmp[:n])
					dst[n] = 0
				}
			} else {
				cb.Func = c.h.ScriptIndexByEvent(string(tmp[:n]))
			}
		}
	} else {
		done := false
		if c.h.HasGameFlag(0x600000) {
			if nameBuf != nil {
				n := cStrLen(unsafe.Pointer(nameBuf))
				slen = uint32(n)
				c.rw(unsafe.Pointer(&slen), 4)
				c.rw(unsafe.Pointer(nameBuf), uintptr(n))
				done = true
			}
		} else if cb.Func != -1 {
			if name, ok := c.h.ScriptCallbackName(int(cb.Func)); ok {
				b := []byte(name)
				slen = uint32(len(b))
				c.rw(unsafe.Pointer(&slen), 4)
				if len(b) > 0 {
					c.rw(unsafe.Pointer(&b[0]), uintptr(len(b)))
				}
				done = true
			}
		}
		if !done {
			slen = 0
			c.rw(unsafe.Pointer(&slen), 4)
		}
	}
	c.rw(unsafe.Pointer(&cb.Flags), 4)
	return 1
}

// InterestingXFer implements nox_xxx_interesting_xfer_4D0010.
func (c *Codec) InterestingXFer(offset *Int2, nextExtent int32) int32 {
	for obj := c.h.FirstObjectUninited(); obj != nil; obj = c.h.NextObjectUninited(obj) {
		AssignMapExtent(obj, uint32(nextExtent))
		nextExtent++
	}
	for obj := c.h.FirstObjectUninited(); obj != nil; obj = c.h.NextObjectUninited(obj) {
		switch c.h.XFerKindByTypeName(c.h.ObjectTypeName(obj)) {
		case KindElevator, KindElevatorShaft:
			link := (*server.ElevatorUpdateData)(obj.UpdateData)
			target := c.h.ObjectByScriptID(int(link.Field_2))
			link.Target = target
			link.Field_2 = MapTargetExtent(target)
		case KindTransporter:
			link := (*TransporterLink)(obj.UpdateData)
			link.Target = c.h.ObjectByScriptID(int(link.Extent))
			link.Extent = MapTargetExtent(link.Target)
		case KindHole:
			dest := (*HoleDestination)(obj.CollideData)
			wall := c.h.MapWallSize()
			dest.X += uint32(offset.X) - 23*uint32(wall.X)
			dest.Y += uint32(offset.Y) - 23*uint32(wall.Y)
		case KindExit:
			dest := (*ExitDestination)(obj.CollideData)
			wall := c.h.MapWallSize()
			TranslatePoint(&dest.Pos, int32(uint32(offset.X)-23*uint32(wall.X)), int32(uint32(offset.Y)-23*uint32(wall.Y)))
		case KindMover:
			m := (*server.MoverUpdateData)(obj.UpdateData)
			wp := c.h.WaypointByExtent(uint32(m.Field_2))
			m.Field_2 = 0
			if wp != nil {
				m.Field_2 = int32(wp.Index)
			}
			m.Field_8 = MapTargetExtent(c.h.ObjectByScriptID(int(m.Field_8)))
		case KindGlyph:
			glyph := (*server.GlyphInitData)(obj.InitData)
			wall := c.h.MapWallSize()
			TranslatePoint(&glyph.SpellArg.Pos, int32(uint32(offset.X)-23*uint32(wall.X)), int32(uint32(offset.Y)-23*uint32(wall.Y)))
		}
	}
	return nextExtent
}

// DirectionToAngle implements nox_xxx_xferDirectionToAngle_509E00.
func (c *Codec) DirectionToAngle(x, y uint32) int32 {
	return c.h.DirectionToAngle(x, y)
}

// IndexedDirection implements nox_xxx_xferIndexedDirection_509E20.
func (c *Codec) IndexedDirection(dir int32, out *Int2) int32 {
	x, y, ret := c.h.IndexedDirection(dir)
	out.X = x
	out.Y = y
	return ret
}
