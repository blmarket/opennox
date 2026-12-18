package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1045432;
extern uint32_t dword_587000_126996;
void nox_common_list_append_4258E0(nox_list_item_t* list, nox_list_item_t* cur);
int sub_452580(uint32_t* a1);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the stops of the sounds of the audio events: the stops of the sounds, of all the
// sounds, of the sounds of the first event of the table of the events, of the last sounds of the
// events over their limits, and the steps of the states of the sounds, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

//export sub_4523D0
func sub_4523D0(a1p unsafe.Pointer) C.int {
	// Stops the sound a1p, of its flag 1 (at 24) unset: releases its voice and its samples, and
	// sets its state (at 28) to 4, its id (at 280) to 0 and its flag 1 (of its flags read again).
	// Its flags, or 0.
	var result C.int
	si := (*soundInstance)(a1p)
	if si.Flags&1 == 0 {
		sub_452410(C.int(uintptr(a1p)))
		sub_451F90(C.int(uintptr(a1p)))
		si.State = 4
		si.ID = 0
		si.Flags |= 1
		result = C.int(si.Flags)
	}
	return result
}

//export sub_4521F0
func sub_4521F0() C.int {
	// Stops the sounds of the list (at 840612, of the sounds on: at 1045432), back to the free
	// list (of the next one read before). The last result of sub_451FE0, or the flag.
	result := C.int(C.dword_5d4594_1045432)
	if C.dword_5d4594_1045432 != 0 {
		head := memmap.PtrOff(0x5D4594, 840612)
		if v1 := *(*unsafe.Pointer)(head); v1 != head {
			for {
				v2 := unsafe.Pointer((*soundInstance)(v1).Next)
				sub_4523D0(v1)
				result = sub_451FE0(C.int(uintptr(v1)))
				v1 = v2
				if v2 == head {
					break
				}
			}
		}
	}
	return result
}

//export sub_452120
func sub_452120(a1 C.int) *C.int {
	// Takes the first event of the table (sub_4521A0, of the rows to the priority at 300 of the
	// sound a1 plus the one at 48 of its event) out of its list (sub_452190), and stops its sounds
	// of the list (at 36, of the next one read before), back to the free list. Whether of a sound
	// stopped (1 or 0, as a pointer), or none of no event.
	si := (*soundInstance)(intPtr(a1))
	v3 := sub_4521A0(C.int(si.Priority + si.Event.Priority))
	if v3 == nil {
		return nil
	}
	sub_452190(C.int(uintptr(unsafe.Pointer(v3))))
	var v1 C.int
	head := memmap.PtrOff(0x5D4594, 840612)
	if v4 := *(*unsafe.Pointer)(head); v4 != head {
		for {
			v5 := unsafe.Pointer((*soundInstance)(v4).Next)
			if (*soundInstance)(v4).Event == (*soundEvent)(unsafe.Pointer(v3)) {
				sub_4523D0(v4)
				sub_451FE0(C.int(uintptr(v4)))
				v1 = 1
			}
			v4 = v5
			if v5 == head {
				break
			}
		}
	}
	return (*C.int)(intPtr(v1))
}

func soundFromListNode(node unsafe.Pointer) *soundInstance {
	return (*soundInstance)(unsafe.Add(node, -int(unsafe.Offsetof(soundInstance{}.List)))) //pointeraudit:ignore Native list links point inside the sound and carry no owner pointer.
}

//export sub_451BE0
func sub_451BE0(a1 C.int) C.int {
	// Puts the item (at 12) of the sound a1 in the list (at 88) of its event (at 36), before the
	// first sound of the list of a timer (at 188, of its high 16 bits) lower than the one of a1 by
	// a tenth of the volume of the event (at 20, of its high 16 bits) at least, or of a timer
	// closer to it of a state (at 28) set (of the flag 0x10 of the event at 4) or unset (else).
	// Then it counts it (at 52), and of a limit (at 56, of none for 0) of less (signed), it takes
	// the last sound out of the list, stops it and uncounts it (of the count read again). The
	// count, or the limit.
	si := (*soundInstance)(intPtr(a1))
	ev := si.Event
	v3 := si.Timers.Timers[0].Current >> 16
	list := unsafe.Pointer(&ev.List[0])
	links := (*[3]unsafe.Pointer)(list)
	v4 := links[0]
	if v4 != list {
		for {
			other := soundFromListNode(v4)
			t := other.Timers.Timers[0].Current >> 16
			v5 := int32(t - v3)
			if v5 < 0 {
				v5 = int32(v3 - t)
			}
			if uint32(v5) >= (ev.Volume.Current>>16)/10 {
				if t < v3 {
					break
				}
			} else {
				v6 := other.State
				if ev.Mode&0x10 != 0 {
					if v6 != 0 {
						break
					}
				} else if v6 == 0 {
					break
				}
			}
			if v4 = *(*unsafe.Pointer)(v4); v4 == list {
				break
			}
		}
	}
	v7 := unsafe.Pointer(&si.List[0])
	sub_425770(v7)
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(v4), (*C.nox_list_item_t)(v7))
	result := C.int(ev.Field56)
	ev.Active++
	v9 := C.int(ev.Active)
	if result != 0 && v9 > result {
		last := links[1]
		nox_common_list_remove_425920(last)
		sub_4523D0(unsafe.Pointer(soundFromListNode(last)))
		ev.Active--
		result = C.int(ev.Active)
	}
	return result
}

//export sub_452510
func sub_452510(a3 C.int) {
	// Steps the state of the sound a3 (at 28; of 4 of the sounds disabled, at 126996 of 0x587000):
	// of 0, it starts the sound (sub_452580), else stops it; of 2, of its time (at 288) passed (of
	// the ticks of 32 bits), to its next state (at 32), again; of 4, it stops the sound.
	p := intPtr(a3)
	si := (*soundInstance)(p)
	if C.dword_587000_126996 == 0 {
		si.State = 4
	}
	for {
		v1 := si.State
		if v1 == 0 {
			break
		}
		if v1 != 2 {
			if v1 == 4 {
				sub_4523D0(p)
			}
			return
		}
		if uint64(nox_platform_get_ticks()) <= si.Ticks {
			return
		}
		si.State = si.Field32
	}
	if C.sub_452580((*C.uint32_t)(p)) == 0 {
		sub_4523D0(p)
	}
}
