package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the checks of the materials of items (of the modifier Material7, found
// once). The expected values are those of the original C code.

// setTestModifiers sets the modifiers of the type typ of the server to ones of the names (of their
// indices, in a list of the nexts at 136), until the end of the test: their descs.
func setTestModifiers(t testing.TB, s *server.Server, typ int, names ...string) []cmem {
	f := reflect.ValueOf(&s.Modif).Elem().FieldByName("types").Index(typ)
	v := reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem()
	old := v.Interface()
	t.Cleanup(func() { v.Set(reflect.ValueOf(old)) })
	var descs []cmem
	var head unsafe.Pointer
	for i := len(names) - 1; i >= 0; i-- {
		d := newCmem(t, 140)
		d.setPtr(0, newCstr(t, names[i]))
		d.set32(4, uint32(100+i))
		d.set32(136, uint32(uintptr(head)))
		head = d.ptr(0)
		descs = append([]cmem{d}, descs...)
	}
	v.Set(reflect.NewAt(f.Type().Elem(), head))
	return descs
}

func TestItemMaterial7(t *testing.T) {
	s := newTestServer(t)
	descs := setTestModifiers(t, s, 1, "Material1", "Material7", "Material8")
	// (The desc of the modifier, found once.)
	desc := cmemmap(0x5D4594, 251620, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		desc.set32(0, []uint32{0, 0, uint32(descs[0].addr(0)), 0x1234}[r.IntN(4)])
		// An item (of the classes 0x13001000 or not), of its init data at 692 (of a modifier at 4).
		a1 := newObject(t)
		a1.set32(8, []uint32{0, 0x1000, 0x1000000, 0x2000000, 0x10000000, 4, r.Uint32()}[r.IntN(7)])
		data := newCmem(t, 24)
		data.set32(4, []uint32{0, uint32(descs[1].addr(0)), uint32(descs[0].addr(0)), uint32(descs[2].addr(0)), 0x1234}[r.IntN(5)])
		a1.setPtr(692, data)
		mems := testMems{descs[0], descs[1], descs[2]}
		res = append(res, ctest_sub_4133D0((*nox_object_t)(a1.ptr(0))), mems.ref(desc.u32(0)))
	}
	require.Equal(t, "55b8a7fa879806710530169a500be713ef0a3fca", hashResults(res...))
}
