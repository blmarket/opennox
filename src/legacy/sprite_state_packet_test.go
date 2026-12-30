package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

func TestNetSpriteUpdatePacketBytes(t *testing.T) {
	s := newTestServer(t)
	s.SetFrame(200)
	s.NetList.Init()
	defer s.NetList.Free()
	setGameFlags(t, 1)

	oldT1 := memmap.Uint32(0x5D4594, 2386972)
	oldT2 := memmap.Uint32(0x5D4594, 2386980)
	oldT3 := memmap.Uint32(0x5D4594, 2386976)
	oldHead := dword_5d4594_1565512
	oldTail := dword_5d4594_1565516
	oldPlayers := dword_5d4594_2649712
	t.Cleanup(func() {
		*memmap.PtrUint32(0x5D4594, 2386972) = oldT1
		*memmap.PtrUint32(0x5D4594, 2386980) = oldT2
		*memmap.PtrUint32(0x5D4594, 2386976) = oldT3
		for dword_5d4594_1565512 != oldHead && dword_5d4594_1565512 != 0 {
			sub_4E4FC0((*nox_important_msg_t)(intPtr(int32(dword_5d4594_1565512))))
		}
		dword_5d4594_1565512 = oldHead
		dword_5d4594_1565516 = oldTail
		dword_5d4594_2649712 = oldPlayers
	})
	*memmap.PtrUint32(0x5D4594, 2386972) = 101
	*memmap.PtrUint32(0x5D4594, 2386980) = 102
	*memmap.PtrUint32(0x5D4594, 2386976) = 103
	dword_5d4594_2649712 = 1

	obj, freeObj := alloc.New(server.Object{})
	defer freeObj()
	ud, freeUD := alloc.Calloc(32, 1)
	defer freeUD()
	obj.UpdateData = ud
	obj.NetCode = 0x1234
	obj.Extent = 0x0567

	const pl = ntype.PlayerInd(0)
	popCli := func() []byte {
		b := s.NetList.CopyPacketsA(pl, netlist.Kind1)
		s.NetList.ResetByInd(pl, netlist.Kind1)
		return b
	}
	s.NetList.ResetByInd(pl, netlist.Kind1)

	// Direct send branch: ObjClass&0x400000 != 0 && ObjSubClass&0x18 != 0 -> op 0xB3 via important queue.
	obj.ObjClass = object.Class(0x400000)
	obj.ObjSubClass = object.SubClass(0x08)
	stU8(ud, 0, 0x5A)
	require.Equal(t, int32(1), nox_xxx_netSpriteUpdate_518AE0(nil, int32(pl), (*uint32)(unsafe.Pointer(obj))))
	require.Empty(t, popCli())
	require.NotZero(t, dword_5d4594_1565512)
	msg := (*nox_important_msg_t)(intPtr(int32(dword_5d4594_1565512)))
	require.EqualValues(t, 4, msg.size)
	require.Equal(t, []byte{0xB3, 0x67, 0x85, 0x5A}, msg.data[:4])
	sub_4E4FC0(msg)

	// Pentagram branch (TypeInd == 2386972): op 57, state = UpdateData[20].
	obj.ObjClass = 0
	obj.ObjSubClass = 0
	obj.TypeInd = 101
	stU8(ud, 20, 0xAB)
	require.Equal(t, int32(1), nox_xxx_netSpriteUpdate_518AE0(nil, int32(pl), (*uint32)(unsafe.Pointer(obj))))
	require.Equal(t, []byte{57, 0x34, 0x12, 0xAB}, popCli())

	// Flag toggle branch (TypeInd == 2386980): op 57, state = ^(ObjFlags>>24)&1.
	obj.TypeInd = 102
	obj.ObjFlags = 0
	require.Equal(t, int32(1), nox_xxx_netSpriteUpdate_518AE0(nil, int32(pl), (*uint32)(unsafe.Pointer(obj))))
	require.Equal(t, []byte{57, 0x34, 0x12, 1}, popCli())
	obj.ObjFlags = 1 << 24
	require.Equal(t, int32(1), nox_xxx_netSpriteUpdate_518AE0(nil, int32(pl), (*uint32)(unsafe.Pointer(obj))))
	require.Equal(t, []byte{57, 0x34, 0x12, 0}, popCli())

	// TypeInd == 2386976: op 0xB4, state = UpdateData[0]&1.
	obj.TypeInd = 103
	stU8(ud, 0, 3)
	require.Equal(t, int32(1), nox_xxx_netSpriteUpdate_518AE0(nil, int32(pl), (*uint32)(unsafe.Pointer(obj))))
	require.Equal(t, []byte{0xB4, 0x34, 0x12, 1}, popCli())

	// Elevator (ObjClass & 0x4000): op 57, state = Field_4 >> 2.
	obj.TypeInd = 200
	obj.ObjClass = object.Class(0x4000)
	stU8(ud, 16, 0x1C)
	require.Equal(t, int32(1), nox_xxx_netSpriteUpdate_518AE0(nil, int32(pl), (*uint32)(unsafe.Pointer(obj))))
	require.Equal(t, []byte{57, 0x34, 0x12, 0x07}, popCli())

	// Elevator shaft (ObjClass & 0x8000) with missing target -> state 0.
	obj.ObjClass = object.Class(0x8000)
	stU32(ud, 4, 0)
	require.Equal(t, int32(1), nox_xxx_netSpriteUpdate_518AE0(nil, int32(pl), (*uint32)(unsafe.Pointer(obj))))
	require.Equal(t, []byte{57, 0x34, 0x12, 0x00}, popCli())

	// Elevator shaft (ObjClass & 0x8000) with nil UpdateData -> state 0.
	obj.UpdateData = nil
	require.Equal(t, int32(1), nox_xxx_netSpriteUpdate_518AE0(nil, int32(pl), (*uint32)(unsafe.Pointer(obj))))
	require.Equal(t, []byte{57, 0x34, 0x12, 0x00}, popCli())
	obj.UpdateData = ud

	// Elevator shaft (ObjClass & 0x8000) with target -> target Field_4 >> 2.
	linked, freeLinked := alloc.New(server.Object{})
	defer freeLinked()
	linkedUD, freeLinkedUD := alloc.Calloc(24, 1)
	defer freeLinkedUD()
	stU8(linkedUD, 16, 0x24)
	linked.UpdateData = linkedUD
	stU32(ud, 4, uint32(uintptr(unsafe.Pointer(linked))))
	require.Equal(t, int32(1), nox_xxx_netSpriteUpdate_518AE0(nil, int32(pl), (*uint32)(unsafe.Pointer(obj))))
	require.Equal(t, []byte{57, 0x34, 0x12, 0x09}, popCli())

	// Door (ObjClass & 0x80): op 0xB2, state = DoorUpdateData.Angle.
	obj.ObjClass = object.Class(0x80)
	(*server.DoorUpdateData)(ud).Angle = 0x77
	require.Equal(t, int32(1), nox_xxx_netSpriteUpdate_518AE0(nil, int32(pl), (*uint32)(unsafe.Pointer(obj))))
	require.Equal(t, []byte{0xB2, 0x34, 0x12, 0x77}, popCli())
}

func TestNetReportUnitHeightPacketBytes(t *testing.T) {
	s := newTestServer(t)
	s.NetList.Init()
	defer s.NetList.Free()
	const pl = ntype.PlayerInd(1)
	popCli := func() []byte {
		b := s.NetList.CopyPacketsA(pl, netlist.Kind1)
		s.NetList.ResetByInd(pl, netlist.Kind1)
		return b
	}
	s.NetList.ResetByInd(pl, netlist.Kind1)

	obj, freeObj := alloc.New(server.Object{})
	defer freeObj()
	obj.NetCode = 0x2345

	// Positive Z -> op 94 (4-byte sprite state packet).
	obj.Field5 = 0
	obj.ZVal = 12.75
	require.Equal(t, int32(1), nox_xxx_netReportUnitHeight_4D9020(int32(pl), asObjectC(obj)))
	require.Equal(t, []byte{94, 0x45, 0x23, 12}, popCli())

	// Zero Z -> op 94, state 0.
	obj.ZVal = 0
	require.Equal(t, int32(1), nox_xxx_netReportUnitHeight_4D9020(int32(pl), asObjectC(obj)))
	require.Equal(t, []byte{94, 0x45, 0x23, 0}, popCli())

	// Negative Z -> op 95, state = uint8(int64(-Z)).
	obj.ZVal = -19.5
	require.Equal(t, int32(1), nox_xxx_netReportUnitHeight_4D9020(int32(pl), asObjectC(obj)))
	require.Equal(t, []byte{95, 0x45, 0x23, 19}, popCli())

	// Separate 6-byte height branch (Field5 & 0x20 != 0) -> op 0x9F.
	obj.Field5 = 0x20
	obj.ZVal = 7.0
	obj.Field27 = 3.0
	obj.Field29 = math.Float32bits(9.0)
	require.Equal(t, int32(1), nox_xxx_netReportUnitHeight_4D9020(int32(pl), asObjectC(obj)))
	require.Equal(t, []byte{0x9F, 0x45, 0x23, 7, 3, 9}, popCli())
}
