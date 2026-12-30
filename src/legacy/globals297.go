package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func sub_42AC50(input []byte, a2 *uint32) []byte {
	sz := len(input)
	if int32(sz) < 15 {
		*a2 = ^uint32(1) // (size_t)-2
		return nil
	}
	mask := make([]byte, sz)
	output := make([]byte, sz+5)
	v7 := int32(cTime(nil))
	v8 := v7
	if v7 > 0 {
		v8 = -v7
	}
	v22 := c297_htonl(uint32(v8))
	sub_42ABF0(mask, int32(v8))
	v10 := int32(cTime(nil))
	v19 := int32(v10)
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
	*a2 = uint32(len(output))
	return output
}

func packetTag4(tag string) [5]int8 {
	var buf [5]int8
	for i := 0; i < len(tag) && i < 4; i++ {
		buf[i] = int8(tag[i])
	}
	return buf
}

func c297Push42C8B0(pkt *nox_packet_t, tag string, val int32) {
	f := nativeAlloc[nox_packet_field_t]()
	var res *nox_packet_field_t
	if f != nil {
		cs := packetTag4(tag)
		res = sub_42C8B0(f, &cs[0], int8(val))
	}
	sub_42C360(pkt, res)
}

func c297Push42C7F0(pkt *nox_packet_t, tag string, val uint8) {
	f := nativeAlloc[nox_packet_field_t]()
	var res *nox_packet_field_t
	if f != nil {
		cs := packetTag4(tag)
		res = sub_42C7F0(f, &cs[0], int8(val))
	}
	sub_42C360(pkt, res)
}

func c297Push42C8E0(pkt *nox_packet_t, tag string, val *int8) {
	f := nativeAlloc[nox_packet_field_t]()
	var res *nox_packet_field_t
	if f != nil {
		cs := packetTag4(tag)
		res = sub_42C8E0(f, &cs[0], val)
	}
	sub_42C360(pkt, res)
}

func c297Push42C820Mem(pkt *nox_packet_t, tagPtr unsafe.Pointer, val int16) {
	f := nativeAlloc[nox_packet_field_t]()
	var res *nox_packet_field_t
	if f != nil {
		res = sub_42C820(f, (*int8)(tagPtr), int8(val))
	}
	sub_42C360(pkt, res)
}

func c297Call42BDC0(pkt *nox_packet_t, tag string, val uint32) {
	cs := packetTag4(tag)
	sub_42BDC0(pkt, &cs[0], int8(val))
}

func c297Call42BCE0(pkt *nox_packet_t, tag string, val uint8) {
	cs := packetTag4(tag)
	sub_42BCE0(pkt, &cs[0], int8(val))
}

func sub_42ADA0(a1 *gameReport, a2 int32, a3 int16, a4 *uint32) *uint16 {
	r := a1
	var v118 nox_packet_t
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
			c297Push42C8E0(&v118, "LGL?", (*int8)(unsafe.Pointer(unsafe.Slice(r.Names, r.Count)[v92])))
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
		v112 := nativeAlloc[nox_packet_field_t]()
		var v113 *nox_packet_field_t
		if v112 != nil {
			v113 = sub_42C910(v112, (*int8)(memmap.PtrOff(0x587000, 71904)), v111, uint16(2*a3))
		}
		sub_42C360(&v118, v113)
	case 1:
		*memmap.PtrUint32(0x5D4594, 741668)++
		c297Call42BDC0(&v118, "SEQU", uint32(memmap.Uint8(0x5D4594, 741668)))
		c297Call42BCE0(&v118, "ENDF", 0)
		sub_42BD50(&v118, (*int8)(memmap.PtrOff(0x587000, 71928)), int8(r.Count))
		*memmap.PtrUint32(0x5D4594, 741660) = 0
		for v114 := int32(0); v114 < int32(r.Count); {
			*memmap.PtrUint8(0x587000, 71491) = uint8(v114 + 48)
			sub_42BE30(&v118, (*int8)(memmap.PtrOff(0x587000, 71488)), (*int8)(unsafe.Pointer(unsafe.Slice(r.Names, r.Count)[v114])))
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
		sub_42BEA0(&v118, (*int8)(memmap.PtrOff(0x587000, 71936)), r.Extra, uint16(2*a3))
	}
	v115 := sub_42C480(&v118, a4)
	sub_42C330(&v118)
	return v115
}

func sub_42B810(a1 *int16, a2 *uint32) *uint16 {
	r := (*scoreReport)(unsafe.Pointer(a1))
	var v59 nox_packet_t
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
		c297Push42C8E0(&v59, "LGLS", (*int8)(unsafe.Pointer(unsafe.Slice(r.Names, r.Count)[v27])))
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
	v57 := sub_42C480(&v59, a2)
	*memmap.PtrUint32(0x5D4594, 741672)++
	sub_42C330(&v59)
	return v57
}

func sub_431270() {
	if dword_5d4594_805984 != nil {
		sub_487680(dword_5d4594_805984)
		dword_5d4594_805984 = nil
	}
}

func nox_client_newScreenParticle_431540(a1, a2, a3, a4, a5, a6 int32, a7, a8, a9, a10 int8) *nox_screenParticle {
	if nox_alloc_screenParticles_806044 == nil {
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
	p := (*nox_screenParticle)(nox_alloc_class_new_obj_zero((*nox_alloc_class)(nox_alloc_screenParticles_806044)))
	if p == nil {
		p = dword_5d4594_806052
		if p == nil {
			return nil
		}
		sub_4316C0(p)
	}
	p.field_24 = uint32(a2 << 16)
	p.field_28 = uint32(a3 << 16)
	p.field_40[0] = uint8(a7)
	p.field_40[1] = uint8(a8)
	p.field_40[2] = uint8(a9)
	p.field_40[3] = uint8(a8)
	c297_setScreenParticleDrawFnc(p)
	p.field_16 = uint32(a4 << 16)
	p.field_20 = uint32(a5 << 16)
	p.field_36 = uint32(a6 << 16)
	*(*uint8)(unsafe.Pointer(&p.field_32)) = uint8(a10)
	p.field_4 = uint32(a1)
	p.field_8 = uint32(v10)
	p.field_12 = uint32(v11)
	nox_client_addScreenParticle_431680(p)
	if p.field_36 == 0 && p.field_40[1] == 0 {
		p.field_40[1] = 3
		p.field_40[2] = 2
		p.field_40[3] = 3
	}
	return p
}

func nox_client_screenParticlesDraw_431720(rdr *nox_draw_viewport_t) {
	if rdr == nil {
		return
	}
	sub_430B50(rdr.x1, rdr.y1, rdr.x2, rdr.y2)
	for p := nox_screenParticles_head; p != nil; {
		set_dword_5d4594_3799468(1)
		p2 := p.field_44
		c297_callScreenParticleDrawFnc(rdr, p)
		p = p2
	}
}

func sub_437100() {
	flag := nox_client_getRenderGUI()
	if memmap.Uint32(0x5D4594, 811064) != uint32(flag) &&
		!nox_common_getEngineFlag(NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING) {
		*memmap.PtrUint32(0x5D4594, 811064) = uint32(flag)
		sub_4721A0(int32(flag))
		sub_460EA0(int32(flag))
		nox_window_set_visible_unk5(int32(flag))
		sub_45D500(int32(flag))
		sub_455A00(int32(flag))
		sub_455F10(int32(flag))
		sub_4706C0(flag)
		if flag == 0 {
			sub_478000()
		}
	}
}

func sub_438330() int32 {
	v0 := nox_wnd_xxx_815040.field_13
	nox_gui_freeAnimation_43C570(nox_wnd_xxx_815040)
	if !nox_common_gameFlags_check_40A5C0(0x10000000) {
		nox_client_guiXxx_43A9D0()
	}
	if v0 != nil {
		c297_callVoidFn(v0)
	}
	return 1
}

func sub_438370() int32 {
	if nox_wnd_xxx_815040.state == NOX_GUI_ANIM_OUT_DONE {
		return sub_438330()
	}
	nox_wnd_xxx_815040.state = NOX_GUI_ANIM_OUT
	sub_43BE40(2)
	nox_xxx_clientPlaySoundSpecial_452D80(923, 100)
	return 1
}

func sub_438480() int32 {
	nox_xxx_wndSetProc_46B2C0((*nox_window)(intPtr(int32(nox_wol_wnd_gameList_815012))), (*[0]byte)(cptr_sub_439050))
	nox_xxx_wndSetWindowProc_46B300((*nox_window)(intPtr(int32(nox_wol_wnd_gameList_815012))), (*[0]byte)(cptr_sub_438EF0))
	nox_xxx_wndSetWindowProc_46B300((*nox_window)(intPtr(int32(dword_5d4594_815016))), (*[0]byte)(cptr_sub_438EF0))
	nox_xxx_wndSetWindowProc_46B300((*nox_window)(intPtr(int32(dword_5d4594_815020))), (*[0]byte)(cptr_sub_438EF0))
	nox_xxx_wndSetWindowProc_46B300((*nox_window)(intPtr(int32(dword_5d4594_815024))), (*[0]byte)(cptr_sub_438EF0))
	nox_xxx_wndSetWindowProc_46B300((*nox_window)(intPtr(int32(dword_5d4594_815028))), (*[0]byte)(cptr_sub_438EF0))
	nox_xxx_wndSetWindowProc_46B300((*nox_window)(intPtr(int32(dword_5d4594_815032))), (*[0]byte)(cptr_sub_438EF0))
	gl := (*nox_window)(u32Ptr(uint32(nox_wol_wnd_gameList_815012)))
	for _, w := range []uint32{
		dword_5d4594_815016, dword_5d4594_815020, dword_5d4594_815024,
		dword_5d4594_815028, dword_5d4594_815032,
	} {
		sub_46B120((*nox_window)(u32Ptr(uint32(w))), gl)
	}
	w815004 := (*nox_scrollListBox_data)(dword_5d4594_815004.widget_data)
	(*nox_window)(w815004.field_7).id = 10035
	(*nox_window)(w815004.field_8).id = 10036
	(*nox_window)(w815004.field_9).id = 10032

	glData := (*nox_scrollListBox_data)(gl.widget_data)
	wins := []uint32{
		dword_5d4594_815016, dword_5d4594_815020, dword_5d4594_815024,
		dword_5d4594_815028, dword_5d4594_815032,
	}
	for _, w := range wins {
		c297_call94((*nox_window)(intPtr(int32(w))), 16408, int32(uintptr(glData.field_7)), 0)
	}
	for _, w := range wins {
		c297_call94((*nox_window)(intPtr(int32(w))), 16409, int32(uintptr(glData.field_8)), 0)
	}
	var ret int32
	for _, w := range wins {
		ret = c297_call94((*nox_window)(intPtr(int32(w))), 16410, int32(uintptr(glData.field_9)), 0)
	}
	return ret
}

func sub_438EF0(a1 *uint32, a2 int32, a3 uint32, a4 int32) int32 {
	if a2 == 19 || a2 == 20 {
		v := (*nox_scrollListBox_data)((*nox_window)(unsafe.Pointer(a1)).widget_data)
		arg := int32(uintptr(v.field_7))
		if a2 == 20 {
			arg = int32(uintptr(v.field_8))
		}
		for _, w := range []uint32{
			nox_wol_wnd_gameList_815012, dword_5d4594_815016, dword_5d4594_815020,
			dword_5d4594_815024, dword_5d4594_815028, dword_5d4594_815032,
		} {
			c297_call94((*nox_window)(intPtr(int32(w))), 16391, arg, 0)
		}
		return 0
	}
	return nox_xxx_wndListboxProcWithoutData10_4A28E0(a1, a2, a3, a4)
}

func sub_439050(a1 *nox_window, a2 uint32, a3 *int32, a4 uint32) int32 {
	wins := []uint32{
		dword_5d4594_815016, dword_5d4594_815020, dword_5d4594_815024,
		dword_5d4594_815028, dword_5d4594_815032,
	}
	if a2 > 0x400F {
		if a2 == 16400 {
			v7 := nox_xxx_wndGetID_46B0A0((*nox_window)(unsafe.Pointer(a3)))
			if v7 >= 10038 && v7 <= 10042 {
				for _, w := range wins {
					c297_call94((*nox_window)(intPtr(int32(w))), 16403, int32(a4), 0)
				}
				if uint32(a4) < uint32(nox_wol_server_result_cnt_815088) {
					pos := nox_client_getMousePos_4309F0()
					dword_5d4594_814624 = unsafe.Pointer(sub_4A04C0(int32(a4)))
					nox_client_gui_serverInfoBlockCheckExp_439370((*int2)(unsafe.Pointer(&pos)), (*Nox_gui_server_ent_t)(dword_5d4594_814624))
				}
			}
		} else if a2 == 16403 || a2 == 16412 {
			for _, w := range wins {
				c297_call94((*nox_window)(intPtr(int32(w))), int32(a2), int32(uintptr(unsafe.Pointer(a3))), 0)
			}
		}
	} else if a2 >= 0x400E {
		for _, w := range wins {
			c297_call94((*nox_window)(intPtr(int32(w))), int32(a2), int32(uintptr(unsafe.Pointer(a3))), int32(a4))
		}
	} else {
		switch a2 {
		case 0x17:
			return 1
		case 0x4000:
			gl := (*nox_window)(u32Ptr(uint32(nox_wol_wnd_gameList_815012)))
			if unsafe.Pointer(a3) == unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(gl, 10043)) ||
				unsafe.Pointer(a3) == unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(gl, 10044)) {
				for _, w := range wins {
					c297_call94((*nox_window)(intPtr(int32(w))), 0x4000, int32(uintptr(unsafe.Pointer(a3))), 0)
				}
			}
		case 0x4009:
			v4 := a1.widget_data
			nox_xxx_wndListboxProcPre_4A30D0(a1, 0x4009, uint32(uintptr(unsafe.Pointer(a3))), int32(a4))
			v5 := sub_4A4800((*gui.ScrollListBoxData)(v4))
			for _, w := range wins {
				c297_call94((*nox_window)(intPtr(int32(w))), 16412, v5, 0)
			}
		}
	}
	return nox_xxx_wndListboxProcPre_4A30D0(a1, a2, uint32(uintptr(unsafe.Pointer(a3))), int32(a4))
}

func sub_439D00(a1 *nox_window, a2 int32, a3 uint32, a4 int32) int32 {
	if a2 == 5 {
		if nox_xxx_wndGetID_46B0A0(a1) == 10020 && nox_game_createOrJoin_815048 == 1 {
			sub_439D90(uint32(uint16(a3)), a3>>16)
			return 1
		}
		return 0
	}
	if a2 != 21 {
		return 0
	}
	if a3 != 1 {
		if a3 != 28 && a3 == 57 {
			mpos := nox_client_getMousePos_4309F0()
			c297_call93(a1, 5, int32(uint32(mpos.x)|(uint32(mpos.y)<<16)), 0)
		}
		return 0
	}
	if a4 == 2 {
		sub_4373A0()
	}
	return 1
}

func sub_439D90(a1 uint32, a2 uint32) int32 {
	result := sub_438DD0(a1, a2)
	if result != 0 {
		idx := uintptr(8 * dword_587000_87412)
		v3 := uint16(uint32(a2) + uint32(memmap.Uint16(0x587000, 87530+idx)) - 27)
		*memmap.PtrUint16(0x5D4594, 814916) = uint16(uint32(a1) + uint32(memmap.Uint16(0x587000, 87528+idx)) - 216)
		*memmap.PtrUint16(0x5D4594, 814918) = v3
		sub_43B460()
		if sub_43BDB0()&2 != 0 {
			nox_xxx_setQuest_4D6F60(1)
		}
		if nox_xxx_isQuest_4D6F50() != 0 {
			if nox_client_countPlayerFiles04_4DC7D0() != 0 {
				sub_4A7A70(1)
				nox_game_showSelChar_4A4DB0()
				return int32(nox_client_setCursorType_477610(0))
			}
		} else if nox_client_countPlayerFiles02_4DC630() != 0 {
			sub_4A7A70(1)
			nox_game_showSelChar_4A4DB0()
			return int32(nox_client_setCursorType_477610(0))
		}
		sub_4A7A70(0)
		nox_game_showSelClass_4A4840()
		nox_client_setCursorType_477610(0)
	}
	return result
}

func nox_client_guiXxx_43A9D0() int32 {
	nox_xxx_wndClearCaptureMain_46ADE0((*nox_window)(dword_5d4594_814984))
	sub_489FB0()
	sub_4A2890()
	if dword_5d4594_815000 != nil && (*nox_window)(dword_5d4594_815000).parent == nil {
		nox_xxx_wnd_46C6E0((*nox_window)(dword_5d4594_815000))
		nox_xxx_windowDestroyMB_46C4E0((*nox_window)(dword_5d4594_815000))
		dword_5d4594_815000 = nil
	}
	if nox_wol_wnd_world_814980 != nil {
		nox_xxx_windowDestroyMB_46C4E0(nox_wol_wnd_world_814980)
		nox_wol_wnd_world_814980 = nil
	}
	sub_43A920()
	nox_xxx_windowFocus_46B500(nil)
	nox_wol_server_result_cnt_815088 = 0
	sub_49FFA0(0)
	sub_554D10()
	nox_client_setCursorType_477610(0)
	return int32(sub_43DE40(nil))
}

func sub_43AA70() *int8 {
	if dword_5d4594_528252 != 0 && dword_5d4594_528256 != 0 {
		cs, free_cs := cStr("RECON: Posting server to WOL")
		c297_netlog(cs)
		free_cs()
	}
	nox_game_createOrJoin_815048 = 0
	dword_5d4594_815052 = 1
	v0 := nox_xxx_cliGamedataGet_416590(0)
	s1 := getServerSettings()
	s2 := s1.Settings2()
	cMemcpy(unsafe.Pointer(s2), unsafe.Pointer(v0), 0x3A)
	s2.Field52 = uint16(nox_common_gameFlags_getVal_40A5B0())
	for i := range s2.Field24.Vals {
		s2.Field24.Vals[i] = 0xFFFFFFFF
	}
	binary.LittleEndian.PutUint32(s2.Field44[:], 0xFFFFFFFF)
	s2.Field48 = 0xFFFFFFFF
	v2 := nox_xxx_serverOptionsGetServername_40A4C0()
	cStrncpy((*int8)(unsafe.Pointer(&s2.Field0[9])), v2, 0xF)
	cStrcpy((*int8)(unsafe.Pointer(&s2.Field0[0])), nox_xxx_mapGetMapName_409B40())
	if nox_xxx_isQuest_4D6F50() != 0 {
		if dword_5d4594_528256 != 0 {
			s2.Field54 = uint16(nox_game_getQuestStage_4E3CC0())
		} else {
			s2.Field54 = 1
		}
	}
	s1.MaxPlayers104 = uint8(nox_xxx_servGetPlrLimit_409FA0())
	v3 := uint8(nox_common_playerInfoCount_416F40())
	s1.CurPlayers103 = v3
	if nox_common_getEngineFlag(NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING) {
		s1.CurPlayers103 = v3 - 1
		s1.MaxPlayers104 = s1.MaxPlayers104 - 1
	}
	v4 := uint8(sub_43BE50_get_video_mode_id())
	v5 := uint8(s1.Flags102)
	s1.Version48 = uint32(NOX_CLIENT_VERS_CODE)
	s1.Flags102 = server.ServerFlags2((v5 & 0x80) | v4)
	s1.Field44 = memmap.Uint32(0x5D4594, 814916)
	binary.LittleEndian.PutUint16(s1.Port109[:], uint16(nox_xxx_servGetPort_40A430()))
	lh, free_lh := cStr("localhost")
	nox_client_setServerConnectAddr_435720(lh)
	free_lh()
	result := nox_xxx_cliGamedataGet_416590(1)
	rs2 := (*server.Settings2)(unsafe.Pointer(result))
	rs2.Field52 = (rs2.Field52 & 0xE90F) | 0x0100
	return result
}

func sub_43B460() int32 {
	sub_438370()
	nox_wnd_xxx_815040.fnc_done_out = (*[0]byte)(cptr_sub_43B490)
	nox_xxx_wnd_46C6E0((*nox_window)(dword_5d4594_815000))
	return nox_xxx_wnd_46ABB0((*nox_window)(dword_5d4594_814984), 0)
}

func sub_43B490() int32 {
	if nox_game_getStateCode_43BE10() == 1700 {
		return sub_438330()
	}
	nox_window_set_hidden(nox_wol_wnd_world_814980, 1)
	nox_window_set_hidden((*nox_window)(dword_5d4594_815000), 1)
	nox_client_setCursorType_477610(0)
	return 1
}

func c297_netlog(s *int8) {
	nox_xxx_networkLog_printf_413D30("%s", s)
}
