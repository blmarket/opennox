package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

func g349Xfer(a1 uint16, a2 *nox_object_t, a3 int32) int32 {
	return int32(nox_xxx_xfer_4F3E30(uint16(a1), a2, int32(a3)))
}

func g349ServMapLoadPlaceObj(a1 *nox_object_t, a2 *server.Object, a3 *xfer.Int2) int32 {
	return int32(nox_xxx_servMapLoadPlaceObj_4F3F50(a1, a2, a3))
}

func g349ReadObjectOldVer(a1 *server.Object, a2, a3 int32) int32 {
	return int32(nox_xxx_readObjectOldVer_4F4170(a1, int32(a2), int32(a3)))
}

func g349MapReadWriteObjData(a1 *nox_object_t, a2 int32) int32 {
	return int32(nox_xxx_mapReadWriteObjData_4F4530(a1, int32(a2)))
}
