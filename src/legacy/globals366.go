package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Monster and NPC records share the AI payload but evolved on separate version schedules.
type monsterRecord struct {
	p, d         unsafe.Pointer
	npc, reading bool
	ver          int16
}

func (r monsterRecord) since(monster, npc int16) bool {
	return r.npc && r.ver >= npc || !r.npc && r.ver >= monster
}
func (r monsterRecord) field(off int, size uintptr) {
	raw := unsafe.Slice((*byte)(r.d), unsafe.Sizeof(server.MonsterUpdateData{}))
	g349RW(unsafe.Pointer(&raw[off]), size)
}
func (r monsterRecord) unit() C.int                 { return C.int(uintptr(r.p)) }
func (r monsterRecord) obj() *nox_object_t          { return (*nox_object_t)(r.p) }

func (r monsterRecord) handlers() {
	var dir C.int2
	if !r.reading {
		nox_xxx_xferIndexedDirection_509E20(C.int(int16(ldU16(r.p, 124))), &dir)
	}
	g349RW(unsafe.Pointer(&dir), 8)
	names := ldPtr(r.p, 756)
	raw := unsafe.Slice((*byte)(r.d), unsafe.Sizeof(server.MonsterUpdateData{}))
	handler := func(off, name int) {
		block := C.int(uintptr(unsafe.Pointer(&raw[off])))
		if !r.npc && r.ver < 3 {
			sub_4F5540(block)
			return
		}
		var str *C.char
		if names != nil {
			nb := unsafe.Slice((*byte)(names), name+1)
			str = (*C.char)(unsafe.Pointer(&nb[name]))
		}
		nox_xxx_xferReadScriptHandler_4F5580(block, str)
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
		angle := uint16(nox_xxx_xferDirectionToAngle_509E00((*C.uint32_t)(unsafe.Pointer(&dir))))
		stU16(r.p, 124, angle)
		stU16(r.p, 126, angle)
	}
	if r.npc || r.ver >= 11 {
		var unused uint32
		g349RW(unsafe.Pointer(&unused), 4)
	}
}

func (r monsterRecord) colors() {
	ud := (*server.MonsterUpdateData)(r.d)
	for i := range ud.Color {
		color := unsafe.Pointer(&ud.Color[i])
		g349RW(color, 3)
		if r.reading {
			nox_xxx_setNPCColor_4E4A90(r.obj(), byte(i), color)
		}
	}
}

func (r monsterRecord) spellTable() bool {
	if r.ver < 34 {
		r.field(1488, 137*4)
		return true
	}
	f := cryptfile.Global()
	entries := unsafe.Slice(&(*server.MonsterUpdateData)(r.d).Field372, 137)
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

func (r monsterRecord) ai() bool {
	f := cryptfile.Global()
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
		stU32(r.d, 1440, uint32(flags))
	}
	for _, off := range []int{1352, 1336, 1344, 1312} {
		r.field(off, 4)
	}
	if r.npc {
		r.health(0, 2)
	} else if r.ver < 33 {
		nox_xxx_cryptSeekCur_40E0A0(2)
	}
	r.field(1304, 4)
	stU32(r.d, 1308, ldU32(r.d, 1304))
	if !r.since(34, 35) {
		r.field(1360, 4)
	}
	r.text(r.d, 1364, 76)
	if !r.spellTable() {
		return false
	}
	for base := 1448; base <= 1480; base += 8 {
		for _, off := range []int{base, base + 2} {
			if r.since(46, 47) {
				r.field(off, 2)
			} else {
				v, _ := f.ReadU8()
				stU16(r.d, off, uint16(v))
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
				stU8(r.d, 1445, 1)
			}
		}
		for _, off := range []int{2044, 2048, 2052} {
			if !r.npc && r.ver < 53 {
				r.field(off, 4)
			} else if r.reading {
				name, err := f.ReadString8()
				if err != nil {
					return false
				}
				stU32(r.d, off, uint32(max(0, int(spell.ParseID(name)))))
			} else {
				f.WriteString8(spell.ID(ldU32(r.d, off)).String())
			}
		}
	}
	if r.since(34, 35) {
		if r.reading {
			name, err := f.ReadString8()
			if err != nil {
				return false
			}
			str, free := alloc.CString(name)
			defer free()
			stU32(r.d, 1360, uint32(nox_xxx_actionNByNameMB_5345F0((*C.char)(unsafe.Pointer(str)))))
		} else {
			f.WriteString8(GoString(sub_5345B0(C.int(ldU32(r.d, 1360)))))
		}
	}
	return true
}

func (r monsterRecord) text(p unsafe.Pointer, off, capacity int) {
	buf := unsafe.Slice((*byte)(p), off+capacity)[off:]
	f := cryptfile.Global()
	if r.reading {
		str, _ := f.ReadString8()
		alloc.StrCopyZero(buf, str)
	} else {
		f.WriteString8(alloc.GoStringS(buf))
	}
}

func (r monsterRecord) health(off int, size uintptr) {
	hp := ldPtr(r.p, 556)
	var value uint32
	if hp != nil {
		value = uint32(ldU16(hp, off))
	}
	g349RW(unsafe.Pointer(&value), size)
	if hp != nil {
		stU16(hp, off, uint16(value))
	}
}

func (r monsterRecord) shop() {
	data := ldPtr(r.p, 692)
	sk := (*server.ShopkeeperInitData)(data)
	if r.ver >= 50 {
		g349RW(unsafe.Pointer(&sk.Field1716), 4)
	}
	if r.ver >= 61 {
		g349RW(unsafe.Pointer(&sk.Field1720), 4)
	}
	if r.ver >= 48 {
		r.text(data, 1684, 32)
	}
	if data == nil {
		var empty byte
		g349RW(unsafe.Pointer(&empty), 1)
		return
	}
	g349RW(data, 1)
	cnt := int(ldU8(data, 0))
	items := unsafe.Slice((*[28]byte)(unsafe.Pointer(&sk.Field4)), cnt)
	for i := 0; i < cnt; i++ {
		item := unsafe.Pointer(&items[i][0])
		if r.reading {
			nox_xxx_XFer_ReadShopItem_52A840(item, int(r.ver))
		} else {
			nox_xxx_XFer_WriteShopItem_52A5F0(item)
		}
	}
}

func (r monsterRecord) extra() bool {
	if r.ver >= 41 && nox_xxx_XFer_ActionData_529CE0(r.unit()) == 0 {
		return false
	}
	if r.ver >= 42 {
		r.field(1445, 1)
	}
	if !r.npc && r.ver >= 43 && ldU8(r.p, 12)&8 != 0 {
		r.shop()
	}
	if r.ver >= 44 {
		r.field(0, 4)
	}
	if r.npc && r.ver >= 45 {
		r.health(4, 4)
	}
	if r.since(45, 46) {
		flags := ldU32(r.p, 12) & 0x180
		g349RW(unsafe.Pointer(&flags), 4)
		stU32(r.p, 12, ldU32(r.p, 12)|flags)
	}
	if r.since(49, 48) {
		r.health(0, 2)
	}
	if r.npc {
		if r.ver >= 51 {
			g349RW(unsafe.Pointer(&AsObjectP(r.p).Experience), 4)
		}
		if r.ver >= 52 {
			nox_xxx_readNPCVoiceSet_52AD10(r.unit())
		}
	} else {
		if r.ver >= 51 {
			for _, off := range []int{1348, 1340, 1444, 2036} {
				r.field(off, 1)
			}
		}
		if r.ver >= 54 && ldU8(r.p, 12)&0x20 != 0 {
			r.colors()
			if r.ver >= 55 {
				nox_xxx_readNPCVoiceSet_52AD10(r.unit())
			}
		}
	}
	if r.since(62, 61) && nox_xxx_XFer_ReadMonsterBuffs_52AAB0((*C.uint32_t)(r.p)) == 0 {
		return false
	}
	if !r.npc && r.ver >= 63 && ldU32(r.p, 12)&0x80000 != 0 {
		nox_xxx_readNPCVoiceSet_52AD10(r.unit())
	}
	if r.since(64, 62) {
		poison := ldU8(r.p, 540)
		g349RW(unsafe.Pointer(&poison), 1)
		if r.reading && poison != 0 {
			nox_xxx_setSomePoisonData_4EEA90(r.unit(), C.int(poison))
		}
	}
	if r.reading {
		if hp := ldPtr(r.p, 556); hp != nil && ldU8(r.d, 1445) != 0 && bool(nox_common_gameFlags_check_40A5C0(1)) {
			stU16(hp, 4, 0)
			stU16(hp, 0, 0)
		}
		if flags := ldU32(r.p, 16); flags&0x8000 != 0 && (r.npc || nox_xxx_unitIsZombie_534A40(r.unit()) == 0) {
			stU32(r.p, 16, flags|0x40)
		}
	}
	return true
}

func (r monsterRecord) restoreGlyph() {
	for item := nox_xxx_inventoryGetFirst_4E7980(r.unit()); item != 0; item = nox_xxx_inventoryGetNext_4E7990(item) {
		if uint32(ldU16(intPtr(item), 4)) == memmap.Uint32(0x5D4594, 2487692) {
			return
		}
	}
	n := 0
	for i := 0; i < 3; i++ {
		if ldU32(r.d, 2044+i*4) != 0 {
			n++
		}
	}
	if n == 0 {
		return
	}
	glyph := nox_xxx_newObjectByTypeID_4E3810(internCStr("Glyph"))
	if glyph != nil {
		data := ldPtr(unsafe.Pointer(glyph), 692)
		for i := 0; i < n; i++ {
			stU32(data, 4*i, ldU32(r.d, 2044+4*i))
		}
		stU8(data, 20, byte(n))
		stU32(data, 24, 0)
		stU32(data, 28, ldU32(r.p, 56))
		stU32(data, 32, ldU32(r.p, 60))
	}
	nox_xxx_inventoryPutImpl_4F3070(r.obj(), glyph, 1)
}

func (r monsterRecord) finish(saved uint32) C.int {
	if n := ldU32(r.p, 136); r.reading && n != 0 && nox_xxx_xfer_4F3E30(C.ushort(r.ver), r.obj(), C.int(n)) == 0 {
		return 0
	}
	if r.npc {
		sub_52BA70(r.unit())
		if r.reading && bool(nox_common_gameFlags_check_40A5C0(1)) {
			for item := ldPtr(r.p, 504); item != nil; item = ldPtr(item, 496) {
				flags := ldU32(item, 16)
				if flags&0x100 == 0 {
					continue
				}
				stU32(item, 16, flags&^0x100)
				if ldU32(item, 8)&0x1001000 != 0 {
					nox_xxx_NPCEquipWeapon_53A2C0(r.unit(), (*nox_object_t)(item))
				} else {
					nox_xxx_NPCEquipArmor_53E520(r.unit(), (*C.uint32_t)(item))
				}
			}
		}
	} else if r.reading {
		if bool(nox_common_gameFlags_check_40A5C0(0x200000)) || nox_xxx_gameIsSwitchToSolo_4DB240() == 0 {
			nox_xxx_monsterOnSpawnSpellcaster_529BC0(r.unit())
		}
		if ldU8(r.p, 8)&2 != 0 && ldU32(r.p, 12)&0x2000 != 0 {
			r.restoreGlyph()
		}
	}
	stU32(r.p, 136, saved)
	return 1
}

func transferMonster(obj *nox_object_t, npc bool, version int16) C.int {
	p := unsafe.Pointer(obj)
	r := monsterRecord{p: p, d: ldPtr(p, 748), npc: npc, reading: nox_crypt_IsReadOnly() != 0, ver: version}
	saved := ldU32(p, 136)
	g349RW(unsafe.Pointer(&r.ver), 2)
	if r.ver > version {
		return 0
	}
	if npc && r.reading {
		def := unsafe.Pointer(nox_xxx_monsterDefByTT_517560(C.int(ldU16(p, 4))))
		stU32(r.d, 484, uint32(uintptr(def)))
		if def != nil {
			stU32(r.d, 1440, ldU32(def, 92))
		}
	}
	if nox_xxx_mapReadWriteObjData_4F4530(obj, C.int(r.ver)) == 0 {
		return 0
	}
	r.handlers()
	if !r.ai() || !r.extra() {
		return 0
	}
	return r.finish(saved)
}

//export nox_xxx_XFerMonster_528DB0
func nox_xxx_XFerMonster_528DB0(obj *C.nox_object_t) C.int {
	if memmap.Uint32(0x5D4594, 2487692) == 0 {
		*memmap.PtrUint32(0x5D4594, 2487692) = uint32(GetServer().S().Types.IndByID("Glyph"))
	}
	return transferMonster(obj, false, 64)
}

//export nox_xxx_XFerNPC_52ADE0
func nox_xxx_XFerNPC_52ADE0(obj *C.nox_object_t) C.int {
	return transferMonster(obj, true, 62)
}
