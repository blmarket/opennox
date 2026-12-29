package server

import (
	"image"
	"math"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/geom"
)

func RoundDir(v int) Dir16 { // nox_xxx_math_roundDir, nox_xxx_math_roundDirI16
	return Dir16(uint8(v))
}

// RoundCoord rounds float coordinate in range [0, N) to be used as a map key.
func RoundCoord(v float32) int {
	return geom.RoundCoord(v)
}

func fabs(v float32) float32 {
	vi := math.Float32bits(v)
	vi &= 0x7FFFFFFF
	return math.Float32frombits(vi)
}

// RoundPos is similar to RoundCoord, but accepts a point.
func RoundPos(p types.Pointf) image.Point {
	return geom.RoundPos(p)
}

// DirFromVec converts arbitrary vector into angle value which is integer ranged 0-255.
func DirFromVec(p types.Pointf) Dir16 {
	return Dir16(geom.DirFromVec(p))
}

func SinCosDir(d byte) (cos, sin float32) { // 194136, 194140
	return geom.SinCosDir(d)
}

func DoorSize(dir byte) image.Point {
	return geom.DoorSize(dir)
}

func PointOnTheLine(p1, p2 types.Pointf, a2 types.Pointf) (out types.Pointf, ok bool) { // nox_xxx_mathPointOnTheLine_57C8A0
	return geom.PointOnTheLine(p1, p2, a2)
}
