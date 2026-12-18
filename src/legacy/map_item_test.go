package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestMapItemLayout(t *testing.T) {
	var r rewardMarkerInit
	var w mapWeaponUse
	if unsafe.Offsetof(r.Spells) != 8 || unsafe.Offsetof(r.Abilities) != 145 || unsafe.Offsetof(r.Guides) != 151 || unsafe.Offsetof(r.Field192) != 192 || unsafe.Offsetof(r.Field196) != 196 || unsafe.Offsetof(r.Field212) != 212 || unsafe.Offsetof(r.Flags) != 216 {
		t.Fatal("reward layout changed")
	}
	if unsafe.Offsetof(w.Current) != 108 || unsafe.Offsetof(w.Limit) != 109 || unsafe.Offsetof(w.Value) != 112 || unsafe.Sizeof(mapAmmoUse{}) != 3 || unsafe.Offsetof(mapItemUpdate{}.Field4) != 4 || unsafe.Offsetof(server.Modifier{}.Durability52) != 52 {
		t.Fatal("item layout changed")
	}
	if unsafe.Offsetof(server.MonsterGenUpdateData{}.Field80) != 80 || unsafe.Offsetof(server.MonsterGenUpdateData{}.Frame88) != 88 || unsafe.Offsetof(server.MonsterGenUpdateData{}.Field92) != 92 {
		t.Fatal("generator layout changed")
	}
}
func TestMapItemRestore(t *testing.T) {
	for _, tc := range []struct {
		cur, limit        byte
		val               int32
		restricted, valid bool
	}{
		{5, 5, 100, true, true}, {6, 5, 99, true, false}, {4, 6, 99, true, false}, {1, 5, -1, true, false}, {3, 5, 101, true, false}, {6, 7, -1, false, true},
	} {
		w := mapWeaponUse{Current: 2, Limit: 5, Value: 100}
		w.restore(tc.cur, tc.limit, tc.val, tc.restricted)
		want := mapWeaponUse{Limit: 5}
		if tc.valid {
			want.Current, want.Limit, want.Value = tc.cur, tc.limit, tc.val
		}
		if w != want {
			t.Errorf("%+v produced %d %d %d", tc, w.Current, w.Limit, w.Value)
		}
	}
}
func TestRewardFlag(t *testing.T) {
	var r rewardMarkerInit
	for _, flags := range [][]byte{r.Spells[:], r.Abilities[:], r.Guides[:]} {
		for _, idx := range []int{-1, 0, len(flags), len(flags) - 1, 1} {
			if got := setRewardFlag(flags, idx); got != (idx > 0 && idx < len(flags)) {
				t.Errorf("index %d of %d returned %t", idx, len(flags), got)
			}
		}
		if flags[0] != 0 || flags[1] != 1 || flags[len(flags)-1] != 1 {
			t.Fatal("reward flags crossed a field boundary")
		}
	}
}
func TestGeneratorScript(t *testing.T) {
	var data server.ObjectEditData
	if generatorScript(nil, 15) != nil {
		t.Fatal("missing script data")
	}
	for i := 15; i < 19; i++ {
		if generatorScript(&data, i) != &data.Handlers[i][0] || generatorScript(&data, i) != &(*[2432]byte)(unsafe.Pointer(&data))[128*i] {
			t.Errorf("handler %d", i)
		}
	}
}
