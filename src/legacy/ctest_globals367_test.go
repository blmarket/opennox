package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/ccall"
	"github.com/opennox/opennox/v1/server"
)

var (
	push367Cb = ccall.Register("push367", func(a *ccall.Args) ccall.Ret {
		out := unsafe.Slice((*uint32)(a.Ptr(2)), 2)
		out[0] = a.Uint32(0)
		out[1] = a.Uint32(1)
		return ccall.RetVoid()
	})
	drop367Cb = ccall.Register("drop367", func(a *ccall.Args) ccall.Ret {
		item := unsafe.Slice((*uint32)(a.Ptr(1)), 5)
		item[4] &^= 0x100
		return ccall.RetInt32(1)
	})
)

func glyph367() unsafe.Pointer { return unsafe.Pointer(&dword_5d4594_2487712) }
func dropAddr367() uint32      { return uint32(uintptr(drop367Cb)) }
func pushAddr367() uint32      { return uint32(uintptr(push367Cb)) }
func push367(obj int32, args *radialPush) {
	nox_xxx_unitPushAroundFn_52E0E0(obj, args)
}
func cast367(name string, src int32, args unsafe.Pointer, level int) int {
	a, b, n := src, (*int32)(args), int32(level)
	switch name {
	case "heal":
		return int(nox_xxx_castSpellWinkORrestoreHealth_52BF20(0, a, a, a, b))
	case "mana":
		return int(sub_52BF50(0, a, a, a, b))
	case "pull":
		return int(nox_xxx_castPull_52BFA0(0, a, (*nox_object_t)(intPtr(a)), (*server.Object)(intPtr(a)), 0, n))
	case "push":
		return int(nox_xxx_castPush_52C000(0, a, (*nox_object_t)(intPtr(a)), (*server.Object)(intPtr(a)), 0, n))
	case "fumble":
		return int(nox_xxx_castFumble_52C060(0, a, a, (*server.Object)(intPtr(a)), b))
	case "confuse":
		return int(nox_xxx_castConfuse_52C1E0(0, a, (*nox_object_t)(intPtr(a)), a, b, int8(n)))
	case "stun":
		return int(nox_xxx_castStun_52C2C0(0, a, (*nox_object_t)(intPtr(a)), a, b, int8(n)))
	case "burn":
		return int(nox_xxx_castBurn_52C3E0(0, a, a, a, (*server.SpellAcceptArg)(args)))
	case "shock":
		return int(nox_xxx_useShock_52C5A0(0, a, a, (*server.Object)(intPtr(a)), b, n))
	case "poison":
		return int(nox_xxx_castPoison_52C720(0, a, (*nox_object_t)(intPtr(a)), a, b, n))
	case "cure":
		return int(nox_xxx_castCurePoison_52CDB0(0, a, a, a, b, n))
	case "hand":
		return int(nox_xxx_castTelekinesis_52D330(0, a, a, a, b, int8(n)))
	}
	panic(name)
}
