package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server/xfer"
)

func TestSmallLegacyFiles308(t *testing.T) {
	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	writeI32 := func(v int32) { writeU32(uint32(v)) }

	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(75)

	// 1. ColorLight functions (4CE390..4CE960)
	{
		dr, freeDr := alloc.Make([]byte{}, 512)
		defer freeDr()
		vp, freeVp := alloc.Make([]uint32{}, 16)
		defer freeVp()
		vp[4], vp[5], vp[8], vp[9] = 0, 0, 1000, 1000

		// Set position inside viewport
		*(*uint32)(unsafe.Pointer(&dr[12])) = 200
		*(*uint32)(unsafe.Pointer(&dr[16])) = 200
		// Color array (3 colors at +178)
		dr[432] = 3
		*(*uint16)(unsafe.Pointer(&dr[258])) = 30
		dr[178], dr[179], dr[180] = 10, 20, 30
		dr[181], dr[182], dr[183] = 100, 150, 200
		dr[184], dr[185], dr[186] = 250, 50, 10
		// Intensity array (3 entries at +226)
		dr[433] = 3
		*(*uint16)(unsafe.Pointer(&dr[260])) = 20
		dr[226], dr[227], dr[228] = 10, 120, 240
		// Radius array (3 entries at +242)
		dr[434] = 3
		*(*uint16)(unsafe.Pointer(&dr[262])) = 25
		dr[242], dr[243], dr[244] = 2, 6, 10

		// Mode 1: wrap flags (1 | 4 | 0x10)
		*(*uint16)(unsafe.Pointer(&dr[176])) = 0x15
		writeI32(ctest_nox_xxx_updDrawColorlight_4CE390((*noxrender.Viewport)(unsafe.Pointer(&vp[0])), uintptr(unsafe.Pointer(&dr[0]))))
		h.Write(dr[136:176])

		// Mode 2: ping-pong mode (flags = 0), odd & even cycles
		*(*uint16)(unsafe.Pointer(&dr[176])) = 0
		s.SetFrame(110)
		ctest_nox_xxx_colorLightAlterB0ArrayColor_4CE440((*client.Drawable)(unsafe.Pointer(&dr[0])))
		ctest_nox_xxx_colorLightAlterIntensity_4CE610((*client.Drawable)(unsafe.Pointer(&dr[0])))
		writeI32(ctest_nox_xxx_colorLightAlterRadius_4CE760((*client.Drawable)(unsafe.Pointer(&dr[0]))))
		h.Write(dr[136:176])

		// sub_4CE960: rotating directional light
		*(*uint32)(unsafe.Pointer(&dr[168])) = 1
		*(*uint16)(unsafe.Pointer(&dr[176])) = 0x180
		*(*uint16)(unsafe.Pointer(&dr[268])) = 30
		*(*uint16)(unsafe.Pointer(&dr[270])) = 45
		*(*uint16)(unsafe.Pointer(&dr[272])) = 180
		ctest_sub_4CE960((*client.Drawable)(unsafe.Pointer(&dr[0])))
		h.Write(dr[136:176])

		// sub_4CE8C0 with flag 0x40 off (no-op)
		ctest_sub_4CE8C0((*client.Drawable)(unsafe.Pointer(&dr[0])))
	}

	// 2. sub_4CF060
	{
		orig := ctest308_get_1523024()
		ctest308_set_1523024(0)
		defer ctest308_set_1523024(orig)

		writeI32(ctest_sub_4CF060(0, 0x4009, nil, 0))
		writeI32(ctest_sub_4CF060(0, 23, nil, 0))
		writeI32(ctest_sub_4CF060(0, 16387, nil, 10171))
	}

	// 3. nox_xxx_interesting_xfer_4D0010 (empty uninited list)
	{
		pos, freeP := alloc.Make([]uint32{}, 2)
		defer freeP()
		writeI32(ctest_nox_xxx_interesting_xfer_4D0010((*xfer.Int2)(unsafe.Pointer(&pos[0])), 42))
	}

	// 4. sub_4D0550 & sub_4D0670
	{
		writeI32(ctest_sub_4D0550(nil))
		nofile, freeNF := alloc.CString("/nonexistent_308_rules.txt")
		defer freeNF()
		writeI32(ctest_sub_4D0670(nofile))
	}

	// 5. nox_common_maplist_add_4D0760 & nox_xxx_mapSelectFirst_4D0E00
	{
		var savedList [16]byte
		mlPtr := ctest308_maplist_ptr()
		copy(savedList[:], unsafe.Slice((*byte)(mlPtr), 16))
		defer copy(unsafe.Slice((*byte)(mlPtr), 16), savedList[:])

		ctest308_maplist_clear()
		writeI32(ctest_nox_xxx_mapSelectFirst_4D0E00())

		m1, freeM1 := alloc.Make([]byte{}, 128)
		defer freeM1()
		m2, freeM2 := alloc.Make([]byte{}, 128)
		defer freeM2()
		m3, freeM3 := alloc.Make([]byte{}, 128)
		defer freeM3()
		copy(m1[12:], "charlie\x00")
		copy(m2[12:], "alpha\x00")
		copy(m3[12:], "bravo\x00")

		ctest_nox_common_maplist_add_4D0760((*nox_map_list_item)(unsafe.Pointer(&m1[0])))
		ctest_nox_common_maplist_add_4D0760((*nox_map_list_item)(unsafe.Pointer(&m2[0])))
		ctest_nox_common_maplist_add_4D0760((*nox_map_list_item)(unsafe.Pointer(&m3[0])))

		for it := ctest308_maplist_first(); it != nil; it = ctest308_maplist_next((*nox_list_item_t)(it)) {
			h.Write([]byte(alloc.GoString((*byte)(unsafe.Add(it, 12)))))
			h.Write([]byte{','})
		}
	}

	// 6. sub_4D1210
	ctest_sub_4D1210(99)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "6de72c27a43e77a914871b5707305d6e2750b883"
	if got != want {
		t.Fatalf("hash mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}
