package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

var (
	Nox_new_window_from_file func(name string, fnc gui.WindowFunc) *gui.Window
)

func nox_new_window_from_file(cname *int8, fnc unsafe.Pointer) *nox_window {
	return (*nox_window)(Nox_new_window_from_file(GoString(cname), gui.WrapFuncC(fnc)).C())
}
