package legacy

// Coordinates are unsigned 16-bit words in the legacy drawing API.
type orbEndpoints struct{ TargetX, TargetY, X, Y uint16 }

func (p *orbEndpoints) setPacked(target, origin uint32) {
	p.TargetX, p.TargetY = uint16(target), uint16(target>>16)
	p.X, p.Y = uint16(origin), uint16(origin>>16)
}

type tilePlacement struct {
	Image, Variation, Relative uint32
	X, Y                       uint32
	Side                       byte
	_                          [3]byte
	Field24, Field28           uint32
}

type savedName struct {
	Field0             uint32
	Name               [100]byte
	Values             [3]byte
	_                  [23]byte
	Field130           byte
	_                  byte
	Field132, Field136 uint32
}

// mapCorners is sorted into top, left, right and bottom by sub_4D3C80.
// The original comparisons mix unsigned coordinates with signed temporaries.
type mapPoint struct{ X, Y uint32 }
type mapCorners [4]mapPoint

type attackData struct {
	Damage        float32
	DamageType    byte
	_             [3]byte
	Reach         float32
	Attacker      uint32
	Position      struct{ X, Y float32 }
	Flags         uint32
	Item          uint32
	DirectionMask byte
	_             [3]byte
}
