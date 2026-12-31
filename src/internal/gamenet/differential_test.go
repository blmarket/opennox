package gamenet

import (
	"bytes"
	"errors"
	"net/netip"
	"strings"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
)

func TestDifferentialExtensionRoundTrip(t *testing.T) {
	// IsExtension boundary checks.
	if IsExtension(nil) || IsExtension([]byte{0x3a}) || IsExtension([]byte{0x3a, 0x00}) || IsExtension([]byte{0xf1, 0x3a}) {
		t.Fatal("IsExtension accepted invalid header")
	}
	if !IsExtension([]byte{0x3a, 0xf1}) || !IsExtension([]byte{0x3a, 0xf1, 0x02, 0x00}) {
		t.Fatal("IsExtension rejected valid header")
	}

	var sent []byte
	send := SendRaw(func(data []byte) int {
		sent = append([]byte(nil), data...)
		return len(data)
	})

	assertExt := func(name string, n int, wantBytes []byte, wantMsg Extension) {
		t.Helper()
		if n != len(wantBytes) || !bytes.Equal(sent, wantBytes) {
			t.Fatalf("%s: sent (%d) %x, want (%d) %x", name, n, sent, len(wantBytes), wantBytes)
		}
		got, ok := DecodeExtension(sent)
		if !ok || got != wantMsg {
			t.Fatalf("%s: DecodeExtension = (%+v, %v), want (%+v, true)", name, got, ok, wantMsg)
		}
	}

	assertExt("DropTrap",
		send.DropTrap(0xdeadbeef),
		[]byte{0x3a, 0xf1, byte(DropTrap), 0, 0xef, 0xbe, 0xad, 0xde},
		Extension{Op: DropTrap, Player: 0xdeadbeef},
	)
	assertExt("WeaponRoll/keyboard=false",
		send.WeaponRoll(0x01020304, 0x05, false),
		[]byte{0x3a, 0xf1, byte(WeaponRoll), 0, 0x04, 0x03, 0x02, 0x01, 0x05},
		Extension{Op: WeaponRoll, Player: 0x01020304, Direction: 0x05, Keyboard: false},
	)
	assertExt("WeaponRoll/keyboard=true",
		send.WeaponRoll(0x05060708, 0x03, true),
		[]byte{0x3a, 0xf1, byte(WeaponRoll), 0, 0x08, 0x07, 0x06, 0x05, 0x13},
		Extension{Op: WeaponRoll, Player: 0x05060708, Direction: 0x03, Keyboard: true},
	)
	assertExt("WeaponSound",
		send.WeaponSound(),
		[]byte{0x3a, 0xf1, byte(WeaponSound), 0},
		Extension{Op: WeaponSound},
	)

	// ServerName short and truncated (>18 bytes).
	shortWant := make([]byte, 22)
	copy(shortWant, []byte{0x3a, 0xf1, byte(ServerName), 0})
	copy(shortWant[4:], "NoxSrv")
	assertExt("ServerName/short",
		send.ServerName("NoxSrv"),
		shortWant,
		Extension{Op: ServerName, Text: "NoxSrv"},
	)

	longName := "0123456789ABCDEFGH"
	longWant := append([]byte{0x3a, 0xf1, byte(ServerName), 0}, longName...)
	assertExt("ServerName/truncated",
		send.ServerName(longName+"EXTRA"),
		longWant,
		Extension{Op: ServerName, Text: longName},
	)

	// All text extension opcodes decode NUL-terminated C strings.
	for _, op := range []ExtensionOp{PlayerInfo, Notification, ServerName, Message, PlayerInfoUpdate} {
		pkt := []byte{0x3a, 0xf1, byte(op), 0, 'h', 'i', 0, 'x'}
		got, ok := DecodeExtension(pkt)
		if !ok || got.Op != op || got.Text != "hi" {
			t.Fatalf("op %d: got=(%+v, %v)", op, got, ok)
		}
	}

	// Rejection cases: short buffers, bad magic, truncated payloads, unknown opcodes.
	invalid := [][]byte{
		nil,
		{0x3a},
		{0x3a, 0xf1},
		{0x3a, 0xf1, 0x02},
		{0x00, 0x00, 0x02, 0x00},
		{0x3a, 0xf1, byte(DropTrap), 0, 1, 2, 3},
		{0x3a, 0xf1, byte(WeaponRoll), 0, 1, 2, 3},
		{0x3a, 0xf1, byte(WeaponRoll), 0, 1, 2, 3, 4},
		{0x3a, 0xf1, 1, 0},
		{0x3a, 0xf1, 3, 0},
		{0x3a, 0xf1, 0xff, 0x7f},
	}
	for _, pkt := range invalid {
		if got, ok := DecodeExtension(pkt); ok {
			t.Fatalf("DecodeExtension(%x) unexpectedly succeeded: %+v", pkt, got)
		}
	}
}

func TestDifferentialJoinAndDialog(t *testing.T) {
	addr := netip.MustParseAddrPort("192.0.2.10:18590")

	// Join with NoSolo=false and nil error.
	var gotAddr netip.AddrPort
	var gotBuf []byte
	j1 := Join{
		Name:    "Hero",
		Class:   2,
		Field55: 9,
		Serial:  "SER-123",
		Version: 0x11223344,
		Team:    0x55667788,
		Field88: "fld88",
		NoSolo:  false,
	}
	err := j1.Send(func(dst netip.AddrPort, b []byte) (int, error) {
		gotAddr = dst
		gotBuf = append([]byte(nil), b...)
		return len(b), nil
	}, addr)
	if err != nil {
		t.Fatalf("Join.Send failed: %v", err)
	}
	if gotAddr != addr || len(gotBuf) != 100 {
		t.Fatalf("Join.Send addr=%v len=%d", gotAddr, len(gotBuf))
	}
	if gotBuf[2] != byte(netmsg.MSG_SERVER_TRY_JOIN) || gotBuf[54] != 2 || gotBuf[55] != 9 || gotBuf[98] != 0 {
		t.Fatalf("Join header/flags mismatch: %x", gotBuf)
	}
	if string(gotBuf[56:64]) != "SER-123\x00" || string(gotBuf[88:94]) != "fld88\x00" {
		t.Fatalf("Join strings mismatch: %x", gotBuf)
	}

	// Join with NoSolo=true, long UTF-16 name truncation, and propagated error.
	sendErr := errors.New("network unreachable")
	j2 := Join{
		Name:    strings.Repeat("Ω", 30),
		Class:   1,
		Field55: 3,
		Serial:  strings.Repeat("A", 30),
		Version: 0x01020304,
		Team:    0x05060708,
		Field88: "0123456789EXTRA",
		NoSolo:  true,
	}
	err = j2.Send(func(dst netip.AddrPort, b []byte) (int, error) {
		gotBuf = append([]byte(nil), b...)
		return 0, sendErr
	}, addr)
	if !errors.Is(err, sendErr) {
		t.Fatalf("Join.Send err=%v, want %v", err, sendErr)
	}
	if gotBuf[98] != 1 || gotBuf[52] != 0xa9 || gotBuf[53] != 0x03 || gotBuf[54] != 1 {
		t.Fatalf("Join truncation/NoSolo mismatch: %x", gotBuf)
	}
	if string(gotBuf[56:80]) != strings.Repeat("A", 24) || string(gotBuf[88:98]) != "0123456789" {
		t.Fatalf("Join field truncation mismatch: %x", gotBuf)
	}

	// Dialog with default portrait and round-trip decode (including trailing bytes).
	var dlgBuf []byte
	queue := func(player int, data []byte, a, c int) int {
		if player != 5 || a != 0 || c != 1 {
			t.Fatalf("unexpected queue params: player=%d a=%d c=%d", player, a, c)
		}
		dlgBuf = append([]byte(nil), data...)
		return 99
	}
	dDefault := Dialog{Text: "hello", Speaker: "Mage", Sound: 0x0a0b0c0d, Flags: 0x03}
	if res := dDefault.Send(queue, 5); res != 99 {
		t.Fatalf("Dialog.Send result = %d, want 99", res)
	}
	if len(dlgBuf) != DialogSize {
		t.Fatalf("Dialog len = %d, want %d", len(dlgBuf), DialogSize)
	}
	wantDecoded := dDefault
	wantDecoded.Portrait = "ShopKeeperPic"
	if got, ok := DecodeDialog(append(append([]byte(nil), dlgBuf...), 0xaa, 0xbb)); !ok || got != wantDecoded {
		t.Fatalf("DecodeDialog = (%+v, %v), want (%+v, true)", got, ok, wantDecoded)
	}

	// Dialog with explicit portrait and field truncation.
	dCustom := Dialog{
		Text:     strings.Repeat("t", 40),
		Speaker:  strings.Repeat("s", 40),
		Sound:    7,
		Portrait: "WizardPic",
		Flags:    0x80,
	}
	dCustom.Send(queue, 5)
	gotCustom, ok := DecodeDialog(dlgBuf)
	if !ok || gotCustom.Text != strings.Repeat("t", 32) || gotCustom.Speaker != strings.Repeat("s", 31) ||
		gotCustom.Sound != 7 || gotCustom.Portrait != "WizardPic" || gotCustom.Flags != 0x80 {
		t.Fatalf("DecodeDialog custom = (%+v, %v)", gotCustom, ok)
	}
	if dlgBuf[96] != 0 || dlgBuf[97] != 0 {
		t.Fatalf("Dialog speaker terminator bytes not zero: %x %x", dlgBuf[96], dlgBuf[97])
	}

	// DecodeDialog rejection paths: short, wrong opcode, wrong sub-opcode.
	if _, ok := DecodeDialog(dlgBuf[:DialogSize-1]); ok {
		t.Fatal("DecodeDialog accepted truncated buffer")
	}
	badOp := append([]byte(nil), dlgBuf...)
	badOp[0] ^= 0xff
	if _, ok := DecodeDialog(badOp); ok {
		t.Fatal("DecodeDialog accepted wrong opcode")
	}
	badSub := append([]byte(nil), dlgBuf...)
	badSub[1] = DialogOpen + 1
	if _, ok := DecodeDialog(badSub); ok {
		t.Fatal("DecodeDialog accepted wrong sub-opcode")
	}
}

func TestDifferentialPacketEncoders(t *testing.T) {
	if got, want := EncodeAlias(0, 0, 0, 0), [10]byte{byte(netmsg.MSG_NEW_ALIAS)}; got != want {
		t.Fatalf("EncodeAlias zero: got %x, want %x", got, want)
	}
	if got, want := EncodeAlias(0xfe, 0x1234, 0xabcd, 0x10203040),
		[10]byte{byte(netmsg.MSG_NEW_ALIAS), 0xfe, 0x34, 0x12, 0xcd, 0xab, 0x40, 0x30, 0x20, 0x10}; got != want {
		t.Fatalf("EncodeAlias values: got %x, want %x", got, want)
	}

	if got, want := EncodeSpriteState(0x39, 0x4567, 0x89), [4]byte{0x39, 0x67, 0x45, 0x89}; got != want {
		t.Fatalf("EncodeSpriteState: got %x, want %x", got, want)
	}

	if got, want := EncodeUnitHeight(0x0000, 0, 0, 0), [6]byte{byte(netmsg.MSG_FX_DELTAZ_SPELL_START)}; got != want {
		t.Fatalf("EncodeUnitHeight zero: got %x, want %x", got, want)
	}
	if got, want := EncodeUnitHeight(0xbeef, 10, 20, 30), [6]byte{byte(netmsg.MSG_FX_DELTAZ_SPELL_START), 0xef, 0xbe, 10, 20, 30}; got != want {
		t.Fatalf("EncodeUnitHeight values: got %x, want %x", got, want)
	}
}
