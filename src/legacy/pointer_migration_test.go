package legacy

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server"
)

func TestPointerMigrationLayouts(t *testing.T) {
	var sh shopItemRec
	if unsafe.Sizeof(sh) != 28 ||
		unsafe.Offsetof(sh.TypeInd) != 0 ||
		unsafe.Offsetof(sh.Count) != 4 ||
		unsafe.Offsetof(sh.Param) != 8 ||
		unsafe.Offsetof(sh.Mods) != 12 {
		t.Fatalf("shopItemRec layout mismatch: size=%d", unsafe.Sizeof(sh))
	}

	var sum summonSpellData
	var dur server.DurSpell
	if unsafe.Offsetof(sum.Spell) != unsafe.Offsetof(dur.Spell) || unsafe.Offsetof(sum.Spell) != 4 ||
		unsafe.Offsetof(sum.Caster) != unsafe.Offsetof(dur.Caster16) || unsafe.Offsetof(sum.Caster) != 16 ||
		unsafe.Offsetof(sum.Frame) != unsafe.Offsetof(dur.Frame68) || unsafe.Offsetof(sum.Frame) != 68 ||
		unsafe.Offsetof(sum.ThingType) != 72 ||
		unsafe.Offsetof(sum.Pos) != 74 ||
		unsafe.Offsetof(sum.Dir) != 82 ||
		unsafe.Offsetof(sum.Done) != 85 {
		t.Fatalf("summonSpellData layout mismatch")
	}

	var mg monsterGeneratorUpdateData
	if unsafe.Offsetof(mg.Monsters) != 0 ||
		uintptr(unsafe.Pointer(&mg.Monsters[3][1]))-uintptr(unsafe.Pointer(&mg)) != 52 ||
		uintptr(unsafe.Pointer(&mg.Monsters[3][3]))-uintptr(unsafe.Pointer(&mg)) != 60 ||
		uintptr(unsafe.Pointer(&mg.Monsters[4][1]))-uintptr(unsafe.Pointer(&mg)) != 68 ||
		uintptr(unsafe.Pointer(&mg.Monsters[4][3]))-uintptr(unsafe.Pointer(&mg)) != 76 ||
		unsafe.Offsetof(mg.Flags) != 92 {
		t.Fatalf("monsterGeneratorUpdateData layout mismatch")
	}

	var me server.ModifierEff
	if unsafe.Offsetof(me.Color24) != 24 ||
		unsafe.Offsetof(me.AllowWeapons28) != 28 ||
		unsafe.Offsetof(me.AllowArmor32) != 32 ||
		unsafe.Offsetof(me.AllowPos36) != 36 ||
		unsafe.Offsetof(me.Attack40) != 40 ||
		unsafe.Offsetof(me.Attack40)+unsafe.Offsetof(me.Attack40.Val) != 48 ||
		unsafe.Offsetof(me.AttackPreHit52) != 52 ||
		unsafe.Offsetof(me.AttackPreDmg64) != 64 ||
		unsafe.Offsetof(me.DefendCollide88) != 88 ||
		unsafe.Offsetof(me.Engage112) != 112 ||
		unsafe.Offsetof(me.Disengage116) != 116 {
		t.Fatalf("server.ModifierEff layout mismatch")
	}

	var mod server.Modifier
	if unsafe.Offsetof(mod.Colors12) != 12 ||
		uintptr(unsafe.Pointer(&mod.Colors12[1]))-uintptr(unsafe.Pointer(&mod)) != 15 ||
		unsafe.Offsetof(mod.Effectiveness36) != 36 ||
		unsafe.Offsetof(mod.Material40) != 40 ||
		unsafe.Offsetof(mod.PriEnchant44) != 44 ||
		unsafe.Offsetof(mod.SecEnchant48) != 48 {
		t.Fatalf("server.Modifier layout mismatch")
	}

	var gl server.GlyphInitData
	if unsafe.Offsetof(gl.Spells) != 0 ||
		unsafe.Offsetof(gl.SpellsCnt) != 20 ||
		unsafe.Offsetof(gl.SpellArg) != 24 ||
		unsafe.Offsetof(gl.SpellArg)+unsafe.Offsetof(gl.SpellArg.Pos) != 28 {
		t.Fatalf("server.GlyphInitData layout mismatch")
	}

	var tr server.TriggerUpdateData
	if unsafe.Offsetof(tr.Colors) != 54 {
		t.Fatalf("server.TriggerUpdateData.Colors offset=%d want 54", unsafe.Offsetof(tr.Colors))
	}

	var rd readableText
	if unsafe.Offsetof(rd.Text) != 0 || unsafe.Offsetof(rd.Field256) != 256 {
		t.Fatalf("readableText layout mismatch")
	}

	var cell shopGridSlot281
	if unsafe.Offsetof(cell.Drawable) != 0 ||
		unsafe.Offsetof(cell.Count) != 4 ||
		unsafe.Offsetof(cell.Items) != 8 ||
		unsafe.Offsetof(cell.Cost) != 136 {
		t.Fatalf("shopGridSlot281 layout mismatch")
	}

	var hp server.HealthData
	if unsafe.Offsetof(hp.Cur) != 0 ||
		unsafe.Offsetof(hp.Field2) != 2 ||
		unsafe.Offsetof(hp.Max) != 4 ||
		unsafe.Offsetof(hp.Field16) != 16 {
		t.Fatalf("server.HealthData layout mismatch")
	}

	var pl server.Player
	plBase := uintptr(unsafe.Pointer(&pl))
	if uintptr(unsafe.Pointer(&pl.Info().Colors.Hair))-plBase != 2253 ||
		uintptr(unsafe.Pointer(&pl.Info().Colors.Skin))-plBase != 2256 ||
		uintptr(unsafe.Pointer(&pl.Info().Colors.Mustache))-plBase != 2259 ||
		uintptr(unsafe.Pointer(&pl.Info().Colors.Goatee))-plBase != 2262 ||
		uintptr(unsafe.Pointer(&pl.Info().Colors.Beard))-plBase != 2265 ||
		unsafe.Offsetof(pl.Colors.Skin)+unsafe.Offsetof(pl.Colors) != 2292 ||
		unsafe.Offsetof(pl.Colors.Hair)+unsafe.Offsetof(pl.Colors) != 2296 ||
		unsafe.Offsetof(pl.Colors.Mustache)+unsafe.Offsetof(pl.Colors) != 2300 ||
		unsafe.Offsetof(pl.Colors.Goatee)+unsafe.Offsetof(pl.Colors) != 2304 ||
		unsafe.Offsetof(pl.Colors.Beard)+unsafe.Offsetof(pl.Colors) != 2308 ||
		unsafe.Offsetof(pl.Colors.UnkColor)+unsafe.Offsetof(pl.Colors) != 2312 {
		t.Fatalf("server.Player color layout mismatch")
	}

	var obj server.Object
	if unsafe.Offsetof(obj.TypeInd) != 4 ||
		unsafe.Offsetof(obj.ObjClass) != 8 ||
		unsafe.Offsetof(obj.ObjSubClass) != 12 ||
		unsafe.Offsetof(obj.ObjFlags) != 16 ||
		unsafe.Offsetof(obj.NetCode) != 36 ||
		unsafe.Offsetof(obj.ScriptIDVal) != 44 ||
		unsafe.Offsetof(obj.Direction1) != 124 ||
		unsafe.Offsetof(obj.Direction2) != 126 ||
		unsafe.Offsetof(obj.Buffs) != 340 ||
		unsafe.Offsetof(obj.Field110) != 440 ||
		unsafe.Offsetof(obj.Field189) != 756 {
		t.Fatalf("server.Object layout mismatch")
	}

	var dr client.Drawable
	if unsafe.Offsetof(dr.TypeIDVal) != 108 ||
		unsafe.Offsetof(dr.NetCode32) != 128 ||
		unsafe.Offsetof(dr.Union) != 432 {
		t.Fatalf("client.Drawable layout mismatch")
	}

	var wd gui.WindowData
	if unsafe.Offsetof(wd.Style) != 8 ||
		unsafe.Offsetof(wd.BgImageHnd) != 24 ||
		unsafe.Offsetof(wd.EnImageHnd) != 32 ||
		unsafe.Offsetof(wd.DisImageHnd) != 48 {
		t.Fatalf("gui.WindowData layout mismatch")
	}
}

func TestModifierHelpers(t *testing.T) {
	var m0, m2 server.ModifierEff
	*(*uint32)(unsafe.Add(unsafe.Pointer(&m0), 4)) = 7
	*(*uint32)(unsafe.Add(unsafe.Pointer(&m2), 4)) = 42
	m0.AllowWeapons28 = 0x11
	m0.AllowArmor32 = 0x22

	if got := g347ModifAllow(&m0, true); got != 0x11 {
		t.Fatalf("g347ModifAllow(weapon)=0x%x want 0x11", got)
	}
	if got := g347ModifAllow(&m0, false); got != 0x22 {
		t.Fatalf("g347ModifAllow(armor)=0x%x want 0x22", got)
	}

	var initData server.ModifierInitData
	if g336HasAnyMod(nil) {
		t.Fatal("g336HasAnyMod(nil) = true")
	}
	if g336HasAnyMod(unsafe.Pointer(&initData)) {
		t.Fatal("g336HasAnyMod(empty) = true")
	}

	var item server.Object
	item.ObjClass = object.Class(0x1000000)
	item.InitData = unsafe.Pointer(&initData)
	got, has := itemMods(unsafe.Pointer(&item))
	if has || !bytes.Equal(got, []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
		t.Fatalf("empty itemMods=(%x, %v)", got, has)
	}

	initData.Modifiers[0] = &m0
	initData.Modifiers[2] = &m2
	if !g336HasAnyMod(unsafe.Pointer(&initData)) {
		t.Fatal("g336HasAnyMod(populated) = false")
	}
	got, has = itemMods(unsafe.Pointer(&item))
	if !has || !bytes.Equal(got, []byte{7, 0xFF, 42, 0xFF}) {
		t.Fatalf("itemMods=(%x, %v) want [07 ff 2a ff], true", got, has)
	}
	if tb := tradeMods(unsafe.Pointer(&item)); !bytes.Equal(tb, []byte{7, 0xFF, 42, 0xFF}) {
		t.Fatalf("tradeMods=%x want 07ff2aff", tb)
	}
	item.ObjClass = 0
	if tb := tradeMods(unsafe.Pointer(&item)); !bytes.Equal(tb, []byte{0xFF, 0xFF, 0xFF, 0xFF}) {
		t.Fatalf("non-modifiable tradeMods=%x", tb)
	}

	var holder server.Object
	holder.NetCode = 0x123
	item.InvHolder = &holder
	if code := holderCode(unsafe.Pointer(&item)); code != 0x123 {
		t.Fatalf("holderCode(non-player)=0x%x want 0x123", code)
	}
	holder.ObjClass = object.Class(4)
	if code := holderCode(unsafe.Pointer(&item)); code != 0x8123 {
		t.Fatalf("holderCode(player)=0x%x want 0x8123", code)
	}
}

func TestJournalMsgAndBitStream(t *testing.T) {
	var shortName [64]byte
	copy(shortName[:], "quest\x00ignored")
	msg := journalMsg(1, unsafe.Pointer(&shortName[0]), 0x3412)
	if len(msg) != 68 || msg[0] != 0xD5 || msg[1] != 1 || string(msg[2:7]) != "quest" || msg[7] != 0 || msg[8] != 0 || msg[66] != 0x12 || msg[67] != 0x34 {
		t.Fatalf("unexpected short journalMsg: %x", msg)
	}

	var fullName [64]byte
	for i := range fullName {
		fullName[i] = 'A'
	}
	msg = journalMsg(2, unsafe.Pointer(&fullName[0]), 0)
	if !bytes.Equal(msg[2:66], fullName[:]) || msg[66] != 0 || msg[67] != 0 {
		t.Fatalf("unexpected full-length journalMsg: %x", msg)
	}

	var st bitStream
	if unsafe.Offsetof(st.Ptr) != 0 || unsafe.Offsetof(st.Bit) != 4 {
		t.Fatalf("bitStream layout mismatch")
	}
	var buf [3]byte
	buf[1] = 0xFF // ensure writer clears next byte on rollover
	bitWriterInit(unsafe.Pointer(&st), unsafe.Pointer(&buf[0]), 1)
	bits := []int8{0, 1, 1, 0, 1, 0, 1, 1, 0, 1}
	for _, b := range bits {
		bitWrite(unsafe.Pointer(&st), b)
	}
	var rst bitStream
	first := bitReaderInit(unsafe.Pointer(&rst), unsafe.Pointer(&buf[0]))
	if first != 1 {
		t.Fatalf("bitReaderInit=%d want 1", first)
	}
	for i, want := range bits {
		got := bitRead(unsafe.Pointer(&rst))
		if got != (want != 0) {
			t.Fatalf("bit %d got %v want %v (buf=%x)", i, got, want != 0, buf)
		}
	}
}
