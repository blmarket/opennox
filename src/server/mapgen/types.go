package mapgen

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

const CellSize = 32.526913
const InvCellSize = 0.030743772

type Int2 struct {
	X int32
	Y int32
}

type Float4 struct {
	X1 float32
	Y1 float32
	X2 float32
	Y2 float32
}

type Int4 struct {
	X1 int32
	Y1 int32
	X2 int32
	Y2 int32
}

type MapPoint struct {
	X uint32
	Y uint32
}

type MapCorners [4]MapPoint

type ModName struct {
	Name [60]byte
}

// ItemSet mirrors nox_mapgen_itemSet_t (156 bytes on 386).
type ItemSet struct {
	Name    [60]byte
	ObjType [60]byte
	Lists   [4]*byte
	ListCnt [4]int32
	Next    *ItemSet
}

// ContainsEntry mirrors c_struct_nox_mapgen_containsEntry_t (64 bytes).
type ContainsEntry struct {
	Kind uint32
	Name [60]byte
}

// Contains mirrors nox_mapgen_contains_t (2060 bytes on 386).
type Contains struct {
	Chance  int32
	Entries [32]ContainsEntry
	Cnt     int32
	Next    *Contains
}

// ForEach mirrors nox_mapgen_foreach_t (12 bytes on 386).
type ForEach struct {
	TypeID   uint32
	Contains *Contains
	Next     *ForEach
}

// DecorItem mirrors nox_mapgen_decorItem_t (100 bytes on 386).
type DecorItem struct {
	Kind       uint32
	Name       [60]byte
	UseDensity uint32
	Min        int32
	Max        int32
	Density    float32
	Contains   *Contains
	ForEach    *ForEach
	Next       *DecorItem
	LinkA      *DecorItem
	LinkB      *DecorItem
}

// DecorSet mirrors nox_mapgen_decorSet_t (24 bytes on 386).
type DecorSet struct {
	Min      int32
	Max      int32
	Items    *DecorItem
	ItemsCnt int32
	Field16  uint32
	Next     *DecorSet
}

// WallFloorItem mirrors nox_mapgen_wallFloorItem_t (128 bytes on 386).
type WallFloorItem struct {
	Kind  uint32
	Wall  [60]byte
	Floor [60]byte
	Next  *WallFloorItem
}

// WallFloor mirrors nox_mapgen_wallFloor_t (128 bytes on 386).
type WallFloor struct {
	Wall  [60]byte
	Floor [60]byte
	Items *WallFloorItem
	Next  *WallFloor
}

// Decor mirrors nox_mapgen_decor_t (224 bytes on 386).
type Decor struct {
	Name            [60]byte
	Kind            uint32
	OccurConstraint uint8
	OccurLimit      uint8
	Field66         uint8
	MustOccur       uint8
	Field68         uint8
	_               [3]byte
	Frequency       uint32
	RoomSizeMin     int32
	RoomSizeMax     int32
	WallFloor       *WallFloor
	WallFloorCnt    int32
	DecorSets       *DecorSet
	DecorSetsCnt    int32
	Door            [60]byte
	DoubleDoor      [60]byte
	Next            *Decor
}

// PrefabExit mirrors c_struct_nox_mapgen_prefabExit_t (16 bytes).
type PrefabExit struct {
	X       int32
	Y       int32
	Cnt     int32
	Present int32
}

// Prefab mirrors nox_mapgen_prefab_t (160 bytes on 386).
type Prefab struct {
	Name      [60]byte
	Width     float32
	Height    float32
	ID        int32
	MustOccur uint32
	Placed    uint32
	Exits     [4]PrefabExit
	Margin    int32
	Room      *Room
	ForEach   *ForEach
	Next      *Prefab
}

// PrefabName holds a prefab name and flags (64 bytes).
type PrefabName struct {
	Name  [60]byte
	Flags uint32
}

// RoomObj mirrors nox_mapgen_roomObj_t (28 bytes on 386).
type RoomObj struct {
	Kind      uint32
	Min       types.Pointf
	Max       types.Pointf
	PrefabInd int32
	Next      *RoomObj
}

// Room mirrors nox_mapgen_room_t (376 bytes on 386).
type Room struct {
	Kind      uint32
	GridPos   Int2
	Width     int32
	Height    int32
	Pos       types.Pointf
	Size      types.Pointf
	Rect      Float4
	Flags     uint32
	Next      *Room
	Prev      *Room
	DistNext  *Room
	DistPrev  *Room
	Field72   *Room
	Field76   uint32
	Field80   uint32
	Field84   *Room
	Links     [4][8]*Room
	LinksCnt  [4]uint8
	Field220  uint8
	_         [3]byte
	Points    [16]types.Pointf
	PointsCnt uint8
	_         [3]byte
	Dist      float32
	Field360  float32
	Field364  uint32
	Objs      *RoomObj
	Decor     *Decor
}

// GridCell mirrors nox_mapgen_gridCell_t (20 bytes on 386).
type GridCell struct {
	Field0  uint32
	X       int32
	Y       int32
	Field12 uint32
	Room    *Room
}

// PrefabIndex is a prefab table entry with dimensions and file offset (76 bytes).
type PrefabIndex struct {
	Name       [64]byte
	Width      float32
	Height     float32
	FileOffset uint32
}

type PrefabTable [2048]PrefabIndex

type DecorGroup struct {
	Head  uint32
	Count uint32
	Freqs [6]uint32
}

type ThemeExit struct {
	Name      [60]byte
	Direction uint32
}

type ItemSetGroup struct {
	Head  uint32
	Count uint32
}

// Theme mirrors the theme settings block at memmap 0x5D4594+1549796.
type Theme struct {
	Skeleton           uint32          // 0
	MidHallLength      uint32          // 4
	HallLengthVariance uint32          // 8
	MidHallWidth       uint32          // 12
	HallWidthVariance  uint32          // 16
	HallLimit          uint32          // 20
	HallBranchRate     uint32          // 24
	HallRoomRate       uint32          // 28
	MidRoomSize        uint32          // 32
	RoomVariance       uint32          // 36
	IrregularRoomRate  uint32          // 40
	EmptyRoomRate      uint32          // 44
	MergeRate          uint32          // 48
	AdjacentPortalRate uint32          // 52
	UseDoors           uint32          // 56
	Debug              uint32          // 60
	MapSize            float32         // 64
	GridRadius         int32           // 68
	RecursionLimit     uint32          // 72
	Seed               uint32          // 76
	PrefabsHead        uint32          // 80
	PrefabsCount       uint32          // 84
	Decor              [4]DecorGroup   // 88..215 (0=Room, 1=Hall, 2=Template, 3=Backdrop)
	Exits              [4]ThemeExit    // 216..471
	ExitCount          uint32          // 472
	ExitLinkData       [60]byte        // 476..535
	AmbientLight       [3]uint32       // 536..547
	Spells             [137]uint32     // 548..1095
	SpellCount         uint32          // 1096
	ItemSets           [2]ItemSetGroup // 1100..1115 (0=Weapon, 1=Armor)
}

// TileCell mirrors obj_5D4594_2650668_t (44 bytes on 386).
type TileCell struct {
	Field0  uint8
	Field01 uint8
	Field02 uint16
	Field1  int32
	Field2  int32
	Field3  int32
	Field4  int32
	Field5  unsafe.Pointer
	Field6  int32
	Field7  int32
	Field8  int32
	Field9  int32
	Field10 unsafe.Pointer
}

// TilePlacement mirrors tilePlacement (32 bytes).
type TilePlacement struct {
	Image     uint32
	Variation uint32
	Relative  uint32
	X         uint32
	Y         uint32
	Side      byte
	_         [3]byte
	Field24   uint32
	Field28   uint32
}

// DblLinkedList is an intrusive doubly-linked list node (12 bytes on 386).
type DblLinkedList struct {
	Value unsafe.Pointer
	Next  unsafe.Pointer
	Prev  unsafe.Pointer
}

type PathBuffer [2048]byte

type WallFixEntry struct {
	X    int32
	Y    int32
	Edge int32
}
