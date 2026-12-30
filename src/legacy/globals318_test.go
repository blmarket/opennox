package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles318(t *testing.T) {
	h := sha1.New()
	add32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}

	// 1. sub_4F9AB0
	{
		obj, freeObj := alloc.Make([]byte{}, 800)
		defer freeObj()
		ud, freeUD := alloc.Make([]byte{}, 320)
		defer freeUD()
		wp, freeWP := alloc.Make([]byte{}, 128)
		defer freeWP()

		binary.LittleEndian.PutUint32(obj[748:752], uint32(uintptr(unsafe.Pointer(&ud[0]))))
		// No waypoint -> 0
		add32(uint32(ctest_4F9AB0((*nox_object_t)(unsafe.Pointer(&obj[0])))))

		// Far waypoint -> updates direction + velocity, returns 1
		binary.LittleEndian.PutUint32(ud[168:172], uint32(uintptr(unsafe.Pointer(&wp[0]))))
		binary.LittleEndian.PutUint32(wp[56:60], math.Float32bits(100.0))
		binary.LittleEndian.PutUint32(wp[60:64], math.Float32bits(50.0))
		binary.LittleEndian.PutUint32(obj[544:548], math.Float32bits(2.5))
		add32(uint32(ctest_4F9AB0((*nox_object_t)(unsafe.Pointer(&obj[0])))))
		h.Write(obj[88:96])
		h.Write(obj[126:128])
	}

	// 2. nox_xxx_playerInputAttack_4F9C70, nox_object_setGold_4FA620, sched spells, spellCastByBook
	{
		ctest_4F9C70(nil)
		ctest_4FA620(nil, 100)

		obj, freeObj := alloc.Make([]byte{}, 800)
		defer freeObj()
		ud, freeUD := alloc.Make([]byte{}, 320)
		defer freeUD()
		pi, freePI := alloc.Make([]byte{}, 4096)
		defer freePI()
		binary.LittleEndian.PutUint32(obj[748:752], uint32(uintptr(unsafe.Pointer(&ud[0]))))
		binary.LittleEndian.PutUint32(ud[276:280], uint32(uintptr(unsafe.Pointer(&pi[0]))))
		op := (*nox_object_t)(unsafe.Pointer(&obj[0]))

		ctest_4FA620(op, 100) // non-player
		add32(uint32(ctest_4FB0E0(op, nil)))
		add32(uint32(ctest_4FB1D0(op, nil)))

		oldHead := ctest318_getMagicHead()
		ctest318_setMagicHead(0)
		ctest_4FCB80()
		ctest318_setMagicHead(oldHead)
	}

	// 3. sub_4FCF90, sub_4FD030, nox_xxx_spellByBookInsert_4FE340
	{
		obj, freeObj := alloc.Make([]byte{}, 800)
		defer freeObj()
		ud, freeUD := alloc.Make([]byte{}, 320)
		defer freeUD()
		pi, freePI := alloc.Make([]byte{}, 4096)
		defer freePI()
		binary.LittleEndian.PutUint32(obj[748:752], uint32(uintptr(unsafe.Pointer(&ud[0]))))
		binary.LittleEndian.PutUint32(ud[276:280], uint32(uintptr(unsafe.Pointer(&pi[0]))))
		op := (*nox_object_t)(unsafe.Pointer(&obj[0]))
		p := int32(uintptr(unsafe.Pointer(&obj[0])))

		add32(uint32(ctest_4FCF90(op, 5, 1)))
		obj[8] = 4
		add32(uint32(ctest_4FCF90(op, 0, 1)))
		obj[8] = 0
		if ctest_4FD030(p, 10) == uint16(p) {
			add32(1)
		} else {
			add32(0)
		}

		spells, freeSp := alloc.Make([]int32{}, 5)
		defer freeSp()
		spPtr := (*int32)(unsafe.Pointer(&spells[0]))
		// Dead flag
		binary.LittleEndian.PutUint32(obj[16:20], 0x20)
		add32(uint32(ctest_4FE340(p, spPtr, 1, 1, 0)))
		binary.LittleEndian.PutUint32(obj[16:20], 0)
		// Invalid spell ID
		spells[0] = 200
		add32(uint32(ctest_4FE340(p, spPtr, 1, 1, 0)))
		spells[0] = 0
		// Non-player
		add32(uint32(ctest_4FE340(p, spPtr, 1, 1, 0)))
		// Player with ud+280 != 0
		obj[8] = 4
		binary.LittleEndian.PutUint32(ud[280:284], 1)
		add32(uint32(ctest_4FE340(p, spPtr, 1, 1, 0)))
		binary.LittleEndian.PutUint32(ud[280:284], 0)
		// Player with ud+216 != 0
		binary.LittleEndian.PutUint32(ud[216:220], 1)
		add32(uint32(ctest_4FE340(p, spPtr, 1, 1, 0)))
	}

	// 4. nox_xxx_buffApplyTo_4FF380 & nox_xxx_unitClearBuffs_4FF580
	{
		oldHec := *memmap.PtrUint32(0x5D4594, 1569740)
		oldNec := *memmap.PtrUint32(0x5D4594, 1569744)
		defer func() {
			*memmap.PtrUint32(0x5D4594, 1569740) = oldHec
			*memmap.PtrUint32(0x5D4594, 1569744) = oldNec
		}()
		*memmap.PtrUint32(0x5D4594, 1569740) = 111
		*memmap.PtrUint32(0x5D4594, 1569744) = 222
		ctest_4FF380(nil, 1, 10, 5)
	}

	// 5. nox_xxx_summonStart_500DA0, sub_500F40, nox_xxx_charmCreature2_501690, nox_xxx_banishUnit_5017F0, sub_501C00
	{
		buf, freeBuf := alloc.Make([]byte{}, 128)
		defer freeBuf()
		p := int32(uintptr(unsafe.Pointer(&buf[0])))
		add32(uint32(ctest_500DA0(p)))
		add32(uint32(ctest_500F40(nil, (*types.Pointf)(unsafe.Pointer(&buf[0])))))
		add32(uint32(ctest_500F40((*server.DurSpell)(intPtr(p)), (*types.Pointf)(unsafe.Pointer(&buf[0])))))
		add32(uint32(ctest_500F40((*server.DurSpell)(intPtr(p)), nil)))
		add32(uint32(ctest_501690((*server.DurSpell)(intPtr(p)))))

		oldGlyph := *memmap.PtrUint32(0x5D4594, 1570280)
		*memmap.PtrUint32(0x5D4594, 1570280) = 77
		ctest_5017F0(nil)
		*memmap.PtrUint32(0x5D4594, 1570280) = oldGlyph

		// sub_501C00 with player having polygon byte at playerInfo+3668
		obj, freeObj := alloc.Make([]byte{}, 800)
		defer freeObj()
		ud, freeUD := alloc.Make([]byte{}, 320)
		defer freeUD()
		pi, freePI := alloc.Make([]byte{}, 4096)
		defer freePI()
		obj[8] = 4
		binary.LittleEndian.PutUint32(obj[748:752], uint32(uintptr(unsafe.Pointer(&ud[0]))))
		binary.LittleEndian.PutUint32(ud[276:280], uint32(uintptr(unsafe.Pointer(&pi[0]))))
		pi[3668] = 42
		var pt [2]float32
		add32(uint32(uint8(ctest_501C00(&pt[0], (*nox_object_t)(unsafe.Pointer(&obj[0]))))))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "8d650d449b3ba97da0b55ab732a0e22a4024cf47"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
