package legacy

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/server"
)

type directoryEntry struct {
	_       [20]byte
	Next    *directoryEntry
	Name    [71]byte
	Kind    [5]byte
	Address [1]byte // variable-length C string
}

// Legacy saves transfer twice the name length. Long names must not overwrite
// the player fields following the 32-byte buffer.
func saveMapNameWire(p *server.Player, n uint16) []byte {
	if int(n) >= len(p.SaveNameBuf) {
		return nil
	}
	size := 2 * int(n)
	if size <= len(p.SaveNameBuf) {
		return p.SaveNameBuf[:size]
	}
	wire := make([]byte, size)
	copy(wire, p.SaveNameBuf[:])
	return wire
}

// The aligned read spans padding plus the length word. The legacy writer
// places that word four bytes before the aligned offset and leaves a gap.
func saveSectionPayload(section []byte, span int, id uint32) []byte {
	binary.LittleEndian.PutUint32(section, id)
	payload := section[span+4:]
	binary.LittleEndian.PutUint32(section[span-4:], uint32(len(payload)))
	return payload
}

// The player information in a save starts on an odd byte in the native player.
// Keep the four 32-bit values byte-aligned.
type savedPlayerInfo struct {
	Name          [25][2]byte
	Values        [4][4]byte
	Class, Female byte
	Colors        server.PlayerColors
	Field2273     byte
}
