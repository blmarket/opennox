package legacy

import (
	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_inventoryServPlace_4F36F0 func(obj, it *server.Object, a3, a4 int) bool
)

func Nox_xxx_getObjectByScrName_4DA4F0(name string) *server.Object {
	cstr := CString(name)
	defer StrFree(cstr)
	return asObjectS(nox_xxx_getObjectByScrName_4DA4F0(cstr))
}
func Nox_server_scriptMoveTo_5123C0(a1 *server.Object, a2 *server.Waypoint) {
	nox_server_scriptMoveTo_5123C0(int32(uintptr(a1.CObj())), int32(uintptr(a2.C())))
}
func Nox_xxx_playerCanCarryItem_513B00(a1 *server.Object, a2 *server.Object) {
	nox_xxx_playerCanCarryItem_513B00(asObjectC(a1), asObjectC(a2))
}

func nox_xxx_inventoryServPlace_4F36F0(a1 *nox_object_t, a2 *nox_object_t, a3 int, a4 int) int {
	if Nox_xxx_inventoryServPlace_4F36F0(asObjectS(a1), asObjectS(a2), a3, a4) {
		return 1
	}
	return 0
}

func Sub_516D00(a1 *server.Object) {
	sub_516D00(asObjectC(a1))
}
func Nox_xxx_netSendChat_528AC0(a1 *server.Object, a2 string, a3 uint16) {
	nox_xxx_netSendChat_528AC0(asObjectC(a1), internWStr(a2), uint16(a3))
}
