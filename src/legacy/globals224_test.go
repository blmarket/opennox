package legacy

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/client/audio/ail"
	"github.com/opennox/opennox/v1/client/audio/dialog"
	"github.com/opennox/opennox/v1/common/interp"
)

// Unit tests of C functions of the loads of the images of the inventory, the plays of the
// dialogs of the briefings at the ends of their fades, and the plays of the samples of the
// dialogs of the options. The expected values are those of the original C code.

func TestInventoryImagesBriefingOptionsDialogs(t *testing.T) {
	s := newTestServer(t)
	sm := s.Strings()
	path := filepath.Join(t.TempDir(), "strings.json")
	// The blocks of the tests (of the images, of the handles of the first 4, and of the
	// animations, of the last 4).
	var blocks testMems
	var imgs []*noxrender.Image
	for i := 0; i < 8; i++ {
		b := newCmem(t, 8)
		blocks = append(blocks, b)
		if i < 4 {
			img := &noxrender.Image{}
			f := reflect.ValueOf(img).Elem().FieldByName("h")
			*(*noxrender.ImageHandle)(unsafe.Pointer(f.UnsafeAddr())) = noxrender.ImageHandle(b.ptr(0))
			imgs = append(imgs, img)
		}
	}
	// The loads of the images and the animations (of a random one of the blocks, or none), of
	// the names loaded.
	var (
		calls []any
		r     *rand.Rand
	)
	oldImg, oldAnim, oldDialogs := Nox_xxx_gLoadImg, Nox_xxx_gLoadAnim, Dialogs
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "image", name)
		if i := r.IntN(len(imgs) + 1); i < len(imgs) {
			return imgs[i]
		}
		return nil
	}
	Nox_xxx_gLoadAnim = func(name string) *ImageRef {
		calls = append(calls, "anim", name)
		if i := r.IntN(5); i < 4 {
			return AsImageRefP(blocks[4+i].ptr(0))
		}
		return nil
	}
	t.Cleanup(func() { Nox_xxx_gLoadImg, Nox_xxx_gLoadAnim, Dialogs = oldImg, oldAnim, oldDialogs })
	// The dialogs (new ones, of each seed, of their state in Go memory, of the strings of the
	// server).
	var (
		enabled, state, flag, fallback, inited, w830860 uint32
		drv                                             ail.Driver
		tgs                                             [4]interp.TimerGroup
	)
	newDialog := func() *dialog.Dialog {
		return dialog.NewDialog("dialog", &enabled, &state, &flag, &fallback, &inited, &drv, &w830860,
			func() *strman.StringManager { return sm }, &tgs[0], &tgs[1], &tgs[2], &tgs[3],
			func() string { return "" }, nil, nil, nil, nil, func(uint32) {}, func() uint32 { return 0 })
	}
	// The images of the inventory (at 1049908 to 1050004, of the memory around them) and those
	// of the C globals (at 1049976, 1049992 and 1049996, and the animation at 1050008).
	invImgs := cmemmap(0x5D4594, 1049904, 1050012-1049904).restored(t)
	journalLit := cvar(ctestvar_dword_5d4594_1049976()).restored(t)
	stats := cvar(ctestvar_dword_5d4594_1049992()).restored(t)
	statsLit := cvar(ctestvar_dword_5d4594_1049996()).restored(t)
	lives := cvar(ctestvar_dword_5d4594_1050008()).restored(t)
	// The briefings: the flag of their dialogs (831224), the dialog (831240), the flags of its
	// start (831244) and of the end of the fade (at 831248).
	brief := cvar(ctestvar_dword_5d4594_831224()).restored(t)
	briefFile := cvar(ctestvar_dword_5d4594_831240()).restored(t)
	briefStarted := cvar(ctestvar_dword_5d4594_831244()).restored(t)
	briefFaded := cmemmap(0x5D4594, 831248, 4).restored(t)
	// The samples of the dialogs of the options: the index of the next one (at 1309744), and the
	// table of the names of their strings (of 3 at 172892 of 0x587000, of the entry before them
	// and those after them too, of the indexes that wrap around).
	sample := cmemmap(0x5D4594, 1309744, 4).restored(t)
	names := cmemmap(0x587000, 172888, 4*7).restored(t)
	// The names of the files of the dialogs and of the strings (of the tests).
	var files testMems
	for _, f := range []string{"", "brief0.wav", "Brief1.WAV", "dir\\brief2.wav"} {
		files = append(files, newCstr(t, f))
	}
	ids := []string{"", "Opt0", "OPT1", "opt2", "Opt3", "Opt4", "Opt5", "Other.c:Opt6", "Options.c:Opt7"}
	var strs testMems
	for _, id := range ids {
		strs = append(strs, newCstr(t, id))
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r = newTestRand(seed)
		calls = calls[:0]
		// The dialog (enabled or not, of a dialog to play or a stream, or none).
		enabled = []uint32{0, 1, 1, r.Uint32()}[r.IntN(4)]
		d := newDialog()
		Dialogs = d
		switch r.IntN(4) {
		case 0:
			d.PlayFile("pre.wav", r.IntN(101))
		case 1:
			d.SetStream(ail.Stream(1 + r.IntN(3)))
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			for i := range invImgs {
				invImgs[i] = uint8(r.Uint32())
			}
			for _, m := range []cmem{journalLit, stats, statsLit, lives} {
				m.set32(0, r.Uint32())
			}
			v := ctest_nox_xxx_inventoryLoadImages_467050()
			var words []any
			for off := 0; off < len(invImgs); off += 4 {
				words = append(words, exactRef(blocks, invImgs.u32(off)))
			}
			ret = []any{exactRef(blocks, uint32(uintptr(v))), words, exactRef(blocks, journalLit.u32(0)),
				exactRef(blocks, stats.u32(0)), exactRef(blocks, statsLit.u32(0)), exactRef(blocks, lives.u32(0))}
		case 1:
			// The flag of the dialogs (of none, of the low byte of none too), the dialog (of
			// none, or a name).
			brief.set32(0, []uint32{0, 0, 1, 2, 0x100, 0x80000000, r.Uint32()}[r.IntN(7)])
			briefFile.set32(0, 0)
			if r.IntN(5) != 0 {
				briefFile.set32(0, uint32(files[r.IntN(len(files))].addr(0)))
			}
			briefStarted.set32(0, r.Uint32())
			briefFaded.set32(0, r.Uint32())
			v := ctest_nox_xxx_playGMCAPsmth_44E3E0()
			ret = []any{v, brief.u32(0), exactRef(files, briefFile.u32(0)), briefStarted.u32(0), briefFaded.u32(0)}
		default:
			// The strings (of the file of the C code, of its IDs of any case, of none or of no
			// values, of no dialogs, or of another file).
			var ents []strman.Entry
			for i, id := range ids {
				name := id
				if !strings.Contains(id, ":") {
					name = []string{"Options.c:", "OPTIONS.C:", "options.c:", "Other.c:", "Options.cc:"}[r.IntN(5)] + id
				}
				if r.IntN(3) == 0 {
					name = strings.ToUpper(name)
				}
				switch r.IntN(6) {
				case 0:
				case 1:
					ents = append(ents, strman.Entry{ID: strman.ID(name)})
				case 2:
					ents = append(ents, strman.Entry{ID: strman.ID(name), Vals: []strman.Variant{{Str: "text"}}})
				default:
					ents = append(ents, strman.Entry{ID: strman.ID(name), Vals: []strman.Variant{
						{Str: "text", Str2: []string{"opt.wav", "sample" + string(rune('0'+i)) + ".wav"}[r.IntN(2)]}}})
				}
			}
			data, err := json.Marshal(map[string]any{"entries": ents})
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(path, data, 0o644))
			require.NoError(t, sm.ReadJSON(path))
			// The names of the table (of none, or of the IDs).
			for off := 0; off < len(names); off += 4 {
				names.set32(off, 0)
				if r.IntN(8) != 0 {
					names.set32(off, uint32(strs[r.IntN(len(strs))].addr(0)))
				}
			}
			// The index (of the entries -1 to 5, of the words that wrap around to them).
			k := []int32{0, 1, 2, 0, 1, 2, -1, 3, 4, 5}[r.IntN(10)]
			sample.set32(0, uint32(k)&0x3FFFFFFF|uint32(r.IntN(4))<<30)
			if r.IntN(4) == 0 {
				sample.set32(0, uint32(k)&0x3FFFFFFF)
			}
			before := sample.u32(0)
			ctest_sub_4AA650()
			ret = []any{before, sample.u32(0)}
		}
		res = append(res, ret, append([]any(nil), calls...), d.GoString())
	}
	require.Equal(t, "55ce69fde8db9190cf94708622e0aa70a65de1a1", hashResults(res...))
}
