package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

type elevatorState struct {
	_     [16]byte
	State uint32
}
type elevatorShaftState struct {
	_        uint32
	Elevator *server.Object
}
type generatorLimits = xfer.GeneratorLimits
type questWinEntry struct {
	Player       uint32
	Kills        uint16
	Generators   uint16
	Secrets      uint16
	SecretsFound uint16
	Score        uint32
}
type questBriefingMsg struct {
	_     [2]byte
	Stage uint16
	Flags byte
	Image [32]byte
	Title [1]byte
}
