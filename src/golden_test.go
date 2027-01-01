//go:build linux && 386 && !server

package opennox

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/maps"

	"github.com/opennox/opennox/v1/internal/difftest/golden"
	"github.com/opennox/opennox/v1/legacy"
)

func TestGoldenGUIRect(t *testing.T) {
	golden.RequireData(t)
	// Move the mouse across each side of an on-screen button at 640x480.
	type record struct{ X, Y, L, T, R, B int32 }
	var cases []record
	for x := int32(215); x <= 317; x++ {
		for y := int32(26); y <= 48; y++ {
			cases = append(cases, record{x, y, 216, 27, 316, 47})
		}
	}
	golden.Compare(t, golden.Routine{VA: 0x4281f0, Size: 0x30, Args: []golden.Arg{golden.Ptr(0), golden.Ptr(8)}}, cases, func(r *record) uint32 {
		if nox_xxx_pointInRect_4281F0(image.Pt(int(r.X), int(r.Y)), image.Rect(int(r.L), int(r.T), int(r.R), int(r.B))) {
			return 1
		}
		return 0
	})
}

func TestGoldenQuestWarp(t *testing.T) {
	golden.RequireData(t)
	oldInc, oldInf := questLevelWarpInc, questLevelWarpInfinite
	t.Cleanup(func() { questLevelWarpInc, questLevelWarpInfinite = oldInc, oldInf })
	questLevelWarpInc, questLevelWarpInfinite = questLevelWrapIncDef, false
	// A fresh quest starts at zero. Complete one stage at a time up to the
	// stock gate cutoff. Custom OpenNox cheat settings are outside this run.
	var cases []golden.Words
	for stage := 0; stage <= questLevelWrapCutoffDef; stage++ {
		cases = append(cases, golden.Words{uint32(stage)})
	}
	golden.Scalar(t, 0x4d74f0, 0x30, 1, cases, func(w golden.Words) uint32 { return uint32(nox_server_questNextStageThreshold_4D74F0(int(w[0]))) })
}

func TestGoldenMapFlags(t *testing.T) {
	golden.RequireData(t)
	// Use the exact map headers exercised by TestE2EPureGoDedicatedServer.
	for _, name := range []string{"So_Beach", "Estate", "CapFlag", "FlagBall"} {
		t.Run(name, func(t *testing.T) {
			info, err := maps.ReadMapInfo(filepath.Join(os.Getenv("NOX_DATA"), "maps", name))
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("map %s, flags %#x", name, info.Flags)
			golden.Scalar(t, 0x4cff50, 0x48, 1, []golden.Words{{info.Flags}}, func(w golden.Words) uint32 { return uint32(nox_mapToGameFlags(int(w[0]))) })
		})
	}
}

func TestGoldenStaticTables(t *testing.T) {
	golden.RequireData(t)
	if os.Getenv("NOX_GOLDEN_WORKER") != "" {
		legacy.InitBlobData()
	}
	t.Run("NetCode", func(t *testing.T) {
		v := make([]golden.Words, 65536)
		for i := range v {
			v[i][0] = uint32(i)
		}
		golden.Scalar(t, 0x578b30, 8, 1, v, func(w golden.Words) uint32 { return uint32(nox_xxx_netClearHighBit_578B30(uint16(w[0]))) })
	})
	t.Run("Walls", func(t *testing.T) {
		var cases []golden.Words
		for i := uint32(0); i < 13; i++ {
			for j := uint32(0); j < 13; j++ {
				cases = append(cases, golden.Words{i, j})
			}
		}
		golden.Scalar(t, 0x42a6c0, 0x20, 2, cases, func(w golden.Words) uint32 { return uint32(nox_xxx_wall_42A6C0(uint8(w[0]), uint8(w[1]))) })
	})
	t.Run("Weapons", func(t *testing.T) {
		var cases []golden.Words
		for i := 2; i < 27; i++ {
			cases = append(cases, golden.Words{1 << i})
		}
		golden.Scalar(t, 0x4fa280, 0x25, 1, cases, func(w golden.Words) uint32 { return uint32(sub_4FA280(w[0])) })
	})
}
