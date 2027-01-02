package fpu

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
)

func bigF64(x float64) *big.Float {
	return new(big.Float).SetPrec(256).SetFloat64(x)
}

func bigToF64Chop(b *big.Float) float64 {
	// Round to 53-bit mantissa toward zero.
	c := new(big.Float).SetPrec(53).SetMode(big.ToZero).Set(b)
	f, _ := c.Float64()
	return f
}

func bigToF32Chop(b *big.Float) float32 {
	c := new(big.Float).SetPrec(24).SetMode(big.ToZero).Set(b)
	f, _ := c.Float32()
	return f
}

func TestChopMatchesBigFloat(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	vals := []float64{
		0, -0.0, 1, -1, 0.1, -0.1, 0.2, -0.2, 0.5, -0.5, 0.55, 8.0,
		1.0 / 3.0, -1.0 / 3.0, 1.0 / 85.0, float64(float32(1.0 / 85.0)),
		1000.0, 2300.0, 8388608.0, math.Pi, -math.Pi,
	}
	for i := 0; i < 500; i++ {
		exp := rng.IntN(40) - 20
		m := rng.Float64()*2 - 1
		vals = append(vals, math.Ldexp(m, exp))
	}

	for _, x := range vals {
		got32 := F32(x)
		want32 := bigToF32Chop(bigF64(x))
		if math.Float32bits(got32) != math.Float32bits(want32) {
			t.Fatalf("F32(%g): got 0x%08x (%v), want 0x%08x (%v)", x, math.Float32bits(got32), got32, math.Float32bits(want32), want32)
		}
		if x >= 0 {
			gotSq := Sqrt(x)
			wantSq := bigToF64Chop(new(big.Float).SetPrec(256).Sqrt(bigF64(x)))
			if math.Float64bits(gotSq) != math.Float64bits(wantSq) {
				t.Fatalf("Sqrt(%g): got 0x%016x, want 0x%016x", x, math.Float64bits(gotSq), math.Float64bits(wantSq))
			}
		}
	}

	for i := 0; i < 2000; i++ {
		a := vals[rng.IntN(len(vals))]
		b := vals[rng.IntN(len(vals))]
		ba, bb := bigF64(a), bigF64(b)

		gotAdd := Add(a, b)
		wantAdd := bigToF64Chop(new(big.Float).SetPrec(256).Add(ba, bb))
		if gotAdd != wantAdd {
			t.Fatalf("Add(%g, %g): got 0x%016x, want 0x%016x", a, b, math.Float64bits(gotAdd), math.Float64bits(wantAdd))
		}

		gotSub := Sub(a, b)
		wantSub := bigToF64Chop(new(big.Float).SetPrec(256).Sub(ba, bb))
		if gotSub != wantSub {
			t.Fatalf("Sub(%g, %g): got 0x%016x, want 0x%016x", a, b, math.Float64bits(gotSub), math.Float64bits(wantSub))
		}

		gotMul := Mul(a, b)
		wantMul := bigToF64Chop(new(big.Float).SetPrec(256).Mul(ba, bb))
		if gotMul != wantMul {
			t.Fatalf("Mul(%g, %g): got 0x%016x, want 0x%016x", a, b, math.Float64bits(gotMul), math.Float64bits(wantMul))
		}

		if b != 0 {
			gotDiv := Div(a, b)
			wantDiv := bigToF64Chop(new(big.Float).SetPrec(256).Quo(ba, bb))
			if gotDiv != wantDiv {
				t.Fatalf("Div(%g, %g): got 0x%016x, want 0x%016x", a, b, math.Float64bits(gotDiv), math.Float64bits(wantDiv))
			}
		}
	}
}
