package client

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/player"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/server"
)

func newTestNetClient(t *testing.T, c *Client) *netstr.Client {
	t.Helper()
	ns, err := c.Server.NetStr.NewClient(&netstr.Options{
		Max: 1,
	})
	require.NoError(t, err)
	// Fast no-op sleep so WaitServerResponse never stalls in tests.
	c.Server.NetStr.Sleep = func(time.Duration) {}
	return ns
}

func TestDifferentialNetworkPacketsAndXfer(t *testing.T) {
	origWait := waitServerResponse
	origGameFlags := noxflags.GetGame()
	t.Cleanup(func() {
		waitServerResponse = origWait
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(origGameFlags)
	})

	c := newTestClient(t, nil)
	c.Server.SetTickRate(30)
	c.Objs.Init(4)
	t.Cleanup(func() { c.Objs.Free() })
	c.Conn = newTestNetClient(t, c)

	// Simple send helpers.
	require.Equal(t, 1, c.Nox_xxx_netSendClientReady_43C9F0())
	require.Equal(t, 1, c.Nox_xxx_netKeepAliveSocket_43CA20())
	require.Equal(t, 1, c.Nox_xxx_netRequestMap_43CA50())
	require.Equal(t, 1, c.Nox_xxx_netMapReceived_43CA80())

	// Wait-response send helpers: success paths (real WaitServerResponse returns 0).
	require.Equal(t, 1, c.Nox_xxx_cliSendCancelMap_43CAB0())
	require.Equal(t, 1, c.Nox_xxx_netSendIncomingClient_43CB00())
	require.Equal(t, 1, c.Nox_xxx_cliSendOutgoingClient_43CB50())

	// Wait-response send helpers: failure paths via seam.
	waitServerResponse = func(_ *netstr.Client, _ int, _ int, _ netstr.RecvFlags) int {
		return -23
	}
	require.Equal(t, 0, c.Nox_xxx_cliSendCancelMap_43CAB0())
	require.Equal(t, 0, c.Nox_xxx_netSendIncomingClient_43CB00())
	require.Equal(t, 0, c.Nox_xxx_cliSendOutgoingClient_43CB50())
	waitServerResponse = origWait

	var lf uint32
	var lf16 uint16
	pli := ntype.PlayerInd(0)
	cur := CurPlayerInfo{Connected: true, Class: player.Warrior}

	// MSG_SERVER_CLOSE_ACK.
	n, ok, err := c.OnClientPacketOpSub(pli, netmsg.MSG_SERVER_CLOSE_ACK, []byte{byte(netmsg.MSG_SERVER_CLOSE_ACK)}, &lf, &lf16, cur)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, 1, n)

	// MSG_STAT_MULTIPLIERS: decode error & valid.
	_, ok, err = c.OnClientPacketOpSub(pli, netmsg.MSG_STAT_MULTIPLIERS, []byte{byte(netmsg.MSG_STAT_MULTIPLIERS)}, &lf, &lf16, cur)
	require.Error(t, err)
	require.False(t, ok)

	statMsg := &noxnet.MsgStatMult{Health: 1.5, Mana: 1.25, Strength: 2.0, Speed: 1.1}
	statBuf, err := netmsg.Append(nil, statMsg)
	require.NoError(t, err)
	n, ok, err = c.OnClientPacketOpSub(pli, netmsg.MSG_STAT_MULTIPLIERS, statBuf, &lf, &lf16, cur)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, len(statBuf), n)

	// MSG_DESTROY_WALL: decode error & valid (connected & !GameHost).
	_, ok, err = c.OnClientPacketOpSub(pli, netmsg.MSG_DESTROY_WALL, []byte{byte(netmsg.MSG_DESTROY_WALL)}, &lf, &lf16, cur)
	require.Error(t, err)
	require.False(t, ok)

	noxflags.UnsetGame(noxflags.GameHost)
	wallBuf, err := netmsg.Append(nil, &noxnet.MsgWallDestroy{ID: 7})
	require.NoError(t, err)
	n, ok, err = c.OnClientPacketOpSub(pli, netmsg.MSG_DESTROY_WALL, wallBuf, &lf, &lf16, cur)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, len(wallBuf), n)

	// MSG_FX_JIGGLE: decode error & valid.
	_, ok, err = c.OnClientPacketOpSub(pli, netmsg.MSG_FX_JIGGLE, []byte{byte(netmsg.MSG_FX_JIGGLE)}, &lf, &lf16, cur)
	require.Error(t, err)
	require.False(t, ok)

	jigBuf, err := netmsg.Append(nil, &noxnet.MsgFxJiggle{Val: 18})
	require.NoError(t, err)
	n, ok, err = c.OnClientPacketOpSub(pli, netmsg.MSG_FX_JIGGLE, jigBuf, &lf, &lf16, cur)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, len(jigBuf), n)
	require.Equal(t, 6, c.Viewport().Jiggle12)

	// MSG_XFER_MSG: decode error & valid.
	_, ok, err = c.OnClientPacketOpSub(pli, netmsg.MSG_XFER_MSG, []byte{byte(netmsg.MSG_XFER_MSG)}, &lf, &lf16, cur)
	require.Error(t, err)
	require.False(t, ok)

	xferBuf, err := netmsg.Append(nil, &netxfer.MsgXfer{Msg: &netxfer.MsgCancel{RecvID: 1}})
	require.NoError(t, err)
	n, ok, err = c.OnClientPacketOpSub(pli, netmsg.MSG_XFER_MSG, xferBuf, &lf, &lf16, cur)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, len(xferBuf), n)

	// Unknown op returns 0, false, nil.
	n, ok, err = c.OnClientPacketOpSub(pli, netmsg.MSG_KEEP_ALIVE, []byte{byte(netmsg.MSG_KEEP_ALIVE)}, &lf, &lf16, cur)
	require.NoError(t, err)
	require.False(t, ok)
	require.Equal(t, 0, n)

	// handleCBORXfer for XferObjectSetLabel.
	dr := c.Objs.New()
	dr.NetCode32 = 42
	c.Objs.List1 = dr
	c.handleCBORXfer(pli, &server.XferObjectSetLabel{
		Object: 42,
		Label:  "Legendary",
		Color:  &server.XferColor{R: 10, G: 20, B: 30, A: 255},
	})
	ext := c.Objs.Ext.GetByNetCode(42)
	require.NotNil(t, ext)
	require.Equal(t, "Legendary", ext.DisplayName)
	require.Equal(t, color.NRGBA{R: 10, G: 20, B: 30, A: 255}, ext.DisplayNameColor)
}

func buildWallDefBlob(name string, brickCnt uint64, dir0SpriteCnt uint64, useExtSprite bool, endMagic uint32) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint32(0)) // skip 4
	appendStr8(&b, name)
	// 14 bytes: Flags32(4) + Field36(4) + Field38(4) + Field40(1) + Health41(1)
	b.Write(make([]byte, 14))
	appendU64Align(&b, brickCnt)
	for i := uint64(0); i < brickCnt; i++ {
		appendStr8(&b, "Brick")
	}
	appendStr8(&b, "OpenSnd")
	appendStr8(&b, "CloseSnd")
	appendStr8(&b, "BreakSnd")
	b.WriteByte(0) // skip 1

	for dir := server.WallDirUp; dir <= server.WallDirLeftHalfArrowUp; dir++ {
		cnt := uint64(0)
		if dir == server.WallDirUp {
			cnt = dir0SpriteCnt
		}
		appendU64Align(&b, cnt)
		for jj := uint64(0); jj < cnt; jj++ {
			for kk := 0; kk < 4; kk++ {
				_ = binary.Write(&b, binary.LittleEndian, int32(10+kk))
				_ = binary.Write(&b, binary.LittleEndian, int32(20+kk))
				if useExtSprite {
					_ = binary.Write(&b, binary.LittleEndian, int32(-1))
					b.WriteByte(1)
					appendStr8(&b, "extwall.pcx")
				} else {
					_ = binary.Write(&b, binary.LittleEndian, int32(5))
				}
			}
		}
	}
	_ = binary.Write(&b, binary.LittleEndian, endMagic)
	return b.Bytes()
}

func TestDifferentialReadWalls(t *testing.T) {
	c := newTestClient(t, nil)
	c.Server.Walls.ResetDefs()

	// 1. No server wall definitions.
	err := c.ReadWalls(makeMemFile(t, buildWallDefBlob("Stone", 0, 0, false, 0x454E4420)))
	require.ErrorContains(t, err, "no server wall definitions")

	// Register two server wall defs so the loop skips index 0 and matches index 1.
	require.NoError(t, c.Server.Walls.ReadWall(makeMemFile(t, buildWallDefBlob("OtherWall", 0, 0, false, 0x454E4420))))
	require.NoError(t, c.Server.Walls.ReadWall(makeMemFile(t, buildWallDefBlob("Stone", 1, 1, false, 0x454E4420))))

	// 2. Wall definition not found.
	err = c.ReadWalls(makeMemFile(t, buildWallDefBlob("Missing", 0, 0, false, 0x454E4420)))
	require.ErrorContains(t, err, "wall definition not found")

	// 3. Too many wall sub defs (> len(Brick43) == 8).
	err = c.ReadWalls(makeMemFile(t, buildWallDefBlob("Stone", 9, 0, false, 0x454E4420)))
	require.ErrorContains(t, err, "too many wall sub defs")

	// 4. Too many wall sprite defs (>= 16).
	err = c.ReadWalls(makeMemFile(t, buildWallDefBlob("Stone", 1, 16, false, 0x454E4420)))
	require.ErrorContains(t, err, "too many wall sprite defs")

	// 5. Missing END section marker.
	err = c.ReadWalls(makeMemFile(t, buildWallDefBlob("Stone", 1, 1, true, 0xDEADBEEF)))
	require.ErrorContains(t, err, "expected section end")

	// 6. Full valid parse with both external (-1) and indexed (>=0) sprite refs.
	err = c.ReadWalls(makeMemFile(t, buildWallDefBlob("Stone", 1, 1, true, 0x454E4420)))
	require.NoError(t, err)
	def := c.Server.Walls.DefByInd(1)
	require.NotNil(t, def)
	require.Equal(t, image.Pt(10, 20), def.DrawOffs752[0][server.WallDirUp][0])
	require.Equal(t, image.Pt(13, 23), def.DrawOffs752[3][server.WallDirUp][0])
	require.Equal(t, unsafe.Pointer(nil), def.Sprite8432[0][server.WallDirUp][0])
}
