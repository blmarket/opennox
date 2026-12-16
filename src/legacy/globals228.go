package legacy

/*
#include <stdint.h>
#include <string.h>
#include <stdio.h>
extern void* dword_5d4594_1599588;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the reads of the words of the files of the monsters, of the mapgen and of the
// binfiles (of their comments), and the sets of the path of the file of the prefabs of the mapgen,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

// cIsSpace is isspace of the C locale: of the space and of \t, \n, \v, \f and \r.
func cIsSpace(c uint16) bool {
	return c == ' ' || c >= '\t' && c <= '\r'
}

// readWord reads a word of the file a1 to a2, zero terminated: of the bytes (of the reads of one
// byte) up to a space of the C locale, after the spaces before it, and of the comments (of two
// slashes, of the last byte of a comment skipped as the first one of the next) skipped by skip,
// restarting the word. Of the new lines read counted at 2487520 (of the lines of the mapgen) if
// lines. 1, or 0 of a last error set after a read.
func readWord(a1 *C.FILE, a2 *C.uint8_t, skip func(*C.FILE), lines bool) C.int {
	v2 := unsafe.Pointer(a2)
	v3 := uint32(0)
	// The byte read, into the first one of its 32 bits (CharType of the C code).
	var charType uint32
	v4 := true
	for {
		v5 := v3
		nox_binfile_fread_408E40((*C.char)(unsafe.Pointer(&charType)), 1, 1, a1)
		if nox_binfile_lastErr_409370(a1) == -1 {
			return 0
		}
		v3 = charType
		if lines && charType == 10 {
			*memmap.PtrUint32(0x5D4594, 2487520)++
		}
		if cIsSpace(uint16(charType)) {
			if !v4 {
				break
			}
			continue
		}
		v4 = false
		if v3 != '/' || v5 != '/' {
			*(*uint8)(v2) = uint8(v3)
			v2 = unsafe.Add(v2, 1)
		} else {
			skip(a1)
			v2 = unsafe.Pointer(a2)
			v3 = charType
			v4 = true
		}
	}
	*(*uint8)(v2) = 0
	return 1
}

//export nox_xxx_readStr_517090
func nox_xxx_readStr_517090(a1 *C.FILE, a2 *C.uint8_t) C.int {
	// Reads a word of the file of the monsters a1 to a2 (of the comments skipped to the ends of
	// their lines): 1, or 0 of a last error set.
	return readWord(a1, a2, func(f *C.FILE) { sub_517140(f) }, false)
}

//export sub_51E570
func sub_51E570(a1 *C.FILE, a2 *C.uint8_t) C.int {
	// Reads a word of the file of the mapgen a1 to a2 (of the comments skipped to the ends of
	// their lines, and of the new lines counted): 1, or 0 of a last error set.
	return readWord(a1, a2, func(f *C.FILE) { sub_51E630(f) }, true)
}

//export nox_xxx_parseString_409470
func nox_xxx_parseString_409470(a1 *C.FILE, a2 *C.uint8_t) C.int {
	// Reads a word of the binfile a1 to a2 (of the comments skipped by its skip of a line): 1, or
	// 0 of a last error set.
	return readWord(a1, a2, func(f *C.FILE) { nox_binfile_skipLine_409520(f) }, false)
}

//export sub_502A50
func sub_502A50(a1 *C.char) C.int {
	// Closes the file of the prefabs of the mapgen, and sets its path (of the buffer at
	// dword_5d4594_1599588) to a1, of up to 0x7FF bytes (of zeroes past it): 1; or to the empty
	// string (of the byte at 1599608) of none: 0.
	sub_502DF0()
	if a1 != nil {
		C.strncpy((*C.char)(C.dword_5d4594_1599588), a1, C.size_t(len(mapPathBuffer{})-1))
		return 1
	}
	(*mapPathBuffer)(C.dword_5d4594_1599588)[0] = memmap.Uint8(0x5D4594, 1599608)
	return 0
}
