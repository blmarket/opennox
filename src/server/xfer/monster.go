package xfer

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func monsterWaypoints(ud *server.MonsterUpdateData) []uint32 {
	return unsafe.Slice(&ud.Field75, 16)
}

func monsterGlyphs(ud *server.MonsterUpdateData) []uint32 {
	return unsafe.Slice(&ud.Field511, 3)
}

// XFerReadMonsterBuffs implements nox_xxx_XFer_ReadMonsterBuffs_52AAB0.
func (c *Codec) XFerReadMonsterBuffs(obj *server.Object) int {
	ver := int16(2)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver < 1 || ver > 2 {
		return 0
	}
	count := c.h.CountMonsterBuffs(obj)
	c.rw(unsafe.Pointer(&count), 1)
	file := c.h.CryptFile()
	if file.ReadOnly() {
		for range count {
			name, _ := file.ReadString8()
			enc, ok := server.ParseEnchant(name)
			if !ok {
				return 0
			}
			level, _ := file.ReadU8()
			duration, _ := file.ReadU32()
			c.h.ApplyEnchantSpell(obj, enc, int(level))
			obj.BuffsDur[enc] = uint16(duration)
			if enc == server.ENCHANT_SHIELD && ver >= 2 {
				value, _ := file.ReadU32()
				if shield := c.h.ShieldDurSpell(obj); shield != nil {
					shield.Field72 = int32(value)
				}
			}
		}
		return 1
	}
	for id := c.h.FirstBuffID(); id != -1; id = c.h.NextBuffID(id) {
		if !c.h.TestUnitBuff(obj, id) {
			continue
		}
		file.WriteString8(server.EnchantID(id).String())
		file.WriteU8(c.h.BuffPower(obj, id))
		file.WriteU32(c.h.BuffTimer(obj, id))
		if id == int(server.ENCHANT_SHIELD) {
			value := uint32(100)
			if shield := c.h.ShieldDurSpell(obj); shield != nil {
				value = uint32(shield.Field72)
			}
			file.WriteU32(value)
		}
	}
	return 1
}

// XFerActionItem implements sub_52A440.
func (c *Codec) XFerActionItem(act *server.AIStackItem, delta int32) int {
	var nameBuf [256]byte
	nm := c.h.StackActionNameByID(int(act.Action))
	slen := uint8(copy(nameBuf[:len(nameBuf)-1], nm))
	nameBuf[slen] = 0
	c.rw(unsafe.Pointer(&slen), 1)
	c.rw(unsafe.Pointer(&nameBuf[0]), uintptr(slen))
	nameBuf[slen] = 0
	actID := c.h.StackActionIDByName(string(nameBuf[:slen]))
	act.Action = uint32(actID)
	argCnt := c.h.StackActionArgCount(actID)
	c.rw(unsafe.Pointer(&argCnt), 1)
	type actionArg struct {
		Lo, Hi uint32
	}
	args := unsafe.Slice((*actionArg)(unsafe.Pointer(&act.Args[0])), int(argCnt))
	for i := range args {
		argPtr := unsafe.Pointer(&args[i])
		kind := c.h.StackActionArgKind(int(act.Action), i)
		switch kind {
		case 0:
			c.rw(argPtr, 8)
		case 1:
			if c.isReadOnly() {
				c.rw(argPtr, 4)
			} else if v := args[i].Lo; v != 0 {
				ref := (*server.Object)(unsafe.Pointer(uintptr(v)))
				c.rw(unsafe.Pointer(&ref.ScriptIDVal), 4)
			} else {
				var zero int32
				c.rw(unsafe.Pointer(&zero), 4)
			}
		case 2:
			if c.isReadOnly() {
				c.rw(argPtr, 4)
			} else if v := args[i].Lo; v != 0 {
				c.rw(unsafe.Pointer(uintptr(v)), 4)
			} else {
				var zero int32
				c.rw(unsafe.Pointer(&zero), 4)
			}
		case 3, 4, 6:
			c.rw(argPtr, 4)
		case 5:
			c.rw(argPtr, 4)
			if c.isReadOnly() {
				c.h.AssignIfGreater((*int32)(argPtr), delta)
			}
		case 7:
			c.rw(argPtr, 1)
		default:
			return int(kind)
		}
	}
	return c.rw(unsafe.Pointer(&act.Field5), 4)
}

// XFerActionData implements nox_xxx_XFer_ActionData_529CE0.
func (c *Codec) XFerActionData(obj *server.Object) int {
	d := obj.UpdateData
	ud := (*server.MonsterUpdateData)(d)
	file := c.h.CryptFile()
	reading := file.ReadOnly()
	ver := int16(4)
	c.rw(unsafe.Pointer(&ver), 2)
	if ver > 4 {
		return 0
	}
	if ver >= 2 {
		var enabled byte
		if c.h.HasGameFlag(1) && !c.h.HasGameFlag(0x400000) {
			enabled = 1
		}
		c.rw(unsafe.Pointer(&enabled), 1)
		if enabled == 0 {
			return 1
		}
	}
	frame := c.h.GameFrame()
	c.rw(unsafe.Pointer(&frame), 4)
	delta := int32(c.h.GameFrame() - frame)
	raw := unsafe.Slice((*byte)(d), unsafe.Sizeof(*ud))
	field := func(off int, size uintptr) { c.rw(unsafe.Pointer(&raw[off]), size) }
	adjust := func(off int) { c.h.AssignIfGreater((*int32)(unsafe.Pointer(&raw[off])), delta) }
	timer := func(off int) { field(off, 4); adjust(off) }
	var reserved uint32
	c.rw(unsafe.Pointer(&reserved), 4)
	field(8, 4)
	if ud.Field2 > 32 {
		return 0
	}
	field(12, 8*uintptr(ud.Field2))
	field(268, 4)
	field(272, 8)
	field(280, 4)
	field(284, 1)
	if reading {
		adjust(280)
	}
	field(296, 4)
	count := int32(ud.Field74)
	if count > 16 {
		return 0
	}
	reserved = 0
	wps := monsterWaypoints(ud)
	for i := int32(0); i < count; i++ {
		if reading {
			idx, _ := file.ReadU32()
			wps[i] = uint32(uintptr(unsafe.Pointer(c.h.WaypointByIndex(idx))))
		} else {
			c.rw(unsafe.Pointer(uintptr(wps[i])), 4)
		}
		reserved++
	}
	field(364, 4)
	field(368, 8)
	field(376, 4)
	field(380, 8)
	var sndName string
	if reading {
		sndName, _ = file.ReadString8()
	} else {
		sndName = sound.ID(ud.Field97).String()
		file.WriteString8(sndName)
	}
	ud.Field97 = uint32(sound.ByName(sndName))
	field(396, 8)
	field(404, 4)
	if reading {
		adjust(404)
	}
	for _, off := range []int{481, 482, 483} {
		field(off, 1)
	}
	if ver < 3 {
		c.rw(unsafe.Pointer(&reserved), 4)
	}
	field(496, 4)
	field(500, 8)
	if reading {
		adjust(496)
	}
	c.rw(unsafe.Pointer(&reserved), 4)
	timer(536)
	timer(540)
	field(544, 1)
	top := int(int8(uint8(ud.AIStackInd)))
	if top >= 24 {
		return 0
	}
	for i := 0; i <= top; i++ {
		c.XFerActionItem(&ud.AIStack[i], delta)
	}

	reference := func(off int, netCode bool) {
		if reading {
			field(off, 4)
			return
		}
		var target *server.Object
		if netCode {
			target = c.h.ObjectByNetCode(int(*(*uint32)(unsafe.Pointer(&raw[off]))))
		} else {
			target = (*server.Object)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(&raw[off])))))
		}
		var id uint32
		if target != nil {
			id = uint32(target.ScriptIDVal)
		}
		file.WriteU32(id)
	}
	field(1129, 1)
	if ud.Field282_1 > 16 {
		return 0
	}
	for i := 0; i < int(ud.Field282_1); i++ {
		if !reading {
			_ = c.h.NewPlayerTypeID()
		}
		reference(1132+4*i, false)
	}
	reference(1196, false)
	timer(1204)
	field(2096, 4)
	field(2100, 4)
	field(2104, 1)
	field(2105, 1)
	portrait := ud.DialogPortraitBuf[:]
	size := byte(cStrLenSlice(portrait))
	c.rw(unsafe.Pointer(&size), 1)
	if int(size) >= len(portrait) {
		return 0
	}
	field(2106, uintptr(size))
	ud.DialogPortraitBuf[size] = 0
	if ver < 4 {
		return 1
	}
	field(4, 4)
	field(288, 4)
	field(292, 4)
	reference(392, true)
	field(492, 4)
	for _, off := range []int{508, 512, 516, 520, 528, 532} {
		timer(off)
	}
	field(524, 4)
	timer(548)
	field(1128, 1)
	reference(1200, true)
	timer(1208)
	timer(1212)
	reference(1216, false)
	field(2172, 1)
	if ud.Field543_0 > 8 {
		return 0
	}
	for i := 0; i < int(ud.Field543_0); i++ {
		reference(2140+4*i, true)
	}
	return 1
}

// MonsterRecord wraps monster/NPC serialization state across format versions.
type MonsterRecord struct {
	c            *Codec
	obj          *server.Object
	ud           *server.MonsterUpdateData
	d            unsafe.Pointer
	npc, reading bool
	ver          int16
}

// NewMonsterRecord builds a MonsterRecord bound to c for direct section operations/tests.
func (c *Codec) NewMonsterRecord(obj *server.Object, ud unsafe.Pointer, npc, reading bool, ver int16) MonsterRecord {
	return MonsterRecord{
		c:       c,
		obj:     obj,
		ud:      (*server.MonsterUpdateData)(ud),
		d:       ud,
		npc:     npc,
		reading: reading,
		ver:     ver,
	}
}

func (r MonsterRecord) since(monster, npc int16) bool {
	return r.npc && r.ver >= npc || !r.npc && r.ver >= monster
}

func (r MonsterRecord) field(off int, size uintptr) {
	raw := unsafe.Slice((*byte)(r.d), unsafe.Sizeof(server.MonsterUpdateData{}))
	r.c.rw(unsafe.Pointer(&raw[off]), size)
}

// Handlers transfers direction and script callback handlers.
func (r MonsterRecord) Handlers() {
	var dir Int2
	if !r.reading {
		r.c.IndexedDirection(int32(int16(r.obj.Direction1)), &dir)
	}
	r.c.rw(unsafe.Pointer(&dir), 8)
	names := unsafe.Pointer(r.obj.Field189)
	raw := unsafe.Slice((*byte)(r.d), unsafe.Sizeof(server.MonsterUpdateData{}))
	handler := func(off, nameOff int) {
		cb := (*server.ScriptCallback)(unsafe.Pointer(&raw[off]))
		if !r.npc && r.ver < 3 {
			r.c.ReadLegacyScriptHandler(cb)
			return
		}
		var str *byte
		if names != nil {
			nb := unsafe.Slice((*byte)(names), nameOff+1)
			str = &nb[nameOff]
		}
		r.c.ReadWriteScriptHandler(cb, str)
	}
	handler(1232, 640)
	handler(1264, 896)
	r.field(1220, 2)
	handler(1224, 768)
	if r.since(31, 32) {
		for i, off := range []int{1240, 1248, 1256, 1272, 1280, 1288} {
			handler(off, 1024+i*128)
		}
		if r.since(52, 50) {
			handler(1296, 1792)
		}
	}
	if r.reading {
		angle := server.Dir16(r.c.DirectionToAngle(uint32(dir.X), uint32(dir.Y)))
		r.obj.Direction1 = angle
		r.obj.Direction2 = angle
	}
	if r.npc || r.ver >= 11 {
		var unused uint32
		r.c.rw(unsafe.Pointer(&unused), 4)
	}
}

func (r MonsterRecord) colors() {
	for i := range r.ud.Color {
		color := unsafe.Pointer(&r.ud.Color[i])
		r.c.rw(color, 3)
		if r.reading {
			r.c.h.SetNPCColor(r.obj, byte(i), color)
		}
	}
}

func (r MonsterRecord) spellTable() bool {
	if r.ver < 34 {
		r.field(1488, 137*4)
		return true
	}
	f := r.c.h.CryptFile()
	entries := unsafe.Slice(&r.ud.Field372, 137)
	if r.reading {
		clear(entries)
		count, err := f.ReadU32()
		if err != nil || count > uint32(len(entries)) {
			return false
		}
		for range count {
			name, err := f.ReadString8()
			if err != nil {
				return false
			}
			idx := max(0, int(spell.ParseID(name)))
			value, err := f.ReadU32()
			if err != nil {
				return false
			}
			if idx < len(entries) {
				entries[idx] = value
			}
		}
	} else {
		var count uint32
		for _, v := range entries {
			if v != 0 {
				count++
			}
		}
		f.WriteU32(count)
		for i, v := range entries {
			if v != 0 {
				f.WriteString8(spell.ID(i).String())
				f.WriteU32(v)
			}
		}
	}
	return true
}

func (r MonsterRecord) text(p unsafe.Pointer, off, capacity int) {
	buf := unsafe.Slice((*byte)(p), off+capacity)[off:]
	f := r.c.h.CryptFile()
	if r.reading {
		str, _ := f.ReadString8()
		copyZeroSlice(buf, str)
	} else {
		f.WriteString8(goStringSlice(buf))
	}
}

func (r MonsterRecord) health(maxField bool, size uintptr) {
	hp := r.obj.HealthData
	var field *uint16
	var value uint32
	if hp != nil {
		field = &hp.Cur
		if maxField {
			field = &hp.Max
		}
		value = uint32(*field)
	}
	r.c.rw(unsafe.Pointer(&value), size)
	if field != nil {
		*field = uint16(value)
	}
}

// AI transfers AI status, stats, spell table, timers, glyphs, and default action.
func (r MonsterRecord) AI() bool {
	f := r.c.h.CryptFile()
	if r.npc {
		r.colors()
		if r.ver == 31 {
			f.ReadU16()
			count, _ := f.ReadU8()
			for range count {
				f.ReadString8()
				f.ReadU8()
				f.ReadU8()
			}
		}
	}
	if !r.since(31, 32) {
		return true
	}
	r.field(1332, 1)
	if r.since(51, 49) {
		r.field(1440, 4)
	} else {
		flags, _ := f.ReadU16()
		r.ud.StatusFlags = object.MonsterStatus(uint32(flags))
	}
	for _, off := range []int{1352, 1336, 1344, 1312} {
		r.field(off, 4)
	}
	if r.npc {
		r.health(false, 2)
	} else if r.ver < 33 {
		r.c.seekCur(2)
	}
	r.field(1304, 4)
	r.ud.Aggression2 = math.Float32frombits(math.Float32bits(r.ud.Aggression))
	if !r.since(34, 35) {
		r.field(1360, 4)
	}
	r.text(r.d, 1364, 76)
	if !r.spellTable() {
		return false
	}
	for _, pair := range [5][2]*uint16{
		{&r.ud.Field362_0, &r.ud.Field362_2},
		{&r.ud.Field364_0, &r.ud.Field364_2},
		{&r.ud.Field366_0, &r.ud.Field366_2},
		{&r.ud.Field368_0, &r.ud.Field368_2},
		{&r.ud.Field370_0, &r.ud.Field370_2},
	} {
		for _, dst := range pair {
			if r.since(46, 47) {
				r.c.rw(unsafe.Pointer(dst), 2)
			} else {
				v, _ := f.ReadU8()
				*dst = uint16(v)
			}
		}
		if !r.since(33, 34) {
			f.ReadU32()
		}
	}
	if r.since(32, 33) {
		r.field(1316, 4)
	}
	if r.since(33, 34) {
		r.field(2040, 4)
		if r.npc {
			r.field(1324, 1)
			r.field(1328, 4)
		}
		r.field(1320, 4)
		if r.ver < 42 {
			if hp, _ := f.ReadU16(); hp == 0 {
				r.ud.Field361 = (r.ud.Field361 &^ 0xFF00) | (1 << 8)
			}
		}
		glyphs := monsterGlyphs(r.ud)
		for idx, off := range []int{2044, 2048, 2052} {
			if !r.npc && r.ver < 53 {
				r.field(off, 4)
			} else if r.reading {
				name, err := f.ReadString8()
				if err != nil {
					return false
				}
				glyphs[idx] = uint32(max(0, int(spell.ParseID(name))))
			} else {
				f.WriteString8(spell.ID(glyphs[idx]).String())
			}
		}
	}
	if r.since(34, 35) {
		if r.reading {
			name, err := f.ReadString8()
			if err != nil {
				return false
			}
			r.ud.AIAction340 = uint32(r.c.h.AIActionIDByName(name))
		} else {
			f.WriteString8(r.c.h.AIActionNameByID(int(r.ud.AIAction340)))
		}
	}
	return true
}

// Shop transfers shopkeeper inventory items.
func (r MonsterRecord) Shop() {
	data := r.obj.InitData
	sk := (*server.ShopkeeperInitData)(data)
	if r.ver >= 50 {
		r.c.rw(unsafe.Pointer(&sk.Field1716), 4)
	}
	if r.ver >= 61 {
		r.c.rw(unsafe.Pointer(&sk.Field1720), 4)
	}
	if r.ver >= 48 {
		r.text(data, 1684, 32)
	}
	if data == nil {
		var empty byte
		r.c.rw(unsafe.Pointer(&empty), 1)
		return
	}
	r.c.rw(data, 1)
	cnt := int(*(*uint8)(data))
	items := unsafe.Slice((*ShopItemRec)(unsafe.Pointer(&sk.Field4)), cnt)
	for i := 0; i < cnt; i++ {
		item := unsafe.Pointer(&items[i])
		if r.reading {
			r.c.h.ReadShopItem(item, int(r.ver))
		} else {
			r.c.h.WriteShopItem(item)
		}
	}
}

// Extra transfers action data, shop, voice, buffs, and poison fields.
func (r MonsterRecord) Extra() bool {
	if r.ver >= 41 && r.c.XFerActionData(r.obj) == 0 {
		return false
	}
	if r.ver >= 42 {
		r.field(1445, 1)
	}
	if !r.npc && r.ver >= 43 && uint8(r.obj.ObjSubClass)&8 != 0 {
		r.Shop()
	}
	if r.ver >= 44 {
		r.field(0, 4)
	}
	if r.npc && r.ver >= 45 {
		r.health(true, 4)
	}
	if r.since(45, 46) {
		flags := uint32(r.obj.ObjSubClass) & 0x180
		r.c.rw(unsafe.Pointer(&flags), 4)
		r.obj.ObjSubClass = object.SubClass(uint32(r.obj.ObjSubClass) | flags)
	}
	if r.since(49, 48) {
		r.health(false, 2)
	}
	if r.npc {
		if r.ver >= 51 {
			r.c.rw(unsafe.Pointer(&r.obj.Experience), 4)
		}
		if r.ver >= 52 {
			r.c.h.ReadNPCVoiceSet(r.obj)
		}
	} else {
		if r.ver >= 51 {
			for _, off := range []int{1348, 1340, 1444, 2036} {
				r.field(off, 1)
			}
		}
		if r.ver >= 54 && uint8(r.obj.ObjSubClass)&0x20 != 0 {
			r.colors()
			if r.ver >= 55 {
				r.c.h.ReadNPCVoiceSet(r.obj)
			}
		}
	}
	if r.since(62, 61) && r.c.XFerReadMonsterBuffs(r.obj) == 0 {
		return false
	}
	if !r.npc && r.ver >= 63 && uint32(r.obj.ObjSubClass)&0x80000 != 0 {
		r.c.h.ReadNPCVoiceSet(r.obj)
	}
	if r.since(64, 62) {
		poison := r.obj.Poison540
		r.c.rw(unsafe.Pointer(&poison), 1)
		if r.reading && poison != 0 {
			r.c.h.SetPoisonData(r.obj, int(poison))
		}
	}
	if r.reading {
		if hp := r.obj.HealthData; hp != nil && uint8(r.ud.Field361>>8) != 0 && r.c.h.HasGameFlag(1) {
			hp.Max = 0
			hp.Cur = 0
		}
		if flags := uint32(r.obj.ObjFlags); flags&0x8000 != 0 && (r.npc || !r.c.h.MonsterIsZombie(r.obj)) {
			r.obj.ObjFlags = object.Flags(flags | 0x40)
		}
	}
	return true
}

func (r MonsterRecord) restoreGlyph() {
	glyphType := r.c.h.GlyphTypeID()
	for item := r.c.h.InventoryFirst(r.obj); item != nil; item = r.c.h.InventoryNext(item) {
		if uint32(item.TypeInd) == glyphType {
			return
		}
	}
	glyphs := monsterGlyphs(r.ud)
	n := 0
	for i := 0; i < 3; i++ {
		if glyphs[i] != 0 {
			n++
		}
	}
	if n == 0 {
		return
	}
	glyph := r.c.h.NewObjectByTypeID("Glyph")
	if glyph != nil {
		gd := (*server.GlyphInitData)(glyph.InitData)
		for i := 0; i < n; i++ {
			gd.Spells[i] = glyphs[i]
		}
		gd.SpellsCnt = (gd.SpellsCnt &^ 0xFF) | uint32(byte(n))
		gd.SpellArg.Obj = nil
		gd.SpellArg.Pos = r.obj.PosVec
	}
	r.c.h.InventoryPut(r.obj, glyph, 1)
}

// Finish reads inventory, restores NPC gear / monster glyphs, and restores Field34.
func (r MonsterRecord) Finish(saved uint32) int {
	if n := r.obj.Field34; r.reading && n != 0 && r.c.ReadInventory(uint16(r.ver), r.obj, int(n)) == 0 {
		return 0
	}
	if r.npc {
		r.c.h.NPCFinishLoad(r.obj)
		if r.reading && r.c.h.HasGameFlag(1) {
			for item := r.obj.InvFirstItem; item != nil; item = item.InvNextItem {
				flags := uint32(item.ObjFlags)
				if flags&0x100 == 0 {
					continue
				}
				item.ObjFlags = object.Flags(flags &^ 0x100)
				if uint32(item.ObjClass)&0x1001000 != 0 {
					r.c.h.NPCEquipWeapon(r.obj, item)
				} else {
					r.c.h.NPCEquipArmor(r.obj, item)
				}
			}
		}
	} else if r.reading {
		if r.c.h.HasGameFlag(0x200000) || !r.c.h.IsSwitchToSolo() {
			r.c.h.MonsterOnSpawnSpellcaster(r.obj)
		}
		if uint8(r.obj.ObjClass)&2 != 0 && uint32(r.obj.ObjSubClass)&0x2000 != 0 {
			r.restoreGlyph()
		}
	}
	r.obj.Field34 = saved
	return 1
}

func (c *Codec) transferMonster(obj *server.Object, npc bool, version int16) int {
	ud := (*server.MonsterUpdateData)(obj.UpdateData)
	r := MonsterRecord{
		c:       c,
		obj:     obj,
		ud:      ud,
		d:       obj.UpdateData,
		npc:     npc,
		reading: c.isReadOnly(),
		ver:     version,
	}
	saved := obj.Field34
	c.rw(unsafe.Pointer(&r.ver), 2)
	if r.ver > version {
		return 0
	}
	if npc && r.reading {
		def := c.h.MonsterDefByTypeInd(int(obj.TypeInd))
		ud.MonsterDef = def
		if def != nil {
			ud.StatusFlags = object.MonsterStatus(uint32(def.StatusFlags92))
		}
	}
	if c.ReadWriteObjData(obj, int32(r.ver)) == 0 {
		return 0
	}
	r.Handlers()
	if !r.AI() || !r.Extra() {
		return 0
	}
	return r.Finish(saved)
}

// XFerMonster implements nox_xxx_XFerMonster_528DB0.
func (c *Codec) XFerMonster(obj *server.Object) int {
	_ = c.h.GlyphTypeID()
	return c.transferMonster(obj, false, 64)
}

// XFerNPC implements nox_xxx_XFerNPC_52ADE0.
func (c *Codec) XFerNPC(obj *server.Object) int {
	return c.transferMonster(obj, true, 62)
}
