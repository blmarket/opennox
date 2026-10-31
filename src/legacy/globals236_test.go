package legacy

import (
	"encoding/binary"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

// Unit tests of C functions of the reads and the writes of the sections of the infos and of the
// ambient colors of the maps, and of the quests of the journal (of their writes, and of their
// reads with their sets). The expected values are those of the original C code.

// testRender236 is a renderer of the test client of its data (of the light color).
type testRender236 struct {
	Render2
	data *noxrender.RenderData
}

func (r *testRender236) Data() *noxrender.RenderData { return r.data }

// testClient236 is a test client of the renderer only.
type testClient236 struct {
	Client
	r *testRender236
}

func (c *testClient236) R2() Render2 { return c.r }

// testBytes236 is n random bytes, of zeroes of a rate of 1 of z (of none of 0).
func testBytes236(r *rand.Rand, n, z int) []byte {
	b := make([]byte, n)
	for i := range b {
		if z != 0 && r.IntN(z) == 0 {
			continue
		}
		b[i] = byte(r.Uint32())
	}
	return b
}

// testName236 is a name of n letters (a and b of both cases), of ':' and of zeroes in some.
func testName236(r *rand.Rand, n int, colon bool) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = "aAbBab"[r.IntN(6)]
		if colon && r.IntN(6) == 0 {
			b[i] = ':'
		} else if colon && r.IntN(40) == 0 {
			b[i] = 0
		}
	}
	return b
}

// testVers236 is a version of the sections of the tests: mostly of the versions vs (of the reads),
// else of the bounds of the signed shorts, or random.
func testVers236(r *rand.Rand, vs ...uint16) uint16 {
	if r.IntN(3) != 0 {
		return vs[r.IntN(len(vs))]
	}
	return []uint16{0, 1, 2, 3, 4, 0x7FFF, 0x8000, 0xFFFF, uint16(r.Uint32())}[r.IntN(9)]
}

// questPtrs236 is the addresses of the quests of the list of the head.
func questPtrs236(head cmem) []uint32 {
	var ps []uint32
	for p := head.u32(0); p != 0; p = cmemAt(unsafe.Pointer(uintptr(p)), 148).u32(140) {
		ps = append(ps, p)
	}
	return ps
}

// quests236 is the quests of the list of the head: of their bytes but their links, and of the
// indexes of their links (of -1 of none).
func quests236(head cmem) []any {
	ps := questPtrs236(head)
	idx := func(p uint32) int {
		for i, q := range ps {
			if q == p {
				return i
			}
		}
		if p == 0 {
			return -1
		}
		return -2
	}
	var res []any
	for _, p := range ps {
		m := cmemAt(unsafe.Pointer(uintptr(p)), 148)
		res = append(res, m[:140].clone(), idx(m.u32(140)), idx(m.u32(144)))
	}
	return res
}

func TestMapInfoAmbientJournalReadWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "map")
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
	// The client of the light color (of sub_4349C0).
	rc := &testClient236{r: &testRender236{data: &noxrender.RenderData{}}}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The infos of the map (at 2408 to 3870, and up to 4400 of the strings at 3806 and 3838 past
	// their fields), and the bytes at 741376 and 741380 of their defaults of the strings.
	info := cmemmap(0x973F18, 2408, 1992).restored(t)
	defs := cmemmap(0x5D4594, 741376, 8).restored(t)
	// The ambient color.
	ambient := cmemmap(0x587000, 142296, 12).restored(t)
	// The quests of the journal (of none before the tests: the list of before stays as is), the
	// name of the map and the buffer of the names of the quests.
	head := cvar(ctestvar_dword_5d4594_1570272()).restored(t)
	head.set32(0, 0)
	mapName := cmemmap(0x5D4594, 1570008, 132).restored(t)
	qbuf := cmemmap(0x5D4594, 1570140, 132).restored(t)
	name := newCmem(t, 256)
	// open opens the crypt file of the tests (of no key) of the data, to read it, or else to write
	// it.
	open := func(read bool, data []byte) {
		if read {
			require.NoError(t, os.WriteFile(path, data, 0o644))
			require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.ReadOnly, -1))
		} else {
			require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.WriteOnly, -1))
		}
	}
	// done closes the crypt file, as the offset of its reads, or the bytes of its writes.
	done := func(read bool) any {
		if read {
			off, err := cryptfile.Global().File.Seek(0, io.SeekCurrent)
			require.NoError(t, err)
			cryptfile.Close()
			return off
		}
		cryptfile.Close()
		b, err := os.ReadFile(path)
		require.NoError(t, err)
		return b
	}
	// setMapName sets the name of the map: of up to 20 letters.
	setMapName := func(r *rand.Rand) {
		clear(mapName)
		copy(mapName, testName236(r, r.IntN(21), false))
	}
	// addQuests adds up to n quests of random names (of the name of the map before them, of the
	// names of no ':'), of the types 0 or 1 (or else of some, set after), and of random values.
	addQuests := func(r *rand.Rand, n int) {
		for k := r.IntN(n + 1); k > 0; k-- {
			nm := testName236(r, []int{0, 1, 3, 8, 40}[r.IntN(5)], true)
			copy(name, nm)
			name[len(nm)] = 0
			if v := int32(r.Uint32()); r.IntN(2) == 0 {
				ctest_nox_xxx_journalQuestSet_500540(name.ptr(0), v)
			} else {
				ctest_nox_xxx_journalQuestSetBool_5006B0(name.ptr(0), v)
			}
		}
		for _, p := range questPtrs236(head) {
			if r.IntN(3) == 0 {
				m := cmemAt(unsafe.Pointer(uintptr(p)), 148)
				m.set32(132, []uint32{0, 1, 2, 0xFFFFFFFF, r.Uint32()}[r.IntN(5)])
			}
		}
	}
	freeQuests := func() {
		for head.u32(0) != 0 {
			ctest_sub_500790(unsafe.Pointer(uintptr(head.u32(0))))
		}
	}
	// testType is a type of the quests of the data of the reads.
	testType := func(r *rand.Rand) uint32 {
		return []uint32{0, 1, 0, 1, 2, 0xFFFFFFFF, 0x100, r.Uint32()}[r.IntN(8)]
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		switch seed % 4 {
		case 0:
			// The reads and the writes of the infos of the map: of random bytes, of zeroes of a rate of
			// 1 of 4, 16, 64 or 512 (and at 4300, of strings of less than 512 bytes), of the data of
			// the sections, of strings of up to 255 bytes and of more bytes, cut in some.
			read := r.IntN(3) != 0
			copy(info, testBytes236(r, len(info), []int{4, 16, 64, 512}[r.IntN(4)]))
			info[4300-2408] = 0
			copy(defs, testBytes236(r, len(defs), 0))
			var data []byte
			if read {
				vers := testVers236(r, 0, 1, 2, 3, 3)
				data = binary.LittleEndian.AppendUint16(nil, vers)
				data = append(data, testBytes236(r, 1396, 0)...)
				if vers == 2 {
					data = append(data, testBytes236(r, 2, 0)...)
				}
				for k := 0; k < 2; k++ {
					n := []int{0, 1, 31, 32, 33, 255, r.IntN(256), r.IntN(64)}[r.IntN(8)]
					data = append(data, byte(n))
					data = append(data, testBytes236(r, n, []int{0, 8}[r.IntN(2)])...)
				}
				data = append(data, testBytes236(r, r.IntN(600), 0)...)
				if r.IntN(4) == 0 {
					data = data[:r.IntN(len(data)+1)]
				}
			}
			open(read, data)
			ret := ctest_nox_server_mapRWMapInfo_42A6E0()
			res = append(res, "info", read, ret, info.clone(), done(read))
		case 1:
			// The reads and the writes of the ambient color, of the flags 0x200002 of the light
			// color of the client or not.
			read := r.IntN(2) == 0
			setFlags([]uint32{0, 2, 0x200000, 0x200002, 0x800, 0xFFDFFFFD, r.Uint32()}[r.IntN(7)])
			copy(ambient, testBytes236(r, len(ambient), 0))
			rc.r.data.SetLightColor(noxrender.RGB{R: -1, G: -2, B: -3})
			var data []byte
			if read {
				data = binary.LittleEndian.AppendUint16(nil, testVers236(r, 1, 2))
				data = append(data, testBytes236(r, 12+r.IntN(5), 0)...)
			}
			open(read, data)
			ret := ctest_nox_server_mapRWAmbientData_429200()
			res = append(res, "ambient", read, ret, ambient.clone(), rc.r.data.GetLightColor(), done(read))
		case 2:
			// The writes and the reads of the quests of the journal (of up to 5), of the flag 0x800
			// or not; of their data of the reads of names of up to 131 bytes, cut in some.
			read := r.IntN(2) == 0
			setFlags([]uint32{0, 0x800, 0x800, 0xFFFFF7FF, r.Uint32()}[r.IntN(5)])
			setMapName(r)
			addQuests(r, 5)
			var data []byte
			if read {
				data = binary.LittleEndian.AppendUint16(nil, testVers236(r, 0, 1))
				data = binary.LittleEndian.AppendUint32(data, r.Uint32())
				for range questPtrs236(head) {
					n := []int{0, 1, 131, r.IntN(132), r.IntN(16)}[r.IntN(5)]
					data = append(data, byte(n))
					data = append(data, testBytes236(r, n, 8)...)
					typ := testType(r)
					data = binary.LittleEndian.AppendUint32(data, typ)
					if typ <= 1 {
						data = binary.LittleEndian.AppendUint32(data, r.Uint32())
					}
				}
				if r.IntN(4) == 0 {
					data = data[:r.IntN(len(data)+1)]
				}
			}
			open(read, data)
			ret := ctest_sub_500A60()
			res = append(res, "A60", read, ret, quests236(head), done(read))
			freeQuests()
		case 3:
			// The reads of the quests of the journal (of up to 4 of before, deleted): of up to 6 of the
			// data, of names of up to 60 bytes (of ':' or not, of the same ones in some), of their
			// types and their values, and of one more in some (of the data past them).
			setMapName(r)
			addQuests(r, 4)
			clear(qbuf)
			data := binary.LittleEndian.AppendUint16(nil, testVers236(r, 0, 1))
			n := []int{0, 1, 2, 3, 6, r.IntN(7)}[r.IntN(6)]
			data = binary.LittleEndian.AppendUint32(data, uint32(n))
			for i := 0; i < n+r.IntN(2); i++ {
				nm := testName236(r, []int{0, 1, 2, 5, 12, 60, r.IntN(13)}[r.IntN(7)], true)
				data = append(data, byte(len(nm)))
				data = append(data, nm...)
				typ := testType(r)
				data = binary.LittleEndian.AppendUint32(data, typ)
				if typ <= 1 {
					data = binary.LittleEndian.AppendUint32(data, r.Uint32())
				}
			}
			data = append(data, testBytes236(r, r.IntN(8), 0)...)
			open(true, data)
			ret := ctest_sub_500B70()
			res = append(res, "B70", ret, quests236(head), qbuf.clone(), done(true))
			freeQuests()
		}
	}
	require.Equal(t, "fd5680e2935f562bbfc8a3d547d6eaf79b871a85", hashResults(res...))
}
