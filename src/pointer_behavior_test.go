package opennox

import (
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestLoadRect(t *testing.T) {
	raw := [4]int32{-10, 20, 35, 80}
	got := loadRect(unsafe.Pointer(&raw[0]))
	want := image.Rect(-10, 20, 35, 80)
	if got != want {
		t.Fatalf("loadRect=%v want %v", got, want)
	}
	// Verify reversed coords normalize via image.Rect just like production.
	rev := [4]int32{50, 40, 10, 5}
	if got := loadRect(unsafe.Pointer(&rev[0])); got != image.Rect(10, 5, 50, 40) {
		t.Fatalf("loadRect(reversed)=%v want (10,5)-(50,40)", got)
	}
}

func TestSub4280E0DiamondHit(t *testing.T) {
	// corners: [0]=top, [1]=left, [2]=right, [3]=bottom of a diamond centered at (10,10) with radius 10.
	corners := [4]image.Point{
		{X: 10, Y: 0},  // top
		{X: 0, Y: 10},  // left
		{X: 20, Y: 10}, // right
		{X: 10, Y: 20}, // bottom
	}
	ptr := unsafe.Pointer(&corners[0])
	cases := []struct {
		pt   image.Point
		want bool
	}{
		{image.Pt(10, 10), true},  // center
		{image.Pt(10, 0), true},   // top corner
		{image.Pt(0, 10), true},   // left corner
		{image.Pt(20, 10), true},  // right corner
		{image.Pt(10, 20), true},  // bottom corner
		{image.Pt(5, 5), true},    // upper-left edge
		{image.Pt(15, 5), true},   // upper-right edge
		{image.Pt(5, 15), true},   // lower-left edge
		{image.Pt(15, 15), true},  // lower-right edge
		{image.Pt(4, 5), false},   // outside upper-left diagonal
		{image.Pt(16, 5), false},  // outside upper-right diagonal
		{image.Pt(4, 15), false},  // outside lower-left diagonal
		{image.Pt(16, 15), false}, // outside lower-right diagonal
		{image.Pt(-1, 10), false}, // outside left bounding box
		{image.Pt(21, 10), false}, // outside right bounding box
		{image.Pt(10, -1), false}, // outside top bounding box
		{image.Pt(10, 21), false}, // outside bottom bounding box
	}
	for _, tc := range cases {
		if got := sub_4280E0(tc.pt, (*image.Point)(ptr)); got != tc.want {
			t.Errorf("sub_4280E0(%v) = %v, want %v", tc.pt, got, tc.want)
		}
	}
}

func TestMapSetDataDefault(t *testing.T) {
	// Save and restore affected memmap regions.
	s0 := (*[58]byte)(unsafe.Pointer(getSettings2ByInd(0)))
	s1 := (*[58]byte)(unsafe.Pointer(getSettings2ByInd(1)))
	origS0, origS1 := *s0, *s1
	sinfo := getServerSettings()
	origInfo := *sinfo
	orig371684 := memmap.Uint8(0x5D4594, 371684)
	orig371696 := memmap.Uint32(0x5D4594, 371696)
	origCur := getCurrentSettings2Ind()
	t.Cleanup(func() {
		*s0 = origS0
		*s1 = origS1
		*sinfo = origInfo
		*memmap.PtrUint8(0x5D4594, 371684) = orig371684
		*memmap.PtrUint32(0x5D4594, 371696) = orig371696
		setCurrentSettings2Ind(origCur)
	})

	// Fill both 58-byte Settings2 slots with non-zero sentinels.
	for i := range s0 {
		s0[i] = 0xAA
		s1[i] = 0xBB
	}
	*memmap.PtrUint8(0x5D4594, 371684) = 7
	*memmap.PtrUint32(0x5D4594, 371696) = 99
	setCurrentSettings2Ind(1)

	nox_xxx_mapSetDataDefault_416500()

	var zero58 [58]byte
	if *s0 != zero58 || *s1 != zero58 {
		t.Fatalf("Settings2 slots were not zeroed completely")
	}
	if memmap.Uint8(0x5D4594, 371684) != 0 || memmap.Uint32(0x5D4594, 371696) != 0 || getCurrentSettings2Ind() != 0 {
		t.Fatalf("auxiliary defaults not reset")
	}
	if *(*uint16)(unsafe.Pointer(&sinfo.RestrictedPingMind105)) != math.MaxUint16 ||
		*(*uint16)(unsafe.Pointer(&sinfo.RestrictedPingMax107)) != math.MaxUint16 ||
		sinfo.Field101 != math.MaxUint8 ||
		sinfo.Field52 != 32 || sinfo.Field53 != 32 ||
		*(*uint32)(unsafe.Pointer(&sinfo.BroadcastGestures62)) != 1 ||
		*(*uint32)(unsafe.Pointer(&sinfo.PlayerSkeletons58)) != 0 ||
		*(*uint32)(unsafe.Pointer(&sinfo.AudioThreshold)) != 20 {
		t.Fatalf("unexpected server.Settings defaults: %+v", *sinfo)
	}
	_ = server.Settings{}
}
