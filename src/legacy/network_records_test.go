package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

func TestNetworkRecords(t *testing.T) {
	report := deathReport{Op: 0xf0, Action: 2, Killer: 1, Assist: 2, Victim: 3, Cause: 4, Kind: 5}
	require.EqualValues(t, 14, unsafe.Sizeof(report))
	require.Equal(t, [14]byte{0xf0, 2, 1, 0, 2, 0, 3, 0, 4, 0, 5}, *(*[14]byte)(unsafe.Pointer(&report)))
	req := playerNameRequest{Op: 0xee, Action: 2, Name: [25]uint16{0x442}}
	require.EqualValues(t, 52, unsafe.Sizeof(req))
	require.Equal(t, [52]byte{238, 2, 0x42, 4}, *(*[52]byte)(unsafe.Pointer(&req)))
	alias := makeAliasPacket(7, 0x1234, 0x5678, 0x89abcdef)
	require.EqualValues(t, 10, unsafe.Sizeof(alias))
	require.Equal(t, [10]byte{0xa5, 7, 0x34, 0x12, 0x78, 0x56, 0xef, 0xcd, 0xab, 0x89}, *(*[10]byte)(unsafe.Pointer(&alias)))
	state := spriteStatePacket{Op: 57, State: 1}
	state.Unit.set(0xfedc)
	require.EqualValues(t, 4, unsafe.Sizeof(state))
	require.Equal(t, [4]byte{57, 0xdc, 0xfe, 1}, *(*[4]byte)(unsafe.Pointer(&state)))
	mob := objectUpdatePacket{Op: 48, Animation: 14, Frame: 7}
	mob.Unit.set(0x1234)
	mob.TypeID.set(0xabcd)
	mob.X.set(300)
	mob.Y.set(400)
	require.EqualValues(t, 11, unsafe.Sizeof(mob))
	require.Equal(t, [11]byte{48, 0x34, 0x12, 0xcd, 0xab, 44, 1, 144, 1, 14, 7}, *(*[11]byte)(unsafe.Pointer(&mob)))
	pl := playerUpdatePacket{objectUpdatePacket: mob, State: 51}
	pl.Op = 0xc3
	require.EqualValues(t, 12, unsafe.Sizeof(pl))
	require.Equal(t, [12]byte{0xc3, 0x34, 0x12, 0xcd, 0xab, 44, 1, 144, 1, 14, 7, 51}, *(*[12]byte)(unsafe.Pointer(&pl)))
}

func TestTransferArgs(t *testing.T) {
	name := savedName{Name: [100]byte{'x'}, Values: [3]byte{1, 2, 3}, Field130: 4, Field132: 5, Field136: 6}
	require.EqualValues(t, 140, unsafe.Sizeof(name))
	require.Equal(t, [140]byte{4: 'x', 104: 1, 2, 3, 130: 4, 132: 5, 136: 6}, *(*[140]byte)(unsafe.Pointer(&name)))
	tile := tilePlacement{Image: 1, Variation: 2, Relative: 3, X: 4, Y: 5, Side: 1, Field24: 255}
	require.EqualValues(t, 32, unsafe.Sizeof(tile))
	require.Equal(t, [8]uint32{1, 2, 3, 4, 5, 1, 255, 0}, *(*[8]uint32)(unsafe.Pointer(&tile)))
	var sentry sentryArgs
	require.EqualValues(t, 8, unsafe.Sizeof(sentry))
	require.EqualValues(t, 4, unsafe.Offsetof(sentry.Line))
	var radius radiusArgs
	require.EqualValues(t, 16, unsafe.Sizeof(radius))
	require.EqualValues(t, 4, unsafe.Offsetof(radius.Radius))
	require.EqualValues(t, 8, unsafe.Offsetof(radius.Callback))
	require.EqualValues(t, 12, unsafe.Offsetof(radius.Arg))
}

func TestEntryListData(t *testing.T) {
	draw, opts := entryListData(0x12345678)
	require.Equal(t, [14]uint32{0xa0080, 0, 1, 1}, *(*[14]uint32)(unsafe.Pointer(&opts)))
	require.Equal(t, [83]uint32{2: 288, 7: 0x12345678, 9: 0x80000000, 13: 0x80000000, 17: 0x12345678}, *(*[83]uint32)(draw.C()))
}

func TestFixedPacketRecords(t *testing.T) {
	score := scorePacket{Op: 240, Action: 12, Field2: 0x1234, Field4: 1}
	score.Players[5] = scoreEntry{Unit: 1, Field2: 2, Field4: 3, Field6: 4, Field8: 5}
	score.Players[5].Value.set(0x87654321)
	require.EqualValues(t, 90, unsafe.Sizeof(score))
	require.Equal(t, [90]byte{240, 12, 52, 18, 1, 76: 1, 78: 2, 80: 3, 82: 4, 84: 5, 86: 0x21, 0x43, 0x65, 0x87}, *(*[90]byte)(unsafe.Pointer(&score)))
	height := unitHeightPacket{Op: 159, Z: 1, Velocity: 2, Field5: 3}
	height.Unit.set(0x1234)
	require.EqualValues(t, 6, unsafe.Sizeof(height))
	require.Equal(t, [6]byte{159, 52, 18, 1, 2, 3}, *(*[6]byte)(unsafe.Pointer(&height)))
	unit := unitPacket{Op: 46, Unit: height.Unit}
	require.EqualValues(t, 3, unsafe.Sizeof(unit))
	require.Equal(t, [3]byte{46, 52, 18}, *(*[3]byte)(unsafe.Pointer(&unit)))
	for _, i := range []byte{1, 2} {
		choice := choicePacket{0xd0, 2, i}
		require.Equal(t, [3]byte{0xd0, 2, i}, *(*[3]byte)(unsafe.Pointer(&choice)))
	}
	pair := bytePacket{112, 7}
	require.Equal(t, [2]byte{112, 7}, *(*[2]byte)(unsafe.Pointer(&pair)))
	frame := framePacket{Op: 0xaa}
	frame.Frame.set(0x12345678)
	require.EqualValues(t, 5, unsafe.Sizeof(frame))
	require.Equal(t, [5]byte{0xaa, 0x78, 0x56, 0x34, 0x12}, *(*[5]byte)(unsafe.Pointer(&frame)))
	notice := teamNotice{Op: 169, Kind: 7}
	notice.Unit.set(0x12345678)
	notice.Team.set(0xabcd)
	require.EqualValues(t, 10, unsafe.Sizeof(notice))
	require.Equal(t, [10]byte{169, 7, 0x78, 0x56, 0x34, 0x12, 0xcd, 0xab, 0, 0}, *(*[10]byte)(unsafe.Pointer(&notice)))
	pos := positionPacket{Op: 154}
	pos.X.set(0xfffe)
	pos.Y.set(0x1234)
	require.EqualValues(t, 5, unsafe.Sizeof(pos))
	require.Equal(t, [5]byte{154, 254, 255, 52, 18}, *(*[5]byte)(unsafe.Pointer(&pos)))
	summon := summonRecord{TypeID: 0x1234, Direction: 7, Position: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}}
	summon.ID.set(0x6789)
	require.EqualValues(t, 14, unsafe.Sizeof(summon))
	require.Equal(t, [14]byte{52, 18, 1, 2, 3, 4, 5, 6, 7, 8, 7, 0x89, 0x67, 0}, *(*[14]byte)(unsafe.Pointer(&summon)))
}

func TestMapCornersLayout(t *testing.T) {
	points := mapCorners{{1, 2}, {3, 4}, {5, 6}, {7, 8}}
	require.EqualValues(t, 32, unsafe.Sizeof(points))
	require.Equal(t, [8]uint32{1, 2, 3, 4, 5, 6, 7, 8}, *(*[8]uint32)(unsafe.Pointer(&points)))
}

func TestAttackDataLayout(t *testing.T) {
	data := attackData{Damage: 1, DamageType: 2, Reach: 2, Attacker: 4, Flags: 7, Item: 8, DirectionMask: 9}
	data.Position.X, data.Position.Y = 3, 4
	require.EqualValues(t, 36, unsafe.Sizeof(data))
	require.Equal(t, [9]uint32{0x3f800000, 2, 0x40000000, 4, 0x40400000, 0x40800000, 7, 8, 9}, *(*[9]uint32)(unsafe.Pointer(&data)))
}

func TestPickupReport(t *testing.T) {
	raw := [9]byte{76, 1, 2, 3, 4, 5, 6, 7, 8}
	p := (*modifiablePickupReport)(unsafe.Pointer(&raw))
	require.EqualValues(t, 5, unsafe.Sizeof(p.pickupReport))
	require.EqualValues(t, len(raw), unsafe.Sizeof(*p))
	require.EqualValues(t, 0x201, p.Unit.value())
	require.EqualValues(t, 0x403, p.TypeID.value())
	require.Equal(t, [4]byte{5, 6, 7, 8}, p.Modifiers)
}
