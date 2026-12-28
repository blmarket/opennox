package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// server__script__file.c
func ctest_nox_script_readWriteYyy_542380(f1, f2 unsafe.Pointer, a3 int32) int32 {
	return nox_script_readWriteYyy_542380((*FILE)(f1), (*FILE)(f2), a3)
}
func ctest_nox_script_readWriteWww_5417C0(a1, a2, a3 unsafe.Pointer) uint32 {
	return nox_script_readWriteWww_5417C0((*FILE)(a1), (*FILE)(a2), (*FILE)(a3))
}
func ctest_sub_543110(path *int8, a2 unsafe.Pointer) int32 {
	return sub_543110(path, (*int32)(a2))
}

// server__system__trade.c
func ctest_sub_50FD60(a1 unsafe.Pointer, a2 int32) int32 {
	return sub_50FD60((*nox_trade_item_t)(a1), a2)
}
func ctest_nox_xxx_servShopStart_50EF10_trade(a1, a2 int32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_servShopStart_50EF10_trade(a1, a2))
}
func ctest_nox_xxx_tradeP2PAddOffer2_50F820_trade(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer) int32 {
	return nox_xxx_tradeP2PAddOffer2_50F820_trade((*nox_trade_session_t)(a1), a2, a3)
}
func ctest_sub_5100C0_trade(a1 int32, a2 unsafe.Pointer, a3 int32) {
	sub_5100C0_trade(a1, (*nox_trade_session_t)(a2), a3)
}
func ctest_sub_510640_trade(a1 int32, a2 unsafe.Pointer, a3 int32, a4 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_510640_trade(a1, (*nox_trade_session_t)(a2), a3, (*float32)(a4)))
}
func ctest_sub_5109C0_trade(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_5109C0_trade((*int32)(a1), a2, (*uint32)(a3)))
}
func ctest_sub_510BE0_trade(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_510BE0_trade((*int32)(a1), a2, (*uint32)(a3)))
}

// client__gui__guirank.c
func ctest_nox_xxx_guiDrawRank_46E870() int32 {
	return nox_xxx_guiDrawRank_46E870()
}
func ctest_sub_46F080(a1, a2 int32) int32 {
	return sub_46F080(a1, a2)
}
func ctest_sub_46FB50(a1 int32, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_46FB50(a1, (*uint8)(a2)))
}
func ctest_sub_46FC50() int8 {
	return sub_46FC50()
}
func ctest_sub_46FD80() int32 {
	return sub_46FD80()
}

// Helpers
func ctest285Malloc(n int) unsafe.Pointer    { return alloc.AllocPinned(1, uintptr(n)) }
func ctest285Free(p unsafe.Pointer)          { alloc.FreePinned(p) }
func ctest285FopenWB(p *int8) unsafe.Pointer { return unsafe.Pointer(nox_fs_open_rw(p)) }
func ctest285FopenRB(p *int8) unsafe.Pointer { return unsafe.Pointer(nox_fs_open(p)) }
func ctest285Fclose(f unsafe.Pointer) {
	if f != nil {
		nox_fs_close((*FILE)(f))
	}
}
func ctest285SetScriptOffs(a, b, c uint32) {
	dword_5d4594_2489420 = a
	dword_5d4594_2489424 = b
	dword_5d4594_2489428 = c
}
func ctest285GetScriptOffs() (uint32, uint32, uint32) {
	return dword_5d4594_2489420, dword_5d4594_2489424, dword_5d4594_2489428
}
func ctest285GetRankState() (uint32, uint32, uint32, uint32, uint32, uint32, uint32) {
	return uint32(uintptr(unsafe.Pointer(dword_5d4594_1090048))),
		dword_5d4594_1090040,
		dword_5d4594_1090044,
		dword_587000_145664,
		dword_587000_145668,
		dword_5d4594_1090120,
		dword_587000_145672
}
func ctest285SetRankGlobals(m120, f664, f668, nc, p2576 uint32) {
	dword_5d4594_1090120 = m120
	dword_587000_145664 = f664
	dword_587000_145668 = f668
	nox_player_netCode_85319C = nc
	dword_8531A0_2576 = p2576
}
func ctest285SetTradeGlobals(g48, g52, g60 uint32) {
	dword_5d4594_2386548 = g48
	dword_5d4594_2386552 = g52
	dword_5d4594_2386560 = g60
}
