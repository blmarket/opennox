package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func nox_xxx_mapGenMakeInfo_4D5DB0(p unsafe.Pointer) {
	MapGen().FillMapInfo((*server.MapInfo)(p))
}
