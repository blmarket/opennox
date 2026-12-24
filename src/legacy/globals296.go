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
extern uint32_t dword_5d4594_741648;
extern uint32_t dword_5d4594_741652;

static uint32_t c296_htonl(uint32_t v) {
	return htonl(v);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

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
