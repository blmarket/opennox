package legacy

/*
#ifdef _WIN32
#include <winsock.h>
#else
#include <arpa/inet.h>
#endif
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME5_2.h"
#include "common__crypt.h"
#include "server__script__script.h"

extern uint32_t dword_5d4594_741332;
extern uint32_t dword_5d4594_741356;
extern uint32_t dword_5d4594_741364;
extern uint32_t dword_5d4594_741648;
extern uint32_t dword_5d4594_741652;

static size_t c296_fread(void* p, size_t sz) {
	return nox_xxx_fileReadWrite_426AC0_file3_fread_impl((unsigned char*)p, sz, "globals296.go", 0);
}
static void c296_wallForeach_429450(void* a2) {
	nox_xxx_wallForeachFn_410640(sub_429450, a2);
}
static void c296_wallForeach_4294B0(void* a2) {
	nox_xxx_wallForeachFn_410640(sub_4294B0, a2);
}
static void c296_wallForeach_4296E0(void* a2) {
	nox_xxx_wallForeachFn_410640(nox_xxx_wall_4296E0, a2);
}
static void c296_wallForeach_429740(void* a2) {
	nox_xxx_wallForeachFn_410640(sub_429740, a2);
}
static void c296_wallForeach_429A00(void* a2) {
	nox_xxx_wallForeachFn_410640(sub_429A00, a2);
}
static void c296_wallForeach_429A60(void* a2) {
	nox_xxx_wallForeachFn_410640(sub_429A60, a2);
}
static void c296_wallForeach_42A0F0(void* a2) {
	nox_xxx_wallForeachFn_410640(sub_42A0F0, a2);
}
static uint32_t c296_htonl(uint32_t v) {
	return htonl(v);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_wallMath_427F30
func nox_xxx_wallMath_427F30(a1 *C.int2, a2 *C.int) C.int {
	v2 := int32(a1.field_0)
	if float64(v2) < 57.5 {
		return 0
	}
	v3 := int32(a1.field_4)
	if float64(v3) < 57.5 {
		return 0
	}
	if v2 > 5888 {
		return 0
	}
	if v3 > 5888 {
		return 0
	}
	arr := unsafe.Slice((*int32)(unsafe.Pointer(a2)), 8)
	v4 := v2 / 23
	v5 := v3 / 23
	v6 := arr[1] / 23
	v12 := arr[2] / 23
	v13 := arr[3] / 23
	v7 := arr[4] / 23
	v9 := arr[5] / 23
	if v5 < v6 || v5 > arr[7]/23 || v4 < v12 || v4 > v7 {
		return 0
	}
	var v10 int32
	if v5 > v13 {
		if v4 < v5+v12-v13 {
			return 0
		}
		v10 = arr[0] / 23
	} else {
		v10 = arr[0] / 23
		if v4 < v10+v6-v5 {
			return 0
		}
	}
	if v5 > v9 {
		if v4 > v7+v9-v5 {
			return 0
		}
	} else if v4 > v5+v10-v6 {
		return 0
	}
	return 1
}

//export sub_428220
func sub_428220(a1 *C.float2, a2 *C.float4) C.int {
	if float64(a1.field_0) >= float64(a2.field_0) &&
		float64(a1.field_0) <= float64(a2.field_8) &&
		float64(a1.field_4) >= float64(a2.field_4) &&
		float64(a1.field_4) <= float64(a2.field_C) {
		return 1
	}
	return 0
}

//export nox_shape_box_calc
func nox_shape_box_calc(s *C.nox_shape) {
	const mul float32 = 0.35354999
	px := float32(s.box_w) * mul
	py := float32(s.box_h) * mul

	v := float64(-px + py)
	s.box_left_top = C.float(v)
	s.box_left_top_2 = C.float(v)

	v = float64(-px - py)
	s.box_left_bottom = C.float(v)
	s.box_left_bottom_2 = C.float(v)

	v = float64(px + py)
	s.box_right_top = C.float(v)
	s.box_right_top_2 = C.float(v)

	v = float64(px - py)
	s.box_right_bottom = C.float(v)
	s.box_right_bottom_2 = C.float(v)
}

type reportName [10]C.char

func newReportNames(count C.size_t) []*reportName {
	names := unsafe.Slice((**reportName)(C.calloc(count, C.size_t(unsafe.Sizeof((*reportName)(nil))))), count)
	for i := range names {
		names[i] = nativeAlloc[reportName]()
	}
	return names
}

// The two WOL report formats share the string widths but use different
// headers and player columns. All column storage belongs to the C allocator.
type gameReport struct {
	_                          [6]byte
	Count                      int16
	MaxPlayers, ID, SKU, Style int32
	Clan, Teams, Tournament    byte
	_                          byte
	Duration, Limit, TimeLimit int32
	Restricted                 byte
	_                          [3]byte
	MinE, MaxE, MinP, MaxP     int32
	Video, Server              byte
	_                          [2]byte
	Spells                     [3]int32
	_                          [8]byte
	Weapons                    [3]byte
	_                          byte
	Armor, Staff               int32
	Scenario, Name             [256]C.char
	Names                      **reportName
	IP, Connection             *uint32
	Class, CMP                 *byte
	Durations                  *uint32
	PAR                        *byte
	Extra                      unsafe.Pointer
}

type scoreReport struct {
	Count                                                int16
	_                                                    [2]byte
	ID, SKU, Style                                       int32
	Tournament                                           byte
	_                                                    [3]byte
	Duration                                             int32
	Scenario, Name                                       [256]C.char
	Names                                                **reportName
	IP, CSTS, HSTS, MKLS, ANKS, GNDS, SECS, BPTS, Scores *uint32
	Class                                                *byte
}

type reportPlayer struct {
	Name           [12]C.char
	IP, Connection uint32
	Class, CMP     byte
	_              [2]byte
	Time           int32
	PAR            byte
	_              [3]byte
}

//export sub_4282F0
func sub_4282F0(a1 C.int, a2 C.int, a3 C.size_t) unsafe.Pointer {
	r := (*gameReport)(intPtr(a1))
	if r.Names != nil {
		for _, name := range unsafe.Slice(r.Names, uint32(C.dword_5d4594_741332)) {
			C.free(unsafe.Pointer(name))
		}
		C.free(unsafe.Pointer(r.Names))
	}
	C.free(unsafe.Pointer(r.IP))
	C.free(unsafe.Pointer(r.Connection))
	C.free(unsafe.Pointer(r.Class))
	C.free(unsafe.Pointer(r.CMP))
	C.free(unsafe.Pointer(r.Durations))
	C.free(unsafe.Pointer(r.PAR))
	names := newReportNames(a3)
	r.Names = unsafe.SliceData(names)
	r.IP = (*uint32)(C.calloc(a3, 4))
	r.Connection = (*uint32)(C.calloc(a3, 4))
	r.Class = (*byte)(C.calloc(a3, 1))
	r.CMP = (*byte)(C.calloc(a3, 1))
	r.Durations = (*uint32)(C.calloc(a3, 4))
	r.PAR = (*byte)(C.calloc(a3, 1))
	result := unsafe.Pointer(r.PAR)
	if a3 != 0 {
		players := unsafe.Slice((*reportPlayer)(intPtr(a2)), a3)
		for i := range players {
			pl := &players[i]
			C.strcpy(&names[i][0], &pl.Name[0])
			unsafe.Slice(r.IP, a3)[i] = pl.IP
			unsafe.Slice(r.Connection, a3)[i] = pl.Connection
			unsafe.Slice(r.Class, a3)[i] = pl.Class
			unsafe.Slice(r.CMP, a3)[i] = pl.CMP
			unsafe.Slice(r.PAR, a3)[i] = pl.PAR
			pl.Time = int32(C.time(nil)) - pl.Time
			unsafe.Slice(r.Durations, a3)[i] = uint32(pl.Time)
		}
		result = u32Ptr(uint32(a3))
	}
	r.Count = int16(a3)
	C.dword_5d4594_741332 = C.uint32_t(a3)
	return result
}

//export sub_4285C0
func sub_4285C0(a1 *C.short) *C.char {
	res := C.nox_xxx_player_4E3CE0()
	*a1 = C.short(res)
	cnt := int16(*a1)
	if cnt <= 0 {
		C.dword_5d4594_741332 = C.uint32_t(int32(cnt))
		return (*C.char)(intPtr(res))
	}
	r := (*scoreReport)(unsafe.Pointer(a1))
	n := C.size_t(cnt)
	names := newReportNames(n)
	r.Names = unsafe.SliceData(names)
	r.IP = (*uint32)(C.calloc(n, 4))
	r.Class = (*byte)(C.calloc(n, 1))
	r.CSTS = (*uint32)(C.calloc(n, 4))
	r.HSTS = (*uint32)(C.calloc(n, 4))
	r.MKLS = (*uint32)(C.calloc(n, 4))
	r.ANKS = (*uint32)(C.calloc(n, 4))
	r.GNDS = (*uint32)(C.calloc(n, 4))
	r.SECS = (*uint32)(C.calloc(n, 4))
	r.BPTS = (*uint32)(C.calloc(n, 4))
	r.Scores = (*uint32)(C.calloc(n, 4))
	v20 := 0
	v12 := C.nox_common_playerInfoGetFirst_416EA0()
	result := (*C.char)(unsafe.Pointer(v12))
	if v12 != nil {
		for v12 != nil {
			p12 := AsPlayerP(unsafe.Pointer(v12))
			if p12.Field4792 != 0 {
				C.strcpy(&names[v20][0], (*C.char)(unsafe.Pointer(&p12.Field2096Buf[0])))
				v13 := C.nox_xxx_net_getIP_554200(C.int(p12.PlayerInd) + 1)
				unsafe.Slice(r.IP, n)[v20] = uint32(C.c296_htonl(C.uint32_t(v13)))
				unsafe.Slice(r.Class, n)[v20] = byte(p12.Info().PlayerClass())
				unsafe.Slice(r.CSTS, n)[v20] = p12.Field4688
				unsafe.Slice(r.HSTS, n)[v20] = p12.Field4688
				unsafe.Slice(r.MKLS, n)[v20] = p12.Field4664
				unsafe.Slice(r.ANKS, n)[v20] = p12.Field4660
				unsafe.Slice(r.GNDS, n)[v20] = p12.Field4668
				unsafe.Slice(r.SECS, n)[v20] = p12.Field4672
				unsafe.Slice(r.BPTS, n)[v20] = p12.Field4684
				unsafe.Slice(r.Scores, n)[v20] = uint32(C.sub_4D6540(C.int(p12.PlayerInd)))
				v20++
			}
			v12 = C.nox_common_playerInfoGetNext_416EE0(v12)
		}
		result = (*C.char)(intPtr(C.int(int16(*a1))))
		C.dword_5d4594_741332 = C.uint32_t(int32(int16(*a1)))
	} else {
		C.dword_5d4594_741332 = C.uint32_t(int32(int16(*a1)))
	}
	return result
}

//export sub_428810
func sub_428810(a1 C.int, a2 C.int) C.int {
	v2 := C.sub_42ADA0(a1, a2, C.short(memmap.Int16(0x5D4594, 741308)), (*C.uint)(memmap.PtrOff(0x5D4594, 741312)))
	v3 := C.sub_42A8B0((*C.uint8_t)(unsafe.Pointer(v2)), (*C.int)(memmap.PtrOff(0x5D4594, 741312)))
	C.free(unsafe.Pointer(v2))
	var v6 [72]C.char
	a2v := a2
	if C.sub_420360(&v6[0], (*C.uint16_t)(unsafe.Pointer(&a2v))) != 0 {
		C.abort()
	}
	C.free(unsafe.Pointer(v3))
	return 1
}

//export sub_428890
func sub_428890(a1 *C.short) C.int {
	v1 := C.sub_42B810(a1, (*C.uint)(memmap.PtrOff(0x5D4594, 741300)))
	v2 := C.sub_42A8B0((*C.uint8_t)(unsafe.Pointer(v1)), (*C.int)(memmap.PtrOff(0x5D4594, 741300)))
	C.free(unsafe.Pointer(v1))
	var v5 [72]C.char
	a1v := a1
	if C.sub_420360(&v5[0], (*C.uint16_t)(unsafe.Pointer(&a1v))) != 0 {
		C.abort()
	}
	C.free(unsafe.Pointer(v2))
	return 1
}

//export nox_server_mapRWObjectTOC_428B30
func nox_server_mapRWObjectTOC_428B30() C.int {
	v11 := int32(1)
	C.c296_fread(unsafe.Pointer(&v11), 2)
	if int16(v11) > 1 {
		return 0
	}
	C.sub_42BFB0()
	if C.nox_crypt_IsReadOnly() != 0 {
		var v9, v10, v8 int32
		var v12 [256]C.char
		C.c296_fread(unsafe.Pointer(&v9), 2)
		for i := uint16(0); i < uint16(v9); i++ {
			C.c296_fread(unsafe.Pointer(&v10), 2)
			C.c296_fread(unsafe.Pointer(&v8), 1)
			n := uint8(v8)
			C.c296_fread(unsafe.Pointer(&v12[0]), C.size_t(n))
			v12[n] = 0
			var v7 uint16
			if !bool(C.nox_common_gameFlags_check_40A5C0(2)) || bool(C.nox_common_gameFlags_check_40A5C0(1)) {
				v7 = uint16(C.nox_xxx_getNameId_4E3AA0(&v12[0]))
			} else {
				v7 = uint16(C.nox_xxx_getTTByNameSpriteMB_44CFC0(&v12[0]))
			}
			C.sub_42C310(C.int(v7), C.ushort(v10))
		}
		return 1
	}
	C.sub_42BFE0()
	v9 := int32(uint16(C.sub_42C300()))
	C.c296_fread(unsafe.Pointer(&v9), 2)
	if C.nox_xxx_unitDefGetCount_4E3AC0() == 0 {
		return 1
	}
	v2 := uint16(0)
	v3 := int32(0)
	for {
		v4 := uint16(C.sub_42C2E0(C.int(v3)))
		v10 := int32(v4)
		if v4 != 0 {
			C.c296_fread(unsafe.Pointer(&v10), 2)
			v5 := C.nox_xxx_getUnitNameByThingType_4E3A80(C.int(v3))
			v8 := int32(uint8(C.strlen(v5)))
			C.c296_fread(unsafe.Pointer(&v8), 1)
			C.c296_fread(unsafe.Pointer(v5), C.size_t(uint8(v8)))
		}
		v2++
		v3 = int32(v2)
		if uint32(v2) >= uint32(C.nox_xxx_unitDefGetCount_4E3AC0()) {
			break
		}
	}
	return 1
}

//export nox_server_mapRWPolygons_428CD0
func nox_server_mapRWPolygons_428CD0(a1 C.int) C.int {
	v30 := int32(0)
	if a1 != 0 {
		return 1
	}
	v26 := int32(4)
	C.c296_fread(unsafe.Pointer(&v26), 2)
	if int16(v26) > 4 {
		return 0
	}
	if C.nox_crypt_IsReadOnly() != 0 {
		var v25 uint32
		var v27, v31 int32
		var v29 [2]float32
		var v32 [12]byte
		C.c296_fread(unsafe.Pointer(&v25), 4)
		for v9 := uint32(1); v9 <= v25; v9++ {
			C.c296_fread(unsafe.Pointer(&a1), 4)
			C.c296_fread(unsafe.Pointer(&v29[0]), 8)
			if C.nox_xxx_polygonSetAngle_420D40(
				C.int(int32(math.Float32bits(v29[0]))),
				C.int(int32(math.Float32bits(v29[1]))),
				C.uint(v9),
				a1,
			) == nil {
				return 0
			}
			if int16(v26) < 3 {
				C.c296_fread(unsafe.Pointer(&v31), 4)
			}
		}
		C.c296_fread(unsafe.Pointer(&v25), 4)
		for v28 := uint32(1); v28 <= v25; v28++ {
			v10 := unsafe.Pointer(C.sub_421230())
			if v10 == nil {
				return 0
			}
			C.c296_fread(unsafe.Pointer(&v27), 1)
			n := uint8(v27)
			poly := (*mapPolygon)(v10)
			saved := (*savedName)(v10)
			if int(n) >= len(saved.Name) {
				return 0
			}
			C.c296_fread(unsafe.Pointer(&saved.Name[0]), C.size_t(n))
			saved.Name[n] = 0
			if int16(v26) < 3 {
				C.c296_fread(unsafe.Pointer(&v31), 4)
				C.c296_fread(unsafe.Pointer(&v32[0]), 0xC)
				saved.Values[0] = v32[0]
				saved.Values[1] = v32[4]
				saved.Values[2] = v32[8]
			} else {
				C.c296_fread(unsafe.Pointer(&a1), 1)
				saved.Values[0] = uint8(a1)
				C.c296_fread(unsafe.Pointer(&a1), 1)
				saved.Values[1] = uint8(a1)
				C.c296_fread(unsafe.Pointer(&a1), 1)
				saved.Values[2] = uint8(a1)
			}
			C.c296_fread(unsafe.Pointer(&poly.Region), 1)
			C.c296_fread(unsafe.Pointer(&poly.Count), 2)
			cnt := poly.Count
			v12 := C.calloc(C.size_t(cnt), 4)
			poly.Indices = (*uint32)(v12)
			if v12 == nil {
				return 0
			}
			C.c296_fread(v12, C.size_t(4*uint32(cnt)))
			C.sub_421040(C.int(uintptr(v10)))
			poly.updateBounds(polygonVertices()[:])
			if int16(v26) >= 2 {
				v22 := (*C.nox_polygon_scripts_t)(poly.Scripts)
				C.nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Pointer(&poly.Enter))), (*C.char)(unsafe.Pointer(v22)))
				var v23 *C.char
				if v22 != nil {
					v23 = &v22.field_128[0]
				}
				C.nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Pointer(&poly.Exit))), v23)
			}
			if int16(v26) >= 4 {
				v24 := unsafe.Pointer(&poly.Flags)
				C.c296_fread(v24, 4)
				if poly.Flags&1 != 0 {
					v30++
				}
			}
		}
		C.sub_4D72D0(C.int(v30))
		return 1
	}
	v25 := uint32(0)
	for i := C.nox_xxx_polygon_420CA0(); i != nil; v25++ {
		i = C.nox_xxx_polygon_420CD0((*C.uint32_t)(unsafe.Pointer(i)))
	}
	C.c296_fread(unsafe.Pointer(&v25), 4)
	v3 := C.nox_xxx_polygon_420CA0()
	for j := uint32(0); j < v25; j++ {
		C.c296_fread(unsafe.Pointer(v3), 4)
		C.c296_fread(unsafe.Pointer(&(*polygonVertex)(unsafe.Pointer(v3)).X), 8)
		v3 = C.nox_xxx_polygon_420CD0((*C.uint32_t)(unsafe.Pointer(v3)))
	}
	v25 = 0
	for k := C.nox_xxx_polygonGetNext_4210A0(); k != nil; v25++ {
		k = C.sub_4210E0(C.int(uintptr(unsafe.Pointer(k))))
	}
	C.c296_fread(unsafe.Pointer(&v25), 4)
	v6 := C.nox_xxx_polygonGetNext_4210A0()
	if v25 == 0 {
		return 1
	}
	var v27 int32
	for v28 := uint32(0); v28 < v25; v28++ {
		p6 := unsafe.Pointer(v6)
		poly := (*mapPolygon)(p6)
		saved := (*savedName)(p6)
		v7 := (*C.nox_polygon_scripts_t)(poly.Scripts)
		v27 = int32(uint8(C.strlen((*C.char)(unsafe.Pointer(&saved.Name[0])))))
		C.c296_fread(unsafe.Pointer(&v27), 1)
		C.c296_fread(unsafe.Pointer(&saved.Name[0]), C.size_t(uint8(v27)))
		a1 = C.int(saved.Values[0])
		C.c296_fread(unsafe.Pointer(&a1), 1)
		a1 = C.int(saved.Values[1])
		C.c296_fread(unsafe.Pointer(&a1), 1)
		a1 = C.int(saved.Values[2])
		C.c296_fread(unsafe.Pointer(&a1), 1)
		C.c296_fread(unsafe.Pointer(&poly.Region), 1)
		C.c296_fread(unsafe.Pointer(&poly.Count), 2)
		C.c296_fread(unsafe.Pointer(poly.Indices), C.size_t(4*uint32(poly.Count)))
		C.nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Pointer(&poly.Enter))), (*C.char)(unsafe.Pointer(v7)))
		var v8 *C.char
		if v7 != nil {
			v8 = &v7.field_128[0]
		}
		C.nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Pointer(&poly.Exit))), v8)
		C.c296_fread(unsafe.Pointer(&poly.Flags), 4)
		v6 = C.sub_4210E0(C.int(uintptr(p6)))
	}
	return 1
}

//export nox_server_mapRWWindowWalls_4292C0
func nox_server_mapRWWindowWalls_4292C0(a1 *C.uint32_t) C.int {
	v5 := int32(2)
	C.c296_fread(unsafe.Pointer(&v5), 2)
	if int16(v5) > 2 {
		return 0
	}
	if C.nox_crypt_IsReadOnly() != 0 {
		C.c296_fread(memmap.PtrOff(0x5D4594, 741336), 2)
		if memmap.Uint16(0x5D4594, 741336) > 0 {
			v2 := unsafe.Pointer(a1)
			v6 := int32(0)
			var v7 C.int2
			var v9 C.int4
			for {
				C.c296_fread(unsafe.Pointer(&v7), 8)
				if a1 != nil {
					v3 := unsafe.Pointer(C.nox_xxx_mapGetWallSize_426A70())
					C.sub_428170(unsafe.Pointer(a1), &v9)
					v7.field_0 += C.int(int32(v9.field_0)/23) - C.int(*(*uint32)(v3))
					v7.field_4 += C.int(int32(v9.field_4)/23) - C.int((*[2]uint32)(v3)[1])
				}
				if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
					v4 := C.nox_xxx_cliWallGet_5042F0(v7.field_0, v7.field_4)
					if v4 != nil {
						v2 = *(*unsafe.Pointer)(unsafe.Pointer(v4))
					}
				} else {
					v2 = unsafe.Pointer(C.nox_server_getWallAtGrid_410580(v7.field_0, v7.field_4))
				}
				if v2 != nil {
					(*[5]uint8)(v2)[4] = (*[5]uint8)(v2)[4] | 0x40
					if int16(v5) < 2 {
						(*[5]uint8)(v2)[2] = 0
					}
				}
				v6++
				if v6 >= int32(memmap.Int16(0x5D4594, 741336)) {
					break
				}
			}
		}
		return 1
	}
	*memmap.PtrUint16(0x5D4594, 741336) = 0
	C.c296_wallForeach_429450(unsafe.Pointer(a1))
	C.c296_fread(memmap.PtrOff(0x5D4594, 741336), 2)
	C.c296_wallForeach_4294B0(unsafe.Pointer(a1))
	return 1
}

//export sub_429450
func sub_429450(a1 *C.uint8_t, a2 *C.uint32_t) {
	p1 := unsafe.Pointer(a1)
	if a2 != nil {
		var v3 C.int2
		v3.field_0 = C.int(23 * int32(asWallP(p1).X5))
		v3.field_4 = C.int(23 * int32(asWallP(p1).Y6))
		if nox_xxx_wallMath_427F30(&v3, (*C.int)(unsafe.Pointer(a2))) == 0 {
			return
		}
	}
	if asWallP(p1).Flags4&0x40 != 0 {
		*memmap.PtrUint16(0x5D4594, 741336)++
	}
}

//export sub_4294B0
func sub_4294B0(a1 *C.uint8_t, a2 *C.uint32_t) {
	p1 := unsafe.Pointer(a1)
	var v4 C.int2
	if a2 != nil {
		v4.field_0 = C.int(23 * int32(asWallP(p1).X5))
		v4.field_4 = C.int(23 * int32(asWallP(p1).Y6))
		if nox_xxx_wallMath_427F30(&v4, (*C.int)(unsafe.Pointer(a2))) == 0 {
			return
		}
	}
	if asWallP(p1).Flags4&0x40 != 0 {
		v4.field_0 = C.int(asWallP(p1).X5)
		v4.field_4 = C.int(asWallP(p1).Y6)
		C.c296_fread(unsafe.Pointer(&v4), 8)
	}
}

//export nox_server_mapRWDestructableWalls_429530
func nox_server_mapRWDestructableWalls_429530(a1 *C.uint32_t) C.int {
	v5 := int32(1)
	C.c296_fread(unsafe.Pointer(&v5), 2)
	if int16(v5) > 1 {
		return 0
	}
	if C.nox_crypt_IsReadOnly() != 0 {
		C.c296_fread(memmap.PtrOff(0x5D4594, 741340), 2)
		if memmap.Uint16(0x5D4594, 741340) > 0 {
			v2 := unsafe.Pointer(a1)
			v6 := int32(0)
			var v7 C.int2
			var v9 C.int4
			for {
				C.c296_fread(unsafe.Pointer(&v7), 8)
				if a1 != nil {
					v3 := unsafe.Pointer(C.nox_xxx_mapGetWallSize_426A70())
					C.sub_428170(unsafe.Pointer(a1), &v9)
					v7.field_0 += C.int(int32(v9.field_0)/23) - C.int(*(*uint32)(v3))
					v7.field_4 += C.int(int32(v9.field_4)/23) - C.int((*[2]uint32)(v3)[1])
				}
				if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
					v4 := C.nox_xxx_cliWallGet_5042F0(v7.field_0, v7.field_4)
					if v4 != nil {
						v2 = *(*unsafe.Pointer)(unsafe.Pointer(v4))
					}
				} else {
					v2 = unsafe.Pointer(C.nox_server_getWallAtGrid_410580(v7.field_0, v7.field_4))
				}
				if v2 != nil {
					(*[5]uint8)(v2)[4] = (*[5]uint8)(v2)[4] | 8
					(*[6]uint16)(v2)[5] = memmap.Uint16(0x5D4594, 741344)
					*memmap.PtrUint32(0x5D4594, 741344)++
					if !bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
						C.nox_xxx_wallBreackableListAdd_410840(v2)
					}
				}
				v6++
				if v6 >= int32(memmap.Int16(0x5D4594, 741340)) {
					break
				}
			}
		}
		return 1
	}
	*memmap.PtrUint16(0x5D4594, 741340) = 0
	C.c296_wallForeach_4296E0(unsafe.Pointer(a1))
	C.c296_fread(memmap.PtrOff(0x5D4594, 741340), 2)
	C.c296_wallForeach_429740(unsafe.Pointer(a1))
	return 1
}

//export nox_xxx_wall_4296E0
func nox_xxx_wall_4296E0(a1 *C.uint8_t, a2 *C.uint32_t) {
	p1 := unsafe.Pointer(a1)
	if a2 != nil {
		var v3 C.int2
		v3.field_0 = C.int(23 * int32(asWallP(p1).X5))
		v3.field_4 = C.int(23 * int32(asWallP(p1).Y6))
		if nox_xxx_wallMath_427F30(&v3, (*C.int)(unsafe.Pointer(a2))) == 0 {
			return
		}
	}
	if asWallP(p1).Flags4&8 != 0 {
		*memmap.PtrUint16(0x5D4594, 741340)++
	}
}

//export sub_429740
func sub_429740(a1 *C.uint8_t, a2 *C.uint32_t) {
	p1 := unsafe.Pointer(a1)
	var v4 C.int2
	if a2 != nil {
		v4.field_0 = C.int(23 * int32(asWallP(p1).X5))
		v4.field_4 = C.int(23 * int32(asWallP(p1).Y6))
		if nox_xxx_wallMath_427F30(&v4, (*C.int)(unsafe.Pointer(a2))) == 0 {
			return
		}
	}
	if asWallP(p1).Flags4&8 != 0 {
		v4.field_0 = C.int(asWallP(p1).X5)
		v4.field_4 = C.int(asWallP(p1).Y6)
		C.c296_fread(unsafe.Pointer(&v4), 8)
	}
}

//export nox_server_mapRWSecretWalls_4297C0
func nox_server_mapRWSecretWalls_4297C0(a1 *C.uint32_t) C.int {
	v9 := int32(2)
	C.c296_fread(unsafe.Pointer(&v9), 2)
	if int16(v9) > 2 {
		return 0
	}
	if C.nox_crypt_IsReadOnly() == 0 {
		*memmap.PtrUint16(0x5D4594, 741348) = 0
		C.c296_wallForeach_429A00(unsafe.Pointer(a1))
		C.c296_fread(memmap.PtrOff(0x5D4594, 741348), 2)
		C.c296_wallForeach_429A60(unsafe.Pointer(a1))
		return 1
	}
	C.c296_fread(memmap.PtrOff(0x5D4594, 741348), 2)
	if memmap.Uint16(0x5D4594, 741348) == 0 {
		return 1
	}
	v10 := unsafe.Pointer(nil)
	v11 := int32(0)
	var v12 C.int4
	for {
		v2 := nativeAlloc[C.nox_wall_secret_t]()
		C.c296_fread(unsafe.Pointer(&v2.x), 8)
		C.c296_fread(unsafe.Pointer(&v2.delay), 4)
		C.c296_fread(unsafe.Pointer(&v2.flags), 1)
		v2.state = 0
		if int16(v9) >= 2 {
			C.c296_fread(unsafe.Pointer(&v2.state), 1)
			C.c296_fread(unsafe.Pointer(&v2.open), 1)
			C.c296_fread(unsafe.Pointer(&v2.timer), 4)
			C.c296_fread(unsafe.Pointer(&v2.field_28), 4)
		}
		if a1 != nil {
			v5 := unsafe.Pointer(C.nox_xxx_mapGetWallSize_426A70())
			C.sub_428170(unsafe.Pointer(a1), &v12)
			v2.x += C.int(int32(v12.field_0)/23) - C.int(*(*uint32)(v5))
			v2.y += C.int(int32(v12.field_4)/23) - C.int((*[2]uint32)(v5)[1])
		}
		var v7 unsafe.Pointer
		if !bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
			v10 = unsafe.Pointer(C.nox_server_getWallAtGrid_410580(C.int(v2.x), C.int(v2.y)))
			v7 = v10
		} else {
			v6 := C.nox_xxx_cliWallGet_5042F0(C.int(v2.x), C.int(v2.y))
			if v6 == nil {
				v7 = v10
			} else {
				v7 = *(*unsafe.Pointer)(unsafe.Pointer(v6))
				v10 = v7
			}
		}
		if v7 != nil {
			v8 := (*[5]uint8)(v7)[4]
			(*[8]uint32)(v7)[7] = uint32(uintptr(unsafe.Pointer(v2)))
			(*[5]uint8)(v7)[4] = v8 | 4
			(*[6]uint16)(v7)[5] = memmap.Uint16(0x5D4594, 741352)
			*memmap.PtrUint32(0x5D4594, 741352)++
			v2.wall = C.uint32_t(uintptr(v7))
			if v2.state == 0 {
				if v2.flags&8 != 0 {
					v2.field_28 = ^C.uint32_t(0)
					v2.state = 3
					v2.open = 23
				} else {
					v2.field_28 = 0
					v2.state = 1
					v2.open = 0
				}
			}
			if !bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
				C.nox_xxx_wallSecretBlock_410760(v2)
			}
		}
		v11++
		if v11 >= int32(memmap.Int16(0x5D4594, 741348)) {
			return 1
		}
	}
}

//export sub_429A00
func sub_429A00(a1 *C.uint8_t, a2 *C.uint32_t) {
	p1 := unsafe.Pointer(a1)
	if a2 != nil {
		var v3 C.int2
		v3.field_0 = C.int(23 * int32(asWallP(p1).X5))
		v3.field_4 = C.int(23 * int32(asWallP(p1).Y6))
		if nox_xxx_wallMath_427F30(&v3, (*C.int)(unsafe.Pointer(a2))) == 0 {
			return
		}
	}
	if asWallP(p1).Flags4&4 != 0 {
		*memmap.PtrUint16(0x5D4594, 741348)++
	}
}

//export sub_429A60
func sub_429A60(a1 C.int, a2 *C.uint32_t) {
	p1 := intPtr(a1)
	var v5 C.int2
	if a2 != nil {
		v5.field_0 = C.int(23 * int32(asWallP(p1).X5))
		v5.field_4 = C.int(23 * int32(asWallP(p1).Y6))
		if nox_xxx_wallMath_427F30(&v5, (*C.int)(unsafe.Pointer(a2))) == 0 {
			return
		}
	}
	if asWallP(p1).Flags4&4 != 0 {
		v4 := (*server.SecretWallData)(asWallP(p1).Data)
		v5.field_0 = C.int(asWallP(p1).X5)
		v5.field_4 = C.int(asWallP(p1).Y6)
		C.c296_fread(unsafe.Pointer(&v5), 8)
		C.c296_fread(unsafe.Pointer(&v4.Delay), 4)
		C.c296_fread(unsafe.Pointer(&v4.Flags), 1)
		C.c296_fread(unsafe.Pointer(&v4.State), 1)
		C.c296_fread(unsafe.Pointer(&v4.Progress), 1)
		C.c296_fread(unsafe.Pointer(&v4.Ticks), 4)
		C.c296_fread(unsafe.Pointer(&v4.Players), 4)
	}
}

//export nox_server_mapRWWallMap_429B20
func nox_server_mapRWWallMap_429B20(a1 *C.uint32_t) C.int {
	v31 := int32(C.nox_xxx_wallGet_426A30())
	if memmap.Uint8(0x5D4594, 741372) == 0 {
		cname := C.CString("MagicWallSystemUseOnly")
		*memmap.PtrUint8(0x5D4594, 741372) = uint8(C.nox_xxx_wallTileByName_410D60(cname))
		C.free(unsafe.Pointer(cname))
	}
	C.nox_xxx_wallSecretCounterClear_4297B0()
	C.nox_xxx_wallBreakableCounterClear_429520()
	v28 := int32(7)
	C.c296_fread(unsafe.Pointer(&v28), 2)
	if int16(v28) > 7 {
		return 0
	}
	if int16(v28) < 6 {
		return sub_42A150(C.short(v28), a1)
	}
	v2 := a1
	var v25, v27 int32
	var v33 C.int4
	if C.nox_crypt_IsReadOnly() == 0 {
		var v3, v5 int32
		if a1 != nil {
			C.sub_428170(unsafe.Pointer(a1), &v33)
			*memmap.PtrUint32(0x5D4594, 741360) = uint32(int32(v33.field_0) / 23)
			v3 = int32(v33.field_8) / 23
			C.dword_5d4594_741356 = C.uint32_t(v3)
			*memmap.PtrUint32(0x5D4594, 741368) = uint32(int32(v33.field_4) / 23)
			v5 = int32(v33.field_C) / 23
			C.dword_5d4594_741364 = C.uint32_t(v5)
		} else {
			*memmap.PtrUint32(0x5D4594, 741368) = 256
			*memmap.PtrUint32(0x5D4594, 741360) = 256
			C.dword_5d4594_741364 = 0
			C.dword_5d4594_741356 = 0
			C.c296_wallForeach_42A0F0(nil)
			v3 = int32(C.dword_5d4594_741356)
			v5 = int32(C.dword_5d4594_741364)
		}
		v25 = v3 - int32(memmap.Uint32(0x5D4594, 741360)) + 1
		v27 = v5 - int32(memmap.Uint32(0x5D4594, 741368)) + 1
	}
	C.c296_fread(memmap.PtrOff(0x5D4594, 741360), 4)
	C.c296_fread(memmap.PtrOff(0x5D4594, 741368), 4)
	C.c296_fread(unsafe.Pointer(&v25), 4)
	C.c296_fread(unsafe.Pointer(&v27), 4)
	v26 := int32(0)
	v29 := int32(0)
	if C.nox_crypt_IsReadOnly() != 0 {
		if v2 != nil {
			C.sub_428170(unsafe.Pointer(v2), &v33)
			v13 := int32(v33.field_0)/23 - int32(memmap.Uint32(0x5D4594, 741360))
			*memmap.PtrUint32(0x5D4594, 741360) = uint32(int32(v33.field_0) / 23)
			v29 = v13
			v14 := int32(v33.field_4)/23 - int32(memmap.Uint32(0x5D4594, 741368))
			*memmap.PtrUint32(0x5D4594, 741368) = uint32(int32(v33.field_4) / 23)
			v26 = v14
		}
		var v22 int8
		C.c296_fread(unsafe.Pointer(&v22), 1)
		v15 := v22
		if v22 == -1 {
			return 1
		}
		var v24 int32
		for {
			var ay byte
			C.c296_fread(unsafe.Pointer(&ay), 1)
			v30 := uint8(int8(v29) + v15)
			ay2 := uint8(int32(v26) + int32(ay))
			C.c296_fread(unsafe.Pointer(&v24), 1)
			v16 := uint8(v24) >> 7
			v24b := uint8(v24) & 0x7F
			var v17 unsafe.Pointer
			skipSet0 := false
			if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
				v17 = *(*unsafe.Pointer)(unsafe.Pointer(C.sub_504290(C.char(v30), C.char(ay2))))
			} else {
				v19 := unsafe.Pointer(C.nox_server_getWallAtGrid_410580(C.int(v30), C.int(ay2)))
				v17 = v19
				if v19 != nil {
					if v31&1 != 0 {
						*(*uint8)(v19) = uint8(C.nox_xxx_wall_42A6C0(C.uchar(*(*uint8)(v19)), C.uchar(v24b)))
					} else {
						*(*uint8)(v19) = v24b
					}
					skipSet0 = true
				} else {
					v17 = unsafe.Pointer(C.nox_xxx_wallCreateAt_410250(C.int(v30), C.int(ay2)))
					if v17 == nil {
						return 0
					}
				}
			}
			if !skipSet0 {
				asWallP(v17).Dir0 = v24b
			}
			if v16 != 0 {
				asWallP(v17).Flags4 = asWallP(v17).Flags4 | 0x80
			}
			C.c296_fread(unsafe.Pointer(&asWallP(v17).Tile1), 1)
			C.c296_fread(unsafe.Pointer(&asWallP(v17).Field2), 1)
			if v31&1 != 0 && int32(asWallP(v17).Field2) >= int32(C.nox_xxx_mapWallMaxVariation_410DD0(C.int(asWallP(v17).Tile1), C.int(asWallP(v17).Dir0), 0)) {
				asWallP(v17).Field2 = 0
			}
			asWallP(v17).Health7 = uint8(C.nox_xxx_mapWallGetHpByTile_410E20(C.int(asWallP(v17).Tile1)))
			if uint16(v28) == 6 {
				C.c296_fread(unsafe.Pointer(&v24), 1)
				asWallP(v17).Field8 = 1
				asWallP(v17).Field12 = 0
			} else {
				C.c296_fread(unsafe.Pointer(&asWallP(v17).Field8), 1)
				C.c296_fread(unsafe.Pointer(&v24), 1)
				asWallP(v17).Field12 = uint32(uint8(v24))
			}
			C.c296_fread(unsafe.Pointer(&v22), 1)
			v15 = v22
			if v22 == -1 {
				return 1
			}
		}
	}
	v6 := int32(memmap.Uint32(0x5D4594, 741368))
	v26 = v6
	if v6 <= v6+v27 {
		v7 := v25
		v8 := int32(memmap.Uint32(0x5D4594, 741360))
		var v32 C.int2
		var v24 byte
		var v23 byte
		for {
			v9 := v8
			v29 = v8
			if v8 <= v8+v7 {
				for {
					v11 := unsafe.Pointer(C.nox_server_getWallAtGrid_410580(C.int(v9), C.int(v26)))
					if v11 != nil && asWallP(v11).Tile1 != memmap.Uint8(0x5D4594, 741372) {
						ok := true
						if v2 != nil {
							v32.field_0 = C.int(23 * int32(asWallP(v11).X5))
							v32.field_4 = C.int(23 * int32(asWallP(v11).Y6))
							ok = nox_xxx_wallMath_427F30(&v32, (*C.int)(unsafe.Pointer(v2))) != 0
						}
						if ok {
							C.c296_fread(unsafe.Pointer(&asWallP(v11).X5), 1)
							C.c296_fread(unsafe.Pointer(&asWallP(v11).Y6), 1)
							v24 = asWallP(v11).Dir0
							C.c296_fread(unsafe.Pointer(&v24), 1)
							C.c296_fread(unsafe.Pointer(&asWallP(v11).Tile1), 1)
							C.c296_fread(unsafe.Pointer(&asWallP(v11).Field2), 1)
							v32.field_0 = C.int(23*int32(asWallP(v11).X5) + 11)
							v32.field_4 = C.int(23*int32(asWallP(v11).Y6) + 11)
							v12 := unsafe.Pointer(C.nox_xxx_polygonIsPlayerInPolygon_4217B0(&v32, 0))
							if v12 == nil {
								v12 = unsafe.Pointer(C.sub_421990(&v32, 10.0, 0))
							}
							if v12 != nil {
								v23 = (*mapPolygon)(v12).Region
							} else {
								v23 = 100
							}
							C.c296_fread(unsafe.Pointer(&v23), 1)
							if bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) {
								v24 = 0
							} else {
								v24 = byte(asWallP(v11).Field12)
							}
							C.c296_fread(unsafe.Pointer(&v24), 1)
							v2 = a1
							v9 = v29
						}
					}
					v8 = int32(memmap.Uint32(0x5D4594, 741360))
					v7 = v25
					v9++
					v29 = v9
					if v9 > memmap.Int32(0x5D4594, 741360)+v25 {
						break
					}
				}
				v6 = int32(memmap.Uint32(0x5D4594, 741368))
			}
			v26++
			if v26 > v6+v27 {
				break
			}
		}
	}
	v22 := int8(-1)
	C.c296_fread(unsafe.Pointer(&v22), 1)
	return 1
}

//export sub_42A150
func sub_42A150(a1 C.short, a2 *C.uint32_t) C.int {
	v30 := int32(C.nox_xxx_wallGet_426A30())
	v3 := a2
	v4 := int32(0)
	var v28, v29 int32
	var v33 C.int4
	if C.nox_crypt_IsReadOnly() == 0 {
		var v5, v6 int32
		if a2 != nil {
			C.sub_428170(unsafe.Pointer(a2), &v33)
			*memmap.PtrUint32(0x5D4594, 741360) = uint32(int32(v33.field_0) / 23)
			v5 = int32(v33.field_8) / 23
			C.dword_5d4594_741356 = C.uint32_t(v5)
			*memmap.PtrUint32(0x5D4594, 741368) = uint32(int32(v33.field_4) / 23)
			v6 = int32(v33.field_C) / 23
			C.dword_5d4594_741364 = C.uint32_t(v6)
		} else {
			*memmap.PtrUint32(0x5D4594, 741368) = 256
			*memmap.PtrUint32(0x5D4594, 741360) = 256
			C.dword_5d4594_741364 = 0
			C.dword_5d4594_741356 = 0
			C.c296_wallForeach_42A0F0(nil)
			v5 = int32(C.dword_5d4594_741356)
			v6 = int32(C.dword_5d4594_741364)
		}
		v28 = v5 - int32(memmap.Uint32(0x5D4594, 741360)) + 1
		v29 = v6 - int32(memmap.Uint32(0x5D4594, 741368)) + 1
	}
	C.c296_fread(memmap.PtrOff(0x5D4594, 741360), 4)
	C.c296_fread(memmap.PtrOff(0x5D4594, 741368), 4)
	C.c296_fread(unsafe.Pointer(&v28), 4)
	C.c296_fread(unsafe.Pointer(&v29), 4)
	if C.nox_crypt_IsReadOnly() == 0 {
		v7 := int32(memmap.Uint32(0x5D4594, 741368))
		v8 := v7
		if v7 > v7+v29 {
			return 1
		}
		v9 := v28
		v10 := int32(memmap.Uint32(0x5D4594, 741360))
		var v32 C.int2
		var v27 byte
		var v26 byte
		for {
			v11 := v10
			if v10 <= v10+v9 {
				for {
					v13 := unsafe.Pointer(C.nox_server_getWallAtGrid_410580(C.int(v11), C.int(v8)))
					if v3 != nil {
						if v13 == nil {
							v27 = 0xFF
						} else {
							v32.field_0 = C.int(23 * int32(asWallP(v13).X5))
							v32.field_4 = C.int(23 * int32(asWallP(v13).Y6))
							if nox_xxx_wallMath_427F30(&v32, (*C.int)(unsafe.Pointer(v3))) == 0 {
								v13 = nil
								v27 = 0xFF
							} else {
								v27 = asWallP(v13).Dir0
							}
						}
					} else if v13 == nil {
						v27 = 0xFF
					} else {
						v27 = asWallP(v13).Dir0
					}
					C.c296_fread(unsafe.Pointer(&v27), 1)
					if v27 != 0xFF {
						C.c296_fread(unsafe.Pointer(&asWallP(v13).Tile1), 1)
						C.c296_fread(unsafe.Pointer(&asWallP(v13).Field2), 1)
						v32.field_0 = C.int(23*int32(asWallP(v13).X5) + 11)
						v32.field_4 = C.int(23*int32(asWallP(v13).Y6) + 11)
						v14 := unsafe.Pointer(C.nox_xxx_polygonIsPlayerInPolygon_4217B0(&v32, 0))
						if v14 == nil {
							v14 = unsafe.Pointer(C.sub_421990(&v32, 10.0, 0))
						}
						if v14 != nil {
							v26 = (*mapPolygon)(v14).Region
						} else {
							v26 = 1
						}
						C.c296_fread(unsafe.Pointer(&v26), 1)
						b12 := byte(asWallP(v13).Field12)
						C.c296_fread(unsafe.Pointer(&b12), 1)
					}
					v10 = int32(memmap.Uint32(0x5D4594, 741360))
					v9 = v28
					v11++
					if v11 > memmap.Int32(0x5D4594, 741360)+v28 {
						break
					}
				}
				v7 = int32(memmap.Uint32(0x5D4594, 741368))
			}
			v8++
			if v8 > v7+v29 {
				break
			}
		}
		return 1
	}
	if v3 != nil {
		C.sub_428170(unsafe.Pointer(v3), &v33)
		*memmap.PtrUint32(0x5D4594, 741360) = uint32(int32(v33.field_0) / 23)
		*memmap.PtrUint32(0x5D4594, 741368) = uint32(int32(v33.field_4) / 23)
	}
	v31 := int32(0)
	if v29 < 0 {
		return 1
	}
	v16 := v28
	var v27 byte
	for {
		v17 := int32(0)
		if v16 >= 0 {
			for {
				C.c296_fread(unsafe.Pointer(&v27), 1)
				if v27 != 0xFF {
					v18 := v27
					v27 &= 0x7F
					v19 := v18 >> 7
					var v21 unsafe.Pointer
					if !bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
						gx := v17 + int32(memmap.Uint32(0x5D4594, 741360))
						gy := v4 + int32(memmap.Uint32(0x5D4594, 741368))
						v22 := unsafe.Pointer(C.nox_server_getWallAtGrid_410580(C.int(gx), C.int(gy)))
						v21 = v22
						var v23 byte
						if v22 != nil {
							if v30&1 != 0 {
								v23 = uint8(C.nox_xxx_wall_42A6C0(C.uchar(*(*uint8)(v22)), C.uchar(v27)))
							} else {
								v23 = v27
							}
						} else {
							v21 = unsafe.Pointer(C.nox_xxx_wallCreateAt_410250(C.int(gx), C.int(gy)))
							if v21 == nil {
								return 0
							}
							v23 = v27
						}
						asWallP(v21).Dir0 = v23
					} else {
						v20 := C.sub_504290(C.char(v17+int32(memmap.Uint8(0x5D4594, 741360))), C.char(v4+int32(memmap.Uint8(0x5D4594, 741368))))
						v21 = *(*unsafe.Pointer)(unsafe.Pointer(v20))
						asWallP(v21).Dir0 = v27
					}
					if v19 != 0 {
						asWallP(v21).Flags4 = asWallP(v21).Flags4 | 0x80
					}
					v24 := int16(a1)
					if v24 < 2 {
						asWallP(v21).Tile1 = 0
						asWallP(v21).Health7 = uint8(C.nox_xxx_mapWallGetHpByTile_410E20(0))
						asWallP(v21).Field8 = 1
					} else {
						C.c296_fread(unsafe.Pointer(&asWallP(v21).Tile1), 1)
						if v24 >= 3 {
							C.c296_fread(unsafe.Pointer(&asWallP(v21).Field2), 1)
						} else {
							C.sub_42A650((*C.uchar)(v21))
						}
						if v30&1 != 0 && int32(asWallP(v21).Field2) >= int32(C.nox_xxx_mapWallMaxVariation_410DD0(C.int(asWallP(v21).Tile1), C.int(asWallP(v21).Dir0), 0)) {
							asWallP(v21).Field2 = 0
						}
						asWallP(v21).Health7 = uint8(C.nox_xxx_mapWallGetHpByTile_410E20(C.int(asWallP(v21).Tile1)))
						if v24 < 4 {
							asWallP(v21).Field8 = 1
						} else {
							C.c296_fread(unsafe.Pointer(&asWallP(v21).Field8), 1)
						}
						var a2b byte
						if v24 >= 5 {
							C.c296_fread(unsafe.Pointer(&a2b), 1)
						}
						v4 = v31
						asWallP(v21).Field12 = uint32(a2b)
					}
				}
				v16 = v28
				v17++
				if v17 > v28 {
					break
				}
			}
		}
		v4++
		v31 = v4
		if v4 > v29 {
			break
		}
	}
	return 1
}

//export sub_42A8B0
func sub_42A8B0(a1 *C.uint8_t, a2 *C.int) *C.uint16_t {
	var v10 C.nox_packet_t
	v2 := *a2
	v3 := (*C.uint8_t)(C.calloc(C.size_t(v2), 2))
	C.sub_42A970(a1, v3, a2)
	v4 := C.sub_42AC50(v3, (*C.size_t)(unsafe.Pointer(a2)))
	if v3 != nil {
		C.free(unsafe.Pointer(v3))
	}
	if v4 != nil {
		v6 := *a2
		v7 := nativeAlloc[C.nox_packet_field_t]()
		var v8 *C.nox_packet_field_t
		if v7 != nil {
			v8 = C.sub_42C910(v7, (*C.char)(memmap.PtrOff(0x587000, 71480)), unsafe.Pointer(v4), C.ushort(v6))
		}
		C.sub_42C360(&v10, v8)
		C.free(unsafe.Pointer(v4))
		v9 := C.sub_42C480(&v10, (*C.uint)(unsafe.Pointer(a2)))
		C.sub_42C330(&v10)
		return v9
	}
	C.sub_42C330(&v10)
	return nil
}

//export sub_42AAA0
func sub_42AAA0(a1 *C.int) C.double {
	if int32(*a1) < 0 || memmap.Uint32(0x5D4594, 741656) == 0 {
		*memmap.PtrUint32(0x5D4594, 741656) = 1
		v1 := int32(*a1)
		if v1 < 0 {
			v1 = -v1
		}
		v2 := int32(1)
		v3 := int32(21)
		v4 := (161803398 - v1) % 1000000000
		*memmap.PtrUint32(0x5D4594, 741604) = uint32(v4)
		for {
			off := uintptr(741384 + 4*(v3%55))
			*memmap.PtrUint32(0x5D4594, off) = uint32(v2)
			diff := v4 - v2
			if diff < 0 {
				diff += 0x3B9ACA00
			}
			v2 = diff
			v4 = int32(memmap.Uint32(0x5D4594, off))
			v3 += 21
			if v3 > 1134 {
				break
			}
		}
		for v5 := 4; v5 > 0; v5-- {
			v6 := int32(1)
			for off := uintptr(741388); off <= 741604; off += 4 {
				v8 := int32(memmap.Uint32(0x5D4594, off)) - int32(memmap.Uint32(0x5D4594, uintptr(741388+4*((v6+30)%55))))
				if v8 < 0 {
					v8 += 1000000000
				}
				*memmap.PtrUint32(0x5D4594, off) = uint32(v8)
				v6++
			}
		}
		C.dword_5d4594_741648 = 0
		C.dword_5d4594_741652 = 31
		*a1 = 1
	}
	C.dword_5d4594_741648++
	v9 := int32(C.dword_5d4594_741648)
	if v9 == 56 {
		v9 = 1
		C.dword_5d4594_741648 = 1
	}
	C.dword_5d4594_741652++
	v10 := int32(C.dword_5d4594_741652)
	if v10 == 56 {
		v10 = 1
		C.dword_5d4594_741652 = 1
	}
	v11 := int32(memmap.Uint32(0x5D4594, uintptr(741384+4*v9))) - int32(memmap.Uint32(0x5D4594, uintptr(741384+4*v10)))
	if v11 < 0 {
		v11 += 1000000000
	}
	*memmap.PtrUint32(0x5D4594, uintptr(741384+4*v9)) = uint32(v11)
	return C.double(float64(v11) * memmap.Float64(0x581450, 8368))
}

//export sub_42ABF0
func sub_42ABF0(a1 C.int, a2 C.int, a3 C.int) {
	if a3 > 0 {
		a3 = -a3
	}
	v3 := sub_42AAA0(&a3)
	dst := intPtr(a1)
	for i := int32(0); i < int32(a2); i++ {
		v5 := int32(float64(v3) * 255.0)
		if v5 < 0 {
			v5 = -v5
		}
		unsafe.Slice((*uint8)(dst), a2)[i] = uint8(v5)
		v3 = sub_42AAA0(&a3)
	}
}
