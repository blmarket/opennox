//go:build linux && 386

package legacy

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/difftest/golden"
	"github.com/opennox/opennox/v1/server"
)

// Fixtures use the original 32-bit layouts. The driver resolves links
// independently in each process and compares the complete post-call image.
func TestGoldenObjects(t *testing.T) {
	golden.RequireData(t)
	type record struct {
		Object [200]uint32
		Update [560]uint32
		Extra  [128]uint32
		Arg    uint32
	}
	const update = 800
	const extra = update + 2240
	const arg = extra + 512
	var cases []record
	// Enchantments in slots 0..31, idle and attacking monsters, wounded
	// and healthy units, and a wand recharging from empty to full.
	for i := uint32(0); i < 32; i++ {
		var v record
		v.Arg = i
		v.Object[2] = 2
		v.Object[85] = 1 << (i / 2)
		v.Object[135] = i % 4
		v.Update[136] = 1
		v.Update[138] = 0
		v.Update[144] = i
		v.Update[145] = 1
		v.Update[360] = []uint32{0, 4, 32, 64, 0x4000, 0x8000, 0x10000}[i%7]
		v.Update[0] = []uint32{0, 1, 50, 99, 100}[i%5]
		v.Update[1] = 100
		v.Extra[37] = i & 1
		v.Update[27] = 10 << 8
		v.Update[28] = (i % 11) * 10
		v.Update[91] = i % 16
		v.Update[75] = 1
		cases = append(cases, v)
	}
	obj := func(r *record) *server.Object { return (*server.Object)(unsafe.Pointer(r)) }
	raw := func(r *record) *nox_object_t { return (*nox_object_t)(unsafe.Pointer(r)) }
	base := func(r *record) int32 { return int32(uintptr(unsafe.Pointer(r))) }
	ud := map[int]int{748: update}
	hp := map[int]int{556: update}
	for _, tc := range []struct {
		va, size int
		links    map[int]int
		ret      golden.Return
		fn       func(*record) uint32
	}{
		{0x4ff350, 35, nil, golden.EAX, func(r *record) uint32 { return uint32(nox_xxx_testUnitBuffs_4FF350(raw(r), int8(r.Arg))) }},
		{0x5049c0, 16, nil, golden.EAX, func(r *record) uint32 { return uint32(sub_5049C0(obj(r))) }},
		{0x50a020, 27, ud, golden.EAX, func(r *record) uint32 { return uint32(nox_xxx_mobActionGet_50A020(obj(r))) }},
		{0x50a090, 52, ud, golden.EAX, func(r *record) uint32 { return uint32(nox_xxx_monsterIsActionScheduled_50A090(obj(r), int32(r.Arg))) }},
		{0x528190, 49, hp, golden.EAX, func(r *record) uint32 { return uint32(nox_xxx_checkIsKillable_528190(raw(r))) }},
		{0x52e020, 28, nil, golden.EAX, func(r *record) uint32 { return nox_xxx_isObjectMovable_52E020(obj(r)) }},
		{0x534020, 14, nil, golden.EAX, func(r *record) uint32 { return uint32(sub_534020(obj(r))) }},
		{0x534280, 58, map[int]int{748: update, update + 484: extra}, golden.EAX, func(r *record) uint32 { return uint32(nox_xxx_monsterCanShoot_534280(obj(r))) }},
		{0x5342c0, 49, ud, golden.EAX, func(r *record) uint32 { return uint32(nox_xxx_monsterHasShield_5342C0(obj(r))) }},
		{0x534300, 23, ud, golden.EAX, func(r *record) uint32 { return uint32(nox_xxx_monsterCanCast_534300(raw(r))) }},
		{0x534340, 72, ud, golden.EAX, func(r *record) uint32 { return uint32(sub_534340(obj(r))) }},
		{0x534710, 52, ud, golden.EAX, func(r *record) uint32 { return uint32(sub_534710(base(r))) }},
		{0x534750, 33, ud, golden.EAX, func(r *record) uint32 { return uint32(sub_534750(obj(r))) }},
		{0x534780, 31, ud, golden.EAX, func(r *record) uint32 { return uint32(sub_534780(obj(r))) }},
		{0x5347a0, 23, ud, golden.EAX, func(r *record) uint32 { return uint32(sub_5347A0(raw(r))) }},
		{0x5347c0, 37, hp, golden.EAX, func(r *record) uint32 { return uint32(sub_5347C0(obj(r))) }},
		{0x5347f0, 18, nil, golden.EAX, func(r *record) uint32 { return uint32(nox_xxx_isNotPoisoned_5347F0(obj(r))) }},
		{0x537580, 14, nil, golden.EAX, func(r *record) uint32 { return uint32(sub_537580(obj(r))) }},
		{0x537750, 16, nil, golden.EAX, func(r *record) uint32 { return uint32(sub_537750(obj(r))) }},
		{0x53b300, 26, nil, golden.LowByte, func(r *record) uint32 { return uint32(uint8(sub_53B300(obj(r)))) }},
		{0x53c520, 92, map[int]int{736: update}, golden.EAX, func(r *record) uint32 { return uint32(nox_xxx_rechargeItem_53C520(obj(r), int32(r.Arg))) }},
		{0x5408a0, 45, ud, golden.EAX, func(r *record) uint32 { return uint32(sub_5408A0(obj(r))) }},
		{0x545790, 43, ud, golden.Offset, func(r *record) uint32 { return uint32(sub_545790(obj(r))) - uint32(base(r)) }},
		{0x5457c0, 32, ud, golden.Offset, func(r *record) uint32 { return uint32(sub_5457C0(obj(r)) - base(r)) }},
		{0x54ca60, 33, ud, golden.Offset, func(r *record) uint32 {
			return uint32(uintptr(unsafe.Pointer(nox_xxx_createTrigger_54CA60(obj(r))))) - uint32(base(r))
		}},
		{0x54ca90, 33, ud, golden.Offset, func(r *record) uint32 {
			return uint32(uintptr(unsafe.Pointer(nox_xxx_createMonsterGen_54CA90(obj(r))))) - uint32(base(r))
		}},
		{0x54cac0, 27, map[int]int{692: update}, golden.Offset, func(r *record) uint32 {
			return uint32(uintptr(unsafe.Pointer(nox_xxx_createRewardMarker_54CAC0(obj(r))))) - uint32(base(r))
		}},
	} {
		t.Run(fmt.Sprintf("%X", tc.va), func(t *testing.T) {
			golden.Compare(t, golden.Routine{VA: tc.va, Size: tc.size, Args: []golden.Arg{golden.Ptr(0), golden.Word(arg)}, Links: tc.links, Return: tc.ret}, cases, tc.fn)
		})
	}
}

func TestGoldenPlayerStats(t *testing.T) {
	golden.RequireData(t)
	type record struct {
		Object [200]uint32
		Update [768]uint32
		Player [1210]uint32
		Arg    uint32
	}
	const player = 800 + 3072
	var cases []record
	// A player earns gold and gains or loses a point during a match.
	for i := uint32(0); i < 20; i++ {
		var r record
		r.Object[2] = 4
		r.Player[1198] = 1
		r.Player[541] = i * 100
		r.Player[534] = i
		r.Arg = 1
		for j := 1163; j <= 1169; j++ {
			r.Player[j] = i
		}
		cases = append(cases, r)
	}
	for _, tc := range []struct {
		va, size int
		ret      golden.Return
		fn       func(int32, int32) int32
	}{
		{0x4d60e0, 68, golden.Offset, func(p, x int32) int32 { return int32(uintptr(unsafe.Pointer(sub_4D60E0(p)))) }},
		{0x4d6130, 58, golden.Offset, func(p, x int32) int32 { return sub_4D6130(p) }},
		{0x4d6170, 58, golden.Offset, func(p, x int32) int32 { return sub_4D6170(p) }},
		{0x4d61b0, 58, golden.Void, func(p, x int32) int32 { sub_4D61B0(p); return 0 }},
		{0x4d61f0, 77, golden.Offset, func(p, x int32) int32 { return sub_4D61F0(p) }},
		{0x4d8e90, 35, golden.Offset, nox_xxx_changeScore_4D8E90},
		{0x4d8ec0, 35, golden.Offset, nox_xxx_playerSubLessons_4D8EC0},
		{0x4f9fd0, 70, golden.EAX, func(p, x int32) int32 { return nox_xxx_unitGetStrength_4F9FD0(p) }},
		{0x4fa6b0, 23, golden.EAX, func(p, x int32) int32 { return nox_xxx_playerGetGold_4FA6B0((*server.Object)(intPtr(p))) }},
		{0x4fa6d0, 36, golden.EAX, func(p, x int32) int32 { return nox_object_getGold_4FA6D0((*nox_object_t)(intPtr(p))) }},
	} {
		t.Run(fmt.Sprintf("%X", tc.va), func(t *testing.T) {
			golden.Compare(t, golden.Routine{VA: tc.va, Size: tc.size, Args: []golden.Arg{golden.Ptr(0), golden.Word(player + 4840)}, Links: map[int]int{748: 800, 800 + 276: player}, Return: tc.ret}, cases, func(r *record) uint32 {
				base := int32(uintptr(unsafe.Pointer(r)))
				ret := tc.fn(base, int32(r.Arg))
				if tc.ret == golden.Offset {
					ret -= base
				}
				return uint32(ret)
			})
		})
	}
}
