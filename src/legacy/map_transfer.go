package legacy

import (
	"strings"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type transporterLink = server.TransporterUpdateData

type holeDestination = server.HoleCollideData

type exitDestination struct {
	Name [80]byte
	Pos  types.Pointf
}

func assignMapExtent(obj *server.Object, extent uint32) {
	obj.ScriptIDVal = int(obj.Extent)
	obj.Extent = extent
}

func mapTargetExtent(target *server.Object) uint32 {
	if target == nil {
		return 0
	}
	return target.Extent
}

func translateMapPoint(pos *types.Pointf, dx, dy int32) {
	pos.X = float32(float64(pos.X) + float64(dx))
	pos.Y = float32(float64(pos.Y) + float64(dy))
}

type mapChoice struct {
	Group uint32
	Name  [28]byte
}

func (m *mapChoice) prefix() string {
	name := alloc.GoStringS(m.Name[:])
	return name[:min(len(name), 6)]
}

func groupMapChoices(maps []mapChoice) {
	var group uint32
	for i := range maps {
		m := &maps[i]
		if m.Group != 0 {
			continue
		}
		group++
		m.Group = group
		prefix := m.prefix()
		for j := i + 1; j < len(maps); j++ {
			if strings.EqualFold(prefix, maps[j].prefix()) {
				maps[j].Group = group
			}
		}
	}
}

func appendMapSuffix(dst, suffix []byte) bool {
	n := len(alloc.GoStringS(dst))
	if n+len(suffix) > len(dst) {
		return false
	}
	copy(dst[n:], suffix)
	return true
}

func allocMapPath(buf *[2048]byte, path string) []byte {
	alloc.StrCopyZero(buf[:], path)
	return buf[:]
}

type readableText struct {
	Text     [256]byte
	Field256 uint32
}

type sentryUpdate struct{ Current, Initial, Field8 uint32 }
