package cnxz

/*
#include "nxz.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	nxzMaxMatch = 521 // longest match, of length symbols 4..521
	nxzStep     = 64  // bytes looked at for a match before literals are written
)

// compressor is the compressor state (nxz_compress_t), kept between the parts of a stream.
type compressor struct {
	s *C.nxz_compress_t
}

// newCompressor is nxz_compress_new.
func newCompressor() compressor {
	s, _ := alloc.New(C.nxz_compress_t{})
	s.window, _ = alloc.Calloc(1, nxzWindow)
	*posPtr(s) = 0
	// sub_57DF00
	newCounts(&s.enc.counts)
	s.enc.countdown = 4096
	p, _ := alloc.Calloc(1, unsafe.Sizeof(C.nxz_table_6))
	setCptr(&s.enc.table, p)
	memcpy(p, unsafe.Pointer(&C.nxz_table_6[0]), int32(unsafe.Sizeof(C.nxz_table_6)))
	s.hash, _ = alloc.Calloc(1, nxzWindow)
	for i := int32(0); i < nxzWindow/2; i++ {
		*at16(s.hash, i) = 0xFFFF
	}
	return compressor{s: s}
}

// posPtr is the position in the window (pos), which the C code keeps in a pointer field. It counts
// all bytes of the stream; the window position is its low 16 bits.
func posPtr(s *C.nxz_compress_t) *uint32 {
	return (*uint32)(unsafe.Pointer(&s.pos))
}

// free is nxz_compress_free.
func (c compressor) free() {
	if c.s == nil {
		return
	}
	// sub57D150, sub57DF70
	alloc.FreePtr(c.s.hash)
	alloc.FreePtr(cptr(&c.s.enc.table))
	freeCounts(&c.s.enc.counts)
	alloc.FreePtr(c.s.window)
	alloc.Free(c.s)
}

// rebuildEncTable builds the codes of the symbols from their counts, and halves the counts
// (sub_57DFC0). The symbols, sorted by count, are split in 16 groups of 1<<groups[i] symbols
// (the last ones may be cut short); a symbol's code is 4 bits of its group, and its index in it.
// The groups are chosen so that they have about the same counts.
func rebuildEncTable(t *C.nxz_enc_table_t, groups *[16]int32) {
	var ent [nxzSymbols]uint32
	total := countSymbols(cptr(&t.counts), &ent)
	count := func(i int32) int32 {
		return int32(int16(ent[i] >> 16))
	}
	t.countdown = 4096

	// The first 14 groups: each one takes symbols while their count is below the average count of
	// the groups left, then the size closest to it.
	var bits, next, done int32
	for left := int32(16); ; {
		var n, prev, sum int32
		target := (total - done) / left
		for {
			last := false
			end := int32(1) << bits
			if next+end+n > nxzSymbols {
				last = true
				end = nxzSymbols - next
			}
			for ; n < end; n++ {
				sum += count(next + n)
			}
			if last || bits >= 8 || sum > target {
				break
			}
			prev = sum
			bits++
		}
		if bits != 0 && abs(prev-target) <= abs(sum-target) {
			sum = prev
			bits--
		}
		// Insert in the sorted lengths.
		i := 16 - left
		for ; i > 0 && bits < groups[i-1]; i-- {
			groups[i] = groups[i-1]
		}
		groups[i] = bits
		done += sum
		next += 1 << bits
		left--
		if left <= 2 {
			break
		}
		bits = 0
	}

	// The last two groups: the split of the rest of the symbols that takes the fewest bits.
	var rest int32
	for i := next; i < nxzSymbols; i++ {
		rest += count(i)
	}
	var first, second, sum, n int32
	best := int32(0x7FFFFFFF)
	if next+1 <= nxzSymbols {
		for bits := int32(0); ; {
			for ; n < 1<<bits; n++ {
				sum += count(next + n)
			}
			other := int32(0)
			for 1<<other < nxzSymbols-n-next && nxzSymbols-n-next > 1 {
				other++
			}
			if bits <= 8 && other <= 8 {
				cost := sum*bits + other*(rest-sum)
				if cost >= best {
					break
				}
				best = cost
				first = bits
				second = other
			}
			bits++
			if next+1<<bits+n > nxzSymbols {
				break
			}
		}
	}
	insert := func(n int, bits int32) {
		i := n
		for ; i > 0 && bits < groups[i-1]; i-- {
			groups[i] = groups[i-1]
		}
		groups[i] = bits
	}
	insert(14, first)
	insert(15, second)

	// The codes.
	table := cptr(&t.table)
	sym := int32(0)
	for g := int32(0); g < 16; g++ {
		bits := groups[g]
		size := int32(1) << bits
		for i := int32(0); i < min(size, nxzSymbols-sym); i++ {
			s := int32(int16(ent[sym+i]))
			*at16(table, 2*s) = uint16(bits + 4)
			*at16(table, 2*s+1) = uint16(i | g<<bits)
		}
		sym += size
	}
}

func abs(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

// encoder writes the codes of the symbols of one call of compress (v135 of nxz_compress).
type encoder struct {
	t      *C.nxz_enc_table_t
	out    unsafe.Pointer
	n      int32  // bytes written to out
	buf    uint32 // bits not written yet, from the highest
	bitCnt int32
}

// put writes the n low bits of v (sub_57F160).
func (e *encoder) put(n int32, v uint32) {
	e.buf |= shl(v, 32-e.bitCnt-n)
	e.bitCnt += n
	if e.bitCnt >= 16 {
		*at8(e.out, e.n) = byte(e.buf >> 24)
		*at8(e.out, e.n+1) = byte(e.buf >> 16)
		e.n += 2
		e.bitCnt -= 16
		e.buf <<= 16
	}
}

// count counts the symbol sym, after rebuilding the table if it is due.
func (e *encoder) count(sym int32) {
	e.t.countdown--
	if int32(e.t.countdown) <= 0 {
		e.rebuild()
	}
	*at16(cptr(&e.t.counts), sym)++
}

// code is the length and the bits of the code of the symbol sym.
func (e *encoder) code(sym int32) (int32, uint32) {
	table := cptr(&e.t.table)
	return int32(int16(*at16(table, 2*sym))), uint32(*at16(table, 2*sym+1))
}

// symbol writes the symbol sym (sub_57E3F0 for one byte).
func (e *encoder) symbol(sym int32) {
	e.count(sym)
	e.put(e.code(sym))
}

// rebuild writes the table rebuild symbol, rebuilds the table and writes the code lengths of its
// groups (sub_57E2C0).
func (e *encoder) rebuild() {
	e.t.countdown = 1
	*at16(cptr(&e.t.counts), 272)++
	e.put(e.code(272))
	var groups [16]int32
	rebuildEncTable(e.t, &groups)
	prev := int32(0)
	for _, bits := range groups {
		// The increase of the length, in unary: zeros ended by a one.
		e.put(bits-prev+1, 1)
		prev = bits
	}
}

// literals writes the bytes of p (sub_57E3F0).
func (e *encoder) literals(p unsafe.Pointer, n int32) {
	for i := int32(0); i < n; i++ {
		e.symbol(int32(*at8(p, i)))
	}
}

// match writes the n literals of p, then a match of the length 4+length at the distance dist
// (sub_57E4C0).
func (e *encoder) match(p unsafe.Pointer, n int32, length, dist uint32) {
	e.literals(p, n)
	switch {
	case length < 8:
		e.symbol(int32(length) + 256)
	case length < 38:
		r := &C.nxz_table_7[(length-8)>>1]
		sym := int32(r.v1)
		extra := int32(r.v2)
		e.count(sym)
		n, v := e.code(sym)
		e.put(extra+n, (length-8)&1|uint32(r.v3)|v<<extra)
	default:
		r := &C.nxz_table_7[(length-38)>>5]
		sym := int32(r.v1) + 4
		e.count(sym)
		e.put(e.code(sym))
		e.put(int32(r.v2)+4, (uint32(uint8(length))-38)&0x1F|16*uint32(uint16(r.v3)))
	}
	r := &C.nxz_table_5[dist>>9]
	n, v := int32(r.v1)+9, dist&0x1FF|uint32(r.v2)<<9
	if n <= 16 {
		e.put(n, v)
	} else {
		e.put(int32(r.v1)-7, v>>16)
		e.put(16, v&0xFFFF)
	}
}

// end writes the end of block symbol and the last bits, and returns the size written (sub_57E7D0).
func (e *encoder) end() int32 {
	e.count(273)
	e.put(e.code(273))
	for e.bitCnt > 0 {
		*at8(e.out, e.n) = byte(e.buf >> 24)
		e.n++
		e.bitCnt -= 8
		e.buf <<= 8
	}
	return e.n
}

// hash5 is the hash of the 5 bytes at p.
func hash5(p unsafe.Pointer) uint32 {
	var h uint32
	for i := int32(0); i < 5; i++ {
		h = rol(uint32(*at8(p, i))^h, 5)
	}
	return h
}

// roll is the hash of the 5 bytes after the ones of h, where out is the first of those and in the
// next one.
func roll(h uint32, out, in byte) uint32 {
	return rol(h^uint32(in)^rol(uint32(out), 25), 5)
}

// slot is the index in the hash table of the hash h.
func slot(h uint32) int32 {
	return int32((214013*h + 2531011) >> 17)
}

// compress is nxz_compress: it compresses src into dst, and returns the size it wrote. dst must have
// room for compBufferSize(len(src)) bytes. It reads up to 4 bytes after src for the hashes of its
// last bytes, as the original does; they are only used for the next part of the stream.
func (c compressor) compress(dst, src []byte) int {
	s := c.s
	e := &encoder{t: &s.enc, out: unsafe.Pointer(unsafe.SliceData(dst))}
	in := unsafe.Pointer(unsafe.SliceData(src))
	window := s.window
	hashes := s.hash
	pos := posPtr(s)
	end := int32(len(src))
	// in[at:] is the data left.
	at := int32(0)
	var h uint32
	if end >= 5 {
		h = hash5(in)
	}
	// rehash adds n positions from at+i to the hash table, where h is the hash at at+i-1.
	rehash := func(i, n int32, p uint32) {
		h = roll(h, *at8(in, at+i-1), *at8(in, at+i+4))
		for k := int32(0); k < n; k++ {
			*at16(hashes, slot(h)) = uint16(p + uint32(k))
			h = roll(h, *at8(in, at+i+k), *at8(in, at+i+k+5))
		}
	}
	// emit writes the literals and the match at at+i of n bytes at the distance dist, then goes
	// past them. The hashes of the match bytes are added from at+i+first, where hi is the hash at
	// at+i.
	emit := func(i, n int32, dist uint32, hi uint32, first int32) {
		e.match(unsafe.Add(in, at), i, uint32(n-4), dist)
		h = hi
		if first == 2 {
			h = roll(h, *at8(in, at+i), *at8(in, at+i+5))
		}
		rehash(i+first, min(n-first, end-at-i-first), *pos+uint32(first))
		copyToWindow(window, *pos, unsafe.Add(in, at+i), n)
		*pos += uint32(n)
		at += i + n
	}
	for end-at >= 5 {
		left := end - at
		steps := min(left-5, nxzStep)
		// The match pending (longest yet at pendI), lazily: it is written only if the next
		// position has no longer match.
		var pendLen, pendI int32
		var pendFrom uint16
		var pendPos, pendHash uint32
		i := int32(0)
		matched := false
		for {
			length := int32(0)
			backward := false
			sl := slot(h)
			from := *at16(hashes, sl)
			cur := uint16(*pos)
			*at16(hashes, sl) = cur
			if from != 0xFFFF && from != cur {
				length, backward, from, cur = c.findMatch(in, at, &i, left, from, cur, &h)
			}
			if pendLen >= 4 {
				if length <= pendLen {
					// The pending match is the longest.
					*pos = pendPos
					emit(pendI, pendLen, uint32(uint16(uint16(pendPos)-pendFrom)), pendHash, 2)
				} else {
					emit(i, length, uint32(cur-from), h, 1)
				}
				matched = true
				break
			}
			if length >= 4 {
				if backward {
					emit(i, length, uint32(cur-from), h, 1)
					matched = true
					break
				}
				pendLen, pendI, pendFrom, pendPos, pendHash = length, i, from, *pos, h
			}
			if i+1 > steps {
				break
			}
			b := *at8(in, at+i)
			h = roll(h, b, *at8(in, at+i+5))
			i++
			*at8(window, int32(uint16(*pos))) = b
			*pos++
		}
		if matched {
			continue
		}
		if pendLen >= 4 {
			emit(i, pendLen, uint32(uint16(uint16(*pos)-pendFrom)), h, 1)
			continue
		}
		if i+5 >= left && left <= nxzStep {
			// The end of the part: all the rest are literals.
			copyToWindow(window, *pos, unsafe.Add(in, at+i), left-i)
			*pos += uint32(left - i)
			i = left
		}
		e.literals(unsafe.Add(in, at), i)
		at += i
	}
	if left := end - at; left != 0 {
		copyToWindow(window, *pos, unsafe.Add(in, at), left)
		*pos += uint32(left)
		e.literals(unsafe.Add(in, at), left)
	}
	return int(e.end())
}

// findMatch finds the length of the match at in[at+*i:] of the data at from in the window, and
// extends it backward. It returns its length, whether it was extended, and its source and position
// in the window; a match extended backward starts before *i, which it updates, with the position
// and the hash h.
func (c compressor) findMatch(in unsafe.Pointer, at int32, i *int32, left int32, from, cur uint16, h *uint32) (int32, bool, uint16, uint16) {
	s := c.s
	window := s.window
	pos := posPtr(s)
	p := unsafe.Add(in, at+*i)
	limit := min(int32(cur-from), left-*i, nxzMaxMatch)
	// Forward, in the window from its source to its end, then from its start.
	length := int32(0)
	for length < limit && *at8(window, int32(uint16(int32(from)+length))) == *at8(p, length) {
		length++
	}
	if uint16(int32(from)+length) == cur {
		// The match reaches the current position: it goes on in the data.
		more := min(left-length-*i, nxzMaxMatch-length)
		k := int32(0)
		for k < more && *at8(p, k) == *at8(p, k+length) {
			k++
		}
		length += k
	}
	if length < 3 {
		return length, false, from, cur
	}
	// Backward, from the bytes before the match, as far as the window has them.
	dist := int32(uint16(*pos - uint32(from)))
	back := min(nxzMaxMatch-length, *i, dist-length, nxzWindow-dist)
	k := int32(0)
	for k < back && *at8(window, int32(uint16(int32(from)-1-k))) == *at8(p, -1-k) {
		k++
	}
	if k <= 0 {
		return length, false, from, cur
	}
	*i -= k
	*pos -= uint32(k)
	from -= uint16(k)
	cur = uint16(*pos)
	*h = hash5(unsafe.Add(in, at+*i))
	return length + k, true, from, cur
}

// encTable rebuilds the encoder tables from the symbol counts, as the compressor does every 4096
// symbols. It returns the code lengths of the 16 symbol groups and the code (length and bits) of
// each symbol, and halves the counts. Counts must be below 0x8000, as they are in a stream.
func encTable(counts *[274]uint16) (groups [16]int32, codes [274][2]uint16) {
	var t C.nxz_enc_table_t
	newCounts(&t.counts)
	p, _ := alloc.Calloc(1, unsafe.Sizeof(C.nxz_table_6))
	setCptr(&t.table, p)
	memcpy(p, unsafe.Pointer(&C.nxz_table_6[0]), int32(unsafe.Sizeof(C.nxz_table_6)))
	defer func() {
		alloc.FreePtr(cptr(&t.table))
		freeCounts(&t.counts)
	}()
	cnt := unsafe.Slice((*uint16)(cptr(&t.counts)), len(counts))
	copy(cnt, counts[:])
	rebuildEncTable(&t, &groups)
	copy(counts[:], cnt)
	copy(codes[:], unsafe.Slice((*[2]uint16)(cptr(&t.table)), len(codes)))
	return groups, codes
}
