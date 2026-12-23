package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

func TestQuestRecordOffsets(t *testing.T) {
	var gen server.MonsterGenUpdateData
	limits := (*generatorLimits)(unsafe.Pointer(&gen.Field80))
	b := unsafe.Slice((*byte)(unsafe.Pointer(&gen)), unsafe.Sizeof(gen))
	for i := 0; i < 3; i++ {
		if unsafe.Pointer(&gen.Field0[4*i]) != unsafe.Pointer(&b[16*i]) || &limits.Difficulty[i] != &b[83+i] {
			t.Fatal("generator stage", i)
		}
	}
	if &limits.MaxActive != &b[87] || unsafe.Offsetof(rewardMarkerInit{}.Flags) != 216 || unsafe.Offsetof(elevatorState{}.State) != 16 || unsafe.Offsetof(elevatorShaftState{}.Elevator) != 4 {
		t.Fatal("quest object layout")
	}
	var mon server.MonsterUpdateData
	if unsafe.Offsetof(mon.Field98) != 392 || unsafe.Offsetof(mon.Field282_1) != 1129 || unsafe.Offsetof(mon.ObjectRefs) != 1132 || unsafe.Sizeof(mon.ObjectRefs) != 64 || unsafe.Offsetof(mon.CurrentEnemy) != 1196 || unsafe.Offsetof(mon.Field300) != 1200 || unsafe.Offsetof(mon.Field304) != 1216 || unsafe.Offsetof(mon.StatusFlags) != 1440 || unsafe.Offsetof(mon.Field535) != 2140 || unsafe.Offsetof(mon.Field543_0) != 2172 {
		t.Fatal("monster save references")
	}
	var pl server.Player
	if unsafe.Offsetof(pl.Field4648) != 4648 || unsafe.Offsetof(pl.Field4676) != 4676 || unsafe.Offsetof(pl.Field4680) != 4680 || unsafe.Offsetof(pl.Field4700) != 4700 || unsafe.Offsetof(server.PlayerUpdateData{}.Trade70) != 280 {
		t.Fatal("quest transition")
	}
	var team server.Team
	if unsafe.Offsetof(team.Field76) != 76 || unsafe.Offsetof(team.IDVal) != 57 {
		t.Fatal("team flag object")
	}
	var rules server.Settings2
	if unsafe.Offsetof(rules.Field0) != 0 || unsafe.Offsetof(rules.Field24) != 24 || unsafe.Offsetof(rules.Field44) != 44 || unsafe.Offsetof(rules.Field48) != 48 || unsafe.Offsetof(rules.Field52) != 52 || unsafe.Offsetof(rules.Field54) != 54 || unsafe.Offsetof(rules.Field56) != 56 || unsafe.Offsetof(rules.Field57) != 57 || unsafe.Offsetof(server.Settings{}.Field40) != 40 {
		t.Fatal("game settings layout")
	}
	if unsafe.Sizeof(questWinEntry{}) != 16 || unsafe.Offsetof(questWinEntry{}.Kills) != 4 || unsafe.Offsetof(questWinEntry{}.Generators) != 6 || unsafe.Offsetof(questWinEntry{}.Secrets) != 8 || unsafe.Offsetof(questWinEntry{}.SecretsFound) != 10 || unsafe.Offsetof(questWinEntry{}.Score) != 12 {
		t.Fatal("quest win entry layout")
	}
	if unsafe.Offsetof(questBriefingMsg{}.Stage) != 2 || unsafe.Offsetof(questBriefingMsg{}.Flags) != 4 || unsafe.Offsetof(questBriefingMsg{}.Image) != 5 || unsafe.Offsetof(questBriefingMsg{}.Title) != 37 {
		t.Fatal("quest briefing message layout")
	}
	if unsafe.Sizeof(shopGridSlot281{}) != 140 || unsafe.Offsetof(shopGridSlot281{}.Count) != 4 || unsafe.Offsetof(shopGridSlot281{}.Items) != 8 || unsafe.Offsetof(shopGridSlot281{}.Cost) != 136 {
		t.Fatal("shop grid slot layout")
	}
	if unsafe.Sizeof(plasmaPoint281{}) != 28 || unsafe.Offsetof(plasmaPoint281{}.Scale) != 8 || unsafe.Offsetof(plasmaPoint281{}.Dir) != 12 {
		t.Fatal("plasma point layout")
	}
	if unsafe.Offsetof(playerInfoLookup280{}.Team) != 1 || unsafe.Offsetof(playerInfoLookup280{}.Name) != 2 {
		t.Fatal("player info lookup layout")
	}
	if unsafe.Offsetof(mapgen.Theme{}.Debug) != 60 || unsafe.Offsetof(mapgen.Theme{}.Exits) != 216 || unsafe.Offsetof(mapgen.Theme{}.ExitCount) != 472 || unsafe.Offsetof(mapgen.Theme{}.ExitLinkData) != 476 || unsafe.Offsetof(mapgen.Theme{}.AmbientLight) != 536 {
		t.Fatal("mapgen params layout")
	}
}
