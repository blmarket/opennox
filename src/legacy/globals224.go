package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_831224;
extern uint32_t dword_5d4594_831240;
extern uint32_t dword_5d4594_831244;
extern uint32_t dword_5d4594_1049976;
extern uint32_t dword_5d4594_1049992;
extern uint32_t dword_5d4594_1049996;
extern uint32_t dword_5d4594_1050008;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the loads of the images of the inventory, the plays of the dialogs of the
// briefings at the ends of their fades, and the plays of the samples of the dialogs of the
// options, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_inventoryLoadImages_467050
func nox_xxx_inventoryLoadImages_467050() *C.char {
	// Loads the images of the inventory (at 1049908 to 1050004 of their words, of the globals at
	// 1049976, 1049992 and 1049996), in order, and the animation of the extra lives (at
	// 1050008), returned.
	for _, e := range []struct {
		p    *uint32
		name string
	}{
		{memmap.PtrUint32(0x5D4594, 1049908), "InventoryBase"},
		{memmap.PtrUint32(0x5D4594, 1049912), "InventoryIdentifyBase"},
		{memmap.PtrUint32(0x5D4594, 1049916), "InventoryTray1"},
		{memmap.PtrUint32(0x5D4594, 1049920), "InventoryTray2"},
		{memmap.PtrUint32(0x5D4594, 1049924), "InventoryTray3"},
		{memmap.PtrUint32(0x5D4594, 1049928), "InventoryTraySpecial"},
		{memmap.PtrUint32(0x5D4594, 1049932), "InventoryTrayIdentifyLit"},
		{memmap.PtrUint32(0x5D4594, 1049936), "InventoryTrayMapLit"},
		{memmap.PtrUint32(0x5D4594, 1049940), "InventoryUpButton"},
		{memmap.PtrUint32(0x5D4594, 1049944), "InventoryUpButtonLit"},
		{memmap.PtrUint32(0x5D4594, 1049948), "InventoryDownButton"},
		{memmap.PtrUint32(0x5D4594, 1049952), "InventoryDownButtonLit"},
		{memmap.PtrUint32(0x5D4594, 1049956), "InventorySliderButton"},
		{memmap.PtrUint32(0x5D4594, 1049960), "InventorySliderButtonLit"},
		{memmap.PtrUint32(0x5D4594, 1049964), "InventoryEquipRing"},
		{memmap.PtrUint32(0x5D4594, 1049968), "InventoryQuickItemRing"},
		{memmap.PtrUint32(0x5D4594, 1049972), "InventoryCloseButtonLit"},
		{(*uint32)(&C.dword_5d4594_1049976), "InventoryJournalButtonLit"},
		{memmap.PtrUint32(0x5D4594, 1049980), "InventoryInventoryButton"},
		{memmap.PtrUint32(0x5D4594, 1049984), "InventoryInventoryButtonLit"},
		{memmap.PtrUint32(0x5D4594, 1049988), "InventoryDollButtonLit"},
		{(*uint32)(&C.dword_5d4594_1049992), "InventoryStatsButton"},
		{(*uint32)(&C.dword_5d4594_1049996), "InventoryStatsButtonLit"},
		{memmap.PtrUint32(0x5D4594, 1050000), "GUIFist"},
		{memmap.PtrUint32(0x5D4594, 1050004), "SharedKeyMode"},
	} {
		*e.p = uint32(uintptr(unsafe.Pointer(Nox_xxx_gLoadImg(e.name).C())))
	}
	res := Nox_xxx_gLoadAnim("ExtraLives").C()
	C.dword_5d4594_1050008 = C.uint32_t(uintptr(res))
	return (*C.char)(res)
}

//export nox_xxx_playGMCAPsmth_44E3E0
func nox_xxx_playGMCAPsmth_44E3E0() C.int {
	// Ends the fade of the briefing (of the flag at 831248), and plays its dialog (at 831240, of
	// the volume 100) of the flag of its dialog (at 831224), started (of the flag at 831244). Of
	// the result of the play, or of the flag (of none).
	res := C.int(C.dword_5d4594_831224)
	*memmap.PtrUint32(0x5D4594, 831248) = 1
	if C.dword_5d4594_831224 != 0 {
		res = C.int(nox_xxx_playDialogFile_44D900((*byte)(unsafe.Pointer(uintptr(C.dword_5d4594_831240))), 100))
		C.dword_5d4594_831244 = 1
	}
	return res
}

//export sub_4AA650
func sub_4AA650() {
	// Plays the next sample of the dialogs of the options (of the volume 100), of no dialog
	// playing: the dialog of the string of the next name (of the 3 at 172892 of 0x587000, of the
	// index at 1309744 as unsigned, of the words of the index of 32 bits), of its file.
	if sub_44D930() == 0 {
		p := memmap.PtrUint32(0x5D4594, 1309744)
		i := *p
		*p = i + 1
		v2 := (*C.char)(*memmap.PtrPtr(0x587000, uintptr(172892+4*i)))
		var v3 *C.char
		nox_strman_loadString_40F1D0(v2, &v3, internCStr("C:\\NoxPost\\src\\client\\shell\\Options.c"), 131)
		*p %= 3
		if v3 != nil {
			nox_xxx_playDialogFile_44D900((*byte)(unsafe.Pointer(v3)), 100)
		}
	}
}
