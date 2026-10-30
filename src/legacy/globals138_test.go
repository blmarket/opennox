package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the builtins of the scripts of the flags of objects and the roams of
// monsters, the kinds of the edges of walls of lists, and the checks of the names of the sounds.
// The expected values are those of the original C code.

func TestScriptFlagsEdgesSounds(t *testing.T) {
	s := newTestServer(t)
	vm := newTestScript(t, s)
	edges := cmemmap(0x85B3FC, 28644, 60*64).restored(t)
	sounds := cvar(ctestvar_dword_5d4594_531648()).restored(t)
	name := cmemmap(0x5D4594, 534756, 8).restored(t)
	loaded := cmemmap(0x5D4594, 371700, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		clear(vm.objs)
		// The objects of the script (of their flags at 8 and 12, and their data at 748), or none.
		var objs testMems
		for i := 0; i < 3; i++ {
			o := newObject(t)
			// (Of words below the addresses of memory, not as refs of it by chance.)
			o.set32(8, []uint32{0, 2, 0x400, r.Uint32() & 0xFFFF}[r.IntN(4)])
			o.set32(12, []uint32{0, 0x80, 0x100, 0x180, r.Uint32() & 0xFFFF}[r.IntN(5)])
			ud := newCmem(t, 1336)
			o.setPtr(748, ud)
			vm.objs[10+i] = (*server.Object)(o.ptr(0))
			objs = append(objs, o, ud)
		}
		obj := int32([]int{0, 10, 11, 12, 13}[r.IntN(5)])
		var ret any
		switch r.IntN(5) {
		case 0, 1:
			// (Its result for no object is of its argument: of memory, of its address as this.)
			this := newCmem(t, 4)
			vm.stack = append(vm.stack[:0], int32(r.Uint32()), obj)
			if r.IntN(2) == 0 {
				ret = ctest_nox_script_builtin_516790(this.ptr(0))
			} else {
				ret = ctest_nox_script_builtin_516850(this.ptr(0))
			}
			var stack []any
			for _, v := range vm.stack {
				if v == this.addr(0) {
					stack = append(stack, "this")
				} else {
					stack = append(stack, v)
				}
			}
			ret = []any{ret, stack}
		case 2:
			vm.stack = append(vm.stack[:0], int32(r.Uint32()), obj, int32(r.Uint32()))
			ret = []any{ctest_nox_script_SetRoamFlag_515C40(int32(r.Uint32())), append([]int32(nil), vm.stack...)}
		case 3:
			// The edges (of their sizes at 52 and 53), and the list (of their values, edges at 8,
			// variations at 12, and nexts at 16) of the edges, or none.
			for i := 0; i < 64; i++ {
				edges.set8(60*i+52, uint8([]int{2, 3, 4, 5}[r.IntN(4)]))
				edges.set8(60*i+53, uint8([]int{2, 3, 4, 5}[r.IntN(4)]))
			}
			var head cmem
			for i, n := 0, r.IntN(4); i < n; i++ {
				e := newCmem(t, 20)
				e.set32(0, r.Uint32())
				e.set32(8, uint32(r.IntN(64)))
				e.set32(12, uint32(r.IntN(6)))
				e.setPtr(16, head)
				head = e
			}
			pos := newCmem(t, 8)
			pos.set32(0, uint32(r.IntN(48)))
			pos.set32(4, uint32(r.IntN(48)))
			var p unsafe.Pointer
			if head != nil {
				p = head.ptr(0)
			}
			ret = ctest_sub_411350(p, pos.ptr(0), int32(r.Uint32()))
		default:
			// The name (at 534756), and the sounds (of the names at 36 of their first fields, and
			// the nexts at 20), or none.
			copy(name, []string{"a\x00", "b\x00", "\x00"}[r.IntN(3)])
			sounds.set32(0, 0)
			if r.IntN(3) != 0 {
				e, d := newCmem(t, 24), newCmem(t, 40)
				copy(d[36:], []string{"a", "b"}[r.IntN(2)])
				e.setPtr(0, d)
				sounds.setPtr(0, e)
			}
			loaded.set32(0, r.Uint32())
			ret = []any{ctest_sub_41D650(), loaded.u32(0)}
		}
		res = append(res, ret, objs.words())
	}
	require.Equal(t, "1cecfa847c663792fdf90fa898c6d7153690b469", hashResults(res...))
}
