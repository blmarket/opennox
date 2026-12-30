package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles303(t *testing.T) {
	g2576 := cvar(ctestvar_dword_8531A0_2576_303()).restored(t)
	gGuiFlag := cvar(ctestvar_nox_client_gui_flag_1556112_303()).restored(t)
	mem852978 := cvar(memmap.PtrOff(0x852978, 8), 4).restored(t)
	mem1096312 := cvar(memmap.PtrOff(0x5D4594, 1096312), 4).restored(t)
	_ = mem852978
	_ = mem1096312

	h := sha1.New()

	// 1. nox_xxx_guiHealthManaTubeProc_472100
	for _, msg := range []int32{8, 12, 16, 0, 99} {
		fmt.Fprintf(h, "%d,", ctest_nox_xxx_guiHealthManaTubeProc_472100(0, msg))
	}

	// 2. sub_472280 (nil when dword_8531A0_2576 == 0)
	stU32(g2576.ptr(0), 0, 0)
	fmt.Fprintf(h, "%v,", ctest_sub_472280() == nil)

	// 3. sub_472540 (no polygons -> returns 1)
	{
		spr, freeSpr := alloc.Calloc(1, 64)
		defer freeSpr()
		stU32(spr, 12, 100)
		stU32(spr, 16, 200)
		*memmap.PtrUint32(0x852978, 8) = 0
		*memmap.PtrUint32(0x5D4594, 1096312) = 0
		fmt.Fprintf(h, "%d,", ctest_sub_472540(int32(uintptr(spr))))
	}

	// 4. nox_xxx_drawMinimapAndLines_4738E0 (when nox_client_gui_flag_1556112 == 1 -> returns 1)
	stU32(gGuiFlag.ptr(0), 0, 1)
	fmt.Fprintf(h, "%d,", ctest_nox_xxx_drawMinimapAndLines_4738E0())

	// 5. nox_xxx_drawWalls_473C10 (early returns for nil and flag&1 == 0)
	{
		vp, freeVp := alloc.Calloc(1, 128)
		defer freeVp()
		ctest_nox_xxx_drawWalls_473C10((*nox_draw_viewport_t)(vp), nil)
		wall, freeWall := alloc.Calloc(1, 64)
		defer freeWall()
		stU8(wall, 4, 0)
		ctest_nox_xxx_drawWalls_473C10((*nox_draw_viewport_t)(vp), (*server.Wall)(wall))
		fmt.Fprintf(h, "%d,", ldU8(wall, 4))
	}

	// 6. nox_xxx_drawAllMB_475810_draw_B
	{
		vp, freeVp := alloc.Calloc(1, 128)
		defer freeVp()
		neg100 := int32(-100)
		stU32(vp, 24, uint32(neg100)) // field_6
		stU32(vp, 28, uint32(neg100)) // field_7
		fmt.Fprintf(h, "%d,", ctest_nox_xxx_drawAllMB_475810_draw_B((*nox_draw_viewport_t)(vp)))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "6e77c08dbc96aa05b1fb9dc8330c714ec1f1a71d"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
