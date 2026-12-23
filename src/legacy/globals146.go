package legacy

/*
#include <stdlib.h>
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of the scans of the data of the updates, the collides and the deaths of the types of
// the objects, ported to Go. They keep their C names and signatures, for the C code that calls
// them. (They scan as sscanf of "%d" and "%s".)

// scanInt scans a number of p (as "%d"), of the rest of p, or not.
func scanInt(p *C.char) (C.int, *C.char, bool) {
	var end *C.char
	v := C.strtol(p, &end, 10)
	return C.int(v), end, end != p
}

// scanWord scans a word of p (as "%s", of a terminating zero), of the rest of p, or not.
func scanWord(p *C.char) ([]byte, *C.char, bool) {
	isSpace := func(c byte) bool { return c == ' ' || c >= '\t' && c <= '\r' }
	src := unsafe.Slice((*byte)(unsafe.Pointer(p)), cstrlen(unsafe.Pointer(p))+1)
	i := 0
	for isSpace(src[i]) {
		i++
	}
	start := i
	for src[i] != 0 && !isSpace(src[i]) {
		i++
	}
	w := make([]byte, i-start+1)
	copy(w, src[start:i])
	return w, (*C.char)(unsafe.Pointer(&src[i])), i != start
}

// findSoundWord is the sound of the word w (of a terminating zero).
func findSoundWord(w []byte) int {
	return nox_xxx_utilFindSound_40AF50((*C.char)(unsafe.Pointer(&w[0])))
}

//export sub_536580
func sub_536580(a1 *C.char, a2 C.int) C.int {
	// Scans the 3 numbers (at 0, 4 and 8) of a1, but those past one not scanned.
	type intTriple struct {
		V [3]uint32
	}
	p := (*intTriple)(intPtr(a2))
	s := a1
	for i := range p.V {
		v, rest, ok := scanInt(s)
		if !ok {
			break
		}
		p.V[i] = uint32(v)
		s = rest
	}
	return 1
}

//export sub_536600
func sub_536600(a1 *C.char, a2 C.int) C.int {
	// Scans the number of a1, if any.
	if v, _, ok := scanInt(a1); ok {
		*(*uint32)(intPtr(a2)) = uint32(v)
	}
	return 1
}

//export sub_536D80
func sub_536D80(a1 *C.char, a2 C.int) C.int {
	// Scans the number of a1, if any.
	if v, _, ok := scanInt(a1); ok {
		*(*uint32)(intPtr(a2)) = uint32(v)
	}
	return 1
}

//export sub_536DE0
func sub_536DE0(a1 *C.char, a2 *C.uint8_t) C.int {
	// Scans the number of a1 (of its low byte), or of the address of a1 (as the C code).
	if v, _, ok := scanInt(a1); ok {
		*a2 = C.uint8_t(v)
	} else {
		*a2 = C.uint8_t(uintptr(unsafe.Pointer(a1)))
	}
	return 1
}

//export sub_536B40
func sub_536B40(a1 *C.char, a2 C.int) C.int {
	// Scans the name (at 0) and the sound (at 128) of the words of a1. (The C code needs two words:
	// else of an uninitialized sound.)
	type nameSound struct {
		Name  [128]byte
		Sound uint32
	}
	p := (*nameSound)(intPtr(a2))
	w, rest, ok := scanWord(a1)
	if ok {
		copy(unsafe.Slice(&p.Name[0], len(w)), w)
		w, _, _ = scanWord(rest)
	}
	p.Sound = uint32(findSoundWord(w))
	return 1
}

//export sub_536DA0
func sub_536DA0(a1 *C.char, a2 *C.int) C.int {
	// Scans the sound of the word of a1. Whether of a sound. (The C code needs a word: else of an
	// uninitialized name.)
	w, _, _ := scanWord(a1)
	v := findSoundWord(w)
	*a2 = C.int(v)
	return C.int(bool2int(v != 0))
}

//export sub_5364E0
func sub_5364E0(a1 *C.char, a2 C.int) C.int {
	// Scans the word of a1 (to 16), and clears the 12. (The C code needs a word: else of an
	// uninitialized name.)
	type wordData struct {
		_       [12]byte
		Field12 uint32
		Word    [1]byte
	}
	p := (*wordData)(intPtr(a2))
	w, _, _ := scanWord(a1)
	copy(unsafe.Slice(&p.Word[0], len(w)), w)
	p.Field12 = 0
	return 1
}
