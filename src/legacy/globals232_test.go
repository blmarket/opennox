package legacy

import (
	"io/fs"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the scans of the data of the updates of the pushes, the removes of
// the files of the maps, the sets of the rectangles of the clips of the draws, and the tests of the
// missiles of the blocks of the shields of the monsters. The expected values are those of the
// original C code.

// testFloatText is a text of the scans of "%f %f" of sscanf: of up to 23 bytes of digits, signs,
// dots, the letters of the exponents, of the hex floats, of nan and inf, spaces of the C locale (and
// the bytes next to them), parens, underscores, bytes of 128 and above and random bytes, with words
// of numbers (of rounding, of the bounds of the floats, of nans of payloads, of incomplete
// exponents) in some, and their spaces between them.
func testFloatText(r *rand.Rand) string {
	words := []string{"nan", "NaN", "-nan", "+NAN", "nan(", "nan()", "nan(12)", "nan(0x7f_Z)", "nan(1 2)",
		"nan(-1)", "na", "nA", "inf", "-INF", "+Inf", "infinity", "INFINITY", "-infinit", "infin", "infi",
		"inx", "i", "n", "0x", "0X", "-0x", "0x1p3", "0X1P-3", "0x.8p1", "0x1.8p+1", "0xAbC.dEfp-2", "0x1p",
		"0x1p+", "0x1e3", "0x.p1", "0xg", "00x1", "1e", "1E+", "1e-", "1e+-5", "1e5e3", "1.5.3", ".5", "-.5e1",
		".", "-.", "+", "-", "1e40", "-1e39", "1e-50", "3.4028235e38", "3.4028236e38", "3.40282357e38",
		"1.17549435e-38", "1.4e-45", "7e-46", "0.000000000000000000000000000000000000000000001401298464324817",
		"16777217", "16777219", "123456789012345678901234567890", "0.1", "-0", "0", "00", "007", "9.",
		"1e0005", "1e-0005", "2.5E+07", "  \t", "\n\v\f\r", "\x85", "\xA0"}
	alpha := "0123456789+-.eEpPxXaAbBcCdDfFiInNtTyY ()\t\n\v\f\r\b\x0e_,;\x80\xA0\xFF"
	var b []byte
	for n := r.IntN(24); n > 0; n-- {
		switch r.IntN(6) {
		case 0, 1:
			b = append(b, byte('0'+r.IntN(10)))
		case 2:
			b = append(b, " +-.eE"[r.IntN(6)])
		case 3:
			b = append(b, byte(1+r.IntN(255)))
		default:
			b = append(b, alpha[r.IntN(len(alpha))])
		}
	}
	for k := r.IntN(4); k > 0; k-- {
		w := words[r.IntN(len(words))]
		if r.IntN(2) == 0 {
			w = []string{" ", "\t", "  ", "\n", ""}[r.IntN(5)] + w + []string{" ", "", "\r ", "x"}[r.IntN(4)]
		}
		pos := r.IntN(len(b) + 1)
		b = append(b[:pos], append([]byte(w), b[pos:]...)...)
	}
	return string(b)
}

// testMapName is a name of the files of the maps (of their directories): of the names of the
// callers, of cases, of dots, of separators, of spaces, of none, random and long.
func testMapName(r *rand.Rand, file bool) string {
	if r.IntN(6) == 0 {
		var b []byte
		for n := 1 + r.IntN(12); n > 0; n-- {
			b = append(b, "abcXYZ019_.- "[r.IntN(13)])
		}
		return string(b)
	}
	if r.IntN(12) == 0 {
		return strings.Repeat(string(rune('a'+r.IntN(3))), 1+r.IntN(120))
	}
	if file {
		return []string{"user.rul", "USER.RUL", "User.Rul", "map01.map", "map01.nxz", "", ".", "x", "a\\c",
			"a/c", "user.rul\\", "us er.rul"}[r.IntN(12)]
	}
	return []string{"map01", "Map01", "MAP01", "estate", "Estate", "", ".", "..", "a\\b", "a/b", "a\\..",
		"x y", "map01\\"}[r.IntN(13)]
}

// testCaseOf is s of the cases of its letters flipped at random.
func testCaseOf(r *rand.Rand, s string) string {
	b := []byte(s)
	for i, c := range b {
		if r.IntN(3) == 0 {
			switch {
			case c >= 'a' && c <= 'z':
				b[i] = c - 'a' + 'A'
			case c >= 'A' && c <= 'Z':
				b[i] = c - 'A' + 'a'
			}
		}
	}
	return string(b)
}

// testListFiles is the list of the files and directories (of their kinds) under the current one.
func testListFiles(t *testing.T) []string {
	var list []string
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		require.NoError(t, err)
		if d.IsDir() {
			path += "/"
		}
		list = append(list, path)
		return nil
	})
	require.NoError(t, err)
	return list
}

func TestUpdateParseMapRemoveCopyRectShield(t *testing.T) {
	// The draw data of the tests (of its clip at 4, rect2 at 20 and rect3 at 36, and words past
	// them).
	curd := cvar(ctestvar_nox_draw_curDrawData_3799572()).restored(t)
	d := newCmem(t, 64)
	curd.setPtr(0, d)
	// The tables of the directions (of their points of the circles at 192088, their vectors at
	// 194136, and the sectors in front of them at 202504) of the static data of 0x587000, of the
	// original data, not loaded in the tests.
	blob, err := os.ReadFile(filepath.Join("..", "common", "memmap", "nox", "blobdata", "blob_587000.dat"))
	require.NoError(t, err)
	copy(cmemmap(0x587000, 192088, 4096).restored(t), blob[192088:])
	copy(cmemmap(0x587000, 202504, 576).restored(t), blob[202504:])
	// The files of the maps are of a directory of the tests, the current one in the tests.
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("keep", nil, 0o644))
	// The server of the missiles (of its index of the objects of the map, and of its walls of
	// none), the missile found and its distance (at 2487956 and 2487988), and the values of the
	// sectors of the directions of the C code of the shields (of sub_4E6CE0).
	s := newTestServer(t)
	require.NotZero(t, s.Walls.Init())
	t.Cleanup(s.Walls.Free)
	t.Cleanup(s.Map.Free)
	found := cmemmap(0x5D4594, 2487956, 4).restored(t)
	dist := cmemmap(0x5D4594, 2487988, 4).restored(t)
	cvar(ctestvar_dword_5d4594_1565628()).restored(t)
	cvar(ctestvar_dword_5d4594_1565632()).restored(t)
	cmemmap(0x5D4594, 1565636, 24).restored(t)
	cmemmap(0x5D4594, 1567708, 4).restored(t)
	dirs := cmemmap(0x587000, 194136, 256*8)
	mon := newObject(t)
	var missiles testMems
	for i := 0; i < 6; i++ {
		missiles = append(missiles, newObject(t))
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// The scans of the data of the pushes (of 3 floats, and the word past them, of words of
		// 0xEE, random or 0 before).
		for k := 0; k < 4; k++ {
			txt := testFloatText(r)
			a2 := newCmem(t, 16)
			for off := 0; off < 16; off += 4 {
				a2.set32(off, []uint32{0xEEEEEEEE, r.Uint32(), 0}[r.IntN(3)])
			}
			ret := ctest_sub_536550(newCstr(t, txt).ptr(0), a2.ptr(0))
			res = append(res, "550", txt, ret, a2.clone())
		}
		// The removes of the files of the maps: of the files at the paths of the names (of their
		// cases), as directories (empty or not) in some, other files, and of the directory of the
		// maps of other cases or none. (The file "keep" is never removed: the paths of ".." are of
		// the directory of the tests at most.)
		ents, err := os.ReadDir(".")
		require.NoError(t, err)
		for _, e := range ents {
			if e.Name() != "keep" {
				require.NoError(t, os.RemoveAll(e.Name()))
			}
		}
		a1, a2 := testMapName(r, false), testMapName(r, true)
		if len(a1)+len(a2) > 249 {
			// (The C code has a buffer of 256 bytes.)
			a2 = a2[:249-len(a1)]
		}
		mapsDir := []string{"maps", "maps", "maps", "Maps", "MAPS", ""}[r.IntN(6)]
		rel := strings.ReplaceAll(a1+"\\"+a2, "\\", "/")
		for k := r.IntN(4); k > 0 && mapsDir != ""; k-- {
			p := rel
			switch r.IntN(4) {
			case 0:
				p = testCaseOf(r, rel)
			case 1:
				p = strings.ReplaceAll(testCaseOf(r, a1), "\\", "/") + "/" + []string{"user.rul", "other.rul", "map01.map"}[r.IntN(3)]
			case 2:
				p = []string{"map01", "estate", "other"}[r.IntN(3)] + "/" + strings.ReplaceAll(testCaseOf(r, a2), "\\", "/")
			}
			p = filepath.Clean(mapsDir + "/" + p)
			// (Of none where a file of the paths before is a directory of it.)
			if os.MkdirAll(filepath.Dir(p), 0o755) != nil {
				continue
			}
			switch r.IntN(5) {
			case 0:
				_ = os.Mkdir(p, 0o755)
			case 1:
				if os.Mkdir(p, 0o755) == nil {
					require.NoError(t, os.WriteFile(filepath.Join(p, "f"), nil, 0o644))
				}
			default:
				if st, err := os.Stat(p); err != nil || !st.IsDir() {
					require.NoError(t, os.WriteFile(p, []byte("rul"), 0o644))
				}
			}
		}
		before := testListFiles(t)
		ret := ctest_sub_57A9F0(newCstr(t, a1).ptr(0), newCstr(t, a2).ptr(0))
		res = append(res, "9F0", a1, a2, before, ret, testListFiles(t))
		// The sets of the rectangles of the clips: of the rect3 (of the bounds of the screens, empty
		// or of the bounds of the ints in some), and of the rectangles of the calls of the same and
		// of the overflows of their ends.
		coord := func() uint32 {
			return []uint32{0, 0, 1, 0xFFFFFFFF, 639, 640, 800, 0x7FFFFFFF, 0x80000000, 0x7FFFFFF0,
				uint32(r.IntN(1000) - 100), uint32(r.IntN(1000) - 100), r.Uint32()}[r.IntN(13)]
		}
		for off := 0; off < 64; off += 4 {
			d.set32(off, []uint32{0xEEEEEEEE, r.Uint32(), coord()}[r.IntN(3)])
		}
		if r.IntN(4) != 0 {
			x0, y0 := r.IntN(700)-100, r.IntN(700)-100
			d.set32(36, uint32(x0))
			d.set32(40, uint32(y0))
			d.set32(44, uint32(x0+r.IntN(400)-20))
			d.set32(48, uint32(y0+r.IntN(400)-20))
		}
		x, y, w, h := coord(), coord(), coord(), coord()
		if r.IntN(3) != 0 {
			x, y, w, h = uint32(r.IntN(900)-100), uint32(r.IntN(900)-100), uint32(r.IntN(500)-20), uint32(r.IntN(500)-20)
		}
		if r.IntN(4) == 0 {
			// (Of the rectangle of the rect3.)
			x, y = d.u32(36), d.u32(40)
			w, h = d.u32(44)-x, d.u32(48)-y
		}
		// (Its result is nil or 1, of the result of noxCopyRect: of an int at once.)
		ret2 := uintptr(ctest_nox_client_copyRect_49F6F0(int32(x), int32(y), int32(w), int32(h)))
		res = append(res, "6F0", x, y, w, h, ret2, d.clone())
		// The tests of the missiles of the blocks of the shields: of a monster (of its position, its
		// new one of another, its direction, its flags and its function of the collides),
		// and of up to 6 missiles (indexed in the map, of their flags after) aimed at it (of
		// their distances of up to 100 and their offsets of up to 20 from the line of its
		// direction, of the bound of the distance of 100 in some), or not: of other positions (up
		// to 120 away) and velocities.
		s.Map.Init()
		for i := range mon {
			mon[i] = 0
		}
		mo := (*server.Object)(mon.ptr(0))
		mo.ObjClass = object.ClassMonster
		mo.ObjFlags = []object.Flags{object.FlagActive, object.FlagActive, object.FlagActive, 0x80, 0x20, 0x40}[r.IntN(6)]
		mpos := types.Ptf(float32(300+r.IntN(5000))+float32(r.IntN(8))/8, float32(300+r.IntN(5000))+float32(r.IntN(8))/8)
		mo.PosVec = mpos
		mo.NewPos = types.Ptf(float32(r.IntN(6000)), float32(r.IntN(6000)))
		dir := r.IntN(256)
		mo.Direction1 = server.Dir16(dir)
		if r.IntN(8) != 0 {
			mon.set32(696, 1)
		}
		fv := types.Ptf(math.Float32frombits(dirs.u32(8*dir)), math.Float32frombits(dirs.u32(8*dir+4)))
		n := r.IntN(7)
		for i := 0; i < n; i++ {
			m := missiles[i]
			for k := range m {
				m[k] = 0
			}
			o := (*server.Object)(m.ptr(0))
			o.ObjClass = object.ClassMissile
			o.ObjFlags = object.FlagActive
			var p types.Pointf
			switch r.IntN(5) {
			case 0, 1, 2:
				along := []float32{100, 99.9, 99.5, 50, float32(1+r.IntN(1000)) / 10}[r.IntN(5)]
				off := float32(r.IntN(440)-220) / 10
				p = mpos.Add(fv.Mul(along)).Add(types.Ptf(-fv.Y, fv.X).Mul(off))
			case 3:
				p = mpos.Add([]types.Pointf{{X: 100}, {Y: 100}, {X: -100}, {Y: -100}, {X: 60, Y: 80}}[r.IntN(5)])
			default:
				p = mpos.Add(types.Ptf(float32(r.IntN(2400)-1200)/10, float32(r.IntN(2400)-1200)/10))
			}
			var v types.Pointf
			to := mpos.Sub(p)
			if l := float32(math.Hypot(float64(to.X), float64(to.Y))); l != 0 && r.IntN(4) != 0 {
				v = to.Mul(float32(1+r.IntN(20)) / l).Add(types.Ptf(float32(r.IntN(21)-10)/10, float32(r.IntN(21)-10)/10))
			} else {
				v = types.Ptf(float32(r.IntN(41)-20), float32(r.IntN(41)-20))
			}
			o.PosVec, o.NewPos, o.VelVec = p, p, v
			o.PrevPos = []types.Pointf{p, p.Sub(v), p.Sub(v.Mul(4)), mpos.Add(types.Ptf(float32(r.IntN(400)-200), float32(r.IntN(400)-200)))}[r.IntN(4)]
			if r.IntN(8) != 0 {
				m.set32(696, 1)
			}
			s.Map.AddObjectToIndex(o)
			if r.IntN(8) == 0 {
				o.ObjFlags |= []object.Flags{0x20, 0x80, 0x400}[r.IntN(3)]
			}
		}
		found.set32(0, []uint32{0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(4)])
		dist.set32(0, []uint32{0, 0x42C80000, r.Uint32()}[r.IntN(3)])
		ref := func(v uint32) any {
			for i, m := range missiles {
				if v != 0 && v == uint32(m.addr(0)) {
					return i
				}
			}
			return v
		}
		ret3 := ctest_nox_xxx_monsterTestBlockShield_533E70(mon.ptr(0))
		res = append(res, "E70", n, ref(uint32(ret3)), ref(found.u32(0)), dist.u32(0))
	}
	require.Equal(t, "b3ad229af21be6e5881083170da62fccde5d4161", hashResults(res...))
}
