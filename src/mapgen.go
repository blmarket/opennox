package opennox

import (
	"strings"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

func nox_xxx_mapGenMakeInfo_4D5DB0(info *server.MapInfo) {
	mapgen.FillMapInfoWithVersion(info, memmap.Uint16(0x587000, 198380), memmap.Uint32(0x587000, 198384))
}

func generatedMapTheme(name string) string {
	theme, _, _ := strings.Cut(strings.TrimPrefix(name, "#"), ".")
	return theme
}
