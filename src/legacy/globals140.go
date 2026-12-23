package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1045684;
*/
import "C"
import (
	"math/bits"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the orders of the bytes of the fields of packets, the free entries of the trades,
// and the colors of the options of the players, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_42CC70
func sub_42CC70(this *C.nox_packet_field_t) C.uint16_t {
	// Puts the field this (of its type, size and data of 16 or 32 bits) in the order of the net.
	switch this.data_type {
	case 3, 4:
		p := (*uint16)(this.data)
		*p = bits.ReverseBytes16(*p)
	case 5, 6:
		p := (*uint32)(this.data)
		*p = bits.ReverseBytes32(*p)
	}
	this.data_type = C.uint16_t(bits.ReverseBytes16(uint16(this.data_type)))
	this.size = C.uint16_t(bits.ReverseBytes16(uint16(this.size)))
	return this.size
}

//export sub_42CCE0
func sub_42CCE0(this *C.nox_packet_field_t) C.short {
	// Puts the field this (of its type, size and data of 16 or 32 bits) in the order of the host.
	// Its result is of the low word of the data, or of the type less 3.
	this.data_type = C.uint16_t(bits.ReverseBytes16(uint16(this.data_type)))
	this.size = C.uint16_t(bits.ReverseBytes16(uint16(this.size)))
	switch this.data_type {
	case 3, 4:
		p := (*uint16)(this.data)
		*p = bits.ReverseBytes16(*p)
		return C.short(*p)
	case 5, 6:
		p := (*uint32)(this.data)
		*p = bits.ReverseBytes32(*p)
		return C.short(uint16(*p))
	}
	return C.short(this.data_type - 3)
}

//export sub_479430
func sub_479430() *C.char {
	// The first free entry (of none at 4) of the trade (of the 6 rows of 10 entries of 140 bytes at
	// 1098636), by its columns, or none.
	for v0 := uintptr(0); v0 < 10; v0++ {
		for v2 := uintptr(0); v2 < 6; v2++ {
			if memmap.Uint32(0x5D4594, 1098640+140*v0+1400*v2) == 0 {
				return (*C.char)(memmap.PtrOff(0x5D4594, 1098636+140*(v0+10*v2)))
			}
		}
	}
	return nil
}

type playerOptEntry140 struct {
	_       [60]byte
	ID      uint32
	ColorID uint8
}

var (
	_ = [1]struct{}{}[60-unsafe.Offsetof(playerOptEntry140{}.ID)]
	_ = [1]struct{}{}[64-unsafe.Offsetof(playerOptEntry140{}.ColorID)]
)

//export sub_4571A0
func sub_4571A0(a1, a2 C.int) C.int {
	// Sets the color (at 516) of the entry of the option a1 of the players (of the child 10501 of
	// their window, of its widget at 32, of the entries of 524 bytes at 24) to the one (of the table
	// at 132) of the player a2 (of the list at 1045668), or 3. Its result is of the entries.
	if C.dword_5d4594_1045684 == 0 {
		return 0
	}
	v3 := nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1045684), 10501).widget_data
	v4 := sub_456E40(a1, 0)
	if v4 == -1 {
		return v4
	}
	v5 := 3
	if a2 != 0 {
		for i := nox_common_list_getFirstSafe_425890((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045668))); i != nil; i = nox_common_list_getNextSafe_4258A0(i) {
			ent := (*playerOptEntry140)(unsafe.Pointer(i))
			if ent.ID == uint32(a2) {
				v5 = int(ent.ColorID)
			}
		}
	}
	ents := (*gui.ScrollListBoxData)(v3).Items
	unsafe.Slice(ents, int(v4)+1)[v4].Field_129 = *(*uint32)(*(*unsafe.Pointer)(memmap.PtrOff(0x85B3FC, uintptr(132+4*v5))))
	return C.int(uintptr(unsafe.Pointer(ents)))
}
