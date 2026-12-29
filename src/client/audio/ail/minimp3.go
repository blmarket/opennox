//go:build !server

// Pure-Go port of minimp3 (https://github.com/lieff/minimp3, public domain / CC0),
// matching MINIMP3_ONLY_MP3 + MINIMP3_NO_SIMD configuration.
package ail

const (
	mp3MaxFreeFormatFrameSize = 2304
	mp3MaxFrameSyncMatches    = 10
	mp3MaxL3FramePayloadBytes = mp3MaxFreeFormatFrameSize
	mp3MaxBitReservoirBytes   = 511
	mp3ShortBlockType         = 2
	mp3StopBlockType          = 3
	mp3HdrSize                = 4
	mp3BitsDequantizerOut     = -1
	mp3MaxSCF                 = 255 + mp3BitsDequantizerOut*4 - 210
	mp3MaxSCFI                = (mp3MaxSCF + 3) & ^3
)

type mp3decFrameInfo struct {
	frameBytes  int
	channels    int
	hz          int
	layer       int
	bitrateKbps int
}

type mp3dec struct {
	mdctOverlap     [2][9 * 32]float32
	qmfState        [15 * 2 * 32]float32
	reserv          int
	freeFormatBytes int
	header          [4]byte
	reservBuf       [mp3MaxBitReservoirBytes]byte
	scratch         mp3decScratch
}

type mp3BitStream struct {
	buf   []byte
	pos   int
	limit int
}

type mp3L3GrInfo struct {
	sfbtab           []uint8
	part23Length     uint16
	bigValues        uint16
	scalefacCompress uint16
	globalGain       uint8
	blockType        uint8
	mixedBlockFlag   uint8
	nLongSFB         uint8
	nShortSFB        uint8
	tableSelect      [3]uint8
	regionCount      [3]uint8
	subblockGain     [3]uint8
	preflag          uint8
	scalefacScale    uint8
	count1Table      uint8
	scfsi            uint8
}

type mp3decScratch struct {
	bs       mp3BitStream
	maindata [mp3MaxBitReservoirBytes + mp3MaxL3FramePayloadBytes + 16]byte
	grInfo   [4]mp3L3GrInfo
	grbuf    [2 * 576]float32
	scf      [40]float32
	syn      [(18 + 15) * 2 * 32]float32
	istPos   [2][39]uint8
}

func hdrIsMono(h []byte) bool       { return (h[3] & 0xC0) == 0xC0 }
func hdrIsMSStereo(h []byte) bool   { return (h[3] & 0xE0) == 0x60 }
func hdrIsFreeFormat(h []byte) bool { return (h[2] & 0xF0) == 0 }
func hdrIsCRC(h []byte) bool        { return (h[1] & 1) == 0 }
func hdrTestPadding(h []byte) bool  { return (h[2] & 0x2) != 0 }
func hdrTestMPEG1(h []byte) bool    { return (h[1] & 0x8) != 0 }
func hdrTestNotMPEG25(h []byte) bool {
	return (h[1] & 0x10) != 0
}
func hdrTestIStereo(h []byte) bool  { return (h[3] & 0x10) != 0 }
func hdrTestMSStereo(h []byte) bool { return (h[3] & 0x20) != 0 }
func hdrGetLayer(h []byte) int      { return int((h[1] >> 1) & 3) }
func hdrGetBitrate(h []byte) int    { return int(h[2] >> 4) }
func hdrGetSampleRate(h []byte) int { return int((h[2] >> 2) & 3) }
func hdrGetMySampleRate(h []byte) int {
	return hdrGetSampleRate(h) + int(((h[1]>>3)&1)+((h[1]>>4)&1))*3
}
func hdrIsFrame576(h []byte) bool { return (h[1] & 14) == 2 }
func hdrIsLayer1(h []byte) bool   { return (h[1] & 6) == 6 }

func mp3Min(a, b int) int {
	if a > b {
		return b
	}
	return a
}

func mp3Max(a, b int) int {
	if a < b {
		return b
	}
	return a
}

func (bs *mp3BitStream) init(data []byte, bytes int) {
	bs.buf = data
	bs.pos = 0
	bs.limit = bytes * 8
}

func (bs *mp3BitStream) getBits(n int) uint32 {
	s := uint(bs.pos & 7)
	shl := n + int(s)
	p := bs.pos >> 3
	bs.pos += n
	if bs.pos > bs.limit {
		return 0
	}
	var cache uint32
	next := uint32(bs.buf[p]) & (255 >> s)
	p++
	for {
		shl -= 8
		if shl <= 0 {
			break
		}
		cache |= next << uint(shl)
		next = uint32(bs.buf[p])
		p++
	}
	return cache | (next >> uint(-shl))
}

func hdrValid(h []byte) bool {
	return h[0] == 0xff && ((h[1]&0xF0) == 0xf0 || (h[1]&0xFE) == 0xe2) &&
		hdrGetLayer(h) != 0 && hdrGetBitrate(h) != 15 && hdrGetSampleRate(h) != 3
}

func hdrCompare(h1, h2 []byte) bool {
	return hdrValid(h2) && ((h1[1]^h2[1])&0xFE) == 0 && ((h1[2]^h2[2])&0x0C) == 0 &&
		(hdrIsFreeFormat(h1) == hdrIsFreeFormat(h2))
}

var mp3Halfrate = [2][3][15]uint8{
	{
		{0, 4, 8, 12, 16, 20, 24, 28, 32, 40, 48, 56, 64, 72, 80},
		{0, 4, 8, 12, 16, 20, 24, 28, 32, 40, 48, 56, 64, 72, 80},
		{0, 16, 24, 28, 32, 40, 48, 56, 64, 72, 80, 88, 96, 112, 128},
	},
	{
		{0, 16, 20, 24, 28, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160},
		{0, 16, 24, 28, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192},
		{0, 16, 32, 48, 64, 80, 96, 112, 128, 144, 160, 176, 192, 208, 224},
	},
}

func hdrBitrateKbps(h []byte) uint32 {
	m := 0
	if hdrTestMPEG1(h) {
		m = 1
	}
	return 2 * uint32(mp3Halfrate[m][hdrGetLayer(h)-1][hdrGetBitrate(h)])
}

var mp3SampleRates = [3]uint32{44100, 48000, 32000}

func hdrSampleRateHz(h []byte) uint32 {
	s1 := uint(0)
	if !hdrTestMPEG1(h) {
		s1 = 1
	}
	s2 := uint(0)
	if !hdrTestNotMPEG25(h) {
		s2 = 1
	}
	return mp3SampleRates[hdrGetSampleRate(h)] >> s1 >> s2
}

func hdrFrameSamples(h []byte) uint32 {
	if hdrIsLayer1(h) {
		return 384
	}
	if hdrIsFrame576(h) {
		return 576
	}
	return 1152
}

func hdrFrameBytes(h []byte, freeFormatSize int) int {
	fb := int(hdrFrameSamples(h) * hdrBitrateKbps(h) * 125 / hdrSampleRateHz(h))
	if hdrIsLayer1(h) {
		fb &^= 3
	}
	if fb != 0 {
		return fb
	}
	return freeFormatSize
}

func hdrPadding(h []byte) int {
	if !hdrTestPadding(h) {
		return 0
	}
	if hdrIsLayer1(h) {
		return 4
	}
	return 1
}

var mp3SCFLong = [8][23]uint8{
	{6, 6, 6, 6, 6, 6, 8, 10, 12, 14, 16, 20, 24, 28, 32, 38, 46, 52, 60, 68, 58, 54, 0},
	{12, 12, 12, 12, 12, 12, 16, 20, 24, 28, 32, 40, 48, 56, 64, 76, 90, 2, 2, 2, 2, 2, 0},
	{6, 6, 6, 6, 6, 6, 8, 10, 12, 14, 16, 20, 24, 28, 32, 38, 46, 52, 60, 68, 58, 54, 0},
	{6, 6, 6, 6, 6, 6, 8, 10, 12, 14, 16, 18, 22, 26, 32, 38, 46, 54, 62, 70, 76, 36, 0},
	{6, 6, 6, 6, 6, 6, 8, 10, 12, 14, 16, 20, 24, 28, 32, 38, 46, 52, 60, 68, 58, 54, 0},
	{4, 4, 4, 4, 4, 4, 6, 6, 8, 8, 10, 12, 16, 20, 24, 28, 34, 42, 50, 54, 76, 158, 0},
	{4, 4, 4, 4, 4, 4, 6, 6, 6, 8, 10, 12, 16, 18, 22, 28, 34, 40, 46, 54, 54, 192, 0},
	{4, 4, 4, 4, 4, 4, 6, 6, 8, 10, 12, 16, 20, 24, 30, 38, 46, 56, 68, 84, 102, 26, 0},
}

var mp3SCFShort = [8][40]uint8{
	{4, 4, 4, 4, 4, 4, 4, 4, 4, 6, 6, 6, 8, 8, 8, 10, 10, 10, 12, 12,
		12, 14, 14, 14, 18, 18, 18, 24, 24, 24, 30, 30, 30, 40, 40, 40, 18, 18, 18, 0},
	{8, 8, 8, 8, 8, 8, 8, 8, 8, 12, 12, 12, 16, 16, 16, 20, 20, 20, 24, 24,
		24, 28, 28, 28, 36, 36, 36, 2, 2, 2, 2, 2, 2, 2, 2, 2, 26, 26, 26, 0},
	{4, 4, 4, 4, 4, 4, 4, 4, 4, 6, 6, 6, 6, 6, 6, 8, 8, 8, 10, 10,
		10, 14, 14, 14, 18, 18, 18, 26, 26, 26, 32, 32, 32, 42, 42, 42, 18, 18, 18, 0},
	{4, 4, 4, 4, 4, 4, 4, 4, 4, 6, 6, 6, 8, 8, 8, 10, 10, 10, 12, 12,
		12, 14, 14, 14, 18, 18, 18, 24, 24, 24, 32, 32, 32, 44, 44, 44, 12, 12, 12, 0},
	{4, 4, 4, 4, 4, 4, 4, 4, 4, 6, 6, 6, 8, 8, 8, 10, 10, 10, 12, 12,
		12, 14, 14, 14, 18, 18, 18, 24, 24, 24, 30, 30, 30, 40, 40, 40, 18, 18, 18, 0},
	{4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 6, 6, 6, 8, 8, 8, 10, 10,
		10, 12, 12, 12, 14, 14, 14, 18, 18, 18, 22, 22, 22, 30, 30, 30, 56, 56, 56, 0},
	{4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 6, 6, 6, 6, 6, 6, 10, 10,
		10, 12, 12, 12, 14, 14, 14, 16, 16, 16, 20, 20, 20, 26, 26, 26, 66, 66, 66, 0},
	{4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 6, 6, 6, 8, 8, 8, 12, 12,
		12, 16, 16, 16, 20, 20, 20, 26, 26, 26, 34, 34, 34, 42, 42, 42, 12, 12, 12, 0},
}

var mp3SCFMixed = [8][40]uint8{
	{6, 6, 6, 6, 6, 6, 6, 6, 6, 8, 8, 8, 10, 10, 10, 12, 12, 12, 14,
		14, 14, 18, 18, 18, 24, 24, 24, 30, 30, 30, 40, 40, 40, 18, 18, 18, 0},
	{12, 12, 12, 4, 4, 4, 8, 8, 8, 12, 12, 12, 16, 16, 16, 20, 20, 20, 24, 24,
		24, 28, 28, 28, 36, 36, 36, 2, 2, 2, 2, 2, 2, 2, 2, 2, 26, 26, 26, 0},
	{6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 8, 8, 8, 10, 10, 10, 14,
		14, 14, 18, 18, 18, 26, 26, 26, 32, 32, 32, 42, 42, 42, 18, 18, 18, 0},
	{6, 6, 6, 6, 6, 6, 6, 6, 6, 8, 8, 8, 10, 10, 10, 12, 12, 12, 14,
		14, 14, 18, 18, 18, 24, 24, 24, 32, 32, 32, 44, 44, 44, 12, 12, 12, 0},
	{6, 6, 6, 6, 6, 6, 6, 6, 6, 8, 8, 8, 10, 10, 10, 12, 12, 12, 14,
		14, 14, 18, 18, 18, 24, 24, 24, 30, 30, 30, 40, 40, 40, 18, 18, 18, 0},
	{4, 4, 4, 4, 4, 4, 6, 6, 4, 4, 4, 6, 6, 6, 8, 8, 8, 10, 10, 10,
		12, 12, 12, 14, 14, 14, 18, 18, 18, 22, 22, 22, 30, 30, 30, 56, 56, 56, 0},
	{4, 4, 4, 4, 4, 4, 6, 6, 4, 4, 4, 6, 6, 6, 6, 6, 6, 10, 10, 10,
		12, 12, 12, 14, 14, 14, 16, 16, 16, 20, 20, 20, 26, 26, 26, 66, 66, 66, 0},
	{4, 4, 4, 4, 4, 4, 6, 6, 4, 4, 4, 6, 6, 6, 8, 8, 8, 12, 12, 12,
		16, 16, 16, 20, 20, 20, 26, 26, 26, 34, 34, 34, 42, 42, 42, 12, 12, 12, 0},
}

func l3ReadSideInfo(bs *mp3BitStream, grArr []mp3L3GrInfo, hdr []byte) int {
	var tables, scfsi uint32
	var mainDataBegin, part23Sum int
	srIdx := hdrGetMySampleRate(hdr)
	if srIdx != 0 {
		srIdx--
	}
	grCount := 2
	if hdrIsMono(hdr) {
		grCount = 1
	}

	if hdrTestMPEG1(hdr) {
		grCount *= 2
		mainDataBegin = int(bs.getBits(9))
		scfsi = bs.getBits(7 + grCount)
	} else {
		mainDataBegin = int(bs.getBits(8+grCount) >> uint(grCount))
	}

	for g := 0; g < grCount; g++ {
		gr := &grArr[g]
		if hdrIsMono(hdr) {
			scfsi <<= 4
		}
		gr.part23Length = uint16(bs.getBits(12))
		part23Sum += int(gr.part23Length)
		gr.bigValues = uint16(bs.getBits(9))
		if gr.bigValues > 288 {
			return -1
		}
		gr.globalGain = uint8(bs.getBits(8))
		if hdrTestMPEG1(hdr) {
			gr.scalefacCompress = uint16(bs.getBits(4))
		} else {
			gr.scalefacCompress = uint16(bs.getBits(9))
		}
		gr.sfbtab = mp3SCFLong[srIdx][:]
		gr.nLongSFB = 22
		gr.nShortSFB = 0
		if bs.getBits(1) != 0 {
			gr.blockType = uint8(bs.getBits(2))
			if gr.blockType == 0 {
				return -1
			}
			gr.mixedBlockFlag = uint8(bs.getBits(1))
			gr.regionCount[0] = 7
			gr.regionCount[1] = 255
			if gr.blockType == mp3ShortBlockType {
				scfsi &= 0x0F0F
				if gr.mixedBlockFlag == 0 {
					gr.regionCount[0] = 8
					gr.sfbtab = mp3SCFShort[srIdx][:]
					gr.nLongSFB = 0
					gr.nShortSFB = 39
				} else {
					gr.sfbtab = mp3SCFMixed[srIdx][:]
					if hdrTestMPEG1(hdr) {
						gr.nLongSFB = 8
					} else {
						gr.nLongSFB = 6
					}
					gr.nShortSFB = 30
				}
			}
			tables = bs.getBits(10) << 5
			gr.subblockGain[0] = uint8(bs.getBits(3))
			gr.subblockGain[1] = uint8(bs.getBits(3))
			gr.subblockGain[2] = uint8(bs.getBits(3))
		} else {
			gr.blockType = 0
			gr.mixedBlockFlag = 0
			tables = bs.getBits(15)
			gr.regionCount[0] = uint8(bs.getBits(4))
			gr.regionCount[1] = uint8(bs.getBits(3))
			gr.regionCount[2] = 255
		}
		gr.tableSelect[0] = uint8(tables >> 10)
		gr.tableSelect[1] = uint8((tables >> 5) & 31)
		gr.tableSelect[2] = uint8(tables & 31)
		if hdrTestMPEG1(hdr) {
			gr.preflag = uint8(bs.getBits(1))
		} else if gr.scalefacCompress >= 500 {
			gr.preflag = 1
		} else {
			gr.preflag = 0
		}
		gr.scalefacScale = uint8(bs.getBits(1))
		gr.count1Table = uint8(bs.getBits(1))
		gr.scfsi = uint8((scfsi >> 12) & 15)
		scfsi <<= 4
	}

	if part23Sum+bs.pos > bs.limit+mainDataBegin*8 {
		return -1
	}
	return mainDataBegin
}

func l3ReadScalefactors(scf []uint8, istPos []uint8, scfSize []uint8, scfCount []uint8, bitbuf *mp3BitStream, scfsi int) {
	pos := 0
	for i := 0; i < 4 && scfCount[i] != 0; i++ {
		cnt := int(scfCount[i])
		if (scfsi & 8) != 0 {
			copy(scf[pos:pos+cnt], istPos[pos:pos+cnt])
		} else {
			bits := int(scfSize[i])
			if bits == 0 {
				for k := 0; k < cnt; k++ {
					scf[pos+k] = 0
					istPos[pos+k] = 0
				}
			} else {
				maxScf := -1
				if scfsi < 0 {
					maxScf = (1 << uint(bits)) - 1
				}
				for k := 0; k < cnt; k++ {
					s := int(bitbuf.getBits(bits))
					if s == maxScf {
						istPos[pos+k] = 255
					} else {
						istPos[pos+k] = uint8(s)
					}
					scf[pos+k] = uint8(s)
				}
			}
		}
		pos += cnt
		scfsi *= 2
	}
	scf[pos] = 0
	scf[pos+1] = 0
	scf[pos+2] = 0
}

var mp3Expfrac = [4]float32{9.31322575e-10, 7.83145814e-10, 6.58544508e-10, 5.53767716e-10}

func l3LdexpQ2(y float32, expQ2 int) float32 {
	for {
		e := mp3Min(30*4, expQ2)
		y *= mp3Expfrac[e&3] * float32(int32(1)<<30>>uint(e>>2))
		expQ2 -= e
		if expQ2 <= 0 {
			break
		}
	}
	return y
}

var mp3SCFPartitions = [3][28]uint8{
	{6, 5, 5, 5, 6, 5, 5, 5, 6, 5, 7, 3, 11, 10, 0, 0, 7, 7, 7, 0, 6, 6, 6, 3, 8, 8, 5, 0},
	{8, 9, 6, 12, 6, 9, 9, 9, 6, 9, 12, 6, 15, 18, 0, 0, 6, 15, 12, 0, 6, 12, 9, 6, 6, 18, 9, 0},
	{9, 9, 6, 12, 9, 9, 9, 9, 9, 9, 12, 6, 18, 18, 0, 0, 12, 12, 12, 0, 12, 9, 9, 6, 15, 12, 9, 0},
}

var mp3SCFCDecode = [16]uint8{0, 1, 2, 3, 12, 5, 6, 7, 9, 10, 11, 13, 14, 15, 18, 19}
var mp3Mod = [6 * 4]uint8{5, 5, 4, 4, 5, 5, 4, 1, 4, 3, 1, 1, 5, 6, 6, 1, 4, 4, 4, 1, 4, 3, 1, 1}
var mp3Preamp = [10]uint8{1, 1, 1, 1, 2, 2, 3, 3, 3, 2}

func l3DecodeScalefactors(hdr []byte, istPos []uint8, bs *mp3BitStream, gr *mp3L3GrInfo, scf []float32, ch int) {
	partIdx := 0
	if gr.nShortSFB != 0 {
		partIdx++
	}
	if gr.nLongSFB == 0 {
		partIdx++
	}
	scfPartition := mp3SCFPartitions[partIdx][:]
	var scfSize [4]uint8
	var iscf [40]uint8
	scfShift := int(gr.scalefacScale) + 1
	scfsi := int(gr.scfsi)

	if hdrTestMPEG1(hdr) {
		part := mp3SCFCDecode[gr.scalefacCompress]
		scfSize[0] = part >> 2
		scfSize[1] = scfSize[0]
		scfSize[2] = part & 3
		scfSize[3] = scfSize[2]
	} else {
		ist := 0
		if hdrTestIStereo(hdr) && ch != 0 {
			ist = 1
		}
		sfc := int(gr.scalefacCompress) >> uint(ist)
		k := ist * 3 * 4
		for sfc >= 0 {
			modprod := 1
			for i := 3; i >= 0; i-- {
				m := int(mp3Mod[k+i])
				scfSize[i] = uint8((sfc / modprod) % m)
				modprod *= m
			}
			sfc -= modprod
			k += 4
		}
		scfPartition = scfPartition[k:]
		scfsi = -16
	}
	l3ReadScalefactors(iscf[:], istPos, scfSize[:], scfPartition, bs, scfsi)

	if gr.nShortSFB != 0 {
		sh := uint(3 - scfShift)
		for i := 0; i < int(gr.nShortSFB); i += 3 {
			iscf[int(gr.nLongSFB)+i+0] += gr.subblockGain[0] << sh
			iscf[int(gr.nLongSFB)+i+1] += gr.subblockGain[1] << sh
			iscf[int(gr.nLongSFB)+i+2] += gr.subblockGain[2] << sh
		}
	} else if gr.preflag != 0 {
		for i := 0; i < 10; i++ {
			iscf[11+i] += mp3Preamp[i]
		}
	}

	msOff := 0
	if hdrIsMSStereo(hdr) {
		msOff = 2
	}
	gainExp := int(gr.globalGain) + mp3BitsDequantizerOut*4 - 210 - msOff
	gain := l3LdexpQ2(float32(1<<(mp3MaxSCFI/4)), mp3MaxSCFI-gainExp)
	total := int(gr.nLongSFB) + int(gr.nShortSFB)
	for i := 0; i < total; i++ {
		scf[i] = l3LdexpQ2(gain, int(iscf[i])<<uint(scfShift))
	}
}

var mp3Pow43 = [129 + 16]float32{
	0, -1, -2.519842, -4.326749, -6.349604, -8.549880, -10.902724, -13.390518, -16.000000,
	-18.720754, -21.544347, -24.463781, -27.473142, -30.567351, -33.741992, -36.993181, 0, 1,
	2.519842, 4.326749, 6.349604, 8.549880, 10.902724, 13.390518, 16.000000, 18.720754, 21.544347,
	24.463781, 27.473142, 30.567351, 33.741992, 36.993181, 40.317474, 43.711787, 47.173345, 50.699631,
	54.288352, 57.937408, 61.644865, 65.408941, 69.227979, 73.100443, 77.024898, 81.000000, 85.024491,
	89.097188, 93.216975, 97.382800, 101.593667, 105.848633, 110.146801, 114.487321, 118.869381, 123.292209,
	127.755065, 132.257246, 136.798076, 141.376907, 145.993119, 150.646117, 155.335327, 160.060199, 164.820202,
	169.614826, 174.443577, 179.305980, 184.201575, 189.129918, 194.090580, 199.083145, 204.107210, 209.162385,
	214.248292, 219.364564, 224.510845, 229.686789, 234.892058, 240.126328, 245.389280, 250.680604, 256.000000,
	261.347174, 266.721841, 272.123723, 277.552547, 283.008049, 288.489971, 293.998060, 299.532071, 305.091761,
	310.676898, 316.287249, 321.922592, 327.582707, 333.267377, 338.976394, 344.709550, 350.466646, 356.247482,
	362.051866, 367.879608, 373.730522, 379.604427, 385.501143, 391.420496, 397.362314, 403.326427, 409.312672,
	415.320884, 421.350905, 427.402579, 433.475750, 439.570269, 445.685987, 451.822757, 457.980436, 464.158883,
	470.357960, 476.577530, 482.817459, 489.077615, 495.357868, 501.658090, 507.978156, 514.317941, 520.677324,
	527.056184, 533.454404, 539.871867, 546.308458, 552.764065, 559.238575, 565.731879, 572.243870, 578.774440,
	585.323483, 591.890898, 598.476581, 605.080431, 611.702349, 618.342238, 625.000000, 631.675540, 638.368763,
	645.079578,
}

func l3Pow43(x int) float32 {
	if x < 129 {
		return mp3Pow43[16+x]
	}
	mult := float32(256)
	if x < 1024 {
		mult = 16
		x <<= 3
	}
	sign := (2 * x) & 64
	frac := float32((x&63)-sign) / float32((x&^63)+sign)
	return mp3Pow43[16+((x+sign)>>6)] * (1.0 + frac*((4.0/3.0)+frac*(2.0/9.0))) * mult
}

var mp3HuffTabs = [...]int16{
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	785, 785, 785, 785, 784, 784, 784, 784, 513, 513, 513, 513, 513, 513, 513, 513,
	256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256,
	-255, 1313, 1298, 1282, 785, 785, 785, 785, 784, 784, 784, 784, 769, 769, 769, 769,
	256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256,
	290, 288, -255, 1313, 1298, 1282, 769, 769, 769, 769, 529, 529, 529, 529, 529, 529,
	529, 529, 528, 528, 528, 528, 528, 528, 528, 528, 512, 512, 512, 512, 512, 512,
	512, 512, 290, 288, -253, -318, -351, -367, 785, 785, 785, 785, 784, 784, 784, 784,
	769, 769, 769, 769, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256,
	256, 256, 256, 256, 819, 818, 547, 547, 275, 275, 275, 275, 561, 560, 515, 546,
	289, 274, 288, 258, -254, -287, 1329, 1299, 1314, 1312, 1057, 1057, 1042, 1042, 1026, 1026,
	784, 784, 784, 784, 529, 529, 529, 529, 529, 529, 529, 529, 769, 769, 769, 769,
	768, 768, 768, 768, 563, 560, 306, 306, 291, 259, -252, -413, -477, -542, 1298, -575,
	1041, 1041, 784, 784, 784, 784, 769, 769, 769, 769, 256, 256, 256, 256, 256, 256,
	256, 256, 256, 256, 256, 256, 256, 256, 256, 256, -383, -399, 1107, 1092, 1106, 1061,
	849, 849, 789, 789, 1104, 1091, 773, 773, 1076, 1075, 341, 340, 325, 309, 834, 804,
	577, 577, 532, 532, 516, 516, 832, 818, 803, 816, 561, 561, 531, 531, 515, 546,
	289, 289, 288, 258, -252, -429, -493, -559, 1057, 1057, 1042, 1042, 529, 529, 529, 529,
	529, 529, 529, 529, 784, 784, 784, 784, 769, 769, 769, 769, 512, 512, 512, 512,
	512, 512, 512, 512, -382, 1077, -415, 1106, 1061, 1104, 849, 849, 789, 789, 1091, 1076,
	1029, 1075, 834, 834, 597, 581, 340, 340, 339, 324, 804, 833, 532, 532, 832, 772,
	818, 803, 817, 787, 816, 771, 290, 290, 290, 290, 288, 258, -253, -349, -414, -447,
	-463, 1329, 1299, -479, 1314, 1312, 1057, 1057, 1042, 1042, 1026, 1026, 785, 785, 785, 785,
	784, 784, 784, 784, 769, 769, 769, 769, 768, 768, 768, 768, -319, 851, 821, -335,
	836, 850, 805, 849, 341, 340, 325, 336, 533, 533, 579, 579, 564, 564, 773, 832,
	578, 548, 563, 516, 321, 276, 306, 291, 304, 259, -251, -572, -733, -830, -863, -879,
	1041, 1041, 784, 784, 784, 784, 769, 769, 769, 769, 256, 256, 256, 256, 256, 256,
	256, 256, 256, 256, 256, 256, 256, 256, 256, 256, -511, -527, -543, 1396, 1351, 1381,
	1366, 1395, 1335, 1380, -559, 1334, 1138, 1138, 1063, 1063, 1350, 1392, 1031, 1031, 1062, 1062,
	1364, 1363, 1120, 1120, 1333, 1348, 881, 881, 881, 881, 375, 374, 359, 373, 343, 358,
	341, 325, 791, 791, 1123, 1122, -703, 1105, 1045, -719, 865, 865, 790, 790, 774, 774,
	1104, 1029, 338, 293, 323, 308, -799, -815, 833, 788, 772, 818, 803, 816, 322, 292,
	307, 320, 561, 531, 515, 546, 289, 274, 288, 258, -251, -525, -605, -685, -765, -831,
	-846, 1298, 1057, 1057, 1312, 1282, 785, 785, 785, 785, 784, 784, 784, 784, 769, 769,
	769, 769, 512, 512, 512, 512, 512, 512, 512, 512, 1399, 1398, 1383, 1367, 1382, 1396,
	1351, -511, 1381, 1366, 1139, 1139, 1079, 1079, 1124, 1124, 1364, 1349, 1363, 1333, 882, 882,
	882, 882, 807, 807, 807, 807, 1094, 1094, 1136, 1136, 373, 341, 535, 535, 881, 775,
	867, 822, 774, -591, 324, 338, -671, 849, 550, 550, 866, 864, 609, 609, 293, 336,
	534, 534, 789, 835, 773, -751, 834, 804, 308, 307, 833, 788, 832, 772, 562, 562,
	547, 547, 305, 275, 560, 515, 290, 290, -252, -397, -477, -557, -622, -653, -719, -735,
	-750, 1329, 1299, 1314, 1057, 1057, 1042, 1042, 1312, 1282, 1024, 1024, 785, 785, 785, 785,
	784, 784, 784, 784, 769, 769, 769, 769, -383, 1127, 1141, 1111, 1126, 1140, 1095, 1110,
	869, 869, 883, 883, 1079, 1109, 882, 882, 375, 374, 807, 868, 838, 881, 791, -463,
	867, 822, 368, 263, 852, 837, 836, -543, 610, 610, 550, 550, 352, 336, 534, 534,
	865, 774, 851, 821, 850, 805, 593, 533, 579, 564, 773, 832, 578, 578, 548, 548,
	577, 577, 307, 276, 306, 291, 516, 560, 259, 259, -250, -2107, -2507, -2764, -2909, -2974,
	-3007, -3023, 1041, 1041, 1040, 1040, 769, 769, 769, 769, 256, 256, 256, 256, 256, 256,
	256, 256, 256, 256, 256, 256, 256, 256, 256, 256, -767, -1052, -1213, -1277, -1358, -1405,
	-1469, -1535, -1550, -1582, -1614, -1647, -1662, -1694, -1726, -1759, -1774, -1807, -1822, -1854, -1886, 1565,
	-1919, -1935, -1951, -1967, 1731, 1730, 1580, 1717, -1983, 1729, 1564, -1999, 1548, -2015, -2031, 1715,
	1595, -2047, 1714, -2063, 1610, -2079, 1609, -2095, 1323, 1323, 1457, 1457, 1307, 1307, 1712, 1547,
	1641, 1700, 1699, 1594, 1685, 1625, 1442, 1442, 1322, 1322, -780, -973, -910, 1279, 1278, 1277,
	1262, 1276, 1261, 1275, 1215, 1260, 1229, -959, 974, 974, 989, 989, -943, 735, 478, 478,
	495, 463, 506, 414, -1039, 1003, 958, 1017, 927, 942, 987, 957, 431, 476, 1272, 1167,
	1228, -1183, 1256, -1199, 895, 895, 941, 941, 1242, 1227, 1212, 1135, 1014, 1014, 490, 489,
	503, 487, 910, 1013, 985, 925, 863, 894, 970, 955, 1012, 847, -1343, 831, 755, 755,
	984, 909, 428, 366, 754, 559, -1391, 752, 486, 457, 924, 997, 698, 698, 983, 893,
	740, 740, 908, 877, 739, 739, 667, 667, 953, 938, 497, 287, 271, 271, 683, 606,
	590, 712, 726, 574, 302, 302, 738, 736, 481, 286, 526, 725, 605, 711, 636, 724,
	696, 651, 589, 681, 666, 710, 364, 467, 573, 695, 466, 466, 301, 465, 379, 379,
	709, 604, 665, 679, 316, 316, 634, 633, 436, 436, 464, 269, 424, 394, 452, 332,
	438, 363, 347, 408, 393, 448, 331, 422, 362, 407, 392, 421, 346, 406, 391, 376,
	375, 359, 1441, 1306, -2367, 1290, -2383, 1337, -2399, -2415, 1426, 1321, -2431, 1411, 1336, -2447,
	-2463, -2479, 1169, 1169, 1049, 1049, 1424, 1289, 1412, 1352, 1319, -2495, 1154, 1154, 1064, 1064,
	1153, 1153, 416, 390, 360, 404, 403, 389, 344, 374, 373, 343, 358, 372, 327, 357,
	342, 311, 356, 326, 1395, 1394, 1137, 1137, 1047, 1047, 1365, 1392, 1287, 1379, 1334, 1364,
	1349, 1378, 1318, 1363, 792, 792, 792, 792, 1152, 1152, 1032, 1032, 1121, 1121, 1046, 1046,
	1120, 1120, 1030, 1030, -2895, 1106, 1061, 1104, 849, 849, 789, 789, 1091, 1076, 1029, 1090,
	1060, 1075, 833, 833, 309, 324, 532, 532, 832, 772, 818, 803, 561, 561, 531, 560,
	515, 546, 289, 274, 288, 258, -250, -1179, -1579, -1836, -1996, -2124, -2253, -2333, -2413, -2477,
	-2542, -2574, -2607, -2622, -2655, 1314, 1313, 1298, 1312, 1282, 785, 785, 785, 785, 1040, 1040,
	1025, 1025, 768, 768, 768, 768, -766, -798, -830, -862, -895, -911, -927, -943, -959, -975,
	-991, -1007, -1023, -1039, -1055, -1070, 1724, 1647, -1103, -1119, 1631, 1767, 1662, 1738, 1708, 1723,
	-1135, 1780, 1615, 1779, 1599, 1677, 1646, 1778, 1583, -1151, 1777, 1567, 1737, 1692, 1765, 1722,
	1707, 1630, 1751, 1661, 1764, 1614, 1736, 1676, 1763, 1750, 1645, 1598, 1721, 1691, 1762, 1706,
	1582, 1761, 1566, -1167, 1749, 1629, 767, 766, 751, 765, 494, 494, 735, 764, 719, 749,
	734, 763, 447, 447, 748, 718, 477, 506, 431, 491, 446, 476, 461, 505, 415, 430,
	475, 445, 504, 399, 460, 489, 414, 503, 383, 474, 429, 459, 502, 502, 746, 752,
	488, 398, 501, 473, 413, 472, 486, 271, 480, 270, -1439, -1455, 1357, -1471, -1487, -1503,
	1341, 1325, -1519, 1489, 1463, 1403, 1309, -1535, 1372, 1448, 1418, 1476, 1356, 1462, 1387, -1551,
	1475, 1340, 1447, 1402, 1386, -1567, 1068, 1068, 1474, 1461, 455, 380, 468, 440, 395, 425,
	410, 454, 364, 467, 466, 464, 453, 269, 409, 448, 268, 432, 1371, 1473, 1432, 1417,
	1308, 1460, 1355, 1446, 1459, 1431, 1083, 1083, 1401, 1416, 1458, 1445, 1067, 1067, 1370, 1457,
	1051, 1051, 1291, 1430, 1385, 1444, 1354, 1415, 1400, 1443, 1082, 1082, 1173, 1113, 1186, 1066,
	1185, 1050, -1967, 1158, 1128, 1172, 1097, 1171, 1081, -1983, 1157, 1112, 416, 266, 375, 400,
	1170, 1142, 1127, 1065, 793, 793, 1169, 1033, 1156, 1096, 1141, 1111, 1155, 1080, 1126, 1140,
	898, 898, 808, 808, 897, 897, 792, 792, 1095, 1152, 1032, 1125, 1110, 1139, 1079, 1124,
	882, 807, 838, 881, 853, 791, -2319, 867, 368, 263, 822, 852, 837, 866, 806, 865,
	-2399, 851, 352, 262, 534, 534, 821, 836, 594, 594, 549, 549, 593, 593, 533, 533,
	848, 773, 579, 579, 564, 578, 548, 563, 276, 276, 577, 576, 306, 291, 516, 560,
	305, 305, 275, 259, -251, -892, -2058, -2620, -2828, -2957, -3023, -3039, 1041, 1041, 1040, 1040,
	769, 769, 769, 769, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256, 256,
	256, 256, 256, 256, -511, -527, -543, -559, 1530, -575, -591, 1528, 1527, 1407, 1526, 1391,
	1023, 1023, 1023, 1023, 1525, 1375, 1268, 1268, 1103, 1103, 1087, 1087, 1039, 1039, 1523, -604,
	815, 815, 815, 815, 510, 495, 509, 479, 508, 463, 507, 447, 431, 505, 415, 399,
	-734, -782, 1262, -815, 1259, 1244, -831, 1258, 1228, -847, -863, 1196, -879, 1253, 987, 987,
	748, -767, 493, 493, 462, 477, 414, 414, 686, 669, 478, 446, 461, 445, 474, 429,
	487, 458, 412, 471, 1266, 1264, 1009, 1009, 799, 799, -1019, -1276, -1452, -1581, -1677, -1757,
	-1821, -1886, -1933, -1997, 1257, 1257, 1483, 1468, 1512, 1422, 1497, 1406, 1467, 1496, 1421, 1510,
	1134, 1134, 1225, 1225, 1466, 1451, 1374, 1405, 1252, 1252, 1358, 1480, 1164, 1164, 1251, 1251,
	1238, 1238, 1389, 1465, -1407, 1054, 1101, -1423, 1207, -1439, 830, 830, 1248, 1038, 1237, 1117,
	1223, 1148, 1236, 1208, 411, 426, 395, 410, 379, 269, 1193, 1222, 1132, 1235, 1221, 1116,
	976, 976, 1192, 1162, 1177, 1220, 1131, 1191, 963, 963, -1647, 961, 780, -1663, 558, 558,
	994, 993, 437, 408, 393, 407, 829, 978, 813, 797, 947, -1743, 721, 721, 377, 392,
	844, 950, 828, 890, 706, 706, 812, 859, 796, 960, 948, 843, 934, 874, 571, 571,
	-1919, 690, 555, 689, 421, 346, 539, 539, 944, 779, 918, 873, 932, 842, 903, 888,
	570, 570, 931, 917, 674, 674, -2575, 1562, -2591, 1609, -2607, 1654, 1322, 1322, 1441, 1441,
	1696, 1546, 1683, 1593, 1669, 1624, 1426, 1426, 1321, 1321, 1639, 1680, 1425, 1425, 1305, 1305,
	1545, 1668, 1608, 1623, 1667, 1592, 1638, 1666, 1320, 1320, 1652, 1607, 1409, 1409, 1304, 1304,
	1288, 1288, 1664, 1637, 1395, 1395, 1335, 1335, 1622, 1636, 1394, 1394, 1319, 1319, 1606, 1621,
	1392, 1392, 1137, 1137, 1137, 1137, 345, 390, 360, 375, 404, 373, 1047, -2751, -2767, -2783,
	1062, 1121, 1046, -2799, 1077, -2815, 1106, 1061, 789, 789, 1105, 1104, 263, 355, 310, 340,
	325, 354, 352, 262, 339, 324, 1091, 1076, 1029, 1090, 1060, 1075, 833, 833, 788, 788,
	1088, 1028, 818, 818, 803, 803, 561, 561, 531, 531, 816, 771, 546, 546, 289, 274,
	288, 258, -253, -317, -381, -446, -478, -509, 1279, 1279, -811, -1179, -1451, -1756, -1900, -2028,
	-2189, -2253, -2333, -2414, -2445, -2511, -2526, 1313, 1298, -2559, 1041, 1041, 1040, 1040, 1025, 1025,
	1024, 1024, 1022, 1007, 1021, 991, 1020, 975, 1019, 959, 687, 687, 1018, 1017, 671, 671,
	655, 655, 1016, 1015, 639, 639, 758, 758, 623, 623, 757, 607, 756, 591, 755, 575,
	754, 559, 543, 543, 1009, 783, -575, -621, -685, -749, 496, -590, 750, 749, 734, 748,
	974, 989, 1003, 958, 988, 973, 1002, 942, 987, 957, 972, 1001, 926, 986, 941, 971,
	956, 1000, 910, 985, 925, 999, 894, 970, -1071, -1087, -1102, 1390, -1135, 1436, 1509, 1451,
	1374, -1151, 1405, 1358, 1480, 1420, -1167, 1507, 1494, 1389, 1342, 1465, 1435, 1450, 1326, 1505,
	1310, 1493, 1373, 1479, 1404, 1492, 1464, 1419, 428, 443, 472, 397, 736, 526, 464, 464,
	486, 457, 442, 471, 484, 482, 1357, 1449, 1434, 1478, 1388, 1491, 1341, 1490, 1325, 1489,
	1463, 1403, 1309, 1477, 1372, 1448, 1418, 1433, 1476, 1356, 1462, 1387, -1439, 1475, 1340, 1447,
	1402, 1474, 1324, 1461, 1371, 1473, 269, 448, 1432, 1417, 1308, 1460, -1711, 1459, -1727, 1441,
	1099, 1099, 1446, 1386, 1431, 1401, -1743, 1289, 1083, 1083, 1160, 1160, 1458, 1445, 1067, 1067,
	1370, 1457, 1307, 1430, 1129, 1129, 1098, 1098, 268, 432, 267, 416, 266, 400, -1887, 1144,
	1187, 1082, 1173, 1113, 1186, 1066, 1050, 1158, 1128, 1143, 1172, 1097, 1171, 1081, 420, 391,
	1157, 1112, 1170, 1142, 1127, 1065, 1169, 1049, 1156, 1096, 1141, 1111, 1155, 1080, 1126, 1154,
	1064, 1153, 1140, 1095, 1048, -2159, 1125, 1110, 1137, -2175, 823, 823, 1139, 1138, 807, 807,
	384, 264, 368, 263, 868, 838, 853, 791, 867, 822, 852, 837, 866, 806, 865, 790,
	-2319, 851, 821, 836, 352, 262, 850, 805, 849, -2399, 533, 533, 835, 820, 336, 261,
	578, 548, 563, 577, 532, 532, 832, 772, 562, 562, 547, 547, 305, 275, 560, 515,
	290, 290, 288, 258,
}

var mp3HuffTab32 = [28]uint8{
	130, 162, 193, 209, 44, 28, 76, 140, 9, 9, 9, 9, 9, 9,
	9, 9, 190, 254, 222, 238, 126, 94, 157, 157, 109, 61, 173, 205,
}
var mp3HuffTab33 = [16]uint8{252, 236, 220, 204, 188, 172, 156, 140, 124, 108, 92, 76, 60, 44, 28, 12}
var mp3HuffTabIndex = [32]int16{
	0, 32, 64, 98, 0, 132, 180, 218, 292, 364, 426, 538, 648, 746, 0, 1126,
	1460, 1460, 1460, 1460, 1460, 1460, 1460, 1460, 1842, 1842, 1842, 1842, 1842, 1842, 1842, 1842,
}
var mp3Linbits = [32]uint8{
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	1, 2, 3, 4, 6, 8, 10, 13, 4, 5, 6, 7, 8, 9, 11, 13,
}

func l3Huffman(dst []float32, bs *mp3BitStream, grInfo *mp3L3GrInfo, scf []float32, layer3grLimit int) {
	var one float32
	ireg := 0
	bigValCnt := int(grInfo.bigValues)
	sfb := grInfo.sfbtab
	sfbIdx := 0
	scfIdx := 0
	dstIdx := 0

	buf := bs.buf
	bp := bs.pos / 8
	bsCache := (((uint32(buf[bp])*256+uint32(buf[bp+1]))*256+uint32(buf[bp+2]))*256 + uint32(buf[bp+3])) << uint(bs.pos&7)
	bsSh := (bs.pos & 7) - 8
	bp += 4

	checkBits := func() {
		for bsSh >= 0 {
			bsCache |= uint32(buf[bp]) << uint(bsSh)
			bp++
			bsSh -= 8
		}
	}

	var np int
	for bigValCnt > 0 {
		tabNum := grInfo.tableSelect[ireg]
		sfbCnt := int(grInfo.regionCount[ireg])
		ireg++
		codebook := mp3HuffTabs[mp3HuffTabIndex[tabNum]:]
		linbits := int(mp3Linbits[tabNum])
		if linbits != 0 {
			for {
				np = int(sfb[sfbIdx]) / 2
				sfbIdx++
				pairsToDecode := mp3Min(bigValCnt, np)
				one = scf[scfIdx]
				scfIdx++
				for {
					w := 5
					leaf := int(codebook[bsCache>>uint(32-w)])
					for leaf < 0 {
						bsCache <<= uint(w)
						bsSh += w
						w = leaf & 7
						leaf = int(codebook[int(bsCache>>uint(32-w))-(leaf>>3)])
					}
					fl := leaf >> 8
					bsCache <<= uint(fl)
					bsSh += fl

					for j := 0; j < 2; j++ {
						lsb := leaf & 0x0F
						if lsb == 15 {
							lsb += int(bsCache >> uint(32-linbits))
							bsCache <<= uint(linbits)
							bsSh += linbits
							checkBits()
							if int32(bsCache) < 0 {
								dst[dstIdx] = -one * l3Pow43(lsb)
							} else {
								dst[dstIdx] = one * l3Pow43(lsb)
							}
						} else {
							dst[dstIdx] = mp3Pow43[16+lsb-16*int(bsCache>>31)] * one
						}
						if lsb != 0 {
							bsCache <<= 1
							bsSh++
						}
						dstIdx++
						leaf >>= 4
					}
					checkBits()
					pairsToDecode--
					if pairsToDecode == 0 {
						break
					}
				}
				bigValCnt -= np
				sfbCnt--
				if bigValCnt <= 0 || sfbCnt < 0 {
					break
				}
			}
		} else {
			for {
				np = int(sfb[sfbIdx]) / 2
				sfbIdx++
				pairsToDecode := mp3Min(bigValCnt, np)
				one = scf[scfIdx]
				scfIdx++
				for {
					w := 5
					leaf := int(codebook[bsCache>>uint(32-w)])
					for leaf < 0 {
						bsCache <<= uint(w)
						bsSh += w
						w = leaf & 7
						leaf = int(codebook[int(bsCache>>uint(32-w))-(leaf>>3)])
					}
					fl := leaf >> 8
					bsCache <<= uint(fl)
					bsSh += fl

					for j := 0; j < 2; j++ {
						lsb := leaf & 0x0F
						dst[dstIdx] = mp3Pow43[16+lsb-16*int(bsCache>>31)] * one
						if lsb != 0 {
							bsCache <<= 1
							bsSh++
						}
						dstIdx++
						leaf >>= 4
					}
					checkBits()
					pairsToDecode--
					if pairsToDecode == 0 {
						break
					}
				}
				bigValCnt -= np
				sfbCnt--
				if bigValCnt <= 0 || sfbCnt < 0 {
					break
				}
			}
		}
	}

	var codebookCount1 []uint8
	if grInfo.count1Table != 0 {
		codebookCount1 = mp3HuffTab33[:]
	} else {
		codebookCount1 = mp3HuffTab32[:]
	}

	for np = 1 - bigValCnt; ; dstIdx += 4 {
		leaf := int(codebookCount1[bsCache>>28])
		if (leaf & 8) == 0 {
			leaf = int(codebookCount1[(leaf>>3)+int((bsCache<<4)>>uint(32-(leaf&3)))])
		}
		fl := leaf & 7
		bsCache <<= uint(fl)
		bsSh += fl
		if bp*8-24+bsSh > layer3grLimit {
			break
		}
		np--
		if np == 0 {
			np = int(sfb[sfbIdx]) / 2
			sfbIdx++
			if np == 0 {
				break
			}
			one = scf[scfIdx]
			scfIdx++
		}
		if (leaf & 128) != 0 {
			if int32(bsCache) < 0 {
				dst[dstIdx+0] = -one
			} else {
				dst[dstIdx+0] = one
			}
			bsCache <<= 1
			bsSh++
		}
		if (leaf & 64) != 0 {
			if int32(bsCache) < 0 {
				dst[dstIdx+1] = -one
			} else {
				dst[dstIdx+1] = one
			}
			bsCache <<= 1
			bsSh++
		}
		np--
		if np == 0 {
			np = int(sfb[sfbIdx]) / 2
			sfbIdx++
			if np == 0 {
				break
			}
			one = scf[scfIdx]
			scfIdx++
		}
		if (leaf & 32) != 0 {
			if int32(bsCache) < 0 {
				dst[dstIdx+2] = -one
			} else {
				dst[dstIdx+2] = one
			}
			bsCache <<= 1
			bsSh++
		}
		if (leaf & 16) != 0 {
			if int32(bsCache) < 0 {
				dst[dstIdx+3] = -one
			} else {
				dst[dstIdx+3] = one
			}
			bsCache <<= 1
			bsSh++
		}
		checkBits()
	}

	bs.pos = layer3grLimit
}

func l3MidsideStereo(left []float32, n int) {
	right := left[576:]
	for i := 0; i < n; i++ {
		a := left[i]
		b := right[i]
		left[i] = a + b
		right[i] = a - b
	}
}

func l3IntensityStereoBand(left []float32, n int, kl, kr float32) {
	for i := 0; i < n; i++ {
		left[i+576] = left[i] * kr
		left[i] = left[i] * kl
	}
}

func l3StereoTopBand(right []float32, sfb []uint8, nbands int, maxBand *[3]int) {
	maxBand[0], maxBand[1], maxBand[2] = -1, -1, -1
	off := 0
	for i := 0; i < nbands; i++ {
		n := int(sfb[i])
		for k := 0; k < n; k += 2 {
			if right[off+k] != 0 || right[off+k+1] != 0 {
				maxBand[i%3] = i
				break
			}
		}
		off += n
	}
}

var mp3Pan = [7 * 2]float32{
	0, 1, 0.21132487, 0.78867513, 0.36602540, 0.63397460, 0.5,
	0.5, 0.63397460, 0.36602540, 0.78867513, 0.21132487, 1, 0,
}

func l3StereoProcess(left []float32, istPos []uint8, sfb []uint8, hdr []byte, maxBand *[3]int, mpeg2Sh int) {
	maxPos := uint(64)
	if hdrTestMPEG1(hdr) {
		maxPos = 7
	}
	off := 0
	for i := 0; sfb[i] != 0; i++ {
		ipos := uint(istPos[i])
		if i > maxBand[i%3] && ipos < maxPos {
			var kl, kr float32
			s := float32(1)
			if hdrTestMSStereo(hdr) {
				s = 1.41421356
			}
			if hdrTestMPEG1(hdr) {
				kl = mp3Pan[2*ipos]
				kr = mp3Pan[2*ipos+1]
			} else {
				kl = 1
				kr = l3LdexpQ2(1, int(((ipos+1)>>1)<<uint(mpeg2Sh)))
				if (ipos & 1) != 0 {
					kl = kr
					kr = 1
				}
			}
			l3IntensityStereoBand(left[off:], int(sfb[i]), kl*s, kr*s)
		} else if hdrTestMSStereo(hdr) {
			l3MidsideStereo(left[off:], int(sfb[i]))
		}
		off += int(sfb[i])
	}
}

func l3IntensityStereo(left []float32, istPos []uint8, gr []mp3L3GrInfo, hdr []byte) {
	var maxBand [3]int
	nSFB := int(gr[0].nLongSFB) + int(gr[0].nShortSFB)
	maxBlocks := 1
	if gr[0].nShortSFB != 0 {
		maxBlocks = 3
	}
	l3StereoTopBand(left[576:], gr[0].sfbtab, nSFB, &maxBand)
	if gr[0].nLongSFB != 0 {
		m := mp3Max(mp3Max(maxBand[0], maxBand[1]), maxBand[2])
		maxBand[0], maxBand[1], maxBand[2] = m, m, m
	}
	for i := 0; i < maxBlocks; i++ {
		defaultPos := uint8(0)
		if hdrTestMPEG1(hdr) {
			defaultPos = 3
		}
		itop := nSFB - maxBlocks + i
		prev := itop - maxBlocks
		if maxBand[i] >= prev {
			istPos[itop] = defaultPos
		} else {
			istPos[itop] = istPos[prev]
		}
	}
	l3StereoProcess(left, istPos, gr[0].sfbtab, hdr, &maxBand, int(gr[1].scalefacCompress&1))
}

func l3Reorder(grbuf []float32, scratch []float32, sfb []uint8) {
	srcIdx := 0
	dstIdx := 0
	for sfbIdx := 0; sfb[sfbIdx] != 0; sfbIdx += 3 {
		length := int(sfb[sfbIdx])
		for i := 0; i < length; i++ {
			scratch[dstIdx] = grbuf[srcIdx+0*length]
			dstIdx++
			scratch[dstIdx] = grbuf[srcIdx+1*length]
			dstIdx++
			scratch[dstIdx] = grbuf[srcIdx+2*length]
			dstIdx++
			srcIdx++
		}
		srcIdx += 2 * length
	}
	copy(grbuf[:dstIdx], scratch[:dstIdx])
}

var mp3AA = [2][8]float32{
	{0.85749293, 0.88174200, 0.94962865, 0.98331459, 0.99551782, 0.99916056, 0.99989920, 0.99999316},
	{0.51449576, 0.47173197, 0.31337745, 0.18191320, 0.09457419, 0.04096558, 0.01419856, 0.00369997},
}

func l3Antialias(grbuf []float32, nbands int) {
	off := 0
	for ; nbands > 0; nbands-- {
		for i := 0; i < 8; i++ {
			u := grbuf[off+18+i]
			d := grbuf[off+17-i]
			grbuf[off+18+i] = u*mp3AA[0][i] - d*mp3AA[1][i]
			grbuf[off+17-i] = u*mp3AA[1][i] + d*mp3AA[0][i]
		}
		off += 18
	}
}

func l3DCT3_9(y *[9]float32) {
	s0, s2, s4, s6, s8 := y[0], y[2], y[4], y[6], y[8]
	t0 := s0 + s6*0.5
	s0 -= s6
	t4 := (s4 + s2) * 0.93969262
	t2 := (s8 + s2) * 0.76604444
	s6 = (s4 - s8) * 0.17364818
	s4 += s8 - s2

	s2 = s0 - s4*0.5
	y[4] = s4 + s0
	s8 = t0 - t2 + s6
	s0 = t0 - t4 + t2
	s4 = t0 + t4 - s6

	s1, s3, s5, s7 := y[1], y[3], y[5], y[7]

	s3 *= 0.86602540
	t0 = (s5 + s1) * 0.98480775
	t4 = (s5 - s7) * 0.34202014
	t2 = (s1 + s7) * 0.64278761
	s1 = (s1 - s5 - s7) * 0.86602540

	s5 = t0 - s3 - t2
	s7 = t4 - s3 - t0
	s3 = t4 + s3 - t2

	y[0] = s4 - s7
	y[1] = s2 + s1
	y[2] = s0 - s3
	y[3] = s8 + s5
	y[5] = s8 - s5
	y[6] = s0 + s3
	y[7] = s2 - s1
	y[8] = s4 + s7
}

var mp3Twid9 = [18]float32{
	0.73727734, 0.79335334, 0.84339145, 0.88701083, 0.92387953, 0.95371695,
	0.97629601, 0.99144486, 0.99904822, 0.67559021, 0.60876143, 0.53729961,
	0.46174861, 0.38268343, 0.30070580, 0.21643961, 0.13052619, 0.04361938,
}

func l3IMDCT36(grbuf []float32, overlap []float32, window *[18]float32, nbands int) {
	goff, ooff := 0, 0
	for j := 0; j < nbands; j++ {
		var co, si [9]float32
		co[0] = -grbuf[goff+0]
		si[0] = grbuf[goff+17]
		for i := 0; i < 4; i++ {
			si[8-2*i] = grbuf[goff+4*i+1] - grbuf[goff+4*i+2]
			co[1+2*i] = grbuf[goff+4*i+1] + grbuf[goff+4*i+2]
			si[7-2*i] = grbuf[goff+4*i+4] - grbuf[goff+4*i+3]
			co[2+2*i] = -(grbuf[goff+4*i+3] + grbuf[goff+4*i+4])
		}
		l3DCT3_9(&co)
		l3DCT3_9(&si)

		si[1] = -si[1]
		si[3] = -si[3]
		si[5] = -si[5]
		si[7] = -si[7]

		for i := 0; i < 9; i++ {
			ovl := overlap[ooff+i]
			sum := co[i]*mp3Twid9[9+i] + si[i]*mp3Twid9[i]
			overlap[ooff+i] = co[i]*mp3Twid9[i] - si[i]*mp3Twid9[9+i]
			grbuf[goff+i] = ovl*window[i] - sum*window[9+i]
			grbuf[goff+17-i] = ovl*window[9+i] + sum*window[i]
		}
		goff += 18
		ooff += 9
	}
}

func l3IDCT3(x0, x1, x2 float32, dst *[3]float32) {
	m1 := x1 * 0.86602540
	a1 := x0 - x2*0.5
	dst[1] = x0 + x2
	dst[0] = a1 + m1
	dst[2] = a1 - m1
}

var mp3Twid3 = [6]float32{0.79335334, 0.92387953, 0.99144486, 0.60876143, 0.38268343, 0.13052619}

func l3IMDCT12(x []float32, dst []float32, overlap []float32) {
	var co, si [3]float32
	l3IDCT3(-x[0], x[6]+x[3], x[12]+x[9], &co)
	l3IDCT3(x[15], x[12]-x[9], x[6]-x[3], &si)
	si[1] = -si[1]

	for i := 0; i < 3; i++ {
		ovl := overlap[i]
		sum := co[i]*mp3Twid3[3+i] + si[i]*mp3Twid3[i]
		overlap[i] = co[i]*mp3Twid3[i] - si[i]*mp3Twid3[3+i]
		dst[i] = ovl*mp3Twid3[2-i] - sum*mp3Twid3[5-i]
		dst[5-i] = ovl*mp3Twid3[5-i] + sum*mp3Twid3[2-i]
	}
}

func l3IMDCTShort(grbuf []float32, overlap []float32, nbands int) {
	goff, ooff := 0, 0
	for ; nbands > 0; nbands-- {
		var tmp [18]float32
		copy(tmp[:], grbuf[goff:goff+18])
		copy(grbuf[goff:goff+6], overlap[ooff:ooff+6])
		l3IMDCT12(tmp[0:], grbuf[goff+6:], overlap[ooff+6:])
		l3IMDCT12(tmp[1:], grbuf[goff+12:], overlap[ooff+6:])
		l3IMDCT12(tmp[2:], overlap[ooff:], overlap[ooff+6:])
		goff += 18
		ooff += 9
	}
}

func l3ChangeSign(grbuf []float32) {
	off := 18
	for b := 0; b < 32; b += 2 {
		for i := 1; i < 18; i += 2 {
			grbuf[off+i] = -grbuf[off+i]
		}
		off += 36
	}
}

var mp3MDCTWindow = [2][18]float32{
	{
		0.99904822, 0.99144486, 0.97629601, 0.95371695, 0.92387953,
		0.88701083, 0.84339145, 0.79335334, 0.73727734, 0.04361938,
		0.13052619, 0.21643961, 0.30070580, 0.38268343, 0.46174861,
		0.53729961, 0.60876143, 0.67559021,
	},
	{
		1, 1, 1, 1, 1, 1, 0.99144486, 0.92387953, 0.79335334, 0, 0, 0, 0, 0,
		0, 0.13052619, 0.38268343, 0.60876143,
	},
}

func l3IMDCTGr(grbuf []float32, overlap []float32, blockType uint8, nLongBands int) {
	if nLongBands != 0 {
		l3IMDCT36(grbuf, overlap, &mp3MDCTWindow[0], nLongBands)
		grbuf = grbuf[18*nLongBands:]
		overlap = overlap[9*nLongBands:]
	}
	if blockType == mp3ShortBlockType {
		l3IMDCTShort(grbuf, overlap, 32-nLongBands)
	} else {
		wIdx := 0
		if blockType == mp3StopBlockType {
			wIdx = 1
		}
		l3IMDCT36(grbuf, overlap, &mp3MDCTWindow[wIdx], 32-nLongBands)
	}
}

func l3SaveReservoir(h *mp3dec, s *mp3decScratch) {
	pos := (s.bs.pos + 7) / 8
	remains := s.bs.limit/8 - pos
	if remains > mp3MaxBitReservoirBytes {
		pos += remains - mp3MaxBitReservoirBytes
		remains = mp3MaxBitReservoirBytes
	}
	if remains > 0 {
		copy(h.reservBuf[:remains], s.maindata[pos:pos+remains])
	}
	h.reserv = remains
}

func l3RestoreReservoir(h *mp3dec, bs *mp3BitStream, s *mp3decScratch, mainDataBegin int) bool {
	frameBytes := (bs.limit - bs.pos) / 8
	bytesHave := mp3Min(h.reserv, mainDataBegin)
	srcStart := mp3Max(0, h.reserv-mainDataBegin)
	copy(s.maindata[:bytesHave], h.reservBuf[srcStart:srcStart+bytesHave])
	copy(s.maindata[bytesHave:bytesHave+frameBytes], bs.buf[bs.pos/8:bs.pos/8+frameBytes])
	// Zero-pad tail for safe lookahead in l3Huffman.
	end := bytesHave + frameBytes
	for i := 0; i < 8 && end+i < len(s.maindata); i++ {
		s.maindata[end+i] = 0
	}
	s.bs.init(s.maindata[:], end)
	return h.reserv >= mainDataBegin
}

func l3Decode(h *mp3dec, s *mp3decScratch, grInfo []mp3L3GrInfo, nch int) {
	for ch := 0; ch < nch; ch++ {
		layer3grLimit := s.bs.pos + int(grInfo[ch].part23Length)
		l3DecodeScalefactors(h.header[:], s.istPos[ch][:], &s.bs, &grInfo[ch], s.scf[:], ch)
		l3Huffman(s.grbuf[ch*576:(ch+1)*576], &s.bs, &grInfo[ch], s.scf[:], layer3grLimit)
	}

	if hdrTestIStereo(h.header[:]) {
		l3IntensityStereo(s.grbuf[:], s.istPos[1][:], grInfo, h.header[:])
	} else if hdrIsMSStereo(h.header[:]) {
		l3MidsideStereo(s.grbuf[:], 576)
	}

	for ch := 0; ch < nch; ch++ {
		gr := &grInfo[ch]
		aaBands := 31
		nLongBands := 0
		if gr.mixedBlockFlag != 0 {
			nLongBands = 2
		}
		if hdrGetMySampleRate(h.header[:]) == 2 {
			nLongBands <<= 1
		}

		chBuf := s.grbuf[ch*576 : (ch+1)*576]
		if gr.nShortSFB != 0 {
			aaBands = nLongBands - 1
			l3Reorder(chBuf[nLongBands*18:], s.syn[:], gr.sfbtab[gr.nLongSFB:])
		}

		l3Antialias(chBuf, aaBands)
		l3IMDCTGr(chBuf, h.mdctOverlap[ch][:], gr.blockType, nLongBands)
		l3ChangeSign(chBuf)
	}
}

var mp3Sec = [24]float32{
	10.19000816, 0.50060302, 0.50241929, 3.40760851, 0.50547093, 0.52249861,
	2.05778098, 0.51544732, 0.56694406, 1.48416460, 0.53104258, 0.64682180,
	1.16943991, 0.55310392, 0.78815460, 0.97256821, 0.58293498, 1.06067765,
	0.83934963, 0.62250412, 1.72244716, 0.74453628, 0.67480832, 5.10114861,
}

func mp3dDCTII(grbuf []float32, n int) {
	for k := 0; k < n; k++ {
		var t [4][8]float32
		y := grbuf[k:]

		for i := 0; i < 8; i++ {
			x0 := y[i*18]
			x1 := y[(15-i)*18]
			x2 := y[(16+i)*18]
			x3 := y[(31-i)*18]
			t0 := x0 + x3
			t1 := x1 + x2
			t2 := (x1 - x2) * mp3Sec[3*i+0]
			t3 := (x0 - x3) * mp3Sec[3*i+1]
			t[0][i] = t0 + t1
			t[1][i] = (t0 - t1) * mp3Sec[3*i+2]
			t[2][i] = t3 + t2
			t[3][i] = (t3 - t2) * mp3Sec[3*i+2]
		}
		for i := 0; i < 4; i++ {
			x := &t[i]
			x0, x1, x2, x3, x4, x5, x6, x7 := x[0], x[1], x[2], x[3], x[4], x[5], x[6], x[7]
			xt := x0 - x7
			x0 += x7
			x7 = x1 - x6
			x1 += x6
			x6 = x2 - x5
			x2 += x5
			x5 = x3 - x4
			x3 += x4
			x4 = x0 - x3
			x0 += x3
			x3 = x1 - x2
			x1 += x2
			x[0] = x0 + x1
			x[4] = (x0 - x1) * 0.70710677
			x5 = x5 + x6
			x6 = (x6 + x7) * 0.70710677
			x7 = x7 + xt
			x3 = (x3 + x4) * 0.70710677
			x5 -= x7 * 0.198912367
			x7 += x5 * 0.382683432
			x5 -= x7 * 0.198912367
			x0 = xt - x6
			xt += x6
			x[1] = (xt + x7) * 0.50979561
			x[2] = (x4 + x3) * 0.54119611
			x[3] = (x0 - x5) * 0.60134488
			x[5] = (x0 + x5) * 0.89997619
			x[6] = (x4 - x3) * 1.30656302
			x[7] = (xt - x7) * 2.56291556
		}
		yoff := 0
		for i := 0; i < 7; i++ {
			y[yoff+0*18] = t[0][i]
			y[yoff+1*18] = t[2][i] + t[3][i] + t[3][i+1]
			y[yoff+2*18] = t[1][i] + t[1][i+1]
			y[yoff+3*18] = t[2][i+1] + t[3][i] + t[3][i+1]
			yoff += 4 * 18
		}
		y[yoff+0*18] = t[0][7]
		y[yoff+1*18] = t[2][7] + t[3][7]
		y[yoff+2*18] = t[1][7]
		y[yoff+3*18] = t[3][7]
	}
}

func mp3dScalePCM(sample float32) int16 {
	if sample >= 32766.5 {
		return 32767
	}
	if sample <= -32767.5 {
		return -32768
	}
	s := int16(sample + 0.5)
	if s < 0 {
		s--
	}
	return s
}

func mp3dSynthPair(pcm []int16, nch int, z []float32) {
	a := (z[14*64] - z[0]) * 29
	a += (z[1*64] + z[13*64]) * 213
	a += (z[12*64] - z[2*64]) * 459
	a += (z[3*64] + z[11*64]) * 2037
	a += (z[10*64] - z[4*64]) * 5153
	a += (z[5*64] + z[9*64]) * 6574
	a += (z[8*64] - z[6*64]) * 37489
	a += z[7*64] * 75038
	pcm[0] = mp3dScalePCM(a)

	z = z[2:]
	a = z[14*64] * 104
	a += z[12*64] * 1567
	a += z[10*64] * 9727
	a += z[8*64] * 64019
	a += z[6*64] * -9975
	a += z[4*64] * -45
	a += z[2*64] * 146
	a += z[0*64] * -5
	pcm[16*nch] = mp3dScalePCM(a)
}

var mp3Win = [15 * 16]float32{
	-1, 26, -31, 208, 218, 401, -519, 2063, 2000, 4788, -5517, 7134, 5959, 35640, -39336, 74992,
	-1, 24, -35, 202, 222, 347, -581, 2080, 1952, 4425, -5879, 7640, 5288, 33791, -41176, 74856,
	-1, 21, -38, 196, 225, 294, -645, 2087, 1893, 4063, -6237, 8092, 4561, 31947, -43006, 74630,
	-1, 19, -41, 190, 227, 244, -711, 2085, 1822, 3705, -6589, 8492, 3776, 30112, -44821, 74313,
	-1, 17, -45, 183, 228, 197, -779, 2075, 1739, 3351, -6935, 8840, 2935, 28289, -46617, 73908,
	-1, 16, -49, 176, 228, 153, -848, 2057, 1644, 3004, -7271, 9139, 2037, 26482, -48390, 73415,
	-2, 14, -53, 169, 227, 111, -919, 2032, 1535, 2663, -7597, 9389, 1082, 24694, -50137, 72835,
	-2, 13, -58, 161, 224, 72, -991, 2001, 1414, 2330, -7910, 9592, 70, 22929, -51853, 72169,
	-2, 11, -63, 154, 221, 36, -1064, 1962, 1280, 2006, -8209, 9750, -998, 21189, -53534, 71420,
	-2, 10, -68, 147, 215, 2, -1137, 1919, 1131, 1692, -8491, 9863, -2122, 19478, -55178, 70590,
	-3, 9, -73, 139, 208, -29, -1210, 1870, 970, 1388, -8755, 9935, -3300, 17799, -56778, 69679,
	-3, 8, -79, 132, 200, -57, -1283, 1817, 794, 1095, -8998, 9966, -4533, 16155, -58333, 68692,
	-4, 7, -85, 125, 189, -83, -1356, 1759, 605, 814, -9219, 9959, -5818, 14548, -59838, 67629,
	-4, 7, -91, 117, 177, -106, -1428, 1698, 402, 545, -9416, 9916, -7154, 12980, -61289, 66494,
	-5, 6, -97, 111, 163, -127, -1498, 1634, 185, 288, -9585, 9838, -8540, 11455, -62684, 65290,
}

func mp3dSynth(xl []float32, dstl []int16, nch int, lins []float32) {
	xr := xl[576*(nch-1):]
	dstr := dstl[nch-1:]
	zlinOff := 15 * 64
	wIdx := 0

	lins[zlinOff+4*15] = xl[18*16]
	lins[zlinOff+4*15+1] = xr[18*16]
	lins[zlinOff+4*15+2] = xl[0]
	lins[zlinOff+4*15+3] = xr[0]

	lins[zlinOff+4*31] = xl[1+18*16]
	lins[zlinOff+4*31+1] = xr[1+18*16]
	lins[zlinOff+4*31+2] = xl[1]
	lins[zlinOff+4*31+3] = xr[1]

	mp3dSynthPair(dstr, nch, lins[4*15+1:])
	mp3dSynthPair(dstr[32*nch:], nch, lins[4*15+64+1:])
	mp3dSynthPair(dstl, nch, lins[4*15:])
	mp3dSynthPair(dstl[32*nch:], nch, lins[4*15+64:])

	for i := 14; i >= 0; i-- {
		var a, b [4]float32

		lins[zlinOff+4*i] = xl[18*(31-i)]
		lins[zlinOff+4*i+1] = xr[18*(31-i)]
		lins[zlinOff+4*i+2] = xl[1+18*(31-i)]
		lins[zlinOff+4*i+3] = xr[1+18*(31-i)]
		lins[zlinOff+4*(i+16)] = xl[1+18*(1+i)]
		lins[zlinOff+4*(i+16)+1] = xr[1+18*(1+i)]
		lins[zlinOff+4*(i-16)+2] = xl[18*(1+i)]
		lins[zlinOff+4*(i-16)+3] = xr[18*(1+i)]

		for k := 0; k < 8; k++ {
			w0 := mp3Win[wIdx]
			w1 := mp3Win[wIdx+1]
			wIdx += 2
			vz := lins[zlinOff+4*i-k*64:]
			vy := lins[zlinOff+4*i-(15-k)*64:]
			switch {
			case k == 0:
				for j := 0; j < 4; j++ {
					b[j] = vz[j]*w1 + vy[j]*w0
					a[j] = vz[j]*w0 - vy[j]*w1
				}
			case k%2 == 1:
				for j := 0; j < 4; j++ {
					b[j] += vz[j]*w1 + vy[j]*w0
					a[j] += vy[j]*w1 - vz[j]*w0
				}
			default:
				for j := 0; j < 4; j++ {
					b[j] += vz[j]*w1 + vy[j]*w0
					a[j] += vz[j]*w0 - vy[j]*w1
				}
			}
		}

		dstr[(15-i)*nch] = mp3dScalePCM(a[1])
		dstr[(17+i)*nch] = mp3dScalePCM(b[1])
		dstl[(15-i)*nch] = mp3dScalePCM(a[0])
		dstl[(17+i)*nch] = mp3dScalePCM(b[0])
		dstr[(47-i)*nch] = mp3dScalePCM(a[3])
		dstr[(49+i)*nch] = mp3dScalePCM(b[3])
		dstl[(47-i)*nch] = mp3dScalePCM(a[2])
		dstl[(49+i)*nch] = mp3dScalePCM(b[2])
	}
}

func mp3dSynthGranule(qmfState []float32, grbuf []float32, nbands, nch int, pcm []int16, lins []float32) {
	for i := 0; i < nch; i++ {
		mp3dDCTII(grbuf[576*i:], nbands)
	}
	copy(lins[:15*64], qmfState[:15*64])
	for i := 0; i < nbands; i += 2 {
		mp3dSynth(grbuf[i:], pcm[32*nch*i:], nch, lins[i*64:])
	}
	if nch == 1 {
		for i := 0; i < 15*64; i += 2 {
			qmfState[i] = lins[nbands*64+i]
		}
	} else {
		copy(qmfState[:15*64], lins[nbands*64:nbands*64+15*64])
	}
}

func mp3dMatchFrame(hdr []byte, mp3Bytes, frameBytes int) bool {
	i := 0
	for nmatch := 0; nmatch < mp3MaxFrameSyncMatches; nmatch++ {
		i += hdrFrameBytes(hdr[i:], frameBytes) + hdrPadding(hdr[i:])
		if i+mp3HdrSize > mp3Bytes {
			return nmatch > 0
		}
		if !hdrCompare(hdr, hdr[i:]) {
			return false
		}
	}
	return true
}

func mp3dFindFrame(mp3 []byte, mp3Bytes int, freeFormatBytes *int, ptrFrameBytes *int) int {
	i := 0
	for ; i < mp3Bytes-mp3HdrSize; i++ {
		cur := mp3[i:]
		if hdrValid(cur) {
			frameBytes := hdrFrameBytes(cur, *freeFormatBytes)
			frameAndPadding := frameBytes + hdrPadding(cur)

			for k := mp3HdrSize; frameBytes == 0 && k < mp3MaxFreeFormatFrameSize && i+2*k < mp3Bytes-mp3HdrSize; k++ {
				if hdrCompare(cur, cur[k:]) {
					fb := k - hdrPadding(cur)
					nextfb := fb + hdrPadding(cur[k:])
					if i+k+nextfb+mp3HdrSize > mp3Bytes || !hdrCompare(cur, cur[k+nextfb:]) {
						continue
					}
					frameAndPadding = k
					frameBytes = fb
					*freeFormatBytes = fb
				}
			}
			if (frameBytes != 0 && i+frameAndPadding <= mp3Bytes &&
				mp3dMatchFrame(cur, mp3Bytes-i, frameBytes)) ||
				(i == 0 && frameAndPadding == mp3Bytes) {
				*ptrFrameBytes = frameAndPadding
				return i
			}
			*freeFormatBytes = 0
		}
	}
	*ptrFrameBytes = 0
	return i
}

func (dec *mp3dec) init() {
	dec.header[0] = 0
}

func (dec *mp3dec) decodeFrame(mp3 []byte, pcm []int16, info *mp3decFrameInfo) int {
	mp3Bytes := len(mp3)
	i := 0
	frameSize := 0
	success := true
	var bsFrame mp3BitStream
	scratch := &dec.scratch

	if mp3Bytes > 4 && dec.header[0] == 0xff && hdrCompare(dec.header[:], mp3) {
		frameSize = hdrFrameBytes(mp3, dec.freeFormatBytes) + hdrPadding(mp3)
		if frameSize != mp3Bytes && (frameSize+mp3HdrSize > mp3Bytes || !hdrCompare(mp3, mp3[frameSize:])) {
			frameSize = 0
		}
	}
	if frameSize == 0 {
		dec.mdctOverlap = [2][9 * 32]float32{}
		dec.qmfState = [15 * 2 * 32]float32{}
		dec.reserv = 0
		dec.freeFormatBytes = 0
		dec.header = [4]byte{}
		dec.reservBuf = [mp3MaxBitReservoirBytes]byte{}
		i = mp3dFindFrame(mp3, mp3Bytes, &dec.freeFormatBytes, &frameSize)
		if frameSize == 0 || i+frameSize > mp3Bytes {
			info.frameBytes = i
			return 0
		}
	}

	hdr := mp3[i:]
	copy(dec.header[:], hdr[:mp3HdrSize])
	info.frameBytes = i + frameSize
	if hdrIsMono(hdr) {
		info.channels = 1
	} else {
		info.channels = 2
	}
	info.hz = int(hdrSampleRateHz(hdr))
	info.layer = 4 - hdrGetLayer(hdr)
	info.bitrateKbps = int(hdrBitrateKbps(hdr))

	if pcm == nil {
		return int(hdrFrameSamples(hdr))
	}

	bsFrame.init(hdr[mp3HdrSize:], frameSize-mp3HdrSize)
	if hdrIsCRC(hdr) {
		bsFrame.getBits(16)
	}

	if info.layer == 3 {
		mainDataBegin := l3ReadSideInfo(&bsFrame, scratch.grInfo[:], hdr)
		if mainDataBegin < 0 || bsFrame.pos > bsFrame.limit {
			dec.init()
			return 0
		}
		success = l3RestoreReservoir(dec, &bsFrame, scratch, mainDataBegin)
		if success {
			granules := 1
			if hdrTestMPEG1(hdr) {
				granules = 2
			}
			pcmOff := 0
			for igr := 0; igr < granules; igr++ {
				clear(scratch.grbuf[:])
				l3Decode(dec, scratch, scratch.grInfo[igr*info.channels:], info.channels)
				mp3dSynthGranule(dec.qmfState[:], scratch.grbuf[:], 18, info.channels, pcm[pcmOff:], scratch.syn[:])
				pcmOff += 576 * info.channels
			}
		}
		l3SaveReservoir(dec, scratch)
	} else {
		return 0
	}
	if !success {
		return 0
	}
	return int(hdrFrameSamples(dec.header[:]))
}
