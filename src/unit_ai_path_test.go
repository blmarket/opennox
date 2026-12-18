package opennox

import (
	"github.com/opennox/opennox/v1/server"
	"testing"
)

func TestPathWallMask(t *testing.T) {
	var obj server.Object
	if pathWallMask(&obj) != 0xd8 {
		t.Fatal("default mask")
	}
	obj.ObjFlags = 0x4000
	if pathWallMask(&obj) != 0x98 {
		t.Fatal("flying mask")
	}
}
