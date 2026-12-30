package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server/mapio"
)

func TestSmallLegacyFiles306(t *testing.T) {
	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	writeI32 := func(v int32) { writeU32(uint32(v)) }

	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(1000)

	origNetLog := NetworkLogPrint
	NetworkLogPrint = func(str string) {
		h.Write([]byte(str))
	}
	defer func() { NetworkLogPrint = origNetLog }()

	// 1. Recon functions: nox_xxx_reconStart_41E400, sub_41E470, nox_xxx_reconAttempt_41E390
	{
		orig52 := ctest306_get_528252()
		orig56 := ctest306_get_528256()
		orig60 := ctest306_get_528260()
		orig64 := ctest306_get_528264()
		defer func() {
			ctest306_set_528252(orig52)
			ctest306_set_528256(orig56)
			ctest306_set_528260(orig60)
			ctest306_set_528264(orig64)
		}()
		ctest306_set_528252(0)
		ctest306_set_528256(0)
		ctest306_set_528260(0)
		ctest306_set_528264(0)

		ctest_nox_xxx_reconStart_41E400()
		writeU32(ctest306_get_528252())
		writeU32(ctest306_get_528256())
		writeU32(ctest306_get_528260())
		writeU32(ctest306_get_528264())

		// Calling again should be a no-op
		s.SetFrame(2000)
		ctest_nox_xxx_reconStart_41E400()
		writeU32(ctest306_get_528260())
		writeU32(ctest306_get_528264())

		// sub_41E470
		r := ctest_sub_41E470()
		writeI32(r)
		writeU32(ctest306_get_528256())
		writeU32(ctest306_get_528260())

		// nox_xxx_reconAttempt_41E390 when 528256 == 1 -> returns 1
		ctest306_set_528256(1)
		writeI32(ctest_nox_xxx_reconAttempt_41E390())
		// when 528252 == 0 -> returns 0
		ctest306_set_528252(0)
		writeI32(ctest_nox_xxx_reconAttempt_41E390())
	}

	// 2. sub_420230, sub_420360, sub_41D670, sub_41D6C0
	{
		origHead := ctest306_get_534808()
		defer ctest306_set_534808(origHead)
		ctest306_set_534808(0)

		outHost, freeHost := alloc.Make([]byte{}, 128)
		defer freeHost()
		outPort, freePort := alloc.New(uint16(0))
		defer freePort()

		writeI32(ctest_sub_420230(nil, outPort))
		writeI32(ctest_sub_420230(&outHost[0], nil))
		writeI32(ctest_sub_420230(&outHost[0], outPort))
		writeI32(ctest_sub_420360(nil, outPort))
		writeI32(ctest_sub_420360(&outHost[0], nil))
		writeI32(ctest_sub_420360(&outHost[0], outPort))
		writeI32(ctest_sub_41D670(&outHost[0]))
		writeI32(ctest_sub_41D6C0())

		// Build a 2-node linked list
		node1, freeN1 := alloc.Make([]byte{}, 256)
		defer freeN1()
		node2, freeN2 := alloc.Make([]byte{}, 256)
		defer freeN2()

		// node1: GAM / "Quest gameres server" / "x;quest.host;4455"
		*(*uint32)(unsafe.Pointer(&node1[20])) = uint32(uintptr(unsafe.Pointer(&node2[0])))
		copy(node1[24:], "Quest gameres server\x00")
		copy(node1[95:], "GAM\x00")
		copy(node1[100:], "x;quest.host;4455\x00")

		// node2: LAD / "a;lad.host;7788"
		*(*uint32)(unsafe.Pointer(&node2[20])) = 0
		copy(node2[95:], "LAD\x00")
		copy(node2[100:], "a;lad.host;7788\x00")

		ctest306_set_534808(uint32(uintptr(unsafe.Pointer(&node1[0]))))

		writeI32(ctest_sub_420230(&outHost[0], outPort))
		h.Write([]byte(alloc.GoString((*byte)(unsafe.Pointer(&outHost[0])))))
		writeU32(uint32(*outPort))

		// Test sub_420360 with quest flag 4096
		origFlags := noxflags.GetGame()
		noxflags.SetGame(noxflags.GameFlag(4096))
		writeI32(ctest_sub_420360(&outHost[0], outPort))
		h.Write([]byte(alloc.GoString((*byte)(unsafe.Pointer(&outHost[0])))))
		writeU32(uint32(*outPort))
		noxflags.ResetGame()
		noxflags.SetGame(origFlags)
	}

	// 3. sub_41CAC0 with non-existent file
	{
		fname, freeF := alloc.CString("/nonexistent_file_306.dat")
		defer freeF()
		buf, freeB := alloc.Make([]byte{}, 64)
		defer freeB()
		ctest_sub_41CAC0(fname, unsafe.Pointer(&buf[0]))
		writeU32(uint32(buf[0]))
	}

	// 4. Polygon functions
	{
		origNextAngle := ctest306_get_nextAngle()
		origNextIdx := ctest306_get_nextIdx()
		origPolyCnt := *memmap.PtrUint16(0x5D4594, 588072)
		origRayCnt := *memmap.PtrUint32(0x5D4594, 588080)
		defer func() {
			ctest306_set_nextAngle(origNextAngle)
			ctest306_set_nextIdx(origNextIdx)
			*memmap.PtrUint16(0x5D4594, 588072) = origPolyCnt
			*memmap.PtrUint32(0x5D4594, 588080) = origRayCnt
		}()

		// sub_4214D0 with count < 3
		*memmap.PtrUint16(0x5D4594, 588072) = 2
		ctest_sub_4214D0()
		writeU32(uint32(*memmap.PtrUint16(0x5D4594, 588072)))

		// Set up 4 vertices (indices 1..4) forming square [100,200]x[100,200]
		type vert struct {
			id     uint32
			x, y   float32
			active uint32
		}
		verts := [4]vert{
			{1, 100, 100, 1},
			{2, 200, 100, 1},
			{3, 200, 200, 1},
			{4, 100, 200, 1},
		}
		var savedVerts [4]vert
		for i := 0; i < 4; i++ {
			vp := (*vert)(memmap.PtrOff(0x5D4594, 535844+16*uintptr(i+1)))
			savedVerts[i] = *vp
			*vp = verts[i]
		}
		defer func() {
			for i := 0; i < 4; i++ {
				vp := (*vert)(memmap.PtrOff(0x5D4594, 535844+16*uintptr(i+1)))
				*vp = savedVerts[i]
			}
		}()
		ctest306_set_nextAngle(5)

		// sub_420E80: near vertex 2 (200, 100)
		vFound := ctest_sub_420E80(198, 101, 100)
		baseV1 := uintptr(memmap.PtrOff(0x5D4594, 535844+16))
		if vFound != 0 {
			writeU32(uint32(vFound - baseV1))
		} else {
			writeU32(0xFFFFFFFF)
		}
		// far away -> 0
		writeU32(uint32(ctest_sub_420E80(900, 900, 10)))

		// Set up polygon 1 at (0x5D4594, 552228 + 140*1 = 552368)
		idxArr, freeIdx := alloc.Make([]uint32{}, 4)
		defer freeIdx()
		idxArr[0], idxArr[1], idxArr[2], idxArr[3] = 1, 2, 3, 4

		poly1 := memmap.PtrOff(0x5D4594, 552228+140)
		var savedPoly [140]byte
		copy(savedPoly[:], unsafe.Slice((*byte)(poly1), 140))
		defer copy(unsafe.Slice((*byte)(poly1), 140), savedPoly[:])

		clear(unsafe.Slice((*byte)(poly1), 140))
		pU32 := unsafe.Slice((*uint32)(poly1), 35)
		pU32[20] = 1   // polygon id
		pU32[21] = 1   // active
		pU32[22] = 100 // minX
		pU32[23] = 100 // minY
		pU32[24] = 200 // maxX
		pU32[25] = 200 // maxY
		pU32[27] = uint32(uintptr(unsafe.Pointer(&idxArr[0])))
		pU32[29] = 0xFFFFFFFF                  // enter script = -1
		pU32[31] = 0xFFFFFFFF                  // exit script = -1
		*(*uint16)(unsafe.Add(poly1, 128)) = 4 // vertex count
		*(*byte)(unsafe.Add(poly1, 130)) = 7   // field 130

		ctest306_set_nextIdx(2)
		*memmap.PtrUint32(0x5D4594, 588080) = 0

		// nox_xxx_polygon_421660
		ptIn, freePtIn := alloc.Make([]int32{}, 2)
		defer freePtIn()
		ptIn[0], ptIn[1] = 150, 150

		ptOut, freePtOut := alloc.Make([]int32{}, 2)
		defer freePtOut()
		ptOut[0], ptOut[1] = 50, 50

		writeI32(ctest_nox_xxx_polygon_421660((*mapio.Int2)(unsafe.Pointer(&ptIn[0])), nil))
		writeI32(ctest_nox_xxx_polygon_421660((*mapio.Int2)(unsafe.Pointer(&ptIn[0])), (*mapio.MapPolygon)(poly1)))
		writeI32(ctest_nox_xxx_polygon_421660((*mapio.Int2)(unsafe.Pointer(&ptOut[0])), (*mapio.MapPolygon)(poly1)))

		// nox_xxx_polygonGetIdxA_421790 & nox_xxx_polygonIsPlayerInPolygon_4217B0
		writeI32(ctest_nox_xxx_polygonGetIdxA_421790((*int2)(unsafe.Pointer(&ptIn[0])), 0))
		writeI32(ctest_nox_xxx_polygonGetIdxA_421790((*int2)(unsafe.Pointer(&ptIn[0])), 1))
		writeI32(ctest_nox_xxx_polygonGetIdxA_421790((*int2)(unsafe.Pointer(&ptOut[0])), 0))
		pRes := ctest_nox_xxx_polygonIsPlayerInPolygon_4217B0((*int2)(unsafe.Pointer(&ptIn[0])), 0)
		if pRes == poly1 {
			writeU32(1)
		} else {
			writeU32(0)
		}

		// sub_421880 & sub_421990
		ptEdge, freePtEdge := alloc.Make([]int32{}, 2)
		defer freePtEdge()
		ptEdge[0], ptEdge[1] = 102, 150
		writeI32(ctest_sub_421880((*mapio.Int2)(unsafe.Pointer(&ptEdge[0])), (*mapio.MapPolygon)(poly1), 10.0))
		writeI32(ctest_sub_421880((*mapio.Int2)(unsafe.Pointer(&ptOut[0])), (*mapio.MapPolygon)(poly1), 5.0))
		if ctest_sub_421990((*int2)(unsafe.Pointer(&ptEdge[0])), 10.0, 0) == poly1 {
			writeU32(1)
		} else {
			writeU32(0)
		}
		if ctest_sub_421990((*int2)(unsafe.Pointer(&ptOut[0])), 5.0, 1) == nil {
			writeU32(1)
		} else {
			writeU32(0)
		}

		// sub_421F10: with enter/exit == -1 -> nil; with enter = 1 -> poly1
		if ctest_sub_421F10((*mapio.Int2)(unsafe.Pointer(&ptIn[0])), 0) == nil {
			writeU32(1)
		} else {
			writeU32(0)
		}
		pU32[29] = 1
		if ctest_sub_421F10((*mapio.Int2)(unsafe.Pointer(&ptIn[0])), 0) == poly1 {
			writeU32(1)
		} else {
			writeU32(0)
		}
		pU32[29] = 0xFFFFFFFF

		// nox_xxx_polygonDrawColor_421B80 with *getMemU32Ptr(0x852978, 8) == 0
		orig852 := *memmap.PtrUint32(0x852978, 8)
		*memmap.PtrUint32(0x852978, 8) = 0
		ctest_nox_xxx_polygonDrawColor_421B80()
		*memmap.PtrUint32(0x852978, 8) = orig852

		// nox_xxx_questCheckSecretArea_421C70
		ctest_nox_xxx_questCheckSecretArea_421C70(nil)
		obj, freeObj := alloc.Make([]byte{}, 1024)
		defer freeObj()
		ud, freeUD := alloc.Make([]byte{}, 512)
		defer freeUD()
		pl, freePl := alloc.Make([]byte{}, 4096)
		defer freePl()
		*(*uint32)(unsafe.Pointer(&obj[748])) = uint32(uintptr(unsafe.Pointer(&ud[0])))
		*(*uint32)(unsafe.Pointer(&ud[276])) = uint32(uintptr(unsafe.Pointer(&pl[0])))
		obj[8] = 4 // player class
		*(*float32)(unsafe.Pointer(&obj[56])) = 150
		*(*float32)(unsafe.Pointer(&obj[60])) = 150
		*(*float32)(unsafe.Pointer(&obj[72])) = 140
		*(*float32)(unsafe.Pointer(&obj[76])) = 140
		pl[2064] = 1
		*(*uint32)(unsafe.Pointer(&pl[3664])) = 0
		ctest_nox_xxx_questCheckSecretArea_421C70((*nox_object_t)(unsafe.Pointer(&obj[0])))
		writeU32(*(*uint32)(unsafe.Pointer(&pl[3664])))
		writeU32(uint32(pl[3668]))
		writeU32(pU32[34])

		// nox_xxx_monsterPolygonEnter_421FF0
		obj[8] = 2                                     // monster class
		*(*int32)(unsafe.Pointer(&ud[0])) = -559023410 // 0xDEADFACE
		ctest_nox_xxx_monsterPolygonEnter_421FF0((*nox_object_t)(unsafe.Pointer(&obj[0])))
		writeI32(*(*int32)(unsafe.Pointer(&ud[0])))
		// Move monster outside
		*(*float32)(unsafe.Pointer(&obj[56])) = 50
		*(*float32)(unsafe.Pointer(&obj[60])) = 50
		ctest_nox_xxx_monsterPolygonEnter_421FF0((*nox_object_t)(unsafe.Pointer(&obj[0])))
		writeI32(*(*int32)(unsafe.Pointer(&ud[0])))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "355e03a82abbdb50faca488c5181b1646aefa415"
	if got != want {
		t.Fatalf("hash mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}
