package legacy

import (
	"github.com/opennox/libs/types"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/fpu"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the coordinates of the map generator, of the reports of experience, earthquakes and
// simple objects, of the engagement and disengagement of speed effects, of the multipliers, recoil
// and reflection of projectiles and weapons, of the durability damage of weapons and equipment, of
// the fractional decrements of health and mana, and of the distances, bounding boxes and bolt
// damages of objects, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func sub_4D3E30(a1, a2 *float2) int32 {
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

func sub_4D81A0(a1 *server.Object) {
	obj := a1
	if byte(obj.ObjClass)&4 != 0 {
		v1 := float64(obj.Experience)
		pi := (*server.PlayerUpdateData)(obj.UpdateData).Player
		netSend(int32(pi.Index()), pkt([]byte{110}, uint32(int64(v1))), 1, false)
	}
}

func nox_xxx_earthquakeSend_4D9110(a1 *float32, a2 int32) int32 {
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
			sub_4D90E0(int32(pi.Index()), int8(int64((1.0-v7*0.000011111111)*float64(a2))))
		}
		u = nox_xxx_getNextPlayerUnit_4DA7F0(u)
	}
	return 0
}

func nox_xxx_netSendSimpleObject2_4DF360(a1 int32, a2p *nox_object_t) int32 {
	p := unsafe.Pointer(a2p)
	obj := AsObjectP(p)
	code := unitCode((*nox_object_t)(p))
	typ := obj.TypeInd
	x := uint16(nox_float2int(float32(obj.PosVec.X)))
	y := uint16(nox_float2int(float32(obj.PosVec.Y)))
	return netSend(a1, pkt([]byte{47}, code, typ, x, y), 1, true)
}

func nox_xxx_effectSpeedEngage_4DFC30(a1 *server.ModifierEff, a2 int32) {
	if a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if byte(obj2.ObjClass)&4 != 0 {
		ud := obj2.UpdateData
		obj2.Field110 |= 0x10
		spd := a1.EngageFloat120 + obj2.SpeedBonus
		obj2.SpeedBonus = spd
		nox_xxx_netReportStatsSpeed_4D9360(int32((*server.PlayerUpdateData)(ud).Player.Index()), (*nox_object_t)(p2), 0, int32(int32(math.Float32bits(spd))))
		nox_xxx_aud_501960(59, (*nox_object_t)(p2), 0, 0)
	}
}

func nox_xxx_effectSpeedDisengage_4DFCA0(a1 *server.ModifierEff, a2 int32) {
	if a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if byte(obj2.ObjClass)&4 != 0 {
		if nox_xxx_enchantItemTestInventory_4DFBB0((*server.Object)(intPtr(a2)), 16) == 0 {
			obj2.Field110 &^= 0x10
		}
		ud := obj2.UpdateData
		spd := obj2.SpeedBonus - a1.EngageFloat120
		obj2.SpeedBonus = spd
		nox_xxx_netReportStatsSpeed_4D9360(int32((*server.PlayerUpdateData)(ud).Player.Index()), (*nox_object_t)(p2), 0, int32(int32(math.Float32bits(spd))))
		nox_xxx_aud_501960(60, (*nox_object_t)(p2), 0, 0)
	}
}

func sub_4E0370(a1 *server.ModifierEff, a2 int32, a3 int32, a4 int32, a5 int32, a6 *float32) *float32 {
	*a6 = float32(a1.Defend76.Valf) * *a6
	return a6
}

func sub_4E0380(a1 *server.ModifierEff, a2 int32, a3 int32, a4 int32, a5 int32, a6 *float32) *float32 {
	f := a1.Defend76.Valf
	*a6 = float32(float32((1.0 - float64(f) + 1.0) * float64(*a6)))
	return a6
}

func nox_xxx_effectDamageMultiplier_4E04C0(a1 *server.ModifierEff, a2 int32, a3 int32, a4 int32, a5 *float32) *float32 {
	*a5 = float32(a1.Attack40.Valf) * *a5
	return a5
}

func nox_xxx_recoilEffect_4E0640(a1 *server.ModifierEff, a2 *server.Object, a3 int32, a4 *nox_object_t) {
	if a2 != nil && a4 != nil {
		nox_xxx_objectApplyForce_52DF80((*float32)(unsafe.Pointer(&a2.PosVec)), a4, float32(a1.AttackPreHit52.Valf))
	}
}

func nox_xxx_effectProjectileSpeed_4E09B0(a1 *server.ModifierEff, a2 int32, a3 int32, a4 int32, a5 int32) int32 {
	p5 := intPtr(a5)
	AsObjectP(p5).SpeedCur = a1.Attack40.Valf * AsObjectP(p5).SpeedCur
	return a5
}

func nox_xxx_projectileReflect_4E0A70(a1 int32, a2 *server.Object) int32 {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	obj2 := a2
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

func nox_xxx_playerDamageWeapon_4E1560(a1, a2, a3, a4 int32, a5 float32, a6 int32) {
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
			v8.Func()(v7, uintptr(uint32(a1)), uintptr(uint32(a2)), uintptr(uint32(a4)), uintptr(uint32(a3)), unsafe.Pointer(&a5))
		}
	}
	f5 := fpu.F32(fpu.Add(float64(a5), float64(*v6)))
	v9 := int32(nox_float2int(f5))
	*v6 = fpu.F32(fpu.Sub(float64(f5), float64(v9)))
	if v9 > 0 {
		v10 := obj1.HealthData.Cur
		callObjDamage(obj1.Damage, a1, a3, a4, int32(v9), a6)
		if a2 != 0 {
			p2 := intPtr(a2)
			if byte(AsObjectP(p2).ObjClass)&4 != 0 {
				v11 := obj1.HealthData.Cur
				if v10 != v11 {
					pi := (*server.PlayerUpdateData)(AsObjectP(p2).UpdateData).Player
					nox_xxx_itemDestroyed_4E1650(int32(pi.Index()), (*uint32)(p1), uint16(v10), uint16(v11))
				}
			}
		}
	}
}

func nox_xxx_equipDamage_4E16D0(a1, a2, a3, a4 int32, a5 float32, a6 int32) {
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
			v8.Func()(v7, uintptr(uint32(a1)), uintptr(uint32(a2)), uintptr(uint32(a4)), uintptr(uint32(a3)), unsafe.Pointer(&a5))
		}
	}
	f5 := fpu.F32(fpu.Add(float64(a5), float64(*v6)))
	v9 := int32(nox_float2int(f5))
	*v6 = fpu.F32(fpu.Sub(float64(f5), float64(v9)))
	if v9 > 0 {
		v10 := obj1.HealthData.Cur
		callObjDamage(obj1.Damage, a1, a3, a4, int32(v9), a6)
		p2 := intPtr(a2)
		if byte(AsObjectP(p2).ObjClass)&4 != 0 {
			v11 := obj1.HealthData.Cur
			if v10 != v11 {
				pi := (*server.PlayerUpdateData)(AsObjectP(p2).UpdateData).Player
				nox_xxx_itemDestroyed_4E1650(int32(pi.Index()), (*uint32)(p1), uint16(v10), uint16(v11))
			}
		}
	}
}

func nox_xxx_playerDecrementHPMana_4E20F0(a1 *server.Object, a2 int32, a3 float32) {
	if a1 == nil || a2 == 0 {
		return
	}
	obj1 := a1
	p2 := intPtr(a2)
	f3 := float32(a3)
	var fraction *uint32
	if obj1.ObjClass&4 != 0 {
		fraction = &(*server.PlayerUpdateData)(obj1.UpdateData).Field21
	} else if obj1.ObjClass&2 != 0 {
		fraction = &(*server.MonsterUpdateData)(obj1.UpdateData).Field1
	}
	if fraction != nil {
		f3 = fpu.F32(fpu.Add(float64(f3), float64(math.Float32frombits(*fraction))))
	}
	v6 := int32(nox_float2int(f3))
	*(*int32)(p2) = v6
	if fraction != nil {
		*fraction = math.Float32bits(fpu.F32(fpu.Sub(float64(f3), float64(v6))))
	}
}

func nox_xxx_calcDistance_4E6C00(a1p, a2p *nox_object_t) float64 {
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
	return float64(res)
}

func nox_xxx_objectUnkUpdateCoords_4E7290(a1p *nox_object_t) int32 {
	p := unsafe.Pointer(a1p)
	obj := AsObjectP(p)
	obj.UpdateCollider(obj.PosVec)
	return int32(uintptr(p))
}

func sub_4EE2A0(a1 *server.Object) float64 {
	sh := &a1.Shape
	v1 := sh.Kind
	if v1 == 2 {
		return float64(sh.Circle.R)
	}
	if v1 != 3 {
		return 0.0
	}
	w := sh.Box.W
	h := sh.Box.H
	if w <= h {
		return float64(float64(h) * 0.5)
	}
	return float64(float64(w) * 0.5)
}

func nox_xxx_calcBoltDamage_4EF1E0(a1 int32, a2 *server.Modifier) float64 {
	if memmap.Uint32(0x5D4594, 1568264) == 0 {
		*memmap.PtrUint32(0x5D4594, 1568264) = objectTypeIndByIDC(internCStr("ArcherBolt"))
	}
	// Match Game.exe 0x4EF236..0x4EF268 under x87 control word 0x0e7f.
	mod := a2
	delta := fpu.Mul(float64(int(a1)-int(mod.ReqStrength60)), float64(mod.DamageCoeffOrArmor64))
	if !nox_common_gameFlags_check_40A5C0(2048) || mod.TypeInd != memmap.Uint32(0x5D4594, 1568264) {
		return fpu.Add(delta, float64(mod.DamageMin72))
	}
	return fpu.Add(GetServer().S().Balance.Float("BoltSoloDamageMin"), delta)
}
