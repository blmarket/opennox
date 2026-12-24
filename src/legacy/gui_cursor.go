package legacy

import "C"
import "github.com/opennox/opennox/v1/client/gui"

func nox_client_setCursorType_477610(v int) int {
	GetClient().Nox_client_setCursorType(gui.Cursor(v))
	return v
}

func nox_xxx_cursorGetTypePrev_477630() int {
	return int(GetClient().Cli().CursorPrev)
}
