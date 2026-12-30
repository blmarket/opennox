package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// TestProtectCRCResetGrid covers:
//   - sub_56F780 (GAME5_2.c)
//   - nox_xxx_playerResetProtectionCRC_56F7D0 (GAME5_2.c)
//   - sub_56F820 (GAME5_2.c)
//   - nox_xxx_protectPlayerHPMana_56F870 (GAME5_2.c)
//   - sub_56F8C0 (GAME5_2.c)
//   - sub_56F920 (GAME5_2.c)
//   - nox_xxx_protectMana_56F9E0 (GAME5_2.c)
//   - sub_56FA40 (GAME5_2.c)
//   - sub_56FF80 (GAME5_2.c)
//   - sub_57B0A0 (GAME5_2.c)
//   - sub_57F1D0 (GAME5_2.c)
//   - sub_57F2A0 (GAME5_2.c)
func TestProtectCRCResetGrid(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(100)
	newServerObjs(t, s, 16)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)

	cmemmap(0x587000, 55744, 4).restored(t)
	cmemmap(0x5D4594, 527668, 16).restored(t)
	*memmap.PtrPtr(0x587000, 55744) = memmap.PtrOff(0x5D4594, 527672)

	defer func() {
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	}()

	var res []any

	// -------------------------------------------------------------------------
	// 1-8. Protection CRC update functions (GAME5_2.c)
	//   - sub_56F780
	//   - nox_xxx_playerResetProtectionCRC_56F7D0
	//   - sub_56F820
	//   - nox_xxx_protectPlayerHPMana_56F870
	//   - sub_56F8C0
	//   - sub_56F920
	//   - nox_xxx_protectMana_56F9E0
	//   - sub_56FA40
	// -------------------------------------------------------------------------
	{
		head := cvar(ctestvar_dword_5d4594_2516344()).restored(t)
		key := cvar(ctestvar_dword_5d4594_2516348()).restored(t)
		sum := cvar(ctestvar_dword_5d4594_2516328()).restored(t)
		g2516364 := cmemAt(memmap.PtrOff(0x5D4594, 2516364), 4).restored(t)
		g311204 := cmemAt(memmap.PtrOff(0x587000, 311204), 2).restored(t)
		g311204.set16(0, 0)
		clear(cmemAt(memmap.PtrOff(0x5D4594, 2516388), 40).restored(t))

		node := newCmem(t, 16)
		const validID = int32(657757280)

		setupNode := func(initVal uint32) {
			k := uint32(0x12345678)
			key.set32(0, k)
			sum.set32(0, ^k)
			node.set32(0, uint32(validID)^k)
			node.set32(4, initVal^k)
			node.set32(8, 0)
			node.set32(12, 0)
			head.setPtr(0, node)
		}

		// 1. sub_56F780
		res = append(res, "s56F780_lt", ctest_sub_56F780(100, 42))
		head.set32(0, 0)
		res = append(res, "s56F780_miss", ctest_sub_56F780(validID, 42))
		setupNode(10)
		res = append(res, "s56F780_hit", ctest_sub_56F780(validID, 42), node.u32(4)^key.u32(0), sum.u32(0))

		// 2. nox_xxx_playerResetProtectionCRC_56F7D0
		res = append(res, "s56F7D0_lt", ctest_nox_xxx_playerResetProtectionCRC_56F7D0(100, 99))
		head.set32(0, 0)
		res = append(res, "s56F7D0_miss", ctest_nox_xxx_playerResetProtectionCRC_56F7D0(validID, 99))
		setupNode(10)
		res = append(res, "s56F7D0_hit", ctest_nox_xxx_playerResetProtectionCRC_56F7D0(validID, 99), node.u32(4)^key.u32(0), sum.u32(0))

		// 3. sub_56F820
		res = append(res, "s56F820_lt", ctest_sub_56F820(100, 7))
		head.set32(0, 0)
		res = append(res, "s56F820_miss", ctest_sub_56F820(validID, 7))
		setupNode(10)
		res = append(res, "s56F820_hit", ctest_sub_56F820(validID, 7), node.u32(4)^key.u32(0), sum.u32(0))

		// 4. nox_xxx_protectPlayerHPMana_56F870
		res = append(res, "s56F870_lt", ctest_nox_xxx_protectPlayerHPMana_56F870(100, 500))
		head.set32(0, 0)
		res = append(res, "s56F870_miss", ctest_nox_xxx_protectPlayerHPMana_56F870(validID, 500))
		setupNode(10)
		res = append(res, "s56F870_hit", ctest_nox_xxx_protectPlayerHPMana_56F870(validID, 500), node.u32(4)^key.u32(0), sum.u32(0))

		// 5. sub_56F8C0
		res = append(res, "s56F8C0_lt", ctest_sub_56F8C0(100, 123.75))
		head.set32(0, 0)
		res = append(res, "s56F8C0_miss", ctest_sub_56F8C0(validID, 123.75))
		setupNode(10)
		res = append(res, "s56F8C0_hit", ctest_sub_56F8C0(validID, 123.75), node.u32(4)^key.u32(0), sum.u32(0))

		// 6. sub_56F920
		res = append(res, "s56F920_lt", ctest_sub_56F920(100, 15))
		head.set32(0, 0)
		res = append(res, "s56F920_miss", ctest_sub_56F920(validID, 15))
		setupNode(10)
		res = append(res, "s56F920_hit", ctest_sub_56F920(validID, 15), node.u32(4)^key.u32(0), sum.u32(0))

		// 7. nox_xxx_protectMana_56F9E0
		res = append(res, "s56F9E0_lt", ctest_nox_xxx_protectMana_56F9E0(100, -3))
		head.set32(0, 0)
		res = append(res, "s56F9E0_miss", ctest_nox_xxx_protectMana_56F9E0(validID, -3))
		setupNode(10)
		res = append(res, "s56F9E0_hit", ctest_nox_xxx_protectMana_56F9E0(validID, -3), node.u32(4)^key.u32(0), sum.u32(0))

		// 8. sub_56FA40
		res = append(res, "s56FA40_lt", ctest_sub_56FA40(100, 25.5))
		head.set32(0, 0)
		res = append(res, "s56FA40_miss", ctest_sub_56FA40(validID, 25.5))
		setupNode(10)
		res = append(res, "s56FA40_hit", ctest_sub_56FA40(validID, 25.5), node.u32(4)^key.u32(0), sum.u32(0), g2516364.u32(0))
	}

	// -------------------------------------------------------------------------
	// 9. sub_56FF80
	// -------------------------------------------------------------------------
	{
		g2516376 := cmemAt(memmap.PtrOff(0x5D4594, 2516376), 4).restored(t)
		g2516380 := cvar(ctestvar_dword_5d4594_2516380()).restored(t)
		g2516372 := cvar(ctestvar_dword_5d4594_2516372()).restored(t)
		clear(cmemAt(memmap.PtrOff(0x5D4594, 2516388), 40).restored(t))

		// Subcase A: a1=10, a2=20 -> dword_5d4594_2516372 = 11 > 0 -> (uint32)v2 < 11 true.
		v1 := ctest_sub_56FF80(10, 20)
		res = append(res, "s56FF80_lt", v1, g2516376.u32(0), g2516380.u32(0), g2516372.u32(0))

		// Subcase B: a1=10, a2=9 -> dword_5d4594_2516372 = 0 -> (uint32)v2 < 0 false.
		v2 := ctest_sub_56FF80(10, 9)
		res = append(res, "s56FF80_ge", v2, g2516376.u32(0), g2516380.u32(0), g2516372.u32(0))
	}

	// -------------------------------------------------------------------------
	// 10. sub_57B0A0
	// -------------------------------------------------------------------------
	{
		g2523804 := cvar(ctestvar_dword_5d4594_2523804()).restored(t)
		g2523780 := cvar(ctestvar_dword_5d4594_2523780()).restored(t)
		g2523776 := cvar(ctestvar_dword_5d4594_2523776()).restored(t)
		g2523772 := cmemAt(memmap.PtrOff(0x5D4594, 2523772), 4).restored(t)
		g1047520 := cvar(ctestvar_dword_5d4594_1047520()).restored(t)

		var stateCalls []int
		var sub413Calls []int
		oldSetState := Nox_xxx_playerSetState_4FA020
		oldSub413 := Sub_413A00
		Nox_xxx_playerSetState_4FA020 = func(a1 *server.Object, a2 server.PlayerState) bool {
			stateCalls = append(stateCalls, int(a2))
			return true
		}
		Sub_413A00 = func(a1 int) {
			sub413Calls = append(sub413Calls, a1)
		}
		defer func() {
			Nox_xxx_playerSetState_4FA020 = oldSetState
			Sub_413A00 = oldSub413
		}()

		u1 := newObject(t)
		u2 := newObject(t)

		// Subcase A: 2523804 == 0 -> early return.
		g2523804.set32(0, 0)
		ctest_sub_57B0A0()
		res = append(res, "s57B0A0_off", len(stateCalls), len(sub413Calls))

		// Subcase B: 2523804 == 1, 2523780 == 0, 2523776 == 0, sub_45D9B0() != 0.
		g2523804.set32(0, 1)
		g2523780.set32(0, 0)
		g2523776.set32(0, 0)
		g1047520.set32(0, 1)
		ctest_sub_57B0A0()
		res = append(res, "s57B0A0_nulls", g2523804.u32(0), len(stateCalls), len(sub413Calls))

		// Subcase C: 2523804 == 1, 2523780 == u1, 2523772 == 0, 2523776 == u2, sub_45D9B0() == 0.
		g2523804.set32(0, 1)
		g2523780.setPtr(0, u1)
		g2523772.set32(0, 0)
		g2523776.setPtr(0, u2)
		u2.set32(16, 0)
		g1047520.set32(0, 0)
		ctest_sub_57B0A0()
		res = append(res, "s57B0A0_full_0", g2523804.u32(0), g2523780.u32(0), g2523776.u32(0), u2.u32(16)&0x20 != 0, stateCalls, sub413Calls)

		// Subcase D: 2523804 == 1, 2523780 == u1, 2523772 == 1.
		g2523804.set32(0, 1)
		g2523780.setPtr(0, u1)
		g2523772.set32(0, 1)
		g1047520.set32(0, 1)
		ctest_sub_57B0A0()
		res = append(res, "s57B0A0_772_1", len(stateCalls))

		// Subcase E: 2523804 == 1, 2523780 == u1, 2523772 == 2.
		g2523804.set32(0, 1)
		g2523780.setPtr(0, u1)
		g2523772.set32(0, 2)
		g1047520.set32(0, 1)
		ctest_sub_57B0A0()
		res = append(res, "s57B0A0_772_2", len(stateCalls))
	}

	// -------------------------------------------------------------------------
	// 11. sub_57F1D0 & 12. sub_57F2A0
	// -------------------------------------------------------------------------
	{
		pt := newCmem(t, 8)
		for _, tc := range [][2]float32{
			{15.0, 15.0},
			{15.0, 5.0},
			{5.0, 15.0},
			{5.0, 5.0},
		} {
			pt.setf32(0, tc[0])
			pt.setf32(4, tc[1])
			res = append(res, "s57F1D0", ctest_sub_57F1D0((*float2)(pt.ptr(0))))
		}

		for _, tc := range [][2]float32{
			{5.0, 10.0},
			{15.0, 15.0},
			{10.0, 5.0},
			{20.0, 10.0},
		} {
			pt.setf32(0, tc[0])
			pt.setf32(4, tc[1])
			res = append(res, "s57F2A0", ctest_sub_57F2A0((*float2)(pt.ptr(0)), 0, 0))
		}
	}

	require.Equal(t, "bf0d333892cc03c5f0ba29051cc40bed0f553c69", hashResults(res...))
}
