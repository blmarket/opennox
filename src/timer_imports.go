package opennox

import (
	"github.com/opennox/opennox/v1/common/interp"
)

func init() {
	interp.PlatformTicks = platformTicks
}
