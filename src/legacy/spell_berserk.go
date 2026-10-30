package legacy

/*
#include "defs.h"
*/
import "C"
import "github.com/opennox/opennox/v1/server"

func Nox_xxx_cancelAllSpells_4FEE90(a1 *server.Object) {
	nox_xxx_cancelAllSpells_4FEE90(asObjectC(a1))
}
