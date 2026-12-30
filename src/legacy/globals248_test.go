package legacy

import (
	"encoding/binary"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the starts of the blocks of the shields of the monsters, the skips
// of the scripts of the generation of the maps in their files, and the tables of the names of the
// prefabs. The expected values are those of the original C code.

func TestShieldBlockMapgenScriptPrefabNames(t *testing.T) {
	// The tables of the directions (of their points of the circles at 192088, their vectors at
	// 194136, and the sectors in front of them at 202504) of the static data of 0x587000, of the
	// original data, not loaded in the tests.
	blob, err := os.ReadFile(filepath.Join("..", "common", "memmap", "nox", "blobdata", "blob_587000.dat"))
	require.NoError(t, err)
	copy(cmemmap(0x587000, 192088, 4096).restored(t), blob[192088:])
	copy(cmemmap(0x587000, 202504, 576).restored(t), blob[202504:])
	dirs := cmemmap(0x587000, 194136, 256*8)
	// The server of the missiles (of its index of the objects of the map, and of its walls of
	// none), the frame and the rate of the blocks, the missile found and its distance (at 2487956
	// and 2487988), and the values of the sectors of the directions of the C code of the shields
	// (of sub_4E6CE0).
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
	// The monster, and its data (of an address of 256 bytes: the result of the starts of the
	// blocks is the low byte of the item of its stack of the actions in some), and the missiles.
	mon := newObject(t)
	udm := newCmem(t, 2200+256)
	udOff := int(-uintptr(udm.ptr(0)) & 0xFF)
	ud := udm[udOff : udOff+2200]
	var missiles testMems
	for i := 0; i < 6; i++ {
		missiles = append(missiles, newObject(t))
	}
	// Actions (of the idle one, the blocks at 21 and 22, the dying and dead ones at 30 and 31, and
	// conditions at 40 to 71).
	acts := []uint32{0, 1, 5, 10, 21, 21, 22, 29, 30, 31, 40, 55, 71, 72}
	// The table of the arguments of the functions of the scripts (of 268 bytes: of their counts
	// and their types at 8 of 8 bytes) at 218640 of the static data of 0x587000, of the reads past
	// it of the counts of up to 255, and the file of the scripts.
	tab := cmemmap(0x587000, 218640, 268*256+2048).restored(t)
	path := filepath.Join(t.TempDir(), "script.bin")
	// The prefabs of the names (of 76 bytes, at 1599576), their count (at 1599596), the table of
	// the names (at 2487672) and its count (at 2487676), and the letters of the flags (at 255032).
	pidx := cvar(ctestvar_dword_5d4594_1599576()).restored(t)
	pcnt := cvar(ctestvar_dword_5d4594_1599596()).restored(t)
	names := cvar(ctestvar_dword_5d4594_2487672()).restored(t)
	nnames := cvar(ctestvar_dword_5d4594_2487676()).restored(t)
	letters := cmemmap(0x587000, 255032, 40).restored(t)
	prefabs := newCmem(t, 76*16)
	pidx.setPtr(0, prefabs)
	const alpha = "NSEWCnsewXa-\xC5\x80"
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// The starts of the blocks of the shields: of a monster (of its position, its direction,
		// its flags and its function of the collides, its subclass of the bit 0x10 in some) and
		// of up to 6 missiles (indexed in the map, of their flags after) aimed at it (of their
		// distances of up to 100 and their offsets of up to 20 from the line of its direction),
		// or not, of the frame and the rate of the server, and of the stack of its actions (of 24
		// items of 24 bytes at 552, of their index at 544, of the frame of the end of the block at
		// 4 of the top of the frames around the one of the server).
		resetTestServer(s)
		frame := []uint32{0, 1, 0x7FFFFFFF, 0xFFFFFFFF, r.Uint32(), uint32(r.IntN(1000))}[r.IntN(6)]
		s.SetFrame(frame)
		s.SetTickRate([]uint32{0, 1, 2, 30, 31, 60, 0xFFFFFFFF, r.Uint32()}[r.IntN(8)])
		s.Map.Init()
		for i := range mon {
			mon[i] = 0
		}
		for i := range ud {
			ud[i] = 0
		}
		mo := (*server.Object)(mon.ptr(0))
		mo.ObjClass = []object.Class{object.ClassMonster, object.ClassMonster, object.Class(r.Uint32() | 2)}[r.IntN(3)]
		mon.set32(12, []uint32{0, 0x10, 0xEF, r.Uint32()}[r.IntN(4)])
		mo.ObjFlags = []object.Flags{object.FlagActive, object.FlagActive, object.FlagActive, 0x80, 0x20, 0x40}[r.IntN(6)]
		mpos := types.Ptf(float32(300+r.IntN(5000))+float32(r.IntN(8))/8, float32(300+r.IntN(5000))+float32(r.IntN(8))/8)
		mo.PosVec = mpos
		mo.NewPos = types.Ptf(float32(r.IntN(6000)), float32(r.IntN(6000)))
		dir := r.IntN(256)
		mo.Direction1 = server.Dir16(dir)
		if r.IntN(8) != 0 {
			mon.set32(696, 1)
		}
		mon.setPtr(748, ud)
		setObjServer(t, mon, s)
		fv := types.Ptf(math.Float32frombits(dirs.u32(8*dir)), math.Float32frombits(dirs.u32(8*dir+4)))
		n := r.IntN(4)
		if r.IntN(3) == 0 {
			n = 0
		}
		for i := 0; i < n; i++ {
			m := missiles[i]
			for k := range m {
				m[k] = 0
			}
			o := (*server.Object)(m.ptr(0))
			o.ObjClass = object.ClassMissile
			o.ObjFlags = object.FlagActive
			var p types.Pointf
			switch r.IntN(4) {
			case 0, 1, 2:
				along := []float32{99.5, 50, 20, float32(1+r.IntN(1000)) / 10}[r.IntN(4)]
				off := float32(r.IntN(300)-150) / 10
				p = mpos.Add(fv.Mul(along)).Add(types.Ptf(-fv.Y, fv.X).Mul(off))
			default:
				p = mpos.Add(types.Ptf(float32(r.IntN(2400)-1200)/10, float32(r.IntN(2400)-1200)/10))
			}
			var v types.Pointf
			to := mpos.Sub(p)
			if l := float32(math.Hypot(float64(to.X), float64(to.Y))); l != 0 && r.IntN(6) != 0 {
				v = to.Mul(float32(1+r.IntN(20)) / l)
			} else {
				v = types.Ptf(float32(r.IntN(41)-20), float32(r.IntN(41)-20))
			}
			o.PosVec, o.NewPos, o.VelVec, o.PrevPos = p, p, v, p.Sub(v)
			m.set32(696, 1)
			s.Map.AddObjectToIndex(o)
			if r.IntN(12) == 0 {
				o.ObjFlags |= []object.Flags{0x20, 0x80, 0x400}[r.IntN(3)]
			}
		}
		for i := 0; i < 24; i++ {
			ud.set32(552+24*i, acts[r.IntN(len(acts))])
			for k := 1; k < 5; k++ {
				ud.set32(552+24*i+4*k, r.Uint32())
			}
			// (Not started, at 20: the Go code of the pops and pushes calls the ends and cancels of
			// the started ones, of the other code of the actions.)
			ud.set32(552+24*i+20, 0)
		}
		for _, off := range []int{8, 268, 296, 364, 480, 496, 528, 532, 548, 1304} {
			ud.set32(off, r.Uint32())
		}
		top := []int{-1, -2, -23, 0, 0, 1, 2, 5, 21, 22, 23, r.IntN(24), r.IntN(24)}[r.IntN(13)]
		ud[544] = uint8(int8(top))
		end := frame + []uint32{0, 1, 0xFFFFFFFF, 2, 0xFFFFFFFE, r.Uint32()}[r.IntN(6)]
		ud.set32(24*(top+23)+4, end)
		found.set32(0, []uint32{0, 1, r.Uint32() & 0xFFFF}[r.IntN(3)])
		dist.set32(0, []uint32{0, 0x42C80000, r.Uint32()}[r.IntN(3)])
		ret := ctest_nox_xxx_monsterShieldBlockStart_532070(mon.addr(0))
		res = append(res, "070", n, ret, missiles.ref(found.u32(0)), dist.u32(0), ud[:1450].clone())

		// The skips of the scripts of the generation of the maps in their files: of the length of
		// the name (of 1024 at most: the C code reads it to a buffer of 1024 bytes) and the name,
		// the 4 bytes of a2, the count of the functions (or of the counts of none, of negative
		// ones), and the functions (of their indexes of the table, a byte after them, and their
		// arguments of their types: of 4 or 8 bytes, of the lengths of a byte of the strings, of
		// none for the other types), of the bytes of the file before them and after them. (The
		// files are of all their reads: the C code reads to its variables of the stack.)
		clear(tab)
		ids := []int{0, 255, r.IntN(256), r.IntN(256)}
		for _, id := range ids {
			cnt := []int{0, 1, 2, 3, 5, 6, r.IntN(8), r.IntN(33), 40, 255}[r.IntN(10)]
			tab[268*id] = uint8(cnt)
			for k := 0; k < cnt && k < 32; k++ {
				tab.set32(268*id+8+8*k, []uint32{0, 1, 2, 3, 4, 5, 6, 7, 8, 0xFFFFFFFF, 0x100, r.Uint32(),
					uint32(r.IntN(8)), uint32(r.IntN(8))}[r.IntN(14)])
			}
		}
		var data []byte
		rb := func(k int) {
			for ; k > 0; k-- {
				data = append(data, byte(r.Uint32()))
			}
		}
		u32 := func(v uint32) { data = binary.LittleEndian.AppendUint32(data, v) }
		pre := r.IntN(4)
		rb(pre)
		nlen := []int{0, 1, 4, 1024, r.IntN(64), r.IntN(64)}[r.IntN(6)]
		u32(uint32(nlen))
		rb(nlen)
		rb(4)
		nfun := []int{0, 1, 2, 3, r.IntN(8), r.IntN(8)}[r.IntN(6)]
		if nfun == 0 {
			u32([]uint32{0, 0xFFFFFFFF, 0x80000000, 0xFFFFFFFB}[r.IntN(4)])
		} else {
			u32(uint32(nfun))
		}
		for i := 0; i < nfun; i++ {
			id := ids[r.IntN(len(ids))]
			if r.IntN(6) == 0 {
				id = r.IntN(256)
			}
			data = append(data, byte(id))
			rb(1)
			for k := 0; k < int(tab[268*id]); k++ {
				switch tab.u32(268*id + 8 + 8*k) {
				case 0, 3, 4, 5, 6:
					rb(4)
				case 1:
					rb(8)
				case 2, 7:
					l := []int{0, 1, 255, r.IntN(16), r.IntN(16)}[r.IntN(5)]
					data = append(data, byte(l))
					rb(l)
				}
			}
		}
		rb(r.IntN(9))
		require.NoError(t, os.WriteFile(path, data, 0o644))
		bin, err := binfile.BinfileOpen(path, binfile.ReadOnly)
		require.NoError(t, err)
		_, err = bin.File.Seek(int64(pre), io.SeekStart)
		require.NoError(t, err)
		h := unsafe.Pointer(NewFileHandle(bin.File))
		a2 := newCmem(t, 8)
		for k := range a2 {
			a2[k] = 0xEE
		}
		ret2 := ctest_nox_xxx_mapgenMakeScript_502790((*FILE)(h), a2.ptr(0))
		ferr := bin.File.Err != nil
		pos, err := bin.File.Seek(0, io.SeekCurrent)
		require.NoError(t, err)
		res = append(res, "790", len(data), ret2, a2.clone(), pos, ferr)
		Nox_fs_close((*FILE)(h))

		// The tables of the names of the prefabs: of their count (of none, or of the counts of
		// the allocs that fail), of the names (of up to 63 bytes: of the 64 bytes of the names of
		// the table, of its flags of the bytes of 60 to 63 of the names in some) of the parts of
		// "-" (of the letters of the flags in the third one, of the letters of other cases, of
		// the bytes of 128 and above), and of the letters of the flags (of "NSEWC", or others of
		// up to 31: of the bits of the ints).
		cnt := []uint32{0, 1, 2, 5, 12, uint32(r.IntN(13)), uint32(r.IntN(13)), 0xFFFFFFFF, 0x80000000,
			0x7FFFFFFF, 0x04000000}[r.IntN(11)]
		pcnt.set32(0, cnt)
		for i := range letters {
			letters[i] = 0
		}
		lt := "NSEWC"
		switch r.IntN(4) {
		case 0:
			b := make([]byte, []int{0, 1, 7, 31, r.IntN(8)}[r.IntN(5)])
			for k := range b {
				b[k] = alpha[r.IntN(len(alpha))]
			}
			lt = string(b)
		case 1:
			lt = "WE"
		}
		copy(letters, lt)
		for i := range prefabs {
			prefabs[i] = byte(r.Uint32())
		}
		for i := 0; i < 16; i++ {
			l := []int{0, 1, 59, 60, 61, 63, r.IntN(64), r.IntN(24), r.IntN(24), r.IntN(24)}[r.IntN(10)]
			b := make([]byte, l)
			for k := range b {
				b[k] = alpha[r.IntN(len(alpha))]
				if r.IntN(4) == 0 {
					b[k] = '-'
				}
			}
			if r.IntN(2) == 0 && l >= 8 {
				// (Of three or more parts.)
				copy(b, []string{"a-b-NS-1", "-a--b-EW", "x-y-WC", "aa-b-\xC5N-c"}[r.IntN(4)])
			}
			copy(prefabs[76*i:], b)
			prefabs[76*i+l] = 0
		}
		names.set32(0, r.Uint32()&0xFFFF)
		nnames.set32(0, r.Uint32())
		ret3 := uintptr(ctest_sub_526950())
		tbl := names.u32(0)
		var got []byte
		if tbl != 0 && int32(cnt) > 0 {
			got = cmemAt(unsafe.Pointer(uintptr(tbl)), 64*int(cnt)).clone()
		}
		if ret3 != 0 && ret3 == uintptr(tbl) {
			ret3 = 0xA0000000
		}
		res = append(res, "950", cnt, lt, ret3, tbl != 0, nnames.u32(0), got)
		ctest_sub_526A90()
	}
	require.Equal(t, "b237c93d637867a15458f4587080793b97eb64fe", hashResults(res...))
}
