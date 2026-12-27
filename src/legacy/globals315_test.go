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

func TestGlobals315TileImgAndFloorColumn(t *testing.T) {
	// 1. g315TileImg indexes d.data_32 at subIdx + d.field_46.
	defs := cvar(ctestvar_nox_tile_defs_arr()).restored(t)
	_ = defs
	imgs, freeImgs := alloc.Make([]uint32{}, 8)
	defer freeImgs()
	for i := range imgs {
		imgs[i] = uint32(0x1000 + i)
	}
	nox_tile_defs_arr[3].data_32 = (**_Ctype_nox_video_bag_image_t)(unsafe.Pointer(&imgs[0]))
	nox_tile_defs_arr[3].field_46 = 2
	if got := uint32(g315TileImg(3, 4)); got != 0x1006 {
		t.Fatalf("g315TileImg(3, 4) = %#x, want 0x1006", got)
	}

	// 2. floorColumn indexes ptr_5D4594_2650668[x] and returns 128 cells.
	grid := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	_ = grid
	cols, freeCols := alloc.Make([]*_Ctype_obj_5D4594_2650668_t{}, 128)
	defer freeCols()
	colCells, freeCells := alloc.Make([]floorCell{}, 128)
	defer freeCells()
	colCells[7].Flags = 3
	colCells[7].First.Tile = 9
	colCells[7].Second.Image = 11
	cols[5] = (*_Ctype_obj_5D4594_2650668_t)(unsafe.Pointer(&colCells[0]))
	ptr_5D4594_2650668 = &cols[0]

	gotCol := floorColumn(5)
	if len(gotCol) != 128 || gotCol[7].Flags != 3 || gotCol[7].First.Tile != 9 || gotCol[7].Second.Image != 11 {
		t.Fatalf("floorColumn(5)[7] = %+v (len=%d)", gotCol[7], len(gotCol))
	}
}
