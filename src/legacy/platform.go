package legacy

import "C"
import "github.com/opennox/libs/platform"

var (
	PlatformTicks          func() uint64
	Nox_ticks_reset_416D40 func()
)

func nox_platform_rand() int { return platform.RandInt() }

func nox_platform_srand(seed C.uint) { platform.RandSeed(int64(seed)) }

func nox_platform_get_ticks() C.uint { return C.uint(PlatformTicks()) }

func nox_ticks_reset_416D40() { Nox_ticks_reset_416D40() }
