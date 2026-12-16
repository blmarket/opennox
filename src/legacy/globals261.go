package legacy

/*
#include "defs.h"

static inline float callModDefend(void* fn, int a1, int a2, int a3, int a4, int a5, float a6) {
	((void (*)(int, int, int, int, int, float*))fn)(a1, a2, a3, a4, a5, &a6);
	return a6;
}

static inline void callObjDamage(void* fn, int a1, int a2, int a3, int a4, int a5) {
	((void (*)(int, int, int, int, int))fn)(a1, a2, a3, a4, a5);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the coordinates of the map generator, of the reports of experience, earthquakes and
// simple objects, of the engagement and disengagement of speed effects, of the multipliers, recoil
// and reflection of projectiles and weapons, of the durability damage of weapons and equipment, of
// the fractional decrements of health and mana, and of the distances, bounding boxes and bolt
// damages of objects, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export nox_xxx_mapGenFixCoords_4D3D90
func nox_xxx_mapGenFixCoords_4D3D90(a1, a2 *C.float2) C.int {
	if a1 == nil || a2 == nil {
		return 0
	}
	p1 := unsafe.Pointer(a1)
	p2 := unsafe.Pointer(a2)
	f10 := *(*float32)(p1)
	f14 := *(*float32)(unsafe.Add(p1, 4))
	x := float32(float64(f14+f10)*0.70710677 + 2957.0)
	y := float32(float64(f14-f10)*0.70710677 + 2956.0)
	if float64(x) <= 80.5 {
		x = 82.5
	}
	if float64(y) <= 80.5 {
		y = 81.5
	}
	if float64(x) >= 5853.5 {
		x = 5851.5
	}
	if float64(y) >= 5853.5 {
		y = 5852.5
	}
	*(*float32)(p2) = x
	*(*float32)(unsafe.Add(p2, 4)) = y
	return 1
}

//export sub_4D3E30
func sub_4D3E30(a1, a2 *C.float2) C.int {
	if a1 == nil || a2 == nil {
		return 0
	}
	p1 := unsafe.Pointer(a1)
	p2 := unsafe.Pointer(a2)
	x := *(*float32)(p1)
	y := *(*float32)(unsafe.Add(p1, 4))
	if float64(x) <= 80.5 {
		x = 82.5
	}
	if float64(y) <= 80.5 {
		y = 81.5
	}
	if float64(x) >= 5853.5 {
		x = 5851.5
	}
	if float64(y) >= 5853.5 {
		y = 5852.5
	}
	*(*float32)(p1) = x
	*(*float32)(unsafe.Add(p1, 4)) = y
	*(*float32)(p2) = float32((float64(x) - 1.0 - float64(y)) * 0.70710677)
	*(*float32)(unsafe.Add(p2, 4)) = float32((float64(y+x) - 5912.0) * 0.70710677)
	return 1
}

//export sub_4D81A0
func sub_4D81A0(a1 C.int) {
	p := intPtr(a1)
	if ldU8(p, 8)&4 != 0 {
		v1 := float64(*(*float32)(unsafe.Add(p, 28)))
		pi := ldPtr(ldPtr(p, 748), 276)
		netSend(C.int(ldU8(pi, 2064)), pkt([]byte{110}, uint32(int64(v1))), 1, false)
	}
}

//export nox_xxx_earthquakeSend_4D9110
func nox_xxx_earthquakeSend_4D9110(a1 *C.float, a2 C.int) C.int {
	p1 := unsafe.Pointer(a1)
	x := *(*float32)(p1)
	y := *(*float32)(unsafe.Add(p1, 4))
	u := nox_xxx_getFirstPlayerUnit_4DA7C0()
	for u != nil {
		pi := ldPtr(ldPtr(unsafe.Pointer(u), 748), 276)
		dx := float64(x - *(*float32)(unsafe.Add(pi, 3632)))
		dy := float64(y - *(*float32)(unsafe.Add(pi, 3636)))
		v7 := dy*dy + dx*dx
		if v7 < 90000.0 {
			sub_4D90E0(C.int(ldU8(pi, 2064)), C.char(int64((1.0-v7*0.000011111111)*float64(a2))))
		}
		u = nox_xxx_getNextPlayerUnit_4DA7F0(u)
	}
	return 0
}

//export nox_xxx_netSendSimpleObject2_4DF360
func nox_xxx_netSendSimpleObject2_4DF360(a1 C.int, a2p *nox_object_t) C.int {
	p := unsafe.Pointer(a2p)
	code := unitCode(p)
	typ := ldU16(p, 4)
	x := uint16(nox_float2int(C.float(*(*float32)(unsafe.Add(p, 56)))))
	y := uint16(nox_float2int(C.float(*(*float32)(unsafe.Add(p, 60)))))
	return netSend(a1, pkt([]byte{47}, code, typ, x, y), 1, true)
}

//export nox_xxx_effectSpeedEngage_4DFC30
func nox_xxx_effectSpeedEngage_4DFC30(a1, a2 C.int) {
	if a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	if ldU8(p2, 8)&4 != 0 {
		p1 := intPtr(a1)
		ud := ldPtr(p2, 748)
		stU8(p2, 440, ldU8(p2, 440)|0x10)
		spd := *(*float32)(unsafe.Add(p1, 120)) + *(*float32)(unsafe.Add(p2, 552))
		*(*float32)(unsafe.Add(p2, 552)) = spd
		nox_xxx_netReportStatsSpeed_4D9360(C.int(ldU8(ldPtr(ud, 276), 2064)), (*C.uint32_t)(p2), 0, C.int(int32(math.Float32bits(spd))))
		nox_xxx_aud_501960(59, (*nox_object_t)(p2), 0, 0)
	}
}

//export nox_xxx_effectSpeedDisengage_4DFCA0
func nox_xxx_effectSpeedDisengage_4DFCA0(a1, a2 C.int) {
	if a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	if ldU8(p2, 8)&4 != 0 {
		if nox_xxx_enchantItemTestInventory_4DFBB0(a2, 16) == 0 {
			stU8(p2, 440, ldU8(p2, 440)&0xEF)
		}
		p1 := intPtr(a1)
		ud := ldPtr(p2, 748)
		spd := *(*float32)(unsafe.Add(p2, 552)) - *(*float32)(unsafe.Add(p1, 120))
		*(*float32)(unsafe.Add(p2, 552)) = spd
		nox_xxx_netReportStatsSpeed_4D9360(C.int(ldU8(ldPtr(ud, 276), 2064)), (*C.uint32_t)(p2), 0, C.int(int32(math.Float32bits(spd))))
		nox_xxx_aud_501960(60, (*nox_object_t)(p2), 0, 0)
	}
}

//export sub_4E0370
func sub_4E0370(a1, a2, a3, a4, a5 C.int, a6 *C.float) *C.float {
	*a6 = *(*C.float)(unsafe.Add(intPtr(a1), 80)) * *a6
	return a6
}

//export sub_4E0380
func sub_4E0380(a1, a2, a3, a4, a5 C.int, a6 *C.float) *C.float {
	f := *(*float32)(unsafe.Add(intPtr(a1), 80))
	*a6 = C.float(float32((1.0 - float64(f) + 1.0) * float64(*a6)))
	return a6
}

//export nox_xxx_effectDamageMultiplier_4E04C0
func nox_xxx_effectDamageMultiplier_4E04C0(a1, a2, a3, a4 C.int, a5 *C.float) *C.float {
	*a5 = *(*C.float)(unsafe.Add(intPtr(a1), 44)) * *a5
	return a5
}

//export nox_xxx_recoilEffect_4E0640
func nox_xxx_recoilEffect_4E0640(a1, a2, a3, a4 C.int) {
	if a2 != 0 && a4 != 0 {
		nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Add(intPtr(a2), 56)), (*nox_object_t)(intPtr(a4)), *(*C.float)(unsafe.Add(intPtr(a1), 56)))
	}
}

//export nox_xxx_effectProjectileSpeed_4E09B0
func nox_xxx_effectProjectileSpeed_4E09B0(a1, a2, a3, a4, a5 C.int) C.int {
	p5 := intPtr(a5)
	*(*float32)(unsafe.Add(p5, 544)) = *(*float32)(unsafe.Add(intPtr(a1), 44)) * *(*float32)(unsafe.Add(p5, 544))
	return a5
}

//export nox_xxx_projectileReflect_4E0A70
func nox_xxx_projectileReflect_4E0A70(a1, a2 C.int) C.int {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v3 := float64(*(*float32)(unsafe.Add(p1, 56)) - *(*float32)(unsafe.Add(p2, 56)))
	v4 := float64(*(*float32)(unsafe.Add(p1, 60)) - *(*float32)(unsafe.Add(p2, 60)))
	v5 := int16(ldU16(p1, 124) + 128)
	stU16(p1, 124, uint16(v5))
	v11 := float32(-v4)
	v13 := float32(math.Sqrt(v4*v4+v3*v3) + 0.1)
	vx := float64(*(*float32)(unsafe.Add(p1, 80)))
	vy := float64(*(*float32)(unsafe.Add(p1, 84)))
	v6 := (v4*vy + v3*vx) / float64(v13)
	v9 := float32(v6 * v3 / float64(v13))
	v10 := float32(v6 * v4 / float64(v13))
	v7 := (float64(v11)*vx + v3*vy) / float64(v13)
	v12 := float32(v7 * float64(v11) / float64(v13))
	*(*float32)(unsafe.Add(p1, 80)) = v12 - v9
	*(*float32)(unsafe.Add(p1, 84)) = float32(v3*v7/float64(v13) - float64(v10))
	if v5 >= 256 {
		stU16(p1, 124, uint16(v5-256))
	}
	v8 := ldU32(p1, 76)
	stU32(p1, 64, ldU32(p1, 72))
	stU32(p1, 68, v8)
	return a1
}

//export nox_xxx_playerDamageWeapon_4E1560
func nox_xxx_playerDamageWeapon_4E1560(a1, a2, a3, a4 C.int, a5 C.float, a6 C.int) {
	if a1 == 0 {
		return
	}
	p1 := intPtr(a1)
	if ldU32(p1, 556) == 0 {
		return
	}
	if ldU32(p1, 8)&0x1000000 != 0 && ldU32(p1, 12)&0x7800000 != 0 {
		return
	}
	v6 := (*float32)(ldPtr(p1, 748))
	v7 := ldPtr(ldPtr(p1, 692), 4)
	if v7 != nil {
		if v8 := ldPtr(v7, 76); v8 != nil {
			a5 = C.callModDefend(v8, C.int(uintptr(v7)), a1, a2, a4, a3, a5)
		}
	}
	f5 := float32(a5) + *v6
	v9 := int32(nox_float2int(C.float(f5)))
	*v6 = float32(float64(f5) - float64(v9))
	if v9 > 0 {
		v10 := ldU16(ldPtr(p1, 556), 0)
		C.callObjDamage(ldPtr(p1, 716), a1, a3, a4, C.int(v9), a6)
		if a2 != 0 {
			p2 := intPtr(a2)
			if ldU8(p2, 8)&4 != 0 {
				v11 := ldU16(ldPtr(p1, 556), 0)
				if v10 != v11 {
					pi := ldPtr(ldPtr(p2, 748), 276)
					nox_xxx_itemDestroyed_4E1650(C.int(ldU8(pi, 2064)), (*C.uint32_t)(p1), C.ushort(v10), C.ushort(v11))
				}
			}
		}
	}
}

//export nox_xxx_equipDamage_4E16D0
func nox_xxx_equipDamage_4E16D0(a1, a2, a3, a4 C.int, a5 C.float, a6 C.int) {
	if a1 == 0 {
		return
	}
	p1 := intPtr(a1)
	if ldU32(p1, 556) == 0 {
		return
	}
	v6 := (*float32)(ldPtr(p1, 748))
	v7 := ldPtr(ldPtr(p1, 692), 4)
	if v7 != nil {
		if v8 := ldPtr(v7, 76); v8 != nil {
			a5 = C.callModDefend(v8, C.int(uintptr(v7)), a1, a2, a4, a3, a5)
		}
	}
	f5 := float32(a5) + *v6
	v9 := int32(nox_float2int(C.float(f5)))
	*v6 = float32(float64(f5) - float64(v9))
	if v9 > 0 {
		v10 := ldU16(ldPtr(p1, 556), 0)
		C.callObjDamage(ldPtr(p1, 716), a1, a3, a4, C.int(v9), a6)
		p2 := intPtr(a2)
		if ldU8(p2, 8)&4 != 0 {
			v11 := ldU16(ldPtr(p1, 556), 0)
			if v10 != v11 {
				pi := ldPtr(ldPtr(p2, 748), 276)
				nox_xxx_itemDestroyed_4E1650(C.int(ldU8(pi, 2064)), (*C.uint32_t)(p1), C.ushort(v10), C.ushort(v11))
			}
		}
	}
}

//export nox_xxx_playerDecrementHPMana_4E20F0
func nox_xxx_playerDecrementHPMana_4E20F0(a1, a2 C.int, a3 C.float) {
	if a1 == 0 || a2 == 0 {
		return
	}
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	f3 := float32(a3)
	v4 := ldU32(p1, 8)
	if v4&4 != 0 {
		f3 += *(*float32)(unsafe.Add(ldPtr(p1, 748), 84))
	} else if v4&2 != 0 {
		f3 += *(*float32)(unsafe.Add(ldPtr(p1, 748), 4))
	}
	v6 := int32(nox_float2int(C.float(f3)))
	stU32(p2, 0, uint32(v6))
	v7 := ldU32(p1, 8)
	if v7&4 != 0 {
		*(*float32)(unsafe.Add(ldPtr(p1, 748), 84)) = float32(float64(f3) - float64(v6))
	} else if v7&2 != 0 {
		*(*float32)(unsafe.Add(ldPtr(p1, 748), 4)) = float32(float64(f3) - float64(v6))
	}
}

//export nox_xxx_calcDistance_4E6C00
func nox_xxx_calcDistance_4E6C00(a1p, a2p *nox_object_t) C.double {
	p1 := unsafe.Pointer(a1p)
	p2 := unsafe.Pointer(a2p)
	v2 := float64(*(*float32)(unsafe.Add(p1, 56)) - *(*float32)(unsafe.Add(p2, 56)))
	v3 := float64(*(*float32)(unsafe.Add(p1, 60)) - *(*float32)(unsafe.Add(p2, 60)))
	res := math.Sqrt(v3*v3 + v2*v2)
	switch ldU32(p1, 172) {
	case 2:
		res -= float64(*(*float32)(unsafe.Add(p1, 176)))
	case 3:
		v7 := float64(*(*float32)(unsafe.Add(p1, 184))) * 0.5
		v10 := float64(float32(float64(*(*float32)(unsafe.Add(p1, 188))) * 0.5))
		if v7 <= v10 {
			v7 = v10
		}
		res -= v7
	}
	switch ldU32(p2, 172) {
	case 2:
		res -= float64(*(*float32)(unsafe.Add(p2, 176)))
	case 3:
		v9 := float64(*(*float32)(unsafe.Add(p2, 184))) * 0.5
		v11 := float64(float32(float64(*(*float32)(unsafe.Add(p2, 188))) * 0.5))
		if v9 <= v11 {
			v9 = v11
		}
		res -= v9
	}
	if res < 0.0099999998 {
		res = 0.0099999998
	}
	return C.double(res)
}

//export nox_xxx_objectUnkUpdateCoords_4E7290
func nox_xxx_objectUnkUpdateCoords_4E7290(a1p *nox_object_t) C.int {
	p := unsafe.Pointer(a1p)
	switch ldU32(p, 172) {
	case 1:
		v2 := ldU32(p, 56)
		v4 := ldU32(p, 60)
		stU32(p, 232, v2)
		stU32(p, 240, v2)
		stU32(p, 236, v4)
		stU32(p, 244, v4)
	case 2:
		x := *(*float32)(unsafe.Add(p, 56))
		y := *(*float32)(unsafe.Add(p, 60))
		r := *(*float32)(unsafe.Add(p, 176))
		*(*float32)(unsafe.Add(p, 232)) = x - r
		*(*float32)(unsafe.Add(p, 236)) = y - r
		*(*float32)(unsafe.Add(p, 240)) = r + x
		*(*float32)(unsafe.Add(p, 244)) = r + y
	case 3:
		x := *(*float32)(unsafe.Add(p, 56))
		y := *(*float32)(unsafe.Add(p, 60))
		*(*float32)(unsafe.Add(p, 232)) = *(*float32)(unsafe.Add(p, 200)) + x
		*(*float32)(unsafe.Add(p, 236)) = *(*float32)(unsafe.Add(p, 196)) + y
		*(*float32)(unsafe.Add(p, 240)) = *(*float32)(unsafe.Add(p, 208)) + x
		*(*float32)(unsafe.Add(p, 244)) = *(*float32)(unsafe.Add(p, 220)) + y
	}
	return C.int(uintptr(p))
}

//export sub_4EE2A0
func sub_4EE2A0(a1 C.int) C.double {
	p := intPtr(a1)
	v1 := ldU32(p, 172)
	if v1 == 2 {
		return C.double(*(*float32)(unsafe.Add(p, 176)))
	}
	if v1 != 3 {
		return 0.0
	}
	w := *(*float32)(unsafe.Add(p, 184))
	h := *(*float32)(unsafe.Add(p, 188))
	if w <= h {
		return C.double(float64(h) * 0.5)
	}
	return C.double(float64(w) * 0.5)
}

//export nox_xxx_calcBoltDamage_4EF1E0
func nox_xxx_calcBoltDamage_4EF1E0(a1, a2 C.int) C.double {
	if memmap.Uint32(0x5D4594, 1568264) == 0 {
		*memmap.PtrUint32(0x5D4594, 1568264) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("ArcherBolt")))
	}
	mod := (*server.Modifier)(intPtr(a2))
	delta := float64(int(a1)-int(mod.ReqStrength60)) * float64(mod.DamageCoeffOrArmor64)
	if !bool(nox_common_gameFlags_check_40A5C0(2048)) || mod.TypeInd != memmap.Uint32(0x5D4594, 1568264) {
		return C.double(delta + float64(mod.DamageMin72))
	}
	return C.double(GetServer().S().Balance.Float("BoltSoloDamageMin") + delta)
}
