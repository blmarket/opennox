package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/ccall"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

var (
	g338DeathCalls int32
	g338DeathCb    = ccall.Register("g338_death_cb", func(a *ccall.Args) ccall.Ret {
		g338DeathCalls++
		return ccall.RetVoid()
	})
)

func g338Sub542BF0(a1, a2, a3 int32) unsafe.Pointer {
	return unsafe.Pointer(sub_542BF0(a1, a2, a3))
}
func g338Sub5435C0(a1 unsafe.Pointer, a2, a3, a4 int32) string {
	return GoString(sub_5435C0(int32(uintptr(a1)), a2, a3, a4))
}
func g338Sub543620(a1 unsafe.Pointer, a2 int32) string {
	return GoString(sub_543620(int32(uintptr(a1)), a2))
}
func g338Sub543680(a1 unsafe.Pointer) int32 {
	return sub_543680((*float32)(a1))
}
func g338Sub5437E0(a1 *mapgen.Int2, a2 *mapgen.TilePlacement, a3 int32) int32 {
	return sub_5437E0(a1, a2, a3)
}
func g338MobActionFlee(a1 unsafe.Pointer) int8 {
	return nox_xxx_mobActionFlee_544760(int32(uintptr(a1)))
}
func g338MobActionDead1(a1 unsafe.Pointer) int8 {
	return nox_xxx_mobActionDead1_544D80((*uint32)(a1))
}
func g338CreateReleasedSoul(a1 *server.Object) {
	nox_xxx_createReleasedSoul_544E60(a1)
}

func g338DeathCbPtr() uint32   { return uint32(uintptr(g338DeathCb)) }
func g338ResetDeath()          { g338DeathCalls = 0 }
func g338GetDeathCalls() int32 { return g338DeathCalls }
func g338Set3835356(v uint32)  { dword_5d4594_3835356 = v }
func g338Get3835356() uint32   { return dword_5d4594_3835356 }
