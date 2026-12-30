package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/funcptr"
	"github.com/opennox/opennox/v1/server"
)

// A callback for the tests: it records its arguments.
var (
	ctest_cb_a int32
	ctest_cb_b int32
	ctest_draw_cb_p = client.NewDrawFunc("ctest_draw_cb", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		ctest_cb_a = int32(uintptr(vp.C()))
		ctest_cb_b = int32(uintptr(dr.C()))
		return 0
	})
	ctest_draw_noop_p = client.NewDrawFunc("ctest_draw_noop", func(_ *noxrender.Viewport, _ *client.Drawable) int {
		return 0
	})
	ctest_particle_cb_p = funcptr.New("ctest_particle_cb", func(part unsafe.Pointer) {
		ctest_cb_a = int32(uintptr(part))
		ctest_cb_b = 0
	})
)

// A callback of 6 arguments for the tests: it logs them (with the two ints at a6), and changes the
// first int at a6.
var (
	ctest_cb6_log [64][7]int32
	ctest_cb6_n   int
	ctest_cb6_p   = server.NewModifDefend("ctest_cb6", func(m *server.ModifierEff, a2, a3, a4, a5 uintptr, a6p unsafe.Pointer) {
		a6 := unsafe.Slice((*int32)(a6p), 2)
		if ctest_cb6_n < 64 {
			ctest_cb6_log[ctest_cb6_n] = [7]int32{
				int32(uintptr(m.C())),
				int32(a2),
				int32(a3),
				int32(a4),
				int32(a5),
				a6[0],
				a6[1],
			}
		}
		ctest_cb6_n++
		a6[0] = a6[0]*3 + a6[1] + int32(ctest_cb6_n)
	})
)

// Calls of legacy functions for the unit tests.

func ctestCliCanTalkMB(s *uint16) int {
	return int(nox_xxx_cliCanTalkMB_4100F0((*int16)(unsafe.Pointer(s))))
}

func ctestWallSecretNext(p *int32) int32 {
	return nox_xxx_wallSecretNext_410790(p)
}

func ctestSub4113A0(a *[2]int32, a2 int32) int {
	return int(sub_4113A0(&a[0], a2))
}

func ctestModifNext(p *obj_412ae0_t) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_modifNext_4133C0(p))
}

// ctestMemfile calls a thing section reader on data, and returns its result and the
// offset it stopped at.
func ctestMemfile(fnc func(f *nox_memfile) int32, data []byte) (int, int) {
	var f nox_memfile
	if len(data) > 0 {
		f.data = (*int8)(unsafe.Pointer(&data[0]))
	}
	f.size = int32(len(data))
	f.cur = 0
	f.end = int32(len(data))
	res := int(fnc(&f))
	return res, int(f.cur)
}

func ctestThingReadFLOR(data []byte) (int, int) {
	return ctestMemfile(nox_thing_read_FLOR_414DB0, data)
}

func ctestThingSkipSpells(data []byte) (int, int) {
	return ctestMemfile(nox_thing_skip_spells_415100, data)
}

func ctestThingReadImage(data []byte) (int, int) {
	return ctestMemfile(nox_thing_read_image_415240, data)
}

func ctestThingReadAbility(data []byte) (int, int) {
	return ctestMemfile(nox_thing_read_ability_415320, data)
}

type ctestObj412ae0 = obj_412ae0_t

// ctestMemfileAt makes a memfile of data (or nil) at the offset off.
func ctestMemfileAt(data []byte, off int) *nox_memfile {
	f := alloc.AllocPinnedT[nox_memfile]()
	if len(data) > 0 {
		f.data = (*int8)(unsafe.Pointer(&data[0]))
		f.size = int32(len(data))
		f.cur = int32(off)
		f.end = int32(len(data))
	}
	return f
}

// ctestMemfileDone frees f and returns its offset.
func ctestMemfileDone(f *nox_memfile) int {
	off := int(f.cur)
	alloc.FreePinned(unsafe.Pointer(f))
	return off
}

// ctestMemfileReadInts reads a value of each size and sign at off, and returns them and the
// offsets after each.
func ctestMemfileReadInts(data []byte, off int) ([6]int64, [6]int) {
	var v [6]int64
	var o [6]int
	f := ctestMemfileAt(data, off)
	v[0] = int64(nox_memfile_read_i8(f))
	o[0] = int(f.cur)
	v[1] = int64(nox_memfile_read_u8(f))
	o[1] = int(f.cur)
	v[2] = int64(nox_memfile_read_i16(f))
	o[2] = int(f.cur)
	v[3] = int64(nox_memfile_read_u16(f))
	o[3] = int(f.cur)
	v[4] = int64(nox_memfile_read_i32(f))
	o[4] = int(f.cur)
	v[5] = int64(nox_memfile_read_u32(f))
	o[5] = ctestMemfileDone(f)
	return v, o
}

func ctestMemfileSkip(data []byte, off, n int) int {
	f := ctestMemfileAt(data, off)
	nox_memfile_skip(f, int32(n))
	return ctestMemfileDone(f)
}

// ctestMemfileRead reads cnt items of sz bytes at off into dst, and returns the
// result and the offset after.
func ctestMemfileRead(dst []byte, sz uint32, cnt int32, data []byte, off int) (int, int) {
	f := ctestMemfileAt(data, off)
	r := int(nox_memfile_read(unsafe.Pointer(&dst[0]), sz, cnt, f))
	return r, ctestMemfileDone(f)
}

func ctestMemfileRead64Align(dst []byte, sz, cnt int32, data []byte, off int) (int, int) {
	f := ctestMemfileAt(data, off)
	r := int(nox_memfile_read64align_40AD60((*int8)(unsafe.Pointer(&dst[0])), sz, cnt, f))
	return r, ctestMemfileDone(f)
}

func ctestDrawCallback() unsafe.Pointer {
	return unsafe.Pointer(ctest_draw_cb_p)
}

func ctestDrawNoop() unsafe.Pointer {
	return unsafe.Pointer(ctest_draw_noop_p)
}

func ctestParticleCallback() unsafe.Pointer {
	return unsafe.Pointer(ctest_particle_cb_p)
}

func ctestCallbackArgs() (int32, int32) {
	a, b := ctest_cb_a, ctest_cb_b
	ctest_cb_a, ctest_cb_b = 0, 0
	return a, b
}

// ctestCallback6 is a callback function of 6 arguments that logs them (with the two ints at its
// last one), and changes the first int at its last one. ctestCallback6Log returns and resets the
// log.
func ctestCallback6() unsafe.Pointer {
	return unsafe.Pointer(ctest_cb6_p)
}

func ctestCallback6Log() [][7]int32 {
	n := ctest_cb6_n
	ctest_cb6_n = 0
	res := make([][7]int32, min(n, 64))
	copy(res, ctest_cb6_log[:len(res)])
	return res
}

// Offsets of fields of nox_object_t.
var (
	ctestObjectSize       = int(unsafe.Sizeof(nox_object_t{}))
	ctestObjectNetCode    = int(unsafe.Offsetof(nox_object_t{}.net_code))
	ctestObjectTypInd     = int(unsafe.Offsetof(nox_object_t{}.typ_ind))
	ctestObjectInitData   = int(unsafe.Offsetof(nox_object_t{}.init_data))
	ctestObjectHealthData = int(unsafe.Offsetof(nox_object_t{}.health_data))
	ctestObjectUseData    = int(unsafe.Offsetof(nox_object_t{}.use_data))
	ctestObjectNext       = int(unsafe.Offsetof(nox_object_t{}.object_next))
	ctestObjectPrev       = int(unsafe.Offsetof(nox_object_t{}.object_prev))
)

// ctestCalloc allocates n zeroed pinned Go bytes for legacy code to free, and ctestFree releases them.
func ctestCalloc(n int) unsafe.Pointer {
	return alloc.AllocPinned(1, uintptr(n))
}

func ctestFree(p unsafe.Pointer) {
	alloc.FreePinned(p)
}

// Sizes of legacy structs.
var (
	ctestWindowSize   = int(unsafe.Sizeof(nox_window{}))
	ctestDrawableSize = int(unsafe.Sizeof(nox_drawable{}))
	ctestPlayerSize   = int(unsafe.Sizeof(nox_playerInfo{}))
	ctestRoomSize     = int(unsafe.Sizeof(nox_mapgen_room_t{}))
	ctestDecorSize    = int(unsafe.Sizeof(nox_mapgen_decor_t{}))
	ctestWndDataSize  = int(unsafe.Sizeof(nox_window_data{}))
	ctestTeamMembers  = int(unsafe.Offsetof(nox_player_team_t{}.members))
)

// ctestStaticDraws are the draw functions of static sprites.
func ctestStaticDraws() (unsafe.Pointer, unsafe.Pointer) {
	return unsafe.Pointer(drawFuncStatic), unsafe.Pointer(drawFuncStaticRandom)
}
