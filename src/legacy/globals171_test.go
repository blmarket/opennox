package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/audio/music"
)

// Unit tests of C functions of the ticks of the frames, the pushes of the musics, and the sorts of
// the palette. The expected values are those of the original C code.

func TestTicksMusicsPalette(t *testing.T) {
	var ticks uint64
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { PlatformTicks = oldTicks })
	// The module of the musics (of the blocks of the current musics), not made for the tests.
	oldMusic := MusicModule
	initMusic()
	t.Cleanup(func() { MusicModule = oldMusic })
	// The table of the ticks of the frames (of 60 of 8 bytes) at 815220, the last ticks (of 8
	// bytes) at 815740, the index in the table (of 8 bytes) at 815756, and the stacks of the
	// musics (of 4 of 6 of 16 bytes) at 815772.
	mem := cmemmap(0x5D4594, 815220, 940).restored(t)
	frames := cvar(ctestvar_dword_5d4594_815748()).restored(t)
	depth := cvar(ctestvar_dword_5d4594_816368()).restored(t)
	level := cvar(ctestvar_dword_5d4594_816372()).restored(t)
	// The palette (of 256 of 4 bytes) at 3880 of 0x973F18, the sorted one at 809604, and the
	// indexes of the sorted colours at 808304.
	pal := cmemmap(0x973F18, 3880, 1024).restored(t)
	sorted := cmemmap(0x5D4594, 809604, 1024).restored(t)
	order := cmemmap(0x5D4594, 808304, 256).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		for i := range mem {
			mem[i] = uint8(r.Uint32())
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			ticks = []uint64{0, 1, 1000, 0xFFFFFFFF, 0x100000000, 0x100000005, r.Uint64()}[r.IntN(7)]
			last := []uint64{0, 0, 0, 1, ticks, ticks + 1, ticks - 1, uint64(uint32(ticks)) + 1, 0x100000000, 0xFFFFFFFF, r.Uint64()}[r.IntN(11)]
			mem.set32(520, uint32(last))
			mem.set32(524, uint32(last>>32))
			// (Of the indexes past the table too: of the writes over the last ticks, the count of
			// 815748 of the map, and the index.)
			mem.set32(536, []uint32{0, 1, 58, 59, 60, 64, 65, 66, 67, uint32(r.IntN(60)), uint32(r.IntN(68))}[r.IntN(11)])
			mem.set32(540, []uint32{0, 0, 0, 1, 0xFFFFFFFF, r.Uint32()}[r.IntN(6)])
			frames.set32(0, []uint32{0, 1, 59, 60, 0x7FFFFFFF, 0xFFFFFFFF, r.Uint32()}[r.IntN(7)])
			v := ctest_sub_43C650()
			ret = []any{v, frames.u32(0), mem[:548].clone()}
		case 1:
			MusicModule.SetNextMusic(music.MusicState{MusicIdx: r.Uint32(), Volume: r.Uint32() & 0xFF, Position: r.Uint32(), D: r.Uint32()})
			// (Of the depths of the multiples of 0x10000000 of the sign: of the offsets of none.)
			depth.set32(0, []uint32{0xFFFFFFFD, 0xFFFFFFFE, 0xFFFFFFFF, 0, 1, 2, 3, 4, 5, 6, 7, 8, 0x7FFFFFFF, 0x10000000, 0x80000000, 0x90000000, 0xF0000000}[r.IntN(17)])
			level.set32(0, []uint32{0, 1, 2, 3, 0x2AAAAAAB}[r.IntN(5)])
			v := ctest_sub_43DA80()
			ret = []any{v, depth.u32(0), level.u32(0), mem[500:].clone()}
		default:
			// The colours: random, of few values (of the same colours), or of the bounds.
			mode := r.IntN(4)
			cols := []uint32{r.Uint32(), r.Uint32(), r.Uint32()}
			for i := 0; i < 256; i++ {
				switch mode {
				case 0:
					pal.set32(4*i, r.Uint32())
				case 1:
					pal.set32(4*i, cols[r.IntN(3)]&0xFFFFFF|r.Uint32()<<24)
				case 2:
					for k := 0; k < 4; k++ {
						pal[4*i+k] = []uint8{0, 0x7F, 0x80, 0xFF}[r.IntN(4)]
					}
				default:
					for k := 0; k < 4; k++ {
						pal[4*i+k] = uint8(r.IntN(2))
					}
				}
			}
			for i := range sorted {
				sorted[i] = uint8(r.Uint32())
			}
			for i := range order {
				order[i] = uint8(r.Uint32())
			}
			ctest_sub_435040()
			ret = []any{sorted.clone(), order.clone(), pal.clone()}
		}
		res = append(res, ret)
	}
	require.Equal(t, "4686280e9b23cc4d52db1ece88d0c30989217e08", hashResults(res...))
}
