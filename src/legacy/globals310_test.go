package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles310(t *testing.T) {
	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	writeI32 := func(v int32) { writeU32(uint32(v)) }

	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(100)

	origFlags := noxflags.GetGame()
	noxflags.ResetGame()
	defer func() {
		noxflags.ResetGame()
		noxflags.SetGame(origFlags)
	}()

	obj, freeObj := alloc.Make([]byte{}, 1024)
	defer freeObj()
	ud, freeUD := alloc.Make([]byte{}, 2560)
	defer freeUD()
	pl, freePl := alloc.Make([]byte{}, 4800)
	defer freePl()
	*(*uint32)(unsafe.Pointer(&obj[748])) = uint32(uintptr(unsafe.Pointer(&ud[0])))
	*(*uint32)(unsafe.Pointer(&ud[276])) = uint32(uintptr(unsafe.Pointer(&pl[0])))

	// 1. nox_xxx_playerIncrementElimDeath_4D8D40
	obj[8] = 0
	ctest_nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(unsafe.Pointer(&obj[0])))
	writeU32(*(*uint32)(unsafe.Pointer(&pl[2140])))
	obj[8] = 4 // player
	ctest_nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(unsafe.Pointer(&obj[0])))
	writeU32(*(*uint32)(unsafe.Pointer(&pl[2140])))

	// 2. nox_xxx_playerReportAnything_4D9900
	ctest_nox_xxx_playerReportAnything_4D9900(0)
	obj[8] = 0
	ctest_nox_xxx_playerReportAnything_4D9900(uintptr(unsafe.Pointer(&obj[0])))

	// 3. nox_xxx_gameServerReadyMB_4DD180
	writeU32(uint32(ctest_nox_xxx_gameServerReadyMB_4DD180(99)))

	// 4. sub_4DF3C0 (nil playerUnit)
	ctest_sub_4DF3C0((*nox_playerInfo)(unsafe.Pointer(&pl[0])))

	// 5. Effect functions (early-exit paths)
	dmg, freeDmg := alloc.New(int32(10))
	defer freeDmg()
	obj[8] = 0
	ctest_nox_xxx_effectRegeneration_4E01D0(nil, nil)
	ctest_nox_xxx_effectRegeneration_4E01D0(nil, (*server.Object)(unsafe.Pointer(&obj[0])))
	ctest_nox_xxx_stunEffect_4E04D0(nil, 0, 0, uintptr(unsafe.Pointer(&obj[0])))
	ctest_nox_xxx_confuseEffect_4E0670(nil, 0, 0, uintptr(unsafe.Pointer(&obj[0])))
	ctest_nox_xxx_lightngEffect_4E06F0(nil, 0, 0, 0)
	ctest_nox_xxx_drainMEffect_4E0740(nil, 0, nil, uintptr(unsafe.Pointer(&obj[0])), dmg)
	ctest_nox_xxx_vampirismEffect_4E07C0(nil, 0, nil, (*server.Object)(unsafe.Pointer(&obj[0])), dmg)
	ctest_nox_xxx_poisonEffect_4E0850(nil, 0, nil, uintptr(unsafe.Pointer(&obj[0])))
	ctest_nox_xxx_sympathyEffect_4E08E0(nil, 0, nil, uintptr(unsafe.Pointer(&obj[0])), dmg)

	// 6. nox_xxx_damageDefaultProc_4E0B30
	writeI32(ctest_nox_xxx_damageDefaultProc_4E0B30(0, 0, 0, 10, 0))
	// flags & 2 -> early return 1
	*(*uint32)(unsafe.Pointer(&obj[16])) = 2
	writeI32(ctest_nox_xxx_damageDefaultProc_4E0B30(uintptr(unsafe.Pointer(&obj[0])), 0, 0, 10, 0))
	// flags & 0x8000 (non-zombie) -> early return 1
	*(*uint32)(unsafe.Pointer(&obj[16])) = 0x8000
	writeI32(ctest_nox_xxx_damageDefaultProc_4E0B30(uintptr(unsafe.Pointer(&obj[0])), 0, 0, 10, 0))
	// monster immunities
	*(*uint32)(unsafe.Pointer(&obj[16])) = 0
	*(*uint32)(unsafe.Pointer(&obj[8])) = 2 // monster
	*(*uint32)(unsafe.Pointer(&obj[12])) = 0x200
	writeI32(ctest_nox_xxx_damageDefaultProc_4E0B30(uintptr(unsafe.Pointer(&obj[0])), 0, 0, 10, 5))
	*(*uint32)(unsafe.Pointer(&obj[12])) = 0x400
	writeI32(ctest_nox_xxx_damageDefaultProc_4E0B30(uintptr(unsafe.Pointer(&obj[0])), 0, 0, 10, 1))
	*(*uint32)(unsafe.Pointer(&obj[12])) = 0x800
	writeI32(ctest_nox_xxx_damageDefaultProc_4E0B30(uintptr(unsafe.Pointer(&obj[0])), 0, 0, 10, 9))
	writeU32(*(*uint32)(unsafe.Pointer(&ud[1440])))

	// 7. nox_xxx_gameballOnPlayerDamage_4E1230
	ctest_nox_xxx_gameballOnPlayerDamage_4E1230(nil, uintptr(unsafe.Pointer(&obj[0])), 10)

	// 8. sub_4E14B0 & nox_xxx_damageArmor_4E1500
	writeI32(ctest_sub_4E14B0(0, 0, 0, 10, 0))
	*(*uint32)(unsafe.Pointer(&obj[8])) = 0x1000
	*(*uint32)(unsafe.Pointer(&obj[16])) = 2
	writeI32(ctest_sub_4E14B0(uintptr(unsafe.Pointer(&obj[0])), 0, 0, 10, 0))
	writeI32(ctest_sub_4E14B0(uintptr(unsafe.Pointer(&obj[0])), 0, 0, 10, 12))

	*(*uint32)(unsafe.Pointer(&obj[8])) = 0x2000000
	writeI32(ctest_nox_xxx_damageArmor_4E1500(uintptr(unsafe.Pointer(&obj[0])), 0, 0, 0, 12))
	writeI32(ctest_nox_xxx_damageArmor_4E1500(uintptr(unsafe.Pointer(&obj[0])), 0, 0, 10, 12))

	got := hex.EncodeToString(h.Sum(nil))
	const want = "581c50cafe7e7fd55a32dfc19a97c6a01dfbf80a"
	if got != want {
		t.Fatalf("hash mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}

func TestDamageDefaultProcAppliesDamage(t *testing.T) {
	s := newTestServer(t)
	ts := &testServer{s: s}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(100)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Objs.Init(16)
	defer s.Objs.FreeObjects()

	oldDmgSnd := Nox_xxx_soundDefaultDamageSound_532E20
	Nox_xxx_soundDefaultDamageSound_532E20 = func(*server.Object, *server.Object) int { return 0 }
	defer func() { Nox_xxx_soundDefaultDamageSound_532E20 = oldDmgSnd }()

	obj, freeObj := alloc.Make([]byte{}, 772)
	defer freeObj()
	hd, freeHD := alloc.New(server.HealthData{Cur: 100, Max: 100})
	defer freeHD()
	p := AsObjectP(unsafe.Pointer(&obj[0]))
	p.HealthData = hd

	ret := ctest_nox_xxx_damageDefaultProc_4E0B30(uintptr(unsafe.Pointer(&obj[0])), 0, 0, 25, 0)
	if ret != 1 {
		t.Fatalf("damage proc returned %d, want 1", ret)
	}
	if hd.Cur != 75 {
		t.Fatalf("HP after 25 damage = %d, want 75", hd.Cur)
	}
}
