package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestTeamPacketWire(t *testing.T) {
	for _, action := range []byte{2, 5} {
		cmd := makeTeamCommand(action, 0x12345678)
		require.EqualValues(t, 6, unsafe.Sizeof(cmd))
		require.Equal(t, [6]byte{0xc4, action, 0x78, 0x56, 0x34, 0x12}, *(*[6]byte)(unsafe.Pointer(&cmd)))
	}
	rename := teamRenamePacket{teamCommand: makeTeamCommand(4, 7), Name: [20]uint16{0x420}}
	require.EqualValues(t, 46, unsafe.Sizeof(rename))
	require.Equal(t, [46]byte{0xc4, 4, 7, 0, 0, 0, 0x20, 4}, *(*[46]byte)(unsafe.Pointer(&rename)))
	member := teamMemberPacket{teamCommand: makeTeamCommand(3, 255), Member: 0x1234}
	require.EqualValues(t, 10, unsafe.Sizeof(member))
	require.Equal(t, [10]byte{0xc4, 3, 255, 0, 0, 0, 0x34, 0x12, 0, 0}, *(*[10]byte)(unsafe.Pointer(&member)))
}

func TestSaveTransfers(t *testing.T) {
	header := saveSectionHeader{ID: 3, Size: -1}
	require.EqualValues(t, 8, unsafe.Sizeof(header))
	require.Equal(t, [2]uint32{3, 0xffffffff}, *(*[2]uint32)(unsafe.Pointer(&header)))
	info := playerInfoTransfer{Version: 5, ModeOrLives: 4, NameLen: 255, Value: 0x12345678}
	require.EqualValues(t, 16, unsafe.Sizeof(info))
	require.Equal(t, [4]uint32{5, 4, 255, 0x12345678}, *(*[4]uint32)(unsafe.Pointer(&info)))
	stats := playerStatsTransfer{Version: 2, Enabled: 1, MaxValue: 0xabcd, Poison: 3}
	require.EqualValues(t, 16, unsafe.Sizeof(stats))
	require.Equal(t, [4]uint32{2, 1, 0xabcd, 3}, *(*[4]uint32)(unsafe.Pointer(&stats)))
	inv := inventoryTransfer{Version: 3, Enabled: 1, Gold: 100000, Count: 257, NameLen: 11, Equipped: 7, ObjectID: 0x12345678}
	require.EqualValues(t, 32, unsafe.Sizeof(inv))
	require.Equal(t, [8]uint32{3, 1, 100000, 257, 11, 7, 0x12345678, 0}, *(*[8]uint32)(unsafe.Pointer(&inv)))
	book := bookTransfer{Version: 1, Enabled: 1, Count: 42, NameLen: 32}
	require.EqualValues(t, 16, unsafe.Sizeof(book))
	require.Equal(t, [4]uint32{1, 1, 42, 32}, *(*[4]uint32)(unsafe.Pointer(&book)))
	spells := spellbookTransfer{bookTransfer: book, Level: -1}
	spells.Version = 3
	require.EqualValues(t, 20, unsafe.Sizeof(spells))
	require.Equal(t, [5]uint32{3, 1, 42, 32, 0xffffffff}, *(*[5]uint32)(unsafe.Pointer(&spells)))
}

func TestSnapshotLight(t *testing.T) {
	var dst noxrender.RGB
	src := noxrender.RGB{R: 0x123, G: 0x456, B: 0x789}
	got := snapshotLight(&dst, &src)
	src.R = 0
	require.Same(t, &dst, got)
	require.EqualValues(t, 12, unsafe.Sizeof(*got))
	require.Equal(t, [3]int32{0x123, 0x456, 0x789}, *(*[3]int32)(unsafe.Pointer(got)))
}
