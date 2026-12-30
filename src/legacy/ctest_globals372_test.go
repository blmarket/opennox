package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func fire372(p unsafe.Pointer) int     { return int(nox_xxx_firewalkTick_52ED40((*float32)(p))) }
func charge372(p *server.DurSpell) int { return int(sub_52EF30(p)) }
func launch372(p int32) int            { return int(sub_52EFD0(int32(p))) }
