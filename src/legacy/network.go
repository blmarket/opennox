package legacy

import (
	"encoding/binary"
	"net/netip"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/server"
)

var (
	NetworkLogPrint                   func(str string)
	ClientSetServerHost               func(addr string)
	Nox_client_joinGame_438A90        func() int
	SendXXX_5550D0                    func(addr netip.AddrPort, data []byte) (int, error)
	Nox_xxx_netStatsMultiplier_4D9C20 func(a1p *server.Object) int
	Sub_554240                        func(a1 ntype.PlayerInd) int
	Nox_xxx_netOnPacketRecvCli_48EA70 func(ind ntype.PlayerInd, buf *byte, sz int) int
	Sub_43C6E0                        func() int
	Sub_43CF40                        func()
	Sub_43CF70                        func()
)

func int2ip(v uint32) netip.Addr {
	var b [4]byte
	binary.NativeEndian.PutUint32(b[:], v)
	return netip.AddrFrom4(b)
}

func ip2int(ip netip.Addr) uint32 {
	if !ip.IsValid() {
		return 0
	}
	b := ip.As4()
	v := *(*uint32)(unsafe.Pointer(&b[0]))
	return v
}

func nox_xxx_networkLog_print(cstr *int8) {
	NetworkLogPrint(GoString(cstr))
}

func nox_client_setServerConnectAddr_435720(addr *int8) {
	ClientSetServerHost(GoString(addr))
}

func nox_client_joinGame_438A90() int { return Nox_client_joinGame_438A90() }

func sub_5550D0(addr int, port uint16, cdata *int8) int {
	buf := unsafe.Slice((*byte)(unsafe.Pointer(cdata)), 22)
	n, err := SendXXX_5550D0(netip.AddrPortFrom(int2ip(uint32(addr)), uint16(port)), buf)
	return convSendToServerErr(n, err)
}

func sub_5545A0() int16 { return int16(GetServer().S().ServerPort()) }

func sub_554230() *int8 { return internCStr(GetServer().S().GetOwnIP()) }

func nox_xxx_netStatsMultiplier_4D9C20(a1p *nox_object_t) int {
	return Nox_xxx_netStatsMultiplier_4D9C20(asObjectS(a1p))
}

func sub_554240(a1 int) int { return Sub_554240(ntype.PlayerInd(a1)) }

func nox_xxx_net_getIP_554200(a1 int) uint32 {
	if a1 < 0 || a1 >= 31 {
		panic("unexpected index")
	}
	var conn *netstr.Conn
	if a1 == 0 {
		conn = GetServer().S().NetStr.Host()
	} else {
		conn = GetServer().S().NetStr.ConnByPlayerInd(ntype.PlayerInd(a1) + 1)
	}
	return ip2int(GetServer().S().GetExtIP(conn))
}

func nox_xxx_netOnPacketRecvCli_48EA70(ind int, buf *byte, sz int) int {
	return Nox_xxx_netOnPacketRecvCli_48EA70(ntype.PlayerInd(ind), buf, sz)
}

func sub_43C6E0() int { return Sub_43C6E0() }

func sub_43CF40() { Sub_43CF40() }

func sub_43CF70() { Sub_43CF70() }

func ClientGetServerPort() int {
	return int(nox_client_getServerPort_43B320())
}

func Sub_43AF90(v int) {
	dword_5d4594_814548 = uint32(v)
}

func Nox_xxx_netSendPacket_4E5030(a1 int, buf []byte, a4, a5, a6 int) int {
	b, free := alloc.CloneSlice(buf)
	defer free()
	return int(nox_xxx_netSendPacket_4E5030(int32(a1), unsafe.Pointer(&b[0]), int32(len(b)), int32(a4), int32(a5), int8(a6)))
}

func Nox_client_getServerAddr_43B300() netip.Addr {
	return int2ip(uint32(nox_client_getServerAddr_43B300()))
}

func Nox_xxx_netSendLineMessage_4D9EB0(u *server.Object, s string) bool {
	_ = netmsg.MSG_TEXT_MESSAGE
	cstr, free := CWString(s)
	defer free()
	return nox_xxx_netSendLineMessage_go(asObjectC(u), cstr) != 0
}

func Nox_server_makeServerInfoPacket_554040(src, dst []byte) int {
	csrc, free := alloc.Make([]byte{}, len(src))
	defer free()
	copy(csrc, src)
	return int(nox_server_makeServerInfoPacket_554040((*int8)(unsafe.Pointer(&src[0])), int32(len(src)), (*int8)(unsafe.Pointer(&dst[0]))))
}

func Sub_40A740() int {
	return int(sub_40A740())
}

func Sub_417DE0() int {
	return int(sub_417DE0())
}

func Nox_xxx_countObserverPlayers_425BF0() int {
	return int(nox_xxx_countObserverPlayers_425BF0())
}

func Sub_43C650() {
	sub_43C650()
}

func Sub_41D6C0() {
	sub_41D6C0()
}

func Sub_49C7A0() {
	sub_49C7A0()
}
func Sub_467CA0() {
	sub_467CA0()
}
func Sub_48D660() {
	sub_48D660()
}
func Sub_40A220() int {
	return int(sub_40A220())
}
func Sub_40A230() uint32 {
	return uint32(sub_40A230())
}

func convSendToServerErr(n int, err error) int {
	if err == client.ErrLobbyNoSocket {
		return -17
	} else if err != nil {
		return -1
	}
	return n
}
func Nox_xxx_netClientSend2_4E53C0(a1 int, a2 unsafe.Pointer, a3 int, a4 int, a5 int) {
	nox_xxx_netClientSend2_4E53C0(int32(a1), a2, int32(a3), int32(a4), int32(a5))
}
func Sub_57B920(a1 unsafe.Pointer) {
	sub_57B920(a1)
}
func Nox_xxx_cliSetSettingsAcquired_4169D0(a1 int) {
	nox_xxx_cliSetSettingsAcquired_4169D0(int32(a1))
}
func Sub_457140(a1 int, a2 *uint16) {
	sub_457140(int32(a1), (*uint16)(unsafe.Pointer(a2)))
}
func Sub_455920(a1 *uint16) {
	sub_455920((*wchar2_t)(unsafe.Pointer(a1)))
}
func Sub_456DF0(a1 int) {
	sub_456DF0(int32(a1))
}
func Sub_455950(a1 *uint16) {
	sub_455950((*uint16)(unsafe.Pointer(a1)))
}
func Nox_xxx_netChangeTeamMb_419570(a1 *server.ObjectTeam, a2 uint32) {
	nox_xxx_netChangeTeamMb_419570(a1.C(), int32(a2))
}
func Sub_49BB80(a1 byte) {
	sub_49BB80(int8(a1))
}
func Nox_xxx_netOnPacketRecvCli_48EA70_switch(a1 ntype.PlayerInd, a2 netmsg.Op, data []byte) int {
	return int(nox_xxx_netOnPacketRecvCli_48EA70_switch(int32(a1), int32(a2), (*uint8)(unsafe.Pointer(&data[0])), int32(len(data))))
}
func Sub_4DDE10(a1 int, a2 *server.Player) {
	sub_4DDE10(int32(a1), (*nox_playerInfo)(a2.C()))
}
func Nox_xxx_netPlayerObjSend_518C30(a1 *server.Object, a2 *server.Object, a3 int, a4 int) int {
	return int(nox_xxx_netPlayerObjSend_518C30(asObjectC(a1), asObjectC(a2), int32(a3), int32(a4)))
}
func Nox_xxx_gameServerReadyMB_4DD180(a1 int) {
	nox_xxx_gameServerReadyMB_4DD180(int32(a1))
}
func Nox_xxx_teamCompare2_419180(t *server.ObjectTeam, id server.TeamID) int {
	return int(nox_xxx_teamCompare2_419180(unsafe.Pointer(t), uint8(id)))
}
func Sub_4D12A0(a1 int) int {
	return int(sub_4D12A0(int32(a1)))
}
func Sub_4D1210(a1 int) {
	sub_4D1210(int32(a1))
}
func Nox_net_importantACK_4E55A0(a1 int, a2 int) {
	nox_net_importantACK_4E55A0(int32(a1), int32(a2))
}
func Sub_4196D0(a1 unsafe.Pointer, a2 *server.Team, a3 int, a4 int) {
	sub_4196D0(a1, a2, int32(a3), int32(a4))
}
func Nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(a1 ntype.PlayerInd, data []byte, a4 *server.Player, a5 *server.Object, a6 *server.PlayerUpdateData) int {
	return int(nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(int32(a1), (*uint8)(unsafe.Pointer(&data[0])), int32(len(data)), (*nox_playerInfo)(a4.C()), asObjectC(a5), a6))
}
func Nox_xxx_netReportAcquireCreature_4D91A0(pli int, obj *server.Object) {
	nox_xxx_netReportAcquireCreature_4D91A0(int32(pli), asObjectC(obj))
}
func Nox_xxx_netSendSimpleObject2_4DF360(pli int, obj *server.Object) {
	nox_xxx_netSendSimpleObject2_4DF360(int32(pli), asObjectC(obj))
}
func Nox_xxx_netCode2ChatBubble_48D850(a1 int) int {
	return int(nox_xxx_netCode2ChatBubble_48D850(int32(a1)))
}

func nox_xxx_netSendLineMessage_go(a1 *nox_object_t, str *uint16) int32 {
	return int32(nox_xxx_netSendLineMessage_4D9EB0(unsafe.Pointer(a1), str))
}
