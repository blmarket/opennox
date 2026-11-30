package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"math"
	"testing"
)

func TestSmallLegacyFiles317(t *testing.T) {
	h := sha1.New()
	add32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}

	// 1. nox_xxx_mapFindPlayerStart_4F7AB0
	{
		oldID := ctest317_getPlayerStartID()
		defer ctest317_setPlayerStartID(oldID)
		ctest317_setPlayerStartID(123)

		var pos _Ctype_float2
		pos.field_0 = 11.0
		pos.field_4 = 22.0
		ctest_4F7AB0(&pos, nil)
		add32(math.Float32bits(float32(pos.field_0)))
		add32(math.Float32bits(float32(pos.field_4)))
	}

	// 2. nox_xxx_playerRespawn_4F7EF0 (nil object)
	{
		ret := ctest_4F7EF0(nil)
		if ret != 0 {
			add32(1)
		} else {
			add32(0)
		}
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "dfc475709bd976dcf8684804991fb1ed0b1167d5"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
