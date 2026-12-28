package legacy

import noxflags "github.com/opennox/opennox/v1/common/flags"

func nox_common_setEngineFlag(flags nox_engine_flag) {
	noxflags.SetEngine(noxflags.EngineFlag(flags))
}

func nox_common_resetEngineFlag(flags nox_engine_flag) {
	noxflags.UnsetEngine(noxflags.EngineFlag(flags))
}

func nox_common_getEngineFlag(flags nox_engine_flag) bool {
	return noxflags.HasEngine(noxflags.EngineFlag(flags))
}

func nox_common_randomInt_415FA0(min, max int) int {
	return GetServer().S().Rand.Logic.IntClamp(min, max)
}

func nox_common_randomIntMinMax_415FF0(min, max int, file *int8, line int) int {
	return GetServer().S().Rand.Other.Int(min, max)
}

func nox_common_randomFloat_416030(min, max float32) float64 {
	return float64(GetServer().S().Rand.Logic.FloatClamp(float64(min), float64(max)))
}

func nox_common_randomFloatXxx_416090(min, max float32) float64 {
	return float64(GetServer().S().Rand.Other.Float(float64(min), float64(max)))
}
