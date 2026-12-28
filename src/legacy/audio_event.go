package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func nox_xxx_getSevenDwords3_501940(i int32) int32 {
	return GetServer().S().Audio.Field12(sound.ID(i))
}

func nox_xxx_aud_501960(a1 int32, a2p *nox_object_t, a3 int, a4 int32) {
	GetServer().S().Audio.EventObj(sound.ID(a1), asObjectS(a2p), a3, uint32(a4))
}

func nox_xxx_audCreate_501A30(a1 int32, cpos *float2, a3 int, a4 int32) {
	GetServer().S().Audio.EventPos(sound.ID(a1), *(*types.Pointf)(unsafe.Pointer(cpos)), a3, uint32(a4))
}

func nox_xxx_netUpdateRemotePlr_501CA0_B(a1p *nox_object_t, v2 unsafe.Pointer, v18 int8) {
	GetServer().NetUpdateRemotePlrAudioEvents(asObjectS(a1p), v2, v18)
}

func nox_xxx_utilFindSound_40AF50(name *int8) int {
	return int(sound.ByName(GoString(name)))
}

func nox_xxx_getSndName_40AF80(id int) *int8 {
	return internCStr(sound.ID(id).String())
}

func Sub_501C00(p types.Pointf, obj *server.Object) int {
	cp, free := alloc.New(types.Pointf{})
	defer free()
	*cp = p
	return int(sub_501C00((*float32)(unsafe.Pointer(cp)), asObjectC(obj)))
}
