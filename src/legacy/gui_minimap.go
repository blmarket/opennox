package legacy

import "C"

var (
	Sub_473670                  func() int
	Nox_client_toggleMap_473610 func() int
)

func sub_473670() int { return Sub_473670() }

func nox_client_toggleMap_473610() C.char { return C.char(Nox_client_toggleMap_473610()) }
