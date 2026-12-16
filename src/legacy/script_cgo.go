package legacy

import "C"
import (
	"github.com/opennox/libs/log"
)

var scriptLog = log.New("script")

//export nox_script_event_playerLeave
func nox_script_event_playerLeave(pl *nox_playerInfo) {
	GetServer().Nox_script_event_playerLeave(asPlayerS(pl))
}
