package legacy

/*
#include <stdlib.h>
#include "defs.h"
extern uint32_t dword_5d4594_2487524;
*/
import "C"
import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func copyCStrPtr(dst, src unsafe.Pointer) {
	s := GoString((*C.char)(src))
	dstSlice := unsafe.Slice((*byte)(dst), len(s)+1)
	copy(dstSlice, s)
	dstSlice[len(s)] = 0
}

func cStrFromSlice(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

func copyCStrToSlice(dst []byte, src unsafe.Pointer) {
	s := GoString((*C.char)(src))
	copy(dst, s)
	dst[len(s)] = 0
}

func copyCStrSlice(dst, src []byte) {
	s := cStrFromSlice(src)
	copy(dst, s)
	dst[len(s)] = 0
}

//export nox_xxx_genReadSpellSet_51EFB0
func nox_xxx_genReadSpellSet_51EFB0(a1 C.int, a2 *C.FILE) C.int {
	p := intPtr(a1)
	buf := memmap.PtrOff(0x5D4594, 2487264)
	for {
		if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
			return 0
		}
		if strings.EqualFold("END", GoString((*C.char)(buf))) || (*themeSettings)(p).SpellCount >= 137 {
			break
		}
		v2 := nox_xxx_mapGenSpellIdByName_51E1D0((*C.char)(buf))
		if v2 != 0 {
			cnt := (*themeSettings)(p).SpellCount
			(*themeSettings)(p).Spells[cnt] = uint32(v2)
			(*themeSettings)(p).SpellCount = cnt + 1
		}
	}
	return 1
}

func genReadItemSet(a1 C.int, a2 *C.FILE, keyword string, kind int) C.int {
	set := &(*themeSettings)(intPtr(a1)).ItemSets[kind]
	buf := memmap.PtrOff(0x5D4594, 2487264)
	C.dword_5d4594_2487524 = 0
	for {
		if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
			return 0
		}
		tok := GoString((*C.char)(buf))
		if strings.EqualFold("END", tok) {
			break
		}
		if strings.EqualFold(keyword, tok) {
			v2 := nativeAlloc[C.nox_mapgen_itemSet_t]()
			if v2 == nil || nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
				return 0
			}
			copyCStrPtr(unsafe.Pointer(&v2.obj_type[0]), buf)
			isTmpl := strings.EqualFold("TEMPLATE", GoString(&v2.obj_type[0]))
			if !isTmpl {
				if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
					return 0
				}
				copyCStrPtr(unsafe.Pointer(&v2.name[0]), buf)
			}
			if sub_51F230(v2, a2) == 0 {
				return 0
			}
			if !strings.EqualFold("TEMPLATE", GoString(&v2.obj_type[0])) {
				v2.next = nil
				v3 := (*C.nox_mapgen_itemSet_t)(u32Ptr(set.Head))
				if v3 != nil {
					for i := v3.next; i != nil; i = i.next {
						v3 = i
					}
					v3.next = v2
					set.Count = set.Count + 1
				} else {
					set.Head = uint32(uintptr(unsafe.Pointer(v2)))
					set.Count = set.Count + 1
				}
			} else {
				C.dword_5d4594_2487524 = C.uint32_t(uintptr(unsafe.Pointer(v2)))
			}
		}
	}
	if C.dword_5d4594_2487524 != 0 {
		nox_xxx_mapGenFreeStr_51F1F0((*C.nox_mapgen_itemSet_t)(unsafe.Pointer(uintptr(C.dword_5d4594_2487524))))
	}
	C.dword_5d4594_2487524 = 0
	return 1
}

//export nox_xxx_genReadWeaponSet_51F030
func nox_xxx_genReadWeaponSet_51F030(a1 C.int, a2 *C.FILE) C.int {
	return genReadItemSet(a1, a2, "WEAPON", 0)
}

type mapGenModName struct {
	name [60]byte
}

//export sub_51F230
func sub_51F230(a1 *C.nox_mapgen_itemSet_t, a2 *C.FILE) C.int {
	buf := memmap.PtrOff(0x5D4594, 2487264)
	var cnt [4]int32
	var v60 [15360]byte
	var v61 [61440]byte

	for {
		if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
			return 0
		}
		tok := GoString((*C.char)(buf))
		if strings.EqualFold("END", tok) {
			for k := 0; k < 4; k++ {
				base61 := k * 15360
				var v9 int32
				if C.dword_5d4594_2487524 != 0 {
					tmpl := (*C.nox_mapgen_itemSet_t)(unsafe.Pointer(uintptr(C.dword_5d4594_2487524)))
					v9 = int32(tmpl.list_cnt[k])
					srcList := unsafe.Slice((*mapGenModName)(unsafe.Pointer(tmpl.lists[k])), int(v9))
					for i := int32(0); i < v9; i++ {
						copyCStrToSlice(v60[60*i:], unsafe.Pointer(&srcList[i].name[0]))
					}
					for i := int32(0); i < cnt[k]; i++ {
						entry := v61[base61+int(60*i):]
						if entry[0] == '-' {
							target := cStrFromSlice(entry[1:])
							v16 := int32(0)
							for v16 < v9 && !strings.EqualFold(cStrFromSlice(v60[60*v16:]), target) {
								v16++
							}
							if v16 < v9 {
								if v16+1 < v9 {
									for j := v16; j < v9-1; j++ {
										copyCStrSlice(v60[60*j:], v60[60*(j+2):])
									}
								}
								v9--
							}
						} else {
							target := cStrFromSlice(entry)
							v22 := int32(0)
							for v22 < v9 && !strings.EqualFold(cStrFromSlice(v60[60*v22:]), target) {
								v22++
							}
							if v22 == v9 {
								copyCStrSlice(v60[60*v9:], entry)
								v9++
							}
						}
					}
				} else {
					v9 = cnt[k]
					for i := int32(0); i < v9; i++ {
						copyCStrSlice(v60[60*i:], v61[base61+int(60*i):])
					}
				}
				if v9 != 0 {
					v36 := C.calloc(C.size_t(v9), 60)
					a1.lists[k] = (*C.char)(v36)
					if v36 == nil {
						return 0
					}
					dstList := unsafe.Slice((*mapGenModName)(v36), int(v9))
					for i := int32(0); i < v9; i++ {
						s := cStrFromSlice(v60[60*i:])
						copy(dstList[i].name[:], s)
						dstList[i].name[len(s)] = 0
					}
				}
				a1.list_cnt[k] = C.int(v9)
			}
			return 1
		}

		var v2 int
		if !strings.EqualFold("EFFECTIVENESS", tok) && !strings.EqualFold("QUALITY", tok) {
			if strings.EqualFold("MATERIAL", tok) {
				v2 = 1
			} else if strings.EqualFold("PRIMARY_ENCHANTMENT", tok) {
				v2 = 2
			} else if strings.EqualFold("SECONDARY_ENCHANTMENT", tok) {
				v2 = 3
			} else {
				return 0
			}
		}
		for {
			if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
				return 0
			}
			if strings.EqualFold("END", GoString((*C.char)(buf))) {
				break
			}
			v3 := cnt[v2]
			copyCStrToSlice(v61[60*(int(v3)+(v2<<8)):], buf)
			cnt[v2] = v3 + 1
		}
	}
}

//export nox_xxx_genReadArmorSet_51F640
func nox_xxx_genReadArmorSet_51F640(a1 C.int, a2 *C.FILE) C.int {
	return genReadItemSet(a1, a2, "ARMOR", 1)
}

//export nox_xxx_genReadExit_51F800
func nox_xxx_genReadExit_51F800(a1 C.int, a2 *C.FILE) C.int {
	p := intPtr(a1)
	buf := memmap.PtrOff(0x5D4594, 2487264)
	for {
		if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
			return 0
		}
		tok := GoString((*C.char)(buf))
		if strings.EqualFold("END", tok) {
			break
		}
		if !strings.EqualFold("OBJECT", tok) {
			if !strings.EqualFold("LINKDATA", tok) || nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
				return 0
			}
			type exitTheme353 struct {
				_        [216]byte
				Entries  [4][64]byte // 216..471
				Count    uint32      // 472
				LinkData [64]byte    // 476
			}
			et := (*exitTheme353)(p)
			copyCStrPtr(unsafe.Pointer(&et.LinkData[0]), buf)
		} else {
			if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
				return 0
			}
			type exitTheme353 struct {
				_        [216]byte
				Entries  [4][64]byte // 216..471
				Count    uint32      // 472
				LinkData [64]byte    // 476
			}
			et := (*exitTheme353)(p)
			cnt := et.Count
			copyCStrPtr(unsafe.Pointer(&et.Entries[cnt][0]), buf)
			if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
				return 0
			}
			dirTok := GoString((*C.char)(buf))
			cnt = (*themeSettings)(p).ExitCount

			if strings.EqualFold("NORTH", dirTok) {
				(*themeSettings)(p).Exits[cnt].Direction = 0
			} else if strings.EqualFold("SOUTH", dirTok) {
				(*themeSettings)(p).Exits[cnt].Direction = 1
			} else if strings.EqualFold("EAST", dirTok) {
				(*themeSettings)(p).Exits[cnt].Direction = 2
			} else if strings.EqualFold("WEST", dirTok) {
				(*themeSettings)(p).Exits[cnt].Direction = 3
			}
			(*themeSettings)(p).ExitCount = cnt + 1
		}
	}
	return 1
}

//export nox_xxx_genReadDecor_51F9F0
func nox_xxx_genReadDecor_51F9F0(a1 *C.uint32_t, a2 *C.FILE) C.int {
	buf := memmap.PtrOff(0x5D4594, 2487264)
	var v15 *C.nox_mapgen_wallFloor_t
	v3 := nativeAlloc[C.nox_mapgen_decor_t]()
	if v3 == nil {
		return 0
	}
	v3.occur_constraint = 0
	v3.frequency = 1000
	v3.room_size_min = 0
	v3.room_size_max = 999999
	if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
		return 0
	}
	if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(unsafe.Pointer(&v3.name[0]))) == 0 {
		return 0
	}
	kindTok := GoString((*C.char)(buf))
	if strings.EqualFold("ROOM", kindTok) {
		v3.kind = 0
	} else if strings.EqualFold("HALL", kindTok) {
		v3.kind = 1
	} else if strings.EqualFold("TEMPLATE", kindTok) {
		v3.kind = 2
	} else if strings.EqualFold("BACKDROP", kindTok) {
		v3.kind = 3
	} else {
		return 0
	}
	settings := (*themeSettings)(unsafe.Pointer(a1))
	for {
		if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
			return 0
		}
		tok := GoString((*C.char)(buf))
		if strings.EqualFold("END", tok) {
			switch v3.kind {
			case 0:
				group := &settings.Decor[0]
				v3.next = (*C.nox_mapgen_decor_t)(intPtr(group.Head))
				group.Head = C.int(uintptr(unsafe.Pointer(v3)))
				group.Count++
			case 1:
				group := &settings.Decor[1]
				v3.next = (*C.nox_mapgen_decor_t)(intPtr(group.Head))
				group.Head = C.int(uintptr(unsafe.Pointer(v3)))
				group.Count++
			case 2:
				group := &settings.Decor[2]
				v3.next = (*C.nox_mapgen_decor_t)(intPtr(group.Head))
				group.Head = C.int(uintptr(unsafe.Pointer(v3)))
				group.Count++
			case 3:
				group := &settings.Decor[3]
				v3.next = (*C.nox_mapgen_decor_t)(intPtr(group.Head))
				group.Head = C.int(uintptr(unsafe.Pointer(v3)))
				group.Count++
			}
			return 1
		}
		if strings.EqualFold("WALL_FLOOR", tok) {
			v15 = nox_xxx_genDecorReadWallFloor_51FE00(v3, a2)
			if v15 == nil {
				return 0
			}
		} else if strings.EqualFold("OCCUR_CONSTRAINT", tok) {
			if nox_xxx_genDecorReadOccurConstraint_520810(v3, a2) == 0 {
				return 0
			}
		} else if strings.EqualFold("OCCUR_LIMIT", tok) {
			if nox_xxx_genDecorReadOccurLimit_5208D0(v3, a2) == 0 {
				return 0
			}
		} else if strings.EqualFold("MUST_OCCUR", tok) {
			v3.must_occur = 1
		} else if strings.EqualFold("FREQUENCY", tok) {
			if nox_xxx_genDecorReadFrequency_520910(v3, a2) == 0 {
				return 0
			}
		} else if strings.EqualFold("DOOR", tok) {
			if nox_xxx_genDecorReadDoor_520A90(v3, a2) == 0 {
				return 0
			}
		} else if strings.EqualFold("DOUBLE_DOOR", tok) {
			if nox_xxx_genDecorReadDoubleDoor_520AB0(v3, a2) == 0 {
				return 0
			}
		} else if strings.EqualFold("ROOM_SIZE_CONSTRAINT", tok) {
			if nox_xxx_genDecorReadRoomSizeCon_5209F0(v3, a2) == 0 {
				return 0
			}
		} else if strings.EqualFold("COPY", tok) {
			if nox_xxx_genDecorReadCopy_520660(a1, v3, a2) == 0 {
				return 0
			}
		} else if strings.EqualFold("DECOR_SET", tok) {
			if nox_xxx_genDecorReadDecorSet_51FFA0(v3, a2) == 0 {
				return 0
			}
		} else {
			if *memmap.PtrUint32(0x587000, 253200) == 0 {
				return 0
			}
			matched := false
			for v6 := 0; ; v6++ {
				sp := *memmap.PtrPtr(0x587000, uintptr(253200+4*v6))
				if strings.EqualFold(GoString((*C.char)(sp)), GoString((*C.char)(buf))) {
					if v15 == nil || sub_51FEC0(v15, C.int(v6), a2) == 0 {
						return 0
					}
					matched = true
				}
				if *memmap.PtrUint32(0x587000, uintptr(253200+4*(v6+1))) == 0 {
					break
				}
			}
			if !matched {
				return 0
			}
		}
	}
}

//export nox_xxx_genDecorReadWallFloor_51FE00
func nox_xxx_genDecorReadWallFloor_51FE00(a1 *C.nox_mapgen_decor_t, a2 *C.FILE) *C.nox_mapgen_wallFloor_t {
	buf := memmap.PtrOff(0x5D4594, 2487264)
	v3 := nativeAlloc[C.nox_mapgen_wallFloor_t]()
	if v3 == nil {
		return nil
	}
	if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
		return nil
	}
	copyCStrPtr(unsafe.Pointer(&v3.wall[0]), buf)
	if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(buf)) == 0 {
		return nil
	}
	copyCStrPtr(unsafe.Pointer(&v3.floor[0]), buf)
	v3.next = a1.wall_floor
	a1.wall_floor = v3
	a1.wall_floor_cnt++
	return v3
}

//export sub_51FEC0
func sub_51FEC0(a1 *C.nox_mapgen_wallFloor_t, a2 C.int, a3 *C.FILE) C.int {
	buf := memmap.PtrOff(0x5D4594, 2487264)
	v4 := nativeAlloc[C.nox_mapgen_wallFloorItem_t]()
	if v4 == nil {
		return 0
	}
	v4.kind = C.uint32_t(a2)
	if nox_xxx_mapGenReadLine_51E540(a3, (*C.uint8_t)(buf)) == 0 {
		return 0
	}
	copyCStrPtr(unsafe.Pointer(&v4.wall[0]), buf)
	if nox_xxx_mapGenReadLine_51E540(a3, (*C.uint8_t)(buf)) == 0 {
		return 0
	}
	copyCStrPtr(unsafe.Pointer(&v4.floor[0]), buf)
	v5 := a1.items
	if v5 != nil {
		for i := v5.next; i != nil; i = i.next {
			v5 = i
		}
		v5.next = v4
	} else {
		a1.items = v4
	}
	return 1
}
