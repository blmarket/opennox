package server

// SecretWallData is the native linked record shared by wall tracing,
// animation and per-player visibility updates.
type SecretWallData struct {
	Next                   *SecretWallData
	X, Y                   int32
	Wall                   *Wall
	Delay                  uint32
	Flags, State, Progress byte
	_                      byte
	Ticks                  uint32
	Players                int32
}

// DoorUpdateData describes the prefix accessed by map tracing and quest setup.
type DoorUpdateData struct {
	_            byte
	Lock         byte
	_            [2]byte
	TargetAngle  uint32
	InitialAngle uint32
	Angle        uint32
	GridX, GridY int32
	_            [4]byte
	Field28      uint32
	Velocity     float32
	Next         *DoorUpdateData
	Direction    uint16
	_            [2]byte
	Field44      uint32
	Field48      byte
}
