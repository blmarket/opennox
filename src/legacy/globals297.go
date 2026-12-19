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
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME5_2.h"
#include "client__draw__partscrn.h"
#include "client__shell__noxworld.h"
#include "client__shell__selchar.h"
#include "input_common.h"

extern void* dword_5d4594_805984;
extern void* nox_alloc_screenParticles_806044;
extern nox_screenParticle* nox_screenParticles_head;
extern nox_screenParticle* dword_5d4594_806052;
extern nox_gui_animation* nox_wnd_xxx_815040;
extern uint32_t nox_wol_wnd_gameList_815012;
extern uint32_t dword_5d4594_815016;
extern uint32_t dword_5d4594_815020;
extern uint32_t dword_5d4594_815024;
extern uint32_t dword_5d4594_815028;
extern uint32_t dword_5d4594_815032;
extern nox_window* dword_5d4594_815004;
extern uint32_t nox_wol_server_result_cnt_815088;
extern void* dword_5d4594_814624;
extern uint32_t nox_game_createOrJoin_815048;
extern int dword_587000_87412;
extern void* dword_5d4594_814984;
extern void* dword_5d4594_815000;
extern nox_window* nox_wol_wnd_world_814980;
extern uint32_t dword_5d4594_528252;
extern uint32_t dword_5d4594_528256;
extern uint32_t dword_5d4594_815052;

void sub_4706C0(int a1);

static uint32_t c297_htonl(uint32_t v) {
	return htonl(v);
}
static void c297_setScreenParticleDrawFnc(nox_screenParticle* p) {
	p->draw_fnc = nox_client_screenParticleDraw_489700;
}
static void c297_callScreenParticleDrawFnc(nox_draw_viewport_t* rdr, nox_screenParticle* p) {
	p->draw_fnc(rdr, p);
}
static void c297_callVoidFn(int (*fn)(void)) {
	fn();
}
static void c297_setGameListProcs() {
	nox_xxx_wndSetProc_46B2C0(*(int*)&nox_wol_wnd_gameList_815012, sub_439050);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&nox_wol_wnd_gameList_815012, sub_438EF0);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_815016, sub_438EF0);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_815020, sub_438EF0);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_815024, sub_438EF0);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_815028, sub_438EF0);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_815032, sub_438EF0);
}
static int c297_call94(uint32_t win, int msg, int a3, int a4) {
	return nox_window_call_field_94_fnc((nox_window*)(uintptr_t)win, msg, a3, a4, "globals297.go", 0);
}
static int c297_call93(void* win, int msg, int a3, int a4) {
	return nox_window_call_field_93((nox_window*)win, msg, a3, a4);
}
static void c297_setAnimDoneOut() {
	nox_wnd_xxx_815040->fnc_done_out = sub_43B490;
}
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export sub_42AC50
func sub_42AC50(a1 *C.uint8_t, a2 *C.size_t) *C.uint8_t {
	sz := *a2
	v3 := C.calloc(1, sz)
	v5 := (*C.uint8_t)(C.calloc(1, sz+5))
	if int32(sz) < 15 {
		*a2 = ^C.size_t(1) // (size_t)-2
		C.free(v3)
		C.free(unsafe.Pointer(v5))
		return nil
	}
	v7 := int32(C.time(nil))
	v8 := v7
	if v7 > 0 {
		v8 = -v7
	}
	v22 := C.c297_htonl(C.uint32_t(v8))
	sub_42ABF0(C.int(uintptr(v3)), C.int(sz), C.int(v8))
	v10 := int32(C.time(nil))
	v19 := C.int(v10)
	if v10 > 0 {
		v19 = -v19
	}
	var v23 float32
	if int32(sz) >= 241 {
		v23 = 241.0
	} else {
		v23 = float32(int32(sz) - 14)
	}
	v11 := uint8(int64(float64(sub_42AAA0(&v19))*float64(v23))) + 10
	v13 := int32(0)
	input := unsafe.Slice((*byte)(unsafe.Pointer(a1)), sz)
	mask := unsafe.Slice((*byte)(v3), sz)
	output := unsafe.Slice((*byte)(unsafe.Pointer(v5)), sz+5)
	if int32(sz) > 0 {
		v21 := int32(v11)
		for v12 := int32(0); v12 < int32(sz); v12++ {
			if v13 == 5 {
				output[5] = v11
				v13 = 6
			}
			if v13 == v21 {
				binary.LittleEndian.PutUint32(output[v13:], uint32(v22))
				v13 += 4
			}
			output[v13] = input[v12] ^ mask[v12]
			v13++
		}
	}
	*a2 += 5
	C.free(v3)
	return v5
}

func c297Push42C8B0(pkt *C.nox_packet_t, tag string, val int32) {
	f := nativeAlloc[C.nox_packet_field_t]()
	var res *C.nox_packet_field_t
	if f != nil {
		cs := C.CString(tag)
		res = C.sub_42C8B0(f, cs, C.char(val))
		C.free(unsafe.Pointer(cs))
	}
	C.sub_42C360(pkt, res)
}

func c297Push42C7F0(pkt *C.nox_packet_t, tag string, val uint8) {
	f := nativeAlloc[C.nox_packet_field_t]()
	var res *C.nox_packet_field_t
	if f != nil {
		cs := C.CString(tag)
		res = C.sub_42C7F0(f, cs, C.char(val))
		C.free(unsafe.Pointer(cs))
	}
	C.sub_42C360(pkt, res)
}

func c297Push42C8E0(pkt *C.nox_packet_t, tag string, val *C.char) {
	f := nativeAlloc[C.nox_packet_field_t]()
	var res *C.nox_packet_field_t
	if f != nil {
		cs := C.CString(tag)
		res = C.sub_42C8E0(f, cs, val)
		C.free(unsafe.Pointer(cs))
	}
	C.sub_42C360(pkt, res)
}

func c297Push42C820Mem(pkt *C.nox_packet_t, tagPtr unsafe.Pointer, val int16) {
	f := nativeAlloc[C.nox_packet_field_t]()
	var res *C.nox_packet_field_t
	if f != nil {
		res = C.sub_42C820(f, (*C.char)(tagPtr), C.char(val))
	}
	C.sub_42C360(pkt, res)
}

func c297Call42BDC0(pkt *C.nox_packet_t, tag string, val uint32) {
	cs := C.CString(tag)
	C.sub_42BDC0(pkt, cs, C.char(val))
	C.free(unsafe.Pointer(cs))
}

func c297Call42BCE0(pkt *C.nox_packet_t, tag string, val uint8) {
	cs := C.CString(tag)
	C.sub_42BCE0(pkt, cs, C.char(val))
	C.free(unsafe.Pointer(cs))
}

//export sub_42ADA0
func sub_42ADA0(a1 C.int, a2 C.int, a3 C.short, a4 *C.uint) *C.uint16_t {
	r := (*gameReport)(intPtr(a1))
	var v118 C.nox_packet_t
	c297Push42C8B0(&v118, "MXPL", r.MaxPlayers)
	c297Push42C8B0(&v118, "IDNO", r.ID)
	c297Push42C8B0(&v118, "GSKU", r.SKU)
	c297Push42C8B0(&v118, "GSTY", r.Style)
	c297Push42C7F0(&v118, "CLGM", r.Clan)
	c297Push42C8B0(&v118, "LIMT", r.Limit)
	c297Push42C8B0(&v118, "TLMT", r.TimeLimit)
	c297Push42C7F0(&v118, "RSTC", r.Restricted)
	c297Push42C8B0(&v118, "MINE", r.MinE)
	c297Push42C8B0(&v118, "MAXE", r.MaxE)
	c297Push42C8B0(&v118, "MINP", r.MinP)
	c297Push42C8B0(&v118, "MAXP", r.MaxP)
	c297Push42C7F0(&v118, "VIDM", r.Video)
	c297Push42C7F0(&v118, "SVRS", r.Server)
	c297Push42C7F0(&v118, "NTMS", r.Teams)
	c297Push42C8E0(&v118, "SCEN", &r.Scenario[0])
	c297Push42C8E0(&v118, "GNAM", &r.Name[0])
	c297Push42C8B0(&v118, "SPL1", r.Spells[0])
	c297Push42C8B0(&v118, "SPL2", r.Spells[1])
	c297Push42C8B0(&v118, "SPL3", r.Spells[2])
	c297Push42C8B0(&v118, "ARMR", r.Armor)
	c297Push42C7F0(&v118, "WPN1", r.Weapons[0])
	c297Push42C7F0(&v118, "WPN2", r.Weapons[1])
	c297Push42C7F0(&v118, "WPN3", r.Weapons[2])
	c297Push42C8B0(&v118, "STAF", r.Staff)
	c297Push42C8B0(&v118, "DURA", r.Duration)
	c297Push42C7F0(&v118, "FINI", 1)
	c297Push42C7F0(&v118, "TRNY", r.Tournament)

	switch a2 {
	case 0:
		*memmap.PtrUint32(0x5D4594, 741668) = 0
		c297Push42C8B0(&v118, "SEQU", 0)
		c297Push42C7F0(&v118, "ENDF", 0)
		c297Push42C820Mem(&v118, memmap.PtrOff(0x587000, 71872), -1)
	case 2:
		v83 := memmap.Uint32(0x5D4594, 741668) + 1
		*memmap.PtrUint32(0x5D4594, 741668) = v83
		c297Push42C8B0(&v118, "SEQU", int32(int8(v83)))
		c297Push42C7F0(&v118, "ENDF", 1)
		c297Push42C820Mem(&v118, memmap.PtrOff(0x587000, 71896), r.Count)
		*memmap.PtrUint32(0x5D4594, 741660) = 0
		for v92 := int32(0); v92 < int32(r.Count); {
			*memmap.PtrUint8(0x587000, 71491) = uint8(v92 + 48)
			c297Push42C8E0(&v118, "LGL?", (*C.char)(unsafe.Pointer(unsafe.Slice(r.Names, r.Count)[v92])))
			idx := int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71499) = uint8(idx + 48)
			c297Push42C8B0(&v118, "IPL?", int32(unsafe.Slice(r.IP, r.Count)[idx]))
			idx = int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71515) = uint8(idx + 48)
			c297Push42C8B0(&v118, "CNL?", int32(unsafe.Slice(r.Connection, r.Count)[idx]))
			idx = int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71507) = uint8(idx + 48)
			c297Push42C7F0(&v118, "CLL?", unsafe.Slice(r.Class, r.Count)[idx])
			idx = int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71523) = uint8(idx + 48)
			c297Push42C7F0(&v118, "CMP?", unsafe.Slice(r.CMP, r.Count)[idx])
			idx = int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71531) = uint8(idx + 48)
			c297Push42C8B0(&v118, "DUR?", int32(unsafe.Slice(r.Durations, r.Count)[idx]))
			idx = int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71539) = uint8(idx + 48)
			c297Push42C7F0(&v118, "PAR?", unsafe.Slice(r.PAR, r.Count)[idx])
			v92 = int32(memmap.Uint32(0x5D4594, 741660)) + 1
			*memmap.PtrUint32(0x5D4594, 741660) = uint32(v92)
		}
		v111 := r.Extra
		v112 := nativeAlloc[C.nox_packet_field_t]()
		var v113 *C.nox_packet_field_t
		if v112 != nil {
			v113 = C.sub_42C910(v112, (*C.char)(memmap.PtrOff(0x587000, 71904)), v111, C.ushort(2*a3))
		}
		C.sub_42C360(&v118, v113)
	case 1:
		*memmap.PtrUint32(0x5D4594, 741668)++
		c297Call42BDC0(&v118, "SEQU", uint32(memmap.Uint8(0x5D4594, 741668)))
		c297Call42BCE0(&v118, "ENDF", 0)
		C.sub_42BD50(&v118, (*C.char)(memmap.PtrOff(0x587000, 71928)), C.char(r.Count))
		*memmap.PtrUint32(0x5D4594, 741660) = 0
		for v114 := int32(0); v114 < int32(r.Count); {
			*memmap.PtrUint8(0x587000, 71491) = uint8(v114 + 48)
			C.sub_42BE30(&v118, (*C.char)(memmap.PtrOff(0x587000, 71488)), (*C.char)(unsafe.Pointer(unsafe.Slice(r.Names, r.Count)[v114])))
			idx := int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71499) = uint8(idx + 48)
			c297Call42BDC0(&v118, "IPL?", unsafe.Slice(r.IP, r.Count)[idx])
			idx = int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71515) = uint8(idx + 48)
			c297Call42BDC0(&v118, "CNL?", unsafe.Slice(r.Connection, r.Count)[idx])
			idx = int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71507) = uint8(idx + 48)
			c297Call42BCE0(&v118, "CLL?", unsafe.Slice(r.Class, r.Count)[idx])
			idx = int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71523) = uint8(idx + 48)
			c297Call42BCE0(&v118, "CMP?", unsafe.Slice(r.CMP, r.Count)[idx])
			idx = int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71531) = uint8(idx + 48)
			c297Call42BDC0(&v118, "DUR?", unsafe.Slice(r.Durations, r.Count)[idx])
			idx = int(memmap.Uint32(0x5D4594, 741660))
			*memmap.PtrUint8(0x587000, 71539) = uint8(idx + 48)
			c297Call42BCE0(&v118, "PAR?", unsafe.Slice(r.PAR, r.Count)[idx])
			v114 = int32(memmap.Uint32(0x5D4594, 741660)) + 1
			*memmap.PtrUint32(0x5D4594, 741660) = uint32(v114)
		}
		C.sub_42BEA0(&v118, (*C.char)(memmap.PtrOff(0x587000, 71936)), r.Extra, C.ushort(2*a3))
	}
	v115 := C.sub_42C480(&v118, a4)
	C.sub_42C330(&v118)
	return v115
}

//export sub_42B810
func sub_42B810(a1 *C.short, a2 *C.uint) *C.uint16_t {
	r := (*scoreReport)(unsafe.Pointer(a1))
	var v59 C.nox_packet_t
	c297Push42C8B0(&v59, "IDNO", r.ID)
	c297Push42C8B0(&v59, "GSKU", r.SKU)
	c297Push42C8B0(&v59, "GSTY", r.Style)
	c297Push42C8E0(&v59, "SCEN", &r.Scenario[0])
	c297Push42C8E0(&v59, "GNAM", &r.Name[0])
	c297Push42C8B0(&v59, "DURA", r.Duration)
	c297Push42C7F0(&v59, "TRNY", r.Tournament)
	c297Push42C820Mem(&v59, memmap.PtrOff(0x587000, 72000), int16(*a1))
	c297Push42C8B0(&v59, "SEQU", int32(int8(memmap.Uint8(0x5D4594, 741672))))
	*memmap.PtrUint32(0x5D4594, 741664) = 0
	for v27 := int32(0); v27 < int32(*a1); {
		*memmap.PtrUint8(0x587000, 71547) = uint8(v27 + 48)
		c297Push42C8E0(&v59, "LGLS", (*C.char)(unsafe.Pointer(unsafe.Slice(r.Names, r.Count)[v27])))
		idx := int(memmap.Uint32(0x5D4594, 741664))
		*memmap.PtrUint8(0x587000, 71555) = uint8(idx + 48)
		c297Push42C8B0(&v59, "IPLS", int32(unsafe.Slice(r.IP, r.Count)[idx]))
		idx = int(memmap.Uint32(0x5D4594, 741664))
		*memmap.PtrUint8(0x587000, 71563) = uint8(idx + 48)
		c297Push42C7F0(&v59, "CLLS", unsafe.Slice(r.Class, r.Count)[idx])
		idx = int(memmap.Uint32(0x5D4594, 741664))
		*memmap.PtrUint8(0x587000, 71571) = uint8(idx + 48)
		c297Push42C8B0(&v59, "CSTS", int32(unsafe.Slice(r.CSTS, r.Count)[idx]))
		idx = int(memmap.Uint32(0x5D4594, 741664))
		*memmap.PtrUint8(0x587000, 71579) = uint8(idx + 48)
		c297Push42C8B0(&v59, "HSTS", int32(unsafe.Slice(r.HSTS, r.Count)[idx]))
		idx = int(memmap.Uint32(0x5D4594, 741664))
		*memmap.PtrUint8(0x587000, 71587) = uint8(idx + 48)
		c297Push42C8B0(&v59, "MKLS", int32(unsafe.Slice(r.MKLS, r.Count)[idx]))
		idx = int(memmap.Uint32(0x5D4594, 741664))
		*memmap.PtrUint8(0x587000, 71595) = uint8(idx + 48)
		c297Push42C8B0(&v59, "ANKS", int32(unsafe.Slice(r.ANKS, r.Count)[idx]))
		idx = int(memmap.Uint32(0x5D4594, 741664))
		*memmap.PtrUint8(0x587000, 71603) = uint8(idx + 48)
		c297Push42C8B0(&v59, "GNDS", int32(unsafe.Slice(r.GNDS, r.Count)[idx]))
		idx = int(memmap.Uint32(0x5D4594, 741664))
		*memmap.PtrUint8(0x587000, 71611) = uint8(idx + 48)
		c297Push42C8B0(&v59, "SECS", int32(unsafe.Slice(r.SECS, r.Count)[idx]))
		idx = int(memmap.Uint32(0x5D4594, 741664))
		*memmap.PtrUint8(0x587000, 71619) = uint8(idx + 48)
		c297Push42C8B0(&v59, "BPTS", int32(unsafe.Slice(r.BPTS, r.Count)[idx]))
		idx = int(memmap.Uint32(0x5D4594, 741664))
		*memmap.PtrUint8(0x587000, 71627) = uint8(idx + 48)
		c297Call42BDC0(&v59, "SCRS", unsafe.Slice(r.Scores, r.Count)[idx])
		v27 = int32(memmap.Uint32(0x5D4594, 741664)) + 1
		*memmap.PtrUint32(0x5D4594, 741664) = uint32(v27)
	}
	v57 := C.sub_42C480(&v59, a2)
	*memmap.PtrUint32(0x5D4594, 741672)++
	C.sub_42C330(&v59)
	return v57
}

//export sub_431270
func sub_431270() {
	if C.dword_5d4594_805984 != nil {
		C.sub_487680(C.dword_5d4594_805984)
		C.dword_5d4594_805984 = nil
	}
}

//export nox_client_newScreenParticle_431540
func nox_client_newScreenParticle_431540(a1, a2, a3, a4, a5, a6 C.int, a7, a8, a9, a10 C.char) *C.nox_screenParticle {
	if C.nox_alloc_screenParticles_806044 == nil {
		return nil
	}
	var v10, v11 uint32
	switch a1 {
	case 0:
		v10 = memmap.Uint32(0x5D4594, 806016)
		v11 = memmap.Uint32(0x5D4594, 806036)
	case 1:
		v10 = memmap.Uint32(0x5D4594, 806028)
		v11 = memmap.Uint32(0x5D4594, 806004)
	case 2:
		v10 = memmap.Uint32(0x5D4594, 806032)
		v11 = memmap.Uint32(0x5D4594, 806040)
	case 3:
		v10 = memmap.Uint32(0x5D4594, 806020)
		v11 = memmap.Uint32(0x5D4594, 806012)
	case 4:
		v10 = memmap.Uint32(0x5D4594, 806008)
		v11 = memmap.Uint32(0x5D4594, 806024)
	default:
		return nil
	}
	p := (*C.nox_screenParticle)(C.nox_alloc_class_new_obj_zero((*C.nox_alloc_class)(C.nox_alloc_screenParticles_806044)))
	if p == nil {
		p = C.dword_5d4594_806052
		if p == nil {
			return nil
		}
		C.sub_4316C0(p)
	}
	p.field_24 = C.uint32_t(a2 << 16)
	p.field_28 = C.uint32_t(a3 << 16)
	p.field_40[0] = C.uint8_t(a7)
	p.field_40[1] = C.uint8_t(a8)
	p.field_40[2] = C.uint8_t(a9)
	p.field_40[3] = C.uint8_t(a8)
	C.c297_setScreenParticleDrawFnc(p)
	p.field_16 = C.uint32_t(a4 << 16)
	p.field_20 = C.uint32_t(a5 << 16)
	p.field_36 = C.uint32_t(a6 << 16)
	*(*uint8)(unsafe.Pointer(&p.field_32)) = uint8(a10)
	p.field_4 = C.uint32_t(a1)
	p.field_8 = C.uint32_t(v10)
	p.field_12 = C.uint32_t(v11)
	C.nox_client_addScreenParticle_431680(p)
	if p.field_36 == 0 && p.field_40[1] == 0 {
		p.field_40[1] = 3
		p.field_40[2] = 2
		p.field_40[3] = 3
	}
	return p
}

//export nox_client_screenParticlesDraw_431720
func nox_client_screenParticlesDraw_431720(rdr *C.nox_draw_viewport_t) {
	if rdr == nil {
		return
	}
	C.sub_430B50(rdr.x1, rdr.y1, rdr.x2, rdr.y2)
	for p := C.nox_screenParticles_head; p != nil; {
		C.set_dword_5d4594_3799468(1)
		p2 := p.field_44
		C.c297_callScreenParticleDrawFnc(rdr, p)
		p = p2
	}
}

//export sub_437100
func sub_437100() {
	flag := C.nox_client_getRenderGUI()
	if memmap.Uint32(0x5D4594, 811064) != uint32(flag) &&
		!bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
		*memmap.PtrUint32(0x5D4594, 811064) = uint32(flag)
		C.sub_4721A0(flag)
		C.sub_460EA0(flag)
		C.nox_window_set_visible_unk5(flag)
		C.sub_45D500(flag)
		C.sub_455A00(flag)
		C.sub_455F10(flag)
		C.sub_4706C0(flag)
		if flag == 0 {
			C.sub_478000()
		}
	}
}

//export sub_438330
func sub_438330() C.int {
	v0 := C.nox_wnd_xxx_815040.field_13
	C.nox_gui_freeAnimation_43C570(C.nox_wnd_xxx_815040)
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x10000000)) {
		nox_client_guiXxx_43A9D0()
	}
	if v0 != nil {
		C.c297_callVoidFn(v0)
	}
	return 1
}

//export sub_438370
func sub_438370() C.int {
	if C.nox_wnd_xxx_815040.state == C.NOX_GUI_ANIM_OUT_DONE {
		return sub_438330()
	}
	C.nox_wnd_xxx_815040.state = C.NOX_GUI_ANIM_OUT
	C.sub_43BE40(2)
	C.nox_xxx_clientPlaySoundSpecial_452D80(923, 100)
	return 1
}

//export sub_438480
func sub_438480() C.int {
	C.c297_setGameListProcs()
	gl := (*C.nox_window)(u32Ptr(uint32(C.nox_wol_wnd_gameList_815012)))
	for _, w := range []C.uint32_t{
		C.dword_5d4594_815016, C.dword_5d4594_815020, C.dword_5d4594_815024,
		C.dword_5d4594_815028, C.dword_5d4594_815032,
	} {
		C.sub_46B120((*C.nox_window)(u32Ptr(uint32(w))), gl)
	}
	w815004 := (*[9]unsafe.Pointer)(unsafe.Pointer(C.dword_5d4594_815004))[8]
	*(*uint32)((*[10]unsafe.Pointer)(w815004)[7]) = 10035
	*(*uint32)((*[10]unsafe.Pointer)(w815004)[8]) = 10036
	*(*uint32)((*[10]unsafe.Pointer)(w815004)[9]) = 10032

	glData := (*[9]unsafe.Pointer)(u32Ptr(uint32(C.nox_wol_wnd_gameList_815012)))[8]
	wins := []C.uint32_t{
		C.dword_5d4594_815016, C.dword_5d4594_815020, C.dword_5d4594_815024,
		C.dword_5d4594_815028, C.dword_5d4594_815032,
	}
	for _, w := range wins {
		C.c297_call94(w, 16408, C.int((*[10]uint32)(glData)[7]), 0)
	}
	for _, w := range wins {
		C.c297_call94(w, 16409, C.int((*[10]uint32)(glData)[8]), 0)
	}
	var ret C.int
	for _, w := range wins {
		ret = C.c297_call94(w, 16410, C.int((*[10]uint32)(glData)[9]), 0)
	}
	return ret
}

//export sub_438EF0
func sub_438EF0(a1 *C.uint32_t, a2 C.int, a3 C.uint, a4 C.int) C.int {
	if a2 == 19 || a2 == 20 {
		v := (*[9]unsafe.Pointer)(unsafe.Pointer(a1))[8]
		off := 28
		if a2 == 20 {
			off = 32
		}
		arg := C.int((*[9]uint32)(v)[off/4])
		for _, w := range []C.uint32_t{
			C.nox_wol_wnd_gameList_815012, C.dword_5d4594_815016, C.dword_5d4594_815020,
			C.dword_5d4594_815024, C.dword_5d4594_815028, C.dword_5d4594_815032,
		} {
			C.c297_call94(w, 16391, arg, 0)
		}
		return 0
	}
	return C.nox_xxx_wndListboxProcWithoutData10_4A28E0(a1, a2, a3, a4)
}

//export sub_439050
func sub_439050(a1 C.int, a2 C.uint, a3 *C.int, a4 C.uint) C.int {
	wins := []C.uint32_t{
		C.dword_5d4594_815016, C.dword_5d4594_815020, C.dword_5d4594_815024,
		C.dword_5d4594_815028, C.dword_5d4594_815032,
	}
	if a2 > 0x400F {
		if a2 == 16400 {
			v7 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
			if v7 >= 10038 && v7 <= 10042 {
				for _, w := range wins {
					C.c297_call94(w, 16403, C.int(a4), 0)
				}
				if uint32(a4) < uint32(C.nox_wol_server_result_cnt_815088) {
					pos := C.nox_client_getMousePos_4309F0()
					C.dword_5d4594_814624 = unsafe.Pointer(C.sub_4A04C0(C.int(a4)))
					C.nox_client_gui_serverInfoBlockCheckExp_439370((*C.int2)(unsafe.Pointer(&pos)), C.int(uintptr(C.dword_5d4594_814624)))
				}
			}
		} else if a2 == 16403 || a2 == 16412 {
			for _, w := range wins {
				C.c297_call94(w, C.int(a2), C.int(uintptr(unsafe.Pointer(a3))), 0)
			}
		}
	} else if a2 >= 0x400E {
		for _, w := range wins {
			C.c297_call94(w, C.int(a2), C.int(uintptr(unsafe.Pointer(a3))), C.int(a4))
		}
	} else {
		switch a2 {
		case 0x17:
			return 1
		case 0x4000:
			gl := (*C.nox_window)(u32Ptr(uint32(C.nox_wol_wnd_gameList_815012)))
			if unsafe.Pointer(a3) == unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(gl, 10043)) ||
				unsafe.Pointer(a3) == unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(gl, 10044)) {
				for _, w := range wins {
					C.c297_call94(w, 0x4000, C.int(uintptr(unsafe.Pointer(a3))), 0)
				}
			}
		case 0x4009:
			v4 := (*[9]uint32)(intPtr(a1))[8]
			C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(intPtr(a1)), 0x4009, C.uint32_t(uintptr(unsafe.Pointer(a3))), C.int(a4))
			v5 := C.sub_4A4800(C.int(v4))
			for _, w := range wins {
				C.c297_call94(w, 16412, v5, 0)
			}
		}
	}
	return C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(intPtr(a1)), a2, C.uint32_t(uintptr(unsafe.Pointer(a3))), C.int(a4))
}

//export sub_439D00
func sub_439D00(a1 *C.int, a2 C.int, a3 C.uint, a4 C.int) C.int {
	if a2 == 5 {
		if C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a1))) == 10020 && C.nox_game_createOrJoin_815048 == 1 {
			sub_439D90(C.uint(uint16(a3)), a3>>16)
			return 1
		}
		return 0
	}
	if a2 != 21 {
		return 0
	}
	if a3 != 1 {
		if a3 != 28 && a3 == 57 {
			mpos := C.nox_client_getMousePos_4309F0()
			C.c297_call93(unsafe.Pointer(a1), 5, C.int(uint32(mpos.x)|(uint32(mpos.y)<<16)), 0)
		}
		return 0
	}
	if a4 == 2 {
		C.sub_4373A0()
	}
	return 1
}

//export sub_439D90
func sub_439D90(a1 C.uint, a2 C.uint) C.int {
	result := C.sub_438DD0(a1, a2)
	if result != 0 {
		idx := uintptr(8 * C.dword_587000_87412)
		v3 := uint16(uint32(a2) + uint32(memmap.Uint16(0x587000, 87530+idx)) - 27)
		*memmap.PtrUint16(0x5D4594, 814916) = uint16(uint32(a1) + uint32(memmap.Uint16(0x587000, 87528+idx)) - 216)
		*memmap.PtrUint16(0x5D4594, 814918) = v3
		sub_43B460()
		if C.sub_43BDB0()&2 != 0 {
			C.nox_xxx_setQuest_4D6F60(1)
		}
		if C.nox_xxx_isQuest_4D6F50() != 0 {
			if C.nox_client_countPlayerFiles04_4DC7D0() != 0 {
				C.sub_4A7A70(1)
				C.nox_game_showSelChar_4A4DB0()
				return C.nox_client_setCursorType_477610(0)
			}
		} else if C.nox_client_countPlayerFiles02_4DC630() != 0 {
			C.sub_4A7A70(1)
			C.nox_game_showSelChar_4A4DB0()
			return C.nox_client_setCursorType_477610(0)
		}
		C.sub_4A7A70(0)
		C.nox_game_showSelClass_4A4840()
		C.nox_client_setCursorType_477610(0)
	}
	return result
}

//export nox_client_guiXxx_43A9D0
func nox_client_guiXxx_43A9D0() C.int {
	C.nox_xxx_wndClearCaptureMain_46ADE0((*C.nox_window)(C.dword_5d4594_814984))
	C.sub_489FB0()
	C.sub_4A2890()
	if C.dword_5d4594_815000 != nil && (*[100]uint32)(C.dword_5d4594_815000)[99] == 0 {
		C.nox_xxx_wnd_46C6E0((*C.nox_window)(C.dword_5d4594_815000))
		C.nox_xxx_windowDestroyMB_46C4E0((*C.nox_window)(C.dword_5d4594_815000))
		C.dword_5d4594_815000 = nil
	}
	if C.nox_wol_wnd_world_814980 != nil {
		C.nox_xxx_windowDestroyMB_46C4E0(C.nox_wol_wnd_world_814980)
		C.nox_wol_wnd_world_814980 = nil
	}
	C.sub_43A920()
	C.nox_xxx_windowFocus_46B500(nil)
	C.nox_wol_server_result_cnt_815088 = 0
	C.sub_49FFA0(0)
	C.sub_554D10()
	C.nox_client_setCursorType_477610(0)
	return C.sub_43DE40(nil)
}

//export sub_43AA70
func sub_43AA70() *C.char {
	if C.dword_5d4594_528252 != 0 && C.dword_5d4594_528256 != 0 {
		cs := C.CString("RECON: Posting server to WOL")
		c297_netlog(cs)
		C.free(unsafe.Pointer(cs))
	}
	C.nox_game_createOrJoin_815048 = 0
	C.dword_5d4594_815052 = 1
	v0 := C.nox_xxx_cliGamedataGet_416590(0)
	v1 := unsafe.Pointer(C.sub_416640())
	s1 := (*server.Settings)(v1)
	s2 := s1.Settings2()
	C.memcpy(unsafe.Pointer(s2), unsafe.Pointer(v0), 0x3A)
	binary.LittleEndian.PutUint16((*[165]byte)(v1)[163:], uint16(C.nox_common_gameFlags_getVal_40A5B0()))
	for _, off := range []int{135, 139, 143, 147, 151, 155, 159} {
		binary.LittleEndian.PutUint32((*[163]byte)(v1)[off:], 0xFFFFFFFF)
	}
	v2 := C.nox_xxx_serverOptionsGetServername_40A4C0()
	C.strncpy((*C.char)(unsafe.Pointer(&s2.Field0[9])), v2, 0xF)
	C.strcpy((*C.char)(unsafe.Pointer(&s2.Field0[0])), C.nox_xxx_mapGetMapName_409B40())
	if C.nox_xxx_isQuest_4D6F50() != 0 {
		if C.dword_5d4594_528256 != 0 {
			binary.LittleEndian.PutUint16((*[167]byte)(v1)[165:], uint16(C.nox_game_getQuestStage_4E3CC0()))
		} else {
			binary.LittleEndian.PutUint16((*[167]byte)(v1)[165:], 1)
		}
	}
	(*[105]uint8)(v1)[104] = uint8(C.nox_xxx_servGetPlrLimit_409FA0())
	v3 := uint8(C.nox_common_playerInfoCount_416F40())
	(*[105]uint8)(v1)[103] = v3
	if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
		(*[105]uint8)(v1)[103] = v3 - 1
		(*[105]uint8)(v1)[104] = (*[105]uint8)(v1)[104] - 1
	}
	v4 := uint8(C.sub_43BE50_get_video_mode_id())
	v5 := (*[105]uint8)(v1)[102]
	(*[13]uint32)(v1)[12] = uint32(C.NOX_CLIENT_VERS_CODE)
	(*[105]uint8)(v1)[102] = (v5 & 0x80) | v4
	(*[13]uint32)(v1)[11] = memmap.Uint32(0x5D4594, 814916)
	binary.LittleEndian.PutUint16((*[111]byte)(v1)[109:], uint16(C.nox_xxx_servGetPort_40A430()))
	lh := C.CString("localhost")
	C.nox_client_setServerConnectAddr_435720(lh)
	C.free(unsafe.Pointer(lh))
	result := C.nox_xxx_cliGamedataGet_416590(1)
	rp := unsafe.Pointer(result)
	v8 := ((*[27]uint16)(rp)[26] & 0xE90F) | 0x0100
	(*[27]uint16)(rp)[26] = v8
	return result
}

//export sub_43B460
func sub_43B460() C.int {
	sub_438370()
	C.c297_setAnimDoneOut()
	C.nox_xxx_wnd_46C6E0((*C.nox_window)(C.dword_5d4594_815000))
	return C.nox_xxx_wnd_46ABB0((*C.nox_window)(C.dword_5d4594_814984), 0)
}

//export sub_43B490
func sub_43B490() C.int {
	if C.nox_game_getStateCode_43BE10() == 1700 {
		return sub_438330()
	}
	C.nox_window_set_hidden(C.nox_wol_wnd_world_814980, 1)
	C.nox_window_set_hidden((*C.nox_window)(C.dword_5d4594_815000), 1)
	C.nox_client_setCursorType_477610(0)
	return 1
}

func c297_netlog(s *C.char) {
	nox_xxx_networkLog_printf_413D30("%s", s)
}
