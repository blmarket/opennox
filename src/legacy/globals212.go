package legacy

/*
#include <stdlib.h>
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the streams of the audio (the reads of their files and the closes of their files
// of waves), of the lists of the voices of the channels (their frees and their stops, of a kind or
// of all), and the frees of the drivers, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

type audioStream212 struct {
	_         [272]byte
	WaveFile  uint32 // 68, 272
	_         [4]byte
	CurFile   uint32 // 70, 280
	BytesLeft uint32 // 71, 284
}

type audioDriverDef212 struct {
	_       [12]byte
	Flags   uint32 // 3, 12
	_       [8]byte
	Destroy unsafe.Pointer // 6, 24
}

//export sub_486DB0
func sub_486DB0(a1 C.int, a2 *C.char, a3 C.int) C.int {
	// Reads a3 bytes (at most the count left, at 284, signed) of the current file of the stream
	// (at 280) into a2, of the count read (of 0 for none, or of no file), taken off the count left.
	s := (*audioStream212)(intPtr(a1))
	if s.CurFile == 0 {
		return 0
	}
	v4 := a3
	if a3 > C.int(s.BytesLeft) {
		v4 = C.int(s.BytesLeft)
	}
	var result C.int
	if v4 > 0 {
		result = C.int(nox_binfile_fread_raw_40ADD0(a2, 1, C.size_t(v4), (*C.FILE)(u32Ptr(s.CurFile))))
		if result < 0 {
			result = 0
		}
	}
	s.BytesLeft -= uint32(result)
	return result
}

//export sub_486E00
func sub_486E00(a1 C.int) *C.FILE {
	// Closes the file of waves of the stream (at 272, of none too), and clears it and its current
	// file (at 280). Of none.
	s := (*audioStream212)(intPtr(a1))
	result := (*C.FILE)(u32Ptr(s.WaveFile))
	s.CurFile = 0
	if result != nil {
		nox_fs_close(result)
		result = nil
		s.WaveFile = 0
	}
	return result
}

//export sub_487030
func sub_487030(lpMem *C.nox_audio_driver_t) {
	// Frees the driver, after the function of its definition (at 24 of its definition at 12) of
	// it, and the clear of the flag 1 of its definition (read again, at 12).
	p := unsafe.Pointer(lpMem)
	ccall.CallVoidPtr((*audioDriverDef212)(lpMem.field_12).Destroy, p)
	def := (*audioDriverDef212)(lpMem.field_12)
	def.Flags &^= 1
	alloc.FreePinned(p)
}

//export sub_487910
func sub_487910(a1, a2 C.int) C.int {
	// Frees the voices of the channel a1 of the kind a2 (at 12 of the voices, of -1 for all), of
	// the next voice taken before each free. Of 0.
	var cur *C.int
	v2 := sub_4877D0(a1, (*C.int)(unsafe.Pointer(&cur)))
	if v2 == nil {
		return 0
	}
	for {
		v4 := sub_4877F0(&cur)
		if a2 == -1 || C.int((*C.nox_audio_voice_t)(unsafe.Pointer(v2)).field_12) == a2 {
			sub_4BDA60(unsafe.Pointer(v2))
		}
		v2 = v4
		if v4 == nil {
			break
		}
	}
	return 0
}

//export sub_487970
func sub_487970(a1, a2 C.int) *C.int {
	// Stops the voices of the channel a1 of the kind a2 (at 12 of the voices, of -1 for all), of
	// the next voice taken before each stop. Of the result of the stop of the last voice (as a
	// pointer), or of none for no voices, or for no stop of the last voice.
	var cur *C.int
	v3 := sub_4877D0(a1, (*C.int)(unsafe.Pointer(&cur)))
	var result uintptr
	if v3 != nil {
		for {
			v5 := sub_4877F0(&cur)
			// (The C code keeps the next voice, of none at the last voice: of the result.)
			result = 0
			if a2 == -1 || C.int((*C.nox_audio_voice_t)(unsafe.Pointer(v3)).field_12) == a2 {
				result = uintptr(uint32(sub_4BDA80(C.int(uintptr(unsafe.Pointer(v3))))))
			}
			v3 = v5
			if v5 == nil {
				break
			}
		}
	}
	return (*C.int)(unsafe.Pointer(result))
}
