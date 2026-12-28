package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions that create protections (at random places), set rates of important messages, and set
// decay times of objects, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

func sub_56F2F0(a1 *nox_protection_t) int32 {
	// Adds the protection before a random one of the list (or as the list).
	cnt := memmap.PtrUint16(0x587000, 311204)
	if *cnt == 0 {
		*cnt++
		dword_5d4594_2516352 = uint32(uintptr(unsafe.Pointer(a1)))
		dword_5d4594_2516344 = uint32(uintptr(unsafe.Pointer(a1)))
		return 1
	}
	p := (*nox_protection_t)(intPtr(int32(dword_5d4594_2516344)))
	i := int16(nox_common_randomInt_415FA0(0, int(*cnt)-1))
	for k := int16(0); p != nil; k++ {
		if k == i {
			break
		}
		p = p.next
	}
	a1.prev = p.prev
	if dword_5d4594_2516348 == 0 {
		nullsub_31(1)
	}
	a1.next = p
	p.prev = a1
	if a1.prev != nil {
		a1.prev.next = a1
		*cnt++
	} else {
		*cnt++
		dword_5d4594_2516344 = uint32(uintptr(unsafe.Pointer(a1)))
	}
	return 1
}

func nox_xxx_protectionCreateStructForInt_56F280(a1, a2 int32) int32 {
	// Adds a protection of the key a1 and the value a2 (both with the key of the protections), and
	// them to the checksum.
	p := nativeAlloc[nox_protection_t]()
	if p == nil {
		return 0
	}
	p.prev = nil
	p.next = nil
	p.key = uint32(a1) ^ dword_5d4594_2516348
	dword_5d4594_2516328 ^= p.key
	p.value = uint32(a2) ^ dword_5d4594_2516348
	dword_5d4594_2516328 ^= p.value
	return sub_56F2F0(p)
}

func nox_xxx_protectionCreateInt_56F400(a1 int32) int32 {
	if nox_xxx_protectionCreateStructForInt_56F280(int32(dword_5d4594_2516356), a1) != 0 {
		res := int32(dword_5d4594_2516356)
		dword_5d4594_2516356++
		return res
	}
	nullsub_31(1)
	return 0
}

func sub_56F250() int32 {
	var res int32
	for i := 0; i < 7; i++ {
		res = nox_xxx_protectionCreateStructForInt_56F280(int32(dword_5d4594_2516356), 0)
		dword_5d4594_2516356++
	}
	return res
}

type importantRateRec struct {
	Mult  uint8
	Level uint8
	Rate  uint8
	_     byte
	High  uint32
	Low   uint32
}

func sub_4E4E50(a1 int32) int32 {
	// Sets the times (at 4 and 8) of the rate a1 (of 12 bytes, at 1565124) of important messages.
	rate := uint32(1)
	if dword_5d4594_2650652 == 1 {
		rate = uint32(nox_xxx_rateGet_40A6C0())
	}
	p := (*importantRateRec)(memmap.PtrOff(0x5D4594, uintptr(1565124+12*a1)))
	n := uint32(p.Level)
	if n > 2 {
		p.Low = uint32(p.Mult) * (n - 1) * (gameFPS() / rate)
	} else {
		p.Low = 0
	}
	res := n * uint32(p.Mult) * (gameFPS() / rate)
	p.High = res
	return int32(res)
}

func sub_4E4DE0() int32 {
	// Frees the important messages, and resets their acks and the 32 rates.
	if memmap.Uint32(0x5D4594, 1565508) != 0 {
		alloc.AsClass(*(*unsafe.Pointer)(memmap.PtrOff(0x5D4594, 1565508))).Free()
	}
	*memmap.PtrUint32(0x5D4594, 1565508) = 0
	cMemset(memmap.PtrOff(0x5D4594, 1565524), 0, 0x40)
	cMemset(memmap.PtrOff(0x5D4594, 1565124), 0, 384)
	dword_5d4594_1565512 = 0
	dword_5d4594_1565516 = 0
	var res int32
	rates := memmap.PtrT[[32]importantRateRec](0x5D4594, 1565124)
	for i := range rates {
		p := &rates[i]
		p.Level = 2
		p.Mult = 1
		p.Rate = uint8(nox_xxx_rateGet_40A6C0())
		res = sub_4E4E50(int32(i))
	}
	return res
}

func nox_xxx_unitSetDecayTime_511660(a1p *nox_object_t, a2 int32) int32 {
	// Adds the object to the list of decays (by 468, by their times at 136), to decay a2 frames
	// from now.
	obj := AsObjectP(unsafe.Pointer(a1p))
	if obj.ObjFlags&0x10000 != 0 {
		return int32(obj.ObjFlags)
	}
	if obj.ObjFlags&0x400000 != 0 {
		nox_xxx_decay_5116F0(a1p)
	}
	tm := gameFrame() + uint32(a2)
	obj.Field34 = gameFrame() + uint32(a2)
	var prev *server.Object
	next := AsObjectP(intPtr(int32(dword_5d4594_2386576)))
	for next != nil {
		if tm < next.Field34 {
			break
		}
		prev = next
		next = AsObjectP(intPtr(int32(next.Field117)))
	}
	if prev != nil {
		prev.Field117 = uint32(uintptr(unsafe.Pointer(a1p)))
	} else {
		dword_5d4594_2386576 = uint32(uintptr(unsafe.Pointer(a1p)))
	}
	obj.Field117 = uint32(uintptr(unsafe.Pointer(next)))
	res := uint32(obj.ObjFlags) | 0x400000
	obj.ObjFlags = object.Flags(res)
	return int32(res)
}
