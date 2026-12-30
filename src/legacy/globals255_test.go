package legacy

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapio"
)

// Unit tests of C functions of the reads and the writes (of the crypt file) of the handlers of the
// scripts (of their names), of the tables of the spells and of the abilities (of their names), of
// the arguments of the actions (of their names and of their kinds), and of the tiles (of their
// subtiles). The expected values are those of the original C code.

// testBytes255 is n random bytes.
func testBytes255(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

// testWord255 is a word of n bytes of the chars cs.
func testWord255(r *rand.Rand, n int, cs string) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = cs[r.IntN(len(cs))]
	}
	return string(b)
}

// testScript255 is the binary section of a script (of no strings) of functions of the names (of
// no code, nor variables).
func testScript255(names []string) []byte {
	le := binary.LittleEndian
	b := []byte("SCRIPT03STRG")
	b = le.AppendUint32(b, 0)
	b = append(b, "CODE"...)
	b = le.AppendUint32(b, uint32(len(names)))
	for _, n := range names {
		b = append(b, "FUNC"...)
		b = le.AppendUint32(b, uint32(len(n)))
		b = append(b, n...)
		b = le.AppendUint32(b, 0)
		b = le.AppendUint32(b, 0)
		b = append(b, "SYMB"...)
		b = le.AppendUint32(b, 0)
		b = le.AppendUint32(b, 0)
		b = append(b, "DATA"...)
		b = le.AppendUint32(b, 0)
	}
	return append(b, "DONE"...)
}

func TestXferScriptsSpellsActionsTiles(t *testing.T) {
	s := newTestServer(t)
	dir := t.TempDir()
	cpath := filepath.Join(dir, "xfer")
	// The crypt file of the tests (of none before them), restored after them.
	oldCrypt := cryptfile.Global()
	cryptfile.SetGlobal(nil)
	t.Cleanup(func() {
		cryptfile.Close()
		cryptfile.SetGlobal(oldCrypt)
	})
	setGameFlags(t, 0)
	setFlags := func(f uint32) {
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(noxflags.GameFlag(f))
	}
	// open opens the crypt file of the data (of the reads), or a new one (of the writes, of a file
	// closed of fail: of writes that fail).
	open := func(read, fail bool, data []byte) {
		if read {
			require.NoError(t, os.WriteFile(cpath, data, 0o644))
			require.NoError(t, cryptfile.OpenGlobal(cpath, cryptfile.ReadOnly, -1))
			return
		}
		require.NoError(t, cryptfile.OpenGlobal(cpath, cryptfile.WriteOnly, -1))
		if fail {
			require.NoError(t, cryptfile.Global().File.File.File.Close())
		}
	}
	// done closes the crypt file: its offset (of the reads), or its bytes (of the writes).
	done := func(read bool) any {
		if read {
			off, err := cryptfile.Global().File.Seek(0, io.SeekCurrent)
			require.NoError(t, err)
			cryptfile.Close()
			return off
		}
		cryptfile.Close()
		b, err := os.ReadFile(cpath)
		require.NoError(t, err)
		return b
	}

	// The functions of the script (of the names of none, of '\x01', of dups and of 1000 bytes),
	// and a virtual one (of a name of none of them), not loaded for the tests.
	fnames := []string{"GLOBAL", "MapInitialize", "OnDeath", "OnDeath", "", "a", "Fn\x01", strings.Repeat("f", 1000)}
	require.NoError(t, s.NoxScriptVM.ReadScript(bytes.NewReader(testScript255(fnames))))
	t.Cleanup(s.NoxScriptVM.Reset)
	virt := int32(s.NoxScriptVM.AsFuncIndex("Virtual", func() {}))
	sa1, sa2 := newCmem(t, 8), newCmem(t, 1100)

	// The table of the names of the abilities at 69736 (of none past them), not loaded for the
	// tests: of the names of the abilities of Go, of a name of none and of a dup.
	anames := []string{"ABILITY_INVALID", "ABILITY_BERSERKER_CHARGE", "ABILITY_WARCRY", "ABILITY_HARPOON",
		"ABILITY_TREAD_LIGHTLY", "ABILITY_EYE_OF_THE_WOLF", "", "ABILITY_WARCRY"}
	atab := cmemmap(0x587000, 69736, 4*(len(anames)+1)).restored(t)
	for i, n := range anames {
		atab.setPtr(4*i, newCstr(t, n))
	}
	atab.set32(4*len(anames), 0)
	// The tables of the spells or abilities (of up to 6 rows of 40 bytes, of 6 entries of 8 bytes).
	stab := newCmem(t, 256)

	// The table of the names of the 72 actions at 261768, not loaded for the tests: of the names
	// of the tests (of their own names, or of names of others of dups, of none or of 255 bytes).
	actNames := cmemmap(0x587000, 261768, 4*72).restored(t)
	words := []string{"Idle", "Wait", "MOVE", "move", "", "x", strings.Repeat("L", 255)}
	var wstrs, ownStrs testMems
	for _, w := range words {
		wstrs = append(wstrs, newCstr(t, w))
	}
	own := make([]string, 72)
	for i := range own {
		own[i] = "Act" + string(rune('A'+i/26)) + string(rune('a'+i%26))
		ownStrs = append(ownStrs, newCstr(t, own[i]))
	}
	names := make([]string, 72)
	// The table of the actions at 255604 (of 16 bytes: the counts of their arguments, and their
	// kinds), not loaded for the tests, of room for the kinds of up to 255 arguments of the last
	// one.
	acts := cmemmap(0x587000, 255604, 16*72+4*256).restored(t)
	// The arguments of the action (of up to 255, of 8 bytes, at 4), and the blocks of the objects
	// and the waypoints of its arguments (of the writes).
	act := newCmem(t, 2100)
	var targets testMems
	for i := 0; i < 3; i++ {
		targets = append(targets, newCmem(t, 64))
	}

	// The subtiles of the free list (of a pool of 300), and the tile (of a list of up to 260
	// subtiles).
	free := cvar(ctestvar_dword_5d4594_588084()).restored(t)
	pool := newCmem(t, 20*300)
	tile := newCmem(t, 20)
	subs := newCmem(t, 20*260)
	tiles := testMems{pool, subs, tile}

	var res []any
	for seed := uint64(0); seed < 4000; seed++ {
		r := newTestRand(seed)
		read := r.IntN(2) == 0
		fail := !read && r.IntN(8) == 0
		switch seed % 4 {
		case 0:
			// The handlers of the scripts: of the flags 0x200000 or 0x400000 or none; of the reads
			// of the versions (of 1 and less, of the bounds of the shorts, of 2 and more, of a byte
			// of 2 or more only), of the sizes of the names (of their names, of 0, of 1023, of 1024
			// and more), of the names (of the functions, of a virtual one, of others, of zeroes and
			// random bytes), and of the handles (cut in some); of the writes of the handles (of
			// none, of the functions and of the virtual one) or the names a2 (of up to 1099 bytes,
			// or of none).
			flag := []uint32{0, 0, 0x200000, 0x400000, 0x600000, r.Uint32() &^ 0x600000}[r.IntN(6)]
			setFlags(flag)
			for i := range sa1 {
				sa1[i] = byte(r.Uint32())
			}
			for i := range sa2 {
				sa2[i] = byte(r.Uint32())
			}
			on := flag&0x600000 != 0
			null := r.IntN(5) == 0
			var data []byte
			if read {
				ver := []uint16{1, 1, 1, 0, 0xFFFF, 0x8000, 2, 0x7FFF, 0x100, uint16(r.Uint32())}[r.IntN(10)]
				if r.IntN(12) == 0 {
					// (Of a byte of the version only, of 2 or more: of no reads past it. Of a byte
					// of 0 or 1, the C code reads the size of the stack garbage.)
					data = []byte{byte(2 + r.IntN(254))}
				} else {
					data = binary.LittleEndian.AppendUint16(data, ver)
					var name []byte
					switch r.IntN(6) {
					case 0, 1:
						name = []byte(fnames[r.IntN(len(fnames))])
					case 2:
						name = []byte([]string{"Virtual", "NoSuch", "ondeath", "OnDeath\x00x"}[r.IntN(4)])
					case 3:
						name = testBytes255(r, []int{1, 1023, r.IntN(1024)}[r.IntN(3)])
					default:
						name = []byte(testWord255(r, r.IntN(20), "aO\x00"))
					}
					v5 := uint32(len(name))
					switch r.IntN(10) {
					case 0:
						v5 = []uint32{0x400, 0x401, 0xFFFFFFFF, 0x80000000, 0x400 + r.Uint32()%0xFFFFFC00}[r.IntN(5)]
					case 1:
						v5, name = 0, nil
					}
					data = binary.LittleEndian.AppendUint32(data, v5)
					if v5 < 0x400 {
						data = append(data, name...)
					}
					// (The handle, cut in some, and bytes past it in some.)
					hb := testBytes255(r, 4+r.IntN(3))
					if r.IntN(5) == 0 {
						hb = hb[:r.IntN(4)]
					}
					data = append(data, hb...)
					if on && v5 != 0 && v5 < 0x400 && int16(ver) <= 1 {
						// (Of no copies to none: the C code crashes.)
						null = false
					}
				}
			} else {
				h := []int32{-1, -1, 0, 1, 2, 3, 4, 5, 6, 7, virt}[r.IntN(11)]
				sa1.set32(4, uint32(h))
				n := []int{0, 1, 10, 255, 1023, 1099, r.IntN(1100)}[r.IntN(7)]
				copy(sa2, testWord255(r, n, "abc\x01\xff"))
				sa2.set8(n, 0)
			}
			p := sa2.ptr(0)
			if null {
				p = nil
			}
			h0 := sa1.u32(4)
			open(read, fail, data)
			ret := ctest_nox_xxx_xferReadScriptHandler_4F5580((*server.ScriptCallback)(intPtr(sa1.addr(0))), p)
			res = append(res, "script", read, fail, flag, data, h0, null, ret, sa1.clone(), sa2.clone(), done(read))
		case 1:
			// The tables of the spells (a4 of none of 0) or of the abilities: of rows a2 (of none,
			// of the bounds of the ints, of up to 6) of entries a3 (of none, of up to 6: of the
			// entries of the next rows past 5); of the reads of their names (of the spells, of the
			// abilities, of other cases, of none, of 255 bytes, of zeroes) and bytes (cut in some,
			// past the first name), or of the writes of their ids (of the spells, of the abilities
			// and others) and bytes.
			for i := range stab {
				stab[i] = byte(r.Uint32())
			}
			a2 := []int32{0, -1, math.MinInt32, 1, 2, 3, 5, 5, 6, int32(r.IntN(7))}[r.IntN(10)]
			a3 := []int32{0, -1, math.MinInt32, 1, 2, 3, 5, 5, 6, int32(r.IntN(7))}[r.IntN(10)]
			a4 := []int8{0, 0, 1, -1, -128, int8(r.Uint32())}[r.IntN(6)]
			var offs []int
			for i := int32(0); i < a2; i++ {
				for j := int32(0); j < a3; j++ {
					offs = append(offs, int(40*i+8*j))
				}
			}
			var data []byte
			if read {
				// (Of the cuts, the offsets of the starts of the names and their lengths.)
				type ent struct{ off, n int }
				var ents []ent
				for range offs {
					var name []byte
					switch r.IntN(8) {
					case 0, 1:
						name = []byte(spell.ID(r.IntN(137)).String())
					case 2, 3:
						name = []byte(anames[r.IntN(len(anames))])
					case 4:
						name = []byte([]string{"spell_anchor", "Ability(7)", "SPELL_FOO", "ABILITY_WARCRY\x00x"}[r.IntN(4)])
					case 5:
						name = testBytes255(r, []int{255, r.IntN(256)}[r.IntN(2)])
					default:
						name = []byte(testWord255(r, r.IntN(6), "A\x00"))
					}
					data = append(data, byte(len(name)))
					ents = append(ents, ent{len(data), len(name)})
					data = append(data, name...)
					data = append(data, byte(r.Uint32()))
				}
				data = append(data, testBytes255(r, r.IntN(3))...)
				if len(ents) > 0 && r.IntN(4) == 0 {
					// (Of the first name read whole: else the C code reads the stack garbage of the
					// length or the name. Of the names cut of the reads of no more bytes than the
					// one before them: the C code reads its zero, not the stack garbage past it.)
					lo := ents[0].off + ents[0].n
					for {
						cut := lo + r.IntN(len(data)-lo+1)
						ok := true
						for k := 1; k < len(ents); k++ {
							if n := cut - ents[k].off; n > 0 && n < ents[k].n && n > ents[k-1].n {
								ok = false
							}
						}
						if ok {
							data = data[:cut]
							break
						}
					}
				}
			} else {
				for _, off := range offs {
					if a4 != 0 {
						// (Of the ids of the spells: the C code crashes of the names of none.)
						stab.set32(off, uint32(r.IntN(137)))
					} else {
						stab.set32(off, []uint32{0, 1, 2, 3, 4, 5, 6, 7, 0xFFFFFFFF, 0x80000000, r.Uint32()}[r.IntN(11)])
					}
				}
			}
			open(read, fail, data)
			ret := ctest_sub_460A10(stab.addr(0), a2, a3, a4)
			res = append(res, "spells", read, fail, a2, a3, a4, data, ret, stab.clone(), done(read))
		case 2:
			// The arguments of the actions: of the names of the actions (of their own, of dups, of
			// none, of 255 bytes), of their counts and kinds (of 0 to 7, and others); of the reads
			// of the names (of the actions, of others, of up to 255 bytes, cut in some), of the
			// counts (of the table, of 255, of others) and of the arguments (cut in some), of the
			// counts a3 of the kind 5; of the writes of the arguments (of the objects and the
			// waypoints of the kinds 1 and 2, or of none).
			for i := range names {
				names[i] = own[i]
				actNames.setPtr(4*i, ownStrs[i])
				if r.IntN(4) == 0 {
					k := r.IntN(len(words))
					names[i] = words[k]
					actNames.setPtr(4*i, wstrs[k])
				}
			}
			for off := 0; off < len(acts); off += 4 {
				acts.set32(off, []uint32{0, 1, 2, 3, 4, 5, 6, 7, 0, 1, 2, 3, 5, 8, 0xFFFFFFFF, 0x100, r.Uint32()}[r.IntN(17)])
			}
			for i := range act {
				act[i] = byte(r.Uint32())
			}
			for _, m := range targets {
				for i := range m {
					m[i] = byte(r.Uint32())
				}
			}
			lookup := func(n string) int {
				for i, v := range names {
					if v == n {
						return i
					}
				}
				return 0
			}
			kind := func(id, k int) uint32 { return acts.u32(4 + 4*(k+4*id)) }
			id0 := r.IntN(72)
			act.set32(0, uint32(id0))
			a3 := []int32{0, 1, -1, 100, math.MinInt32, math.MaxInt32, int32(r.Uint32())}[r.IntN(7)]
			var data []byte
			slot2 := -1
			if read {
				var name []byte
				switch r.IntN(6) {
				case 0, 1, 2:
					name = []byte(names[r.IntN(72)])
				case 3:
					name = []byte([]string{"Idle\x00x", "NoSuch", "actaa", ""}[r.IntN(4)])
				default:
					name = testBytes255(r, r.IntN(256))
				}
				str := name
				if i := bytes.IndexByte(name, 0); i >= 0 {
					str = name[:i]
				}
				id := lookup(string(str))
				data = append(data, byte(len(name)))
				data = append(data, name...)
				cnt := []int{int(acts[16*id]), int(acts[16*id]), 0, 1, 2, 3, 4, 8, 255, r.IntN(256)}[r.IntN(10)]
				data = append(data, byte(cnt))
				end := true
				for k := 0; k < cnt; k++ {
					switch kd := kind(id, k); {
					case kd == 0:
						data = append(data, testBytes255(r, 8)...)
					case kd == 7:
						data = append(data, byte(r.Uint32()))
					case kd < 7:
						data = binary.LittleEndian.AppendUint32(data, []uint32{0, 1, 0xFFFFFFFF, 0x7FFFFFFF, r.Uint32()}[r.IntN(5)])
					default:
						end = false
					}
					if !end {
						break
					}
				}
				if end {
					data = append(data, testBytes255(r, 4)...)
				}
				data = append(data, testBytes255(r, r.IntN(3))...)
				if r.IntN(4) == 0 {
					// (Of the names cut of the reads of no more bytes than the name of the action
					// before them: the C code reads its zero, not the stack garbage past it.)
					old := len(names[id0])
					for {
						cut := r.IntN(len(data) + 1)
						if n := cut - 1; n <= 0 || n >= len(name) || n <= old {
							data = data[:cut]
							break
						}
					}
				}
			} else {
				// (The objects and the waypoints of the kinds 1 and 2, of the action of the name of
				// the action a2: of no pointers of the other kinds, written as they are.)
				id := lookup(names[id0])
				for k := 0; k < 255; k++ {
					if kd := kind(id, k); kd == 1 || kd == 2 {
						if r.IntN(4) == 0 {
							act.set32(4+8*k, 0)
						} else {
							act.setPtr(4+8*k, targets[r.IntN(len(targets))])
							if k == 2 {
								slot2 = 1
							}
						}
					}
				}
			}
			open(read, fail, data)
			ret := ctest_sub_52A440(int32(r.Uint32()), (*server.AIStackItem)(intPtr(act.addr(0))), a3)
			out := done(read)
			res = append(res, "actions", read, fail, append([]string(nil), names...), id0, a3, data, ret, act.u32(0))
			if read {
				res = append(res, act.clone(), out)
			} else {
				// (The arguments are as they were; the last word written, of the argument at 20,
				// may be a pointer of the tests.)
				b := out.([]byte)
				if n := len(b); slot2 > 0 && n >= 4 && binary.LittleEndian.Uint32(b[n-4:]) == act.u32(20) {
					res = append(res, b[:n-4], targets.ref(act.u32(20)))
				} else {
					res = append(res, b)
				}
			}
		case 3:
			// The tiles: of their fields (random), of their subtiles (of none, of up to 260: of
			// counts of more than 255); of the reads of the fields and the subtiles (of up to 255,
			// of the free list, cut in some), or of the writes.
			for i := range tile {
				tile[i] = byte(r.Uint32())
			}
			for i := range subs {
				subs[i] = byte(r.Uint32())
			}
			n := []int{0, 0, 1, 2, 3, 255, 256, 257, 260, r.IntN(8)}[r.IntN(10)]
			tile.set32(16, 0)
			for k := n - 1; k >= 0; k-- {
				subs.set32(20*k+16, tile.u32(16))
				tile.set32(16, uint32(subs.addr(20*k)))
			}
			for i := range pool {
				pool[i] = byte(r.Uint32())
			}
			off := r.IntN(40)
			for k := off; k < 300; k++ {
				if k+1 < 300 {
					pool.set32(20*k+16, uint32(pool.addr(20*(k+1))))
				} else {
					pool.set32(20*k+16, 0)
				}
			}
			free.set32(0, uint32(pool.addr(20*off)))
			var data []byte
			if read {
				data = append(data, testBytes255(r, 5)...)
				cnt := []int{0, 1, 2, 3, 255, r.IntN(8)}[r.IntN(6)]
				data = append(data, byte(cnt))
				data = append(data, testBytes255(r, 5*cnt+r.IntN(3))...)
				if r.IntN(4) == 0 {
					data = data[:r.IntN(len(data)+1)]
				}
			}
			open(read, fail, data)
			ret := ctest_nox_xxx_tileReadOne_422A40(int32(r.Uint32()), (*mapio.Tile)(tile.ptr(0)))
			// The tile, and its subtiles (of the pool of the free list, or of the list before).
			var list []any
			for p, k := tile.u32(16), 0; p != 0 && k < 300; k++ {
				m := cmemAt(unsafe.Pointer(uintptr(p)), 20)
				list = append(list, tiles.ref(p), m.u32(0), m.u32(4), m.u32(8), m.u32(12))
				p = m.u32(16)
			}
			res = append(res, "tile", read, fail, n, off, data, ret, tile[:16].clone(), list, tiles.ref(free.u32(0)), done(read))
		}
	}
	require.Equal(t, "b0aacaacd50ebec04ad99bd68fc6a5990bcad99c", hashResults(res...))
}
