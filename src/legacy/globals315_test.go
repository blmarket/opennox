package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestSmallLegacyFiles315(t *testing.T) {
	h := sha1.New()
	add32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}

	oldPitch := ctest315_getPitch()
	defer ctest315_setPitch(oldPitch)

	const pitch = 128
	ctest315_setPitch(pitch)

	// 1. sub_4831C0 (diamond tile copy, 46 rows, 2116 src bytes)
	{
		src, freeSrc := alloc.Make([]byte{}, 2200)
		defer freeSrc()
		dst, freeDst := alloc.Make([]byte{}, 48*pitch)
		defer freeDst()
		for i := range src {
			src[i] = byte((i*37 + 13) & 0xFF)
		}
		for i := range dst {
			dst[i] = 0xAA
		}
		ret := ctest_4831C0(int32(uintptr(unsafe.Pointer(&src[0]))), int32(uintptr(unsafe.Pointer(&dst[0]))))
		add32(uint32(uint16(ret)))
		h.Write(dst[:46*pitch])
	}

	// 2. sub_484450 (diamond tile fill, 46 rows)
	{
		dst, freeDst := alloc.Make([]byte{}, 48*pitch)
		defer freeDst()
		for i := range dst {
			dst[i] = 0x55
		}
		ret := ctest_484450(0x12345678, int32(uintptr(unsafe.Pointer(&dst[0]))))
		add32(uint32(ret))
		h.Write(dst[:46*pitch])
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "fe25e97b9937550b1c5f5e6ce9457e72c07eb228"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
