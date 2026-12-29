package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/audio"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/ccall"
)

// Functions of the drivers of the audio (their allocations, and their removals of their list with
// their frees), of the frees of the channels, of the stops of the voices of the channel of the
// dialogs, and of the starts of the samples of the voices of the sounds, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

func sub_431290() {
	// Stops all the voices of the channel of the dialogs (at 805984), of one.
	if dword_5d4594_805984 != nil {
		sub_487970(int32(uintptr(dword_5d4594_805984)), -1)
	}
}

func sub_487070(lpMem unsafe.Pointer) {
	// Removes the driver from its list (sub_487090), frees it (sub_487030), and clears the flag of
	// the drivers (at 1193332).
	sub_487090((**uint32)(lpMem))
	sub_487030((*nox_audio_driver_t)(lpMem))
	*memmap.PtrUint32(0x5D4594, 1193332) = 0
}

type audioDriverVtable struct {
	_    [5]unsafe.Pointer
	Init unsafe.Pointer
	_    [2]unsafe.Pointer
	Free unsafe.Pointer
}

func sub_486FE0(a1 int32) *nox_audio_driver_t {
	// Allocates a driver of the definition a1 (zeroed: the memset of the C code after its calloc,
	// and its clear of the count at 16, are of no change; of none, it crashes, as in C): of its
	// links empty, and of the definition (at 12). Of the function of the definition (at 20) of the
	// driver: of 0, the driver; else it frees it (sub_487030), for none.
	v1 := nativeAlloc[nox_audio_driver_t]()
	sub_425770(unsafe.Pointer(v1))
	v1.field_12 = intPtr(a1)
	if ccall.CallIntPtr((*audioDriverVtable)(intPtr(a1)).Init, unsafe.Pointer(v1)) == 0 {
		return v1
	}
	sub_487030(v1)
	return nil
}

func audioChannelSlot(driver *nox_audio_driver_t, index int) **nox_audio_channel_t {
	if index >= 0 && index < len(driver.channels) {
		return &driver.channels[index]
	}
	// Driver callbacks can change both the base and the signed index.
	base := unsafe.Pointer(&driver.channels[0])
	return (**nox_audio_channel_t)(unsafe.Add(base, index*int(unsafe.Sizeof(driver.channels[0])))) //pointeraudit:ignore Native drivers may pass an interior base with slots outside the inline array.
}

func sub_4872C0(lpMem *nox_audio_channel_t) {
	// Frees the channel: frees all its voices (sub_487910), calls the function of the definition
	// (at 32 of the one at 12) of its driver (at 20) of it, then clears its slot of the driver (of
	// its index at 24, signed; of the driver and the index read again), and uncounts it of the
	// driver (at 16, read again; of 0 at least, signed).
	sub_487910(int32(uintptr(unsafe.Pointer(lpMem))), -1)
	ccall.CallVoidPtr((*audioDriverVtable)(lpMem.field_20.field_12).Free, unsafe.Pointer(lpMem))

	// (As a word: signed index can point outside channels[] into non-pointer fields.)
	*(*uintptr)(unsafe.Pointer(audioChannelSlot(lpMem.field_20, int(int32(lpMem.field_24))))) = 0
	v1 := lpMem.field_20
	v2 := int32(v1.field_16 - 1)
	v1.field_16 = uint32(v2)
	if v2 < 0 {
		lpMem.field_20.field_16 = 0
	}
	alloc.FreePinned(unsafe.Pointer(lpMem))
}

func sub_452490(a1 *uint32) int32 {
	// Starts the sample of the voice of the sound a1 (at 176; of the sound as its owner at 152,
	// else 0): sets the sample of the voice to the one of the sound (at 296, sub_4BDB90), the
	// state of the sound (at 28) to 3 and its flag 2 (at 24), and clears its sample. Then it
	// starts the sample of its voice (read again, sub_4BDB40): of 0, 1; else it sets back its
	// state to 1 and its sample, and clears its flag 2 (of its flags read again), for 0.
	type soundWithVoice struct {
		_      [24]byte
		Flags  uint32
		State  uint32
		_      [144]byte
		Voice  *nox_audio_voice_t
		_      [116]byte
		Sample *uint32
	}
	s := (*soundWithVoice)(unsafe.Pointer(a1))
	v1 := s.Voice
	if uint32(uintptr(unsafe.Pointer(s))) != uint32(v1.field_152) {
		return 0
	}
	v3 := s.Sample
	(*audio.Voice)(unsafe.Pointer(v1)).SetSample((*audio.SampleBufHeader)(unsafe.Pointer(v3)))
	s.State = 3
	s.Flags |= 2
	s.Sample = nil
	if sub_4BDB40(int32(uintptr(unsafe.Pointer(s.Voice)))) == 0 {
		return 1
	}
	s.State = 1
	s.Sample = v3
	s.Flags &^= 2
	return 0
}
