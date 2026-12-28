package legacy

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestSmallLegacyFiles297(t *testing.T) {
	g805984 := cvar(ctestvar_dword_5d4594_805984()).restored(t)
	gAllocSP := cvar(ctestvar_nox_alloc_screenParticles_806044()).restored(t)
	memSeq := cvar(memmap.PtrOff(0x5D4594, 741660), 20).restored(t)
	memTags := cvar(memmap.PtrOff(0x587000, 71488), 160).restored(t)
	_ = memSeq
	_ = memTags

	h := sha1.New()

	// 1. sub_42AC50 with *a2 < 15 -> returns nil, sets *a2 = -2
	{
		buf, freeBuf := alloc.Calloc(1, 16)
		defer freeBuf()
		szPtr, freeSz := alloc.Malloc(4)
		defer freeSz()
		stU32(szPtr, 0, 10)
		ret := ctest_sub_42AC50(buf, szPtr)
		fmt.Fprintf(h, "%v,%d,", ret == nil, ldI32(szPtr, 0))
	}

	// 2. sub_42ADA0 (cases 0, 1, 2)
	{
		st, freeSt := alloc.Calloc(1, 700)
		defer freeSt()
		outLen, freeOutLen := alloc.Malloc(4)
		defer freeOutLen()

		stU16(st, 6, 1) // 1 player
		stU32(st, 8, 8)
		stU32(st, 12, 1234)
		stU32(st, 16, 5678)
		stU32(st, 20, 2)
		stU8(st, 24, 1)
		stU8(st, 25, 2)
		stU8(st, 26, 1)
		stU32(st, 28, 300)
		stU32(st, 32, 25)
		stU32(st, 36, 600)
		stU8(st, 40, 3)
		stU32(st, 44, 1)
		stU32(st, 48, 10)
		stU32(st, 52, 2)
		stU32(st, 56, 16)
		stU8(st, 60, 4)
		stU8(st, 61, 5)
		stU32(st, 64, 0x11)
		stU32(st, 68, 0x22)
		stU32(st, 72, 0x33)
		stU8(st, 84, 7)
		stU8(st, 85, 8)
		stU8(st, 86, 9)
		stU32(st, 88, 0x44)
		stU32(st, 92, 0x55)
		copy(unsafe.Slice((*byte)(unsafe.Add(st, 96)), 16), "estate\x00")
		copy(unsafe.Slice((*byte)(unsafe.Add(st, 352)), 16), "TestGame\x00")

		// Player arrays for cases 1 and 2
		namePtrs, freeNamePtrs := alloc.Calloc(1, 4)
		defer freeNamePtrs()
		name0, freeName0 := alloc.Calloc(1, 16)
		defer freeName0()
		copy(unsafe.Slice((*byte)(name0), 10), "Hero1\x00")
		stU32(namePtrs, 0, uint32(uintptr(name0)))

		ips, freeIps := alloc.Calloc(1, 4)
		defer freeIps()
		stU32(ips, 0, 0x01020304)
		cnl, freeCnl := alloc.Calloc(1, 4)
		defer freeCnl()
		stU32(cnl, 0, 42)
		cll, freeCll := alloc.Calloc(1, 4)
		defer freeCll()
		stU8(cll, 0, 2)
		cmp, freeCmp := alloc.Calloc(1, 4)
		defer freeCmp()
		stU8(cmp, 0, 1)
		dur, freeDur := alloc.Calloc(1, 4)
		defer freeDur()
		stU32(dur, 0, 99)
		par, freePar := alloc.Calloc(1, 4)
		defer freePar()
		stU8(par, 0, 3)
		extra, freeExtra := alloc.Calloc(1, 8)
		defer freeExtra()
		stU32(extra, 0, 0xAABBCCDD)

		stU32(st, 608, uint32(uintptr(namePtrs)))
		stU32(st, 612, uint32(uintptr(ips)))
		stU32(st, 616, uint32(uintptr(cnl)))
		stU32(st, 620, uint32(uintptr(cll)))
		stU32(st, 624, uint32(uintptr(cmp)))
		stU32(st, 628, uint32(uintptr(dur)))
		stU32(st, 632, uint32(uintptr(par)))
		stU32(st, 636, uint32(uintptr(extra)))

		for _, mode := range []int32{0, 1, 2} {
			stU32(outLen, 0, 0)
			pkt := ctest_sub_42ADA0(int32(uintptr(st)), mode, 2, outLen)
			n := ldU32(outLen, 0)
			fmt.Fprintf(h, "%d:%v:", n, pkt != nil)
			if pkt != nil {
				h.Write(unsafe.Slice((*byte)(pkt), n))
				ctest_free297(pkt)
			}
		}
	}

	// 3. sub_42B810
	{
		st, freeSt := alloc.Calloc(1, 700)
		defer freeSt()
		outLen, freeOutLen := alloc.Malloc(4)
		defer freeOutLen()

		stU16(st, 0, 1) // 1 player
		stU32(st, 4, 1111)
		stU32(st, 8, 2222)
		stU32(st, 12, 3)
		stU8(st, 16, 1)
		stU32(st, 20, 500)
		copy(unsafe.Slice((*byte)(unsafe.Add(st, 24)), 16), "war01\x00")
		copy(unsafe.Slice((*byte)(unsafe.Add(st, 280)), 16), "QuestRun\x00")

		namePtrs, freeNamePtrs := alloc.Calloc(1, 4)
		defer freeNamePtrs()
		name0, freeName0 := alloc.Calloc(1, 16)
		defer freeName0()
		copy(unsafe.Slice((*byte)(name0), 10), "Mage2\x00")
		stU32(namePtrs, 0, uint32(uintptr(name0)))

		u32arrs := make([]unsafe.Pointer, 10)
		for i := range u32arrs {
			p, f := alloc.Calloc(1, 4)
			defer f()
			stU32(p, 0, uint32(100+i))
			u32arrs[i] = p
		}
		stU32(st, 134*4, uint32(uintptr(namePtrs)))
		for i := 0; i < 9; i++ {
			stU32(st, (135+i)*4, uint32(uintptr(u32arrs[i])))
		}
		stU32(st, 144*4, uint32(uintptr(u32arrs[9])))

		*memmap.PtrUint32(0x5D4594, 741672) = 5
		pkt := ctest_sub_42B810(st, outLen)
		n := ldU32(outLen, 0)
		fmt.Fprintf(h, "%d:%v:%d:", n, pkt != nil, memmap.Uint32(0x5D4594, 741672))
		if pkt != nil {
			h.Write(unsafe.Slice((*byte)(pkt), n))
			ctest_free297(pkt)
		}
	}

	// 4. sub_431270 (nil guard)
	stU32(g805984.ptr(0), 0, 0)
	ctest_sub_431270()

	// 5. nox_client_newScreenParticle_431540 (nil alloc & invalid kind)
	stU32(gAllocSP.ptr(0), 0, 0)
	fmt.Fprintf(h, "%v,", ctest_nox_client_newScreenParticle_431540(0, 1, 2, 3, 4, 5, 1, 2, 3, 4) == nil)
	stU32(gAllocSP.ptr(0), 0, 1) // non-nil dummy, switch default returns nil before deref
	fmt.Fprintf(h, "%v,", ctest_nox_client_newScreenParticle_431540(99, 1, 2, 3, 4, 5, 1, 2, 3, 4) == nil)
	stU32(gAllocSP.ptr(0), 0, 0)

	// 6. nox_client_screenParticlesDraw_431720(nil)
	ctest_nox_client_screenParticlesDraw_431720(nil)

	// 7. sub_439050 & sub_439D00
	fmt.Fprintf(h, "%d,", ctest_sub_439050(0, 0x17, nil, 0))
	fmt.Fprintf(h, "%d,%d,%d,",
		ctest_sub_439D00(nil, 99, 0, 0),
		ctest_sub_439D00(nil, 21, 1, 0),
		ctest_sub_439D00(nil, 21, 28, 0),
	)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "cb37e6e23d7967bddc550cdea0bcfae1b260f234"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}

func TestReportScratchAndEncodeGoSlices(t *testing.T) {
	memRNG := cvar(memmap.PtrOff(0x5D4594, 741384), 280).restored(t)
	g741648 := cvar(ctestvar_dword_5d4594_741648()).restored(t)
	g741652 := cvar(ctestvar_dword_5d4594_741652()).restored(t)
	_ = memRNG
	_ = g741648
	_ = g741652

	// Empty input through sub_42A8B0: reserves escape byte, compresses to 1 byte (< 15), returns nil and sets *a2 = -2.
	{
		szPtr, freeSz := alloc.Malloc(4)
		defer freeSz()
		stU32(szPtr, 0, 0)
		if pkt := ctest_sub_42A8B0(nil, szPtr); pkt != nil {
			ctest_free297(pkt)
			t.Fatalf("expected nil for empty input")
		}
		if got := ldI32(szPtr, 0); got != -2 {
			t.Fatalf("expected -2 for empty input, got %d", got)
		}
	}

	// Short input (< 15 bytes after compression): nil and -2.
	{
		in, freeIn := alloc.Calloc(1, 14)
		defer freeIn()
		szPtr, freeSz := alloc.Malloc(4)
		defer freeSz()
		stU32(szPtr, 0, 10)
		if pkt := ctest_sub_42A8B0(in, szPtr); pkt != nil {
			ctest_free297(pkt)
			t.Fatalf("expected nil for short input")
		}
		if got := ldI32(szPtr, 0); got != -2 {
			t.Fatalf("expected -2 for short input, got %d", got)
		}
	}

	// Escape-heavy input (every distinct byte 0..255 present, repeated twice => forces escape doubling)
	// and larger payload (> 241 bytes), verifying sub_42A8B0 produces a valid serialized packet
	// independent of Go slice lifetime after GC.
	for _, size := range []int{32, 260, 1024} {
		in, freeIn := alloc.Calloc(1, uintptr(size))
		inSlice := unsafe.Slice((*byte)(in), size)
		for i := range inSlice {
			inSlice[i] = byte(i % 256)
		}
		szPtr, freeSz := alloc.Malloc(4)
		stU32(szPtr, 0, uint32(size))
		pkt := ctest_sub_42A8B0(in, szPtr)
		outLen := ldI32(szPtr, 0)
		freeIn()
		freeSz()
		if pkt == nil || outLen <= 0 {
			t.Fatalf("size=%d: expected non-nil packet with positive length, got pkt=%v len=%d", size, pkt, outLen)
		}
		snap := append([]byte(nil), unsafe.Slice((*byte)(pkt), outLen)...)
		runtime.GC()
		if !bytes.Equal(snap, unsafe.Slice((*byte)(pkt), outLen)) {
			t.Fatalf("size=%d: packet bytes changed across GC", size)
		}
		ctest_free297(pkt)
	}
}
