package gamenet

import (
	"bytes"
	"errors"
	"net/netip"
	"strings"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
)

func TestEncodeAlias(t *testing.T) {
	got := EncodeAlias(7, 0x1234, 0x5678, 0x89abcdef)
	want := [10]byte{0xa5, 7, 0x34, 0x12, 0x78, 0x56, 0xef, 0xcd, 0xab, 0x89}
	if got != want {
		t.Fatalf("alias bytes %x, want %x", got, want)
	}
}

func TestEncodeSpriteState(t *testing.T) {
	cases := []struct {
		name  string
		op    byte
		unit  uint16
		state byte
		want  [4]byte
	}{
		{name: "golden", op: 57, unit: 0xfedc, state: 1, want: [4]byte{0x39, 0xdc, 0xfe, 0x01}},
		{name: "zero", op: 0, unit: 0, state: 0, want: [4]byte{0x00, 0x00, 0x00, 0x00}},
		{name: "max", op: 0xff, unit: 0xffff, state: 0xff, want: [4]byte{0xff, 0xff, 0xff, 0xff}},
		{name: "door", op: 0xb2, unit: 0x1234, state: 0x77, want: [4]byte{0xb2, 0x34, 0x12, 0x77}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := EncodeSpriteState(tc.op, tc.unit, tc.state); got != tc.want {
				t.Fatalf("sprite state bytes %x, want %x", got, tc.want)
			}
		})
	}
}

func TestDialogPacket(t *testing.T) {
	var b []byte
	queue := func(player int, data []byte, a, c int) int {
		if player != 12 || a != 0 || c != 1 {
			t.Fatalf("wrong route: %d %d %d", player, a, c)
		}
		b = data
		return 42
	}
	d := Dialog{Text: "abc", Speaker: "Ω", Sound: 0x12345678, Flags: 7}
	if d.Send(queue, 12) != 42 {
		t.Fatal("lost queue result")
	}
	want := [135]byte{byte(netmsg.MSG_DIALOG), 3, 'a', 'b', 'c', 34: 0xa9, 3, 98: 0x78, 0x56, 0x34, 0x12, 134: 7}
	copy(want[102:], "ShopKeeperPic")
	if !bytes.Equal(b, want[:]) {
		t.Fatalf("dialog bytes %x", b)
	}
	d.Portrait = "ShopKeeperPic"
	if got, ok := DecodeDialog(append(b, 1, 2)); !ok || got != d {
		t.Fatalf("decoded %+v", got)
	}
	for i := range b {
		if _, ok := DecodeDialog(b[:i]); ok {
			t.Fatalf("accepted %d bytes", i)
		}
	}
	b[1] = 4
	if _, ok := DecodeDialog(b); ok {
		t.Fatal("accepted close as open")
	}

	d = Dialog{Text: strings.Repeat("x", 40), Speaker: strings.Repeat("y", 40), Sound: 1, Portrait: "npc", Flags: 2}
	d.Send(queue, 12)
	if b[33] != 'x' || b[94] != 'y' || b[96] != 0 || b[97] != 0 || b[98] != 1 || string(b[102:106]) != "npc\x00" {
		t.Fatalf("dialog truncation %x", b)
	}
}

func TestJoinPacket(t *testing.T) {
	addr := netip.MustParseAddrPort("127.0.0.1:18590")
	j := Join{
		Name: strings.Repeat("Ω", 26), Class: 1, Field55: 2,
		Serial: strings.Repeat("s", 25), Version: 0x04030201, Team: 0x08070605,
		Field88: "0123456789X", NoSolo: true,
	}
	want := [100]byte{2: 14, 54: 1, 55: 2, 80: 1, 2, 3, 4, 5, 6, 7, 8, 98: 1}
	for i := 4; i < 54; i += 2 {
		want[i], want[i+1] = 0xa9, 3
	}
	copy(want[56:80], strings.Repeat("s", 24))
	copy(want[88:98], "0123456789")
	fail := errors.New("send failed")
	send := func(dst netip.AddrPort, b []byte) (int, error) {
		if dst != addr || !bytes.Equal(b, want[:]) {
			t.Fatalf("join %s %x", dst, b)
		}
		return 0, fail
	}
	if err := j.Send(send, addr); err != fail {
		t.Fatalf("lost send error: %v", err)
	}
}

func TestExtensionPacket(t *testing.T) {
	var b []byte
	send := SendRaw(func(data []byte) int { b = data; return len(data) })
	check := func(n int, want []byte, msg Extension) {
		t.Helper()
		if n != len(want) || !bytes.Equal(b, want) {
			t.Fatalf("extension %d %x, want %x", n, b, want)
		}
		if got, ok := DecodeExtension(b); !ok || got != msg {
			t.Fatalf("decoded %+v, want %+v", got, msg)
		}
	}
	check(send.DropTrap(0x11223344), []byte{0x3a, 0xf1, 9, 0, 0x44, 0x33, 0x22, 0x11}, Extension{Op: DropTrap, Player: 0x11223344})
	check(send.WeaponRoll(1, 1, true), []byte{0x3a, 0xf1, 0, 0, 1, 0, 0, 0, 0x11}, Extension{Op: WeaponRoll, Player: 1, Direction: 1, Keyboard: true})
	check(send.WeaponRoll(2, 0, false), []byte{0x3a, 0xf1, 0, 0, 2, 0, 0, 0, 0}, Extension{Op: WeaponRoll, Player: 2})
	check(send.WeaponSound(), []byte{0x3a, 0xf1, 2, 0}, Extension{Op: WeaponSound})
	name := "123456789012345678"
	check(send.ServerName(name+"X"), append([]byte{0x3a, 0xf1, 6, 0}, name...), Extension{Op: ServerName, Text: name})
	for _, op := range []ExtensionOp{PlayerInfo, Notification, Message, PlayerInfoUpdate} {
		if m, ok := DecodeExtension([]byte{0x3a, 0xf1, byte(op), 0, 'a', 0, 'b'}); !ok || m.Op != op || m.Text != "a" {
			t.Fatalf("text %+v", m)
		}
	}
}

func TestInvalidExtension(t *testing.T) {
	for _, b := range [][]byte{
		{0x3a, 0xf1, 0, 0, 1, 0, 0, 0, 1},
		{0x3a, 0xf1, 9, 0, 1, 0, 0, 0},
		{0x3a, 0xf1, 2, 0},
	} {
		for i := range b {
			if _, ok := DecodeExtension(b[:i]); ok {
				t.Fatalf("accepted truncated %x", b[:i])
			}
		}
	}
	for _, b := range [][]byte{{0, 0, 2, 0}, {0x3a, 0xf1, 0xff, 0xff}} {
		if _, ok := DecodeExtension(b); ok {
			t.Fatalf("accepted %x", b)
		}
	}
}

func TestEncodeUnitHeight(t *testing.T) {
	want := [6]byte{0x9f, 0x34, 0x12, 1, 2, 3}
	if got := EncodeUnitHeight(0x1234, 1, 2, 3); got != want {
		t.Fatalf("got % x, want % x", got, want)
	}
}
