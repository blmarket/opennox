package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func healStart373(p unsafe.Pointer) int { return int(sub_52F220((*int32)(p))) }
func heal373(p int32) int               { return int(sub_52F2E0(intPtr(p))) }
func channel373(p int32) int            { return int(sub_52F460(intPtr(p))) }
func shield373(p *server.DurSpell) int  { return int(nox_xxx_castShield1_52F5A0(p)) }
func end373(p *server.DurSpell) int     { return int(sub_52F670(p)) }
func hit373(p *server.Object, n int)    { nox_xxx_unitShield_52F690(p, int32(n)) }
func reduce373(p int32, n int, src int32) int {
	v := int32(n)
	nox_xxx_unitShieldReduceDamage_52F710(int32(p), &v, 77, int32(src))
	return int(v)
}
func lightning373(p int32) int { return int(nox_xxx_onStartLightning_52F820(int32(p))) }
