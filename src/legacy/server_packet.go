package legacy

import (
	"encoding/binary"
	"github.com/opennox/opennox/v1/server"
)

// A datagram may contain several messages. Check only the one being decoded.
func serverMessageSize(b []byte) int {
	if len(b) == 0 {
		return -1
	}
	switch b[0] {
	case 0x40, 0x72:
		return 7
	case 0x73, 0x74, 0x75, 0x76, 0x7b, 0xe0, 0xf1:
		return 3
	case 0x78, 0xe2:
		return 4
	case 0x79:
		return 22
	case 0xa5:
		return 10
	case 0xf0:
		return 2
	case 0xee:
		if len(b) < 2 {
			return -1
		}
		switch b[1] {
		case 0, 1, 2, 3:
			return 52
		case 4, 5:
			return 2
		}
	case 0xc9:
		if len(b) < 2 {
			return -1
		}
		switch b[1] {
		case 0xe, 0x11, 0x12:
			return 2
		case 0xf, 0x10, 0x15, 0x16, 0x18, 0x1a, 0x1c, 0x1e:
			return 4
		case 0x17, 0x19:
			return 5
		}
	}
	return -1
}

func readPlayerAlias(p *server.Player, b []byte) bool {
	if len(b) < 10 || int(b[1]) >= len(p.NetData16) {
		return false
	}
	p.NetData16[b[1]] = server.PlayerNetData{Field0: binary.LittleEndian.Uint16(b[2:]), Field2: binary.LittleEndian.Uint16(b[4:]), Frame4: binary.LittleEndian.Uint32(b[6:])}
	return true
}
