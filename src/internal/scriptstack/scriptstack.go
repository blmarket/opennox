package scriptstack

import (
	"image"
	"math"

	"github.com/opennox/libs/types"
)

type Stack struct {
	vals []uint32
}

func (s *Stack) Reset() {
	s.vals = s.vals[:0]
}

func (s *Stack) Len() int {
	return len(s.vals)
}

func (s *Stack) At(i int) uint32 {
	if i < 0 || i >= len(s.vals) {
		return 0
	}
	return s.vals[i]
}

func (s *Stack) Push(v uint32) {
	s.vals = append(s.vals, v)
}

func (s *Stack) PushI32(v int32) {
	s.vals = append(s.vals, uint32(v))
}

func (s *Stack) PushF32(v float32) {
	s.vals = append(s.vals, math.Float32bits(v))
}

func (s *Stack) PushBool(v bool) {
	if v {
		s.vals = append(s.vals, 1)
	} else {
		s.vals = append(s.vals, 0)
	}
}

func (s *Stack) Pop() uint32 {
	n := len(s.vals)
	if n == 0 {
		return 0
	}
	v := s.vals[n-1]
	s.vals = s.vals[:n-1]
	return v
}

func (s *Stack) PopI32() int32 {
	return int32(s.Pop())
}

func (s *Stack) PopF32() float32 {
	return math.Float32frombits(s.Pop())
}

func (s *Stack) PopBool() bool {
	return s.Pop() != 0
}

func (s *Stack) PopPoint() image.Point {
	y := s.PopI32()
	x := s.PopI32()
	return image.Point{X: int(x), Y: int(y)}
}

func (s *Stack) PopPointf() types.Pointf {
	y := s.PopF32()
	x := s.PopF32()
	return types.Pointf{X: x, Y: y}
}

// Adjust normalizes the stack height to prev+size (when size == 0, truncating to prev;
// when size != 0, preserving the top value if any or pushing 0 on top of prev).
func (s *Stack) Adjust(prev, size int) {
	if n := len(s.vals); n != prev+size {
		if size != 0 {
			if n != 0 {
				v := s.Pop()
				s.vals = s.vals[:prev]
				s.Push(v)
			} else {
				s.vals = s.vals[:prev]
				s.Push(0)
			}
		} else {
			s.vals = s.vals[:prev]
		}
	}
}

type Strings struct {
	vals []string
}

func (s *Strings) Reset() {
	for i := range s.vals {
		s.vals[i] = ""
	}
	s.vals = s.vals[:0]
}

func (s *Strings) Set(vals []string) {
	s.vals = vals
}

// Add appends str to the string table even when an identical string is already present.
func (s *Strings) Add(str string) uint32 {
	i := len(s.vals)
	s.vals = append(s.vals, str)
	return uint32(i)
}

func (s *Strings) Lookup(i uint32) (string, bool) {
	if i >= uint32(len(s.vals)) {
		return "", false
	}
	return s.vals[i], true
}

func (s *Strings) Get(i uint32) string {
	v, _ := s.Lookup(i)
	return v
}

func (s *Strings) Len() int {
	return len(s.vals)
}
