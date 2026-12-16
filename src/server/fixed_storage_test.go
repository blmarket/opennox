package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestFixedStorage(t *testing.T) {
	var players serverPlayers
	players.init(nil)
	defer alloc.FreeSlice(players.list)
	if len(players.list) != common.MaxPlayers || players.First() != nil {
		t.Fatal("player slots")
	}
	var npcs serverNPCs
	npcs.Init()
	defer alloc.FreeSlice(npcs.arr)
	if len(npcs.arr) != maxNPCs || npcs.New(123) != &npcs.arr[0] {
		t.Fatal("NPC slots")
	}
	var teams serverTeams
	teams.init(strman.New(), nil)
	defer alloc.FreeSlice(teams.Arr)
	if len(teams.Arr) != 17 {
		t.Fatal("team slots")
	}
	var paths serverAIPaths
	paths.Init(nil)
	if len(paths.points) != 1024 || paths.points[1023].X != 0 {
		t.Fatal("path points")
	}
	paths.Free()
	if paths.points != nil {
		t.Fatal("path cleanup")
	}
	var walls serverWalls
	if walls.Init() != 1 {
		t.Fatal("wall initialization")
	}
	if len(walls.byPos) != wallsPerBucket*WallGridSize || len(walls.indexY) != WallGridSize {
		t.Fatal("wall indexes")
	}
	walls.Free()
	if walls.byPos != nil || walls.indexY != nil {
		t.Fatal("wall cleanup")
	}
}

func TestMonsterAnimationStorage(t *testing.T) {
	var data MonsterUpdateData
	typ := ObjectType{class: object.ClassMonster, UpdateData: unsafe.Pointer(&data)}
	if err := typ.parseDraw(things.MonsterDraw{Anims: []things.MonsterAnimation{{Type: 15, FramesPerDir: 7, Kind: things.AnimationLoop}}}); err != nil {
		t.Fatal(err)
	}
	defer alloc.Free(data.Field119)
	if data.Field119[0] != (MonsterAnim{}) || data.Field119[15].frames != 7 || data.Field119[15].loop != 1 {
		t.Fatal("unexpected animation slots")
	}
}
