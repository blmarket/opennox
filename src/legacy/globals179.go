package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions of the copies of the texts of the strings, and the checksums of the items, ported to
// Go. They keep their C names and signatures, for the C code that calls them.

type textBufRec179 struct {
	_    [636]byte
	Text uint32 // 159, 636
}

var _ = [1]struct{}{}[636-unsafe.Offsetof(textBufRec179{}.Text)]

func sub_428540(a1 int32, a2 *int8, a3 int32) uint32 {
	// Copies the a3 characters (of 16 bits) of a2 to a new text (at 636 of a1, freeing the old
	// one), and sets the count (at 741308) to a3. It is the count of the bytes copied.
	rec := (*textBufRec179)(intPtr(a1))
	if old := intPtr(int32(rec.Text)); old != nil {
		alloc.FreePinned(old)
		rec.Text = 0
	}
	buf := alloc.AllocPinned(uintptr(uint32(a3)), 2)
	rec.Text = uint32(uintptr(buf))
	var result uint32
	if n := uint32(2 * a3); n != 0 {
		copy(unsafe.Slice((*byte)(buf), n), unsafe.Slice((*byte)(unsafe.Pointer(a2)), n))
		result = n
	}
	*memmap.PtrUint32(0x5D4594, 741308) = uint32(a3)
	return uint32(result)
}

func sub_56FB60(item *nox_object_t) int32 {
	// The checksum of the item: of its net code, health, type, init data (of the size of its
	// type) and name (of the words of their bytes), or 0 of none.
	if item == nil {
		return 0
	}
	v2 := uint32(sub_4E4C00(item))
	v3 := uint32(uint16(nox_xxx_unitGetHP_4EE780(item))) ^ v2
	v4 := uint32(sub_4E4C10(item)) ^ v3
	v5 := nox_object_getInitData_4E4C30(item)
	if v6 := sub_4E4C50(item); v5 != 0 && v6 > 0 {
		v4 ^= uint32(nox_xxx_protectionStringCRC_56FAC0((*int32)(intPtr(v5)), uint32(v6)))
	}
	if v7 := sub_4E4C80(item); v7 != 0 {
		if n := cStrlen((*int8)(intPtr(v7))); n != 0 {
			v4 ^= uint32(nox_xxx_protectionStringCRC_56FAC0((*int32)(intPtr(v7)), uint32(n)))
		}
	}
	return int32(v4)
}
