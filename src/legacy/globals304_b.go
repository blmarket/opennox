package legacy

/*
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_3.h"
#include "GAME5_2.h"
#include "client__draw__drawrays.h"
#include "client__draw__fx.h"
#include "client__gui__chathelp.h"
#include "client__gui__guicon.h"
#include "client__gui__guigen.h"
#include "client__gui__guimsg.h"
#include "client__gui__servopts__playrlst.h"
#include "client__network__inform.h"
#include "common__random.h"
#include "common__strman.h"

extern uint32_t dword_5d4594_1200832;
extern uint32_t dword_5d4594_1200776;
extern uint32_t dword_5d4594_1200796;
extern uint32_t dword_5d4594_1200768;
extern uint32_t dword_8531A0_2576;
extern uint32_t nox_server_sanctuaryHelp_54276;
extern unsigned int nox_player_netCode_85319C;

static wchar2_t* g304b_loadstr(const char* id, int line) {
	return nox_strman_loadString_40F1D0((char*)id, 0, "C:\\NoxPost\\src\\Client\\Network\\cdecode.c", line);
}
static int g304b_rand(int mn, int mx, int line) {
	return nox_common_randomIntMinMax_415FF0(mn, mx, "C:\\NoxPost\\src\\Client\\Network\\cdecode.c", line);
}
static int g304b_get_tt(const char* name) {
	return nox_xxx_getTTByNameSpriteMB_44CFC0((char*)name);
}
*/
import "C"
import (
	"encoding/binary"
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type deltaZEffect304b struct {
	Frame   uint32
	Field4  float32
	Field8  float32
	Field12 float32
}

var (
	_ = [1]struct{}{}[0-unsafe.Offsetof(deltaZEffect304b{}.Frame)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(deltaZEffect304b{}.Field4)]
	_ = [1]struct{}{}[8-unsafe.Offsetof(deltaZEffect304b{}.Field8)]
	_ = [1]struct{}{}[12-unsafe.Offsetof(deltaZEffect304b{}.Field12)]
)

func g304bLoadStr(id string, line C.int) *C.wchar2_t {
	cs, freeCs := alloc.CString(id)
	defer freeCs()
	return C.g304b_loadstr((*C.char)(unsafe.Pointer(cs)), line)
}

func g304bGetTT(name string) uint32 {
	cs, freeCs := alloc.CString(name)
	defer freeCs()
	return uint32(C.g304b_get_tt((*C.char)(unsafe.Pointer(cs))))
}

func cdecodePartB(a1, op C.int, data *C.uchar, sz C.int) (C.int, bool) {
	dp := unsafe.Pointer(data)
	end := uintptr(dp) + uintptr(sz)

	switch op {
	case 125, 140, 141, 142: // MSG_FX_PLASMA, LIGHTNING, ENERGY_BOLT, CHAIN_LIGHTNING_BOLT
		msg := unsafe.Slice((*byte)(dp), 9)
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_netDrawRays_49BDD0(data)
			var v379, v377 C.int2
			v379.field_0 = C.int(binary.LittleEndian.Uint16(msg[1:]))
			v379.field_4 = C.int(binary.LittleEndian.Uint16(msg[3:]))
			v377.field_0 = C.int(binary.LittleEndian.Uint16(msg[5:]))
			v377.field_4 = C.int(binary.LittleEndian.Uint16(msg[7:]))
			b0 := msg[0]
			if b0 == 140 || b0 == 142 {
				C.nox_xxx_makeLightningParticles_4999D0(C.int(C.dword_5d4594_1200776), &v379, &v377)
			} else if b0 == 125 {
				C.nox_xxx_drawEnergyBolt_499710(C.int(binary.LittleEndian.Uint16(msg[5:])), C.int(binary.LittleEndian.Uint16(msg[7:])), 10, C.int(C.dword_5d4594_1200776))
			}
		}
		return 9, true

	case 0x7E: // MSG_FX_SUMMON
		msg := unsafe.Slice((*byte)(dp), 12)
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_netHandleSummonPacket_4B7C40(
				C.short(binary.LittleEndian.Uint16(msg[5:])),
				(*C.ushort)(unsafe.Pointer(&msg[1])),
				C.uint16_t(binary.LittleEndian.Uint16(msg[7:])),
				C.uchar(msg[9]),
				C.short(binary.LittleEndian.Uint16(msg[10:])),
			)
		}
		return 12, true

	case 0x7F: // MSG_FX_SUMMON_CANCEL
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_4B7EE0(C.short(binary.LittleEndian.Uint16(msg[1:])))
		}
		return 3, true

	case 0x80: // MSG_FX_SHIELD
		msg := unsafe.Slice((*byte)(dp), 4)
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_fxShield_4B8090(C.uint(binary.LittleEndian.Uint16(msg[1:])), C.int(msg[3]))
		}
		return 4, true

	case 0x81: // MSG_FX_BLUE_SPARKS
		msg := unsafe.Slice((*byte)(dp), 5)
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_makePointFxCli_499610(C.int(C.dword_5d4594_1200776), 50, 1000, 30, C.int(int16(binary.LittleEndian.Uint16(msg[1:]))), C.int(int16(binary.LittleEndian.Uint16(msg[3:]))))
		}
		return 5, true

	case 0x82: // MSG_FX_YELLOW_SPARKS
		msg := unsafe.Slice((*byte)(dp), 5)
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_makePointFxCli_499610(C.int(memmap.Int32(0x5D4594, 1200780)), 25, 500, 25, C.int(int16(binary.LittleEndian.Uint16(msg[1:]))), C.int(int16(binary.LittleEndian.Uint16(msg[3:]))))
		}
		return 5, true

	case 0x83: // MSG_FX_CYAN_SPARKS
		msg := unsafe.Slice((*byte)(dp), 5)
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_makePointFxCli_499610(C.int(memmap.Int32(0x5D4594, 1200784)), 25, 500, 25, C.int(int16(binary.LittleEndian.Uint16(msg[1:]))), C.int(int16(binary.LittleEndian.Uint16(msg[3:]))))
		}
		return 5, true

	case 0x84: // MSG_FX_VIOLET_SPARKS
		msg := unsafe.Slice((*byte)(dp), 5)
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_makePointFxCli_499610(C.int(C.dword_5d4594_1200796), 25, 500, 25, C.int(int16(binary.LittleEndian.Uint16(msg[1:]))), C.int(int16(binary.LittleEndian.Uint16(msg[3:]))))
		}
		return 5, true

	case 0x85, 0x86, 0x87, 0x88, 0x89, 0x8A, 0x8B, 0xA3:
		msg := unsafe.Slice((*byte)(dp), 5)
		if C.nox_client_isConnected_43C700() != 0 {
			spawnSimple := func(off uintptr, name string, yDelta int32) {
				tt := memmap.Uint32(0x5D4594, off)
				if tt == 0 {
					tt = g304bGetTT(name)
					*memmap.PtrUint32(0x5D4594, off) = tt
				}
				dr := C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(tt), C.int(int16(binary.LittleEndian.Uint16(msg[1:]))), C.int(int32(int16(binary.LittleEndian.Uint16(msg[3:])))+yDelta))
				if dr != nil {
					C.nox_xxx_sprite_45A110_drawable(dr)
				}
			}
			switch op {
			case 133:
				spawnSimple(1200872, "FireBoom", 0)
			case 134:
				spawnSimple(1200876, "MediumFireBoom", 0)
			case 135:
				spawnSimple(1200880, "CounterspellBoom", 0)
			case 136:
				spawnSimple(1200884, "ThinFireBoom", 0)
			case 137:
				spawnSimple(1200888, "TeleportPoof", 2)
			case 138:
				if memmap.Uint32(0x5D4594, 1200900) == 0 {
					*memmap.PtrUint32(0x5D4594, 1200900) = g304bGetTT("Smoke")
					*memmap.PtrUint32(0x5D4594, 1200896) = g304bGetTT("Puff")
				}
				v259 := C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(memmap.Int32(0x5D4594, 1200900)), C.int(int16(binary.LittleEndian.Uint16(msg[1:]))), C.int(int16(binary.LittleEndian.Uint16(msg[3:]))))
				if v259 != nil {
					AsDrawableP(unsafe.Pointer(v259)).ZVal = 20
					C.nox_xxx_sprite_45A110_drawable(v259)
				}
				for cnt := 0; cnt < 6; cnt++ {
					v341 := int32(int16(binary.LittleEndian.Uint16(msg[3:]))) + int32(C.g304b_rand(-15, 15, 5711))
					v261 := int32(C.g304b_rand(-15, 15, 5710))
					v262 := C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(memmap.Int32(0x5D4594, 1200896)), C.int(int32(int16(binary.LittleEndian.Uint16(msg[1:])))+v261), C.int(v341))
					if v262 != nil {
						AsDrawableP(unsafe.Pointer(v262)).ZVal = uint16(C.g304b_rand(5, 25, 5712))
						C.nox_xxx_sprite_45A110_drawable(v262)
					}
				}
			case 139:
				spawnSimple(1200892, "DamagePoof", 2)
			case 163:
				sname, freeSname := alloc.CString("ManaBombOutRadius")
				v340 := C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(sname)))
				freeSname()
				v252 := int32(C.nox_float2int(C.float(v340)))
				v253 := v252 >> 2
				for cnt := 0; cnt < 150; cnt++ {
					v254 := v253 + int32(C.g304b_rand(0, C.int(v252), 5536))
					if v254 > v252 {
						v254 = v252
					}
					v255 := int(C.g304b_rand(0, 255, 5541))
					x := int32(int16(binary.LittleEndian.Uint16(msg[1:]))) + v254*memmap.Int32(0x587000, uintptr(192088+8*v255))/16
					y := int32(int16(binary.LittleEndian.Uint16(msg[3:]))) + v254*memmap.Int32(0x587000, uintptr(192092+8*v255))/16
					v256 := C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(memmap.Int32(0x5D4594, 1200784)), C.int(x), C.int(y))
					if v256 != nil {
						vp := unsafe.Pointer(v256)
						AsDrawableP(vp).UnionEffect().Field_108 = uint32(AsDrawableP(vp).PosVec.X) << 12
						AsDrawableP(vp).UnionEffect().Field_109 = uint32(AsDrawableP(vp).PosVec.Y) << 12
						AsDrawableP(vp).Field_74_4 = 0
						AsDrawableP(vp).UnionEffect().Field_110 = 0
						AsDrawableP(vp).UnionEffect().Field_112 = uint32(C.gameFrame()) + uint32(C.g304b_rand(30, 40, 5562))
						AsDrawableP(vp).UnionEffect().Field_111 = uint32(C.gameFrame())
						AsDrawableP(vp).ZVal = 0
						AsDrawableP(vp).VelZ = int8(uint8(C.g304b_rand(4, 10, 5568)))
						C.nox_xxx_sprite_45A110_drawable(v256)
					}
				}
			}
		}
		return 5, true

	case 0x8F, 0x90, 0x91: // MSG_FX_DRAIN_MANA, CHARM, GREATER_HEAL
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_netDrawRays_49BDD0(data)
		}
		return 9, true

	case 0x93: // MSG_FX_SPARK_EXPLOSION
		msg := unsafe.Slice((*byte)(dp), 6)
		if memmap.Uint32(0x5D4594, 1200852) == 0 {
			*memmap.PtrUint32(0x5D4594, 1200852) = g304bGetTT("Spark")
			*memmap.PtrUint32(0x5D4594, 1200856) = g304bGetTT("MediumFireBoom")
			*memmap.PtrUint32(0x5D4594, 1197380) = g304bGetTT("FireBoom")
		}
		if C.nox_client_isConnected_43C700() == 0 {
			return 6, true
		}
		var v378 C.int2
		v378.field_0 = C.int(int16(binary.LittleEndian.Uint16(msg[1:])))
		v378.field_4 = C.int(int16(binary.LittleEndian.Uint16(msg[3:])))
		C.sub_49A150(&v378, C.int(memmap.Int32(0x5D4594, 1200852)), C.uchar(msg[5]))
		v235 := memmap.Uint32(0x5D4594, 1197380)
		if msg[5] <= 0xAA {
			v235 = memmap.Uint32(0x5D4594, 1200856)
		}
		dr := C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(v235), C.int(int16(binary.LittleEndian.Uint16(msg[1:]))), C.int(int16(binary.LittleEndian.Uint16(msg[3:]))))
		if dr != nil {
			C.nox_xxx_sprite_45A110_drawable(dr)
		}
		return 6, true

	case 0x95: // MSG_FX_SENTRY_RAY
		msg := unsafe.Slice((*byte)(dp), 9)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_4C5020(C.int(uintptr(dp)))
			if C.g304b_rand(0, 100, 4987) < 25 {
				dr0 := memmap.Uint32(0x852978, 8)
				if dr0 != 0 {
					p0 := intPtr(C.int(dr0))
					dx := int32(binary.LittleEndian.Uint16(msg[5:])) - int32(AsDrawableP(p0).PosVec.X)
					dy := int32(binary.LittleEndian.Uint16(msg[7:])) - int32(AsDrawableP(p0).PosVec.Y)
					v226 := int32(C.nox_double2int(C.double(math.Sqrt(float64(dx*dx + dy*dy)))))
					if v226 < 600 {
						C.nox_xxx_clientPlaySoundSpecial_452D80(297, C.int(100*(600-v226)/600))
					}
				}
			}
			if C.nox_xxx_checkGameFlagPause_413A50() == 0 {
				v227 := int32(binary.LittleEndian.Uint16(msg[5:])) - int32(binary.LittleEndian.Uint16(msg[1:]))
				v228 := int32(binary.LittleEndian.Uint16(msg[7:])) - int32(binary.LittleEndian.Uint16(msg[3:]))
				v229 := int32(C.nox_double2int(C.double(math.Sqrt(float64(v227*v227 + v228*v228)))))
				if v229 == 0 {
					v229 = 1
				}
				v230 := int32(binary.LittleEndian.Uint16(msg[5:])) - 4*v227/v229
				v231 := int32(binary.LittleEndian.Uint16(msg[7:])) - 4*v228/v229
				v362 := C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(C.dword_5d4594_1200796), C.int(v230), C.int(v231))
				if v362 != nil {
					vp := unsafe.Pointer(v362)
					AsDrawableP(vp).UnionEffect().Field_108 = uint32(v230 << 12)
					AsDrawableP(vp).UnionEffect().Field_109 = uint32(v231 << 12)
					AsDrawableP(vp).Field_74_4 = uint8(C.g304b_rand(0, 255, 5024))
					AsDrawableP(vp).UnionEffect().Field_110 = uint32(C.g304b_rand(1, 1500, 5027))
					AsDrawableP(vp).UnionEffect().Field_112 = uint32(C.gameFrame()) + uint32(C.g304b_rand(5, 20, 5030))
					AsDrawableP(vp).UnionEffect().Field_111 = uint32(C.gameFrame())
					AsDrawableP(vp).ZVal = 22
					AsDrawableP(vp).VelZ = int8(uint8(C.g304b_rand(-4, 4, 5037)))
					C.nox_xxx_sprite_45A110_drawable(v362)
				}
			}
		}
		return 9, true

	case 0x96: // MSG_FX_RICOCHET
		msg := unsafe.Slice((*byte)(dp), 5)
		if C.nox_client_isConnected_43C700() != 0 {
			if memmap.Uint32(0x5D4594, 1200860) == 0 {
				*memmap.PtrUint32(0x5D4594, 1200860) = g304bGetTT("BlueSpark")
			}
			for cnt := 0; cnt < 5; cnt++ {
				v240 := C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(memmap.Int32(0x5D4594, 1200860)), C.int(int16(binary.LittleEndian.Uint16(msg[1:]))), C.int(int16(binary.LittleEndian.Uint16(msg[3:]))))
				if v240 != nil {
					vp := unsafe.Pointer(v240)
					AsDrawableP(vp).UnionEffect().Field_108 = uint32(AsDrawableP(vp).PosVec.X) << 12
					AsDrawableP(vp).UnionEffect().Field_109 = uint32(AsDrawableP(vp).PosVec.Y) << 12
					AsDrawableP(vp).Field_74_4 = uint8(C.g304b_rand(0, 255, 5338))
					AsDrawableP(vp).UnionEffect().Field_110 = uint32(C.g304b_rand(1333, 4000, 5341))
					AsDrawableP(vp).UnionEffect().Field_112 = uint32(C.gameFrame()) + uint32(C.g304b_rand(5, 20, 5344))
					AsDrawableP(vp).UnionEffect().Field_111 = uint32(C.gameFrame())
					AsDrawableP(vp).ZVal = 20
					AsDrawableP(vp).VelZ = int8(uint8(C.g304b_rand(-5, 5, 5351)))
					C.nox_xxx_sprite_45A110_drawable(v240)
				}
			}
		}
		return 5, true

	case 0x98: // MSG_FX_GREEN_BOLT
		msg := unsafe.Slice((*byte)(dp), 11)
		if memmap.Uint32(0x5D4594, 1200844) == 0 {
			*memmap.PtrUint32(0x5D4594, 1200844) = g304bGetTT("GreenZap")
		}
		if C.nox_client_isConnected_43C700() != 0 {
			x0 := int32(binary.LittleEndian.Uint16(msg[1:]))
			y0 := int32(binary.LittleEndian.Uint16(msg[3:]))
			x1 := int32(binary.LittleEndian.Uint16(msg[5:]))
			y1 := int32(binary.LittleEndian.Uint16(msg[7:]))
			dr := C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(memmap.Int32(0x5D4594, 1200844)), C.int(x0+(x1-x0)/2), C.int(y0+(y1-y0)/2))
			fx := drawableEffectBytes(unsafe.Pointer(dr))
			fx[0] = 0
			binary.LittleEndian.PutUint32(fx[5:], binary.LittleEndian.Uint32(msg[1:]))
			binary.LittleEndian.PutUint32(fx[9:], binary.LittleEndian.Uint32(msg[5:]))
			binary.LittleEndian.PutUint32(fx[1:], uint32(binary.LittleEndian.Uint16(msg[9:])))
		}
		return 11, true

	case 0x9A: // MSG_FX_WHITE_FLASH
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx____setargv_11_473920()
		}
		return 5, true

	case 0x9B, 0x9C, 0x9D: // MSG_FX_GENERATING_MAP, ASSEMBLING_MAP, POPULATING_MAP
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_mapGenClientText_4A9D00(data)
		}
		return 3, true

	case 0x9E: // MSG_FX_DURATION_SPELL
		msg := unsafe.Slice((*byte)(dp), 2)
		subOp := msg[1]
		switch {
		case subOp >= 1 && subOp <= 7:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_xxx_clientAddRayEffect_49C160(C.int(uintptr(dp)))
			}
			return 7, true
		case subOp >= 8 && subOp <= 14:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_xxx_clientRemoveRayEffect_49C450(C.int(uintptr(dp)))
			}
			return 7, true
		default:
			return -1, true
		}

	case 0x9F: // MSG_FX_DELTAZ_SPELL_START
		msg := unsafe.Slice((*byte)(dp), 6)
		v298 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v298))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v298))
			}
			if v5 != nil {
				fx := (*deltaZEffect304b)(unsafe.Pointer(&asDrawable(v5).Union))
				fx.Frame = uint32(C.gameFrame())
				fx.Field8 = float32(int8(msg[4]))
				fx.Field4 = float32(msg[3])
				fx.Field12 = float32(msg[5])
			}
		}
		return 6, true

	case 0xA0: // MSG_FX_TURN_UNDEAD
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_fxDrawTurnUndead_499880((*C.short)(unsafe.Pointer(&unsafe.Slice((*byte)(dp), 5)[1])))
		}
		return 5, true

	case 0xA1: // MSG_FX_ARROW_TRAP
		msg := unsafe.Slice((*byte)(dp), 6)
		if C.nox_client_isConnected_43C700() == 0 {
			return 6, true
		}
		if memmap.Uint32(0x5D4594, 1200864) == 0 {
			*memmap.PtrUint32(0x5D4594, 1200864) = g304bGetTT("ArrowTrap1Smoke")
			*memmap.PtrUint32(0x5D4594, 1200868) = g304bGetTT("ArrowTrap2Smoke")
		}
		v251 := int32(int16(binary.LittleEndian.Uint16(msg[1:])))
		v339 := int32(int16(binary.LittleEndian.Uint16(msg[3:])))
		var dr *C.nox_drawable
		if msg[5] == 1 {
			dr = C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(memmap.Int32(0x5D4594, 1200864)), C.int(v251+15), C.int(v339))
		} else {
			dr = C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(memmap.Int32(0x5D4594, 1200868)), C.int(v251-3), C.int(v339))
		}
		if dr != nil {
			C.nox_xxx_sprite_45A110_drawable(dr)
		}
		return 6, true

	case 0xA2: // MSG_FX_VAMPIRISM
		msg := unsafe.Slice((*byte)(dp), 11)
		if C.nox_client_isConnected_43C700() != 0 {
			if memmap.Uint32(0x5D4594, 1200848) == 0 {
				*memmap.PtrUint32(0x5D4594, 1200848) = g304bGetTT("HealOrb")
			}
			v221 := uint32(binary.LittleEndian.Uint16(msg[9:]))
			var v222 int32
			if int32(v221&0xFFFC) <= 28 {
				v222 = int32(v221 >> 2)
			} else {
				v222 = 7
			}
			for cnt := v222 + 1; cnt > 0; cnt-- {
				v323 := C.char(C.g304b_rand(6, 12, 4957))
				v318 := C.g304b_rand(-20, 20, 4961)
				v224 := C.g304b_rand(-20, 20, 4960)
				C.sub_499490(C.int(memmap.Int32(0x5D4594, 1200848)), (*C.uint16_t)(unsafe.Pointer(&msg[1])), v224, v318, v323, 0)
			}
		}
		return 11, true

	case 0xA4: // MSG_UPDATE_STREAM
		pos, freePos := alloc.New(image.Point{})
		defer freePos()
		rem := int(end - uintptr(dp))
		buf := unsafe.Slice((*byte)(dp), rem)
		n := C.nox_xxx_netCliProcUpdateStream_494A60((*C.uchar)(unsafe.Pointer(&buf[1])), a1, (*C.uint32_t)(unsafe.Pointer(pos)))
		off := int(n) + 1
		if off >= rem {
			return 0, true
		}
		var v5 int32
		for {
			v5 = int32(uintptr(unsafe.Pointer(C.nox_xxx_netCliUpdateStream2_494C30((*C.uchar)(unsafe.Pointer(&buf[off])), a1, (*C.int)(unsafe.Pointer(pos))))))
			if v5 <= 0 {
				break
			}
			off += int(v5)
			if off >= rem {
				return 0, true
			}
		}
		if v5 < 0 {
			v5 = -v5
		}
		return C.int(off + int(v5)), true

	case 0xA6, 0xA7: // MSG_AUDIO_EVENT, MSG_AUDIO_PLAYER_EVENT
		msg := unsafe.Slice((*byte)(dp), 4)
		if C.nox_client_isConnected_43C700() != 0 {
			v338 := C.int(int8(msg[1]))
			v321 := C.int((binary.LittleEndian.Uint16(msg[2:]) >> 9) & 0x7E)
			v317 := C.int(binary.LittleEndian.Uint16(msg[2:]) & 0x3FF)
			if int8(msg[0]) == -89 {
				C.sub_452E10(v317, v321, v338)
				return 4, true
			}
			C.sub_452DC0(v317, v321, v338)
		}
		return 4, true

	case 169: // MSG_INFORM
		return C.nox_client_handlePacketInform_4C9BF0(C.int(uintptr(dp))), true

	case 171: // MSG_IMPORTANT_ACK
		msg := unsafe.Slice((*byte)(dp), 5)
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_net_importantACK_4E55A0(a1, C.int(binary.LittleEndian.Uint32(msg[1:])))
		}
		return 5, true

	case 0xAE: // MSG_OUTGOING_CLIENT
		return 3, true

	case 0xAF: // MSG_GAME_SETTINGS
		msg := unsafe.Slice((*byte)(dp), 20)
		C.dword_5d4594_1200768 = 0
		v34 := binary.LittleEndian.Uint32(msg[1:])
		if uint32(C.nox_xxx_get3512_40A350()) < v34 {
			C.nox_xxx_set3512_40A340(C.int(v34))
			C.nox_common_gameFlags_check_40A5C0(1024)
			v355 := bool(C.nox_common_gameFlags_check_40A5C0(32))
			v360 := bool(C.nox_common_gameFlags_check_40A5C0(32))
			v363 := bool(C.nox_common_gameFlags_check_40A5C0(4096))
			if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
				C.nox_common_gameFlags_unset_40A540(524272)
				C.nox_xxx_setGameFlags_40A4D0(C.uint(binary.LittleEndian.Uint32(msg[9:])))
				C.sub_409E40(C.int(binary.LittleEndian.Uint32(msg[13:])))
				C.nox_client_setVersion_409AE0(C.uint(binary.LittleEndian.Uint32(msg[5:])))
				C.nox_xxx_servSetPlrLimit_409F80(C.int(msg[17]))
				v35 := unsafe.Pointer(C.nox_xxx_cliGamedataGet_416590(0))
				s35 := (*server.Settings2)(v35)
				if s35.Field56 != msg[19] || s35.Field54 != uint16(msg[18]) {
					C.dword_5d4594_1200768 = 1
				}
				s35.Field54 = uint16(msg[18])
				s35.Field56 = msg[19]
				if int8(msg[9]) >= 0 {
					s35.Field52 = binary.LittleEndian.Uint16(msg[9:])
					C.strcpy((*C.char)(v35), C.nox_xxx_mapGetMapName_409B40())
				}
				if v355 || !bool(C.nox_common_gameFlags_check_40A5C0(32)) {
					if !bool(C.nox_common_gameFlags_check_40A5C0(32)) {
						C.sub_455C10()
					}
				} else {
					C.sub_455A50(2)
				}
				if v360 || !bool(C.nox_common_gameFlags_check_40A5C0(64)) {
					if !bool(C.nox_common_gameFlags_check_40A5C0(64)) {
						C.sub_456050()
					}
				} else {
					C.sub_455F60()
				}
				if v363 && !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
					for j := C.nox_common_playerInfoGetFirst_416EA0(); j != nil; j = C.nox_common_playerInfoGetNext_416EE0(j) {
						C.nox_xxx_cliPlayerRespawn_417680(C.int(uintptr(unsafe.Pointer(j))), -1)
					}
				}
				if !bool(C.nox_common_gameFlags_check_40A5C0(0x20000)) && C.nox_xxx_gameGetPlayState_4356B0() == 3 {
					C.nox_game_exit_xxx2()
				}
			}
		}
		return 20, true

	case 0xB0: // MSG_GAME_SETTINGS_2
		msg := unsafe.Slice((*byte)(dp), 49)
		if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			v37 := unsafe.Pointer(C.nox_xxx_cliGamedataGet_416590(0))
			s37 := (*server.Settings2)(v37)
			C.strncpy((*C.char)(unsafe.Pointer(&s37.Field0[9])), (*C.char)(unsafe.Pointer(&msg[1])), 0xF)
			if C.memcmp(memmap.PtrOff(0x5D4594, 1200732), unsafe.Pointer(&msg[17]), 0x14) != 0 {
				C.dword_5d4594_1200768 = 1
			}
			if memmap.Uint32(0x5D4594, 1200752) != binary.LittleEndian.Uint32(msg[37:]) ||
				memmap.Uint32(0x5D4594, 1200756) != binary.LittleEndian.Uint32(msg[41:]) {
				C.dword_5d4594_1200768 = 1
			}
			alloc.Memcpy(unsafe.Pointer(&s37.Field24), unsafe.Pointer(&msg[17]), 0x14)
			C.sub_4540E0(C.int(uintptr(unsafe.Pointer(&s37.Field24))))
			copy(s37.Field44[:], msg[37:41])
			s37.Field48 = binary.LittleEndian.Uint32(msg[41:])
			if binary.LittleEndian.Uint32(msg[45:]) != 0 {
				C.sub_40A1F0(1)
				C.sub_40A310(C.int(binary.LittleEndian.Uint32(msg[45:])))
			} else {
				C.sub_40A1F0(0)
			}
			alloc.Memcpy(memmap.PtrOff(0x5D4594, 1200708), v37, 0x3A)
			if C.nox_client_isConnected_43C700() != 0 && C.dword_5d4594_1200768 != 0 {
				v38 := g304bLoadStr("OptionsChanged", 1429)
				C.nox_xxx_printCentered_445490(v38)
				C.nox_xxx_clientPlaySoundSpecial_452D80(310, 100)
			}
		}
		return 49, true

	case 0xB1: // MSG_UPDATE_GUI_GAME_SETTINGS
		msg := unsafe.Slice((*byte)(dp), 0x3A+2)
		v39 := unsafe.Pointer(C.nox_xxx_cliGamedataGet_416590(C.int(msg[1])))
		v40 := uint8((*server.Settings2)(v39).Field52)
		v4b := msg[54]
		alloc.Memcpy(v39, unsafe.Pointer(&msg[2]), 0x3A)
		if ((v40 >> 5) & 1) != ((v4b >> 5) & 1) {
			C.sub_4573A0()
		}
		if C.sub_4169C0() == 0 {
			if C.sub_459DA0() == 0 {
				if msg[1] == 1 {
					C.sub_4165F0(1, 0)
				}
				if bool(C.nox_common_gameFlags_check_40A5C0(128)) {
					if C.dword_5d4594_1200832 != 0 {
						v330 := intPtr(C.int(C.dword_8531A0_2576 + 4704))
						v41 := g304bLoadStr("NameChange", 1470)
						v401, free401 := newMessageText()
						defer free401()
						g304b_swprintf1(&v401[0], v41, v330)
						C.nox_xxx_printCentered_445490(&v401[0])
						C.dword_5d4594_1200832 = 0
					}
					if C.nox_server_sanctuaryHelp_54276 != 0 {
						C.nox_xxx_cliShowHelpGui_49C560()
					}
				}
			}
			C.nox_xxx_cliSetSettingsAcquired_4169D0(1)
		}
		C.sub_459C30()
		return 60, true

	case 0xB2: // MSG_DOOR_ANGLE
		msg := unsafe.Slice((*byte)(dp), 4)
		v19 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v19))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v19))
			}
			if v5 != nil {
				AsDrawableP(unsafe.Pointer(v5)).Field_74_4 = msg[3]
			}
		}
		return 4, true

	case 0xB3: // MSG_OBELISK_CHARGE
		msg := unsafe.Slice((*byte)(dp), 4)
		v21 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v21))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v21))
			}
			if v5 != nil {
				v22 := unsafe.Pointer(v5)
				C.nox_xxx_spriteSetActiveMB_45A990_drawable(C.int(uintptr(v22)))
				v328 := float32(16 * int32(msg[3]) / 10)
				C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(uintptr(v22)+136), C.float(v328))
				C.nox_xxx_spriteSetFrameMB_45AB80(C.int(uintptr(unsafe.Pointer(v5))), C.int(8*int32(msg[3])/50))
				if AsDrawableP(v22).AnimFrameSlave == 8 {
					AsDrawableP(v22).AnimFrameSlave = 7
				}
			}
		}
		return 4, true

	case 0xB4: // MSG_PENTAGRAM_ACTIVATE
		msg := unsafe.Slice((*byte)(dp), 4)
		v25 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v25))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v25))
			}
			if v5 != nil {
				v26 := unsafe.Pointer(v5)
				if msg[3] != 0 {
					AsDrawableP(v26).ObjClass = object.Class(uint32(AsDrawableP(v26).ObjClass) | 0x80000)
					C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(uintptr(v26)+136), C.float(41.958))
				} else {
					AsDrawableP(v26).ObjClass = object.Class(uint32(AsDrawableP(v26).ObjClass) & 0xFFF7FFFF)
					C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(uintptr(v26)+136), 0)
				}
				C.nox_xxx_spriteSetFrameMB_45AB80(C.int(uintptr(unsafe.Pointer(v5))), C.int(msg[3]))
				AsDrawableP(v26).Field_72 = uint32(C.gameFrame())
			}
		}
		return 4, true

	case 0xB5: // MSG_CLIENT_PREDICT_LINEAR
		msg := unsafe.Slice((*byte)(dp), 14)
		if C.nox_client_isConnected_43C700() != 0 {
			v31 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
			v5 := C.nox_xxx_spriteCreate_48E970(C.int(binary.LittleEndian.Uint16(msg[3:])), C.ushort(v31), C.int(binary.LittleEndian.Uint16(msg[5:])), C.int(binary.LittleEndian.Uint16(msg[7:])))
			if v5 != nil {
				dr := AsDrawableP(unsafe.Pointer(v5))
				dr.Field_127 = (dr.Field_127 & 0xFFFF0000) | uint32(binary.LittleEndian.Uint16(msg[9:]))
				dr.Field_117 = math.Float32bits(float32(float64(int8(msg[12])) * 0.0625))
				dr.Field_118 = math.Float32bits(float32(float64(int8(msg[13])) * 0.0625))
				dr.Field_119 = math.Float32bits(float32(float64(int8(msg[11])) * 0.0625))
				dr.AnimStart = uint32(C.gameFrame())
				dr.Field_81 = uint32(binary.LittleEndian.Uint16(msg[5:]))
				dr.Field_115 = unsafe.Pointer(C.nox_xxx_sprite_4CA540)
				dr.Field_82 = uint32(binary.LittleEndian.Uint16(msg[7:]))
				C.nox_xxx_spriteToList_49BC80_drawable(v5)
			}
		}
		return 14, true

	case 0xBD: // MSG_SYSOP_RESULT
		msg := unsafe.Slice((*byte)(dp), 2)
		if C.nox_client_isConnected_43C700() != 0 {
			var v290 *C.wchar2_t
			if msg[1] == 1 {
				v290 = g304bLoadStr("sysopAccess", 6351)
			} else {
				v290 = g304bLoadStr("invalidPass", 6356)
			}
			g304b_console_print(C.NOX_CONSOLE_RED, v290)
		}
		return 2, true

	case 0xC3: // MSG_PLAYER_OBJ
		msg := unsafe.Slice((*byte)(dp), 12)
		C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ADDITIONAL_NETWORK_TEST)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		if binary.LittleEndian.Uint16(msg[3:]) != 0 || binary.LittleEndian.Uint16(msg[1:]) != 0 {
			v27 := C.nox_xxx_spriteCreate_48E970(C.int(binary.LittleEndian.Uint16(msg[3:])), C.ushort(binary.LittleEndian.Uint16(msg[1:])), C.int(binary.LittleEndian.Uint16(msg[5:])), C.int(binary.LittleEndian.Uint16(msg[7:])))
			if v27 != nil {
				vp := unsafe.Pointer(v27)
				AsDrawableP(vp).Field_72 = uint32(C.gameFrame())
				C.nox_xxx_spriteSetFrameMB_45AB80(C.int(uintptr(vp)), C.int(msg[10]))
				v28 := (msg[9] >> 4) & 7
				AsDrawableP(vp).AnimDir = v28
				if v28 > 3 {
					AsDrawableP(vp).AnimDir = v28 + 1
				}
				if AsDrawableP(vp).AnimInd != uint32(msg[11]) {
					AsDrawableP(vp).AnimStart = uint32(C.gameFrame())
					AsDrawableP(vp).AnimInd = uint32(msg[11])
				}
			}
			if uint32(binary.LittleEndian.Uint16(msg[1:])) == uint32(C.nox_player_netCode_85319C) && bool(C.sub_416120(8)) {
				C.nox_xxx_cliUpdateCameraPos_435600(C.int(binary.LittleEndian.Uint16(msg[5:])), C.int(binary.LittleEndian.Uint16(msg[7:])))
			}
			return 12, true
		}
		C.nox_xxx_cliUpdateCameraPos_435600(C.int(binary.LittleEndian.Uint16(msg[5:])), C.int(binary.LittleEndian.Uint16(msg[7:])))
		C.nox_xxx_setKeybTimeout_4160D0(8)
		return 12, true

	case 0xC4: // MSG_TEAM_MSG
		msg := unsafe.Slice((*byte)(dp), 18)
		switch msg[1] {
		case 0:
			nchars := int(msg[15])
			if C.nox_client_isConnected_43C700() != 0 {
				v386, free386 := newMessageText()
				defer free386()
				v386.setTeamName(unsafe.Slice((*byte)(dp), 18+2*nchars)[18:])
				if msg[17] != 0 {
					v271 := C.nox_server_teamTitle_418C20(C.int(msg[16]))
					g304b_swprintf0(&v386[0], v271)
				}
				v272 := C.nox_xxx_getTeamByID_418AB0(C.int(binary.LittleEndian.Uint32(msg[2:])))
				if v272 == nil {
					v272 = C.nox_xxx_teamCreate_4186D0(C.char(msg[2]))
				}
				if v272 != nil {
					p272 := unsafe.Pointer(v272)
					C.sub_418800((*C.wchar2_t)(p272), &v386[0], 0)
					C.sub_418830(C.int(uintptr(p272)), C.int(binary.LittleEndian.Uint32(msg[6:])))
					C.nox_xxx_netChangeTeamID_419090(C.int(uintptr(p272)), C.int(binary.LittleEndian.Uint32(msg[10:])))
					asTeamP(p272).ColorInd = server.TeamColor(msg[16])
					C.sub_457230(&v386[0])
					if (msg[14] & 1) != 0 {
						v273 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
						if v273 != nil {
							if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
								C.nox_xxx_createAtImpl_4191D0(C.uchar(uint8(asTeamP(p272).IDVal)), unsafe.Pointer(v273), 1, C.int(C.nox_player_netCode_85319C), 1)
								return C.int(2*int(msg[15]) + 18), true
							}
							C.sub_419900(C.int(uintptr(p272)), C.int(uintptr(unsafe.Pointer(v273))), C.short(C.nox_player_netCode_85319C))
						}
					}
				}
			}
			return C.int(2*int(msg[15]) + 18), true

		case 1:
			v275 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[6:])))
			if C.nox_client_isConnected_43C700() != 0 {
				var v5 *C.nox_drawable
				if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[6:]))) != 0 {
					v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v275))
				} else {
					v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v275))
				}
				if v5 == nil {
					v5 = C.nox_xxx_spriteCreate_48E970(C.int(binary.LittleEndian.Uint16(msg[8:])), C.ushort(v275), 0, 0)
				}
				if v5 != nil {
					v276 := unsafe.Pointer(&asDrawable(v5).TeamVal)
					v277 := C.nox_xxx_getTeamByID_418AB0(C.int(binary.LittleEndian.Uint32(msg[2:])))
					if v277 != nil {
						tid := uint8(asTeamP(unsafe.Pointer(v277)).IDVal)
						C.nox_xxx_createAtImpl_4191D0(C.uchar(tid), v276, 0, C.int(binary.LittleEndian.Uint16(msg[6:])), 0)
						C.sub_4571A0(C.int(binary.LittleEndian.Uint16(msg[6:])), C.int(tid))
					}
				}
			}
			return 10, true

		case 2:
			if C.nox_client_isConnected_43C700() != 0 {
				v5 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(binary.LittleEndian.Uint32(msg[2:])))
				if v5 != nil {
					C.nox_xxx_netChangeTeamMb_419570(unsafe.Pointer(v5), C.int(binary.LittleEndian.Uint32(msg[2:])))
					C.sub_4571A0(C.int(binary.LittleEndian.Uint32(msg[2:])), 0)
				}
			}
			return 6, true

		case 3:
			if C.nox_client_isConnected_43C700() != 0 {
				v278 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(binary.LittleEndian.Uint16(msg[6:])))
				if v278 != nil {
					v279 := C.nox_xxx_getTeamByID_418AB0(C.int(binary.LittleEndian.Uint32(msg[2:])))
					if v279 != nil {
						if C.sub_4196D0(unsafe.Pointer(v278), unsafe.Pointer(v279), C.int(binary.LittleEndian.Uint16(msg[6:])), 0) != 0 {
							C.sub_4571A0(C.int(binary.LittleEndian.Uint16(msg[6:])), C.int(uint8(asTeamP(unsafe.Pointer(v279)).IDVal)))
						}
					}
				}
			}
			return 10, true

		case 4:
			if C.nox_client_isConnected_43C700() != 0 {
				v5 := C.nox_xxx_getTeamByID_418AB0(C.int(binary.LittleEndian.Uint32(msg[2:])))
				if v5 != nil {
					C.nox_xxx_teamRenameMB_418CD0((*C.wchar2_t)(unsafe.Pointer(v5)), (*C.wchar2_t)(unsafe.Pointer(&unsafe.Slice((*byte)(dp), 46)[6])))
				}
			}
			return 46, true

		case 5:
			if C.nox_client_isConnected_43C700() != 0 {
				v5 := C.nox_xxx_getTeamByID_418AB0(C.int(binary.LittleEndian.Uint32(msg[2:])))
				if v5 != nil {
					C.sub_418D80(C.int(uintptr(unsafe.Pointer(v5))))
				}
			}
			return 6, true

		case 6:
			if C.nox_client_isConnected_43C700() != 0 {
				v5 := C.nox_xxx_getTeamByID_418AB0(C.int(binary.LittleEndian.Uint32(msg[2:])))
				if v5 != nil {
					v387, free387 := newMessageText()
					defer free387()
					C.nox_wcsncpy(&v387[0], (*C.wchar2_t)(unsafe.Pointer(v5)), 256)
					C.sub_418F20(v5, 0)
					C.sub_456EA0(&v387[0])
				}
			}
			return 6, true

		case 7:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_server_teamsZzz_419030(0)
				C.sub_456FA0()
			}
			return 2, true

		case 8:
			if C.nox_client_isConnected_43C700() != 0 {
				v5 := C.nox_xxx_getTeamByID_418AB0(C.int(binary.LittleEndian.Uint32(msg[2:])))
				if v5 != nil {
					C.nox_xxx_netChangeTeamID_419090(C.int(uintptr(unsafe.Pointer(v5))), C.int(binary.LittleEndian.Uint32(msg[6:])))
				}
			}
			return 10, true

		case 9:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_server_teamsResetYyy_417D00()
			}
			return 2, true

		case 0xC:
			if C.nox_client_isConnected_43C700() != 0 {
				v5 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[2:])))
				if v5 != nil {
					pl := AsPlayerP(unsafe.Pointer(v5))
					pl.Field2282 = (pl.Field2282 & 0xFF00) | uint16(msg[4])
				}
			}
			return 5, true
		}
		return -1, true
	}
	return 0, false
}

func g304b_swprintf0(dst *C.wchar2_t, fmt *C.wchar2_t) C.int {
	return C.int(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt)))
}

func g304b_swprintf1(dst *C.wchar2_t, fmt *C.wchar2_t, a1 unsafe.Pointer) C.int {
	return C.int(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1))
}

func g304b_console_print(col C.int, s *C.wchar2_t) {
	nox_gui_console_Printf_450C00(C.uchar(col), s)
}
