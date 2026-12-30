package legacy

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestMonsterDefFuncptrDescriptors(t *testing.T) {
	var def server.MonsterDef
	if got := unsafe.Offsetof(def.DieFunc228); got != 228 {
		t.Fatalf("MonsterDef.DieFunc228 offset = %d, want 228", got)
	}
	if got := unsafe.Offsetof(def.DeadFunc232); got != 232 {
		t.Fatalf("MonsterDef.DeadFunc232 offset = %d, want 232", got)
	}
	if got := unsafe.Offsetof(def.MeleeStrikeFunc236); got != 236 {
		t.Fatalf("MonsterDef.MeleeStrikeFunc236 offset = %d, want 236", got)
	}

	descs := []*server.MonsterDefFunc{
		monsterStrikeFuncOgre, monsterStrikeFuncScorpion, monsterStrikeFuncVileZombie,
		monsterStrikeFuncStoneGolem, monsterStrikeFuncMechGolem, monsterStrikeFuncWasp,
		monsterStrikeFuncSpider, monsterStrikeFuncSpittingSpider, monsterStrikeFuncGhost,
		monsterStrikeFuncBomber, monsterStrikeFuncDefault,
		monsterDeadFuncSub549D80, monsterDeadFuncSub549E00, monsterDeadFuncSub549E70,
		monsterDeadFuncSub549E90, monsterDeadFuncSub549FA0, monsterDeadFuncBomber,
		monsterDeadFuncSub54A250, monsterDeadFuncSub54A310, monsterDeadFuncSub54A750,
		monsterDeadFuncTroll,
		monsterDieFuncSub54A890, monsterDieFuncSub54A900, monsterDieFuncSub54A7D0,
		monsterDieFuncSub54A850, monsterDieFuncSub54A950,
	}
	seen := make(map[unsafe.Pointer]string)
	for _, d := range descs {
		p := unsafe.Pointer(d)
		if p == nil {
			t.Fatal("nil MonsterDefFunc descriptor")
		}
		if prev, ok := seen[p]; ok {
			t.Fatalf("duplicate descriptor %p for %s and %s", p, prev, d.Name())
		}
		seen[p] = d.Name()
	}
	if len(seen) != 26 {
		t.Fatalf("expected 26 unique MonsterDefFunc descriptors, got %d", len(seen))
	}

	def.DieFunc228 = monsterDieFuncSub54A890
	def.DeadFunc232 = monsterDeadFuncBomber
	def.MeleeStrikeFunc236 = monsterStrikeFuncDefault
	runtime.GC()
	if def.DieFunc228 != monsterDieFuncSub54A890 || def.DeadFunc232 != monsterDeadFuncBomber || def.MeleeStrikeFunc236 != monsterStrikeFuncDefault {
		t.Fatal("MonsterDef descriptor identity lost across GC")
	}
}
