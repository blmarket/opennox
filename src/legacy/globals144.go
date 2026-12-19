package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1548700;
*/
import "C"
import (
	"encoding/binary"
	"unsafe"
)

// Functions of the reports of the latencies to all the players, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

// latencyPlayer is the player (at 1548700) of the reports of the latencies.
func latencyPlayer() *nox_playerInfo {
	return (*nox_playerInfo)(intPtr(C.int(C.dword_5d4594_1548700)))
}

// setLatencyPlayer sets the player of the reports of the latencies to p, or the first for none.
func setLatencyPlayer(p *nox_playerInfo) *nox_playerInfo {
	if p == nil {
		p = nox_common_playerInfoGetFirst_416EA0()
	}
	C.dword_5d4594_1548700 = C.uint32_t(uintptr(unsafe.Pointer(p)))
	return p
}

//export nox_xxx_netReportAllLatency_4D3050
func nox_xxx_netReportAllLatency_4D3050() *C.char {
	// Reports (0xD7) the latency of the next player (of the last at 1548700, but the host 31, of a
	// ping, of 32 at most) to all the players. Its result is of none.
	var res *nox_playerInfo
	if latencyPlayer() == nil {
		res = setLatencyPlayer(nil)
	} else {
		res = setLatencyPlayer(nox_common_playerInfoGetNext_416EE0(latencyPlayer()))
	}
	if res == nil {
		return nil
	}
	// (As the C code: of a player, the next are never none.)
	for k := 0; AsPlayerP(unsafe.Pointer(res)).PlayerInd != 31 && k < 32; k++ {
		if sub_554240(int(AsPlayerP(unsafe.Pointer(res)).PlayerInd)) != 0 {
			break
		}
		res = setLatencyPlayer(nox_common_playerInfoGetNext_416EE0(latencyPlayer()))
	}
	var b [5]byte
	b[0] = 0xD7
	binary.LittleEndian.PutUint16(b[1:], uint16(AsPlayerP(unsafe.Pointer(res)).NetCodeVal))
	binary.LittleEndian.PutUint16(b[3:], uint16(sub_554240(int(AsPlayerP(unsafe.Pointer(res)).PlayerInd))))
	for i := nox_common_playerInfoGetFirst_416EA0(); i != nil; i = nox_common_playerInfoGetNext_416EE0(i) {
		nox_netlist_addToMsgListCli_40EBC0(int(AsPlayerP(unsafe.Pointer(i)).PlayerInd), 1, (*C.uchar)(unsafe.Pointer(&b[0])), 5)
	}
	return nil
}
