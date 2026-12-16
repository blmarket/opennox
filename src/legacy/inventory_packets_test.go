package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestInventoryControlsLayout(t *testing.T) {
	parent, free := alloc.New(gui.Window{})
	defer free()
	images, freeImages := alloc.New([4]uint32{})
	defer freeImages()
	data, freeData := alloc.New(gui.WindowData{})
	defer freeData()
	require.EqualValues(t, 332, unsafe.Sizeof(*data))
	require.EqualValues(t, 4, unsafe.Alignof(*data))
	for _, i := range []int{0, 2} {
		enabled, highlighted := unsafe.Pointer(&images[i]), unsafe.Pointer(&images[i+1])
		*data = inventoryButtonData(parent, noxrender.ImageHandle(enabled), noxrender.ImageHandle(highlighted))
		var want [83]uint32
		want[2] = 1
		want[4] = uint32(uintptr(unsafe.Pointer(parent)))
		want[8] = uint32(uintptr(enabled))
		want[10] = uint32(uintptr(highlighted))
		want[14] = want[10]
		want[17] = 0x80000000
		require.Equal(t, want, *(*[83]uint32)(data.C()))
		data.Field0 = 123
	}
	var slider gui.SliderData
	*data, slider = inventorySliderData(parent)
	var want [83]uint32
	want[2] = 8
	want[4] = uint32(uintptr(unsafe.Pointer(parent)))
	for _, i := range []int{5, 7, 9, 11, 13} {
		want[i] = 0x80000000
	}
	require.Equal(t, want, *(*[83]uint32)(data.C()))
	require.EqualValues(t, 16, unsafe.Sizeof(slider))
	require.Equal(t, [4]uint32{0, 850, 0, 0}, *(*[4]uint32)(unsafe.Pointer(&slider)))
}

func TestChatPacketWire(t *testing.T) {
	var p chatPacket
	require.EqualValues(t, 520, unsafe.Sizeof(p))
	p.init(0x1234, 0xabcd, 0x6789, 0x4567, 2, true)
	p.Text[0] = 'a'
	raw := (*[520]byte)(unsafe.Pointer(&p))
	require.Equal(t, []byte{0xa8, 0x34, 0x12, 2, 0xcd, 0xab, 0x89, 0x67, 2, 0x67, 0x45, 'a', 0}, raw[:p.size()])
	p.init(0x1234, 0xffff, 0xffff, 0, 2, false)
	p.Flags |= 1
	p.Text[0], p.Text[1] = 0x42, 0x04
	require.Equal(t, []byte{0xa8, 0x34, 0x12, 5, 255, 255, 255, 255, 2, 0, 0, 0x42, 4, 0, 0}, raw[:p.size()])
	p.setPosition(1, 2)
	require.Equal(t, []byte{1, 0, 2, 0}, raw[4:8])
}

func TestPickupDataLayout(t *testing.T) {
	data, free := newPickupData()
	defer free()
	require.EqualValues(t, 20, unsafe.Sizeof(*data))
	require.EqualValues(t, 16, unsafe.Offsetof(data.Field16))
	var d client.Drawable
	require.EqualValues(t, 432, unsafe.Offsetof(d.Union))
	require.EqualValues(t, 20, unsafe.Sizeof(d.Union))
	words := (*[5]uint32)(unsafe.Pointer(&d.Union))
	setPickupData(&d, data)
	want := [5]uint32{0, 0, 0, 0, 0xffffffff}
	require.Equal(t, want, *words)
	mods, freeMods := alloc.New([4]server.ModifierEff{})
	defer freeMods()
	for i := range mods {
		data.Modifiers[i] = &mods[i]
		want[i] = uint32(uintptr(unsafe.Pointer(&mods[i])))
	}
	setPickupData(&d, data)
	require.Equal(t, want, *words)
}

func TestRankListDataLayout(t *testing.T) {
	draw, opts := rankListData(0x1234, 0xabcdef)
	require.EqualValues(t, 56, unsafe.Sizeof(opts))
	require.Equal(t, [14]uint32{0x12340040, 0, 1}, *(*[14]uint32)(unsafe.Pointer(&opts)))
	var want [83]uint32
	want[2], want[17] = 32, 0xabcdef
	for _, i := range []int{5, 7, 9, 11, 13} {
		want[i] = 0x80000000
	}
	require.Equal(t, want, *(*[83]uint32)(draw.C()))
	var label gui.StaticTextData
	require.EqualValues(t, 12, unsafe.Sizeof(label))
	require.EqualValues(t, 0, unsafe.Offsetof(label.Text))
	require.EqualValues(t, 4, unsafe.Offsetof(label.Center))
	require.EqualValues(t, 8, unsafe.Offsetof(label.Glow))
}

func TestMessageText(t *testing.T) {
	a, freeA := newMessageText()
	defer freeA()
	b, freeB := newMessageText()
	defer freeB()
	require.EqualValues(t, 512, unsafe.Sizeof(*a))
	a.setTeamName([]byte{0x41, 0, 0x42, 4})
	require.EqualValues(t, 0x41, a[0])
	require.EqualValues(t, 0x442, a[1])
	a.setTeamName(nil)
	require.Zero(t, a[0])
	var longest [510]byte
	longest[508], longest[509] = 0x12, 0x34
	a[255] = 1
	a.setTeamName(longest[:])
	require.EqualValues(t, 0x3412, a[254])
	require.Zero(t, a[255])
	require.Zero(t, *b)
}

func TestEmptyModifierIDs(t *testing.T) {
	ids, free := emptyModifierIDs()
	defer free()
	require.Equal(t, [4]byte{255, 255, 255, 255}, *ids)
	var entry server.EquipmentData
	require.EqualValues(t, 4, unsafe.Offsetof(entry.Field4))
	require.EqualValues(t, 16, unsafe.Sizeof(entry.Field4))
}

func TestTimerRequest(t *testing.T) {
	op, free := newTimerRequest()
	defer free()
	require.EqualValues(t, 0xd4, *op)
}

func TestTradeAndGuidePackets(t *testing.T) {
	buy := tradeRequest{Op: 0xc9, Action: 22, Item: 0x1234}
	require.EqualValues(t, 4, unsafe.Sizeof(buy))
	require.Equal(t, [4]byte{0xc9, 22, 0x34, 0x12}, *(*[4]byte)(unsafe.Pointer(&buy)))
	qty := tradeQuantity{tradeRequest: tradeRequest{Op: 0xc9, Action: 23, Item: 0x1234}, Quantity: 255}
	require.Equal(t, [5]byte{0xc9, 23, 0x34, 0x12, 255}, *(*[5]byte)(unsafe.Pointer(&qty)))
	guide := guideRequest{Kind: 7}
	guide.setUnit(0xabcd)
	require.EqualValues(t, 4, unsafe.Sizeof(guide))
	require.Equal(t, [4]byte{0xe2, 0xcd, 0xab, 7}, *(*[4]byte)(unsafe.Pointer(&guide)))
	member := teamMemberPacket{teamCommand: makeTeamCommand(1, 5), Member: 0x1234, TypeID: 0x6789}
	require.Equal(t, [10]byte{0xc4, 1, 5, 0, 0, 0, 0x34, 0x12, 0x89, 0x67}, *(*[10]byte)(unsafe.Pointer(&member)))
}

func TestOrbEndpoints(t *testing.T) {
	var p orbEndpoints
	p.setPacked(0xfffe0001, 0x12348000)
	require.EqualValues(t, 8, unsafe.Sizeof(p))
	require.Equal(t, orbEndpoints{TargetX: 1, TargetY: 65534, X: 32768, Y: 0x1234}, p)
	require.Equal(t, [4]uint16{1, 65534, 32768, 0x1234}, *(*[4]uint16)(unsafe.Pointer(&p)))
}

func TestLegacyPacketLayouts(t *testing.T) {
	player := tradePlayerPacket{Op: 0xc9, Action: 13, Unit: 0x1234, Name: [25]uint16{0x442}, Account: [32]byte{'a'}}
	require.EqualValues(t, 86, unsafe.Sizeof(player))
	require.Equal(t, [86]byte{0xc9, 13, 0x34, 0x12, 0x42, 4, 54: 'a'}, *(*[86]byte)(unsafe.Pointer(&player)))
	name := tradeNamePacket{Op: 0xc9, Action: 12, Name: player.Name}
	require.EqualValues(t, 52, unsafe.Sizeof(name))
	require.Equal(t, [52]byte{0xc9, 12, 0x42, 4}, *(*[52]byte)(unsafe.Pointer(&name)))
	cost := tradeCostPacket{tradeRequest: tradeRequest{Op: 0xc9, Action: 29, Item: 0x1234}, Cost: 0xabcde}
	require.EqualValues(t, 8, unsafe.Sizeof(cost))
	require.Equal(t, [8]byte{0xc9, 29, 0x34, 0x12, 0xde, 0xbc, 0x0a, 0}, *(*[8]byte)(unsafe.Pointer(&cost)))
	pass := serverPasswordPacket{Password: [9]uint16{'1', 7: '8'}}
	require.EqualValues(t, 22, unsafe.Sizeof(pass))
	require.Equal(t, [22]byte{4: '1', 18: '8'}, *(*[22]byte)(unsafe.Pointer(&pass)))
	var selection inventorySelection
	require.EqualValues(t, 8, unsafe.Sizeof(selection))
	require.EqualValues(t, 4, unsafe.Offsetof(selection.Index))
}

func TestSaveGamePlayer(t *testing.T) {
	var info server.SaveGameInfo
	info.Player.SkinColor = packedPlayerColor(0x1234, 0xab)
	info.Player.BeardColor = packedPlayerColor(0x5678, 0xcd)
	info.Player.NameBuf[0] = 0x442
	info.Player.PlayerClassVal = 2
	info.Field1276 = 1
	require.EqualValues(t, 4, unsafe.Offsetof(info.PathBuf))
	require.EqualValues(t, 1278, unsafe.Offsetof(info.Stage)+1)
	require.Equal(t, [1278]byte{1204: 0x34, 0x12, 0xab, 1216: 0x78, 0x56, 0xcd, 1224: 0x42, 4, 1274: 2, 1276: 1}, *(*[1278]byte)(unsafe.Pointer(&info)))
}

func TestLegacyArgumentLayouts(t *testing.T) {
	var target server.SpellAcceptArg
	require.EqualValues(t, 12, unsafe.Sizeof(target))
	require.EqualValues(t, 4, unsafe.Offsetof(target.Pos))
	var mod server.Modifier
	require.EqualValues(t, 88, unsafe.Sizeof(mod))
	require.EqualValues(t, 4, unsafe.Offsetof(mod.TypeInd))
	require.EqualValues(t, 64, unsafe.Offsetof(mod.DamageCoeffOrArmor64))
	var pl server.Player
	base := uintptr(unsafe.Pointer(&pl))
	require.EqualValues(t, 2268, uintptr(unsafe.Pointer(&pl.Info().Colors.Pants))-base)
	require.EqualValues(t, 2272, uintptr(unsafe.Pointer(&pl.Info().Colors.Shoes2))-base)
}
