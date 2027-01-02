package legacy

import "math"

func (m cmem) f32(off int) float32 {
	return math.Float32frombits(m.u32(off))
}
