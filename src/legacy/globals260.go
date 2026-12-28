package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the conversions of floats and doubles to integers, of the difficulty and caps of the
// damage of players and of the health of the system, of the raising and mass of objects, of the
// durability of items, and of the reflections and bounds of collisions, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

func sub_419A10(a1 float32) float64 {
	// Stores a1 at 527672, clears the sign bit through the pointer at 55744, and returns the float.
	*memmap.PtrFloat32(0x5D4594, 527672) = float32(a1)
	*(*uint32)(*memmap.PtrPtr(0x587000, 55744)) &= 0x7FFFFFFF
	return float64(*memmap.PtrFloat32(0x5D4594, 527672))
}

func sub_419A30(a1 float32) uint32 {
	// Converts a non-negative float to an unsigned integer via the 2^23 magic bias at 527676.
	if a1 < 0 {
		return 0
	}
	*memmap.PtrUint32(0x5D4594, 527668) = uint32(uintptr(memmap.PtrOff(0x5D4594, 527676)))
	*memmap.PtrFloat32(0x5D4594, 527676) = float32(float64(a1) + 8388608.0)
	res := 0x7FFFFF & memmap.Uint32(0x5D4594, 527676)
	*memmap.PtrUint32(0x5D4594, 527680) = res
	return uint32(res)
}

func nox_float2int(a1 float32) int32 {
	return int32(int32(a1))
}

func nox_float2int16(a1 float32) int16 {
	return int16(int16(int32(a1)))
}

func nox_float2int16_abs(a1 float32) int16 {
	return int16(int16(int32(math.Abs(float64(a1)))))
}

func nox_double2float(a1 float64) float32 {
	return float32(float32(a1))
}

func nox_double2int(a1 float64) int32 {
	return int32(int32(a1))
}

func sub_4E3CA0() float64 {
	return float64(memmap.Float32(0x587000, 202024))
}

func sub_4E3CB0(a1 float32) int32 {
	*memmap.PtrFloat32(0x587000, 202024) = float32(a1)
	return int32(int32(math.Float32bits(float32(a1))))
}

func sub_4E3D50() int32 {
	// Updates the quest difficulty multiplier at 202024 from the quest stage and player count.
	if memmap.Uint32(0x5D4594, 1563928) == 0 {
		*memmap.PtrFloat32(0x5D4594, 1563912) = float32(GetServer().S().Balance.Float("PlayerDifficultyDelta"))
		*memmap.PtrUint32(0x5D4594, 1563928) = 1
	}
	v0 := int(nox_xxx_player_4E3CE0())
	stage := uint32(nox_game_getQuestStage_4E3CC0())
	v2 := float32(float64(stage) * (float64(v0-1)*float64(memmap.Float32(0x5D4594, 1563912)) + 1.0))
	return sub_4E3CB0(float32(v2))
}

func sub_4E4080(a1 float32) {
	cap := GetServer().S().Balance.Float("PlayerDamageCap")
	if float64(a1) <= cap {
		*memmap.PtrFloat32(0x587000, 202032) = float32(a1)
	} else {
		*memmap.PtrFloat32(0x587000, 202032) = float32(cap)
	}
}

func sub_4E40B0() float64 {
	return float64(memmap.Float32(0x587000, 202032))
}

func sub_4E40C0(a1 float32) {
	cap := GetServer().S().Balance.Float("SystemHealthCap")
	if float64(a1) <= cap {
		*memmap.PtrFloat32(0x587000, 202036) = float32(a1)
	} else {
		*memmap.PtrFloat32(0x587000, 202036) = float32(cap)
	}
}

func sub_4E40F0() float64 {
	return float64(memmap.Float32(0x587000, 202036))
}

func nox_xxx_unitRaise_4E46F0(obj *nox_object_t, a2 float32) {
	sobj := AsObjectP(unsafe.Pointer(obj))
	if sobj.ZVal != float32(a2) {
		nox_xxx_unitNeedSync_4E44F0(obj)
		sobj.ZVal = float32(a2)
		markUpdates(unsafe.Pointer(obj), 0x400000, 0x40)
	}
}

func nox_xxx_objectGetMass_4E4A70(a1 int32) float64 {
	return float64(AsObjectP(intPtr(a1)).Mass)
}

func sub_57B190(a1, a2 uint16) int32 {
	if a2 == 0 {
		return 4
	}
	if a1 == a2 {
		return 0
	}
	v3 := float64(a1)
	v4 := float64(a2)
	if v3 >= v4*math.Float64frombits(uint64(qword_581450_9544)) {
		return 1
	}
	if v3 < v4*memmap.Float64(0x581450, 9608) {
		return 3
	}
	return 2
}

func nox_xxx_itemDestroyed_4E1650(a1 int32, a2 *uint32, a3, a4 uint16) int32 {
	p := unsafe.Pointer(a2)
	res := int32(uint32(uintptr(unsafe.Pointer(AsObjectP(p).HealthData))))
	if res != 0 {
		if nox_common_gameFlags_check_40A5C0(2048) {
			return nox_xxx_itemReportHealth_4D87A0(a1, (*nox_object_t)(p))
		}
		maxHP := uint16(AsObjectP(p).HealthData.Max)
		v5 := sub_57B190(a3, maxHP)
		res = sub_57B190(a4, maxHP)
		if v5 != res {
			res = nox_xxx_itemReportHealth_4D87A0(a1, (*nox_object_t)(p))
		}
	}
	return res
}

func nox_xxx_collideReflect_57B810(a1 *float32, a2 int32) int32 {
	p1 := (*types.Pointf)(unsafe.Pointer(a1))
	p2 := (*types.Pointf)(intPtr(a2))
	v3 := p2.X
	if float64(p1.Y*p1.X) <= 0.0 {
		v4 := p2.Y
		p2.Y = p2.X
		p2.X = v4
	} else {
		p2.X = -p2.Y
		p2.Y = -v3
	}
	return a2
}

func nox_xxx_map_57B850(a1 *float2, a2 *float32, a3 *float2) int32 {
	p1 := (*types.Pointf)(unsafe.Pointer(a1))
	sh := (*server.Shape)(unsafe.Pointer(a2))
	p3 := (*types.Pointf)(unsafe.Pointer(a3))
	f10 := p1.X
	f14 := p1.Y
	f30 := p3.X
	f34 := p3.Y
	v4 := sh.Box.LeftTop + f10
	v5 := sh.Box.LeftBottom + f14
	if float64(v5-v4+f30-f34)*0.70709997 < 0.0 &&
		float64(sh.Box.LeftTop2+f14-(sh.Box.LeftBottom2+f10)+f30-f34)*0.70709997 > 0.0 {
		v6 := sh.Box.RightTop + f10
		v7 := sh.Box.RightBottom + f14
		if float64(v7+v6-f30-f34)*0.70709997 > 0.0 &&
			float64(v5+v4-f30-f34)*0.70709997 < 0.0 {
			return 1
		}
	}
	return 0
}
