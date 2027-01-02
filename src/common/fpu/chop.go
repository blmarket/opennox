// Package fpu provides portable IEEE-754 round-toward-zero (chop) floating-point
// operations matching Nox 1.2b's x87 FPU control word 0x0e7f (53-bit precision,
// _RC_CHOP, exceptions masked), set in WinMain (0x4014bf) and mainloop_43E290
// (0x43e2cb) on top of CRT _setdefaultprecision (0x4031fc).
package fpu

import "math"

// F32 converts a 53-bit float64 to float32 using round-toward-zero (x87 fstps
// under control word 0x0e7f).
func F32(x float64) float32 {
	f := float32(x)
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return f
	}
	if math.Abs(float64(f)) > math.Abs(x) {
		return math.Float32frombits(math.Float32bits(f) - 1)
	}
	return f
}

// Add computes a + b in 53-bit precision rounded toward zero (x87 fadd under 0x0e7f).
func Add(a, b float64) float64 {
	s := a + b
	if math.IsNaN(s) || math.IsInf(s, 0) {
		if math.IsInf(s, 0) && !math.IsInf(a, 0) && !math.IsInf(b, 0) {
			return math.Copysign(math.MaxFloat64, s)
		}
		return s
	}
	v := s - a
	e := (a - (s - v)) + (b - v)
	if (s > 0 && e < 0) || (s < 0 && e > 0) {
		return math.Float64frombits(math.Float64bits(s) - 1)
	}
	return s
}

// Sub computes a - b in 53-bit precision rounded toward zero (x87 fsub under 0x0e7f).
func Sub(a, b float64) float64 {
	return Add(a, -b)
}

// Mul computes a * b in 53-bit precision rounded toward zero (x87 fmul under 0x0e7f).
func Mul(a, b float64) float64 {
	p := a * b
	if math.IsNaN(p) || math.IsInf(p, 0) || p == 0 {
		if math.IsInf(p, 0) && !math.IsInf(a, 0) && !math.IsInf(b, 0) {
			return math.Copysign(math.MaxFloat64, p)
		}
		return p
	}
	e := math.FMA(a, b, -p)
	if (p > 0 && e < 0) || (p < 0 && e > 0) {
		return math.Float64frombits(math.Float64bits(p) - 1)
	}
	return p
}

// Div computes a / b in 53-bit precision rounded toward zero (x87 fdiv under 0x0e7f).
func Div(a, b float64) float64 {
	q := a / b
	if math.IsNaN(q) || math.IsInf(q, 0) || q == 0 {
		if math.IsInf(q, 0) && !math.IsInf(a, 0) && b != 0 {
			return math.Copysign(math.MaxFloat64, q)
		}
		return q
	}
	r := math.FMA(-q, b, a)
	if r != 0 && ((q > 0 && ((r < 0) != (b < 0))) || (q < 0 && ((r > 0) != (b < 0)))) {
		return math.Float64frombits(math.Float64bits(q) - 1)
	}
	return q
}

// Sqrt computes sqrt(a) in 53-bit precision rounded toward zero (x87 fsqrt under 0x0e7f).
func Sqrt(a float64) float64 {
	s := math.Sqrt(a)
	if math.IsNaN(s) || math.IsInf(s, 0) || s <= 0 {
		return s
	}
	if math.FMA(-s, s, a) < 0 {
		return math.Float64frombits(math.Float64bits(s) - 1)
	}
	return s
}
