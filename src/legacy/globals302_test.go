package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestSmallLegacyFiles302(t *testing.T) {
	s := newTestServer(t)
	cl := &client.Client{Server: s}
	oldGetClient := GetClient
	GetClient = func() Client {
		return &testClient253{c: cl}
	}
	defer func() { GetClient = oldGetClient }()
	g1049864 := cvar(ctestvar_dword_5d4594_1049864_301()).restored(t)
	gNetCode := cvar(ctestvar_nox_player_netCode_302()).restored(t)
	gWinArr := cvar(ctestvar_nox_windows_arr_302()).restored(t)
	mem852978 := cvar(memmap.PtrOff(0x852978, 8), 4).restored(t)
	mem1063100 := cvar(memmap.PtrOff(0x5D4594, 1063100), 64).restored(t)
	mem1084036 := cvar(memmap.PtrOff(0x5D4594, 1084036), 4).restored(t)
	_ = mem852978
	_ = mem1063100
	_ = mem1084036

	h := sha1.New()

	// 1. nox_client_invAlterWeapon_4672C0 (early return when *getMemU32Ptr(0x852978, 8) == 0)
	*memmap.PtrUint32(0x852978, 8) = 0
	ctest_nox_client_invAlterWeapon_4672C0()

	// 2. sub_467470
	for i := int32(0); i < 8; i++ {
		r := ctest_sub_467470(i, float32(i)*1.25+0.5)
		fmt.Fprintf(h, "%d:%x,", r, memmap.Uint32(0x5D4594, uintptr(1063100+4*i)))
	}

	// 3. sub_467C10 (when dword_5d4594_1049864 == 6 -> 1)
	stU32(g1049864.ptr(0), 0, 6)
	fmt.Fprintf(h, "%d,", ctest_sub_467C10())

	// 4. nox_xxx_cmdSayDo_46A4B0 (whitespace-only string -> returns len without sending)
	{
		ws, freeWs := alloc.Calloc(1, 16)
		defer freeWs()
		stU16(ws, 0, ' ')
		stU16(ws, 2, ' ')
		stU16(ws, 4, ' ')
		stU16(ws, 6, 0)
		stU32(gNetCode.ptr(0), 0, 0)
		fmt.Fprintf(h, "%d,", ctest_nox_xxx_cmdSayDo_46A4B0(ws, 0))
	}

	// 5. sub_46A7E0 & sub_46A820
	fmt.Fprintf(h, "%d,%d,",
		ctest_sub_46A7E0(nil, 21, 1, 0),
		ctest_sub_46A820(0, 0, 0, 0),
	)

	// 6. sub_46E170 (nil / zero max width)
	fmt.Fprintf(h, "%v,", ctest_sub_46E170(nil) == nil)
	*memmap.PtrUint32(0x5D4594, 1084036) = 0
	ws2, freeWs2 := alloc.Calloc(1, 8)
	defer freeWs2()
	stU16(ws2, 0, 'A')
	fmt.Fprintf(h, "%v,", ctest_sub_46E170(ws2) == nil)

	// 7. sub_470DE0
	stU32(gNetCode.ptr(0), 0, 0)
	fmt.Fprintf(h, "%d,", ctest_sub_470DE0())
	stU32(gNetCode.ptr(0), 0, 42)
	stU32(gWinArr.ptr(0), 4, 0) // field_1 = 0
	fmt.Fprintf(h, "%d,", ctest_sub_470DE0())
	stU32(gWinArr.ptr(0), 4, 50)  // field_1 = 50
	stU32(gWinArr.ptr(0), 8, 100) // field_2 = 100 -> 2*100/5 = 40 <= 50
	fmt.Fprintf(h, "%d,", ctest_sub_470DE0())

	// 8. sub_470E90
	for _, msg := range []int32{8, 12, 16, 0, 99} {
		fmt.Fprintf(h, "%d,", ctest_sub_470E90(0, msg))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "8995be6336bd6889492fd838679d0a6abbfe2ba1"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
