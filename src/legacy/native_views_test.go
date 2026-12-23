package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

// Native offsets are independent of the Go layout. Check the start of each
// vector relative to its enclosing record.
func TestNativeFieldOffsets(t *testing.T) {
	check := func(record any, fields map[string]uintptr) {
		t.Helper()
		typ := reflect.TypeOf(record)
		for name, want := range fields {
			field, ok := typ.FieldByName(name)
			if !ok || field.Offset != want {
				t.Errorf("%v.%s: offset %d, want %d", typ, name, field.Offset, want)
			}
		}
	}
	check(client.Drawable{}, map[string]uintptr{
		"Field_0":        0,
		"Field_1":        4,
		"PosVec":         12,
		"Field_5":        20,
		"Field_8":        32,
		"Field_9":        36,
		"Field_10":       40,
		"ZSizeMin":       96,
		"ZSizeMax":       100,
		"ZVal":           104,
		"ZVal2":          106,
		"TypeIDVal":      108,
		"ObjClass":       112,
		"ObjSubClass":    116,
		"ObjFlags":       120,
		"NetCode32":      128,
		"LightFlags":     136,
		"AnimInd":        276,
		"Field_72":       288,
		"Field_73_1":     292,
		"Field_73_2":     294,
		"AnimDir":        297,
		"Field_74_4":     299,
		"DrawFuncPtr":    300,
		"DrawData":       304,
		"AnimFrameSlave": 308,
		"AnimStart":      316,
		"Field_80":       320,
		"Field_81":       324,
		"Field_82":       328,
		"Field_85":       340,
		"Deadline":       356,
		"NextPtr":        368,
		"Field_119":      476,
		"Field_120":      480,
		"Field_121":      484,
		"Field_122":      488,
	})
	check(server.DurSpell{}, map[string]uintptr{
		"Spell":    4,
		"Level":    8,
		"Obj12":    12,
		"Caster16": 16,
		"Flag20":   20,
		"Obj24":    24,
		"Pos":      28,
		"Field36":  36,
		"Target48": 48,
		"Pos2":     52,
		"Frame60":  60,
		"Frame64":  64,
		"Frame68":  68,
		"Field72":  72,
		"Field76":  76,
		"Field80":  80,
		"Field84":  84,
		"Flags88":  88,
		"Sub104":   104,
		"Sub108":   108,
		"Next":     116,
	})
	check(server.ElevatorUpdateData{}, map[string]uintptr{
		"Target":  4,
		"Field_3": 12,
		"Field_4": 16,
	})
	check(server.TriggerUpdateData{}, map[string]uintptr{"PressSound": 36, "ReleaseSound": 40, "Colors": 54})
	check(server.MonsterUpdateData{}, map[string]uintptr{
		"Field75":    300,
		"Field364_0": 1456,
		"Field373":   1492,
		"Field511":   2044,

		"Field0":       0,
		"Field2":       8,
		"Field67":      268,
		"Field70":      280,
		"Field71":      284,
		"Field74":      296,
		"Field91":      364,
		"Field97":      388,
		"Field98":      392,
		"Field120_1":   481,
		"Field120_2":   482,
		"Field120_3":   483,
		"MonsterDef":   484,
		"Field123":     492,
		"Field124":     496,
		"Field125":     500,
		"Field126":     504,
		"Field127":     508,
		"Field128":     512,
		"Field132":     528,
		"Field134":     536,
		"Field135":     540,
		"AIStackInd":   544,
		"Field137":     548,
		"Field282_0":   1128,
		"Field282_1":   1129,
		"CurrentEnemy": 1196,
		"Field300":     1200,
		"Field301":     1204,
		"Field302":     1208,
		"Field303":     1212,
		"Field304":     1216,
		"Aggression":   1304,
		"SightRange":   1312,
		"Field329":     1316,
		"Field330":     1320,
		"RetreatLevel": 1336,
		"Field335":     1340,
		"ResumeLevel":  1344,
		"Field337":     1348,
		"FleeRange":    1356,
		"AIAction340":  1360,
		"StatusFlags":  1440,
		"Field361":     1444,
		"Field362_0":   1448,
		"Field362_2":   1450,
		"Field366_0":   1464,
		"Field366_2":   1466,
		"Field368_0":   1472,
		"Field368_2":   1474,
		"Field370_0":   1480,
		"Field370_2":   1482,
		"Field371":     1484,
		"Field376":     1504,
		"Field382":     1528,
		"Field384":     1536,
		"Field385":     1540,
		"Field388":     1552,
		"Field396":     1584,
		"Field399":     1596,
		"Field403":     1612,
		"Field405":     1620,
		"Field410":     1640,
		"Field411":     1644,
		"Field415":     1660,
		"Field422":     1688,
		"Field423":     1692,
		"Field424":     1696,
		"Field430":     1720,
		"Field432":     1728,
		"Field438":     1752,
		"Field443":     1772,
		"Field444":     1776,
		"Field446":     1784,
		"Field509":     2036,
		"Field510":     2040,
		"Field514":     2056,
		"Field515":     2060,
		"Field516":     2064,
		"Field523_2":   2094,
		"Field543_0":   2172,
		"BotPlayer":    2180,
		"Field546":     2184,
		"Field547":     2188,
	})
	check(server.MoverUpdateData{}, map[string]uintptr{
		"Field_0": 0,
		"Field_1": 4,
		"Field_2": 8,
		"Field_3": 12,
		"Field_4": 16,
		"Field_5": 20,
		"Field_6": 24,
		"Field_7": 28,
		"Field_8": 32,
	})
	check(server.Object{}, map[string]uintptr{
		"IDPtr":         0,
		"TypeInd":       4,
		"ObjClass":      8,
		"ObjSubClass":   12,
		"ObjFlags":      16,
		"Field5":        20,
		"Material":      24,
		"Experience":    28,
		"Worth":         32,
		"NetCode":       36,
		"Extent":        40,
		"ScriptIDVal":   44,
		"PosVec":        56,
		"NewPos":        64,
		"PrevPos":       72,
		"VelVec":        80,
		"ForceVec":      88,
		"Pos24":         96,
		"ZVal":          104,
		"Field27":       108,
		"Float28":       112,
		"Mass":          120,
		"Direction1":    124,
		"Direction2":    126,
		"Field32":       128,
		"Field33":       132,
		"Field34":       136,
		"Field35":       140,
		"Field36":       144,
		"Field37":       148,
		"Field38":       152,
		"Pos39":         156,
		"Field41":       164,
		"Field42":       168,
		"Buffs":         340,
		"Field110":      440,
		"ObjNext":       444,
		"ObjPrev":       448,
		"Field115":      460,
		"Field116":      464,
		"Field117":      468,
		"Field118":      472,
		"IsUpdatable":   484,
		"Weight":        488,
		"CarryCapacity": 490,
		"InvHolder":     492,
		"InvNextItem":   496,
		"Field125":      500,
		"InvFirstItem":  504,
		"ObjOwner":      508,
		"Field128":      512,
		"Field129":      516,
		"Obj130":        520,
		"Field131":      524,
		"Pos132":        528,
		"Frame134":      536,
		"Poison540":     540,
		"Field541":      541,
		"Field542":      542,
		"SpeedCur":      544,
		"SpeedBase":     548,
		"SpeedBonus":    552,
		"HealthData":    556,
		"Init":          688,
		"InitData":      692,
		"Collide":       696,
		"CollideData":   700,
		"Xfer":          704,
		"Damage":        716,
		"Death":         724,
		"Update":        744,
		"UpdateData":    748,
	})
	check(server.Player{}, map[string]uintptr{
		"ArmorEquip":         0,
		"WeaponEquip":        4,
		"Field10":            10,
		"Field12":            12,
		"PlayerUnit":         2056,
		"NetCodeVal":         2060,
		"PlayerInd":          2064,
		"Field2068":          2068,
		"Field2108":          2108,
		"Lessons":            2136,
		"Field2140":          2140,
		"Field2152":          2152,
		"GoldVal":            2164,
		"Field3600":          3600,
		"CameraFollowObj":    3628,
		"Field3680":          3680,
		"Level":              3684,
		"ProtUnitHPCur":      4584,
		"ProtUnitManaCur":    4596,
		"ProtUnitExperience": 4604,
		"ProtUnitBuffs":      4612,
		"Prot4632":           4632,
		"ProtPlayerLevel":    4644,
		"Field4652":          4652,
		"Field4656":          4656,
		"Field4660":          4660,
		"Field4664":          4664,
		"Field4668":          4668,
		"Field4672":          4672,
		"Field4676":          4676,
		"Field4680":          4680,
		"Field4684":          4684,
		"Field4688":          4688,
		"Field4692":          4692,
		"Field4696":          4696,
		"Field4792":          4792,
	})
	check(server.PlayerUpdateData{}, map[string]uintptr{
		"ManaCur":        4,
		"ManaPrev":       6,
		"ManaMax":        8,
		"Field2_1":       10,
		"Field22_3":      91,
		"Field26":        104,
		"Field27":        108,
		"HarpoonTarg":    132,
		"Field40_0":      160,
		"Field41":        164,
		"Field47_0":      188,
		"SpellCastStart": 216,
		"Field59_0":      236,
		"CurTraps":       244,
		"Field66":        264,
		"Field67":        268,
		"Player":         276,
		"Trade70":        280,
		"DialogWith":     284,
		"Field75":        300,
		"Field76":        304,
		"Field77":        308,
		"Field78":        312,
		"Field79":        316,
		"Field80":        320,
		"Field137":       548,
	})
	check(server.Wall{}, map[string]uintptr{
		"Dir0":      0,
		"Tile1":     1,
		"Field2":    2,
		"Field3":    3,
		"Flags4":    4,
		"X5":        5,
		"Y6":        6,
		"Field8":    8,
		"Field12":   12,
		"NextByY24": 24,
		"Data":      28,
		"Field32":   32,
	})
	check(server.Waypoint{}, map[string]uintptr{
		"PosVec":    8,
		"PointsCnt": 476,
		"WpNext":    484,
		"Field14":   504,
		"Field15":   508,
		"Field16":   512,
	})
	check(gui.ScrollListBoxData{}, map[string]uintptr{"Items": 24, "Field_11_0": 44, "Field_13_1": 54})
	check(gui.ScrollListBoxItem{}, map[string]uintptr{"Field_0": 0, "Field_129": 516})
	check(gui.Window{}, map[string]uintptr{
		"Flags":      4,
		"SizeVal":    8,
		"Off":        16,
		"EndPos":     24,
		"WidgetData": 32,
	})
	check(gui.WindowData{}, map[string]uintptr{
		"Field0":       0,
		"Style":        8,
		"BgColorVal":   20,
		"BgImageHnd":   24,
		"EnColorVal":   28,
		"EnImageHnd":   32,
		"HlColorVal":   36,
		"HlImageHnd":   40,
		"DisColorVal":  44,
		"DisImageHnd":  48,
		"SelColorVal":  52,
		"SelImageHnd":  56,
		"ImgPtVal":     60,
		"TextColorVal": 68,
		"FontPtr":      200,
	})
	check(chakramUpdateData{}, map[string]uintptr{
		"Bounces": 4,
		"Target":  8,
		"LastHit": 12,
		"HomePos": 16,
		"State":   24,
	})
	check(pentagramState{}, map[string]uintptr{
		"State":   0,
		"Target":  4,
		"Delay":   8,
		"Ticks":   9,
		"Field12": 12,
		"Frame":   20,
	})
	check(gameReport{}, map[string]uintptr{"Count": 6, "MaxPlayers": 8, "Duration": 28, "Spells": 64, "Weapons": 84, "Scenario": 96, "Name": 352, "Names": 608, "IP": 612, "Connection": 616, "Class": 620, "CMP": 624, "Durations": 628, "PAR": 632, "Extra": 636})
	check(scoreReport{}, map[string]uintptr{"Count": 0, "ID": 4, "Tournament": 16, "Duration": 20, "Scenario": 24, "Name": 280, "Names": 536, "IP": 540, "Scores": 572, "Class": 576})
	check(reportPlayer{}, map[string]uintptr{"IP": 12, "Connection": 16, "Class": 20, "CMP": 21, "Time": 24, "PAR": 28})
	check(shopGridSlot281{}, map[string]uintptr{"Drawable": 0, "Count": 4, "Items": 8, "Cost": 136})
	check(mapgen.Theme{}, map[string]uintptr{"MidHallLength": 4, "UseDoors": 56, "MapSize": 64, "Seed": 76, "Decor": 88, "Exits": 216, "ExitCount": 472, "AmbientLight": 536, "Spells": 548, "SpellCount": 1096, "ItemSets": 1100})
	check(server.DoorUpdateData{}, map[string]uintptr{"Field28": 28, "Velocity": 32, "Next": 36, "Direction": 40})
	check(spriteTrail{}, map[string]uintptr{"Points": 8, "Count": 56})
	for _, tc := range []struct {
		v    any
		size uintptr
	}{{gameReport{}, 640}, {scoreReport{}, 580}, {reportPlayer{}, 32}, {mapgen.DecorGroup{}, 32}, {mapgen.Theme{}, 0x45c}} {
		if got := reflect.TypeOf(tc.v).Size(); got != tc.size {
			t.Errorf("%T size = %d, want %d", tc.v, got, tc.size)
		}
	}
}

func TestSpriteTrailHistory(t *testing.T) {
	var trail spriteTrail
	for i := uint32(1); i <= 9; i++ {
		trail.push(i, i+10)
		if int(trail.Count) != min(int(i), 5) {
			t.Fatalf("push %d: count %d", i, trail.Count)
		}
		for j := 0; j < min(int(i), 6); j++ {
			x := i - uint32(j)
			if trail.Points[j] != (mapPoint{x, x + 10}) {
				t.Fatalf("push %d: point %d = %v", i, j, trail.Points[j])
			}
		}
	}
}

func TestMonsterActionNativeSlots(t *testing.T) {
	var ud server.MonsterUpdateData
	for _, idx := range []int8{-1, 0, 23} {
		ud.AIStackInd = idx
		action := currentMonsterAction(unsafe.Pointer(&ud))
		want := 552 + 24*int(idx)
		if int(uintptr(unsafe.Pointer(action))-uintptr(unsafe.Pointer(&ud))) != want {
			t.Fatalf("wrong slot for index %d", idx)
		}
		action.Args[0] = 1234
		if idx < 0 && ud.Field133 != 1234 || idx >= 0 && ud.AIStack[idx].Args[0] != 1234 {
			t.Fatalf("argument write at %d", idx)
		}
	}
}

func TestClearClientEquipment(t *testing.T) {
	var p server.Player
	p.WeaponEquip, p.ArmorEquip = 7, 15
	for i := range p.Weapon {
		p.Weapon[i].Field0 = 1
		p.Weapon[i].Field20 = 42
		p.Weapon[i].Field4[0] = unsafe.Pointer(&p)
	}
	p.Armor[0].Field0 = 1
	p.Armor[1].Field0 = 2
	p.Armor[2].Field0 = 4
	clearClientEquipment(&p)
	if p.WeaponEquip != 0 || p.ArmorEquip != 13 || p.Armor[0].Field0 != 0 || p.Armor[1].Field0 != 0 || p.Armor[2].Field0 != 4 {
		t.Fatal("equipment flags")
	}
	for i, e := range p.Weapon {
		if (i == 0) != (e.Field0 != 0) || e.Field20 != 42 || e.Field4[0] != nil {
			t.Fatalf("weapon %d", i)
		}
	}
}
