package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the builtins of the scripts of the quests (of the journal, by the
// strings of the scripts). The expected values are those of the original C code.

// setTestScriptStrings sets the strings of the script of the server, until the end of the test.
func setTestScriptStrings(t testing.TB, s *server.Server, strs ...string) {
	f := reflect.ValueOf(&s.NoxScriptVM).Elem().FieldByName("vm").FieldByName("strings")
	v := reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem()
	old := v.Interface()
	t.Cleanup(func() { v.Set(reflect.ValueOf(old)) })
	v.Set(reflect.ValueOf(append([]string(nil), strs...)))
}

func TestScriptQuests(t *testing.T) {
	s := newTestServer(t)
	vm := newTestScript(t, s)
	head := cvar(ctestvar_dword_5d4594_1570272()).restored(t)
	buf := cmemmap(0x5D4594, 1570140, 132).restored(t)
	mapName := cmemmap(0x5D4594, 1570008, 132).restored(t)
	sep := cmemmap(0x587000, 217952, 2).restored(t)
	sep2 := cmemmap(0x587000, 217960, 2).restored(t)
	sep.set8(0, ':')
	sep.set8(1, 0)
	sep2.set8(0, ':')
	sep2.set8(1, 0)
	for i := range mapName {
		mapName[i] = 0
	}
	copy(mapName, "Estate")
	strs := []string{"Estate:Key", "estate:keyring", "Estate:Door", "Other:Key", "Key", "Door", "*:*", "Estate:*",
		"*Key", "Nothing"}
	setTestScriptStrings(t, s, strs...)
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		for i := range buf {
			buf[i] = 0xEE
		}
		head.set32(0, 0)
		q := &journalQuests{ids: make(map[uint32]int)}
		for k := 0; k < 1+r.IntN(12); k++ {
			// (Of the strings of the script, of their ids, and the values, below them.)
			vm.stack = append(vm.stack[:0], int32([]uint32{0, 1, 7, r.Uint32()}[r.IntN(4)]), int32(r.IntN(len(strs))))
			var ret any
			switch r.IntN(4) {
			case 0:
				ret = ctest_nox_script_SetQuestInt_514BE0()
			case 1:
				ret = ctest_nox_script_SetQuestFloat_514C10()
			case 2:
				ret = ctest_nox_script_GetQuestInt_514C40()
			default:
				ret = ctest_nox_script_ResetQuestStatus_514C90()
			}
			res = append(res, ret, append([]int32(nil), vm.stack...), q.list(head), buf.clone())
			// (Of no ids of the freed quests: their addresses are of the next ones, by the allocs.)
			live := map[uint32]bool{}
			for p := head.u32(0); p != 0; p = cmemAt(unsafe.Pointer(uintptr(p)), 148).u32(140) {
				live[p] = true
			}
			for p := range q.ids {
				if !live[p] {
					delete(q.ids, p)
				}
			}
		}
		for head.u32(0) != 0 {
			p := head.u32(0)
			ctest_sub_500790(unsafe.Pointer(uintptr(p)))
		}
	}
	vm.stack = vm.stack[:0]
	require.Equal(t, "a0f1b0c6df320ce969c355a2bd8b6093cd8137cd", hashResults(res...))
}
