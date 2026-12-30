package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer339 struct {
	testServer
	vm *testScript
}

func (s *testServer339) NoxScriptC() NoxScript { return s.vm }

func TestSmallLegacyFiles339(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer339{testServer: testServer{s: s}, vm: &testScript{}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(120)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()

	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(u *server.Object, st server.PlayerState) bool {
		h.Write([]byte("setState"))
		h.Write([]byte{byte(st)})
		return true
	}
	defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()

	oldDmgSnd := Nox_xxx_soundDefaultDamageSound_532E20
	Nox_xxx_soundDefaultDamageSound_532E20 = func(a1, a2 *server.Object) int {
		h.Write([]byte("dmgSnd"))
		return 0
	}
	defer func() { Nox_xxx_soundDefaultDamageSound_532E20 = oldDmgSnd }()

	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
	noxflags.SetGame(noxflags.GameHost)

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	for _, kv := range []struct {
		k string
		v float64
	}{
		{"GeneratorMaxHealth", 500.0},
		{"PlayerDamageDiffInit", 1.0},
		{"SystemHealthDiffInit", 1.2},
		{"PlayerDamageDiffCoeff", 0.1},
		{"SystemHealthDiffCoeff", 0.25},
	} {
		gd.Global[kv.k] = balance.Float(kv.v)
		gd.Global[strings.ToLower(kv.k)] = balance.Float(kv.v)
	}

	s.Types.Free()
	for _, name := range []string{"TestObj339", "TestGen339", "TestMon339"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putU16 := func(b []byte, off int, v uint16) { binary.LittleEndian.PutUint16(b[off:off+2], v) }
	putF32 := func(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v)) }
	getU32 := func(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off : off+4]) }
	getU16 := func(b []byte, off int) uint16 { return binary.LittleEndian.Uint16(b[off : off+2]) }
	rec32 := func(tag string, vals ...uint32) {
		h.Write([]byte(tag))
		var tmp [4]byte
		for _, v := range vals {
			binary.LittleEndian.PutUint32(tmp[:], v)
			h.Write(tmp[:])
		}
	}

	// --- 1. sub_4E22A0 ---
	{
		plr := s.Objs.NewObject(s.Types.ByID("TestObj339"))
		plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
		item := s.Objs.NewObject(s.Types.ByID("TestObj339"))
		itemBuf := unsafe.Slice((*byte)(item.CObj()), 768)
		atk := s.Objs.NewObject(s.Types.ByID("TestObj339"))

		putU32(plrBuf, 8, uint32(object.ClassPlayer))
		putU32(plrBuf, 504, uint32(uintptr(item.CObj())))
		putU32(itemBuf, 12, 0x2)
		putU32(itemBuf, 16, 0x100) // equipped, not destroyed
		r1 := g339Sub4E22A0(plr.CObj(), atk.CObj(), nil, 0x2, 5.0, 0)
		// Mark item destroyed -> triggers playerSetState(13)
		putU32(itemBuf, 16, 0x120)
		r2 := g339Sub4E22A0(plr.CObj(), atk.CObj(), atk.CObj(), 0x2, 5.0, 0)
		rec32("4E22A0", uint32(r1), uint32(r2))
	}

	// --- 2. sub_4E23C0, sub_4E24B0, sub_4E24E0, damageFlammable, damageBlackPowder ---
	{
		tgt := s.Objs.NewObject(s.Types.ByID("TestObj339"))
		tgtBuf := unsafe.Slice((*byte)(tgt.CObj()), 768)
		hpBuf, freeHP := alloc.Make([]byte{}, 16)
		defer freeHP()
		tgtUD, freeTgtUD := alloc.Make([]byte{}, 2560)
		defer freeTgtUD()
		putU16(hpBuf, 0, 100)
		putU16(hpBuf, 4, 100)
		putU32(tgtBuf, 8, uint32(object.ClassMonster))
		putU32(tgtBuf, 556, uint32(uintptr(unsafe.Pointer(&hpBuf[0]))))
		putU32(tgtBuf, 748, uint32(uintptr(unsafe.Pointer(&tgtUD[0]))))
		putF32(tgtBuf, 56, 500.0)
		putF32(tgtBuf, 60, 500.0)

		// sub_4E23C0 with buff 23 (invulnerable) on frame % 4 == 0
		putU32(tgtBuf, 340, 1<<23)
		s.SetFrame(120)
		rInv := g339Sub4E23C0(tgt.CObj(), nil, nil, 10, 0)
		putU32(tgtBuf, 340, 0)

		// sub_4E24B0, sub_4E24E0 (dmgType 9 doubles, dmgType 3 normal)
		rB0 := g339Sub4E24B0(tgt.CObj(), nil, nil, 5, 0)
		rE0a := g339Sub4E24E0(tgt.CObj(), nil, nil, 5, 9)
		rE0b := g339Sub4E24E0(tgt.CObj(), nil, nil, 5, 3)

		// damageFlammable (dmgType 1 -> 9999999, dmgType 3 -> a4)
		putU16(hpBuf, 0, 100)
		rFl1 := g339DamageFlammable(tgt.CObj(), nil, nil, 4, 3)
		rFl2 := g339DamageFlammable(tgt.CObj(), nil, nil, 4, 1)

		// damageBlackPowder (dmgType 5 -> 0, dmgType 1 -> 999999)
		putU16(hpBuf, 0, 100)
		putU32(tgtBuf, 16, 0)
		rBp0 := g339DamageBlackPowder(tgt.CObj(), nil, nil, 4, 5)
		rBp1 := g339DamageBlackPowder(tgt.CObj(), nil, nil, 4, 1)
		rec32("dmgProcs", uint32(rInv), uint32(rB0), uint32(rE0a), uint32(rE0b), uint32(rFl1), uint32(rFl2), uint32(rBp0), uint32(rBp1))
	}

	// --- 3. nox_xxx_damageMonsterGen_4E27D0 ---
	{
		gen := s.Objs.NewObject(s.Types.ByID("TestGen339"))
		genBuf := unsafe.Slice((*byte)(gen.CObj()), 768)
		genUD, freeGenUD := alloc.Make([]byte{}, 256)
		defer freeGenUD()
		genHP, freeGenHP := alloc.Make([]byte{}, 16)
		defer freeGenHP()
		src := s.Objs.NewObject(s.Types.ByID("TestObj339"))
		srcBuf := unsafe.Slice((*byte)(src.CObj()), 768)

		putU32(genBuf, 8, 0x20000)
		putF32(genBuf, 56, 500.0)
		putF32(genBuf, 60, 500.0)
		putU32(genBuf, 556, uint32(uintptr(unsafe.Pointer(&genHP[0]))))
		putU32(genBuf, 748, uint32(uintptr(unsafe.Pointer(&genUD[0]))))
		putF32(srcBuf, 56, 530.0)
		putF32(srcBuf, 60, 500.0)

		// Dead/destroyed -> 0
		putU32(genBuf, 16, 0x20)
		rDead := g339DamageMonsterGen(gen.CObj(), src.CObj(), src.CObj(), 10, 0)

		// Alive, HP drops into (0.333..0.666] range -> sets XStatus 0x100
		putU32(genBuf, 16, 0)
		putU32(genBuf, 20, 0)
		putU16(genHP, 0, 50)
		putU16(genHP, 4, 100)
		rMid := g339DamageMonsterGen(gen.CObj(), src.CObj(), src.CObj(), 5, 0)
		xsMid := getU32(genBuf, 20)

		// HP drops <= 0.333 -> unsets 0x100, sets 0x200
		putU16(genHP, 0, 20)
		rLow := g339DamageMonsterGen(gen.CObj(), nil, nil, 5, 0)
		xsLow := getU32(genBuf, 20)
		rec32("dmgGen", uint32(rDead), uint32(rMid), xsMid, uint32(rLow), xsLow)
	}

	// --- 4. sub_4E3DD0 ---
	{
		cmemmap(0x5D4594, 1563908, 32).restored(t)
		*memmap.PtrUint32(0x5D4594, 1563932) = 0
		r := g339Sub4E3DD0()
		rec32("4E3DD0", uint32(uint16(r)),
			memmap.Uint32(0x5D4594, 1563908),
			memmap.Uint32(0x5D4594, 1563916),
			memmap.Uint32(0x5D4594, 1563920),
			memmap.Uint32(0x5D4594, 1563924),
			memmap.Uint32(0x5D4594, 1563932),
		)
	}

	// --- 5. sub_4E41B0 / sub_4E42C0 / sub_4E4390 / sub_4E43F0 ---
	{
		clear(cmemmap(0x5D4594, 371364, 16).restored(t))
		clear(cmemmap(0x5D4594, 371500, 16).restored(t))
		cmemmap(0x587000, 202212, 36).restored(t)
		copy(unsafe.Slice((*byte)(memmap.PtrOff(0x587000, 202212)), 16), "[Banned Users]\x00")
		copy(unsafe.Slice((*byte)(memmap.PtrOff(0x587000, 202228)), 16), "[Allowed Users]\x00")

		dir := t.TempDir()
		inPath := filepath.Join(dir, "users_in.txt")
		content := "[Banned Users]\nAlice\nSER123\nBob\n0\n\n[Allowed Users]\nCarol\n"
		if err := os.WriteFile(inPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		cIn, freeIn := alloc.CString(inPath)
		defer freeIn()
		rLoad := g339Sub4E41B0((*byte)(unsafe.Pointer(cIn)))

		outPath := filepath.Join(dir, "users_out.txt")
		cOut, freeOut := alloc.CString(outPath)
		defer freeOut()
		rSave := g339Sub4E43F0((*byte)(unsafe.Pointer(cOut)))
		outData, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatal(err)
		}
		h.Write([]byte("usersOut"))
		h.Write(outData)
		rec32("usersIO", uint32(rLoad), uint32(rSave))
	}

	// --- 6. nox_xxx_unitSetHP_4E4560 & nox_xxx_setUnitBuffFlags_4E48F0 ---
	{
		u := s.Objs.NewObject(s.Types.ByID("TestMon339"))
		uBuf := unsafe.Slice((*byte)(u.CObj()), 768)
		uHP, freeUHP := alloc.Make([]byte{}, 16)
		defer freeUHP()
		putU32(uBuf, 8, uint32(object.ClassMonster|object.ClassPlayer))
		putU32(uBuf, 12, 0x80) // owned monster
		putU32(uBuf, 556, uint32(uintptr(unsafe.Pointer(&uHP[0]))))
		uUD, freeUUD := alloc.Make([]byte{}, 512)
		defer freeUUD()
		uPl, freeUPl := alloc.Make([]byte{}, 4700)
		defer freeUPl()
		putU32(uBuf, 748, uint32(uintptr(unsafe.Pointer(&uUD[0]))))
		putU32(uUD, 276, uint32(uintptr(unsafe.Pointer(&uPl[0]))))

		rHP := g339UnitSetHP((*nox_object_t)(u.CObj()), 77)
		g339SetUnitBuffFlags(u.CObj(), 0x1234)
		rec32("hp_buff", uint32(rHP), uint32(getU16(uHP, 0)), getU32(uBuf, 340), getU32(uBuf, 560), getU32(uBuf, 560+31*4))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "8ddd4635b7290e24d2272821f7c7e310d66385e4"
	if got != want {
		t.Fatalf("339 hash mismatch: got %s, want %s", got, want)
	}
}
