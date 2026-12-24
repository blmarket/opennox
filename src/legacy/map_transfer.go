package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapio"
	"github.com/opennox/opennox/v1/server/xfer"
)

type transporterLink = xfer.TransporterLink

type holeDestination = xfer.HoleDestination

type exitDestination = xfer.ExitDestination

func assignMapExtent(obj *server.Object, extent uint32) {
	xfer.AssignMapExtent(obj, extent)
}

func mapTargetExtent(target *server.Object) uint32 {
	return xfer.MapTargetExtent(target)
}

func translateMapPoint(pos *types.Pointf, dx, dy int32) {
	xfer.TranslatePoint(pos, dx, dy)
}

type mapChoice = mapio.MapChoice

func groupMapChoices(maps []mapChoice) {
	mapio.GroupMapChoices(maps)
}

func appendMapSuffix(dst, suffix []byte) bool {
	return mapio.AppendMapSuffix(dst, suffix)
}

func allocMapPath(buf *[2048]byte, path string) []byte {
	alloc.StrCopyZero(buf[:], path)
	return buf[:]
}

type readableText = xfer.ReadableText

type sentryUpdate = xfer.SentryUpdate
