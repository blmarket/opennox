package pathgrid

import "github.com/opennox/libs/types"

const (
	GridSize = 256
	CellSize = 23
)

type Flags uint16

const (
	FlagStaticBlocked   = Flags(0x1)
	FlagStaticGround    = Flags(0x2)
	FlagElevator        = Flags(0x4)
	FlagElevatorShaft   = Flags(0x8)
	FlagHole            = Flags(0x10)
	FlagTransporter     = Flags(0x20)
	FlagWaypoint        = Flags(0x40)
	FlagDynamicGround   = Flags(0x100)
	FlagDynamicAirborne = Flags(0x200)
	FlagDynamicMonster  = Flags(0x400)
)

type Cell struct {
	Index0    uint32
	IndexGen4 uint32
	Flags8    Flags
	Field10   uint16
}

type Bounds struct {
	Min types.Pointf
	Max types.Pointf
}

type Grid struct {
	cells [GridSize][GridSize]Cell
	gen   uint32
}

func (g *Grid) Reset() {
	g.gen = 0
	g.cells = [GridSize][GridSize]Cell{}
}

func (g *Grid) Gen() uint32 {
	return g.gen
}

func (g *Grid) SetGen(gen uint32) {
	g.gen = gen
}

func (g *Grid) NextGen() uint32 {
	g.gen++
	return g.gen
}

func (g *Grid) At(x, y int) *Cell {
	if x < 0 || x >= GridSize || y < 0 || y >= GridSize {
		return nil
	}
	return &g.cells[y][x]
}

func (g *Grid) Flags(x, y int) Flags {
	p := g.At(x, y)
	if p == nil {
		return 0
	}
	return p.Flags8
}

func (g *Grid) MarkPoint(pos types.Pointf, flags Flags) {
	x := int(int32(float32(float64(pos.X) / CellSize)))
	y := int(int32(float32(float64(pos.Y) / CellSize)))
	if p := g.At(x, y); p != nil {
		p.Flags8 |= flags
	}
}

// MarkObstacle samples static obstacle bounds across grid cells and ORs flags
// into each cell containing at least one matching sample point.
func (g *Grid) MarkObstacle(bounds Bounds, offsets []types.Pointf, flags Flags, contains func(types.Pointf) bool) {
	x0 := int(int32(float32(float64(bounds.Min.X) / CellSize)))
	y0 := int(int32(float32(float64(bounds.Min.Y) / CellSize)))
	x1 := int(int32(float32(float64(bounds.Max.X) / CellSize)))
	y1 := int(int32(float32(float64(bounds.Max.Y) / CellSize)))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			cell := g.At(x, y)
			if cell == nil {
				continue
			}
			for _, offset := range offsets {
				pt := types.Pointf{
					X: float32(float64(x)*CellSize) + offset.X,
					Y: float32(float64(y)*CellSize) + offset.Y,
				}
				if contains(pt) {
					cell.Flags8 |= flags
					break
				}
			}
		}
	}
}

// MarkDynamicObstacle samples dynamic obstacle bounds, stamping the current
// generation counter and ORing flags. It preserves the legacy row-stride cursor
// behavior where each X step advances one row in Y.
func (g *Grid) MarkDynamicObstacle(bounds Bounds, offsets []types.Pointf, flags Flags, contains func(types.Pointf) bool) {
	x0, y0 := int(bounds.Min.X/CellSize), int(bounds.Min.Y/CellSize)
	x1, y1 := int(bounds.Max.X/CellSize), int(bounds.Max.Y/CellSize)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			// The original cursor advanced 3072 bytes (one full row) per X sample.
			cell := g.At(x0, y+(x-x0))
			if cell == nil {
				continue
			}
			for _, offset := range offsets {
				pt := types.Pointf{
					X: float32(x*CellSize) + offset.X,
					Y: float32(y*CellSize) + offset.Y,
				}
				if !contains(pt) {
					continue
				}
				cell.IndexGen4 = g.gen
				cell.Flags8 |= flags
				break
			}
		}
	}
}

func (g *Grid) IsBlockedStatic(x, y int, airborne bool) bool {
	p := g.At(x, y)
	if p == nil {
		return false
	}
	if airborne {
		return p.Flags8&FlagHole != 0
	}
	return p.Flags8&FlagStaticBlocked != 0
}

func (g *Grid) IsBlockedDynamic(x, y int, airborne, ignoreMonster bool) bool {
	p := g.At(x, y)
	if p == nil || p.IndexGen4 != g.gen {
		return false
	}
	if airborne {
		return p.Flags8&FlagDynamicAirborne != 0
	}
	if p.Flags8&FlagDynamicGround != 0 {
		return true
	}
	if ignoreMonster || p.Flags8&FlagDynamicMonster == 0 {
		return false
	}
	return true
}
