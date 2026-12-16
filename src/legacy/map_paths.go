package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type mapPathBuffer [2048]byte

// EnsureMapPathBuffers initializes the two process-lifetime map path strings
// for both the map reset and the legacy map generator.
func EnsureMapPathBuffers() {
	if Get_dword_5d4594_1599588() == nil {
		path, _ := alloc.New(mapPathBuffer{})
		Set_dword_5d4594_1599588(unsafe.Pointer(path))
	}
	if Get_dword_5d4594_1599592() == nil {
		path, _ := alloc.New(mapPathBuffer{})
		Set_dword_5d4594_1599592(unsafe.Pointer(path))
	}
}
