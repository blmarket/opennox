package cnxz

/*
#include "nxz.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// decompressor is the decompressor state (nxz_decompress_t), kept between the parts of a stream.
type decompressor struct {
	s *C.nxz_decompress_t
}

// newDecompressor is nxz_decompress_new.
func newDecompressor() decompressor {
	s, _ := alloc.New(C.nxz_decompress_t{})
	// sub57E9A0
	p, _ := alloc.Calloc(1, nxzWindow)
	setCptr(&s.window, p)
	s.pos = 0
	// sub57E8A0
	newCounts(&s.dec.counts)
	p, _ = alloc.Calloc(1, unsafe.Sizeof(C.nxz_table_3))
	setCptr(&s.dec.table, p)
	memcpy(p, unsafe.Pointer(&C.nxz_table_3[0]), int32(unsafe.Sizeof(C.nxz_table_3)))
	memcpy(unsafe.Pointer(&s.dec.lens[0]), unsafe.Pointer(&C.nxz_table_4[0]), int32(unsafe.Sizeof(C.nxz_table_4)))
	s.bit_cnt = 0
	s.bit_buf = 0
	return decompressor{s: s}
}

// free is nxz_decompress_free.
func (d decompressor) free() {
	if d.s == nil {
		return
	}
	// sub57EA00, sub57E910
	alloc.FreePtr(cptr(&d.s.dec.table))
	freeCounts(&d.s.dec.counts)
	alloc.FreePtr(cptr(&d.s.window))
	alloc.Free(d.s)
}

// group is the code of a symbol group: lens[i] (nxz_dec_len_t) as C reads it, for any i.
func (d decompressor) group(i int32) *C.nxz_dec_len_t {
	return (*C.nxz_dec_len_t)(unsafe.Add(unsafe.Pointer(&d.s.dec.lens[0]), int(i)*int(unsafe.Sizeof(C.nxz_dec_len_t{}))))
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
		s.bit_buf = C.uint32_t(shl(uint32(*at8(src, *si)), 24-cnt) | uint32(s.bit_buf))
		*si++
		s.bit_cnt = C.uint32_t(cnt + 8)
	}
	v := shr(uint32(s.bit_buf), 32-n)
	s.bit_buf = C.uint32_t(shl(uint32(s.bit_buf), n))
	s.bit_cnt -= C.uint32_t(n)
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
	window := cptr(&s.window)
	counts := cptr(&s.dec.counts)
	table := cptr(&s.dec.table)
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
		if n := int32(d.group(g).bits); n == 0 {
			sym = int32(int16(*at16(table, int32(d.group(g).base))))
		} else {
			i := d.bits(n, in, &si, iend) + int32(d.group(g).base)
			if i >= nxzSymbols {
				return false
			}
			sym = int32(int16(*at16(table, i)))
		}
		*at16(counts, sym)++
		switch {
		case sym < 256:
			if oi >= oend {
				return false
			}
			*at8(out, oi) = byte(sym)
			oi++
			*at8(window, int32(uint16(s.pos))) = byte(sym)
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
	countSymbols(cptr(&s.dec.counts), &ent)
	table := cptr(&s.dec.table)
	for i := int32(0); i < nxzSymbols; i++ {
		*at16(table, i) = uint16(ent[i])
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
				s.bit_buf = C.uint32_t(shl(uint32(*at8(in, *si)), 24-cnt) | uint32(s.bit_buf))
				*si++
				s.bit_cnt = C.uint32_t(cnt + 8)
			}
			one := uint32(s.bit_buf) >> 31
			s.bit_cnt--
			s.bit_buf *= 2
			if one != 0 {
				break
			}
		}
		bits += i
		l := d.group(k)
		l.bits = C.uint32_t(bits)
		l.base = C.uint32_t(base)
		base += int32(shl(1, bits))
	}
}

// copyMatch reads the length and the distance of a match of length symbol sym, and copies it.
func (d decompressor) copyMatch(sym int32, out unsafe.Pointer, oi *int32, oend int32, in unsafe.Pointer, si *int32, iend int32, window unsafe.Pointer) bool {
	s := d.s
	var length int32
	if sym < 264 {
		length = sym - 256
	} else {
		// nxz_table_1 is read out of its bounds for symbols of broken streams.
		e := (*C.uint32_vec2)(unsafe.Add(unsafe.Pointer(&C.nxz_table_1[0]), int(sym)*int(unsafe.Sizeof(C.uint32_vec2{}))))
		length = d.bits(int32(e.v1), in, si, iend) + int32(e.v2)
	}
	// The distance: its range (3 bits), then 8 bits and the rest of it.
	r := &C.nxz_table_2[d.bits(3, in, si, iend)+1]
	n := int32(r.v1) + 1
	hi := int32(shl(uint32(d.bits(8, in, si, iend)), n))
	dist := int32(r.v2)<<9 + (hi | d.bits(n, in, si, iend))

	length += 4
	if *oi+length > oend {
		return false
	}
	o := unsafe.Add(out, *oi)
	from := int32(uint16(int32(s.pos) - dist))
	if length >= dist {
		// The copy overlaps itself: the first dist bytes come from the window, the rest repeat them.
		if from+dist <= nxzWindow {
			memcpy(o, unsafe.Add(window, from), dist)
		} else {
			n := nxzWindow - from
			memcpy(o, unsafe.Add(window, from), n)
			memcpy(unsafe.Add(o, n), window, dist-n)
		}
		for i := int32(0); i < length-dist; i++ {
			*at8(o, dist+i) = *at8(o, i)
		}
	} else if from+length <= nxzWindow {
		memcpy(o, unsafe.Add(window, from), length)
	} else {
		n := nxzWindow - from
		memcpy(o, unsafe.Add(window, from), n)
		memcpy(unsafe.Add(o, n), window, length-n)
	}
	copyToWindow(window, uint32(s.pos), o, length)
	s.pos += C.uint32_t(length)
	*oi += length
	return true
}

// copyToWindow copies n bytes from src to the window at the position pos, wrapping around its end.
func copyToWindow(window unsafe.Pointer, pos uint32, src unsafe.Pointer, n int32) {
	off := int32(pos & 0xFFFF)
	if off+n <= nxzWindow {
		memcpy(unsafe.Add(window, off), src, n)
		return
	}
	k := nxzWindow - off
	memcpy(unsafe.Add(window, off), src, k)
	memcpy(window, unsafe.Add(src, k), n-k)
}
