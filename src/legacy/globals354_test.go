package legacy

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server/mapgen"
)

// The parser uses the global word buffer even when reading into struct fields.
func mapGen354Input(t *testing.T) func(string) unsafe.Pointer {
	// Theme parsing loads both static data tables. Restore the caller’s tables
	// so subsequent tests see the same values on repeated runs.
	for _, base := range []uintptr{0x581450, 0x587000} {
		cmem(memmap.BlobByAddr(base).Data).restored(t)
	}
	InitBlobData()
	newTestServer(t)
	cmemmap(0x5D4594, 2487264, 260).restored(t)
	dir := t.TempDir()
	n := 0
	return func(input string) unsafe.Pointer {
		n++
		path := filepath.Join(dir, fmt.Sprintf("%d.txt", n))
		require.NoError(t, os.WriteFile(path, []byte(input+"\n"), 0600))
		b, err := binfile.BinfileOpen(path, binfile.ReadOnly)
		require.NoError(t, err)
		f := NewFileHandle(b.File)
		t.Cleanup(func() { Nox_fs_close(f) })
		return unsafe.Pointer(f)
	}
}

func TestMapGen354DecorFields(t *testing.T) {
	input := mapGen354Input(t)
	d := newCmem(t, 224)
	p := d.ptr(0)
	for _, tc := range []struct {
		word   string
		weight int
	}{
		{"common", 1000}, {"UNCOMMON", 500}, {"Rare", 100}, {"very_rare", 10}, {"HARDLY_EVER", 1}, {"unknown", 77},
	} {
		d.set32(72, 77)
		require.Equal(t, 1, g354Frequency(p, input(tc.word)))
		require.Equal(t, uint32(tc.weight), d.u32(72), tc.word)
	}
	for _, tc := range []struct {
		word  string
		limit byte
	}{
		{"0", 0}, {"-1", 255}, {"300", 44}, {"bad", 0},
	} {
		d.set32(64, 0xabcdef12)
		require.Equal(t, 1, g354Limit(p, input(tc.word)))
		require.Equal(t, 0xabcd0012|uint32(tc.limit)<<8, d.u32(64))
	}
	for _, tc := range []struct {
		bounds       string
		ok, min, max int
	}{
		{"* *", 1, 0, 999999}, {"7 *", 1, 7, 999999}, {"* 8", 1, 0, 8}, {"12 3", 1, 12, 3}, {"6", 0, 6, 44}, {"", 0, 33, 44},
	} {
		d.set32(76, 33)
		d.set32(80, 44)
		require.Equal(t, tc.ok, g354RoomSize((*nox_mapgen_decor_t)(p), (*FILE)(input(tc.bounds))))
		require.Equal(t, uint32(tc.min), d.u32(76))
		require.Equal(t, uint32(tc.max), d.u32(80))
	}
	var names []string
	for i := 0; i < 6; i++ {
		name := g352GoStr(*memmap.PtrPtr(0x587000, uintptr(253144+4*i)))
		require.NotEmpty(t, name)
		names = append(names, strings.ToLower(name))
	}
	for mask := 0; mask < 64; mask++ {
		var parts []string
		for i, name := range names {
			if mask&(1<<i) != 0 {
				parts = append(parts, name)
			}
		}
		if mask == 0 {
			parts = []string{"none"}
		}
		d.set8(64, 255)
		require.Equal(t, 1, g354Constraint(p, input(strings.Join(parts, "+"))))
		require.Equal(t, byte(mask), d[64])
	}
	require.Equal(t, 1, g354Constraint(p, input(names[2]+"++"+names[2])))
	require.Equal(t, byte(4), d[64])
	require.Zero(t, g354Constraint(p, input(names[3]+"+INVALID")))
	require.Equal(t, byte(8), d[64])
	require.Equal(t, 1, g354Door(p, input("Oak")))
	require.Equal(t, 1, g354DoubleDoor(p, input("Iron")))
	require.Equal(t, "Oak", g352GoStr(d.ptr(100)))
	require.Equal(t, "Iron", g352GoStr(d.ptr(160)))
	for _, read := range []func(unsafe.Pointer, unsafe.Pointer) int{g354Door, g354DoubleDoor, g354Frequency, g354Limit, g354Constraint} {
		require.Zero(t, read(p, input("")))
	}
}

// Track parser-owned nodes individually because COPY shares the item lists.
func mapGen354Node(t *testing.T, p unsafe.Pointer) unsafe.Pointer {
	t.Helper()
	require.NotNil(t, p)
	t.Cleanup(func() { ctestFree(p) })
	return p
}

func TestMapGen354Contents(t *testing.T) {
	input := mapGen354Input(t)
	var kinds []string
	for i := 0; i < 6; i++ {
		kinds = append(kinds, g352GoStr(*memmap.PtrPtr(0x587000, uintptr(253216+4*i))))
	}
	for _, tc := range []struct {
		spec    string
		chances []int
	}{
		{"* END", []int{101}}, {"10 OR * OR * OR * END", []int{10, 31, 31, 31}},
		{"101 OR * END", []int{101, 0}}, {"50 OR 20 END", []int{50, 20}},
		{"* OR 30 OR * OR 11 END", []int{30, 30, 30, 11}},
	} {
		a := g354Contains((*FILE)(input(tc.spec)))
		for _, chance := range tc.chances {
			mapGen354Node(t, a)
			require.Equal(t, chance, int(ldU32(a, 0)), tc.spec)
			require.Zero(t, ldU32(a, 2052))
			a = ldPtr(a, 2056)
		}
		require.Nil(t, a)
	}
	// Once the count reaches 31, subsequent entries overwrite slot 31.
	for _, n := range []int{1, 6, 30, 31, 32, 37} {
		var b strings.Builder
		b.WriteString("100 ")
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "%s Name%d ", kinds[i%6], i)
		}
		a := mapGen354Node(t, g354Contains((*FILE)(input(b.String()+"END"))))
		require.Equal(t, min(n, 31), int(ldU32(a, 2052)))
		for i := 0; i < min(n, 32); i++ {
			j := i
			if i == 31 {
				j = n - 1
			}
			require.Equal(t, uint32(j%6), ldU32(a, 4+i*64))
			require.Equal(t, fmt.Sprintf("Name%d", j), g352GoStr(unsafe.Add(a, 8+i*64)))
		}
	}
	for _, bad := range []string{"20 UNKNOWN", "20 OR 50 UNKNOWN"} {
		require.Nil(t, g354Contains((*FILE)(input(bad))))
	}
	for _, bad := range []string{"", "Missing", "Missing OTHER", "Missing CONTAINS 50 UNKNOWN"} {
		require.Nil(t, g354Foreach((*FILE)(input(bad))))
	}
	d := newCmem(t, 224)
	spec := fmt.Sprintf("1 4 %s Box DENSITY 0.5 2 7 CONTAINS 90 %s Loot END %s Pack 2 3 FOREACH Missing CONTAINS 11 END FOREACH Other CONTAINS 22 END %s %s A %s B %s C END", kinds[0], kinds[5], kinds[1], kinds[2], kinds[3], kinds[4], kinds[5])
	require.Equal(t, 1, g354DecorSet((*nox_mapgen_decor_t)(d.ptr(0)), (*FILE)(input(spec))))
	set := mapGen354Node(t, ldPtr(d.ptr(0), 92))
	require.Equal(t, uint32(6), ldU32(set, 12))
	item := ldPtr(set, 8)
	for i := 5; i >= 0; i-- {
		mapGen354Node(t, item)
		require.Equal(t, uint32(i), ldU32(item, 0))
		require.Equal(t, []string{"Box", "Pack", "", "A", "B", "C"}[i], g352GoStr(unsafe.Add(item, 4)))
		switch i {
		case 1:
			each := ldPtr(item, 84)
			for _, chance := range []uint32{22, 11} {
				mapGen354Node(t, each)
				alt := mapGen354Node(t, ldPtr(each, 4))
				require.Equal(t, chance, ldU32(alt, 0))
				each = ldPtr(each, 8)
			}
			require.Nil(t, each)
		case 0:
			require.Equal(t, uint32(2), ldU32(item, 68))
			require.Equal(t, uint32(7), ldU32(item, 72))
			require.Equal(t, math.Float32bits(0.5), ldU32(item, 76))
			alt := mapGen354Node(t, ldPtr(item, 80))
			require.Equal(t, uint32(5), ldU32(alt, 4))
			require.Equal(t, "Loot", g352GoStr(unsafe.Add(alt, 8)))
		}
		item = ldPtr(item, 88)
	}
	require.Nil(t, item)
}

func TestMapGen354Prefab(t *testing.T) {
	input := mapGen354Input(t)
	theme := newCmem(t, 0x45c)
	p := theme.ptr(0)
	for _, bad := range []string{"", "AREAMAP", "FOREACH Missing", "MUST_OCCUR", "MUST_OCCUR AREAMAP"} {
		require.Zero(t, g354Prefab((*mapgen.Theme)(p), (*FILE)(input(bad))), bad)
		require.Zero(t, theme.u32(84))
	}
	base := mapGen354Node(t, g354AreaMap((*mapgen.Theme)(p), (*FILE)(input("Base"))))
	require.Equal(t, "Base", g352GoStr(base))
	require.Nil(t, g354AreaMap((*mapgen.Theme)(p), (*FILE)(input(""))))
	require.Equal(t, 1, g354Prefab((*mapgen.Theme)(p), (*FILE)(input("ignored MUST_OCCUR MUST_OCCUR AREAMAP First FOREACH X CONTAINS 5 END FOREACH Y CONTAINS 6 END areamap Second END"))))
	require.Equal(t, uint32(3), theme.u32(84))
	second := mapGen354Node(t, ldPtr(p, 80))
	require.Equal(t, "Second", g352GoStr(second))
	require.Zero(t, ldU32(second, 72))
	require.Nil(t, ldPtr(second, 152))
	first := mapGen354Node(t, ldPtr(second, 156))
	require.Equal(t, "First", g352GoStr(first))
	require.Equal(t, uint32(1), ldU32(first, 72))
	require.True(t, ldPtr(first, 156) == base)
	each := ldPtr(first, 152)
	for _, chance := range []uint32{6, 5} {
		mapGen354Node(t, each)
		alt := mapGen354Node(t, ldPtr(each, 4))
		require.Equal(t, chance, ldU32(alt, 0))
		each = ldPtr(each, 8)
	}
	require.Nil(t, each)
	// A failed FOREACH leaves the preceding AREAMAP linked.
	require.Zero(t, g354Prefab((*mapgen.Theme)(p), (*FILE)(input("AREAMAP Last FOREACH X INVALID"))))
	last := mapGen354Node(t, ldPtr(p, 80))
	require.Equal(t, "Last", g352GoStr(last))
	require.True(t, ldPtr(last, 156) == second)
	require.Equal(t, uint32(4), theme.u32(84))
}

func TestMapGen354Copy(t *testing.T) {
	input := mapGen354Input(t)
	theme := newCmem(t, 0x45c)
	// Same name in three lists, each behind an unrelated node.
	for i, off := range []int{88, 120, 152} {
		head, src := newCmem(t, 224), newCmem(t, 224)
		theme.setPtr(off, head)
		head.setPtr(220, src)
		copy(src, "Origin")
		for j := 1; j >= 0; j-- {
			wall, set := newCmem(t, 128), newCmem(t, 24)
			wall[0] = byte('A' + j)
			wall.set32(124, src.u32(84))
			src.setPtr(84, wall)
			set.set32(0, uint32(10*i+j))
			set.setPtr(8, newCmem(t, 100))
			set.set32(12, 1)
			set.set32(20, src.u32(92))
			src.setPtr(92, set)
		}
		src.set32(88, 2)
		src.set32(96, 2)
	}
	for _, tc := range []struct {
		kind, source int
		fallback     bool
	}{
		{0, 0, false}, {1, 1, false}, {2, 2, false}, {3, 2, false}, {0, 2, true}, {1, 2, true},
	} {
		dst := newCmem(t, 224)
		dst.set32(60, uint32(tc.kind))
		if tc.fallback {
			theme.set32(88+tc.kind*32, 0)
		}
		require.Zero(t, g354Copy((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_decor_t)(dst.ptr(0)), (*FILE)(input(""))))
		require.Zero(t, g354Copy((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_decor_t)(dst.ptr(0)), (*FILE)(input("origin"))))
		oldWall, oldSet := newCmem(t, 128), newCmem(t, 24)
		dst.setPtr(84, oldWall)
		dst.set32(88, 1)
		dst.setPtr(92, oldSet)
		dst.set32(96, 1)
		require.Equal(t, 1, g354Copy((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_decor_t)(dst.ptr(0)), (*FILE)(input("Origin"))))
		require.Equal(t, uint32(3), dst.u32(88))
		require.Equal(t, uint32(3), dst.u32(96))
		src := ldPtr(ldPtr(theme.ptr(0), 88+32*tc.source), 220)
		// Walls prepend in reverse order, sets append in source order.
		wall := ldPtr(dst.ptr(0), 84)
		for _, name := range []string{"B", "A"} {
			require.True(t, wall != ldPtr(src, 84) && wall != ldPtr(ldPtr(src, 84), 124))
			mapGen354Node(t, wall)
			require.Equal(t, name, g352GoStr(wall))
			wall = ldPtr(wall, 124)
		}
		require.True(t, wall == oldWall.ptr(0))
		orig, set := ldPtr(src, 92), ldPtr(oldSet.ptr(0), 20)
		for j := 0; j < 2; j++ {
			require.True(t, set != orig)
			mapGen354Node(t, set)
			require.Equal(t, uint32(tc.source*10+j), ldU32(set, 0))
			require.Equal(t, uint32(1), ldU32(set, 16))
			require.Zero(t, ldU32(orig, 16))
			require.True(t, ldPtr(set, 8) == ldPtr(orig, 8))
			orig, set = ldPtr(orig, 20), ldPtr(set, 20)
		}
		require.Nil(t, set)
	}
}

func TestMapGen354Grid(t *testing.T) {
	const side = 9
	rows, cells := newCmem(t, side*4), newCmem(t, side*side*20)
	for x := 0; x < side; x++ {
		rows.setPtr(4*x, cells[x*side*20:])
	}
	cvar(ctestvar_dword_5d4594_2487532()).restored(t).setPtr(0, rows)
	cvar(ctestvar_dword_5d4594_2487536()).restored(t).set32(0, 4)
	cvar(ctestvar_dword_5d4594_2487540()).restored(t).set32(0, side)
	head := cvar(ctestvar_dword_5d4594_2487560()).restored(t)
	head.set32(0, 0)
	pos := newCmem(t, 8)
	room := func(x, y, w, h int) unsafe.Pointer {
		p := mapGen354Node(t, g354Room(w, h))
		require.Equal(t, uint32(1), ldU32(p, 0))
		require.Equal(t, uint32(w), ldU32(p, 12))
		require.Equal(t, uint32(h), ldU32(p, 16))
		require.Equal(t, math.Float32bits(float32(float64(w)*32.526913)), ldU32(p, 28))
		require.Equal(t, math.Float32bits(float32(float64(h)*32.526913)), ldU32(p, 32))
		pos.set32(0, math.Float32bits(float32(float64(x)*32.526913)))
		pos.set32(4, math.Float32bits(float32(float64(y)*32.526913)))
		ctest_nox_xxx_mapGenSetRoomPos_521880((*nox_mapgen_room_t)(p), (*float2)(pos.ptr(0)))
		return p
	}
	// Compare every cell, including the unoccupied border and clipped edges.
	for _, r := range [][4]int{{-1, -2, 2, 4}, {-6, -5, 3, 2}, {3, 4, 5, 3}, {5, 5, 2, 2}, {0, 0, 0, 3}, {1, 2, 2, 0}} {
		x, y, w, h := r[0], r[1], r[2], r[3]
		p := room(x, y, w, h)
		require.Equal(t, h, g354Mark((*nox_mapgen_room_t)(p)))
		for i := -4; i <= 4; i++ {
			for j := -4; j <= 4; j++ {
				var want unsafe.Pointer
				if i >= x && i < x+w && j >= y && j < y+h {
					want = p
				}
				require.True(t, ldPtr(cells.ptr(0), 20*((i+4)*side+j+4)+16) == want, "room %v, cell (%d,%d)", r, i, j)
			}
		}
		require.Equal(t, h, g354Clear((*nox_mapgen_room_t)(p)))
		require.Equal(t, make([]byte, len(cells)), []byte(cells))
		require.Nil(t, g354Find((*nox_mapgen_room_t)(p)))
	}
	// A nonzero unsigned width enters the loop once even if signed width is negative.
	narrow := room(0, 0, -1, 2)
	require.Equal(t, 2, g354Mark((*nox_mapgen_room_t)(narrow)))
	require.True(t, g354Find((*nox_mapgen_room_t)(room(0, 1, 1, 1))) == narrow)
	require.Nil(t, g354Find((*nox_mapgen_room_t)(room(1, 0, 1, 2))))
	require.Equal(t, 2, g354Clear((*nox_mapgen_room_t)(narrow)))
	require.Nil(t, g354Find((*nox_mapgen_room_t)(narrow)))
	theme := newCmem(t, 0x45c)
	theme.set32(64, math.Float32bits(100))
	for _, tc := range []struct{ x, y, w, h, ok int }{
		{-3, -3, 7, 7, 1}, {-4, 0, 1, 1, 0}, {0, -4, 1, 1, 0}, {0, 0, 5, 1, 0}, {0, 0, 1, 5, 0}, {6, 6, 0, 2, 1}, {6, 6, 2, 0, 1},
	} {
		p := room(tc.x, tc.y, tc.w, tc.h)
		require.Equal(t, tc.ok, g354InBounds((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_room_t)(p)))
		require.Equal(t, tc.ok, g354Available((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_room_t)(p)))
	}
	a, b, c := room(2, -2, 1, 2), room(-2, 0, 2, 1), room(0, 2, 1, 1)
	require.Equal(t, 2, g354Add((*nox_mapgen_room_t)(a)))
	require.Equal(t, 1, g354Add((*nox_mapgen_room_t)(b)))
	require.Equal(t, 1, g354Add((*nox_mapgen_room_t)(c)))
	require.True(t, ldPtr(head.ptr(0), 0) == c && ldPtr(c, 56) == b && ldPtr(b, 56) == a)
	require.True(t, ldPtr(a, 60) == b && ldPtr(b, 60) == c && ldPtr(c, 60) == nil)
	probe := room(-2, -2, 5, 5)
	require.True(t, g354Find((*nox_mapgen_room_t)(probe)) == a, "scan rows before columns")
	require.Zero(t, g354Available((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_room_t)(probe)))
	require.Equal(t, 1, g354Remove((*nox_mapgen_room_t)(b)))
	require.True(t, ldPtr(c, 56) == a && ldPtr(a, 60) == c)
	require.Nil(t, g354Find((*nox_mapgen_room_t)(b)))
	require.Equal(t, 1, g354Remove((*nox_mapgen_room_t)(c)))
	require.True(t, ldPtr(head.ptr(0), 0) == a && ldPtr(a, 60) == nil)
	require.Equal(t, 2, g354Remove((*nox_mapgen_room_t)(a)))
	require.Zero(t, head.u32(0))
	require.Equal(t, 1, g354Available((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_room_t)(probe)))

	block := room(-1, -1, 3, 3)
	g354Mark((*nox_mapgen_room_t)(block))
	for _, tc := range [][4]int{{0, 1, 0, 2}, {0, -1, 0, -2}, {1, 0, 2, 0}, {-1, 0, -2, 0}, {0, 0, 0, 2}} {
		p := room(tc[0], tc[1], 1, 1)
		require.Equal(t, 1, g354Separate((*nox_mapgen_room_t)(p), (*nox_mapgen_room_t)(block)))
		require.Equal(t, tc[2], int(ldU32(p, 4)))
		require.Equal(t, tc[3], int(ldU32(p, 8)))
		require.Nil(t, g354Find((*nox_mapgen_room_t)(p)))
	}
	// The two barriers push a trapped room back and forth for 25 attempts.
	g354Clear((*nox_mapgen_room_t)(block))
	upper, lower := room(0, -1, 1, 2), room(0, 1, 1, 2)
	g354Mark((*nox_mapgen_room_t)(upper))
	g354Mark((*nox_mapgen_room_t)(lower))
	trapped := room(0, 0, 1, 1)
	require.Zero(t, g354Separate((*nox_mapgen_room_t)(trapped), (*nox_mapgen_room_t)(upper)))
	require.Equal(t, uint32(1), ldU32(trapped, 8))
}

func TestMapGen354Objects(t *testing.T) {
	room, pt := newCmem(t, 376), newCmem(t, 8)
	p := room.ptr(0)
	point := func(x, y float32) unsafe.Pointer {
		pt.set32(0, math.Float32bits(x))
		pt.set32(4, math.Float32bits(y))
		return pt.ptr(0)
	}
	require.Zero(t, g354Inside((*nox_mapgen_room_t)(p), point(0, 0)))
	query := newCmem(t, 28)
	require.Zero(t, g354Overlap((*nox_mapgen_room_t)(p), (*nox_mapgen_roomObj_t)(query.ptr(0))))
	box := mapGen354Node(t, g354AddObject((*nox_mapgen_room_t)(p), (*float2)(point(-2, 3)), 8, 7))
	require.Equal(t, math.Float32bits(6), ldU32(box, 12))
	require.Equal(t, math.Float32bits(10), ldU32(box, 16))
	require.Zero(t, g354Overlap((*nox_mapgen_room_t)(p), (*nox_mapgen_roomObj_t)(box)))
	other := mapGen354Node(t, g354AddObject((*nox_mapgen_room_t)(p), (*float2)(point(20, 20)), 2, 2))
	require.True(t, ldPtr(p, 368) == other && ldPtr(other, 24) == box)
	for _, tc := range []struct {
		x, y   float32
		inside int
	}{
		{-2, 3, 1}, {6, 10, 1}, {-2, 10, 1}, {6, 3, 1}, {2, 5, 1}, {21, 21, 1},
		{-2.01, 3, 0}, {6.01, 10, 0}, {2, 2.99, 0}, {2, 10.01, 0}, {15, 15, 0},
	} {
		require.Equal(t, tc.inside, g354Inside((*nox_mapgen_room_t)(p), point(tc.x, tc.y)))
	}
	// A one-unit overlap still clears the half-unit inset on each side.
	for _, tc := range []struct {
		x, y float32
		hit  bool
	}{
		{5, 5, false}, {4.99, 5, true}, {-5, 5, false}, {-4.99, 5, true},
		{0, 9, false}, {0, 8.99, true}, {0, 0, false}, {0, 0.01, true}, {0, 4, true},
	} {
		for i, v := range []float32{tc.x, tc.y, tc.x + 4, tc.y + 4} {
			query.set32(4+i*4, math.Float32bits(v))
		}
		var want int
		if tc.hit {
			want = int(uintptr(box))
		}
		require.Equal(t, want, g354Overlap((*nox_mapgen_room_t)(p), (*nox_mapgen_roomObj_t)(query.ptr(0))), "%v", tc)
	}
}

func TestMapGen354Placement(t *testing.T) {
	calls := 0
	tp := &testPlatform{Platform: platform.Get(), rand: func() int { calls++; return 0x3fff }}
	platform.Set(tp)
	t.Cleanup(func() { platform.Set(tp.Platform) })
	theme := newCmem(t, 0x45c)
	for _, tc := range []struct{ size, flag, want int }{{2, 0, 5}, {5, 1, 5}, {16, 0, 16}} {
		theme.set32(32, uint32(tc.size))
		theme.set32(56, uint32(tc.flag))
		calls = 0
		p := mapGen354Node(t, g354Prepare((*mapgen.Theme)(theme.ptr(0))))
		require.Equal(t, uint32(tc.want), ldU32(p, 12))
		require.Equal(t, uint32(tc.want), ldU32(p, 16))
		require.Equal(t, 2+tc.flag, calls)
	}
	room, pt := newCmem(t, 376), newCmem(t, 8)
	room.set32(12, 4)
	room.set32(16, 5)
	for i, v := range []float32{-4, -6, 12, 16} {
		room.set32(36+4*i, math.Float32bits(v))
	}
	p := room.ptr(0)
	calls = 0
	require.Equal(t, 1, g354Sample((*nox_mapgen_room_t)(p), 0, (*types.Pointf)(pt.ptr(0))))
	require.Equal(t, 2, calls)
	require.Equal(t, math.Float32bits(4), pt.u32(0))
	require.Equal(t, math.Float32bits(5), pt.u32(4))
	mapGen354Node(t, g354AddObject((*nox_mapgen_room_t)(p), (*float2)(room.ptr(36)), 16, 22))
	calls = 0
	require.Zero(t, g354Sample((*nox_mapgen_room_t)(p), 1, (*types.Pointf)(pt.ptr(0))))
	require.Equal(t, 20, calls)
	// The fully occupied room forces every placement to exhaust its ten tries.
	item := newCmem(t, 100)
	item.set32(64, 1)
	item.set32(68, 2)
	item.set32(72, 6)
	for _, tc := range []struct {
		density float32
		count   int
	}{{0, 2}, {0.24, 4}, {1, 6}} {
		calls = 0
		item.set32(76, math.Float32bits(tc.density))
		require.Zero(t, g354Place((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_room_t)(p), (*nox_mapgen_decorItem_t)(item.ptr(0))))
		require.Equal(t, 20*tc.count, calls)
	}
	for _, kind := range []uint32{3, 4, 5} {
		calls = 0
		item.set32(0, kind)
		require.Zero(t, g354Place((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_room_t)(p), (*nox_mapgen_decorItem_t)(item.ptr(0))))
		require.Equal(t, 20, calls)
	}
}

func TestMapGen354DecorOrder(t *testing.T) {
	tp := &testPlatform{Platform: platform.Get()}
	platform.Set(tp)
	t.Cleanup(func() { platform.Set(tp.Platform) })
	theme, room, decor, set := newCmem(t, 0x45c), newCmem(t, 376), newCmem(t, 224), newCmem(t, 24)
	room.setPtr(372, decor)
	empty := newCmem(t, 24)
	decor.setPtr(92, empty)
	empty.setPtr(20, set)
	items := []cmem{newCmem(t, 100), newCmem(t, 100), newCmem(t, 100), newCmem(t, 100)}
	set.setPtr(8, items[0])
	set.set32(12, 4)
	set.set32(0, 8)
	set.set32(4, 8)
	for i := 1; i < len(items); i++ {
		items[i-1].setPtr(88, items[i])
	}
	// Each insertion chooses one of four positions. Exercise every sequence,
	// including the two middle insertions when there is only one existing item.
	for mask := 0; mask < 64; mask++ {
		calls := 0
		tp.rand = func() int {
			calls++
			if calls >= 2 && calls <= 7 && mask&(1<<(7-calls)) != 0 {
				return 0x7fff
			}
			return 0
		}
		order := []int{0}
		for i := 1; i < 4; i++ {
			choice := (mask >> (6 - 2*i)) & 3
			at := []int{0, 1, i - 1, i}[choice]
			order = append(order, 0)
			copy(order[at+1:], order[at:])
			order[at] = i
		}
		g354Populate((*mapgen.Theme)(theme.ptr(0)), (*nox_mapgen_room_t)(room.ptr(0)))
		// One count draw, six insertion draws and one per item (capped at four).
		require.Equal(t, 11, calls)
		for j, index := range order {
			var prev, next uint32
			if j > 0 {
				prev = uint32(items[order[j-1]].addr(0))
			}
			if j < 3 {
				next = uint32(items[order[j+1]].addr(0))
			}
			require.Equal(t, next, items[index].u32(92), "mask %d item %d", mask, index)
			require.Equal(t, prev, items[index].u32(96), "mask %d item %d", mask, index)
		}
	}
}

func TestMapGen354MalformedDecorSet(t *testing.T) {
	input := mapGen354Input(t)
	d := newCmem(t, 224)
	object := g352GoStr(*memmap.PtrPtr(0x587000, 253216))
	for _, spec := range []string{"UNKNOWN", "FOREACH X", "CONTAINS 1 END", object + " Box 1", object + " Box DENSITY 0.5 *", object + " Box 1 2 FOREACH X", object + " Box 1 2 CONTAINS 50 INVALID"} {
		require.Zero(t, g354DecorSet((*nox_mapgen_decor_t)(d.ptr(0)), (*FILE)(input("1 3 "+spec))), spec)
		require.Zero(t, d.u32(92))
		require.Zero(t, d.u32(96))
	}
}
