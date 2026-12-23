package legacy

/*
#include <string.h>
#include "defs.h"
extern uint32_t array_5D4594_1049872[9];
extern uint32_t dword_5d4594_1107036;
extern uint32_t dword_5d4594_3804684;
extern uint32_t dword_5d4594_1570272;
extern uint32_t dword_5d4594_3799452;
extern void* nox_xxx_aClosewoodengat_587000_133480;
extern nox_inventory_cell_t nox_client_inventory_grid_1050020[NOX_INVENTORY_CELLS_MAX];
extern uint32_t dword_5d4594_2487248;
extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
extern nox_render_data_t* nox_draw_curDrawData_3799572;
extern uint32_t dword_5d4594_1548476;
extern uint32_t dword_5d4594_1548480;
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions with globals (the inventory, the spell bar, journals, tiles and clipping), ported to
// Go. They keep their C names and signatures, for the C code that calls them.

// invCell is the cell i of the inventory grid, by pointer: the C code reads a cell past it.
func invCell(i int) *C.nox_inventory_cell_t {
	return &unsafe.Slice(&C.nox_client_inventory_grid_1050020[0], i+1)[i]
}

//export sub_461360
func sub_461360(a1 C.int) C.int {
	// Removes the spell a1 from the rows of the spell bar, from the current one.
	b := (*quickBar)(C.nox_xxx_aClosewoodengat_587000_133480)
	cur := int(b.Selected)
	v2 := cur
	var res int
	for {
		res = 40 * v2
		for v4 := 5; v4 > 0; v4-- {
			if C.int(b.Rows[res/40][res%40/8].Spell) == a1 {
				b.Rows[res/40][res%40/8].Spell = 0
				b = (*quickBar)(C.nox_xxx_aClosewoodengat_587000_133480)
			}
			res += 8
		}
		if v2++; v2 >= 5 {
			v2 = 0
		}
		if v2 == cur {
			return C.int(res)
		}
	}
}

// The lists of drawables (by 368) at array_5D4594_1049872.

//export sub_461600
func sub_461600(a1 C.int) C.int {
	for k := range C.array_5D4594_1049872 {
		for d := intPtr(C.int(C.array_5D4594_1049872[k])); d != nil; d = unsafe.Pointer(AsDrawableP(d).NextPtr) {
			if C.int(AsDrawableP(d).TypeIDVal) == a1 {
				return C.int(uintptr(d))
			}
		}
	}
	return 0
}

//export sub_461930
func sub_461930() C.int {
	for k := range C.array_5D4594_1049872 {
		for d := intPtr(C.int(C.array_5D4594_1049872[k])); d != nil; d = unsafe.Pointer(AsDrawableP(d).NextPtr) {
			if uint32(AsDrawableP(d).ObjClass)&0x1001000 != 0 {
				return 1
			}
		}
	}
	return 0
}

//export sub_4619F0
func sub_4619F0() *C.char {
	// Clears the field 136 of the cells with items.
	var res unsafe.Pointer
	for row := 0; row < C.NOX_INVENTORY_ROW_COUNT; row++ {
		for col := 0; col < 4; col++ {
			cell := invCell(row + C.NOX_INVENTORY_ROW_COUNT*col)
			if cell.field_140 > 0 {
				cell.field_136 = 0
			}
		}
		res = unsafe.Pointer(&invCell(row + 4*C.NOX_INVENTORY_ROW_COUNT).field_140)
	}
	return (*C.char)(res)
}

//export sub_461EF0
func sub_461EF0(a1 C.int) *C.char {
	// Sets the cell (at 0x5D4594+1049788) and the index in its stack (at 1049792) of the item a1.
	// The C code goes to the row 21 (a cell past the grid for the last column).
	for row := 0; row <= C.NOX_INVENTORY_ROW_COUNT; row++ {
		for col := 0; col < C.NOX_INVENTORY_COL_COUNT; col++ {
			p := invCell(row + C.NOX_INVENTORY_ROW_COUNT*col)
			n := int(p.field_140)
			for k := 0; k < n; k++ {
				if C.int(unsafe.Slice((*uint32)(unsafe.Pointer(p)), n+1)[k+1]) == a1 {
					*memmap.PtrUint32(0x5D4594, 1049792) = uint32(k)
					*memmap.PtrUint32(0x5D4594, 1049788) = uint32(uintptr(unsafe.Pointer(p)))
					return (*C.char)(memmap.PtrOff(0x5D4594, 1049788))
				}
			}
		}
	}
	return nil
}

//export sub_465990
func sub_465990(a1 *C.uint32_t) C.int {
	// The slot (of 9 rectangles at 0x587000+136192) of the inventory at the point a1.
	in := unsafe.Slice(a1, 2)
	pt := C.int2{field_0: C.int(in[0]) - 11, field_4: C.int(in[1]) - 15}
	for v2 := 0; v2 < 9; v2++ {
		if nox_xxx_pointInRect_4281F0(&pt, (*C.int4)(memmap.PtrOff(0x587000, uintptr(136192+16*v2)))) == 0 {
			continue
		}
		if v2 == 6 {
			for d := intPtr(C.int(C.array_5D4594_1049872[8])); d != nil; d = unsafe.Pointer(AsDrawableP(d).NextPtr) {
				if uint32(AsDrawableP(d).ObjClass)&0x2000000 != 0 && uint8(AsDrawableP(d).ObjSubClass)&2 != 0 {
					return 8
				}
			}
			return 5
		}
		if v2 != 0 {
			return C.int(v2)
		}
		if C.array_5D4594_1049872[0] != 0 {
			return 0
		}
	}
	return -1
}

//export nox_xxx_cliInventoryFirstItemByTT_467520
func nox_xxx_cliInventoryFirstItemByTT_467520(a1 C.int) *C.char {
	for row := 0; row < C.NOX_INVENTORY_ROW_COUNT; row++ {
		for col := 0; col < 4; col++ {
			p := invCell(row + C.NOX_INVENTORY_ROW_COUNT*col)
			if p.field_140 != 0 && C.int(AsDrawableP(unsafe.Pointer(p.field_0)).TypeIDVal) == a1 {
				return (*C.char)(unsafe.Pointer(p))
			}
		}
	}
	return nil
}

//export sub_47D380
func sub_47D380(a1, a2 C.int) C.int {
	// Clips the span [a1, a2] to the clip rectangle; sets it (at 0x973F18+52 and 12) if it changes.
	v2, v3 := a1, a2
	if a1 > a2 {
		v2, v3 = a2, a1
	}
	clip := &C.nox_draw_curDrawData_3799572.clip
	v4, v5 := clip.min_x, clip.max_x
	if v2 >= v4 {
		if v2 >= v5 {
			return 0
		}
	} else {
		v2 = v4
	}
	if v3 < v5 {
		if v3 < v4 {
			return 0
		}
	} else {
		v3 = v5
	}
	if v2 == v3 {
		return 0
	}
	if v2 != v4 || v3 != v5 {
		*memmap.PtrUint32(0x973F18, 52) = uint32(v2)
		*memmap.PtrUint32(0x973F18, 12) = uint32(v3)
		C.dword_5d4594_3799452 = 1
	}
	return 1
}

//export sub_47FCE0
func sub_47FCE0(a1 *C.uint32_t, a2 C.int) C.int {
	// Adds the 4 ints of a1 to the table at 0x973F18+6088, unless they are there.
	type drawQuadKey struct {
		A, B, C, D uint32
	}
	type drawQuadSrc struct {
		_ [8]byte
		B uint32
		A uint32
		_ [68]byte
		C uint32
		_ [16]byte
		D uint32
	}
	p := (*drawQuadSrc)(unsafe.Pointer(a1))
	n := int32(C.dword_5d4594_3804684)
	for v2 := int32(0); v2 < n; v2++ {
		e := (*drawQuadKey)(memmap.PtrOff(0x973F18, uintptr(6088+16*v2)))
		if e.A == p.A && e.B == p.B && e.C == p.C && e.D == p.D {
			return 1
		}
	}
	off := uintptr(uint32(16 * C.dword_5d4594_3804684))
	*(*drawQuadKey)(memmap.PtrOff(0x973F18, 6088+off)) = drawQuadKey{A: p.A, B: p.B, C: p.C, D: p.D}
	C.dword_5d4594_3804684++
	return 1
}

//export sub_4798A0
func sub_4798A0(a1 *C.uint32_t) C.int {
	// The item of the grid (of 6 by 10, at 0x5D4594+1098636) of the trade at the point a1.
	type tradeGridCell struct {
		Item   unsafe.Pointer
		Active uint32
		Count  uint32
	}
	type tradeItem struct {
		_     [128]byte
		Count uint32
	}
	if nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(a1)), (*C.int4)(memmap.PtrOff(0x5D4594, 1098380))) == 0 {
		return 0
	}
	pt := (*C.int2)(unsafe.Pointer(a1))
	// (The C code divides them as unsigned.)
	v2 := int32((uint32(pt.field_0) - memmap.Uint32(0x5D4594, 1098380)) / 50)
	v3 := int32((uint32(pt.field_4) - memmap.Uint32(0x5D4594, 1098384) + uint32(C.dword_5d4594_1107036)) / 50)
	if v2 >= 6 {
		v2 = 5
	}
	if v3 >= 10 {
		v3 = 9
	}
	v4 := uintptr(uint32(140 * (v3 + 10*v2)))
	v5 := (*tradeGridCell)(memmap.PtrOff(0x5D4594, 1098636+v4))
	if v5.Active == 0 {
		return 0
	}
	(*tradeItem)(v5.Item).Count = v5.Count
	return C.int(uintptr(v5.Item))
}

//export nox_xxx_scriptGetJournal_5005E0
func nox_xxx_scriptGetJournal_5005E0(a1 *C.char) *C.char {
	// The quest of the journal with the name a1, with the name of the map (and ':') before it unless
	// it has a ':'.
	buf := memmap.PtrOff(0x5D4594, 1570140)
	if C.strchr(a1, 58) != nil {
		C.strcpy((*C.char)(buf), a1)
	} else {
		C.strcpy((*C.char)(buf), (*C.char)(memmap.PtrOff(0x5D4594, 1570008)))
		binary.LittleEndian.PutUint16(unsafe.Slice((*byte)(buf), 132)[C.strlen((*C.char)(buf)):], memmap.Uint16(0x587000, 217952))
		C.strcat((*C.char)(buf), a1)
	}
	q := (*C.nox_journalQuest_t)(intPtr(C.int(C.dword_5d4594_1570272)))
	for ; q != nil; q = q.next {
		if C.nox_strcmpi(&q.name[0], (*C.char)(buf)) == 0 {
			break
		}
	}
	return (*C.char)(unsafe.Pointer(q))
}

//export nox_xxx_math_509EA0
func nox_xxx_math_509EA0(a1 C.int) C.int {
	var a2 C.int2
	nox_xxx_xferIndexedDirection_509E20(a1, &a2)
	return a2.field_4 + a2.field_0 + 2*a2.field_4 + 4
}

//export nox_xxx_unit_511810
func nox_xxx_unit_511810(a1 *C.nox_object_t) {
	if uint8(AsObjectP(unsafe.Pointer(a1)).ObjClass)&1 == 0 && sub_537580(C.int(uintptr(unsafe.Pointer(a1)))) != 0 {
		sub_5375A0(C.int(uintptr(unsafe.Pointer(a1))))
	}
}

//export sub_51DD50
func sub_51DD50(a1, a2, a3, a4 C.int) {
	// Adds the edge (a1, a2, a3) to the stack (of up to 500, at 0x973F18+16200) of the walls to
	// fix, if the tile there is a4 and it is not there.
	type wallFixEntry struct {
		X, Y, Edge C.int
	}
	if a1 <= 0 || a1 >= 127 || a2 <= 0 || a2 >= 127 {
		return
	}
	rows := unsafe.Slice(C.ptr_5D4594_2650668, int(a1)+1)
	row := unsafe.Slice(rows[a1], int(a2)+1)
	cell := &row[a2]
	v4 := a3
	if !(a3&2 != 0 && a4 == cell.field_6 || v4&1 != 0 && a4 == cell.field_1) {
		return
	}
	if !((v4&1 == 0 || a2 != 1) && (a3&2 == 0 || a1 != 1)) {
		return
	}
	n := int32(C.dword_5d4594_2487248)
	for v5 := int32(0); v5 < n; v5++ {
		e := (*wallFixEntry)(memmap.PtrOff(0x973F18, uintptr(16200+12*v5)))
		if e.X == a1 && e.Y == a2 && e.Edge == v4 {
			return
		}
	}
	if C.dword_5d4594_2487248 >= 500 {
		*memmap.PtrUint32(0x973F18, 22200) = 1
		return
	}
	off := uintptr(uint32(12 * C.dword_5d4594_2487248))
	C.dword_5d4594_2487248++
	*(*wallFixEntry)(memmap.PtrOff(0x973F18, 16200+off)) = wallFixEntry{X: a1, Y: a2, Edge: v4}
}

//export sub_4D10F0
func sub_4D10F0(a1 *C.char) {
	// Marks the use of the entry (of 32 bytes, at 0x5D4594+1525132) with the name a1, and of the
	// ones of its group (at 0), at the time dword_5d4594_1548480.
	type namedUseEntry struct {
		Group uint32
		Name  [20]byte
		Count uint32
		Time  uint32
	}
	if a1 == nil || C.dword_5d4594_1548476 == 0 {
		return
	}
	n := int32(C.dword_5d4594_1548476)
	v1 := int32(0)
	for C.nox_strcmpi((*C.char)(memmap.PtrOff(0x5D4594, uintptr(1525136+32*v1))), a1) != 0 {
		v1++
		if v1 >= n {
			return
		}
	}
	v5 := uint32(C.dword_5d4594_1548480)
	*memmap.PtrUint32(0x587000, 191880) = uint32(v1)
	e := (*namedUseEntry)(memmap.PtrOff(0x5D4594, uintptr(1525132+32*v1)))
	e.Count++
	e.Time = v5
	for v6 := int32(0); v6 < n; v6++ {
		o := (*namedUseEntry)(memmap.PtrOff(0x5D4594, uintptr(1525132+32*v6)))
		if o.Group == e.Group && v1 != v6 {
			o.Count++
			o.Time = v5
		}
	}
	C.dword_5d4594_1548480 = C.uint32_t(v5 + 1)
}
