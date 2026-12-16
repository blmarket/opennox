package client

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

type AnimKind uint32

const (
	AnimOneShot       = AnimKind(0)
	AnimOneShotRemove = AnimKind(1)
	AnimLoop          = AnimKind(2)
	AnimLoopAndFade   = AnimKind(3)
	AnimRandom        = AnimKind(4)
	AnimSlave         = AnimKind(5)
)

func ParseAnimKind(str string) AnimKind {
	switch str {
	case "OneShot":
		return AnimOneShot
	case "OneShotRemove":
		return AnimOneShotRemove
	case "Loop":
		return AnimLoop
	case "LoopAndFade":
		return AnimLoopAndFade
	case "Random":
		return AnimRandom
	case "Slave":
		return AnimSlave
	}
	return AnimOneShot
}

var _ = [1]struct{}{}[48-unsafe.Sizeof(AnimationVector{})]

type AnimationVector struct {
	Size   uint32                    // 0, 0
	Frames [9]*noxrender.ImageHandle // 1, 4; [9][]noxrender.ImageHandle
	Cnt40  uint16                    // 10, 40
	Val42  uint16                    // 10, 42
	Kind   AnimKind                  // 11, 44
}

func (a *AnimationVector) FramesSlice(i int) []noxrender.ImageHandle {
	return unsafe.Slice(a.Frames[i], a.Cnt40)
}

var _ = [1]struct{}{}[12-unsafe.Sizeof(StaticRandomDrawData{})]

// StaticRandomDrawData is a draw data of StaticRandomDraw (and SlaveDraw, DoorDraw, etc).
// See nox_thing_static_random_draw_t.
type StaticRandomDrawData struct {
	Size   uint32                 // 0, 0
	Images *noxrender.ImageHandle // 1, 4; [Count]noxrender.ImageHandle
	Count  uint8                  // 2, 8
	_      [3]byte                // 2, 9
}

var _ = [1]struct{}{}[16-unsafe.Sizeof(AnimateDrawData{})]

// AnimateDrawData is a draw data of AnimateDraw (and GlyphDraw, FlagDraw, etc).
// See nox_thing_animate_draw_t.
type AnimateDrawData struct {
	Size     uint32                 // 0, 0
	Images   *noxrender.ImageHandle // 1, 4; [Count]noxrender.ImageHandle
	Count    uint8                  // 2, 8
	FrameDur uint8                  // 2, 9
	_        [2]byte                // 2, 10
	Kind     AnimKind               // 3, 12
}

// AnimateStateDrawData holds the three vectors selected by drawable state flags.
type AnimateStateDrawData struct {
	Size   uint32
	States [3]AnimationVector
}
