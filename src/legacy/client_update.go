package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

type queuedPacket struct {
	Links   [2]unsafe.Pointer
	Seq     uint32
	_       uint32
	Ticks   uint64
	Size    uint16
	_       [6]byte
	Payload [1]byte // variable-length tail
}
type sequenceMessage struct {
	Op      byte
	Seq     wireUint16
	Size    byte
	Payload [1]byte
}

// These native entry points receive one variable-length record without a
// length argument. Extend the view only as each optional field is selected.
type clientUpdate struct {
	data *byte
	used int
}

func (r *clientUpdate) take(n int) []byte {
	start := r.used
	r.used += n
	return unsafe.Slice(r.data, r.used)[start:]
}
func (r *clientUpdate) next() byte { return r.take(1)[0] }
func (r *clientUpdate) point(signed bool) image.Point {
	b := r.take(4)
	x, y := binary.LittleEndian.Uint16(b), binary.LittleEndian.Uint16(b[2:])
	if signed {
		return image.Pt(int(int16(x)), int(int16(y)))
	}
	return image.Pt(int(x), int(y))
}
func (r *clientUpdate) delta() image.Point {
	b := r.take(2)
	return image.Pt(int(int8(b[0])), int(int8(b[1])))
}
func updateDirection(b byte) byte {
	dir := (b >> 4) & 7
	if dir > 3 {
		dir++
	}
	return dir
}
func updateAnimation(d *client.Drawable, anim byte, frame uint32) {
	if d.AnimInd != uint32(anim) {
		d.AnimInd = uint32(anim)
		d.AnimStart = frame
	}
}
