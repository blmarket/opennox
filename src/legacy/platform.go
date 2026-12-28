package legacy

import "github.com/opennox/libs/platform"

var (
	PlatformTicks          func() uint64
	Nox_ticks_reset_416D40 func()
)

func nox_platform_rand() int { return platform.RandInt() }

func nox_platform_srand(seed uint32) { platform.RandSeed(int64(seed)) }

func nox_platform_get_ticks() uint32 { return uint32(PlatformTicks()) }

func nox_ticks_reset_416D40() { Nox_ticks_reset_416D40() }
