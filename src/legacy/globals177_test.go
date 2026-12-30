package legacy

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the updates of the switches, the sounds of the moves of the
// monsters, the effects before the attacks of the players, the ends of the summons, and the uses
// of the warps of the quests. The expected values are those of the original C code.

func TestSwitchMovePreAttackSummonWarp(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	nl := newTestNetList(t, s)
	t.Cleanup(s.Players.ResetAll)
	setTestTypes(t, s, "Spike", "PeriodicSpike", "Rock")
	typs := []uint16{uint16(s.Types.IndByID("Spike")), uint16(s.Types.IndByID("PeriodicSpike")), uint16(s.Types.IndByID("Rock"))}
	require.NotZero(t, s.Walls.Init())
	t.Cleanup(s.Walls.Free)
	// (The count of the definitions of the walls, not exported: of one, of no flags.)
	defs := reflect.ValueOf(&s.Walls).Elem().FieldByName("defsCnt")
	defsPtr := (*int)(unsafe.Pointer(defs.UnsafeAddr()))
	*defsPtr = 1
	t.Cleanup(func() { *defsPtr = 0 })
	// The flag of the paths of the AI (of their objects indexed), not exported.
	calc := reflect.ValueOf(&s.AI.Paths).Elem().FieldByName("calculated")
	calcPtr := (*bool)(unsafe.Pointer(calc.UnsafeAddr()))
	t.Cleanup(func() { *calcPtr = false })
	// The frames of the animations of the players (of their counts and lengths), not exported.
	fv := reflect.ValueOf(&s.Types).Elem().FieldByName("playerAnimFrames")
	frames := (*[][2]int)(unsafe.Pointer(fv.UnsafeAddr()))
	oldFrames := append([][2]int(nil), *frames...)
	t.Cleanup(func() { *frames = oldFrames })
	require.Greater(t, len(*frames), 6)
	oldPlay := noxflags.GetGamePlay()
	t.Cleanup(func() {
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(oldPlay)
	})
	// The list of the objects of collides or updates (of its first and last), the flag of the
	// warps open (at 1556120), and the stage of the quest.
	first := cvar(ctestvar_dword_5d4594_2488604()).restored(t)
	last := cvar(ctestvar_dword_5d4594_2488608()).restored(t)
	open := cmemmap(0x5D4594, 1556120, 4).restored(t)
	stage := cmemmap(0x587000, 202028, 4).restored(t)
	var (
		calls   []any
		mems    testMems
		limitOK bool
		summon  cmem
	)
	// (Go functions of the C code, of hooks of the tests: they log their arguments.)
	oldCast := Nox_xxx_castSpellByUser_4FDD20
	Nox_xxx_castSpellByUser_4FDD20 = func(a1 int, a2 *server.Object, a3 unsafe.Pointer) int {
		calls = append(calls, "cast", mems.ref(uint32(a1)), mems.ref(uint32(uintptr(unsafe.Pointer(a2)))), mems.ref(uint32(uintptr(a3))))
		return 0
	}
	oldLimit, oldSummon := Nox_xxx_checkSummonedCreaturesLimit_500D70, Nox_xxx_unitDoSummonAt_5016C0
	Nox_xxx_checkSummonedCreaturesLimit_500D70 = func(u *server.Object, ind int) bool {
		calls = append(calls, "limit", mems.ref(uint32(uintptr(unsafe.Pointer(u)))), ind)
		return limitOK
	}
	Nox_xxx_unitDoSummonAt_5016C0 = func(typID int, pos types.Pointf, owner *server.Object, dir server.Dir16) *server.Object {
		calls = append(calls, "summon", typID, math.Float32bits(pos.X), math.Float32bits(pos.Y), mems.ref(uint32(uintptr(unsafe.Pointer(owner)))), int(dir))
		if summon == nil {
			return nil
		}
		return (*server.Object)(summon.ptr(0))
	}
	oldNext := Nox_server_questNextStageThreshold_4D74F0
	Nox_server_questNextStageThreshold_4D74F0 = func(lvl int) int {
		calls = append(calls, "next", lvl)
		return 7*lvl + 3
	}
	t.Cleanup(func() {
		Nox_xxx_castSpellByUser_4FDD20 = oldCast
		Nox_xxx_checkSummonedCreaturesLimit_500D70, Nox_xxx_unitDoSummonAt_5016C0 = oldLimit, oldSummon
		Nox_server_questNextStageThreshold_4D74F0 = oldNext
		testForces = nil
	})
	logFn := uint32(uintptr(ctestfn_nox_xxx_castSpellByUser_4FDD20()))
	mult := uint32(uintptr(ctestfn_nox_xxx_effectDamageMultiplier_4E04C0()))
	speed := uint32(uintptr(ctestfn_nox_xxx_effectProjectileSpeed_4E09B0()))
	recoil := uint32(uintptr(ctestfn_nox_xxx_recoilEffect_4E0640()))
	// The functions of the effects: of the logs of their first 3 arguments, the multipliers of the
	// damages (at their 5th one) and the speeds of the projectiles (at 544 of their 5th one), and the
	// recoils (of a force applied to their 4th one, from their 2nd one).
	fns := []uint32{0, logFn, mult, speed, recoil}
	floats := []float32{0, 0.5, 1, 2, -1.5, 3.25, 100}
	rf := func(r interface{ IntN(int) int }) uint32 { return math.Float32bits(floats[r.IntN(len(floats))]) }
	// atLow is n bytes of C memory at an address of the low byte lo: the C code has results of the
	// low bytes of addresses.
	atLow := func(n int, lo uint8) cmem {
		m := newCmem(t, n+256)
		off := int((uint32(lo) - uint32(m.addr(0))) & 0xFF)
		return m[off : off+n]
	}
	// forces are the forces applied (of their objects as refs).
	forces := func() []any {
		var res []any
		for i := 0; i+4 <= len(testForces); i += 4 {
			res = append(res, mems.ref(uint32(testForces[i].(uintptr))), testForces[i+1], testForces[i+2], testForces[i+3])
		}
		testForces = nil
		return res
	}
	// players are units of new players (of the class 4 and the players at 276 of their data, and
	// of the bits of the players of sub_419E60).
	players := func(r interface{ IntN(int) int }) (units, pls []cmem) {
		s.Players.ResetAll()
		for i, n := 0, 1+r.IntN(3); i < n; i++ {
			pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			u := newObject(t)
			setObjServer(t, u, s)
			u.set32(8, 4)
			ud := newCmem(t, 2200)
			ud.setPtr(276, pl)
			u.setPtr(748, ud)
			pl.setPtr(2056, u)
			s.Players.SetXxx((*server.Object)(u.ptr(0)), int32(r.IntN(4)/3))
			units, pls = append(units, u), append(pls, pl)
			mems = append(mems, u, ud, pl)
		}
		return units, pls
	}
	unsetPlayers := func(units []cmem) {
		for _, u := range units {
			s.Players.SetXxx((*server.Object)(u.ptr(0)), 0)
		}
	}
	var res []any
	for seed := uint64(0); seed < 4000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		calls, mems, testForces, summon = nil, nil, nil, nil
		var ret any
		switch r.IntN(5) {
		case 0:
			*calcPtr = true
			// The switch (of its flags at 16, its collide at 696, its update at 744, its class, its
			// type, its flags of the list at 464, and its sync at 132 and 152), and the list (of its
			// first and last).
			obj, prev := newObject(t), newObject(t)
			flags := []uint32{0, 0x1000000, 0x40, 0x1000040}[r.IntN(4)] | r.Uint32()&[]uint32{0, 4, 0xC, 0xFF, 0xFFFFFFFF}[r.IntN(5)]
			obj.set32(16, flags)
			obj.set32(696, []uint32{0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(4)])
			obj.set32(744, []uint32{0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(4)])
			obj.set32(8, []uint32{0, 0, 0x400000, 0x80, 0x2008, r.Uint32()}[r.IntN(6)])
			obj.set16(4, typs[r.IntN(len(typs))])
			obj[464] = uint8(r.IntN(4))
			obj.set32(460, r.Uint32()&0xFFFF)
			obj.set32(132, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			obj.set32(152, r.Uint32())
			mems = testMems{obj, prev}
			first.set32(0, 0)
			last.set32(0, 0)
			if r.IntN(2) == 0 {
				prev.set32(460, 0)
				first.setPtr(0, prev)
				last.setPtr(0, prev)
			}
			v := ctest_nox_xxx_updateSwitch_53B320(obj.ptr(0))
			ret = []any{v, obj.u32(16), obj.u32(132), obj.u32(152), obj[464], mems.ref(obj.u32(460)), mems.ref(prev.u32(460)), mems.ref(first.u32(0)), mems.ref(last.u32(0)), *calcPtr}
		case 1:
			// The monster (of its class, its subclass at 12 of the walks 0x30, and its code at 36),
			// of its data (of its frame at 481, its flag at 482, its def at 484 (of its frames of the
			// steps at 100 and 104) and its sound set at 488 (of the sound at 72)), at addresses of
			// low bytes of the tests.
			obj, ud := newTestMonster(t)
			setObjServer(t, obj, s)
			obj.set32(8, []uint32{2, 2, 2, 0, 4, r.Uint32()}[r.IntN(6)])
			obj[12] = []uint8{0, 0, 0x10, 0x20, 0x30, uint8(r.Uint32())}[r.IntN(6)]
			frame := []uint32{0, 1, 2, 100, 0xFFFFFFFF, r.Uint32()}[r.IntN(6)]
			s.SetFrame(frame)
			code := []uint32{0, 0, 1, 5, r.Uint32()}[r.IntN(5)]
			obj.set32(36, code)
			// The frames of the animations (of no counts of 0, and no lengths of -1: the C code
			// divides by them).
			for i := range *frames {
				cnt := []int{1, 1, 2, 3, 4, 8, 15, 0x7FFFFFFF, -1, -5, int(int32(r.Uint32() | 1))}[r.IntN(11)]
				ln := []int{0, 0, 1, 2, 3, -2, -3, 0x7FFFFFFF, int(int32(r.Uint32()))}[r.IntN(9)]
				if ln == -1 {
					ln = 0
				}
				(*frames)[i] = [2]int{cnt, ln}
			}
			cnt, ln := uint32(int32((*frames)[4][0])), uint32(int32((*frames)[4][1]))+1
			v4 := code + frame
			v5, v5p := v4/ln%cnt, (v4-1)/ln%cnt
			ud[481] = []uint8{0, 1, 2, uint8(r.Uint32())}[r.IntN(4)]
			ud[482] = []uint8{0, 0, 1, uint8(r.Uint32())}[r.IntN(4)]
			ud[483] = uint8(r.Uint32())
			lo := uint8(r.Uint32())
			def := atLow(112, lo)
			steps := func() uint32 {
				return []uint32{v5, v5, v5p, v5 + 1, uint32(ud[481]), uint32(ud[481]), uint32(ud[481]) | 0x100, uint32(r.IntN(4)), r.Uint32()}[r.IntN(9)]
			}
			def.set32(100, steps())
			def.set32(104, steps())
			ud.setPtr(484, def)
			set := atLow(76, lo^uint8(1+r.IntN(255)))
			set.set32(72, []uint32{0, 1, 100, 300, uint32(r.IntN(1000))}[r.IntN(5)])
			if r.IntN(4) != 0 {
				ud.setPtr(488, set)
			}
			mems = testMems{obj, ud, def, set}
			v := ctest_nox_xxx_monsterMoveAudio_534030(obj.addr(0))
			ret = []any{v, snd.take(mems)}
		case 2:
			noxflags.UnsetGamePlay(noxflags.GetGamePlay())
			noxflags.SetGamePlay(noxflags.GameplayFlag([]uint32{0, 0, 1, r.Uint32()}[r.IntN(4)]))
			// The units (of their classes, subclasses, types, teams and buffs at 340, and of the
			// players at 276 of their data, of their flags at 3680).
			unit := func(cls uint32) cmem {
				u, ud := newTestMonster(t)
				setObjServer(t, u, s)
				u.set32(8, cls)
				u[12] = []uint8{0, 0, 8, 0x20, uint8(r.Uint32())}[r.IntN(5)]
				u.set16(4, typs[r.IntN(len(typs))])
				u[52] = uint8(r.IntN(3))
				u.set32(340, []uint32{0, 0, 1 << 23, 1 << 27, 1<<23 | 1<<27, 1 << 22, 1 << 24, 1 << 28, r.Uint32() & 0xFFFF}[r.IntN(9)])
				pl := newCmem(t, 4800)
				pl[3680] = uint8(r.IntN(2))
				ud.setPtr(276, pl)
				mems = append(mems, u, ud, pl)
				return u
			}
			// The attacker (or none), the target (of the classes 6, or not, or the attacker, or
			// none), the weapon (of its 4 modifiers at its init data at 692, and a word after them, of
			// the functions at 52; or none), and the damage (of a float at 0, and a speed at 544).
			var a1, a2, a3 cmem
			if r.IntN(6) != 0 {
				a1 = unit([]uint32{0, 2, 4, 4, 6, 1}[r.IntN(6)])
			}
			switch r.IntN(5) {
			case 0:
			case 1:
				a2 = a1
			default:
				a2 = unit([]uint32{0, 1, 2, 2, 4, 4, 6, 8, r.Uint32()}[r.IntN(9)])
			}
			if r.IntN(6) != 0 {
				a3 = newObject(t)
				a3.set32(56, rf(r))
				a3.set32(60, rf(r))
				mods := newCmem(t, 20)
				a3.setPtr(692, mods)
				mems = append(mems, a3, mods)
				for k := 0; k < 5; k++ {
					if r.IntN(4) == 0 {
						continue
					}
					m := newCmem(t, 144)
					m.set32(40, fns[r.IntN(len(fns))])
					m.set32(52, fns[r.IntN(len(fns))])
					m.set32(64, fns[r.IntN(len(fns))])
					m.set32(44, rf(r))
					m.set32(56, rf(r))
					mems = append(mems, m)
					mods.setPtr(4*k, m)
				}
			}
			dmg := newCmem(t, 560)
			dmg.set32(0, rf(r))
			dmg.set32(544, rf(r))
			mems = append(mems, dmg)
			v := ctest_nox_xxx_playerPreAttackEffects_538290(addrOf(a1), addrOf(a2), addrOf(a3), dmg.addr(0))
			ret = []any{v, dmg.u32(0), dmg.u32(544)}
		case 3:
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 0, 0x200, 0x200, r.Uint32()}[r.IntN(5)]))
			// The summon (of its spell at 4, its caster at 16, its frame at 68, its type at 72, its
			// position at 74, its direction at 82 and its flag at 85), of the caster (a unit of a
			// player, of its scrolls of the beasts at 4244, or not; of its flags at 16), or none.
			units, pls := players(r)
			d := newCmem(t, 120)
			mems = append(mems, d)
			spell := []uint32{74, 75, 76, 90, 113, 114, 73, uint32(72 + r.IntN(50))}[r.IntN(8)]
			d.set32(4, spell)
			var caster cmem
			switch r.IntN(6) {
			case 0:
			case 1:
				caster = newObject(t)
				caster.set32(8, []uint32{0, 2, 1, 0x400}[r.IntN(4)])
				mems = append(mems, caster)
			default:
				caster = units[r.IntN(len(units))]
			}
			if caster != nil {
				caster.set32(16, []uint32{0, 0, 0, 0x20, 0x8000, 0x8020, 0x10, r.Uint32() & 0xFFFF}[r.IntN(8)])
			}
			d.setPtr(16, caster)
			for _, pl := range pls {
				for k := -2; k < 50; k++ {
					pl.set32(4244+4*k, []uint32{0, 0, 1, 0x100, r.Uint32()}[r.IntN(5)])
				}
			}
			frame := []uint32{0, 1, 100, 0xFFFFFFFF, r.Uint32()}[r.IntN(5)]
			s.SetFrame(frame)
			d.set32(68, []uint32{frame + 1, frame + 1, frame + 1, frame, frame + 2, 0, r.Uint32()}[r.IntN(7)])
			d.set16(72, uint16(r.Uint32()))
			// (Of the low words of the positions, past the type.)
			d.set32(74, math.Float32bits(float32(r.IntN(100000))/7))
			d.set32(78, math.Float32bits(float32(r.IntN(100000))/7))
			d[82] = uint8(r.Uint32())
			d[85] = []uint8{0, 2, uint8(r.Uint32())}[r.IntN(3)]
			limitOK = r.IntN(3) != 0
			if r.IntN(4) != 0 {
				summon = newObject(t)
				setObjServer(t, summon, s)
				mems = append(mems, summon)
			}
			v := ctest_nox_xxx_summonFinish_5010D0((*summonSpellData)(intPtr(d.addr(0))))
			ret = []any{v, d[85], nl.take(), snd.take(mems)}
			unsetPlayers(units)
		default:
			units, _ := players(r)
			// The unit (of a player, or not), and the warp (of the frame at 256 of its use data at
			// 736), at positions in the map, or out of it. (Of no negative positions of the warp: the
			// trace of the vision to them never ends, of the unit in the map.)
			var a1 cmem
			if r.IntN(4) != 0 {
				a1 = units[r.IntN(len(units))]
			} else {
				a1 = newObject(t)
				a1.set32(8, []uint32{0, 2, 1, 0x400}[r.IntN(4)])
			}
			item := newObject(t)
			item.set32(8, []uint32{0, 0x10, 0x400}[r.IntN(3)])
			pos := []float32{0, 11.5, 100.25, 2000, 5800, 6000, -30}
			for i, o := range []cmem{a1, item} {
				n := len(pos) - i
				o.set32(56, math.Float32bits(pos[r.IntN(n)]))
				o.set32(60, math.Float32bits(pos[r.IntN(n)]))
			}
			use := newCmem(t, 260)
			item.setPtr(736, use)
			frame := []uint32{0, 1, 90, 91, 1000, 0x80000000, 0xFFFFFFFF, r.Uint32()}[r.IntN(8)]
			fps := []uint32{0, 1, 30, 0x55555556, 0x80000000, r.Uint32()}[r.IntN(6)]
			s.SetFrame(frame)
			s.SetTickRate(fps)
			use.set32(256, []uint32{0, 0, frame, frame - 3*fps, frame - 3*fps - 1, frame - 3*fps + 1, 1, r.Uint32()}[r.IntN(8)])
			open.set32(0, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			stage.set32(0, []uint32{0, 1, 5, r.Uint32() & 0xFF}[r.IntN(4)])
			// The walls (on the cells of x+y = 90, between some of the positions, of the vision), or
			// none.
			s.Walls.Reset()
			if r.IntN(2) == 0 {
				for k := 0; k <= 90; k++ {
					nox_xxx_wallCreateAt_410250(k, 90-k)
				}
			}
			v := ctest_sub_53F830(a1.addr(0), item.addr(0))
			ret = []any{v, use.u32(256), nl.take()}
			unsetPlayers(units)
		}
		res = append(res, ret, calls, forces())
	}
	require.Equal(t, "cdfac37f4c20db4e58c2b1aa6a925578dc9b7a01", hashResults(res...))
}
