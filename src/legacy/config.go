package legacy

var (
	WriteConfigLegacy func(name string)
)

func nox_common_writecfgfile(str *int8) {
	WriteConfigLegacy(GoString(str))
}
