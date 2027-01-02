package legacy

import (
	"encoding/binary"
	"unsafe"
)

type tilePixels []byte

// Split a scanline at the end of the circular tile buffer.
func (buf tilePixels) spans(start, n int) ([]byte, []byte) {
	start %= len(buf)
	if start < 0 {
		start += len(buf)
	}
	first := min(len(buf)-start, n)
	return buf[start : start+first], buf[:n-first]
}

type spriteRuns []byte

// The image contains a 16-byte geometry header, a mode byte, then
// (operation, count) pairs. Only literal runs carry pixel data.
func (r *spriteRuns) next(mask bool) (byte, int, []byte, bool) {
	b := *r
	if len(b) < 2 || b[1] == 0 {
		return 0, 0, nil, false
	}
	op, count := b[0], int(b[1])
	if mask {
		op &= 15
	}
	b = b[2:]
	var pixels []byte
	if op == 2 {
		if len(b) < 2*count {
			return 0, 0, nil, false
		}
		pixels, b = b[:2*count], b[2*count:]
	}
	*r = b
	return op, count, pixels, true
}

func (buf tilePixels) drawRuns(runs spriteRuns, start, pitch, width, height int) {
	if len(buf) == 0 {
		return
	}
	for y := 0; y < height; y++ {
		offset := start
		for x := 0; x < width; {
			op, count, data, ok := runs.next(true)
			if !ok || count > width-x {
				return
			}
			if op == 2 {
				if len(data) > len(buf) {
					return
				}
				first, second := buf.spans(offset, len(data))
				copy(first, data)
				copy(second, data[len(first):])
			}
			if op == 1 || op == 2 {
				offset += 2 * count
			}
			x += count
		}
		start += pitch
	}
}

func spriteGeometry(b []byte) (w, h, x, y int32) {
	return int32(binary.LittleEndian.Uint32(b)), int32(binary.LittleEndian.Uint32(b[4:])), int32(binary.LittleEndian.Uint32(b[8:])), int32(binary.LittleEndian.Uint32(b[12:]))
}

func pixelWords(b []byte) []uint16 {
	return unsafe.Slice((*uint16)(unsafe.Pointer(unsafe.SliceData(b))), len(b)/2)
}

// drawEdgeRow consumes one complete row, including the portions clipped off
// either side. A nil destination consumes a skipped row without drawing.
func (runs *spriteRuns) drawEdgeRow(dst []uint16, width, left int, shade func([]uint16, []uint16, int)) (int, bool) {
	copied := 0
	for x := 0; x < width; {
		op, n, src, ok := runs.next(false)
		if !ok || n > width-x {
			return 0, false
		}
		lo, hi := max(x, left), min(x+n, left+len(dst))
		if lo < hi {
			if op == 2 {
				shade(dst[lo-left:hi-left], pixelWords(src)[lo-x:hi-x], lo)
			}
			// The old low-resolution path counts a partially skipped leading
			// run only when it contains literal pixels.
			if x >= left || op == 2 {
				copied += hi - lo
			}
		}
		x += n
	}
	return copied, true
}

// Flat floor tiles have 46 rows of 1, 3, ..., 45, 45, ..., 3, 1 pixels.
func tileRowSpan(row int) (start, size int) {
	k := min(row, 45-row)
	return 46 - 2*k, 2 * (2*k + 1)
}

func (buf tilePixels) clearMissingTiles(flags byte, start, pitch int) {
	if len(buf) == 0 {
		return
	}
	for row := 0; row < 46; row++ {
		off, n := tileRowSpan(row)
		if flags&1 == 0 {
			a, b := buf.spans(start+23*2+off, n)
			clear(a)
			clear(b)
		}
		if flags&2 == 0 {
			a, b := buf.spans(start+23*pitch+off, n)
			clear(a)
			clear(b)
		}
		start += pitch
	}
}

func fillTileBytes(b []byte, color uint32) {
	for len(b) >= 4 {
		binary.LittleEndian.PutUint32(b, color)
		b = b[4:]
	}
	if len(b) >= 2 {
		binary.LittleEndian.PutUint16(b, uint16(color))
	}
}

func flatTile(dst, src []byte, pitch int, color uint32) {
	for r := 0; r < 46; r++ {
		off, n := tileRowSpan(r)
		row := dst[r*pitch+off : r*pitch+off+n]
		if src != nil {
			copy(row, src[:n])
			src = src[n:]
		} else {
			if off&2 != 0 {
				binary.LittleEndian.PutUint16(row, uint16(color))
				row = row[2:]
			}
			fillTileBytes(row, color)
		}
	}
}

type tileEdgeDef struct {
	Name                                             [32]byte
	Images                                           *uint32
	Field36, Field40                                 uint32
	Variants, First                                  uint16
	_                                                [4]byte
	Width, Height, Frames, Field55, Field56, Field57 byte
	_                                                [2]byte
}

type tileEdgeRef struct {
	Tile, Image, Edge, Variant uint32
}

type floorHalf struct {
	Tile  uint16
	_     uint16
	Image uint32
	_     [8]byte
	Edges *floorEdge
}
type floorCell struct {
	Flags         byte
	_             [3]byte
	First, Second floorHalf
}

func (buf tilePixels) texturedRows(mask, base []byte, row, pitch int, shift byte, starts, offsets, sizes *[46]uint32) byte {
	if len(mask) < 2 || len(buf) == 0 {
		return 0
	}
	y, end := int(mask[0]), int(mask[1])
	mask = mask[2:]
	if y > end {
		return byte(y)
	}
	if end >= len(starts) {
		return 0
	}
	off := int(starts[y] << shift)
	if off > len(base) {
		return 0
	}
	base = base[off:]
	for ; y <= end; y++ {
		pos := row + y*pitch + int(offsets[y]<<shift)
		for remaining := int(sizes[y]); remaining > 0; {
			if len(mask) < 2 || mask[1] == 0 || int(mask[1]) > remaining {
				return 0
			}
			op, n := mask[0], int(mask[1])
			mask = mask[2:]
			size := n << shift
			if size > len(buf) || size > len(base) {
				return 0
			}
			var src []byte
			switch op {
			case 1:
			case 2:
				if len(mask) < size {
					return 0
				}
				src, mask = mask[:size], mask[size:]
			case 3:
				src = base[:size]
			default:
				return op
			}
			if src != nil {
				first, second := buf.spans(pos, size)
				copy(first, src)
				copy(second, src[len(first):])
			}
			pos += size
			base = base[size:]
			remaining -= n
		}
	}
	return byte(y)
}

type floorEdge struct {
	tileEdgeRef
	Next *floorEdge
}

func (h *floorHalf) writeToMap(write func(unsafe.Pointer, int)) {
	// Only the four data words are serialized. The links stay local.
	write(unsafe.Pointer(h), 16)
	var count byte
	for e := h.Edges; e != nil; e = e.Next {
		count++
	}
	write(unsafe.Pointer(&count), 1)
	for e := h.Edges; e != nil; e = e.Next {
		write(unsafe.Pointer(&e.tileEdgeRef), 16)
	}
}
