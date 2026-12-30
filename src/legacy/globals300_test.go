package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles300(t *testing.T) {
	s := newTestServer(t)
	g1321800 := cvar(ctestvar_dword_5d4594_1321800_300()).restored(t)
	g1522632 := cvar(ctestvar_dword_5d4594_1522632_300()).restored(t)
	mem852978 := cvar(memmap.PtrOff(0x852978, 8), 4).restored(t)
	_ = mem852978

	h := sha1.New()

	// 1. sub_4CCD00 (gravity drop physics)
	{
		dr, freeDr := alloc.Calloc(1, 512)
		defer freeDr()
		s.SetFrame(10)
		stU32(dr, 432, 10)
		stF32(dr, 436, 50.0)
		stF32(dr, 440, 5.0)
		for f := uint32(11); f <= 30; f++ {
			s.SetFrame(f)
			r := ctest_sub_4CCD00(0, (*client.Drawable)(dr))
			fmt.Fprintf(h, "%d:%x:%x:%d:%d:%d,",
				r, ldU32(dr, 436), ldU32(dr, 440), ldU16(dr, 104), ldU8(dr, 296), ldU32(dr, 432),
			)
		}
	}

	// 2. nox_xxx_updDrawFist_4CCDB0 (bouncing fist physics)
	{
		dr, freeDr := alloc.Calloc(1, 512)
		defer freeDr()
		s.SetFrame(100)
		stU32(dr, 432, 100)
		stF32(dr, 436, 40.0)
		stF32(dr, 440, 0.0)
		stF32(dr, 444, 6.0)
		for f := uint32(101); f <= 145; f++ {
			s.SetFrame(f)
			r := ctest_nox_xxx_updDrawFist_4CCDB0(0, (*client.Drawable)(dr))
			fmt.Fprintf(h, "%d:%x:%x:%d:%d:%d,",
				r, ldU32(dr, 436), ldU32(dr, 440), ldU16(dr, 104), ldU8(dr, 296), ldU32(dr, 432),
			)
		}
	}

	// 3. sub_4CCE70..sub_4CD120 (with a2[120] = 1)
	{
		dr, freeDr := alloc.Calloc(1, 512)
		defer freeDr()
		stU32(dr, 120*4, 1)
		fmt.Fprintf(h, "%d,%d,%d,%d,%d,",
			ctest_sub_4CCE70(0, dr),
			ctest_sub_4CD090(0, dr),
			ctest_sub_4CD0C0(0, dr),
			ctest_sub_4CD0F0(0, dr),
			ctest_sub_4CD120(0, dr),
		)
	}

	// 4. sub_4C5060
	*memmap.PtrUint32(0x852978, 8) = 0
	fmt.Fprintf(h, "%d,", ctest_sub_4C5060(nil))
	*memmap.PtrUint32(0x852978, 8) = 1
	stU32(g1321800.ptr(0), 0, 0)
	fmt.Fprintf(h, "%d,", ctest_sub_4C5060(nil))

	// 5. nox_gui_newProgressBar_4CAF10 (missing 0x1000 flag -> nil)
	{
		dd, freeDd := alloc.Calloc(1, 64)
		defer freeDd()
		stU32(dd, 8, 0)
		fmt.Fprintf(h, "%v,", ctest_nox_gui_newProgressBar_4CAF10(nil, 0, 0, 0, 10, 10, (*nox_window_data)(dd)) == nil)
	}

	// 6. sub_4CC140, sub_4CC170, sub_4CC280, sub_4CC3C0
	fmt.Fprintf(h, "%d,%d,",
		ctest_sub_4CC140(nil, 0x13, 0, 0),
		ctest_sub_4CC140(nil, 0x14, 0, 0),
	)
	fmt.Fprintf(h, "%d,%d,%d,",
		ctest_sub_4CC170(0, 99, nil, 0),
		ctest_sub_4CC170(0, 21, u32Ptr(1), 0),
		ctest_sub_4CC170(0, 21, u32Ptr(5), 0),
	)
	stU32(g1522632.ptr(0), 0, 0)
	fmt.Fprintf(h, "%d,%d,",
		ctest_sub_4CC280(0),
		ctest_sub_4CC3C0(0),
	)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "a30cd6769d8c329ab3a665ff04d919bea348b1a2"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
