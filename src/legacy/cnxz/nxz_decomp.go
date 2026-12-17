package cnxz

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// decompressor is the decompressor state (nxz_decompress_t), kept between the parts of a stream.
type decompressor struct {
	s *nxzDecompress
}

// newDecompressor is nxz_decompress_new.
func newDecompressor() decompressor {
	s, _ := alloc.New(nxzDecompress{})
	s.window, _ = alloc.New(nxzHistory{})
	s.dec.counts, _ = alloc.New(nxzCounts{})
	s.dec.table, _ = alloc.New(nxzSymbolsByCode{})
	for i := range s.dec.table {
		s.dec.table[i] = binary.LittleEndian.Uint16(nxzTable3[2*i:])
	}
	for i := range s.dec.lens {
		s.dec.lens[i] = nxzDecLen{bits: nxzTable4[2*i], base: nxzTable4[2*i+1]}
	}
	return decompressor{s: s}
}

// free is nxz_decompress_free.
func (d decompressor) free() {
	if d.s == nil {
		return
	}
	// sub57EA00, sub57E910
	alloc.Free(d.s.dec.table)
	alloc.Free(d.s.dec.counts)
	alloc.Free(d.s.window)
	alloc.Free(d.s)
}

// bits reads n bits of the stream from src[*si:end]. It reads a byte if it has less than n bits. If
// there is none left, it returns -1 and drops the bits it has.
func (d decompressor) bits(n int32, src unsafe.Pointer, si *int32, end int32) int32 {
	s := d.s
	cnt := int32(s.bit_cnt)
	if cnt < n {
		if *si >= end {
			s.bit_cnt = 0
			return -1
		}
		s.bit_buf = uint32(shl(uint32(*at8(src, *si)), 24-cnt) | uint32(s.bit_buf))
		*si++
		s.bit_cnt = uint32(cnt + 8)
	}
	v := shr(uint32(s.bit_buf), 32-n)
	s.bit_buf = uint32(shl(uint32(s.bit_buf), n))
	s.bit_cnt -= uint32(n)
	return int32(v)
}

// decompress is nxz_decompress: it decompresses src into dst, where *dleft and *sleft are the sizes
// of dst and src. It returns false when it stops at the end of src or dst; it then leaves *dleft and
// *sleft as they are, even if it wrote or read some of them. When it reaches the end of a block, it
// returns true and subtracts the sizes it wrote and read from *dleft and *sleft.
func (d decompressor) decompress(dst []byte, dleft *int, src []byte, sleft *int) bool {
	s := d.s
	out := unsafe.Pointer(unsafe.SliceData(dst))
	in := unsafe.Pointer(unsafe.SliceData(src))
	window := s.window
	counts := s.dec.counts
	table := s.dec.table
	oend := int32(*dleft)
	iend := int32(*sleft)
	var oi, si int32
	s.bit_cnt = 0
	if si >= iend {
		return false
	}
	for {
		// The group of the symbol (4 bits), then its index in the group.
		g := d.bits(4, in, &si, iend)
		var sym int32
		if n := int32(s.dec.lens[g].bits); n == 0 {
			sym = int32(int16(table[s.dec.lens[g].base]))
		} else {
			i := d.bits(n, in, &si, iend) + int32(s.dec.lens[g].base)
			if i >= nxzSymbols {
				return false
			}
			sym = int32(int16(table[i]))
		}
		counts[sym]++
		switch {
		case sym < 256:
			if oi >= oend {
				return false
			}
			*at8(out, oi) = byte(sym)
			oi++
			window[uint16(s.pos)] = byte(sym)
			s.pos++
		case sym == 272:
			d.readTable(in, &si, iend)
		case sym == 273:
			*dleft -= int(oi)
			*sleft -= int(si)
			return true
		default:
			if !d.copyMatch(sym, out, &oi, oend, in, &si, iend, window) {
				return false
			}
		}
		if si >= iend {
			return false
		}
	}
}

// readTable reads the code lengths of the 16 symbol groups after a table rebuild symbol, and sorts
// the symbols by their counts.
func (d decompressor) readTable(in unsafe.Pointer, si *int32, iend int32) {
	s := d.s
	var ent [nxzSymbols]uint32
	countSymbols(s.dec.counts, &ent)
	table := s.dec.table
	for i := int32(0); i < nxzSymbols; i++ {
		table[i] = uint16(ent[i])
	}
	var bits, base int32
	for k := int32(0); k < 16; k++ {
		// The increase of the code length, in unary: zeros ended by a one.
		i := int32(0)
		for ; ; i++ {
			cnt := int32(s.bit_cnt)
			if cnt < 1 {
				if *si >= iend {
					s.bit_cnt = 0
					break
				}
				s.bit_buf = uint32(shl(uint32(*at8(in, *si)), 24-cnt) | uint32(s.bit_buf))
				*si++
				s.bit_cnt = uint32(cnt + 8)
			}
			one := uint32(s.bit_buf) >> 31
			s.bit_cnt--
			s.bit_buf *= 2
			if one != 0 {
				break
			}
		}
		bits += i
		l := &s.dec.lens[k]
		l.bits = uint32(bits)
		l.base = uint32(base)
		base += int32(shl(1, bits))
	}
}

// copyMatch reads the length and the distance of a match of length symbol sym, and copies it.
func (d decompressor) copyMatch(sym int32, out unsafe.Pointer, oi *int32, oend int32, in unsafe.Pointer, si *int32, iend int32, window *nxzHistory) bool {
	s := d.s
	var length int32
	if sym < 264 {
		length = sym - 256
	} else {
		// nxz_table_1 is read out of its bounds for symbols of broken streams.
		e := (*uint32Vec2)(unsafe.Add(unsafe.Pointer(&nxzTable1[0]), int(sym)*int(unsafe.Sizeof(uint32Vec2{}))))
		length = d.bits(int32(e.v1), in, si, iend) + int32(e.v2)
	}
	// The distance: its range (3 bits), then 8 bits and the rest of it.
	r := &nxzTable2[d.bits(3, in, si, iend)+1]
	n := int32(r.v1) + 1
	hi := int32(shl(uint32(d.bits(8, in, si, iend)), n))
	dist := int32(r.v2)<<9 + (hi | d.bits(n, in, si, iend))

	length += 4
	if *oi+length > oend {
		return false
	}
	outBuf := unsafe.Slice((*byte)(out), oend)
	dst := outBuf[*oi : *oi+length]
	from := int32(uint16(int32(s.pos) - dist))
	// Copy up to the overlap, wrapping around the history boundary.
	first := min(dist, length)
	copied := copy(dst[:first], window[from:])
	copy(dst[copied:first], window[:first-int32(copied)])
	for i := dist; i < length; i++ {
		dst[i] = dst[i-dist]
	}
	copyToWindow(window, uint32(s.pos), unsafe.Pointer(&dst[0]), length)
	s.pos += uint32(length)
	*oi += length
	return true
}

// copyToWindow copies n bytes from src to the window at the position pos, wrapping around its end.
func copyToWindow(window *nxzHistory, pos uint32, src unsafe.Pointer, n int32) {
	data := unsafe.Slice((*byte)(src), n)
	k := copy(window[uint16(pos):], data)
	copy(window[:], data[k:])
}
