package legacy

import (
	"fmt"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/binfile"
)

func init() {
	client.RegisterThingParse("LIGHTDIRECTION", wrapClientThingFuncC(cptr_nox_parse_thing_light_dir))
	client.RegisterThingParse("LIGHTPENUMBRA", wrapClientThingFuncC(cptr_nox_parse_thing_light_penumbra))
	client.RegisterThingParse("CLIENTUPDATE", wrapClientThingFuncC(cptr_nox_parse_thing_client_update))
	client.RegisterThingParse("PRETTYIMAGE", wrapClientThingFuncC(cptr_nox_parse_thing_pretty_image))
	client.ThingDrawDefault = cptr_nox_thing_debug_draw
}

func nox_xxx_getTTByNameSpriteMB_44CFC0(cstr *int8) int {
	id := GoString(cstr)
	return GetClient().Cli().Things.IndByID(id)
}

func thingTypeIndByIDC(cstr *int8) uint32 {
	return uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(cstr))
}

func sub_44D330(cstr *int8) *nox_thing {
	id := GoString(cstr)
	return (*nox_thing)(GetClient().Cli().Things.TypeByID(id).C())
}

func nox_get_thing_name(i int) *int8 {
	t := GetClient().Cli().Things.TypeByInd(i)
	if t == nil {
		return nil
	}
	return (*int8)(unsafe.Pointer(t.Name))
}

func nox_get_thing(i int) *nox_thing {
	t := GetClient().Cli().Things.TypeByInd(i)
	if t == nil {
		return nil
	}
	return (*nox_thing)(t.C())
}

func nox_get_thing_pretty_name(i int) *wchar2_t {
	t := GetClient().Cli().Things.TypeByInd(i)
	if t == nil {
		return nil
	}
	return (*wchar2_t)(unsafe.Pointer(t.PrettyName))
}

func nox_get_thing_desc(i int) *wchar2_t {
	t := GetClient().Cli().Things.TypeByInd(i)
	if t == nil {
		return nil
	}
	return (*wchar2_t)(unsafe.Pointer(t.Desc))
}

func nox_get_thing_pretty_image(i int) int {
	t := GetClient().Cli().Things.TypeByInd(i)
	if t == nil {
		return 0
	}
	return int(t.PrettyImage)
}

func nox_drawable_link_thing(a1c *nox_drawable, i int) int {
	return GetClient().Cli().DrawableLinkThing(asDrawable(a1c), i)
}

func wrapClientThingFuncC(fnc unsafe.Pointer) client.ThingFieldFunc {
	return func(typ *client.ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		StrNCopyBytes(buf, str)
		if !go_nox_drawable_call_parse_func((*[0]byte)(fnc), (*nox_thing)(typ.C()), (*nox_memfile)(f.C()), unsafe.Pointer(&buf[0])) {
			return fmt.Errorf("failed to parse %q", str)
		}
		return nil
	}
}
