package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer351 struct {
	testServer
}

func TestSmallLegacyFiles351(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer351{testServer: testServer{s: s}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(4000) // divisible by 4
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.List = nil
	s.Objs.Pending = nil
	s.Objs.Init(128)
	defer func() {
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.FreeObjects()
	}()
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)

	oldFlags := noxflags.GetGame()
	defer func() {
		noxflags.UnsetGame(^oldFlags)
		noxflags.SetGame(oldFlags)
	}()
	noxflags.UnsetGame(2048 | 4096)
	noxflags.SetGame(noxflags.GameHost)

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	gd.Global["ItemDamageFromBlockPercentage"] = balance.Float(0.25)
	gd.Global[strings.ToLower("ItemDamageFromBlockPercentage")] = balance.Float(0.25)

	oldSetState := Nox_xxx_playerSetState_4FA020
	oldGetPoss := Nox_xxx_playerGetPossess_4DDF30
	oldObsClr := Nox_xxx_playerObserveClear_4DDEF0
	oldDefDmgSnd := Nox_xxx_soundDefaultDamageSound_532E20
	oldPlrDmgSnd := Nox_xxx_soundPlayerDamageSound_5328B0
	Nox_xxx_playerSetState_4FA020 = func(u *server.Object, st server.PlayerState) bool { return true }
	Nox_xxx_playerGetPossess_4DDF30 = func(*server.Object) *server.Object { return nil }
	Nox_xxx_playerObserveClear_4DDEF0 = func(*server.Object) {}
	Nox_xxx_soundDefaultDamageSound_532E20 = func(a1, a2 *server.Object) int { return 0 }
	Nox_xxx_soundPlayerDamageSound_5328B0 = func(a1, a2 *server.Object) int { return 0 }
	defer func() {
		Nox_xxx_playerSetState_4FA020 = oldSetState
		Nox_xxx_playerGetPossess_4DDF30 = oldGetPoss
		Nox_xxx_playerObserveClear_4DDEF0 = oldObsClr
		Nox_xxx_soundDefaultDamageSound_532E20 = oldDefDmgSnd
		Nox_xxx_soundPlayerDamageSound_5328B0 = oldPlrDmgSnd
	}()

	old1563320 := g351GetDword1563320()
	g351SetDword1563320(0)
	defer g351SetDword1563320(old1563320)
	cmemmap(0x5D4594, 1563324, 20).restored(t)
	for off := uintptr(1563324); off <= 1563340; off += 4 {
		*memmap.PtrUint32(0x5D4594, off) = 0
	}

	s.Types.Free()
	for _, name := range []string{
		"TestPlayer351", "TestNPC351", "TestProj351", "TestAttacker351",
		"SmallFist", "MediumFist", "LargeFist", "Meteor", "ToxicCloud", "SmallToxicCloud",
	} {
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: name}))
	}

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putU16 := func(b []byte, off int, v uint16) { binary.LittleEndian.PutUint16(b[off:off+2], v) }
	putF32 := func(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v)) }
	getU32 := func(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off : off+4]) }
	getU16 := func(b []byte, off int) uint16 { return binary.LittleEndian.Uint16(b[off : off+2]) }
	var trace []string
	rec32 := func(tag string, vals ...uint32) {
		trace = append(trace, fmt.Sprintf("%s=%v", tag, vals))
		h.Write([]byte(tag))
		var tmp [4]byte
		for _, v := range vals {
			binary.LittleEndian.PutUint32(tmp[:], v)
			h.Write(tmp[:])
		}
	}

	makePlayer := func(plIdx int, hp uint16, armor float32) (unsafe.Pointer, []byte, []byte, []byte, []byte, func()) {
		obj := s.Objs.NewObject(s.Types.ByID("TestPlayer351"))
		ob := unsafe.Slice((*byte)(obj.CObj()), 768)
		putU32(ob, 8, uint32(object.ClassPlayer))
		putF32(ob, 56, 100.0)
		putF32(ob, 60, 100.0)
		putF32(ob, 72, 100.0)
		putF32(ob, 76, 100.0)
		putU16(ob, 124, 0) // facing right (+X)

		ud, f1 := alloc.Make([]byte{}, 512)
		hd, f2 := alloc.Make([]byte{}, 32)
		putU16(hd, 0, hp)
		putU16(hd, 4, hp)
		putU32(ob, 556, uint32(uintptr(unsafe.Pointer(&hd[0]))))
		putU32(ob, 748, uint32(uintptr(unsafe.Pointer(&ud[0]))))
		putF32(ud, 228, armor)

		pl := s.Players.NewRaw(plIdx)
		plBuf := unsafe.Slice((*byte)(pl.C()), 3700)
		for i := range plBuf {
			plBuf[i] = 0
		}
		putU32(ud, 276, uint32(uintptr(pl.C())))
		return obj.CObj(), ob, ud, hd, plBuf, func() { f2(); f1() }
	}

	// Attacker positioned at (150, 100) — directly in front of player facing right (dir 0)
	atk := s.Objs.NewObject(s.Types.ByID("TestAttacker351"))
	ab := unsafe.Slice((*byte)(atk.CObj()), 768)
	putF32(ab, 56, 150.0)
	putF32(ab, 60, 100.0)
	putF32(ab, 72, 150.0)
	putF32(ab, 76, 100.0)

	// --- 1. Early returns: dead flag, invuln buff (23), observing, non-player ---
	{
		p, pb, _, _, plBuf, freeP := makePlayer(0, 100, 0.25)
		defer freeP()

		// Dead flag (flags & 2) -> 0
		putU32(pb, 16, 2)
		rec32("dead", uint32(g351PlayerDamage(p, atk.CObj(), nil, 20, 0)))

		// Destroyed flag (flags & 0x8000) -> 0
		putU32(pb, 16, 0x8000)
		rec32("destroyed", uint32(g351PlayerDamage(p, atk.CObj(), nil, 20, 0)))
		putU32(pb, 16, 0)

		// Invulnerability buff (bit 23 at offset 352) -> 1
		putU32(pb, 352, 1<<23)
		rec32("invuln", uint32(g351PlayerDamage(p, atk.CObj(), nil, 20, 0)))
		putU32(pb, 352, 0)

		// Observing (plBuf[3680] & 1) -> 0
		plBuf[3680] = 1
		rec32("obs", uint32(g351PlayerDamage(p, atk.CObj(), nil, 20, 0)))
		plBuf[3680] = 0

		// Non-player non-NPC -> 0
		other := s.Objs.NewObject(s.Types.ByID("TestAttacker351"))
		rec32("nonplr", uint32(g351PlayerDamage(other.CObj(), atk.CObj(), nil, 20, 0)))
	}

	// --- 2. Reflect shield buff (27) with damage type 16 ---
	{
		p, pb, _, _, _, freeP := makePlayer(1, 100, 0.0)
		defer freeP()
		putU32(pb, 352, 1<<27)
		r := g351PlayerDamage(p, atk.CObj(), nil, 25, 16)
		rec32("reflect_16", uint32(r))
	}

	// --- 3. Shield block (state 16 + armorFlags & 0x3000000) ---
	{
		p, _, ud, hd, plBuf, freeP := makePlayer(2, 100, 0.2)
		defer freeP()
		putU32(plBuf, 0, 0x1000000) // shield equipped
		ud[88] = 16                 // blocking state
		r := g351PlayerDamage(p, atk.CObj(), nil, 40, 0)
		rec32("shield_block", uint32(r), uint32(getU16(hd, 0)))
	}

	// --- 4. Sword parry (weaponFlags & 0x400 + state 13) & Greatsword parry (0x7FF8000) ---
	{
		s.Rand.Logic.Reset(42)
		p, _, ud, hd, plBuf, freeP := makePlayer(3, 100, 0.2)
		defer freeP()
		putU32(plBuf, 4, 0x400) // sword
		ud[88] = 13             // parry stance
		r1 := g351PlayerDamage(p, atk.CObj(), nil, 30, 0)
		rec32("sword_parry", uint32(r1), uint32(ud[88]), uint32(getU16(hd, 0)))

		putU32(plBuf, 4, 0x8000) // greatsword/staff
		ud[88] = 13
		r2 := g351PlayerDamage(p, atk.CObj(), nil, 30, 11)
		rec32("gsword_parry", uint32(r2), uint32(ud[88]), uint32(getU16(hd, 0)))
	}

	// --- 5. Damage switch cases (0, 1, 2, 4, 9, 20) ---
	{
		for _, dmgType := range []int32{0, 1, 2, 4, 9, 20} {
			p, _, ud, hd, _, freeP := makePlayer(4, 200, 0.25)
			r := g351PlayerDamage(p, nil, nil, 40, dmgType)
			rec32("dmg", uint32(dmgType), uint32(r), uint32(getU16(hd, 0)), getU32(ud, 304), getU32(ud, 300))
			freeP()
		}
	}

	// --- 6. NPC monster (class & 2, subclass & 0x10) damage path ---
	{
		npc := s.Objs.NewObject(s.Types.ByID("TestNPC351"))
		nb := unsafe.Slice((*byte)(npc.CObj()), 768)
		putU32(nb, 8, uint32(object.ClassMonster))
		putU32(nb, 12, 0x10)
		ud, f1 := alloc.Make([]byte{}, 2300)
		defer f1()
		hd, f2 := alloc.Make([]byte{}, 32)
		defer f2()
		putU16(hd, 0, 150)
		putU16(hd, 4, 150)
		putU32(nb, 556, uint32(uintptr(unsafe.Pointer(&hd[0]))))
		putU32(nb, 748, uint32(uintptr(unsafe.Pointer(&ud[0]))))
		putF32(ud, 2072, 0.5)
		r := g351PlayerDamage(npc.CObj(), nil, nil, 40, 0)
		rec32("npc_dmg", uint32(r), uint32(getU16(hd, 0)), getU32(ud, 2188), getU32(ud, 2184))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	// Updated from 8d727f89ef98b20c486da69e8ba527e703acaaef after matching Game.exe 0x4E1F84
	// x87 53-bit chop (_RC_CHOP) in PlayerDamage/DecrementHPMana (armor=0.2 gives 69/77/53 HP).
	const want = "b649e313eddb9eb9e7e54f960fbe37091b54106e"
	if got != want {
		t.Fatalf("351 hash mismatch: got %s, want %s\ntrace: %s", got, want, strings.Join(trace, " "))
	}
}
