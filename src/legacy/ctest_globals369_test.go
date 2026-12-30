package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

var quake369Cb = server.NewDamage("quake369", func(obj, who, src *server.Object, dmg int, typ object.DamageType) int {
	out := unsafe.Slice((*int32)(obj.UpdateData), 5)
	out[0]++
	out[1] = int32(uintptr(who.CObj()))
	out[2] = int32(uintptr(src.CObj()))
	out[3] = int32(dmg)
	out[4] = int32(typ)
	return 77
})

func meteor369() unsafe.Pointer { return unsafe.Pointer(&dword_5d4594_2487804) }
func quakeAddr369() uint32      { return uint32(uintptr(unsafe.Pointer(quake369Cb))) }
func damage369(target, src int32) int {
	return int(nox_xxx_equakeDamage_52DEC0(target, src))
}
func cast369(name string, owner, caster, source int32, args unsafe.Pointer, level int) int {
	o, c, s, a, l := owner, caster, source, int32(uintptr(args)), int32(level)
	switch name {
	case "fist":
		return int(nox_xxx_castFist_52D3C0(0, o, (*nox_object_t)(intPtr(c)), s, (*server.SpellAcceptArg)(intPtr(a)), l))
	case "meteor":
		return int(nox_xxx_castMeteor_52D9D0(0, o, (*nox_object_t)(intPtr(c)), s, (*server.SpellAcceptArg)(intPtr(a)), l))
	case "shower":
		return int(nox_xxx_castMeteorShower_52D8A0(0, o, (*nox_object_t)(intPtr(c)), s, (*server.SpellAcceptArg)(intPtr(a)), l))
	case "cloud":
		return int(nox_xxx_castToxicCloud_52DB60(0, o, (*nox_object_t)(intPtr(c)), s, (*server.SpellAcceptArg)(intPtr(a))))
	case "arachna":
		return int(nox_xxx_spellArachna_52DC80(0, o, (*nox_object_t)(intPtr(c)), s, (*server.SpellAcceptArg)(intPtr(a))))
	case "heal":
		return int(sub_52DD50(0, o, c, s, args))
	case "quake":
		return int(nox_xxx_castEquake_52DE40(0, o, c, s, a, l))
	case "flame", "blue":
		id := int32(10)
		if name == "blue" {
			id = 11
		}
		return int(nox_xxx_spellCastCleansingFlame_52D5C0(id, (*nox_object_t)(intPtr(o)), (*nox_object_t)(intPtr(c)), (*nox_object_t)(intPtr(s)), args, l))
	}
	panic(name)
}
