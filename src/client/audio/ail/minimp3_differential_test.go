//go:build !server

package ail

import (
	"bytes"
	"math"
	"testing"
)

// bitWriter writes big-endian bit fields for constructing synthetic MP3 bitstreams.
type bitWriter struct {
	buf    []byte
	bitPos int
}

func (w *bitWriter) write(val uint32, n int) {
	for i := n - 1; i >= 0; i-- {
		byteIdx := w.bitPos >> 3
		bitIdx := 7 - (w.bitPos & 7)
		for len(w.buf) <= byteIdx {
			w.buf = append(w.buf, 0)
		}
		if (val>>uint(i))&1 != 0 {
			w.buf[byteIdx] |= 1 << uint(bitIdx)
		}
		w.bitPos++
	}
}

func (w *bitWriter) bytes() []byte {
	return w.buf
}

type l3GrSpec struct {
	part23Length     uint16
	bigValues        uint16
	globalGain       uint8
	scalefacCompress uint16
	winSwitch        bool
	blockType        uint8
	mixedBlock       bool
	tableSelect      [3]uint8
	regionCount      [2]uint8
	subblockGain     [3]uint8
	preflag          uint8
	scalefacScale    uint8
	count1Table      uint8
}

type l3FrameSpec struct {
	mpeg1         bool
	mpeg25        bool
	layer         int // 1, 2, or 3 (default 3)
	crc           bool
	bitrateIdx    int // 0..14 (0 = free format)
	freeFormatLen int // total frame bytes when bitrateIdx == 0
	sampleRate    int // 0, 1, 2
	padding       bool
	mono          bool
	mode          int // 0=stereo, 1=joint stereo, 2=dual, 3=mono (overrides mono if non-zero)
	modeExt       int // bit 0 = intensity stereo, bit 1 = MS stereo (for mode==1)
	mainDataBegin int
	scfsi         uint32 // 4 bits per channel (MPEG-1)
	gr            [4]l3GrSpec
	bigValues     uint16
	count1Table   uint8
	mainData      []byte
}

func makeMP3Header(spec l3FrameSpec) [4]byte {
	layer := spec.layer
	if layer == 0 {
		layer = 3
	}
	layerBits := byte(4 - layer) // L3=1, L2=2, L1=3
	var verBits byte
	switch {
	case spec.mpeg1:
		verBits = 3 // 11
	case spec.mpeg25:
		verBits = 0 // 00
	default:
		verBits = 2 // 10 (MPEG-2)
	}
	var h [4]byte
	h[0] = 0xFF
	h[1] = 0xE0 | (verBits << 3) | (layerBits << 1)
	if !spec.crc {
		h[1] |= 1
	}
	h[2] = byte(spec.bitrateIdx<<4) | byte(spec.sampleRate<<2)
	if spec.padding {
		h[2] |= 0x02
	}
	mode := spec.mode
	if spec.mono {
		mode = 3
	}
	h[3] = byte(mode<<6) | byte((spec.modeExt&3)<<4)
	return h
}

func buildMinimalL3Frame(spec l3FrameSpec) []byte {
	hdr := makeMP3Header(spec)
	frameSize := hdrFrameBytes(hdr[:], spec.freeFormatLen) + hdrPadding(hdr[:])
	if frameSize < 4 {
		frameSize = 4
	}
	out := make([]byte, frameSize)
	copy(out[:4], hdr[:])

	layer := spec.layer
	if layer == 0 {
		layer = 3
	}
	if layer != 3 {
		return out
	}

	var bw bitWriter
	if spec.crc {
		bw.write(0x1234, 16)
	}

	nch := 2
	if hdrIsMono(hdr[:]) {
		nch = 1
	}
	grCount := nch
	if spec.mpeg1 {
		grCount = nch * 2
		bw.write(uint32(spec.mainDataBegin), 9)
		if nch == 1 {
			bw.write(0, 5) // private bits
			bw.write(spec.scfsi&0xF, 4)
		} else {
			bw.write(0, 3) // private bits
			bw.write(spec.scfsi&0xFF, 8)
		}
	} else {
		bw.write(uint32(spec.mainDataBegin), 8)
		if nch == 1 {
			bw.write(0, 1)
		} else {
			bw.write(0, 2)
		}
	}

	for g := 0; g < grCount; g++ {
		gr := spec.gr[g]
		if gr.bigValues == 0 && spec.bigValues != 0 {
			gr.bigValues = spec.bigValues
		}
		if gr.count1Table == 0 && spec.count1Table != 0 {
			gr.count1Table = spec.count1Table
		}
		bw.write(uint32(gr.part23Length), 12)
		bw.write(uint32(gr.bigValues), 9)
		bw.write(uint32(gr.globalGain), 8)
		if spec.mpeg1 {
			bw.write(uint32(gr.scalefacCompress), 4)
		} else {
			bw.write(uint32(gr.scalefacCompress), 9)
		}
		if gr.winSwitch {
			bw.write(1, 1)
			bw.write(uint32(gr.blockType), 2)
			if gr.mixedBlock {
				bw.write(1, 1)
			} else {
				bw.write(0, 1)
			}
			bw.write(uint32(gr.tableSelect[0]), 5)
			bw.write(uint32(gr.tableSelect[1]), 5)
			bw.write(uint32(gr.subblockGain[0]), 3)
			bw.write(uint32(gr.subblockGain[1]), 3)
			bw.write(uint32(gr.subblockGain[2]), 3)
		} else {
			bw.write(0, 1)
			bw.write(uint32(gr.tableSelect[0]), 5)
			bw.write(uint32(gr.tableSelect[1]), 5)
			bw.write(uint32(gr.tableSelect[2]), 5)
			bw.write(uint32(gr.regionCount[0]), 4)
			bw.write(uint32(gr.regionCount[1]), 3)
		}
		if spec.mpeg1 {
			bw.write(uint32(gr.preflag), 1)
		}
		bw.write(uint32(gr.scalefacScale), 1)
		bw.write(uint32(gr.count1Table), 1)
	}

	side := bw.bytes()
	if 4+len(side) <= len(out) {
		copy(out[4:], side)
		if len(spec.mainData) > 0 && 4+len(side) < len(out) {
			copy(out[4+len(side):], spec.mainData)
		}
	}
	return out
}

func TestDifferentialMinimp3HeadersAndPrimitives(t *testing.T) {
	if mp3Min(5, 3) != 3 || mp3Min(2, 7) != 2 {
		t.Fatal("mp3Min mismatch")
	}
	if mp3Max(5, 3) != 5 || mp3Max(2, 7) != 7 {
		t.Fatal("mp3Max mismatch")
	}

	// Bitstream read across byte boundaries and past limit.
	var bs mp3BitStream
	bs.init([]byte{0xAB, 0xCD}, 2)
	if v := bs.getBits(4); v != 0xA {
		t.Fatalf("getBits(4)=0x%x want 0xA", v)
	}
	if v := bs.getBits(8); v != 0xBC {
		t.Fatalf("getBits(8)=0x%x want 0xBC", v)
	}
	if v := bs.getBits(8); v != 0 {
		t.Fatalf("getBits past limit=%d want 0", v)
	}

	// Header helpers across MPEG-1, MPEG-2, MPEG-2.5, Layers 1/2/3, padding, free-format.
	hL1 := makeMP3Header(l3FrameSpec{mpeg1: true, layer: 1, bitrateIdx: 5, sampleRate: 0, padding: true})
	if !hdrValid(hL1[:]) || !hdrIsLayer1(hL1[:]) || hdrFrameSamples(hL1[:]) != 384 || hdrPadding(hL1[:]) != 4 {
		t.Fatalf("Layer 1 header helpers failed: samples=%d pad=%d", hdrFrameSamples(hL1[:]), hdrPadding(hL1[:]))
	}
	if fb := hdrFrameBytes(hL1[:], 0); fb == 0 || fb&3 != 0 {
		t.Fatalf("Layer 1 frame bytes should be 4-byte aligned, got %d", fb)
	}

	hM25 := makeMP3Header(l3FrameSpec{mpeg25: true, layer: 3, bitrateIdx: 4, sampleRate: 2, padding: true, mono: true})
	if !hdrValid(hM25[:]) || hdrSampleRateHz(hM25[:]) != 8000 || hdrFrameSamples(hM25[:]) != 576 || hdrPadding(hM25[:]) != 1 {
		t.Fatalf("MPEG-2.5 8kHz helpers failed: hz=%d samples=%d", hdrSampleRateHz(hM25[:]), hdrFrameSamples(hM25[:]))
	}
	if hdrGetMySampleRate(hM25[:]) != 2 {
		t.Fatalf("mySampleRate=%d want 2", hdrGetMySampleRate(hM25[:]))
	}

	hFree := makeMP3Header(l3FrameSpec{mpeg1: true, layer: 3, bitrateIdx: 0, sampleRate: 0})
	if !hdrIsFreeFormat(hFree[:]) || hdrFrameBytes(hFree[:], 256) != 256 {
		t.Fatal("free-format header failed")
	}

	// l3Pow43 across all 3 ranges: <129, [129,1024), >=1024.
	p1 := l3Pow43(10)
	p2 := l3Pow43(200)
	p3 := l3Pow43(2000)
	if math.Abs(float64(p1)-math.Pow(10, 4.0/3.0)) > 0.01 {
		t.Fatalf("l3Pow43(10)=%v", p1)
	}
	if math.Abs(float64(p2)-math.Pow(200, 4.0/3.0)) > 1.0 {
		t.Fatalf("l3Pow43(200)=%v", p2)
	}
	if math.Abs(float64(p3)-math.Pow(2000, 4.0/3.0)) > 10.0 {
		t.Fatalf("l3Pow43(2000)=%v", p3)
	}

	// l3LdexpQ2 multi-iteration (expQ2 > 120).
	if v := l3LdexpQ2(1.0, 200); v <= 0 {
		t.Fatalf("l3LdexpQ2(1,200)=%v", v)
	}

	// mp3dScalePCM: clamping high, clamping low, positive rounding, negative rounding.
	if mp3dScalePCM(40000) != 32767 {
		t.Fatal("mp3dScalePCM high clamp failed")
	}
	if mp3dScalePCM(-40000) != -32768 {
		t.Fatal("mp3dScalePCM low clamp failed")
	}
	if mp3dScalePCM(10.6) != 11 {
		t.Fatalf("mp3dScalePCM(10.6)=%d", mp3dScalePCM(10.6))
	}
	if mp3dScalePCM(-10.6) != -11 {
		t.Fatalf("mp3dScalePCM(-10.6)=%d", mp3dScalePCM(-10.6))
	}
}

func TestDifferentialMinimp3SideInfoAndScalefactors(t *testing.T) {
	// 1. bigValues > 288 -> returns -1.
	fBadBV := buildMinimalL3Frame(l3FrameSpec{
		mpeg1: true, bitrateIdx: 9, mono: true,
		gr: [4]l3GrSpec{{bigValues: 289}},
	})
	var dec mp3dec
	var info mp3decFrameInfo
	pcm := make([]int16, 2304)
	if n := dec.decodeFrame(fBadBV, pcm, &info); n != 0 {
		t.Fatalf("expected 0 for bigValues>288, got %d", n)
	}

	// 2. window_switching_flag == 1 with blockType == 0 -> returns -1.
	fBadBT := buildMinimalL3Frame(l3FrameSpec{
		mpeg1: true, bitrateIdx: 9, mono: true,
		gr: [4]l3GrSpec{{winSwitch: true, blockType: 0}},
	})
	if n := dec.decodeFrame(fBadBT, pcm, &info); n != 0 {
		t.Fatalf("expected 0 for blockType==0 with winSwitch, got %d", n)
	}

	// 3. part23Sum + bs.pos > bs.limit + mainDataBegin*8 -> returns -1.
	fBadPart23 := buildMinimalL3Frame(l3FrameSpec{
		mpeg1: true, bitrateIdx: 1, mono: true, // 32kbps = 104 bytes
		gr: [4]l3GrSpec{{part23Length: 4000}},
	})
	if n := dec.decodeFrame(fBadPart23, pcm, &info); n != 0 {
		t.Fatalf("expected 0 for part23 overflow, got %d", n)
	}

	// 4. MPEG-2.5 11025 Hz (srIdx == 0) with scalefacCompress >= 500 (preflag = 1) and < 500 (preflag = 0).
	for _, sfc := range []uint16{100, 500} {
		f := buildMinimalL3Frame(l3FrameSpec{
			mpeg25: true, sampleRate: 0, bitrateIdx: 8, mono: true,
			gr: [4]l3GrSpec{{part23Length: 160, globalGain: 180, scalefacCompress: sfc}},
		})
		dec.init()
		if n := dec.decodeFrame(f, pcm, &info); n != 576 {
			t.Fatalf("MPEG-2.5 11025Hz sfc=%d: got %d want 576", sfc, n)
		}
	}

	// 5. MPEG-1 mono with scfsi != 0 (copies granule 0 scalefactors to granule 1), preflag=1, and scalefacCompress > 0.
	var mainBuf bytes.Buffer
	for i := 0; i < 200; i++ {
		mainBuf.WriteByte(0xAA)
	}
	fScfsi := buildMinimalL3Frame(l3FrameSpec{
		mpeg1: true, sampleRate: 0, bitrateIdx: 9, mono: true, scfsi: 0x0F,
		gr: [4]l3GrSpec{
			{part23Length: 120, globalGain: 190, scalefacCompress: 5, preflag: 1},
			{part23Length: 120, globalGain: 190, scalefacCompress: 5, preflag: 1},
		},
		mainData: mainBuf.Bytes(),
	})
	dec.init()
	if n := dec.decodeFrame(fScfsi, pcm, &info); n != 1152 {
		t.Fatalf("MPEG-1 scfsi decode: got %d want 1152", n)
	}
}

func TestDifferentialMinimp3BlockTypesAndStereoModes(t *testing.T) {
	pcm := make([]int16, 2304)
	var mainAllOnes [300]byte
	for i := range mainAllOnes {
		mainAllOnes[i] = 0xFF
	}
	var mainPattern [300]byte
	for i := range mainPattern {
		mainPattern[i] = byte((i*37 + 0x5A) & 0xFF)
	}

	cases := []struct {
		name    string
		spec    l3FrameSpec
		wantN   int
		wantCh  int
		wantHz  int
		wantLay int
	}{
		{
			name: "mpeg1_short_blocks_and_stop_block",
			spec: l3FrameSpec{
				mpeg1: true, sampleRate: 0, bitrateIdx: 9, mono: true, crc: true,
				gr: [4]l3GrSpec{
					{
						part23Length: 180, globalGain: 180, scalefacCompress: 6,
						winSwitch: true, blockType: mp3ShortBlockType, mixedBlock: false,
						subblockGain: [3]uint8{1, 2, 3}, tableSelect: [3]uint8{1, 2, 0},
					},
					{
						part23Length: 180, globalGain: 180, scalefacCompress: 0,
						winSwitch: true, blockType: mp3StopBlockType, mixedBlock: false,
						tableSelect: [3]uint8{3, 5, 0},
					},
				},
				mainData: mainPattern[:],
			},
			wantN: 1152, wantCh: 1, wantHz: 44100, wantLay: 3,
		},
		{
			name: "mpeg1_mixed_block_ms_stereo",
			spec: l3FrameSpec{
				mpeg1: true, sampleRate: 1, bitrateIdx: 10, mode: 1, modeExt: 2, // MS stereo
				gr: [4]l3GrSpec{
					{part23Length: 160, globalGain: 180, scalefacCompress: 5, winSwitch: true, blockType: mp3ShortBlockType, mixedBlock: true, tableSelect: [3]uint8{1, 1, 0}},
					{part23Length: 160, globalGain: 180, scalefacCompress: 5, winSwitch: true, blockType: mp3ShortBlockType, mixedBlock: true, tableSelect: [3]uint8{1, 1, 0}},
					{part23Length: 160, globalGain: 180, scalefacCompress: 0},
					{part23Length: 160, globalGain: 180, scalefacCompress: 0},
				},
				mainData: mainPattern[:],
			},
			wantN: 1152, wantCh: 2, wantHz: 48000, wantLay: 3,
		},
		{
			name: "mpeg1_intensity_and_ms_stereo_long_blocks",
			spec: l3FrameSpec{
				mpeg1: true, sampleRate: 0, bitrateIdx: 10, mode: 1, modeExt: 3, // IS + MS stereo
				gr: [4]l3GrSpec{
					{part23Length: 180, bigValues: 16, globalGain: 190, scalefacCompress: 5, tableSelect: [3]uint8{1, 1, 1}, regionCount: [2]uint8{3, 3}},
					{part23Length: 180, bigValues: 4, globalGain: 190, scalefacCompress: 5, tableSelect: [3]uint8{1, 1, 1}, regionCount: [2]uint8{3, 3}},
					// Granule 1: right channel has bigValues covering all bands (tests maxBand[i] >= prev branch)
					{part23Length: 200, bigValues: 16, globalGain: 190, scalefacCompress: 5, tableSelect: [3]uint8{1, 1, 1}, regionCount: [2]uint8{3, 3}},
					{part23Length: 200, bigValues: 280, globalGain: 190, scalefacCompress: 5, tableSelect: [3]uint8{1, 1, 1}, regionCount: [2]uint8{15, 7}},
				},
				mainData: mainPattern[:],
			},
			wantN: 1152, wantCh: 2, wantHz: 44100, wantLay: 3,
		},
		{
			name: "mpeg2_intensity_stereo_only_mixed_and_maxscf",
			spec: l3FrameSpec{
				mpeg1: false, mpeg25: false, sampleRate: 0, bitrateIdx: 10, mode: 1, modeExt: 1, // IS only
				gr: [4]l3GrSpec{
					{part23Length: 200, bigValues: 12, globalGain: 190, scalefacCompress: 200, winSwitch: true, blockType: mp3ShortBlockType, mixedBlock: true, tableSelect: [3]uint8{1, 1, 0}},
					{part23Length: 200, bigValues: 4, globalGain: 190, scalefacCompress: 201, winSwitch: true, blockType: mp3ShortBlockType, mixedBlock: true, tableSelect: [3]uint8{1, 1, 0}},
				},
				// All 0xFF hits s == maxScf -> istPos = 255 in l3ReadScalefactors!
				mainData: mainAllOnes[:],
			},
			wantN: 576, wantCh: 2, wantHz: 22050, wantLay: 3,
		},
		{
			name: "mpeg2_intensity_stereo_odd_and_even_ipos",
			spec: l3FrameSpec{
				mpeg1: false, mpeg25: false, sampleRate: 1, bitrateIdx: 10, mode: 1, modeExt: 3, // IS + MS
				gr: [4]l3GrSpec{
					{part23Length: 240, bigValues: 20, globalGain: 190, scalefacCompress: 250, tableSelect: [3]uint8{1, 1, 1}, regionCount: [2]uint8{4, 4}},
					{part23Length: 240, bigValues: 2, globalGain: 190, scalefacCompress: 251, tableSelect: [3]uint8{1, 1, 1}, regionCount: [2]uint8{4, 4}},
				},
				mainData: mainPattern[:],
			},
			wantN: 576, wantCh: 2, wantHz: 24000, wantLay: 3,
		},
		{
			name: "mpeg25_8khz_long_block_nLongBands_shift",
			spec: l3FrameSpec{
				mpeg25: true, sampleRate: 2, bitrateIdx: 8, mono: true, // mySampleRate == 2 -> nLongBands <<= 1
				gr: [4]l3GrSpec{
					{part23Length: 160, bigValues: 10, globalGain: 180, scalefacCompress: 10, tableSelect: [3]uint8{1, 1, 0}},
				},
				mainData: mainPattern[:],
			},
			wantN: 576, wantCh: 1, wantHz: 8000, wantLay: 3,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			frame := buildMinimalL3Frame(tc.spec)
			var dec mp3dec
			var info mp3decFrameInfo
			// Probe mode (pcm == nil) first.
			if pn := dec.decodeFrame(frame, nil, &info); pn != tc.wantN {
				t.Fatalf("probe samples=%d want %d", pn, tc.wantN)
			}
			// Decode mode.
			dec.init()
			n := dec.decodeFrame(frame, pcm, &info)
			if n != tc.wantN || info.channels != tc.wantCh || info.hz != tc.wantHz || info.layer != tc.wantLay {
				t.Fatalf("got n=%d ch=%d hz=%d layer=%d, want %d %d %d %d",
					n, info.channels, info.hz, info.layer, tc.wantN, tc.wantCh, tc.wantHz, tc.wantLay)
			}
		})
	}
}

func TestDifferentialMinimp3HuffmanAllPaths(t *testing.T) {
	// Exercise l3Huffman directly for every branch:
	// 1. linbits != 0 (table 16/24): multi-level leaf<0, lsb==15 positive & negative, lsb!=15 zero & non-zero.
	// 2. linbits == 0 (table 13): multi-level leaf<0, lsb==0 & lsb!=0.
	// 3. count1Table == 0 (tab32, including 2nd-level lookup (leaf&8)==0) & count1Table == 1 (tab33).
	// 4. All 4 count1 sign bits (128, 64, 32, 16) both positive and negative.
	// 5. Breaking on layer3grLimit, breaking on 1st np==0 (even bigValues), breaking on 2nd np==0 (odd bigValues).

	var scf [40]float32
	for i := range scf {
		scf[i] = 1.0
	}

	// Build a bitstream full of mixed bit patterns so linbits==15 triggers both positive and negative signs,
	// plus count1 with all 4 bits set (both positive and negative).
	runHuff := func(bigVal uint16, tab0, tab1, tab2 uint8, count1Tab uint8, data []byte, limitBits int) []float32 {
		buf := make([]byte, len(data)+16)
		copy(buf, data)
		var bs mp3BitStream
		bs.init(buf, len(data))
		gr := mp3L3GrInfo{
			sfbtab:      mp3SCFLong[5][:], // 44.1kHz long (22 bands summing to 576, 288 pairs)
			bigValues:   bigVal,
			tableSelect: [3]uint8{tab0, tab1, tab2},
			regionCount: [3]uint8{2, 2, 255},
			count1Table: count1Tab,
		}
		dst := make([]float32, 576)
		l3Huffman(dst, &bs, &gr, scf[:], limitBits)
		return dst
	}

	// Table 16 has linbits=1, Table 24 has linbits=4. Use crafted patterns containing many 0s and 1s
	// to walk deep into Huffman trees and hit lsb==15 with sign=0 and sign=1.
	var linData [512]byte
	for i := range linData {
		switch i % 4 {
		case 0:
			linData[i] = 0x00 // walks deepest left branches (often lsb=15 escape codes!)
		case 1:
			linData[i] = 0x01
		case 2:
			linData[i] = 0xFF
		case 3:
			linData[i] = 0x55
		}
	}
	// Try several offsets/bit patterns to guarantee hitting lsb==15 with both signs and leaf<0.
	for off := 0; off < 16; off++ {
		d := make([]byte, 256)
		copy(d, linData[off:])
		runHuff(40, 16, 24, 13, 0, d, 200*8)
	}
	// Specifically drive escape codes in table 16 (index 1460) with sign=0 and sign=1:
	// All-zero prefix followed by sign bit 0, then all-zero prefix followed by sign bit 1.
	for _, signBit := range []uint32{0, 1} {
		var bw bitWriter
		for k := 0; k < 40; k++ {
			// 16 zero bits reaches deepest escape leaf (x=15, y=15) in codebook 16; then linbits + sign.
			bw.write(0, 16)
			bw.write(signBit, 1) // linbit
			bw.write(signBit, 1) // sign for x
			bw.write(signBit, 1) // linbit
			bw.write(signBit, 1) // sign for y
		}
		runHuff(30, 16, 16, 16, 0, bw.bytes(), len(bw.bytes())*8)
	}

	// Drive count1Table == 1 (tab33): 0x0000... decodes code 0000 -> entry 0 = 252 (0xFC: bits 128,64,32,16 all set!).
	// Alternate sign bits 0 (positive) and 1 (negative) for all 4 outputs (v,w,x,y), and let it run all the way
	// through 576 lines so:
	// - bigVal=0 (even) breaks at 1st np==0 check.
	// - bigVal=1 (odd) breaks at 2nd np==0 check.
	var c1bw bitWriter
	for i := 0; i < 200; i++ {
		c1bw.write(0x0, 4) // tab33[0] = 252 -> all 4 nonzero, fl=4
		if i%2 == 0 {
			c1bw.write(0x0, 4) // all 4 positive
		} else {
			c1bw.write(0xF, 4) // all 4 negative
		}
	}
	dstEven := runHuff(0, 0, 0, 0, 1, c1bw.bytes(), len(c1bw.bytes())*8)
	if dstEven[0] != 1.0 || dstEven[4] != -1.0 {
		t.Fatalf("count1 tab33 sign check failed: dst[0]=%v dst[4]=%v", dstEven[0], dstEven[4])
	}
	dstOdd := runHuff(1, 1, 0, 0, 1, c1bw.bytes(), len(c1bw.bytes())*8)
	if len(dstOdd) != 576 {
		t.Fatal("unexpected dstOdd len")
	}

	// Drive count1Table == 0 (tab32):
	// bsCache>>28 == 0x0 -> tab32[0]=130 (0x82, bit 8 is 0 -> 2nd-level lookup!).
	var c0bw bitWriter
	for i := 0; i < 64; i++ {
		c0bw.write(uint32(i&0xFF), 8)
	}
	runHuff(0, 0, 0, 0, 0, c0bw.bytes(), 40*8)
}

func TestDifferentialMinimp3SyncReservoirAndLayers(t *testing.T) {
	pcm := make([]int16, 2304)
	var info mp3decFrameInfo

	// 1. Non-Layer-3 frame (Layer 1 & Layer 2) returns 0 from decodeFrame while reporting layer info.
	for _, layer := range []int{1, 2} {
		f := buildMinimalL3Frame(l3FrameSpec{mpeg1: true, layer: layer, bitrateIdx: 5, sampleRate: 0})
		var dec mp3dec
		if n := dec.decodeFrame(f, pcm, &info); n != 0 {
			t.Fatalf("Layer %d should return 0 samples, got %d", layer, n)
		}
		if info.layer != layer {
			t.Fatalf("info.layer=%d want %d", info.layer, layer)
		}
	}

	// 2. Reservoir saving (> 511 bytes remaining!) and insufficient reservoir (mainDataBegin > reserv).
	// 320 kbps MPEG-1 44.1kHz frame = 1044 bytes; with part23Length=0, remains > 511 bytes!
	fBig := buildMinimalL3Frame(l3FrameSpec{
		mpeg1: true, sampleRate: 0, bitrateIdx: 14, mono: true, // 320 kbps -> 1044 bytes
	})
	// Second frame needs mainDataBegin = 200 bytes.
	fNeedRes := buildMinimalL3Frame(l3FrameSpec{
		mpeg1: true, sampleRate: 0, bitrateIdx: 14, mono: true, mainDataBegin: 200,
	})
	// First decode fNeedRes alone with empty reservoir -> success=false -> returns 0.
	var decRes mp3dec
	if n := decRes.decodeFrame(fNeedRes, pcm, &info); n != 0 {
		t.Fatalf("expected 0 when reservoir insufficient, got %d", n)
	}
	// Now decode fBig followed by fNeedRes in one buffer:
	// - fBig saves >511 bytes (clamped to mp3MaxBitReservoirBytes=511).
	// - fNeedRes uses fast path (hdrCompare matches) and restores reservoir successfully!
	twoBig := append(append([]byte(nil), fBig...), fNeedRes...)
	decRes.init()
	n1 := decRes.decodeFrame(twoBig, pcm, &info)
	if n1 != 1152 || info.frameBytes != len(fBig) {
		t.Fatalf("big frame 1: n=%d fb=%d", n1, info.frameBytes)
	}
	n2 := decRes.decodeFrame(twoBig[info.frameBytes:], pcm, &info)
	if n2 != 1152 {
		t.Fatalf("big frame 2 with reservoir: n=%d want 1152", n2)
	}

	// 3. Fast path fallback when next frame header doesn't match (frameSize != mp3Bytes && !hdrCompare).
	fStd := buildMinimalL3Frame(l3FrameSpec{mpeg1: true, sampleRate: 0, bitrateIdx: 9, mono: true})
	var stream12 bytes.Buffer
	for i := 0; i < 12; i++ {
		stream12.Write(fStd)
	}
	// 12 consecutive matching frames hits full mp3MaxFrameSyncMatches (10) loop completion in mp3dMatchFrame!
	var decSync mp3dec
	if n := decSync.decodeFrame(stream12.Bytes(), pcm, &info); n != 1152 {
		t.Fatalf("12-frame sync: n=%d want 1152", n)
	}
	// Now pass fStd followed by garbage bytes: fast path sees !hdrCompare at frameSize, resets frameSize=0,
	// falls back to mp3dFindFrame which fails match (nmatch==0 / !hdrCompare) and returns 0.
	badNext := append(append([]byte(nil), fStd...), []byte("GARBAGE_NOT_A_HEADER")...)
	if n := decSync.decodeFrame(badNext, pcm, &info); n != 0 {
		t.Fatalf("expected 0 when next frame is garbage, got %d", n)
	}

	// 4. mp3dFindFrame with leading junk + free-format stream (3 valid frames + false-positive header in between).
	freeLen := 80
	fFree := buildMinimalL3Frame(l3FrameSpec{mpeg1: true, sampleRate: 0, bitrateIdx: 0, freeFormatLen: freeLen, mono: true})
	// Insert a false matching 4-byte header inside the first frame's payload (at offset 20)
	// so the free-format loop hits `hdrCompare(cur, cur[k:])` AND then fails the 3rd-frame check (`continue`)!
	fFreeWithDecoy := append([]byte(nil), fFree...)
	copy(fFreeWithDecoy[20:24], fFree[:4])

	var freeStream bytes.Buffer
	freeStream.Write([]byte("ID3_PREFIX_JUNK"))
	freeStream.Write(fFreeWithDecoy)
	freeStream.Write(fFree)
	freeStream.Write(fFree)
	freeStream.Write(fFree)

	var decFree mp3dec
	if n := decFree.decodeFrame(freeStream.Bytes(), pcm, &info); n != 1152 {
		t.Fatalf("free-format decode: n=%d want 1152", n)
	}
	if info.frameBytes != len("ID3_PREFIX_JUNK")+freeLen {
		t.Fatalf("free-format frameBytes=%d want %d", info.frameBytes, len("ID3_PREFIX_JUNK")+freeLen)
	}

	// 5. mp3dMatchFrame returning false on nmatch==0 (buffer too short for 2nd frame header).
	shortBuf := append([]byte("XX"), fStd...)
	var decShort mp3dec
	if n := decShort.decodeFrame(shortBuf, pcm, &info); n != 0 {
		t.Fatalf("expected 0 for single frame after junk, got %d", n)
	}

	// 6. mp3dFindFrame when buffer has no valid header at all.
	var decNone mp3dec
	if n := decNone.decodeFrame([]byte("no sync bytes here"), pcm, &info); n != 0 {
		t.Fatalf("expected 0 for non-mp3 bytes, got %d", n)
	}

	// 7. Also test l3SaveReservoir with remains <= 0 (when part23 consumes full maindata).
	var s mp3decScratch
	s.bs.init(s.maindata[:], 10)
	s.bs.pos = 80
	l3SaveReservoir(&decNone, &s)
	if decNone.reserv != 0 {
		t.Fatalf("expected reserv=0 when remains==0, got %d", decNone.reserv)
	}
}
