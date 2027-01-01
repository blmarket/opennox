//go:build linux && 386

package server

import (
	"testing"

	"github.com/opennox/opennox/v1/internal/difftest/golden"
)

func TestGoldenSound(t *testing.T) {
	golden.RequireData(t)
	var materials, damage []golden.Words
	for i := 0; i <= 14; i++ {
		materials = append(materials, golden.Words{1 << i})
	}
	for i := 0; i <= 11; i++ {
		damage = append(damage, golden.Words{uint32(i)})
	}
	t.Run("Material", func(t *testing.T) {
		golden.Scalar(t, 0x532fb0, 0x21, 1, materials, func(w golden.Words) uint32 { return uint32(sub_532FB0(uint16(w[0]))) })
	})
	t.Run("Kind", func(t *testing.T) {
		// Includes the original jump table following the function.
		golden.Scalar(t, 0x532f70, 0x38, 1, damage, func(w golden.Words) uint32 { return uint32(sub_532F70(int32(w[0]))) })
	})
}
