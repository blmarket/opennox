package xfer

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func (c *Codec) readWriteModif4(obj *server.Object) {
	var attrs [5]uint32
	var buf [256]byte
	if c.isReadOnly() {
		for i := 0; i < 4; i++ {
			var n uint8
			c.rw(unsafe.Pointer(&n), 1)
			c.rw(unsafe.Pointer(&buf[0]), uintptr(n))
			buf[n] = 0
			id := c.h.ModifierIDByName(string(buf[:n]))
			attrs[i] = uint32(c.h.ModifierDescByID(id))
		}
		attrs[4] = ^uint32(0)
		c.h.SetItemModifiers(obj, &attrs)
	} else {
		arr := (*server.ModifierInitData)(obj.InitData)
		for _, ent := range arr.Modifiers {
			if ent != nil {
				strPtr := unsafe.Pointer(ent.NamePtr())
				n := uint8(cStrLen(strPtr))
				c.rw(unsafe.Pointer(&n), 1)
				c.rw(strPtr, uintptr(n))
			} else {
				var n uint8
				c.rw(unsafe.Pointer(&n), 1)
			}
		}
	}
}

// XFerSpellReward implements nox_xxx_XFerSpellReward_4F5F30.
func (c *Codec) XFerSpellReward(obj *server.Object) int {
	spellDst := (*uint8)(obj.UseData.Ptr)
	saved := obj.Field34
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	var buf [128]byte
	ro := c.isReadOnly()
	if ver >= 31 && ro {
		readSpell := func() (uint8, bool) {
			var n uint8
			c.rw(unsafe.Pointer(&n), 1)
			if n >= 0x80 {
				return 0, false
			}
			c.rw(unsafe.Pointer(&buf[0]), uintptr(n))
			buf[n] = 0
			return uint8(c.h.SpellIDByName(string(buf[:n]))), true
		}
		if ver >= 41 {
			sp, ok := readSpell()
			if !ok {
				return 0
			}
			*spellDst = sp
		} else {
			if _, ok := readSpell(); !ok {
				return 0
			}
			v5, ok := readSpell()
			if !ok {
				return 0
			}
			v6, ok := readSpell()
			if !ok {
				return 0
			}
			*spellDst = v5
			if v6 != 0 {
				*spellDst = v6
			}
		}
	} else if ver < 31 && ro {
		var v12, v9, v8, v11 uint8
		c.rw(unsafe.Pointer(&v12), 1)
		c.rw(unsafe.Pointer(&v9), 1)
		c.rw(unsafe.Pointer(&v8), 1)
		if v9 >= 0x89 {
			v9 = 0
		}
		if v8 >= 0x89 {
			v8 = 0
		}
		*spellDst = v9
		if v8 != 0 {
			*spellDst = v8
		}
		if uint16(ver) == 10 {
			c.rw(unsafe.Pointer(&v11), 1)
		}
	} else {
		name := c.h.SpellNameByID(int(*spellDst))
		n := uint8(copy(buf[:], name))
		c.rw(unsafe.Pointer(&n), 1)
		c.rw(unsafe.Pointer(&buf[0]), uintptr(n))
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerAbilityReward implements nox_xxx_XFerAbilityReward_4F6240.
func (c *Codec) XFerAbilityReward(obj *server.Object) int {
	abilDst := (*uint8)(obj.UseData.Ptr)
	saved := obj.Field34
	ver := int16(61)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 61 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	var buf [128]byte
	name := c.h.AbilityNameByID(int(*abilDst))
	n := uint8(copy(buf[:len(buf)-1], name))
	buf[n] = 0
	c.rw(unsafe.Pointer(&n), 1)
	if n >= 0x80 {
		return 0
	}
	c.rw(unsafe.Pointer(&buf[0]), uintptr(n))
	buf[n] = 0
	*abilDst = uint8(c.h.AbilityIDByName(string(buf[:n])))
	return c.finishInventory(ver, obj, saved)
}

// XFerFieldGuide implements nox_xxx_XFerFieldGuide_4F6390.
func (c *Codec) XFerFieldGuide(obj *server.Object) int {
	guide := (*server.FieldGuideUseData)(obj.UseData.Ptr)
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
		var n uint8
		c.rw(unsafe.Pointer(&n), 1)
		if n >= 0x40 {
			return 0
		}
		c.rw(unsafe.Pointer(&guide.CreatureBuf[0]), uintptr(n))
		guide.CreatureBuf[n] = 0
	} else {
		n := uint8(cStrLenSlice(guide.CreatureBuf[:]))
		c.rw(unsafe.Pointer(&n), 1)
		c.rw(unsafe.Pointer(&guide.CreatureBuf[0]), uintptr(n))
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerWeapon implements nox_xxx_XFerWeapon_4F64A0.
func (c *Codec) XFerWeapon(obj *server.Object) int {
	saved := obj.Field34
	ver := int16(64)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 64 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	if ver < 11 && c.isReadOnly() {
		var zero [5]uint32
		c.h.SetItemModifiers(obj, &zero)
		return 1
	}
	c.readWriteModif4(obj)
	if ver >= 41 {
		cls := obj.ObjClass
		sub := obj.ObjSubClass
		hasCharges := (cls&0x1000) != 0 && (sub&0x47F0000) != 0
		if (ver >= 62 || (cls&0x1000) == 0 || (sub&0x4000000) == 0) && hasCharges {
			wu := (*WeaponUse)(obj.UseData.Ptr)
			cur := wu.Current
			lim := wu.Limit
			val := wu.Value
			c.rw(unsafe.Pointer(&cur), 1)
			c.rw(unsafe.Pointer(&lim), 1)
			if ver >= 61 {
				c.rw(unsafe.Pointer(&val), 4)
			}
			wu.Restore(cur, lim, val, c.h.HasGameFlag(4096))
		}
	}
	if ver >= 42 {
		hp := c.h.UnitGetHP(obj)
		c.rw(unsafe.Pointer(&hp), 2)
		hpPtr := obj.HealthData
		if hp > hpPtr.Max {
			hp = hpPtr.Max
		}
		if c.isReadOnly() {
			if c.h.IsSwitchToSolo() || c.h.IsNotMultiplayer() || (c.h.HasGameFlag(4096) && c.h.Flag419EA0()) {
				c.h.UnitSetHP(obj, hp)
			} else if defHP, ok := c.h.WeaponDefaultDurability(int(obj.TypeInd)); ok {
				hpPtr.Max = defHP
				hpPtr.Field2 = defHP
				c.h.UnitSetHP(obj, defHP)
			}
		}
	}
	if uint16(ver) == 63 {
		var dummy uint8
		c.rw(unsafe.Pointer(&dummy), 1)
	}
	if ver >= 64 {
		c.rw(unsafe.Pointer(&(*ItemUpdate)(obj.UpdateData).Field4), 4)
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerArmor implements nox_xxx_XFerArmor_4F6860.
func (c *Codec) XFerArmor(obj *server.Object) int {
	saved := obj.Field34
	ver := int16(62)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 62 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	if ver < 11 && c.isReadOnly() {
		var zero [5]uint32
		c.h.SetItemModifiers(obj, &zero)
		return 1
	}
	c.readWriteModif4(obj)
	if ver >= 41 {
		hp := c.h.UnitGetHP(obj)
		c.rw(unsafe.Pointer(&hp), 2)
		hpPtr := obj.HealthData
		if hp > hpPtr.Max {
			hp = hpPtr.Max
		}
		if c.isReadOnly() {
			if c.h.IsSwitchToSolo() || c.h.IsNotMultiplayer() || (c.h.HasGameFlag(4096) && c.h.Flag419EA0()) {
				c.h.UnitSetHP(obj, hp)
			} else if defHP, ok := c.h.ArmorDefaultDurability(int(obj.TypeInd)); ok {
				hpPtr.Max = defHP
				hpPtr.Field2 = defHP
				c.h.UnitSetHP(obj, defHP)
			}
		}
	}
	if uint16(ver) == 61 {
		var dummy uint8
		c.rw(unsafe.Pointer(&dummy), 1)
	}
	if ver >= 62 {
		c.rw(unsafe.Pointer(&(*ItemUpdate)(obj.UpdateData).Field4), 4)
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerAmmo implements nox_xxx_XFerAmmo_4F6B20.
func (c *Codec) XFerAmmo(obj *server.Object) int {
	au := (*AmmoUse)(obj.UseData.Ptr)
	saved := obj.Field34
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	c.readWriteModif4(obj)
	if c.isReadOnly() {
		var f1, f0 uint8
		c.rw(unsafe.Pointer(&f1), 1)
		c.rw(unsafe.Pointer(&f0), 1)
		if c.h.HasGameFlag(4096) {
			au.Field2 = 0
		}
		au.Field1 = f1
		au.Field0 = f0
	} else {
		c.rw(unsafe.Pointer(&au.Field1), 1)
		c.rw(unsafe.Pointer(&au.Field0), 1)
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerTeam implements nox_xxx_XFerTeam_4F6D20.
func (c *Codec) XFerTeam(obj *server.Object) int {
	saved := obj.Field34
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	c.readWriteModif4(obj)
	if c.isReadOnly() && (obj.ObjClass&0x10000000) != 0 {
		*(*types.Pointf)(obj.UpdateData) = obj.PosVec
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerGold implements nox_xxx_XFerGold_4F6EC0.
func (c *Codec) XFerGold(obj *server.Object) int {
	saved := obj.Field34
	ver := int16(60)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	c.rw(obj.InitData, 4)
	return c.finishInventory(ver, obj, saved)
}

// XFerObelisk implements nox_xxx_XFerObelisk_4F6F60.
func (c *Codec) XFerObelisk(obj *server.Object) int {
	saved := obj.Field34
	ver := int16(61)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 61 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	if ver >= 61 {
		var flag uint8
		c.rw(obj.UpdateData, 4)
		if c.h.HasGameFlag(2048) && c.h.ObeliskOnMinimap(obj.Extent) {
			flag = 1
		}
		c.rw(unsafe.Pointer(&flag), 1)
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerToxicCloud implements nox_xxx_XFerToxicCloud_4F70A0.
func (c *Codec) XFerToxicCloud(obj *server.Object) int {
	saved := obj.Field34
	ver := int16(61)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 61 || ver <= 0 {
		return 0
	}
	if c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	c.rw(obj.UpdateData, 4)
	return c.finishInventory(ver, obj, saved)
}

// XFerMonsterGen implements nox_xxx_XFerMonsterGen_4F7130.
func (c *Codec) XFerMonsterGen(obj *server.Object) int {
	gen := (*server.MonsterGenUpdateData)(obj.UpdateData)
	limits := (*GeneratorLimits)(unsafe.Pointer(&gen.Field80))
	saved := obj.Field34
	edit := obj.Field189
	ver := int16(63)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 63 || ver <= 0 || c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	rateCnt := uint8(3)
	c.rw(unsafe.Pointer(&rateCnt), 1)
	if rateCnt > 3 {
		return 0
	}
	for i := range limits.Rates[:rateCnt] {
		c.rw(unsafe.Pointer(&limits.Rates[i]), 1)
	}
	c.rw(unsafe.Pointer(&limits.Difficulty[3]), 1)
	c.rw(unsafe.Pointer(&limits.MaxActive), 1)
	c.rw(unsafe.Pointer(&gen.Frame88), 4)
	for i, field := range []*uint32{&gen.Field48, &gen.Field56, &gen.Field72, &gen.Field64} {
		cb := (*server.ScriptCallback)(unsafe.Pointer(field))
		c.ReadWriteScriptHandler(cb, GeneratorScript(edit, 15+i))
	}
	if c.isReadOnly() {
		var groupCnt uint8
		c.rw(unsafe.Pointer(&groupCnt), 1)
		if groupCnt > 3 {
			return 0
		}
		var nameBuf [256]byte
		for g := uintptr(0); g < uintptr(groupCnt); g++ {
			var mobCnt uint8
			c.rw(unsafe.Pointer(&mobCnt), 1)
			if mobCnt > 4 {
				return 0
			}
			for j := uintptr(0); j < uintptr(mobCnt); j++ {
				var slen uint8
				c.rw(unsafe.Pointer(&slen), 1)
				c.rw(unsafe.Pointer(&nameBuf[0]), uintptr(slen))
				nameBuf[slen] = 0
				mob := c.h.NewObjectByTypeID(string(nameBuf[:slen]))
				if mob == nil {
					return 0
				}
				var tocID uint16
				var crc uint32
				c.rw(unsafe.Pointer(&tocID), 2)
				c.readMaybeAlign(unsafe.Pointer(&crc), 4)
				if c.h.CallObjectXFer(mob) == 0 {
					return 0
				}
				gen.Field0[j+4*g] = mob
			}
		}
	} else {
		groupCnt := uint8(3)
		c.rw(unsafe.Pointer(&groupCnt), 1)
		for g := uintptr(0); g < 3; g++ {
			var cnt uint8
			for j := uintptr(0); j < 4; j++ {
				if gen.Field0[4*g+j] != nil {
					cnt++
				}
			}
			c.rw(unsafe.Pointer(&cnt), 1)
			for j := uintptr(0); j < 4; j++ {
				mob := gen.Field0[4*g+j]
				if mob != nil {
					nm := []byte(c.h.ObjectTypeName(mob))
					n := uint8(len(nm))
					c.rw(unsafe.Pointer(&n), 1)
					if len(nm) > 0 {
						c.rw(unsafe.Pointer(&nm[0]), uintptr(n))
					}
					c.h.SaveObject(mob)
				}
			}
		}
	}
	if ver >= 62 {
		diffCnt := uint8(3)
		c.rw(unsafe.Pointer(&diffCnt), 1)
		if diffCnt > 3 {
			return 0
		}
		for i := range limits.Difficulty[:diffCnt] {
			c.rw(unsafe.Pointer(&limits.Difficulty[i]), 1)
		}
	}
	if ver >= 63 {
		c.rw(unsafe.Pointer(&gen.Field92), 4)
	}
	return c.finishInventory(ver, obj, saved)
}

// XFerRewardMarker implements nox_xxx_XFerRewardMarker_4F74D0.
func (c *Codec) XFerRewardMarker(obj *server.Object) int {
	r := (*RewardMarkerInit)(obj.InitData)
	saved := obj.Field34
	ver := int16(63)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 63 || ver <= 0 || c.ReadWriteObjData(obj, int32(ver)) == 0 {
		return 0
	}
	c.rw(unsafe.Pointer(&r.Field0), 4)
	c.rw(unsafe.Pointer(&r.Field4), 4)
	var buf [256]byte
	rwList := func(flags []byte, nameToN func(string) int, nameByN func(int) string) bool {
		var cnt uint16
		for _, v := range flags {
			if v == 1 {
				cnt++
			}
		}
		c.rw(unsafe.Pointer(&cnt), 2)
		if c.isReadOnly() {
			for i := uint16(0); i < cnt; i++ {
				var n uint8
				c.rw(unsafe.Pointer(&n), 1)
				c.rw(unsafe.Pointer(&buf[0]), uintptr(n))
				buf[n] = 0
				if !SetRewardFlag(flags, nameToN(string(buf[:n]))) {
					return false
				}
			}
		} else {
			for i, v := range flags {
				if v != 0 {
					nm := []byte(nameByN(i))
					n := uint8(len(nm))
					c.rw(unsafe.Pointer(&n), 1)
					if len(nm) > 0 {
						c.rw(unsafe.Pointer(&nm[0]), uintptr(n))
					}
				}
			}
		}
		return true
	}
	if !rwList(r.Spells[:], c.h.SpellIDByName, c.h.SpellNameByID) {
		return 0
	}
	if !rwList(r.Abilities[:], c.h.AbilityIDByName, c.h.AbilityNameByID) {
		return 0
	}
	if !rwList(r.Guides[:], c.h.GuideIDByName, c.h.GuideNameByID) {
		return 0
	}
	c.rw(unsafe.Pointer(&r.Field196), 4)
	c.rw(unsafe.Pointer(&r.Field192), 4)
	c.rw(unsafe.Pointer(&r.Field200), 4)
	c.rw(unsafe.Pointer(&r.Field204), 4)
	c.rw(unsafe.Pointer(&r.Field208), 4)
	if ver >= 62 {
		c.rw(unsafe.Pointer(&r.Field212), 4)
	}
	if ver >= 63 {
		c.rw(unsafe.Pointer(&r.Flags), 1)
	}
	return c.finishInventory(ver, obj, saved)
}
