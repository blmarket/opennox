package legacy

/*
#include <stdlib.h>
#include "defs.h"
*/
import "C"
import (

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the walls and floors, the shapes, the links and the objects of the rooms of the
// generation of the maps, and the timeouts of the games, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_40A1F0
func sub_40A1F0(a1 C.int) C.int {
	// Sets the timeout (at 4660) to a1, and sends its status (of the timer 159) to all, for the
	// flag 1 of the game.
	*memmap.PtrUint32(0x587000, 4660) = uint32(a1)
	if !nox_common_gameFlags_check_40A5C0(1) {
		return 0
	}
	return nox_xxx_netTimerStatus_4D8F50(159, a1)
}
