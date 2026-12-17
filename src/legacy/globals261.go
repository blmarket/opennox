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
	"github.com/opennox/libs/types"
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
	p1 := (*types.Pointf)(unsafe.Pointer(a1))
	p2 := (*types.Pointf)(unsafe.Pointer(a2))
	f10 := p1.X
	f14 := p1.Y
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
	p2.X = x
	p2.Y = y
	return 1
}

//export sub_4D3E30
func sub_4D3E30(a1, a2 *C.float2) C.int {
	if a1 == nil || a2 == nil {
		return 0
	}
	p1 := (*types.Pointf)(unsafe.Pointer(a1))
	p2 := (*types.Pointf)(unsafe.Pointer(a2))
	x := p1.X
	y := p1.Y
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
	p1.X = x
	p1.Y = y
	p2.X = float32((float64(x) - 1.0 - float64(y)) * 0.70710677)
	p2.Y = float32((float64(y+x) - 5912.0) * 0.70710677)
	return 1
}

//export sub_4D81A0
func sub_4D81A0(a1 C.int) {
	p := intPtr(a1)
	obj := AsObjectP(p)
	if byte(obj.ObjClass)&4 != 0 {
		v1 := float64(obj.Experience)
		pi := (*server.PlayerUpdateData)(obj.UpdateData).Player
		netSend(C.int(pi.Index()), pkt([]byte{110}, uint32(int64(v1))), 1, false)
	}
}

//export nox_xxx_earthquakeSend_4D9110
func nox_xxx_earthquakeSend_4D9110(a1 *C.float, a2 C.int) C.int {
	p1 := (*types.Pointf)(unsafe.Pointer(a1))
	x := p1.X
	y := p1.Y
	u := nox_xxx_getFirstPlayerUnit_4DA7C0()
	for u != nil {
		pi := (*server.PlayerUpdateData)(asObjectS(u).UpdateData).Player
		dx := float64(x - pi.Pos3632Vec.X)
		dy := float64(y - pi.Pos3632Vec.Y)
		v7 := dy*dy + dx*dx
		if v7 < 90000.0 {
			sub_4D90E0(C.int(pi.Index()), C.char(int64((1.0-v7*0.000011111111)*float64(a2))))
		}
		u = nox_xxx_getNextPlayerUnit_4DA7F0(u)
	}
	return 0
}

//export nox_xxx_netSendSimpleObject2_4DF360
func nox_xxx_netSendSimpleObject2_4DF360(a1 C.int, a2p *nox_object_t) C.int {
	p := unsafe.Pointer(a2p)
	obj := AsObjectP(p)
	code := unitCode(p)
	typ := obj.TypeInd
	x := uint16(nox_float2int(C.float(obj.PosVec.X)))
	y := uint16(nox_float2int(C.float(obj.PosVec.Y)))
	return netSend(a1, pkt([]byte{47}, code, typ, x, y), 1, true)
}

//export nox_xxx_effectSpeedEngage_4DFC30
func nox_xxx_effectSpeedEngage_4DFC30(a1, a2 C.int) {
	if a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if byte(obj2.ObjClass)&4 != 0 {
		p1 := intPtr(a1)
		ud := obj2.UpdateData
		obj2.Field110 |= 0x10
		spd := (*server.ModifierEff)(p1).EngageFloat120 + obj2.SpeedBonus
		obj2.SpeedBonus = spd
		nox_xxx_netReportStatsSpeed_4D9360(C.int((*server.PlayerUpdateData)(ud).Player.Index()), (*C.uint32_t)(p2), 0, C.int(int32(math.Float32bits(spd))))
		nox_xxx_aud_501960(59, (*nox_object_t)(p2), 0, 0)
	}
}

//export nox_xxx_effectSpeedDisengage_4DFCA0
func nox_xxx_effectSpeedDisengage_4DFCA0(a1, a2 C.int) {
	if a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if byte(obj2.ObjClass)&4 != 0 {
		if nox_xxx_enchantItemTestInventory_4DFBB0(a2, 16) == 0 {
			obj2.Field110 &^= 0x10
		}
		p1 := intPtr(a1)
		ud := obj2.UpdateData
		spd := obj2.SpeedBonus - (*server.ModifierEff)(p1).EngageFloat120
		obj2.SpeedBonus = spd
		nox_xxx_netReportStatsSpeed_4D9360(C.int((*server.PlayerUpdateData)(ud).Player.Index()), (*C.uint32_t)(p2), 0, C.int(int32(math.Float32bits(spd))))
		nox_xxx_aud_501960(60, (*nox_object_t)(p2), 0, 0)
	}
}

//export sub_4E0370
func sub_4E0370(a1, a2, a3, a4, a5 C.int, a6 *C.float) *C.float {
	*a6 = C.float((*server.ModifierEff)(intPtr(a1)).Defend76.Valf) * *a6
	return a6
}

//export sub_4E0380
func sub_4E0380(a1, a2, a3, a4, a5 C.int, a6 *C.float) *C.float {
	f := (*server.ModifierEff)(intPtr(a1)).Defend76.Valf
	*a6 = C.float(float32((1.0 - float64(f) + 1.0) * float64(*a6)))
	return a6
}

//export nox_xxx_effectDamageMultiplier_4E04C0
func nox_xxx_effectDamageMultiplier_4E04C0(a1, a2, a3, a4 C.int, a5 *C.float) *C.float {
	*a5 = C.float((*server.ModifierEff)(intPtr(a1)).Attack40.Valf) * *a5
	return a5
}

//export nox_xxx_recoilEffect_4E0640
func nox_xxx_recoilEffect_4E0640(a1, a2, a3, a4 C.int) {
	if a2 != 0 && a4 != 0 {
		nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&AsObjectP(intPtr(a2)).PosVec)), (*nox_object_t)(intPtr(a4)), C.float((*server.ModifierEff)(intPtr(a1)).AttackPreHit52.Valf))
	}
}

//export nox_xxx_effectProjectileSpeed_4E09B0
func nox_xxx_effectProjectileSpeed_4E09B0(a1, a2, a3, a4, a5 C.int) C.int {
	p5 := intPtr(a5)
	AsObjectP(p5).SpeedCur = (*server.ModifierEff)(intPtr(a1)).Attack40.Valf * AsObjectP(p5).SpeedCur
	return a5
}

//export nox_xxx_projectileReflect_4E0A70
func nox_xxx_projectileReflect_4E0A70(a1, a2 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	v3 := float64(obj1.PosVec.X - obj2.PosVec.X)
	v4 := float64(obj1.PosVec.Y - obj2.PosVec.Y)
	v5 := int16(uint16(obj1.Direction1) + 128)
	obj1.Direction1 = server.Dir16(v5)
	v11 := float32(-v4)
	v13 := float32(math.Sqrt(v4*v4+v3*v3) + 0.1)
	vx := float64(obj1.VelVec.X)
	vy := float64(obj1.VelVec.Y)
	v6 := (v4*vy + v3*vx) / float64(v13)
	v9 := float32(v6 * v3 / float64(v13))
	v10 := float32(v6 * v4 / float64(v13))
	v7 := (float64(v11)*vx + v3*vy) / float64(v13)
	v12 := float32(v7 * float64(v11) / float64(v13))
	obj1.VelVec.X = v12 - v9
	obj1.VelVec.Y = float32(v3*v7/float64(v13) - float64(v10))
	if v5 >= 256 {
		obj1.Direction1 = server.Dir16(v5 - 256)
	}
	obj1.NewPos = obj1.PrevPos
	return a1
}

//export nox_xxx_playerDamageWeapon_4E1560
func nox_xxx_playerDamageWeapon_4E1560(a1, a2, a3, a4 C.int, a5 C.float, a6 C.int) {
	if a1 == 0 {
		return
	}
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	if obj1.HealthData == nil {
		return
	}
	if uint32(obj1.ObjClass)&0x1000000 != 0 && uint32(obj1.ObjSubClass)&0x7800000 != 0 {
		return
	}
	v6 := (*float32)(obj1.UpdateData)
	v7 := (*server.ModifierInitData)(obj1.InitData).Modifiers[1]
	if v7 != nil {
		if v8 := v7.Defend76.Fnc; v8 != nil {
			a5 = C.callModDefend(v8, C.int(uintptr(unsafe.Pointer(v7))), a1, a2, a4, a3, a5)
		}
	}
	f5 := float32(a5) + *v6
	v9 := int32(nox_float2int(C.float(f5)))
	*v6 = float32(float64(f5) - float64(v9))
	if v9 > 0 {
		v10 := obj1.HealthData.Cur
		C.callObjDamage(obj1.Damage, a1, a3, a4, C.int(v9), a6)
		if a2 != 0 {
			p2 := intPtr(a2)
			if byte(AsObjectP(p2).ObjClass)&4 != 0 {
				v11 := obj1.HealthData.Cur
				if v10 != v11 {
					pi := (*server.PlayerUpdateData)(AsObjectP(p2).UpdateData).Player
					nox_xxx_itemDestroyed_4E1650(C.int(pi.Index()), (*C.uint32_t)(p1), C.ushort(v10), C.ushort(v11))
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
	obj1 := AsObjectP(p1)
	if obj1.HealthData == nil {
		return
	}
	v6 := (*float32)(obj1.UpdateData)
	v7 := (*server.ModifierInitData)(obj1.InitData).Modifiers[1]
	if v7 != nil {
		if v8 := v7.Defend76.Fnc; v8 != nil {
			a5 = C.callModDefend(v8, C.int(uintptr(unsafe.Pointer(v7))), a1, a2, a4, a3, a5)
		}
	}
	f5 := float32(a5) + *v6
	v9 := int32(nox_float2int(C.float(f5)))
	*v6 = float32(float64(f5) - float64(v9))
	if v9 > 0 {
		v10 := obj1.HealthData.Cur
		C.callObjDamage(obj1.Damage, a1, a3, a4, C.int(v9), a6)
		p2 := intPtr(a2)
		if byte(AsObjectP(p2).ObjClass)&4 != 0 {
			v11 := obj1.HealthData.Cur
			if v10 != v11 {
				pi := (*server.PlayerUpdateData)(AsObjectP(p2).UpdateData).Player
				nox_xxx_itemDestroyed_4E1650(C.int(pi.Index()), (*C.uint32_t)(p1), C.ushort(v10), C.ushort(v11))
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
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	f3 := float32(a3)
	var fraction *uint32
	if obj1.ObjClass&4 != 0 {
		fraction = &(*server.PlayerUpdateData)(obj1.UpdateData).Field21
	} else if obj1.ObjClass&2 != 0 {
		fraction = &(*server.MonsterUpdateData)(obj1.UpdateData).Field1
	}
	if fraction != nil {
		f3 += math.Float32frombits(*fraction)
	}
	v6 := int32(nox_float2int(C.float(f3)))
	*(*int32)(p2) = v6
	if fraction != nil {
		*fraction = math.Float32bits(float32(float64(f3) - float64(v6)))
	}
}

//export nox_xxx_calcDistance_4E6C00
func nox_xxx_calcDistance_4E6C00(a1p, a2p *nox_object_t) C.double {
	p1 := unsafe.Pointer(a1p)
	obj1 := AsObjectP(p1)
	p2 := unsafe.Pointer(a2p)
	obj2 := AsObjectP(p2)
	v2 := float64(obj1.PosVec.X - obj2.PosVec.X)
	v3 := float64(obj1.PosVec.Y - obj2.PosVec.Y)
	res := math.Sqrt(v3*v3 + v2*v2)
	switch obj1.Shape.Kind {
	case 2:
		res -= float64(obj1.Shape.Circle.R)
	case 3:
		v7 := float64(obj1.Shape.Box.W) * 0.5
		v10 := float64(float32(float64(obj1.Shape.Box.H) * 0.5))
		if v7 <= v10 {
			v7 = v10
		}
		res -= v7
	}
	switch obj2.Shape.Kind {
	case 2:
		res -= float64(obj2.Shape.Circle.R)
	case 3:
		v9 := float64(obj2.Shape.Box.W) * 0.5
		v11 := float64(float32(float64(obj2.Shape.Box.H) * 0.5))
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
	obj := AsObjectP(p)
	obj.UpdateCollider(obj.PosVec)
	return C.int(uintptr(p))
}

//export sub_4EE2A0
func sub_4EE2A0(a1 C.int) C.double {
	p := intPtr(a1)
	sh := &AsObjectP(p).Shape
	v1 := sh.Kind
	if v1 == 2 {
		return C.double(sh.Circle.R)
	}
	if v1 != 3 {
		return 0.0
	}
	w := sh.Box.W
	h := sh.Box.H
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
