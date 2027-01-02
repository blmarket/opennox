//go:build linux && 386 && !server

package opennox

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/internal/difftest/golden"
	"github.com/opennox/opennox/v1/internal/replay/timeline"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// Original routines used by the inventory comparisons.
const (
	vaInvPut          = 0x4F3070 // nox_xxx_inventoryPutImpl_4F3070: item first in the holder's list, holder, owner
	vaInvRemove       = 0x4ED0C0 // sub_4ED0C0: unlink an item from its holder, clear holder and owner
	vaGoldAdd         = 0x4FA590 // nox_xxx_playerAddGold_4FA590
	vaGoldSub         = 0x4FA5D0 // nox_xxx_playerSubGold_4FA5D0: clamps at zero
	vaGoldSet         = 0x4FA620 // nox_object_setGold_4FA620: signed change, players only
	vaGoldGet         = 0x4FA6D0 // nox_object_getGold_4FA6D0: 0 for nil and non-players
	vaNPCEquipWep     = 0x53A2C0 // nox_xxx_NPCEquipWeapon_53A2C0
	vaNPCUnequipWep   = 0x53A030 // nox_xxx_equipWeaponNPC_53A030
	vaNPCEquipArmor   = 0x53E520 // nox_xxx_NPCEquipArmor_53E520
	vaNPCUnequipArmor = 0x53E3A0 // sub_53E3A0
	vaUseConsume      = 0x53EE10 // nox_xxx_useConsume_53EE10
	vaRechargeItem    = 0x53C520 // nox_xxx_rechargeItem_53C520
	vaInvCountObjs    = 0x4E7D30 // nox_xxx_inventoryCountObjects_4E7D30
	vaDamageWeapon    = 0x4E1560 // nox_xxx_playerDamageWeapon_4E1560
	vaEquipDamage     = 0x4E16D0 // nox_xxx_equipDamage_4E16D0
	vaDamageArmor     = 0x4E1500 // nox_xxx_damageArmor_4E1500
	vaDurabilityTier  = 0x57B190 // sub_57B190
	vaDeletedList     = 0x752928 // s.Objs.DeletedList
	vaRecalcArmor     = 0x53E300 // nox_xxx_recalculateArmorVal_53E300
	vaDamageItems     = 0x4E2180 // nox_xxx_playerDamageItems_4E2180
	vaCalcBoltDamage  = 0x4EF1E0 // nox_xxx_calcBoltDamage_4EF1E0
	vaSetSecWeapon    = 0x53AB90 // sub_53AB90
	vaPlayerEquipWep  = 0x53A420 // nox_xxx_playerEquipWeapon_53A420
	vaPlayerDequipWep = 0x53A140 // nox_xxx_playerDequipWeapon_53A140
	vaPlayerEquipArm  = 0x53E650 // nox_xxx_playerEquipArmor_53E650
	vaPlayerDequipArm = 0x53E430 // sub_53E430
	vaWepModHead      = 0x611C64 // s.Modif.Dword_5d4594_251600
	vaArmModHead      = 0x611C6C // s.Modif.Dword_5d4594_251608
	vaArcherBoltType  = 0x75339C // cached ArcherBolt type ID in 0x4EF1E0
)

// Player fixture: the unit's update data and player record live in the
// arena after the objects; the protection IDs stay 0 (below 657757279),
// so protection bookkeeping is skipped by both sides.
const (
	invPlayerUpdate = golden.ArenaBase + 0x10000
	invPlayerRec    = golden.ArenaBase + 0x11000
	invPlayerUDSize = 0x200
	invPlayerSize   = 0x1300
	offPlayerGold   = 2164
	offPlayerOver   = 3656
)

// linkPlayer makes object i a player unit with the given gold.
func (ip *invProgram) linkPlayer(i int, gold uint32) {
	ip.p.Fill(invPlayerUpdate, invPlayerUDSize, 0)
	ip.p.Fill(invPlayerRec, invPlayerSize, 0)
	ip.p.WriteU32(invObjAddr(i)+748, invPlayerUpdate)
	ip.p.WriteU32(invPlayerUpdate+276, invPlayerRec)
	ip.p.WriteU32(invPlayerRec+offPlayerGold, gold)
}

// readPlayer reads the player update data and record.
func (ip *invProgram) readPlayer() {
	ip.p.Read(invPlayerUpdate, invPlayerUDSize)
	ip.fields = append(ip.fields, nil)
	ip.p.Read(invPlayerRec, invPlayerSize)
	ip.fields = append(ip.fields, func(off int) string {
		switch off &^ 3 {
		case offPlayerGold:
			return "player.GoldVal (+2164)"
		case offPlayerOver:
			return "player.Field3656 overweight (+3656)"
		}
		return fmt.Sprintf("player byte %d", off)
	})
}

// Inventory fixture layout: objects 0x400 apart in the arena.
func invObjAddr(i int) uint32 { return golden.ArenaBase + 0x1000 + uint32(i)*0x400 }

// invFixture describes one object written into the arena.
type invFixture struct {
	name     string
	class    object.Class
	subclass object.SubClass
	flags    object.Flags
	typ      uint16
	weight   uint8
	capacity uint16
}

func (f invFixture) object(i int) server.Object {
	var o server.Object
	o.ObjClass = f.class
	o.ObjSubClass = f.subclass
	o.ObjFlags = f.flags
	o.TypeInd = f.typ
	o.Weight = f.weight
	o.CarryCapacity = f.capacity
	o.NetCode = uint32(100 + i)
	return o
}

// invProgram holds a program over a fixed set of objects and reads every
// object after each step, so ordering, links and owners are all compared.
type invProgram struct {
	p      *golden.Program
	objs   []invFixture
	fields []golden.Field
	mask   map[int][][2]int
	marks  int
	player bool // readAll also reads the player fixture
}

func newInvProgram(objs ...invFixture) *invProgram {
	ip := &invProgram{p: golden.NewProgram(), objs: objs, mask: map[int][][2]int{}}
	for i, f := range objs {
		o := f.object(i)
		ip.p.Write(invObjAddr(i), objBytes(&o))
	}
	return ip
}

// readAll reads every object fixture.
func (ip *invProgram) readAll() {
	for i, f := range ip.objs {
		ip.p.Read(invObjAddr(i), objSize)
		ip.mask[len(ip.fields)] = callbackMask
		ip.fields = append(ip.fields, objField(f.name))
	}
	if ip.player {
		ip.readPlayer()
	}
}

func (ip *invProgram) step(call func(p *golden.Program)) {
	ip.p.Mark(uint32(ip.marks))
	ip.marks++
	call(ip.p)
	ip.readAll()
}

// Original object offsets checked by transition assertions.
const (
	offInvHolder  = 492
	offInvNext    = 496
	offInvPrev    = 500
	offInvFirst   = 504
	offOwner      = 508
	offOwnedNext  = 512
	offOwnedFirst = 516
)

// invStates are the Game.exe object reads after each step.
type invStates struct {
	n     int
	reads [][]byte
}

func (ip *invProgram) states(t *testing.T) invStates {
	t.Helper()
	st := invStates{n: len(ip.objs)}
	if ip.player {
		st.n += 2
	}
	for _, r := range (golden.Machine{}).Run(t, ip.p) {
		if r.Kind == "read" {
			st.reads = append(st.reads, r.Data)
		}
	}
	return st
}

func (st invStates) obj(step, i int) []byte { return st.reads[step*st.n+i] }

func (st invStates) want(t *testing.T, step, i, off int, v uint32, what string) {
	t.Helper()
	if got := u32s(st.obj(step, i)[off : off+4])[0]; got != v {
		t.Errorf("step %d: %s: object %d word +%d is %#x, want %#x", step, what, i, off, got, v)
	}
}

// same asserts that no object changed between two steps.
func (st invStates) same(t *testing.T, step, prev int, what string) {
	t.Helper()
	for i := 0; i < st.n; i++ {
		if string(st.obj(step, i)) != string(st.obj(prev, i)) {
			t.Errorf("step %d: %s: object %d changed", step, what, i)
		}
	}
}

func invSide(t *testing.T) *golden.GoSide {
	side := goldenSide(t, map[uint32]func(*golden.GoCall){
		vaInvPut: func(c *golden.GoCall) {
			legacy.Nox_xxx_inventoryPutImpl_4F3070(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int(c.Args[2]))
		},
		vaInvRemove: func(c *golden.GoCall) {
			legacy.Sub_4ED0C0(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
		vaGoldAdd: func(c *golden.GoCall) { legacy.Nox_xxx_playerAddGold_4FA590(arenaObj(c.Args[0]), int(int32(c.Args[1]))) },
		vaGoldSub: func(c *golden.GoCall) { legacy.Nox_xxx_playerSubGold_4FA5D0(arenaObj(c.Args[0]), int(int32(c.Args[1]))) },
		vaGoldSet: func(c *golden.GoCall) { legacy.Nox_object_setGold_4FA620(arenaObj(c.Args[0]), int(int32(c.Args[1]))) },
		vaGoldGet: func(c *golden.GoCall) { c.EAX = uint32(legacy.Nox_object_getGold_4FA6D0(arenaObj(c.Args[0]))) },
		vaNPCEquipWep: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenNPCEquipWeapon_53A2C0(arenaObj(c.Args[0]), arenaObj(c.Args[1])))
		},
		vaNPCUnequipWep: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenNPCUnequipWeapon_53A030(arenaObj(c.Args[0]), arenaObj(c.Args[1])))
		},
		vaNPCEquipArmor: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenNPCEquipArmor_53E520(arenaObj(c.Args[0]), arenaObj(c.Args[1])))
		},
		vaNPCUnequipArmor: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenNPCUnequipArmor_53E3A0(arenaObj(c.Args[0]), arenaObj(c.Args[1])))
		},
		vaUseConsume: func(c *golden.GoCall) {
			if nox_xxx_useConsume_53EE10(arenaObj(c.Args[0]), arenaObj(c.Args[1])) {
				c.EAX = 1
			}
		},
		vaRechargeItem: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenRechargeItem_53C520(arenaObj(c.Args[0]), int32(c.Args[1])))
		},
		vaInvCountObjs: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenInventoryCountObjects_4E7D30(arenaObj(c.Args[0]), int32(c.Args[1])))
		},
		vaDamageWeapon: func(c *golden.GoCall) {
			item := attachArenaServer(arenaObj(c.Args[0]))
			if item != nil && item.Damage == nil {
				item.Damage = server.DefaultDamage
			}
			legacy.GoldenDamageWeapon_4E1560(item, attachArenaServer(arenaObj(c.Args[1])), attachArenaServer(arenaObj(c.Args[2])), attachArenaServer(arenaObj(c.Args[3])), f32(c.Args[4]), int32(c.Args[5]))
		},
		vaEquipDamage: func(c *golden.GoCall) {
			item := attachArenaServer(arenaObj(c.Args[0]))
			if item != nil && item.Damage == nil {
				item.Damage = server.DefaultDamage
			}
			legacy.GoldenEquipDamage_4E16D0(item, attachArenaServer(arenaObj(c.Args[1])), attachArenaServer(arenaObj(c.Args[2])), attachArenaServer(arenaObj(c.Args[3])), f32(c.Args[4]), int32(c.Args[5]))
		},
		vaDamageArmor: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenDamageArmor_4E1500(attachArenaServer(arenaObj(c.Args[0])), attachArenaServer(arenaObj(c.Args[1])), attachArenaServer(arenaObj(c.Args[2])), int32(c.Args[3]), int32(c.Args[4])))
		},
		vaDurabilityTier: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenDurabilityTier_57B190(uint16(c.Args[0]), uint16(c.Args[1])))
		},
		vaRecalcArmor: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenRecalcArmor_53E300(arenaObj(c.Args[0])))
		},
		vaDamageItems: func(c *golden.GoCall) {
			u := attachArenaServer(arenaObj(c.Args[0]))
			for it := u.InvFirstItem; it != nil; it = it.InvNextItem {
				attachArenaServer(it)
				if it.Damage == nil {
					it.Damage = server.DefaultDamage
				}
			}
			legacy.GoldenDamageItems_4E2180(u, attachArenaServer(arenaObj(c.Args[1])), attachArenaServer(arenaObj(c.Args[2])), int32(c.Args[3]), int32(c.Args[4]))
		},
		vaCalcBoltDamage: func(c *golden.GoCall) {
			mod := (*server.Modifier)(unsafe.Pointer(uintptr(c.Args[1])))
			c.ST0 = legacy.GoldenCalcBoltDamage_4EF1E0(int32(c.Args[0]), mod)
		},
		vaSetSecWeapon: func(c *golden.GoCall) {
			legacy.GoldenSetSecondaryWeapon_53AB90(arenaObj(c.Args[0]), arenaObj(c.Args[1]))
		},
		vaPlayerEquipWep: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenPlayerEquipWeapon_53A420(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2]), int32(c.Args[3])))
		},
		vaPlayerDequipWep: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenPlayerDequipWeapon_53A140(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2]), int32(c.Args[3])))
		},
		vaPlayerEquipArm: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenPlayerEquipArmor_53E650(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2]), int32(c.Args[3])))
		},
		vaPlayerDequipArm: func(c *golden.GoCall) {
			c.EAX = uint32(legacy.GoldenPlayerDequipArmor_53E430(arenaObj(c.Args[0]), arenaObj(c.Args[1]), int32(c.Args[2]), int32(c.Args[3])))
		},
	})
	side.Globals = append(side.Globals,
		golden.Var(vaDeletedList, &noxServer.Objs.DeletedList),
		golden.Var(vaWepModHead, &noxServer.Modif.Dword_5d4594_251600),
		golden.Var(vaArmModHead, &noxServer.Modif.Dword_5d4594_251608),
	)
	return side
}

// Item classes used by fixtures (none triggers sounds or player reports).
const (
	invClassWeapon = object.Class(0x1000000)
	invClassArmor  = object.Class(0x2000000)
	invClassFood   = object.Class(0x10)
)

// chestHolder is a non-player, non-monster holder: pickup and removal run
// only list and owner bookkeeping (no player reports or protection).
func invBasicObjs() []invFixture {
	return []invFixture{
		{name: "holder", class: 0, capacity: 100},
		{name: "sword", class: invClassWeapon, typ: 7, weight: 10},
		{name: "apple1", class: invClassFood, typ: 9, weight: 1},
		{name: "apple2", class: invClassFood, typ: 9, weight: 1},
		{name: "shield", class: invClassArmor, typ: 11, weight: 5},
		{name: "deadholder", flags: object.FlagDestroyed},
		{name: "deaditem", class: invClassWeapon, flags: object.FlagDestroyed, typ: 7},
	}
}

// Pickup sequence: three items picked up in order (each becomes first),
// then rejected pickups (destroyed holder, destroyed item, nil holder,
// nil item), then removal from the front, the middle and the back, and
// re-pickup of a removed item on the same holder.
func invPickupProgram() *invProgram {
	ip := newInvProgram(invBasicObjs()...)
	h, sword, a1, a2, shield, dh, di := invObjAddr(0), invObjAddr(1), invObjAddr(2), invObjAddr(3), invObjAddr(4), invObjAddr(5), invObjAddr(6)
	put := func(holder, item, a3 uint32) { ip.step(func(p *golden.Program) { p.CallVoid(vaInvPut, holder, item, a3) }) }
	rm := func(holder, item uint32) { ip.step(func(p *golden.Program) { p.CallVoid(vaInvRemove, holder, item) }) }
	put(h, sword, 0)  // 0: first item
	put(h, a1, 1)     // 1: second item first, links prev
	put(h, a2, 0)     // 2: identical item in front of its twin
	put(h, shield, 0) // 3
	put(dh, a1, 0)    // 4: rejected, destroyed holder
	put(h, di, 0)     // 5: rejected, destroyed item
	put(0, a1, 0)     // 6: rejected, nil holder
	put(h, 0, 0)      // 7: rejected, nil item
	rm(h, a2)         // 8: middle
	rm(h, shield)     // 9: front
	rm(h, sword)      // 10: back
	put(h, a2, 0)     // 11: re-pickup, first again
	put(h, shield, 0) // 12
	rm(h, a1)         // 13: back again
	put(h, a1, 0)     // 14: re-pickup of the twin
	rm(0, a1)         // 15: nil holder, no change
	rm(h, 0)          // 16: nil item, no change
	return ip
}

func TestGoldenInventoryPickup(t *testing.T) {
	golden.RequireData(t)
	ip := invPickupProgram()
	res := golden.Check{Program: ip.p, Setup: invSide, Fields: ip.fields, Mask: ip.mask}.Compare(t)
	t.Logf("pickup: %d steps, %d calls and %d state reads compared", ip.marks, res.Calls, res.Reads)
	if golden.IsWorker() {
		return
	}
	// Both sides matched; assert on the Game.exe trace that each intended
	// transition happened.
	st := ip.states(t)
	h, sword, a1, a2, shield := invObjAddr(0), invObjAddr(1), invObjAddr(2), invObjAddr(3), invObjAddr(4)
	st.want(t, 0, 0, offInvFirst, sword, "sword first")
	st.want(t, 0, 1, offInvHolder, h, "sword holder")
	st.want(t, 0, 1, offOwner, h, "sword owner")
	st.want(t, 0, 0, offOwnedFirst, sword, "holder owns sword")
	st.want(t, 1, 0, offInvFirst, a1, "apple1 first")
	st.want(t, 1, 2, offInvNext, sword, "apple1 before sword")
	st.want(t, 1, 1, offInvPrev, a1, "sword after apple1")
	st.want(t, 2, 0, offInvFirst, a2, "apple2 first")
	st.want(t, 2, 3, offInvNext, a1, "apple2 before its twin")
	for s := 4; s <= 7; s++ {
		st.same(t, s, 3, "rejected pickup changes nothing")
	}
	st.want(t, 8, 3, offInvHolder, 0, "apple2 holder cleared")
	st.want(t, 8, 3, offOwner, 0, "apple2 owner cleared")
	st.want(t, 8, 4, offInvNext, a1, "list closed over apple2")
	st.want(t, 9, 0, offInvFirst, a1, "front removed")
	st.want(t, 10, 2, offInvNext, 0, "back removed")
	st.want(t, 11, 0, offInvFirst, a2, "apple2 first again")
	st.want(t, 11, 3, offInvHolder, h, "apple2 holder again")
	st.want(t, 12, 0, offInvFirst, shield, "shield first again")
	st.want(t, 14, 0, offInvFirst, a1, "apple1 first again")
	st.same(t, 15, 14, "nil holder removal changes nothing")
	st.same(t, 16, 14, "nil item removal changes nothing")
	goldenObserve(t, "inv.pickup", 4, res, "item-first-in-list", "holder-set", "owner-set")
	goldenObserve(t, "inv.reject", 4, res, "reject-destroyed", "reject-nil")
	goldenObserve(t, "inv.swap-identical", 2, res, "identical-items-ordered")
	goldenObserve(t, "inv.drop", 5, res, "item-removed", "holder-cleared")
	goldenObserve(t, "inv.repickup", 3, res, "item-first-again")
}

// Negative control: the two identical apples are picked up in the other
// order on the OpenNox side only. The earliest mismatch must be the
// holder's first item.
func TestGoldenInventorySwapNegative(t *testing.T) {
	golden.RequireData(t)
	ip := newInvProgram(invBasicObjs()...)
	h, a1, a2 := invObjAddr(0), invObjAddr(2), invObjAddr(3)
	// Pre-link both apples on each side in a different order by writing
	// the holder's list directly, then let the routine add the sword.
	ip.p.Only(golden.Original)
	ip.p.WriteU32(h+504, a2)
	ip.p.WriteU32(a2+496, a1)
	ip.p.WriteU32(a1+500, a2)
	ip.p.Only(golden.OpenNox)
	ip.p.WriteU32(h+504, a1)
	ip.p.WriteU32(a1+496, a2)
	ip.p.WriteU32(a2+500, a1)
	ip.p.Only(golden.Both)
	ip.step(func(p *golden.Program) { p.CallVoid(vaInvPut, h, invObjAddr(1), 0) })
	res := golden.Check{Program: ip.p, Setup: invSide, Fields: ip.fields, Mask: ip.mask}.Run(t)
	if golden.IsWorker() {
		return
	}
	if res.Status != "mismatch" || !strings.Contains(res.Detail, "sword.InvNextItem") {
		t.Fatalf("negative control not detected: %s %s", res.Status, res.Detail)
	}
	t.Logf("negative control detected: %s", res.Detail)
}

// Gold: add, subtract with and without clamping, signed change with and
// without underflow, and getters on a player, a non-player and nil.
func TestGoldenInventoryGold(t *testing.T) {
	golden.RequireData(t)
	ip := newInvProgram(invFixture{name: "player", class: object.ClassPlayer, capacity: 100}, invFixture{name: "chest", capacity: 100})
	ip.player = true
	ip.linkPlayer(0, 100)
	pl, chest := invObjAddr(0), invObjAddr(1)
	type op struct {
		va  uint32
		obj uint32
		v   int32
	}
	ops := []op{
		{vaGoldGet, pl, 0},    // 0: 100
		{vaGoldAdd, pl, 250},  // 1: 350
		{vaGoldSub, pl, 50},   // 2: 300
		{vaGoldSub, pl, 1000}, // 3: clamps to 0
		{vaGoldAdd, pl, 40},   // 4: 40
		{vaGoldSet, pl, 60},   // 5: 100
		{vaGoldSet, pl, -30},  // 6: 70
		{vaGoldSet, pl, -71},  // 7: underflow resets to 0
		{vaGoldSet, pl, 5},    // 8: 5
		{vaGoldSet, chest, 9}, // 9: non-player ignored
		{vaGoldSet, 0, 9},     // 10: nil ignored
		{vaGoldGet, chest, 0}, // 11: 0
		{vaGoldGet, 0, 0},     // 12: 0
		{vaGoldGet, pl, 0},    // 13: 5
	}
	for _, o := range ops {
		ip.step(func(p *golden.Program) {
			if o.va == vaGoldGet {
				p.Call(o.va, o.obj)
			} else {
				p.CallVoid(o.va, o.obj, uint32(o.v))
			}
		})
	}
	res := golden.Check{Program: ip.p, Setup: invSide, Fields: ip.fields, Mask: ip.mask}.Compare(t)
	t.Logf("gold: %d steps, %d calls and %d state reads compared", ip.marks, res.Calls, res.Reads)
	if golden.IsWorker() {
		return
	}
	st := ip.states(t)
	gold := func(step int) uint32 { return u32s(st.obj(step, 3)[offPlayerGold : offPlayerGold+4])[0] }
	for step, want := range []uint32{100, 350, 300, 0, 40, 100, 70, 0, 5, 5, 5, 5, 5, 5} {
		if g := gold(step); g != want {
			t.Errorf("step %d: gold %d, want %d", step, g, want)
		}
	}
	goldenObserve(t, "inv.gold", len(ops), res, "gold-changed")
}

// Negative control: the OpenNox player starts with one more gold coin.
// The earliest mismatch must be the gold getter's result.
func TestGoldenInventoryGoldNegative(t *testing.T) {
	golden.RequireData(t)
	ip := newInvProgram(invFixture{name: "player", class: object.ClassPlayer})
	ip.player = true
	ip.linkPlayer(0, 100)
	ip.p.Only(golden.OpenNox)
	ip.p.WriteU32(invPlayerRec+offPlayerGold, 101)
	ip.p.Only(golden.Both)
	ip.step(func(p *golden.Program) { p.CallVoid(vaGoldAdd, invObjAddr(0), 7) })
	res := golden.Check{Program: ip.p, Setup: invSide, Fields: ip.fields, Mask: ip.mask}.Run(t)
	if golden.IsWorker() {
		return
	}
	if res.Status != "mismatch" || !strings.Contains(res.Detail, "player.GoldVal") {
		t.Fatalf("negative control not detected: %s %s", res.Status, res.Detail)
	}
	t.Logf("negative control detected: %s", res.Detail)
}

// Player pickup without a network report (a3=0): items become first,
// protection is skipped (ID 0) and the overweight flag follows the total
// item weight against the carry capacity. Removal from a player reports
// the drop to the network and is compared separately.
func TestGoldenInventoryPlayerPickup(t *testing.T) {
	golden.RequireData(t)
	ip := newInvProgram(
		invFixture{name: "player", class: object.ClassPlayer, capacity: 12},
		invFixture{name: "sword", class: invClassWeapon, typ: 7, weight: 10},
		invFixture{name: "apple", class: invClassFood, typ: 9, weight: 2},
		invFixture{name: "apple2", class: invClassFood, typ: 9, weight: 1},
	)
	ip.player = true
	ip.linkPlayer(0, 0)
	pl := invObjAddr(0)
	for i := 1; i <= 3; i++ {
		ip.step(func(p *golden.Program) { p.CallVoid(vaInvPut, pl, invObjAddr(i), 0) })
	}
	res := golden.Check{Program: ip.p, Setup: invSide, Fields: ip.fields, Mask: ip.mask}.Compare(t)
	t.Logf("player pickup: %d steps, %d calls and %d state reads compared", ip.marks, res.Calls, res.Reads)
	if golden.IsWorker() {
		return
	}
	st := ip.states(t)
	over := func(step int) uint32 { return u32s(st.obj(step, 5)[offPlayerOver : offPlayerOver+4])[0] }
	for step, want := range []uint32{0, 0, 1} {
		if g := over(step); g != want {
			t.Errorf("step %d: overweight %d, want %d", step, g, want)
		}
	}
	st.want(t, 2, 0, offInvFirst, invObjAddr(3), "apple2 first")
	st.want(t, 2, 3, offOwner, pl, "player owns apple2")
	goldenObserve(t, "inv.pickup", 3, res, "item-first-in-list", "holder-set", "owner-set")
}

// Equip, swap identical weapons, equip/unequip armor, reject non-held or
// already-equipped items, and verify equipped weapon slot & FlagEquipped.
func TestGoldenInventoryEquipUnequip(t *testing.T) {
	golden.RequireData(t)
	const npcUD = golden.ArenaBase + 0x12000
	const npcUDSize = 0x900
	const zeroModInit = golden.ArenaBase + 0x14000
	ip := newInvProgram(
		invFixture{name: "npc", class: object.ClassMonster, capacity: 100},
		invFixture{name: "sword1", class: invClassWeapon, subclass: 0x10, typ: 7, weight: 8},
		invFixture{name: "sword2", class: invClassWeapon, subclass: 0x10, typ: 7, weight: 8},
		invFixture{name: "helmet", class: invClassArmor, subclass: 0x10, typ: 11, weight: 5},
		invFixture{name: "helmet2", class: invClassArmor, subclass: 0x10, typ: 11, weight: 5},
		invFixture{name: "unheld", class: invClassWeapon, subclass: 0x10, typ: 7, weight: 8},
	)
	npc, s1, s2, h1, h2, unheld := invObjAddr(0), invObjAddr(1), invObjAddr(2), invObjAddr(3), invObjAddr(4), invObjAddr(5)
	ip.p.Fill(npcUD, npcUDSize, 0)
	ip.p.Fill(zeroModInit, 64, 0)
	ip.p.WriteU32(npc+748, npcUD)
	for i := 1; i <= 5; i++ {
		ip.p.WriteU32(invObjAddr(i)+692, zeroModInit)
	}
	// Pick up s1, s2, h1, h2 (leave unheld outside inventory).
	ip.step(func(p *golden.Program) {
		p.CallVoid(vaInvPut, npc, s1, 0)
		p.CallVoid(vaInvPut, npc, s2, 0)
		p.CallVoid(vaInvPut, npc, h1, 0)
		p.CallVoid(vaInvPut, npc, h2, 0)
	})
	// Step 1: equip sword1 -> returns 1.
	ip.step(func(p *golden.Program) { p.Call(vaNPCEquipWep, npc, s1) })
	// Step 2: reject re-equip sword1 -> returns 0; reject unheld -> returns 0.
	ip.step(func(p *golden.Program) {
		p.Call(vaNPCEquipWep, npc, s1)
		p.Call(vaNPCEquipWep, npc, unheld)
	})
	// Step 3: swap identical weapon (equip sword2 -> unequip sword1, equip sword2).
	ip.step(func(p *golden.Program) { p.Call(vaNPCEquipWep, npc, s2) })
	// Step 4: equip armor helmet1 -> returns 1; then swap identical helmet2 -> returns 1.
	ip.step(func(p *golden.Program) {
		p.Call(vaNPCEquipArmor, npc, h1)
		p.Call(vaNPCEquipArmor, npc, h2)
	})
	// Step 5: unequip sword2 & helmet2 -> returns 1 each; unequip again -> returns 0.
	ip.step(func(p *golden.Program) {
		p.Call(vaNPCUnequipWep, npc, s2)
		p.Call(vaNPCUnequipArmor, npc, h2)
		p.Call(vaNPCUnequipWep, npc, s2)
		p.Call(vaNPCUnequipArmor, npc, h2)
	})
	// Read NPC update data at the end to verify Field516 (equipped weapon pointer) cleared.
	ip.p.Read(npcUD, npcUDSize)
	ip.fields = append(ip.fields, nil)

	res := golden.Check{Program: ip.p, Setup: invSide, Fields: ip.fields, Mask: ip.mask}.Compare(t)
	if golden.IsWorker() {
		return
	}
	st := ip.states(t)
	const offFlags = 16
	flag := func(step, i int) uint32 { return u32s(st.obj(step, i)[offFlags : offFlags+4])[0] }
	if flag(1, 1)&0x100 == 0 {
		t.Errorf("step 1: sword1 not equipped: flags=%#x", flag(1, 1))
	}
	if flag(3, 1)&0x100 != 0 || flag(3, 2)&0x100 == 0 {
		t.Errorf("step 3: identical swap failed: sword1=%#x sword2=%#x", flag(3, 1), flag(3, 2))
	}
	if flag(4, 3)&0x100 != 0 || flag(4, 4)&0x100 == 0 {
		t.Errorf("step 4: armor swap failed: helmet1=%#x helmet2=%#x", flag(4, 3), flag(4, 4))
	}
	if flag(5, 2)&0x100 != 0 || flag(5, 4)&0x100 != 0 {
		t.Errorf("step 5: unequip failed: sword2=%#x helmet2=%#x", flag(5, 2), flag(5, 4))
	}
	t.Logf("equip/unequip: %d steps, %d calls and %d state reads matched Game.exe", ip.marks, res.Calls, res.Reads)
	goldenObserve(t, "inv.equip", 4, res, "equipped-flag")
	goldenObserve(t, "inv.swap-identical", 2, res, "identical-items-ordered")
	goldenObserve(t, "inv.unequip", 4, res, "unequipped-flag")
}

// Consume food (healing, capping at max HP, rejecting at full HP, queueing
// deletion) plus wand charge recharging and inventory stack counting.
func TestGoldenInventoryConsumeAndCharges(t *testing.T) {
	golden.RequireData(t)
	const (
		hpAddr   = golden.ArenaBase + 0x13000
		useFood1 = golden.ArenaBase + 0x13100
		useFood2 = golden.ArenaBase + 0x13120
		useFood3 = golden.ArenaBase + 0x13140
		useWand  = golden.ArenaBase + 0x13200
	)
	ip := newInvProgram(
		invFixture{name: "hero", class: object.ClassPlayer, capacity: 100},
		invFixture{name: "apple1", class: invClassFood, typ: 9, weight: 1},
		invFixture{name: "apple2", class: invClassFood, typ: 9, weight: 1},
		invFixture{name: "apple3", class: invClassFood, typ: 9, weight: 1},
		invFixture{name: "wand", class: invClassWeapon, typ: 15, weight: 4},
	)
	hero, a1, a2, a3, wand := invObjAddr(0), invObjAddr(1), invObjAddr(2), invObjAddr(3), invObjAddr(4)
	ip.linkPlayer(0, 0)
	ip.p.WriteU32(vaDeletedList, 0)
	// HealthData: Cur=40, Field2=40, Max=100, Field6=0.
	ip.p.WriteU32(hpAddr, 40|(40<<16), 100, 0, 0, 0)
	ip.p.WriteU32(hero+556, hpAddr)
	// Food use data: heal 35, 50, 20.
	ip.p.WriteU32(useFood1, 35)
	ip.p.WriteU32(useFood2, 50)
	ip.p.WriteU32(useFood3, 20)
	ip.p.WriteU32(a1+736, useFood1)
	ip.p.WriteU32(a2+736, useFood2)
	ip.p.WriteU32(a3+736, useFood3)
	// Wand use data (mapWeaponUse): Current=2, Limit=5 (at offset 108), Value=0 (at offset 112).
	ip.p.Fill(useWand, 120, 0)
	ip.p.Write(useWand+108, []byte{5, 2, 0, 0})
	ip.p.WriteU32(wand+736, useWand)

	// Step 0: put all items in inventory and count apples (type 9 -> 3).
	ip.step(func(p *golden.Program) {
		p.CallVoid(vaInvPut, hero, a1, 0)
		p.CallVoid(vaInvPut, hero, a2, 0)
		p.CallVoid(vaInvPut, hero, a3, 0)
		p.CallVoid(vaInvPut, hero, wand, 0)
		p.Call(vaInvCountObjs, hero, 9)
	})
	// Step 1: consume apple1 (HP 40 -> 75, apple1 destroyed & unlinked).
	ip.step(func(p *golden.Program) { p.Call(vaUseConsume, hero, a1) })
	// Step 2: consume apple2 (HP 75 -> capped at 100, apple2 destroyed).
	ip.step(func(p *golden.Program) { p.Call(vaUseConsume, hero, a2) })
	// Step 3: try consume apple3 at full HP (rejected, apple3 NOT destroyed), recount apples (1 left).
	ip.step(func(p *golden.Program) {
		p.Call(vaUseConsume, hero, a3)
		p.Call(vaInvCountObjs, hero, 9)
	})
	// Step 4: recharge wand (+50 -> 50%, +60 -> charge increments 2->3, +500 -> caps at Limit=5).
	ip.step(func(p *golden.Program) {
		p.Call(vaRechargeItem, wand, 50)
		p.Call(vaRechargeItem, wand, 60)
		p.Call(vaRechargeItem, wand, 100)
		p.Call(vaRechargeItem, wand, 100)
		p.Call(vaRechargeItem, wand, 100)
	})
	ip.p.Read(hpAddr, 16)
	ip.fields = append(ip.fields, wordsField("hp.Cur/Field2", "hp.Max", "hp.Field8", "hp.Field12"))
	ip.p.Read(useWand+108, 8)
	ip.fields = append(ip.fields, wordsField("wand.Limit/Current", "wand.RechargeValue"))
	ip.p.Read(vaDeletedList, 4)
	ip.fields = append(ip.fields, wordsField("DeletedList"))

	res := golden.Check{Program: ip.p, Setup: invSide, Fields: ip.fields, Mask: ip.mask}.Compare(t)
	if golden.IsWorker() {
		return
	}
	st := ip.states(t)
	const offFlags = 16
	flag := func(step, i int) uint32 { return u32s(st.obj(step, i)[offFlags : offFlags+4])[0] }
	if flag(1, 1)&uint32(object.FlagDestroyed) == 0 {
		t.Errorf("step 1: apple1 not marked destroyed after consume")
	}
	if flag(2, 2)&uint32(object.FlagDestroyed) == 0 {
		t.Errorf("step 2: apple2 not marked destroyed after capped consume")
	}
	if flag(3, 3)&uint32(object.FlagDestroyed) != 0 {
		t.Errorf("step 3: apple3 destroyed at full HP")
	}
	t.Logf("consume/charges: %d steps, %d calls and %d reads matched Game.exe", ip.marks, res.Calls, res.Reads)
	goldenObserve(t, "inv.consume", 5, res, "item-consumed", "charges-recharged")
}

// Negative control: alter wand charges on OpenNox side by 1 and confirm mismatch.
func TestGoldenInventoryChargesNegative(t *testing.T) {
	golden.RequireData(t)
	const useWand = golden.ArenaBase + 0x13200
	ip := newInvProgram(invFixture{name: "wand", class: invClassWeapon, typ: 15})
	wand := invObjAddr(0)
	ip.p.Fill(useWand, 120, 0)
	ip.p.Only(golden.Original)
	ip.p.Write(useWand+108, []byte{5, 2, 0, 0})
	ip.p.Only(golden.OpenNox)
	ip.p.Write(useWand+108, []byte{5, 3, 0, 0})
	ip.p.Only(golden.Both)
	ip.p.WriteU32(wand+736, useWand)
	ip.p.Call(vaRechargeItem, wand, 100)
	ip.p.Read(useWand+108, 8)
	res := golden.Check{
		Program: ip.p,
		Setup:   invSide,
		Fields:  []golden.Field{wordsField("wand.Limit/Current", "wand.RechargeValue")},
	}.Run(t)
	if golden.IsWorker() {
		return
	}
	if res.Status != "mismatch" || !strings.Contains(res.Detail, "wand.Limit/Current") {
		t.Fatalf("charges negative control not detected: %s %s", res.Status, res.Detail)
	}
	t.Logf("charges negative control detected: %s", res.Detail)
}

// TestGoldenInventoryRecordingActions extracts real MSG_TRY_GET, MSG_TRY_EQUIP,
// MSG_TRY_DEQUIP, MSG_TRY_USE and MSG_TRY_DROP packets from the trusted .rep
// recordings and runs the corresponding inventory transitions against Game.exe.
func TestGoldenInventoryRecordingActions(t *testing.T) {
	golden.RequireData(t)
	files := timeline.Recordings(t)
	if len(files) == 0 {
		t.Skip("no completed recordings")
	}
	type recOp struct {
		op   netmsg.Op
		code uint16
	}
	var ops []recOp
	counts := map[netmsg.Op]int{}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		tl := timeline.Decode(data)
		if tl.Err != nil {
			t.Fatalf("%s: %v", filepath.Base(path), tl.Err)
		}
		for _, e := range tl.Entries {
			for _, pk := range e.Packets {
				raw := e.Data[pk.Offset : pk.Offset+pk.Len]
				switch pk.Op {
				case netmsg.MSG_TRY_GET, netmsg.MSG_TRY_EQUIP, netmsg.MSG_TRY_DEQUIP, netmsg.MSG_TRY_USE, netmsg.MSG_TRY_DROP:
					counts[pk.Op]++
					if len(ops) < 24 && len(raw) >= 3 {
						ops = append(ops, recOp{op: pk.Op, code: binary.LittleEndian.Uint16(raw[1:3])})
					}
				}
			}
		}
	}
	if len(ops) == 0 {
		t.Fatal("recordings contained no inventory packets")
	}
	// Build a holder plus distinct items keyed by the recorded net codes and
	// replay the recorded inventory operations (put, equip, dequip, drop) in order.
	const npcUD = golden.ArenaBase + 0x12000
	const zeroModInit = golden.ArenaBase + 0x14000
	fixtures := []invFixture{{name: "holder", class: object.ClassMonster, capacity: 200}}
	byCode := map[uint16]int{}
	for _, ro := range ops {
		if _, ok := byCode[ro.code]; !ok {
			byCode[ro.code] = len(fixtures)
			fixtures = append(fixtures, invFixture{name: fmt.Sprintf("item_%d", ro.code), class: invClassWeapon, subclass: 0x10, typ: 7, weight: 5})
		}
	}
	ip := newInvProgram(fixtures...)
	holder := invObjAddr(0)
	ip.p.Fill(npcUD, 0x900, 0)
	ip.p.Fill(zeroModInit, 64, 0)
	ip.p.WriteU32(holder+748, npcUD)
	// Assign exact recorded NetCodes and zero ModifierInitData to each item.
	for code, idx := range byCode {
		ip.p.WriteU32(invObjAddr(idx)+36, uint32(code))
		ip.p.WriteU32(invObjAddr(idx)+692, zeroModInit)
	}
	held := map[uint16]bool{}
	for _, ro := range ops {
		item := invObjAddr(byCode[ro.code])
		switch ro.op {
		case netmsg.MSG_TRY_GET:
			if !held[ro.code] {
				held[ro.code] = true
				ip.step(func(p *golden.Program) { p.CallVoid(vaInvPut, holder, item, 0) })
			}
		case netmsg.MSG_TRY_EQUIP:
			if !held[ro.code] {
				held[ro.code] = true
				ip.step(func(p *golden.Program) { p.CallVoid(vaInvPut, holder, item, 0) })
			}
			ip.step(func(p *golden.Program) { p.Call(vaNPCEquipWep, holder, item) })
		case netmsg.MSG_TRY_DEQUIP:
			ip.step(func(p *golden.Program) { p.Call(vaNPCUnequipWep, holder, item) })
		case netmsg.MSG_TRY_DROP:
			if held[ro.code] {
				held[ro.code] = false
				ip.step(func(p *golden.Program) { p.CallVoid(vaInvRemove, holder, item) })
			}
		}
	}
	res := golden.Check{Program: ip.p, Setup: invSide, Fields: ip.fields, Mask: ip.mask}.Compare(t)
	if golden.IsWorker() {
		return
	}
	t.Logf("recording inventory: %d steps from %d recordings (corpus packets: %v), %d calls and %d reads matched Game.exe",
		ip.marks, len(files), counts, res.Calls, res.Reads)
	goldenObserve(t, "inv.recording-ops", len(ops), res, "recording-inv-ops")
}

// TestGoldenInventoryDurability exercises weapon/armor durability fractional
// wear accumulation (0x4E1560 / 0x4E16D0), metal-armor impact doubling
// (0x4E1500), wand/staff durability exemption, and durability tier thresholds
// (0x57B190) against Game.exe.
func TestGoldenInventoryDurability(t *testing.T) {
	golden.RequireData(t)
	const (
		hpSword   = golden.ArenaBase + 0x13000
		hpWand    = golden.ArenaBase + 0x13020
		hpArmor   = golden.ArenaBase + 0x13040
		udSword   = golden.ArenaBase + 0x13100
		udWand    = golden.ArenaBase + 0x13120
		udArmor   = golden.ArenaBase + 0x13140
		zeroInit  = golden.ArenaBase + 0x13200
		vaDmgDef  = 0x4E0B30
		vaDmgArm  = 0x4E1500
	)
	ip := newInvProgram(
		invFixture{name: "holder", class: object.ClassMonster, capacity: 100},
		invFixture{name: "sword", class: invClassWeapon, subclass: 0x10, typ: 10, weight: 8},
		invFixture{name: "wand", class: invClassWeapon, subclass: 0x1000000, typ: 15, weight: 4},
		invFixture{name: "armor", class: invClassArmor, subclass: 0x10, typ: 11, weight: 6},
	)
	holder, sword, wand, armor := invObjAddr(0), invObjAddr(1), invObjAddr(2), invObjAddr(3)
	ip.p.Fill(zeroInit, 64, 0)
	ip.p.Fill(udSword, 16, 0)
	ip.p.Fill(udWand, 16, 0)
	ip.p.Fill(udArmor, 16, 0)
	ip.p.WriteU32(hpSword, 20|(20<<16), 20, 0, 0, 0)
	ip.p.WriteU32(hpWand, 20|(20<<16), 20, 0, 0, 0)
	ip.p.WriteU32(hpArmor, 15|(15<<16), 15, 0, 0, 0)
	// Wire HealthData (+556), InitData (+692), UpdateData (+748), and Metal material (+24 = 0x10) on armor.
	for _, x := range [][3]uint32{{sword, hpSword, udSword}, {wand, hpWand, udWand}, {armor, hpArmor, udArmor}} {
		ip.p.WriteU32(x[0]+556, x[1])
		ip.p.WriteU32(x[0]+692, zeroInit)
		ip.p.WriteU32(x[0]+748, x[2])
	}
	ip.p.Write(armor+24, []byte{0x10, 0x00}) // Material = 0x10 (metal)
	// Set Damage callback on Game.exe to 0x4E0B30 (sword/wand) and 0x4E1500 (armor).
	// On OpenNox, invSide sets DefaultDamage when nil; for armor we also call vaDamageArmor directly.
	ip.p.Only(golden.Original)
	ip.p.WriteU32(sword+716, vaDmgDef)
	ip.p.WriteU32(wand+716, vaDmgDef)
	ip.p.WriteU32(armor+716, vaDmgDef)
	ip.p.Only(golden.Both)

	// Step 0: put items in holder inventory, check durability tiers (sub_57B190).
	ip.step(func(p *golden.Program) {
		p.CallVoid(vaInvPut, holder, sword, 0)
		p.CallVoid(vaInvPut, holder, wand, 0)
		p.CallVoid(vaInvPut, holder, armor, 0)
		for _, tc := range [][2]uint32{{100, 100}, {80, 100}, {50, 100}, {10, 100}, {0, 100}, {0, 0}} {
			p.Call(vaDurabilityTier, tc[0], tc[1])
		}
	})
	// Step 1: weapon wear fractional accumulation (+0.4 -> 0 dmg, +0.7 -> 1 dmg, +2.5 -> 2 dmg,
	// +0.4 -> 0.99999994 truncates to 0, +0.1 -> 1 dmg -> total 4 durability lost: 20 -> 16).
	ip.step(func(p *golden.Program) {
		for _, w := range []float32{0.4, 0.7, 2.5, 0.4, 0.1} {
			p.CallVoid(vaDamageWeapon, sword, holder, 0, 0, math.Float32bits(w), 0)
		}
	})
	// Step 2: wand/staff subclass exemption (0x7800000) takes zero durability loss.
	ip.step(func(p *golden.Program) {
		p.CallVoid(vaDamageWeapon, wand, holder, 0, 0, math.Float32bits(5.5), 0)
	})
	// Step 3: metal armor takes double impact (dtyp=2) damage via 0x4E1500 (3 -> 6, HP 15->9),
	// then equipDamage wears remaining 9.5 durability down to 0 (FlagDead).
	ip.step(func(p *golden.Program) {
		p.Call(vaDamageArmor, armor, 0, 0, 3, 2)
		p.CallVoid(vaEquipDamage, armor, holder, 0, 0, math.Float32bits(4.5), 0)
		p.CallVoid(vaEquipDamage, armor, holder, 0, 0, math.Float32bits(5.5), 0)
	})
	ip.p.Read(hpSword, 8)
	ip.fields = append(ip.fields, wordsField("sword.DurCur/Prev", "sword.DurMax"))
	ip.p.Read(udSword, 4)
	ip.fields = append(ip.fields, wordsField("sword.WearFrac"))
	ip.p.Read(hpWand, 8)
	ip.fields = append(ip.fields, wordsField("wand.DurCur/Prev", "wand.DurMax"))
	ip.p.Read(hpArmor, 8)
	ip.fields = append(ip.fields, wordsField("armor.DurCur/Prev", "armor.DurMax"))
	ip.p.Read(udArmor, 4)
	ip.fields = append(ip.fields, wordsField("armor.WearFrac"))

	res := golden.Check{Program: ip.p, Setup: invSide, Fields: ip.fields, Mask: ip.mask}.Compare(t)
	if golden.IsWorker() {
		return
	}
	var reads [][]byte
	for _, r := range (golden.Machine{}).Run(t, pFromInv(ip)) {
		if r.Kind == "read" {
			reads = append(reads, r.Data)
		}
	}
	n := len(reads)
	swordCur := binary.LittleEndian.Uint16(reads[n-5][0:2])
	wandCur := binary.LittleEndian.Uint16(reads[n-3][0:2])
	armorCur := binary.LittleEndian.Uint16(reads[n-2][0:2])
	if swordCur != 16 || wandCur != 20 || armorCur != 0 {
		t.Fatalf("unexpected durability results: sword=%d want 16, wand=%d want 20, armor=%d want 0", swordCur, wandCur, armorCur)
	}
	t.Logf("durability: sword=%d/20, wand=%d/20 (exempt), armor=%d/15 (metal 2x + broken), tiers matched Game.exe", swordCur, wandCur, armorCur)
	goldenObserve(t, "inv.durability", 10, res, "weapon-wear", "armor-wear", "durability-tiers", "weapon-exempt")
}

func pFromInv(ip *invProgram) *golden.Program { return ip.p }

// Negative control: alter sword durability on OpenNox side by 1 and confirm mismatch.
func TestGoldenInventoryDurabilityNegative(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	const (
		hpSword  = golden.ArenaBase + 0x13000
		udSword  = golden.ArenaBase + 0x13100
		zeroInit = golden.ArenaBase + 0x13200
		sword    = golden.ArenaBase + 0x1000
	)
	var o server.Object
	o.ObjClass, o.ObjSubClass, o.ObjFlags, o.NetCode = invClassWeapon, 0x10, object.FlagActive, 41
	p.Write(sword, objBytes(&o))
	p.Fill(zeroInit, 64, 0)
	p.Fill(udSword, 16, 0)
	p.WriteU32(hpSword, 20|(20<<16), 20, 0, 0, 0)
	p.WriteU32(sword+556, hpSword)
	p.WriteU32(sword+692, zeroInit)
	p.WriteU32(sword+748, udSword)
	p.Only(golden.Original)
	p.WriteU32(sword+716, 0x4E0B30)
	p.Only(golden.Both)
	p.Mark(0)
	p.CallVoid(vaDamageWeapon, sword, 0, 0, 0, math.Float32bits(3.0), 0)
	p.Only(golden.OpenNox)
	p.WriteU32(hpSword, 16|(16<<16)) // Game.exe has 17, perturb OpenNox to 16
	p.Only(golden.Both)
	p.Read(hpSword, 8)
	res := golden.Check{
		Program: p, Setup: invSide,
		Fields: []golden.Field{wordsField("sword.DurCur/Prev", "sword.DurMax")},
	}.Run(t)
	if golden.IsWorker() {
		return
	}
	if res.Status != "mismatch" || !strings.Contains(res.Detail, "sword.DurCur/Prev") {
		t.Fatalf("expected mismatch on sword.DurCur/Prev, got %s: %s", res.Status, res.Detail)
	}
	t.Logf("durability negative control detected: %s", res.Detail)
}

// TestGoldenInventoryPlayerEquipAndArmor compares real player armor rating
// summation (0x53E300), proportional multi-piece armor durability damage
// (0x4E2180), weapon strength-scaled damage (0x4EF1E0), player weapon/armor
// equip & dequip (0x53A420/0x53A140/0x53E650/0x53E430) with class/strength
// checks, and secondary weapon selection (0x53AB90) against Game.exe.
func TestGoldenInventoryPlayerEquipAndArmor(t *testing.T) {
	golden.RequireData(t)
	const (
		modArm1  = golden.ArenaBase + 0x15000
		modArm2  = golden.ArenaBase + 0x15100
		modArm3  = golden.ArenaBase + 0x15200
		modWep1  = golden.ArenaBase + 0x15300
		modWep2  = golden.ArenaBase + 0x15400
		zeroInit = golden.ArenaBase + 0x15500
		hpArm1   = golden.ArenaBase + 0x15600
		hpArm2   = golden.ArenaBase + 0x15640
		hpArm3   = golden.ArenaBase + 0x15680
		udArm1   = golden.ArenaBase + 0x15700
		udArm2   = golden.ArenaBase + 0x15740
		udArm3   = golden.ArenaBase + 0x15780
	)
	ip := newInvProgram(
		invFixture{name: "player", class: object.ClassPlayer, flags: object.FlagActive, capacity: 200},
		invFixture{name: "helm", class: invClassArmor, subclass: 0x01, flags: object.FlagActive, typ: 301, weight: 8},
		invFixture{name: "plate", class: invClassArmor, subclass: 0x04, flags: object.FlagActive, typ: 302, weight: 20},
		invFixture{name: "shield", class: invClassArmor, subclass: 0x02, flags: object.FlagActive, typ: 303, weight: 12},
		invFixture{name: "sword", class: invClassWeapon, subclass: 0x10, flags: object.FlagActive, typ: 401, weight: 10},
		invFixture{name: "warhammer", class: invClassWeapon, subclass: 0x20, flags: object.FlagActive, typ: 402, weight: 18},
	)
	ip.linkPlayer(0, 500)
	// Player class = Warrior (0) at Info offset 2238 (+0x8be?), Strength = 75 at Info.Field2239 (+2239 = 0x8bf).
	// Wait: Info() starts at Player+2072; Class is +2238 (2072+166), Strength Field2239 is +2239 (2072+167).
	ip.p.Write(invPlayerRec+2238, []byte{0, 75}) // Warrior, Strength=75
	ip.p.Write(invPlayerRec+0x810, []byte{0})    // PlayerInd = 0
	ip.p.WriteU32(invPlayerRec+0x808, invObjAddr(0))
	ip.p.WriteU32(vaArcherBoltType, 9999)

	// Populate armor & weapon Modifier definitions in shared arena.
	writeMod := func(addr, next uint32, typ uint32, reqStr uint16, classes byte, coeffOrArmor float32, dmgMin uint16) {
		ip.p.Fill(addr, 88, 0)
		ip.p.WriteU32(addr+4, typ)
		var b [4]byte
		binary.LittleEndian.PutUint16(b[0:2], reqStr)
		b[2] = classes
		ip.p.Write(addr+60, b[:])
		ip.p.WriteF32(addr+64, coeffOrArmor)
		var dm [2]byte
		binary.LittleEndian.PutUint16(dm[:], dmgMin)
		ip.p.Write(addr+72, dm[:])
		ip.p.WriteU32(addr+80, next)
	}
	writeMod(modArm1, modArm2, 301, 20, 0x07, 0.15, 0)  // helm: 0.15 armor
	writeMod(modArm2, modArm3, 302, 40, 0x01, 0.35, 0)  // plate: 0.35 armor (warrior only)
	writeMod(modArm3, 0, 303, 30, 0x01, 0.20, 0)        // shield: 0.20 armor
	writeMod(modWep1, modWep2, 401, 30, 0x01, 0.35, 18) // sword: req 30, coeff 0.35, min 18
	writeMod(modWep2, 0, 402, 85, 0x01, 0.75, 35)       // warhammer: req 85 (too heavy for str 75!), coeff 0.75, min 35
	ip.p.WriteU32(vaArmModHead, modArm1)
	ip.p.WriteU32(vaWepModHead, modWep1)

	ip.p.Fill(zeroInit, 64, 0)
	setupItem := func(idx int, hpAddr, udAddr uint32, cur uint16) {
		ip.p.WriteU32(invObjAddr(idx)+692, zeroInit)
		if hpAddr != 0 {
			ip.p.WriteU32(hpAddr, uint32(cur)|(uint32(cur)<<16), uint32(cur), 0, 0, 0)
			ip.p.WriteU32(invObjAddr(idx)+556, hpAddr)
			ip.p.Fill(udAddr, 16, 0)
			ip.p.WriteU32(invObjAddr(idx)+748, udAddr)
			ip.p.Only(golden.Original)
			ip.p.WriteU32(invObjAddr(idx)+716, 0x4E0B30) // DefaultDamage
			ip.p.Only(golden.Both)
		}
	}
	setupItem(1, hpArm1, udArm1, 20)
	setupItem(2, hpArm2, udArm2, 30)
	setupItem(3, hpArm3, udArm3, 25)
	setupItem(4, 0, 0, 0)
	setupItem(5, 0, 0, 0)

	pl := invObjAddr(0)
	helm, plate, shield, sword, hammer := invObjAddr(1), invObjAddr(2), invObjAddr(3), invObjAddr(4), invObjAddr(5)
	for _, it := range []uint32{helm, plate, shield, sword, hammer} {
		ip.p.CallVoid(vaInvPut, pl, it, 0)
	}

	// Mark 0: Equip helm, plate, shield (a3=0, a4=0 so no net/audio side effects) and recalculate armor rating.
	ip.p.Mark(0)
	ip.p.Call(vaPlayerEquipArm, pl, helm, 0, 0)
	ip.p.Call(vaPlayerEquipArm, pl, plate, 0, 0)
	ip.p.Call(vaPlayerEquipArm, pl, shield, 0, 0)
	ip.p.Call(vaRecalcArmor, pl)
	ip.p.Read(invPlayerUpdate+0xe4, 4)
	ip.fields = append(ip.fields, wordsField("playerUD.ArmorVal"))
	ip.p.Read(invPlayerRec, 8)
	ip.fields = append(ip.fields, wordsField("player.ArmorEquip", "player.WeaponEquip"))

	// Mark 1: Distribute armor durability damage (dmg=17, 23, 11) across all 3 equipped armor pieces.
	ip.p.Mark(1)
	ip.p.CallVoid(vaDamageItems, pl, 0, 0, 17, 2)
	ip.p.CallVoid(vaDamageItems, pl, 0, 0, 23, 2)
	ip.p.CallVoid(vaDamageItems, pl, 0, 0, 11, 0)
	ip.p.Read(hpArm1, 4)
	ip.fields = append(ip.fields, wordsField("helm.DurCur"))
	ip.p.Read(udArm1, 4)
	ip.fields = append(ip.fields, wordsField("helm.WearFrac"))
	ip.p.Read(hpArm2, 4)
	ip.fields = append(ip.fields, wordsField("plate.DurCur"))
	ip.p.Read(udArm2, 4)
	ip.fields = append(ip.fields, wordsField("plate.WearFrac"))
	ip.p.Read(hpArm3, 4)
	ip.fields = append(ip.fields, wordsField("shield.DurCur"))
	ip.p.Read(udArm3, 4)
	ip.fields = append(ip.fields, wordsField("shield.WearFrac"))

	// Mark 2: Equip sword, set secondary weapon (valid sword), dequip sword, dequip shield.
	ip.p.Mark(2)
	ip.p.Call(vaPlayerEquipWep, pl, sword, 0, 0)
	ip.p.CallVoid(vaSetSecWeapon, pl, sword)
	ip.p.Read(invPlayerUpdate+104, 8) // Field26 (active wep), Field27 (secondary wep)
	ip.fields = append(ip.fields, wordsField("playerUD.ActiveWep", "playerUD.SecondaryWep"))
	ip.p.Call(vaPlayerDequipWep, pl, sword, 0, 0)
	ip.p.Call(vaPlayerDequipArm, pl, shield, 0, 0)
	ip.p.Read(invPlayerUpdate+0xe4, 4)
	ip.fields = append(ip.fields, wordsField("playerUD.ArmorValAfterDequip"))

	// Mark 3: Weapon damage scaling with strength (0x4EF1E0) across fractional coefficients.
	ip.p.Mark(3)
	ip.p.CallF(vaCalcBoltDamage, 75, modWep1)
	ip.p.CallF(vaCalcBoltDamage, 97, modWep2)
	ip.p.CallF(vaCalcBoltDamage, 53, modWep1)

	res := golden.Check{Program: ip.p, Setup: invSide, Fields: ip.fields, Mask: ip.mask}.Compare(t)
	t.Logf("player equip/armor/damage-items/calc-bolt: %d calls and %d reads matched Game.exe", res.Calls, res.Reads)
	goldenObserve(t, "inv.equip", 3, res, "equipped-flag")
	goldenObserve(t, "inv.unequip", 2, res, "unequipped-flag")
}
