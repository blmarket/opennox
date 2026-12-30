package legacy

import (
	"bytes"
	"encoding/binary"
	"io"
	"io/fs"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/ifs"
	crypt "github.com/opennox/noxcrypt"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/audio/music"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

// Unit tests of C functions of the writes of the files of the players (of the sections of their
// table), of the reads of the infos of the files of the players (of their sections of the infos),
// of the reads and the writes of the sections of the musics, and of the checks of the files of the
// maps (of their paths, their magic and their CRC). The expected values are those of the original C
// code.

// testWord250 is a word of n bytes of the chars cs.
func testWord250(r *rand.Rand, n int, cs string) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = cs[r.IntN(len(cs))]
	}
	return string(b)
}

// testLow250 is n random bytes below 0x80, of none of the words of them negative (of no seeks
// back of the reads of the sections, of no loops of them).
func testLow250(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.IntN(0x80))
	}
	return b
}

// takeFiles250 is the files of the current directory (of their paths and their bytes), which it
// removes.
func takeFiles250(t *testing.T) []any {
	var res []any
	var paths []string
	require.NoError(t, filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		require.NoError(t, err)
		if d.Type().IsRegular() {
			b, err := os.ReadFile(p)
			require.NoError(t, err)
			res = append(res, p, b)
			paths = append(paths, p)
		}
		return nil
	}))
	for _, p := range paths {
		require.NoError(t, os.Remove(p))
	}
	return res
}

// cleanDir250 removes the files and the directories of the current directory but "sub".
func cleanDir250(t *testing.T) {
	ents, err := os.ReadDir(".")
	require.NoError(t, err)
	for _, e := range ents {
		if e.Name() != "sub" {
			require.NoError(t, os.RemoveAll(e.Name()))
		}
	}
}

// mapPath250 is the path of the file of the map a1 of the C code: a1 of a '\', or else
// "maps\<a1 but its last 4 bytes><sep>" (of the 2 bytes of sep over the zero, of the bytes past
// them of none of zero), and a1.
func mapPath250(a1 string, sep [2]byte) string {
	if strings.IndexByte(a1, '\\') >= 0 {
		return a1
	}
	b := append([]byte("maps\\"+a1), 0)
	n := len(b) - 1
	b[n-4] = sep[0]
	b[n-3] = sep[1]
	return string(b[:bytes.IndexByte(b, 0)]) + a1
}

func TestPlayerFileSectionsMusicMapChecks(t *testing.T) {
	// (Of the permissions of the files: root ignores them, which changes the results.)
	if os.Geteuid() == 0 {
		t.Skip("needs a non-root user: the test relies on a unreadable (mode 0) file")
	}
	dir := t.TempDir()
	// The files of the tests are of the current directory: of the one of the tests.
	t.Chdir(dir)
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
	// The module of the musics (of the blocks of the current musics), not made for the tests.
	oldMusic := MusicModule
	initMusic()
	t.Cleanup(func() { MusicModule = oldMusic })
	// The table of the sections of the files of the players (of 3 entries of 12 bytes, of their
	// names, ids and functions, ending in a name of none), of room for 4 entries of the tests and
	// their end (over the 700 and the strings past the table, restored).
	tab := cmemmap(0x587000, 55936, 60).restored(t)
	// The infos of the file of the player (of a nox_savegame_xxx of 1278 bytes), and the byte at
	// 527728 of the infos read.
	info := cmemmap(0x85B3FC, 10980, 1278).restored(t)
	b527728 := cmemmap(0x5D4594, 527728, 1).restored(t)
	// The separator of the paths of the maps ("\").
	sep := cmemmap(0x587000, 191672, 2).restored(t)
	// The depth and the level of the stacks of the musics, and the stacks (of 4 of 6 of 16 bytes).
	depth := cvar(ctestvar_dword_5d4594_816368()).restored(t)
	level := cvar(ctestvar_dword_5d4594_816372()).restored(t)
	stacks := cmemmap(0x5D4594, 815772, 384).restored(t)
	// The bytes of the callbacks, the infos of the files read, and the strings of the paths.
	var bufs [5]cmem
	for i := range bufs {
		bufs[i] = newCmem(t, 64)
	}
	sv := newCmem(t, 1278)
	pstr := newCmem(t, 1100)
	setStr := func(s string) {
		copy(pstr, s)
		pstr.set8(len(s), 0)
	}
	// setTable sets the n entries of the table (of names of none in some of the indexes ends),
	// of the ids ids and of the callbacks 0 to n-1, and of the end; its entries past it are of
	// random bytes (of names of none).
	setTable := func(r *rand.Rand, n int, ids []uint32) {
		for i := range tab {
			tab[i] = byte(r.Uint32())
		}
		for k := 0; k < 5; k++ {
			tab.set32(12*k, r.Uint32()|1)
			if k < n {
				tab.set32(12*k+4, ids[k])
				tab.set32(12*k+8, uint32(uintptr(ctest250Callback(k))))
			} else {
				tab.set32(12*k, 0)
			}
		}
	}
	// setCallbacks sets the values of the callbacks (mostly of none of 0), and their bytes.
	setCallbacks := func(r *rand.Rand) []any {
		var res []any
		for i := range bufs {
			for j := range bufs[i] {
				bufs[i][j] = byte(r.Uint32())
			}
			ret := []int32{1, 1, 1, 1, -1, 2, 0x100, 0}[r.IntN(8)]
			n := []uint32{0, 0, 1, 2, 4, 7, 8, 9, 16, uint32(r.IntN(65))}[r.IntN(10)]
			ctest250Set(i, ret, bufs[i].ptr(0), n)
			res = append(res, ret, n)
		}
		return res
	}
	ctest250Log()
	require.NoError(t, os.Mkdir("sub", 0o755))
	var res []any
	for seed := uint64(0); seed < 4000; seed++ {
		r := newTestRand(seed)
		switch seed % 4 {
		case 0:
			// The writes of the files of the players: of the infos (of a path of the directory of
			// the tests or of another, of '\', of other cases, of up to 1008 bytes, of none, or of
			// a directory of none), of up to 4 sections of the table (of the ids of the infos (1)
			// and others), of their callbacks (of bytes written, and of 0 in some), all of them or
			// of the infos only.
			for i := range sv {
				sv[i] = byte(r.Uint32())
			}
			path := []string{"save.plr", "save.plr", "sub\\save.plr", "SUB/Save.PLR", "nodir/save.plr", "",
				strings.Repeat("./", r.IntN(501)) + "save.plr"}[r.IntN(7)]
			copy(sv[4:], path)
			sv.set8(4+len(path), 0)
			n := r.IntN(5)
			var ids []uint32
			for k := 0; k < n; k++ {
				ids = append(ids, []uint32{1, 1, 7, 12, 0, 2, 0xFFFFFFFF, r.Uint32()}[r.IntN(8)])
			}
			setTable(r, n, ids)
			cbs := setCallbacks(r)
			for i := range info {
				info[i] = byte(r.Uint32())
			}
			a2 := []int32{0, 0, 1, 1, -1, 2, int32(r.Uint32())}[r.IntN(7)]
			ret := ctest_sub_41CEE0(sv.ptr(0), a2)
			cnt, log := ctest250Log()
			res = append(res, "write", path, ids, cbs, a2, ret, cnt, log, info.clone(),
				cryptfile.Global() == nil, takeFiles250(t))
		case 1:
			// The reads of the infos of the files of the players: of up to 5 sections (of the ids of
			// the infos (1) and of others, of the sizes of the reads of their skips: their sizes,
			// none, more or of the bounds of the ints), of their end or not, cut in some (of the
			// first section whole, but of the infos or of the end); of the table of the infos at
			// its index 1 or not, of the callback of the infos (of reads of the infos, of 0 in
			// some); of a path of the file or of none (of other cases, of '\', or of a directory).
			var raw []byte
			nsec := r.IntN(6)
			var first uint32
			for k := 0; k < nsec; k++ {
				id := []uint32{1, 1, 1, 7, 12, 2, 0, 0x80000000, 0x7FFFFFFF, r.Uint32() & 0x7FFFFFFF}[r.IntN(10)]
				if k == 0 {
					first = id
				}
				raw = binary.LittleEndian.AppendUint32(raw, id)
				for len(raw)%crypt.Block != 0 {
					raw = append(raw, byte(r.IntN(0x80)))
				}
				dlen := r.IntN(40)
				skip := uint32(dlen)
				switch r.IntN(8) {
				case 0:
					skip = 0
				case 1:
					skip = uint32(dlen + 1 + r.IntN(8))
				case 2:
					skip = []uint32{0x7FFFFFFF, 0x80000000}[r.IntN(2)]
				case 3:
					skip = uint32(r.IntN(dlen + 20))
				}
				raw = binary.LittleEndian.AppendUint32(raw, skip)
				raw = append(raw, testLow250(r, 4+dlen)...)
			}
			if r.IntN(4) != 0 {
				raw = append(raw, 0, 0, 0, 0)
			}
			for len(raw)%crypt.Block != 0 {
				raw = append(raw, byte(r.IntN(0x80)))
			}
			enc := append([]byte(nil), raw...)
			require.NoError(t, crypt.Encode(enc, 27))
			if r.IntN(4) == 0 {
				// (Of no reads of the sizes of the skips of the first section failed but of the
				// infos: of no sizes of the stack garbage in the C code.)
				lo := 0
				if nsec > 0 && first != 0 && first != 1 {
					lo = 16
				}
				enc = enc[:lo+r.IntN(len(enc)-lo+1)]
			}
			fpath := []string{"load.plr", "sub/load.plr"}[r.IntN(2)]
			require.NoError(t, os.WriteFile(fpath, enc, 0o644))
			path := fpath
			switch r.IntN(8) {
			case 0:
				path = strings.ToUpper(fpath)
			case 1:
				path = strings.ReplaceAll(fpath, "/", "\\")
			case 2:
				path = strings.Repeat("./", r.IntN(505)) + fpath
			case 3:
				path = "none.plr"
			case 4:
				path = []string{"", "sub", "Sub\\"}[r.IntN(3)]
			}
			setStr(path)
			ids := []uint32{7, 1, 12, 1}
			setTable(r, 4, ids)
			if r.IntN(5) == 0 {
				tab.set32(12*r.IntN(2), 0)
			}
			cbs := setCallbacks(r)
			// (The callback of the infos reads them at an offset of up to their end.)
			ln := []uint32{0, 1, 2, 4, 9, 64, uint32(r.IntN(300))}[r.IntN(7)]
			off := []int{0, min(1276, 1278-int(ln)), 1278 - int(ln), r.IntN(1279 - int(ln))}[r.IntN(4)]
			ret1 := []int32{1, 1, 1, -1, 0}[r.IntN(5)]
			ctest250Set(1, ret1, unsafe.Add(info.ptr(0), off), ln)
			for i := range sv {
				sv[i] = byte(r.Uint32())
			}
			for i := range info {
				info[i] = byte(r.Uint32())
			}
			b527728.set8(0, byte(r.Uint32()))
			ret := ctest_sub_41A000(pstr.ptr(0), (*nox_savegame_xxx)(sv.ptr(0)))
			cnt, log := ctest250Log()
			res = append(res, "read", raw, len(enc), fpath, path, tab.u32(0) == 0, tab.u32(12) == 0, cbs,
				ln, off, ret1, ret, cnt, log, sv.clone(), info.clone(), cryptfile.Global() == nil)
			takeFiles250(t)
		case 2:
			// The reads and the writes of the sections of the musics: of the flag 0x2000 or not;
			// of the versions (of 11, of before or after it, of the bounds of the shorts), of the
			// flags of the stacks (of 0 or 1), of the musics (of the volumes of up to 255), of the
			// depths (of the stacks of the levels 0 to 3, or none) and of the stacks (of their
			// entries, cut in some) of the reads; of the musics, the depths and the stacks of the
			// writes.
			read := r.IntN(2) == 0
			flag := []uint32{0, 0, 0x2000}[r.IntN(3)]
			setFlags(flag)
			lv := r.IntN(4)
			level.set32(0, uint32(lv))
			maxD := 24 - 6*lv
			for i := range stacks {
				stacks[i] = byte(r.Uint32())
			}
			MusicModule.SetNextMusic(music.MusicState{MusicIdx: r.Uint32(), Volume: r.Uint32() & 0xFF, Position: r.Uint32(), D: r.Uint32()})
			depths := func() int32 {
				return []int32{-1, math.MinInt32, 0, 1, 2, int32(maxD), int32(r.IntN(maxD + 1))}[r.IntN(7)]
			}
			depth.set32(0, uint32(depths()))
			path := "music"
			var data []byte
			if read {
				ver := []uint16{11, 11, 11, 11, 10, 12, 0, 0xFFFF, 0x7FFF, 0x8000, uint16(r.Uint32())}[r.IntN(11)]
				data = binary.LittleEndian.AppendUint16(data, ver)
				var flg byte
				if ver == 11 {
					flg = []byte{0, 1, 1}[r.IntN(3)]
					data = append(data, flg)
				}
				for k := 0; k < 4; k++ {
					data = binary.LittleEndian.AppendUint32(data, []uint32{0, 100, 101, 255, r.Uint32()}[r.IntN(5)])
				}
				v4 := depths()
				data = binary.LittleEndian.AppendUint32(data, uint32(v4))
				end := len(data)
				for k := int32(0); k < v4; k++ {
					for j := 0; j < 16; j++ {
						data = append(data, byte(r.Uint32()))
					}
				}
				if r.IntN(4) == 0 {
					data = append(data, byte(r.Uint32()))
				}
				if r.IntN(4) == 0 {
					// (Of the depths read whole, of no stack garbage of the C code, but of the
					// reads of no depths.)
					lo := end
					if int16(ver) > 11 {
						lo = 2
					} else if ver == 11 && flg == 0 {
						lo = 3
					}
					data = data[:lo+r.IntN(len(data)-lo+1)]
				}
				require.NoError(t, os.WriteFile(path, data, 0o644))
				require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.ReadOnly, -1))
			} else {
				require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.WriteOnly, -1))
			}
			d0 := depth.u32(0)
			ret := ctest_sub_41C780(int32(r.Uint32()))
			var out any
			if read {
				off, err := cryptfile.Global().File.Seek(0, io.SeekCurrent)
				require.NoError(t, err)
				out = off
				cryptfile.Close()
			} else {
				cryptfile.Close()
				b, err := os.ReadFile(path)
				require.NoError(t, err)
				out = b
			}
			res = append(res, "music", read, flag, lv, d0, data, ret, out, MusicModule.GetCurrentBlock(),
				depth.u32(0), stacks.clone())
			takeFiles250(t)
		case 3:
			// The checks of the files of the maps: of the names of the maps (of the paths of their
			// files of maps\<name>\, of other cases, of 4 bytes or less, of long ones, of '\' of
			// paths of the files of the maps or of others), or of none; of the separators of the
			// paths ("\", or "/", none or "xx" of no zero); of the files (of their magic or of
			// others, of their CRC or others, of no CRC, of no reads, or of none), of the CRC of
			// none or not.
			name := testWord250(r, 1+r.IntN(12), "abAB_")
			var a1 string
			null := false
			switch r.IntN(7) {
			case 0, 1:
				a1 = name + []string{".map", ".MAP", "map", ".m"}[r.IntN(4)]
			case 2:
				a1 = "maps\\" + name + "\\" + name + ".map"
			case 3:
				a1 = testWord250(r, 1+r.IntN(10), "ab\\")
				if a1[0] == '\\' {
					a1 = "a" + a1
				}
			case 4:
				a1 = testWord250(r, r.IntN(6), "ab")
			case 5:
				// (Of up to 509 bytes: of the paths of up to 1023 bytes of the separators of no zero.)
				a1 = testWord250(r, []int{250, 251, 252, 253, 300, 505}[r.IntN(6)], "ab") + ".map"
			default:
				null = true
			}
			sepv := []uint16{0x5C, 0x5C, 0x5C, 0x2F, 0, 0x7878}[r.IntN(6)]
			sep.set16(0, sepv)
			path := mapPath250(a1, [2]byte{byte(sepv), byte(sepv >> 8)})
			c := int32(r.Uint32() | 1)
			a2 := []int32{0, c, c, c, -1, int32(r.Uint32())}[r.IntN(6)]
			var raw []byte
			made, ro := false, false
			if !null && r.IntN(6) != 0 {
				// The file of the map (of its magic, of a block of it, then of its CRC of a block),
				// of its path of the tests or else of another case.
				raw = binary.LittleEndian.AppendUint32(raw, []uint32{0xFADEFACE, 0xFADEFACE, 0xFADEFACE, 0xFADEBEEF, r.Uint32()}[r.IntN(5)])
				raw = append(raw, testLow250(r, 4)...)
				raw = binary.LittleEndian.AppendUint32(raw, []uint32{uint32(c), uint32(c), uint32(c) ^ 1, r.Uint32()}[r.IntN(4)])
				raw = append(raw, testLow250(r, 4+8*r.IntN(2))...)
				enc := append([]byte(nil), raw...)
				require.NoError(t, crypt.Encode(enc, 19))
				if r.IntN(4) == 0 {
					// (Of the magic read whole: of no stack garbage of the C code.)
					enc = enc[:8+r.IntN(len(enc)-7)]
				}
				p := strings.ReplaceAll(path, "\\", "/")
				if r.IntN(4) == 0 {
					p = strings.ToLower(p)
				}
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err == nil {
					if err := os.WriteFile(p, enc, 0o644); err == nil {
						made = true
						if r.IntN(8) == 0 {
							ro = true
							require.NoError(t, os.Chmod(p, 0))
						}
					}
				}
				raw = enc
			}
			// (Of no paths of directories: their reads fail, of the stack garbage of the C code.)
			if !null {
				if fi, err := ifs.Stat(path); err == nil && fi.IsDir() {
					res = append(res, "dir", a1)
					cleanDir250(t)
					continue
				}
			}
			p := pstr.ptr(0)
			if null {
				p = nil
			} else {
				setStr(a1)
			}
			ret := ctest_nox_xxx_mapValidateMB_4CF470(p, a2)
			res = append(res, "map", null, a1, sepv, a2, raw, made, ro, ret, cryptfile.Global() == nil)
			cleanDir250(t)
		}
	}
	// More inputs, past the ones above (of their results kept): of the sizes of the skips of the
	// reads of the infos of the high words set (of seeks past the ends, or of seeks before the
	// starts, which fail), and of the checks of the files of the maps of names of more than 300
	// bytes (of their directories, of '/'), and of the files of no CRC (of the magic only) of small
	// CRCs.
	sep.set16(0, 0x5C)
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed | 1<<40)
		switch seed % 3 {
		case 0:
			var raw []byte
			for k := 1 + r.IntN(4); k > 0; k-- {
				id := []uint32{1, 7, 12}[r.IntN(3)]
				raw = binary.LittleEndian.AppendUint32(raw, id)
				for len(raw)%crypt.Block != 0 {
					raw = append(raw, byte(r.IntN(0x80)))
				}
				dlen := r.IntN(40)
				skip := uint32(dlen)
				if id != 1 && r.IntN(2) == 0 {
					skip += []uint32{0x10000, 0xFFFF0000, 0x7FFF0000}[r.IntN(3)]
				}
				raw = binary.LittleEndian.AppendUint32(raw, skip)
				raw = append(raw, testLow250(r, 4+dlen)...)
			}
			raw = append(raw, 0, 0, 0, 0)
			for len(raw)%crypt.Block != 0 {
				raw = append(raw, byte(r.IntN(0x80)))
			}
			enc := append([]byte(nil), raw...)
			require.NoError(t, crypt.Encode(enc, 27))
			require.NoError(t, os.WriteFile("load.plr", enc, 0o644))
			setStr("load.plr")
			setTable(r, 4, []uint32{7, 1, 12, 1})
			setCallbacks(r)
			ln := uint32(r.IntN(9))
			off := r.IntN(1279 - int(ln))
			ctest250Set(1, 1, unsafe.Add(info.ptr(0), off), ln)
			for i := range sv {
				sv[i] = byte(r.Uint32())
			}
			ret := ctest_sub_41A000(pstr.ptr(0), (*nox_savegame_xxx)(sv.ptr(0)))
			cnt, log := ctest250Log()
			res = append(res, "read2", raw, ln, off, ret, cnt, log, sv.clone(), info.clone())
		case 1:
			var parts []string
			n := 0
			for n < 301+r.IntN(200) {
				w := testWord250(r, 1+r.IntN(60), "abAB_")
				parts = append(parts, w)
				n += len(w) + 1
			}
			a1 := strings.Join(parts, "/")
			if len(a1) > 505 {
				a1 = a1[:505]
				a1 = strings.TrimRight(a1, "/")
			}
			a1 += ".map"
			path := mapPath250(a1, [2]byte{'\\', 0})
			c := int32(r.Uint32() | 1)
			raw := binary.LittleEndian.AppendUint32(nil, 0xFADEFACE)
			raw = append(raw, testLow250(r, 4)...)
			raw = binary.LittleEndian.AppendUint32(raw, uint32(c))
			raw = append(raw, testLow250(r, 4)...)
			require.NoError(t, crypt.Encode(raw, 19))
			p := strings.ReplaceAll(path, "\\", "/")
			made := false
			if r.IntN(4) != 0 {
				require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
				require.NoError(t, os.WriteFile(p, raw, 0o644))
				made = true
			}
			setStr(a1)
			ret := ctest_nox_xxx_mapValidateMB_4CF470(pstr.ptr(0), c)
			res = append(res, "map2", a1, made, ret)
			cleanDir250(t)
		case 2:
			raw := binary.LittleEndian.AppendUint32(nil, 0xFADEFACE)
			raw = append(raw, testLow250(r, 4+8)...)
			require.NoError(t, crypt.Encode(raw, 19))
			raw = raw[:8+r.IntN(8)]
			require.NoError(t, os.MkdirAll("maps/x", 0o755))
			require.NoError(t, os.WriteFile("maps/x/x.map", raw, 0o644))
			setStr("x.map")
			a2 := int32(1 + r.IntN(8))
			ret := ctest_nox_xxx_mapValidateMB_4CF470(pstr.ptr(0), a2)
			res = append(res, "map3", len(raw), a2, ret)
			cleanDir250(t)
		}
	}
	require.Equal(t, "294e83d66f91269d93d02f0cc08df43cc9d2056a", hashResults(res...))
}
