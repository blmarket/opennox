//go:build 386

package mapgen

import "unsafe"

var (
	_ = [1]struct{}{}[156-unsafe.Sizeof(ItemSet{})]
	_ = [1]struct{}{}[64-unsafe.Sizeof(ContainsEntry{})]
	_ = [1]struct{}{}[2060-unsafe.Sizeof(Contains{})]
	_ = [1]struct{}{}[12-unsafe.Sizeof(ForEach{})]
	_ = [1]struct{}{}[100-unsafe.Sizeof(DecorItem{})]
	_ = [1]struct{}{}[24-unsafe.Sizeof(DecorSet{})]
	_ = [1]struct{}{}[128-unsafe.Sizeof(WallFloorItem{})]
	_ = [1]struct{}{}[128-unsafe.Sizeof(WallFloor{})]
	_ = [1]struct{}{}[224-unsafe.Sizeof(Decor{})]
	_ = [1]struct{}{}[16-unsafe.Sizeof(PrefabExit{})]
	_ = [1]struct{}{}[160-unsafe.Sizeof(Prefab{})]
	_ = [1]struct{}{}[64-unsafe.Sizeof(PrefabName{})]
	_ = [1]struct{}{}[28-unsafe.Sizeof(RoomObj{})]
	_ = [1]struct{}{}[376-unsafe.Sizeof(Room{})]
	_ = [1]struct{}{}[20-unsafe.Sizeof(GridCell{})]
	_ = [1]struct{}{}[76-unsafe.Sizeof(PrefabIndex{})]
	_ = [1]struct{}{}[44-unsafe.Sizeof(TileCell{})]
	_ = [1]struct{}{}[12-unsafe.Sizeof(DblLinkedList{})]
	_ = [1]struct{}{}[1116-unsafe.Sizeof(Theme{})]
	_ = [1]struct{}{}[48-unsafe.Offsetof(Theme{}.MergeRate)]
	_ = [1]struct{}{}[80-unsafe.Offsetof(Theme{}.PrefabsHead)]
	_ = [1]struct{}{}[88-unsafe.Offsetof(Theme{}.Decor)]
	_ = [1]struct{}{}[216-unsafe.Offsetof(Theme{}.Exits)]
	_ = [1]struct{}{}[536-unsafe.Offsetof(Theme{}.AmbientLight)]
	_ = [1]struct{}{}[1100-unsafe.Offsetof(Theme{}.ItemSets)]
)
