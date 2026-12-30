package legacy

import (
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	crypt "github.com/opennox/noxcrypt"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

// Unit tests of C functions of the loads of the messages of the day (of motd.txt), of the loads of
// the sound sets of the monsters (of a binfile of the key 5), of the reads and the writes of the
// voice sets of the NPCs (of the crypt file), and of the names of the NPCs (of their strings). The
// expected values are those of the original C code.

// testBytes243 is n random bytes.
func testBytes243(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

// testWord243 is a word of n bytes of the chars cs.
func testWord243(r *rand.Rand, n int, cs string) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = cs[r.IntN(len(cs))]
	}
	return string(b)
}

// testHandles243 is the handles of the files of the C code.
func testHandles243() map[unsafe.Pointer]bool {
	files.RLock()
	defer files.RUnlock()
	hs := make(map[unsafe.Pointer]bool, len(files.byHandle))
	for h := range files.byHandle {
		hs[h] = true
	}
	return hs
}

// testDropHandles243 drops the handles of the files of the C code that are not of before: of
// their count, and of the count of the files of them left open (closed then).
func testDropHandles243(before map[unsafe.Pointer]bool) (n, open int) {
	files.Lock()
	defer files.Unlock()
	for h, fp := range files.byHandle {
		if before[h] {
			continue
		}
		n++
		if _, err := fp.File.Stat(); !errors.Is(err, os.ErrClosed) {
			open++
			_ = fp.File.Close()
		}
		delete(files.byHandle, h)
	}
	return n, open
}

func TestMotdSoundSetsVoicesNames(t *testing.T) {
	// (Of the permissions of the files: root ignores them, which changes the results.)
	if os.Geteuid() == 0 {
		t.Skip("needs a non-root user: the test relies on a read-only file")
	}
	s := newTestServer(t)
	dir := t.TempDir()
	// The message of the day is of the current directory: of the one of the tests.
	t.Chdir(dir)
	// The crypt file of the tests (of none before them), restored after them.
	oldCrypt := cryptfile.Global()
	cryptfile.SetGlobal(nil)
	t.Cleanup(func() {
		cryptfile.Close()
		cryptfile.SetGlobal(oldCrypt)
	})
	// The message of the day (at dword_5d4594_826036) and its sizes (of 4 words at 826040).
	motd := cvar(ctestvar_dword_5d4594_826036()).restored(t)
	sizes := cmemmap(0x5D4594, 826040, 16).restored(t)
	// The sound sets (of the list at dword_5d4594_588120).
	head := cvar(ctestvar_dword_5d4594_588120()).restored(t)
	// The buffer of the names of the NPCs (of 200 bytes, up to 1563660).
	nbuf := cmemmap(0x5D4594, 1563460, 200).restored(t)
	// The fields of the sound sets (of the table of their names and offsets at 64704 of 0x587000,
	// not loaded for the tests: of the names of the fields of the sets, of their offsets 4 to 72,
	// ending in none).
	fields := []string{"ListenSound", "TauntSound", "ThreatenSound", "IdleSound", "EngageSound",
		"MeleeAttackInitSound", "MeleeAttackSound", "MeleeHitSound", "MeleeMissSound",
		"MissileAttackInitSound", "MissileAttackSound", "FleeSound", "RetreatSound", "SpellInitSound",
		"DieSound", "HurtSound", "RecognizeSound", "MoveSound"}
	ftab := cmemmap(0x587000, 64704, 8*(len(fields)+1)).restored(t)
	for i, f := range fields {
		ftab.setPtr(8*i, newCstr(t, f))
		ftab.set32(8*i+4, uint32(4+4*i))
	}
	ftab.set32(8*len(fields), 0)
	ftab.set32(8*len(fields)+4, 0)
	// The sound sets of the tests (of the voices of the NPCs and of the lists before the loads):
	// of empty names, of names of other cases, and of names of 255 and 300 bytes.
	setNames := []string{"Wolf", "wolf", "Bear", "", "Ogre_Lord", strings.Repeat("v", 255), strings.Repeat("w", 300), "END"}
	var sets []cmem
	for _, n := range setNames {
		m := newCmem(t, 84)
		m.setPtr(0, newCstr(t, n))
		for off := 4; off < 76; off += 4 {
			m.set32(off, uint32(len(sets)<<8|off))
		}
		sets = append(sets, m)
	}
	// link links the sound sets of the indexes is into the list of the head (of none of none).
	link := func(is []int) {
		head.set32(0, 0)
		for k := len(is) - 1; k >= 0; k-- {
			m := sets[is[k]]
			m.set32(76, head.u32(0))
			m.set32(80, uint32(0xF0+k))
			head.setPtr(0, m)
		}
	}
	// setRef is the index of the sound set at p (of -1 of none, of -2 of another).
	setRef := func(p uint32) int {
		if p == 0 {
			return -1
		}
		for i, m := range sets {
			if uint32(m.addr(0)) == p {
				return i
			}
		}
		return -2
	}
	// The types of the objects (of the names of the NPCs of no ID), and the strings of the names of
	// the NPCs (of some of their names, of none of the others).
	typeNames := []string{"Horvath", "Black_Bear", "a:b_c", "_", "Jandor", "Mor_dr:ed_"}
	setTestTypes(t, s, typeNames...)
	bases := []string{"Horvath", "Aldwyn", "Jandor", "BlackBear", "c", "ed", "Wolf", "Captain"}
	var ents []strman.Entry
	for i, b := range bases {
		switch i % 4 {
		case 3:
			// (None.)
		case 2:
			ents = append(ents, strman.Entry{ID: strman.ID("NPC:" + b)})
		default:
			ents = append(ents, strman.Entry{ID: strman.ID("NPC:" + b), Vals: []strman.Variant{{Str: "the " + b}}})
		}
	}
	ents = append(ents, strman.Entry{ID: "NPC:", Vals: []strman.Variant{{Str: "empty"}}})
	data, err := json.Marshal(map[string]any{"entries": ents})
	require.NoError(t, err)
	spath := filepath.Join(dir, "strings.json")
	require.NoError(t, os.WriteFile(spath, data, 0o644))
	require.NoError(t, s.Strings().ReadJSON(spath))
	// The object (of the voices and of the names of the NPCs), and its data of the monsters.
	obj := newObject(t)
	ud := newCmem(t, 600)
	// The crypt file of the voices, and the binfile of the sound sets.
	cpath := filepath.Join(dir, "voice")
	bpath := filepath.Join(dir, "soundset.bin")
	bstr := newCstr(t, bpath)
	mstr := newCstr(t, filepath.Join(dir, "none.bin"))
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		switch seed % 4 {
		case 0:
			// The loads of the messages of the day: of motd.txt, of MOTD.TXT (of the lookups of
			// other cases) or of none, of up to 300 bytes or of more than 4096, of the sizes of the
			// indexes 0 to 3.
			_ = os.Remove("motd.txt")
			_ = os.Remove("MOTD.TXT")
			n := []int{0, 1, 2, 100, r.IntN(300), 4096 + r.IntN(100)}[r.IntN(6)]
			body := testBytes243(r, n)
			kind := r.IntN(5)
			switch kind {
			case 0:
			case 1:
				require.NoError(t, os.WriteFile("MOTD.TXT", body, 0o644))
			default:
				require.NoError(t, os.WriteFile("motd.txt", body, 0o644))
			}
			for off := 0; off < 16; off += 4 {
				sizes.set32(off, []uint32{0, 0xFFFFFFFF, r.Uint32()}[r.IntN(3)])
			}
			motd.set32(0, []uint32{0, 0x1234, r.Uint32() & 0xFFFF}[r.IntN(3)])
			a1 := int32(r.IntN(4))
			before := testHandles243()
			ret := ctest_nox_motd_4463E0(a1)
			hn, hopen := testDropHandles243(before)
			res = append(res, "motd", kind, n, a1, ret, sizes.clone(), motd.u32(0) != 0, hn, hopen)
			if p := motd.u32(0); p != 0 {
				sz := int(sizes.u32(4 * int(a1)))
				res = append(res, cmemAt(unsafe.Pointer(uintptr(p)), sz).clone())
				ctestFree(unsafe.Pointer(uintptr(p)))
			}
			motd.set32(0, 0)
		case 1:
			// The loads of the sound sets: of up to 4 sets (of names of the words of the tests, of
			// "END" too), of up to 5 fields each (of the names of the table, of unknown or of other
			// cases in some) of sounds (of their names, of unknown or of other cases in some), and
			// of their ends ("END", or else "end", or the end of the file), of comments and of
			// spaces between the words; of the data of the key 5 (of whole blocks of 8 bytes, and
			// of bytes past them in some, or cut in some), of a file of no writes (of its opens to
			// read only) in some, or of no file. Of the list before of up to 3 sets.
			var words []string
			for k := r.IntN(5); k > 0; k-- {
				words = append(words, []string{"Wolf", "END", "end", testWord243(r, 1+r.IntN(40), "aZ_09:"), testWord243(r, 1+r.IntN(5), "ab")}[r.IntN(5)])
				for j := r.IntN(6); j > 0; j-- {
					f := fields[r.IntN(len(fields))]
					switch r.IntN(30) {
					case 0:
						f = "Bogus"
					case 1:
						f = strings.ToLower(f)
					case 2:
						f = "END"
					}
					snd := sound.ID(1 + r.IntN(1022)).String()
					switch r.IntN(6) {
					case 0:
						snd = "NoSuchSound"
					case 1:
						snd = strings.ToUpper(snd)
					case 2:
						snd = "NULL"
					}
					words = append(words, f, snd)
				}
				switch r.IntN(10) {
				case 0:
				case 1:
					words = append(words, "end")
				default:
					words = append(words, "END")
				}
			}
			var b []byte
			for _, w := range words {
				if r.IntN(40) == 0 {
					// (Of the skips of a byte after them, and of the bytes of new lines.)
					b = append(b, []string{"// ", "//\n\n "}[r.IntN(2)]...)
				}
				b = append(b, w...)
				b = append(b, []string{" ", "\n", "\t", "\r\n", "  \n "}[r.IntN(5)]...)
			}
			if len(b) > 0 && r.IntN(5) == 0 {
				// (The last word at the end of the file, of no space after it.)
				b = b[:len(b)-1]
			}
			for len(b)%crypt.Block != 0 {
				b = append(b, []byte{' ', '\n', ' '}[r.IntN(3)])
			}
			raw := append([]byte(nil), b...)
			require.NoError(t, crypt.Encode(raw, 5))
			switch r.IntN(6) {
			case 0:
				raw = append(raw, testBytes243(r, 1+r.IntN(7))...)
			case 1:
				raw = raw[:r.IntN(len(raw)+1)]
			}
			// (The file of no writes is of the seeds 1 of 32, of no draws of the rand: the other
			// seeds are as before it.)
			ro := seed%32 == 1
			_ = os.Remove(bpath)
			require.NoError(t, os.WriteFile(bpath, raw, 0o644))
			if ro {
				require.NoError(t, os.Chmod(bpath, 0o444))
			}
			var before []int
			for k := r.IntN(4); k > 0; k-- {
				before = append(before, r.IntN(len(sets)))
			}
			// (Of no set twice.)
			seen := make(map[int]bool)
			uniq := before[:0]
			for _, i := range before {
				if !seen[i] {
					seen[i] = true
					uniq = append(uniq, i)
				}
			}
			link(uniq)
			str := bstr
			if r.IntN(10) == 0 {
				str = mstr
			}
			hs := testHandles243()
			ret := ctest_nox_xxx_parseSoundSetBin_424170(str.ptr(0))
			hn, hopen := testDropHandles243(hs)
			res = append(res, "sets", words, len(raw), ro, ret, hn, hopen)
			// The sets loaded (of the list before them, of the sets of the tests).
			var news []unsafe.Pointer
			p := head.u32(0)
			for ; p != 0 && setRef(p) == -2; p = cmemAt(unsafe.Pointer(uintptr(p)), 84).u32(76) {
				m := cmemAt(unsafe.Pointer(uintptr(p)), 84)
				res = append(res, GoStringP(unsafe.Pointer(uintptr(m.u32(0)))), m[4:76].clone(), m.u32(80))
				news = append(news, unsafe.Pointer(uintptr(p)))
			}
			res = append(res, setRef(p))
			for _, i := range uniq {
				res = append(res, sets[i][:76].clone()[4:], setRef(sets[i].u32(76)), sets[i].u32(80))
			}
			for _, p := range news {
				ctestFree(unsafe.Pointer(uintptr(cmemAt(p, 84).u32(0))))
				ctestFree(p)
			}
			head.set32(0, 0)
		case 2:
			// The reads and the writes of the voice sets of the NPCs: of an object (of the class of
			// the monsters or not) or of none, of a set (of the sets of the tests) or of none; of
			// the data of the reads of a size of a byte and of a name of the sets (of other cases in
			// some) or not, of zeroes in some; and of the writes that fail in some.
			read := r.IntN(2) == 0
			var is []int
			if r.IntN(6) != 0 {
				is = r.Perm(len(sets))[:1+r.IntN(len(sets))]
			}
			link(is)
			obj.set32(8, []uint32{2, 2, 0, 1, 3, 0xFFFFFFFD, r.Uint32()}[r.IntN(7)])
			obj.setPtr(748, ud)
			var cur cmem
			if r.IntN(4) != 0 {
				cur = sets[r.IntN(len(sets))]
			}
			ud.setPtr(488, cur)
			a1 := obj.addr(0)
			if r.IntN(6) == 0 {
				a1 = 0
			}
			var data []byte
			if read {
				var name []byte
				switch r.IntN(4) {
				case 0, 1:
					name = []byte(setNames[r.IntN(len(setNames))])
					if len(name) > 255 {
						name = name[:255]
					}
				case 2:
					name = []byte(testWord243(r, r.IntN(8), "wWv"))
				default:
					name = testBytes243(r, []int{0, 1, 255, r.IntN(256)}[r.IntN(4)])
				}
				if len(name) > 0 && r.IntN(6) == 0 {
					name[r.IntN(len(name))] = 0
				}
				data = append([]byte{byte(len(name))}, name...)
				data = append(data, testBytes243(r, r.IntN(4))...)
				require.NoError(t, os.WriteFile(cpath, data, 0o644))
				require.NoError(t, cryptfile.OpenGlobal(cpath, cryptfile.ReadOnly, -1))
			} else {
				require.NoError(t, cryptfile.OpenGlobal(cpath, cryptfile.WriteOnly, -1))
			}
			fail := !read && r.IntN(5) == 0
			if fail {
				// (Of the writes of a file closed.)
				require.NoError(t, cryptfile.Global().File.File.File.Close())
			}
			ret := ctest_nox_xxx_readNPCVoiceSet_52AD10(a1)
			var out any
			if read {
				off, err := cryptfile.Global().File.Seek(0, io.SeekCurrent)
				require.NoError(t, err)
				out = off
				cryptfile.Close()
			} else {
				cryptfile.Close()
				b, err := os.ReadFile(cpath)
				require.NoError(t, err)
				out = b
			}
			res = append(res, "voice", read, fail, data, a1 != 0, obj.u32(8), ret, setRef(ud.u32(488)), out)
			head.set32(0, 0)
		case 3:
			// The names of the NPCs: of the IDs of the objects (of words of letters, '_', ':', 1 and
			// bytes of 128 and above, of a name of the strings with '_' and words before it, of a
			// name of the types, or empty, of up to 150 bytes), or of none (of the names of the
			// types), of a buffer of random bytes.
			for i := range nbuf {
				nbuf[i] = byte(r.Uint32())
			}
			var id string
			switch r.IntN(4) {
			case 0:
				id = testWord243(r, r.IntN(151), "aB_:\x80\xff_x\x01")
			case 1:
				base := bases[r.IntN(len(bases))]
				var sb strings.Builder
				for k := r.IntN(3); k > 0; k-- {
					sb.WriteString(testWord243(r, r.IntN(6), "ab_"))
					sb.WriteByte(':')
				}
				for i := 0; i < len(base); i++ {
					for r.IntN(4) == 0 {
						sb.WriteByte('_')
					}
					c := base[i]
					if r.IntN(5) == 0 {
						c ^= 0x20
					}
					sb.WriteByte(c)
				}
				if r.IntN(3) == 0 {
					sb.WriteByte('_')
				}
				id = sb.String()
			case 2:
				id = typeNames[r.IntN(len(typeNames))]
			}
			if len(id) > 150 {
				id = id[:150]
			}
			obj.set16(4, uint16(1+r.IntN(len(typeNames))))
			if r.IntN(3) == 0 {
				obj.set32(0, 0)
			} else {
				obj.setPtr(0, newCstr(t, id))
			}
			ret := ctest_sub_4E39F0_obj_db((*nox_object_t)(obj.ptr(0)))
			res = append(res, "name", id, obj.u32(0) == 0, obj.u16(4), GoWStringP(ret), nbuf.clone())
		}
	}
	require.Equal(t, "8ab6dccdb7b3d40b3c78cc122233fc2701267ae8", hashResults(res...))
}
