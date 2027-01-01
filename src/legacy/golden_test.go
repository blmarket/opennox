//go:build linux && 386

package legacy

import (
	"bytes"
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/difftest/golden"
)

func TestGoldenScalar(t *testing.T) {
	golden.RequireData(t)
	var all, pairs []golden.Words
	for i := uint32(0); i < 65536; i++ {
		all = append(all, golden.Words{i})
		for _, delta := range []uint32{0, 1, 9999, 10000, 10001} {
			pairs = append(pairs, golden.Words{i, (i - delta) & 65535})
		}
	}
	var weapons, grid, events, pan, levels, actions, halls, directions []golden.Words
	for i := 0; i < 27; i++ {
		weapons = append(weapons, golden.Words{1 << i})
	}
	for x := uint32(0); x < 4; x++ {
		for y := uint32(0); y < 21; y++ {
			grid = append(grid, golden.Words{x, y})
		}
	}
	for _, event := range []uint32{8, 12, 16, 23} {
		events = append(events, golden.Words{0, event})
	}
	for i := -50; i <= 50; i++ {
		pan = append(pan, golden.Words{uint32(i)})
	}
	for i := 1; i <= 5; i++ {
		levels = append(levels, golden.Words{uint32(i)})
	}
	for i := 0; i <= 40; i++ {
		actions = append(actions, golden.Words{uint32(i)})
	}
	for i := 2; i <= 5; i++ {
		halls = append(halls, golden.Words{uint32(i)})
	}
	for i := 0; i <= 8; i++ {
		if i != 4 {
			directions = append(directions, golden.Words{uint32(i)})
		}
	}
	for _, tc := range []struct {
		va, size, n int
		cases       []golden.Words
		fn          func(int32, int32) int32
	}{
		{0x45bd30, 6, 2, events, nox_xxx_book_45BD30},
		{0x4f2570, 22, 1, levels, func(x, y int32) int32 { return sub_4F2570(x) }},
		{0x523920, 49, 1, halls, func(x, y int32) int32 { return sub_523920(x) }},
		{0x4d3ff0, 0x68, 1, directions, func(x, y int32) int32 { return sub_4D3FF0(x) }},
		{0x44e6e0, 13, 4, events, func(x, y int32) int32 { return nox_xxx_wndProc_44E6E0(x, y, 0, 0) }},
		{0x45f8d0, 28, 4, events, func(x, y int32) int32 { return nox_xxx_quickbar_45F8D0(x, y, 0, 0) }},
		{0x464bb0, 28, 2, events, nox_xxx_inventoryWndProc_464BB0},
		{0x464b40, 35, 2, grid, sub_464B40},
		{0x452fa0, 54, 1, pan, func(x, y int32) int32 { return sub_452FA0(x) }},
		{0x4f7e80, 0x63, 1, weapons, func(x, y int32) int32 { return nox_xxx_weaponGetStaminaByType_4F7E80(x) }},
		{0x50a010, 13, 1, actions, func(x, y int32) int32 { return nox_xxx_monsterActionIsCondition_50A010(x) }},
		{0x578b30, 8, 1, all, func(x, y int32) int32 { return nox_xxx_netClearHighBit_578B30(int16(x)) }},
		{0x578b70, 11, 1, all, func(x, y int32) int32 { return int32(nox_xxx_netTestHighBit_578B70(uint32(x))) }},
		{0x48d4f0, 0x67, 2, pairs, func(x, y int32) int32 { return sub_48D4F0(uint16(x), uint16(y)) }},
	} {
		t.Run(fmt.Sprintf("%X", tc.va), func(t *testing.T) {
			golden.Scalar(t, tc.va, tc.size, tc.n, tc.cases, func(w golden.Words) uint32 { return uint32(tc.fn(int32(w[0]), int32(w[1]))) })
		})
	}
}

func TestGoldenWindow(t *testing.T) {
	golden.RequireData(t)
	t.Run("Position", func(t *testing.T) {
		// The server browser passes the selected row's screen position.
		var in []golden.Words
		for _, x := range []uint32{216, 315, 316, 317, 500, 501, 600} {
			for _, y := range []uint32{27, 46, 47, 48, 270, 271, 272, 450} {
				in = append(in, golden.Words{x, y})
			}
		}
		golden.Compare(t, golden.Routine{VA: 0x4a2830, Size: 0x5e, Args: []golden.Arg{golden.Word(0), golden.Word(4), golden.Ptr(8)}, Return: golden.Offset}, in, func(w *golden.Words) uint32 {
			p := sub_4A2830(int32(w[0]), int32(w[1]), &w[2])
			return uint32(uintptr(unsafe.Pointer(p)) - uintptr(unsafe.Pointer(w)))
		})
	})
	t.Run("Scroll", func(t *testing.T) {
		type fixture struct {
			Header [14]uint32
			Rows   [8]gui.ScrollListBoxItem
		}
		var in []fixture
		for scroll := 0; scroll <= 72; scroll++ {
			var f fixture
			for i := range f.Rows {
				f.Rows[i].Field_0 = uint32((i + 1) * 18)
			}
			f.Header[11] = 7
			f.Header[13] = uint32(scroll) << 16
			in = append(in, f)
		}
		golden.Compare(t, golden.Routine{VA: 0x4a4800, Size: 0x34, Args: []golden.Arg{golden.Ptr(0)}, Links: map[int]int{24: 56}}, in, func(f *fixture) uint32 {
			list := gui.ScrollListBoxData{Items: &f.Rows[0], Field_11_0: uint16(f.Header[11]), Field_13_1: uint16(f.Header[13] >> 16)}
			return uint32(sub_4A4800(&list))
		})
	})
}

func TestGoldenScoreReport(t *testing.T) {
	golden.RequireData(t)
	// Build real report payloads through the same serializer used after a match.
	type record struct {
		N   int32
		In  [1040]byte
		Out [3128]byte
	}
	var cases []record
	cvar(memmap.PtrOff(0x5D4594, 741660), 20).restored(t)
	cvar(memmap.PtrOff(0x587000, 71488), 160).restored(t)
	// Exercise the high-bit run in a Latin-1 name (four accented letters).
	for _, score := range []uint32{0, 1, 5, 10, 20} {
		name := &reportName{'M', 'a', 'g', 'e'}
		if score == 20 {
			name = &reportName{-23, -23, -23, -23}
		}
		var zero uint32
		class := byte(1)
		report := scoreReport{Count: 1, Duration: 300, Names: &name, Class: &class, IP: &zero, CSTS: &zero, HSTS: &zero, MKLS: &zero, ANKS: &zero, GNDS: &zero, SECS: &zero, BPTS: &zero, Scores: &score}
		for i, b := range []byte("Estate") {
			report.Scenario[i] = int8(b)
		}
		for i, b := range []byte("Arena") {
			report.Name[i] = int8(b)
		}
		var n uint32
		pkt := sub_42B810(&report.Count, &n)
		if pkt == nil || n == 0 || n >= 1040 {
			t.Fatalf("score report length %d", n)
		}
		c := record{N: int32(n)}
		copy(c.In[:], unsafe.Slice((*byte)(unsafe.Pointer(pkt)), n))
		alloc.FreePinned(unsafe.Pointer(pkt))
		if score == 20 && !bytes.Contains(c.In[:n], []byte{0xe9, 0xe9, 0xe9, 0xe9}) {
			t.Fatal("serialized name is missing")
		}
		cases = append(cases, c)
	}
	golden.Compare(t, golden.Routine{VA: 0x42a970, Size: 0x12a, Args: []golden.Arg{golden.Ptr(4), golden.Ptr(1044), golden.Ptr(0)}}, cases, func(c *record) uint32 { return uint32(sub_42A970(&c.In[0], &c.Out[0], &c.N)) })
}

func TestGoldenWall(t *testing.T) {
	golden.RequireData(t)
	var cases []golden.Words
	for x := 0; x <= 46; x++ {
		for y := 0; y <= 46; y++ {
			for a := 0; a < 12; a++ {
				cases = append(cases, golden.Words{uint32(x), uint32(y), uint32(a)})
			}
		}
	}
	golden.Compare(t, golden.Routine{VA: 0x4113a0, Size: 0xe8, Args: []golden.Arg{golden.Ptr(0), golden.Word(8)}}, cases, func(w *golden.Words) uint32 { return uint32(sub_4113A0((*int32)(unsafe.Pointer(w)), int32(w[2]))) })
}

func TestGoldenDrawable(t *testing.T) {
	golden.RequireData(t)
	type record struct {
		Data [144]uint32
		Flag uint32
	}
	var cases []record
	// Inventory icons, equipped gear, plus a player with one active enchantment.
	for _, item := range [][2]uint32{{0x1000000, 2}, {0x1000000, 4}, {0x2000000, 1}, {0x2000000, 2}, {0x2000000, 8}, {0x1000, 0}, {4, 0}} {
		for i := uint32(0); i < 32; i++ {
			var c record
			c.Data[28], c.Data[29], c.Data[32] = item[0], item[1], 100+i
			c.Flag = i
			if item[0] == 4 {
				c.Data[31] = 1 << i
			}
			cases = append(cases, c)
		}
	}
	t.Run("Code", func(t *testing.T) {
		golden.Compare(t, golden.Routine{VA: 0x578b00, Size: 40, Args: []golden.Arg{golden.Ptr(0)}}, cases, func(c *record) uint32 { return nox_xxx_netGetUnitCodeCli_578B00((*client.Drawable)(unsafe.Pointer(c))) })
	})
	t.Run("Inventory", func(t *testing.T) {
		golden.Compare(t, golden.Routine{VA: 0x4622e0, Size: 0xc7, Args: []golden.Arg{golden.Ptr(0)}}, cases, func(c *record) uint32 { return uint32(sub_4622E0((*client.Drawable)(unsafe.Pointer(c)))) })
	})
	t.Run("Buff", func(t *testing.T) {
		golden.Compare(t, golden.Routine{VA: 0x4356c0, Size: 32, Args: []golden.Arg{golden.Ptr(0), golden.Word(576)}}, cases, func(c *record) uint32 {
			return uint32(bool2Cint(nox_client_drawable_testBuff_4356C0((*nox_drawable)(unsafe.Pointer(c)), int8(c.Flag))))
		})
	})
}
