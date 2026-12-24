package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_3835312;
*/
import "C"
import (
	"unsafe"
)

func nox_server_getFirstMapGroup_57C080() unsafe.Pointer {
	return GetServer().S().MapGroups.GetFirstMapGroup().C()
}

func nox_server_scriptGetGroup_57C0A0(a1 int) unsafe.Pointer {
	return GetServer().S().MapGroups.GroupByInd(a1).C()
}

func sub_504600(name *C.char, ind uint32, typ uint8) {
	GetServer().S().MapGroups.Sub504600(GoString(name), ind, typ)
}

func sub_57C130(d *uint32, ind uint32) int32 {
	var arg []uint32
	if d != nil {
		arg = unsafe.Slice(d, 2)
	}
	return GetServer().S().MapGroups.Sub57C130(arg, ind)
}

func sub_5046A0(d *uint32, ind uint32) int {
	var arg []uint32
	if d != nil {
		arg = unsafe.Slice(d, 2)
	}
	return GetServer().S().MapGroups.Sub5046A0(arg, ind)
}

func sub_4CFFE0(sid int) *nox_object_t {
	return asObjectC(GetServer().S().Objs.PendingByScriptID(sid))
}

func sub_579C60(id uint32) *nox_waypoint_t {
	return asWaypointC(GetServer().S().WPs.PendingByIndTmp(id))
}

func nox_server_mapLoadAddGroup_57C0C0(name *C.char, ind uint32, typ byte) int32 {
	return GetServer().S().MapGroups.MapLoadAddGroup57C0C0(GoString(name), ind, typ)
}

func sub_504720(a1, a2 uint32) int32 {
	return GetServer().Sub504720(a1, a2)
}

func Get_dword_5d4594_3835312() int {
	return int(dword_5d4594_3835312)
}
