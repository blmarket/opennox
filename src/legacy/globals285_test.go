package legacy

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles285(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(88888)
	s.Rand.Logic.Reset(88888)
	newServerObjs(t, s, 16)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	sounds := traceSounds(t, s)

	tg := newTestGUI(t)
	var calls []any
	r201 := &testRender201{calls: &calls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := client.NewClient(nil, nil, s)
	cl.GUI = tg.g
	cl.Objs.Init(16)
	t.Cleanup(cl.Objs.Free)
	lightMem := newCmem(t, 32)
	vpObj, freeVpObj := alloc.New(noxrender.Viewport{})
	defer freeVpObj()
	rc := &testClient283{
		testClient278: &testClient278{
			testClient277: &testClient277{
				testClient275: &testClient275{
					testClient: &testClient{c: cl},
					r:          &testRender275{testRender201: r201},
					sm:         strman.New(),
					light:      unsafe.Slice((*uint32)(lightMem.ptr(0)), 8),
					calls:      &calls,
				},
				ctrl: &testCtrl234{calls: &calls},
			},
			vp: vpObj,
		},
	}

	oldGetClient := GetClient
	oldGetConsole := GetConsole
	oldReadMore := Nox_script_shouldReadMoreXxx
	oldReadEvenMore := Nox_script_shouldReadEvenMoreXxx
	oldGameFlags := noxflags.GetGame()
	oldEngineFlags := noxflags.GetEngine()
	t.Cleanup(func() {
		GetClient = oldGetClient
		GetConsole = oldGetConsole
		Nox_script_shouldReadMoreXxx = oldReadMore
		Nox_script_shouldReadEvenMoreXxx = oldReadEvenMore
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngineFlags)
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})
	con := console.New(nil)
	GetConsole = func() *console.Console { return con }
	GetClient = func() Client { return rc }
	Nox_script_shouldReadMoreXxx = func(fi asm.Builtin) bool { return fi == 26 }
	Nox_script_shouldReadEvenMoreXxx = func(fi asm.Builtin) bool { return fi == 26 }
	noxflags.ResetGame()
	noxflags.ResetEngine()
	ctest284SetWinSize(640, 480)
	ctest284SetColors(0xFFFFFF, 0x000000)

	h := sha1.New()
	add := func(tag string, vals ...any) {
		fmt.Fprintf(h, "%s:%v\n", tag, vals)
	}

	// ---- 1. server__script__file.c ----
	{
		dir := t.TempDir()
		writeU32s := func(name string, vals ...uint32) string {
			var buf bytes.Buffer
			for _, v := range vals {
				_ = binary.Write(&buf, binary.LittleEndian, v)
			}
			p := filepath.Join(dir, name)
			if err := os.WriteFile(p, buf.Bytes(), 0644); err != nil {
				t.Fatal(err)
			}
			return p
		}
		// Build a bytecode stream exercising opcodes 0,1,2,3,4,5(float),6,7,19,20,21,22,45,69,70,71,73,72(end)
		inPath := writeU32s("bc_in.bin",
			0, 1, 5, // case 0: v6=1, v7=5 -> remapped when a3=1
			1, 0, 2, // case 1: v6=0
			2, 1, 4, // case 2: v6=1, v7=4 -> remapped
			3, 1, 2, // case 3: v8=1, v9=2 -> +2489424
			4, 7, // case 4: push int 7
			5, math.Float32bits(3.5), // case 5: push float 3.5
			6, 3, // case 6: string idx 3 -> +2489424
			7, 10, 19, 4, 20, 5, 21, 6, 22, 24, 50,
			4, 10, 4, 20, // preceding ints for opcode 69 seek-back
			69, 26, // opcode 69 (builtin 26 = FrameTimer triggers shouldReadMoreXxx)
			70, 3, // opcode 70 (call func 3 -> +2489428 - 2)
			71, 73, 72, // return, end
		)
		for _, a3 := range []int32{0, 1} {
			outPath := filepath.Join(dir, fmt.Sprintf("bc_out_%d.bin", a3))
			_ = os.WriteFile(outPath, nil, 0644)
			ctest285SetScriptOffs(10, 20, 30)
			cIn, freeIn := alloc.CString(inPath)
			cOut, freeOut := alloc.CString(outPath)
			f1 := ctest285FopenRB((*int8)(unsafe.Pointer(cIn)))
			f2 := ctest285FopenWB((*int8)(unsafe.Pointer(cOut)))
			r := ctest_nox_script_readWriteYyy_542380(f1, f2, a3)
			ctest285Fclose(f1)
			ctest285Fclose(f2)
			freeIn()
			freeOut()
			outBytes, err := os.ReadFile(outPath)
			if err != nil {
				t.Fatal(err)
			}
			add(fmt.Sprintf("scriptYyy_%d", a3), r, hex.EncodeToString(outBytes))
		}

		// Build two minimal SCRIPT03 files for nox_script_readWriteWww_5417C0
		makeScript := func(name, strVal string, extraVar uint32, funcName string) string {
			var b bytes.Buffer
			wU32 := func(v uint32) { _ = binary.Write(&b, binary.LittleEndian, v) }
			wStr := func(s string) { wU32(uint32(len(s))); b.WriteString(s) }
			b.WriteString("SCRIPT03")
			b.WriteString("STRG")
			wU32(1)
			wStr(strVal)
			b.WriteString("CODE")
			wU32(3) // 2 global + 1 user func
			// Vvv section 1 (GLB1)
			b.WriteString("FUNC")
			wStr("GLB1")
			wU32(0) // ret
			wU32(0) // args
			b.WriteString("SYMB")
			wU32(0) // var count
			wU32(0)
			b.WriteString("DATA")
			wU32(0) // data len
			wU32(0)
			// Vvv section 2 (GLB2)
			b.WriteString("FUNC")
			wStr("GLB2")
			wU32(0)
			wU32(0)
			b.WriteString("SYMB")
			wU32(5) // 5 vars (first 4 skipped in f2)
			wU32(0)
			for i := uint32(0); i < 5; i++ {
				wU32(extraVar + i)
			}
			b.WriteString("DATA")
			wU32(4) // 1 int (72 = end)
			wU32(72)
			// User func 1
			b.WriteString("FUNC")
			wStr(funcName)
			wU32(0)
			wU32(0)
			b.WriteString("SYMB")
			wU32(0)
			wU32(0)
			b.WriteString("DATA")
			wU32(12)
			wU32(4)
			wU32(42)
			wU32(72)
			b.WriteString("DONE")
			p := filepath.Join(dir, name)
			if err := os.WriteFile(p, b.Bytes(), 0644); err != nil {
				t.Fatal(err)
			}
			return p
		}
		s1Path := makeScript("sc1.bin", "Hello1", 100, "FuncA")
		s2Path := makeScript("sc2.bin", "World2", 200, "FuncB")
		s3Path := filepath.Join(dir, "sc3.bin")
		_ = os.WriteFile(s3Path, nil, 0644)
		c1, f1s := alloc.CString(s1Path)
		c2, f2s := alloc.CString(s2Path)
		c3, f3s := alloc.CString(s3Path)
		fp1 := ctest285FopenRB((*int8)(unsafe.Pointer(c1)))
		fp2 := ctest285FopenRB((*int8)(unsafe.Pointer(c2)))
		fp3 := ctest285FopenWB((*int8)(unsafe.Pointer(c3)))
		rw := ctest_nox_script_readWriteWww_5417C0(fp1, fp2, fp3)
		ctest285Fclose(fp1)
		ctest285Fclose(fp2)
		ctest285Fclose(fp3)
		f1s()
		f2s()
		f3s()
		merged, err := os.ReadFile(s3Path)
		if err != nil {
			t.Fatal(err)
		}
		o20, o24, o28 := ctest285GetScriptOffs()
		add("scriptWww", rw, o20, o24, o28, hex.EncodeToString(merged))
	}

	// ---- 2. server__system__trade.c ----
	{
		// sub_50FD60: offer slot limit logic (max 4 distinct types)
		itemAMem := newCmem(t, 64)
		itemA := itemAMem.ptr(0)
		itemBMem := newCmem(t, 64)
		itemB := itemBMem.ptr(0)
		itemCMem := newCmem(t, 64)
		itemC := itemCMem.ptr(0)
		itemDMem := newCmem(t, 64)
		itemD := itemDMem.ptr(0)
		itemEMem := newCmem(t, 64)
		itemE := itemEMem.ptr(0)

		itemAMem.set16(4, 10)
		itemBMem.set16(4, 20)
		itemCMem.set16(4, 30)
		itemDMem.set16(4, 40)
		itemEMem.set16(4, 50)

		// Build 4-node linked list of nox_trade_item_t (item at 0, cost at 4, next at 8, prev at 12)
		n1Mem := newCmem(t, 32)
		n1 := n1Mem.ptr(0)
		n2Mem := newCmem(t, 32)
		n2 := n2Mem.ptr(0)
		n3Mem := newCmem(t, 32)
		n3 := n3Mem.ptr(0)
		n4 := ctest285Malloc(32)

		defer ctest285Free(n4)
		*(*uint32)(n1) = uint32(uintptr(itemA))
		n1Mem.set32(8, uint32(uintptr(n2)))
		*(*uint32)(n2) = uint32(uintptr(itemB))
		n2Mem.set32(8, uint32(uintptr(n3)))
		*(*uint32)(n3) = uint32(uintptr(itemC))
		n3Mem.set32(8, uint32(uintptr(n4)))
		*(*uint32)(n4) = uint32(uintptr(itemD))

		rEmpty := ctest_sub_50FD60(nil, int32(uintptr(itemE)))
		rFullNew := ctest_sub_50FD60(n1, int32(uintptr(itemE)))
		rFullMatch := ctest_sub_50FD60(n1, int32(uintptr(itemB)))
		itemBMem.set32(8, 0x1000) // non-stackable flag
		rFullNoStack := ctest_sub_50FD60(n1, int32(uintptr(itemB)))
		n3Mem.set32(8, 0) // 3 items only
		r3New := ctest_sub_50FD60(n1, int32(uintptr(itemE)))
		add("trade_50FD60", rEmpty, rFullNew, rFullMatch, rFullNoStack, r3New)

		// nox_xxx_tradeP2PAddOffer2_50F820_trade (player mismatch & full offer rejection)
		*memmap.PtrUint32(0x5D4594, 2386516) = 99
		sessMem := newCmem(t, 128)
		sess := sessMem.ptr(0)

		sessMem.set32(0, 0x1111) // player1
		sessMem.set32(4, 0x2222) // player2
		n3Mem.set32(8, uint32(uintptr(n4)))
		sessMem.set32(24, uint32(uintptr(n1))) // offer1
		sessMem.set32(28, uint32(uintptr(n1))) // offer2
		rBadPl := ctest_nox_xxx_tradeP2PAddOffer2_50F820_trade(sess, 0x3333, itemE)
		rFull1 := ctest_nox_xxx_tradeP2PAddOffer2_50F820_trade(sess, 0x1111, itemE)
		rFull2 := ctest_nox_xxx_tradeP2PAddOffer2_50F820_trade(sess, 0x2222, itemE)
		add("trade_AddOffer2", rBadPl, rFull1, rFull2)

		// sub_5100C0_trade & sub_510640_trade with empty shop_items
		u1 := s.Objs.NewObject(&server.ObjectType{})
		u1UDMem := newCmem(t, 1024)
		u1UD := u1UDMem.ptr(0)
		u1Pl := ctest285Malloc(4800)

		defer ctest285Free(u1Pl)
		u1UDMem.set32(276, uint32(uintptr(u1Pl)))
		u1.UpdateData = u1UD
		ctest285SetTradeGlobals(77, 77, 77)
		*memmap.PtrUint32(0x5D4594, 2386556) = 77
		ctest_sub_5100C0_trade(int32(uintptr(u1.CObj())), sess, 999)
		r640 := ctest_sub_510640_trade(int32(uintptr(u1.CObj())), sess, 999, unsafe.Pointer(uintptr(1)))
		r9C0 := ctest_sub_5109C0_trade(u1.CObj(), int32(uintptr(sess)), unsafe.Pointer(uintptr(999)))
		rBE0 := ctest_sub_510BE0_trade(u1.CObj(), int32(uintptr(sess)), unsafe.Pointer(uintptr(999)))
		add("trade_empty", r640 == nil, r9C0 == unsafe.Pointer(uintptr(999)), rBE0 == unsafe.Pointer(uintptr(77)))

		// nox_xxx_servShopStart_50EF10_trade (StarterAlreadyTrading -> returns nil)
		u1.ObjClass = 4 // player flag
		u1UDMem.set32(280, uint32(uintptr(sess)))
		rStart := ctest_nox_xxx_servShopStart_50EF10_trade(int32(uintptr(u1.CObj())), 0x2222)
		add("trade_start_already", rStart == nil)
	}

	// ---- 3. client__gui__guirank.c ----
	{
		ctest285SetRankGlobals(0, 0, 0, 0, 0)
		// sub_46FB50 all 5 cases
		cByte := ctest285Malloc(4)
		defer ctest285Free(cByte)
		for _, k := range []int32{1, 2, 3, 4, 99} {
			ws := ctest_sub_46FB50(k, cByte)
			add(fmt.Sprintf("rank_46FB50_%d", k), alloc.GoString16((*uint16)(ws)), *(*uint8)(cByte))
		}

		// nox_xxx_guiDrawRank_46E870
		wRank := ctest_nox_xxx_guiDrawRank_46E870()
		w48, r40, r44, f664, f668, m120, f672 := ctest285GetRankState()
		add("guiDrawRank", wRank != 0, w48 != 0, r40, r44, f664, f668, m120, f672)

		// sub_46FC50 & sub_46FD80
		rFC := ctest_sub_46FC50()
		rFD1 := ctest_sub_46FD80()
		noxflags.SetGame(noxflags.GameFlag22) // bit 0x80 (128) part of 4224
		rFD2 := ctest_sub_46FD80()
		noxflags.ResetGame()
		add("rank_FC_FD", rFC, rFD1, rFD2)

		// sub_46F080 across modes 1..5
		drawDataMem := newCmem(t, 128)
		drawData := drawDataMem.ptr(0)

		drawDataMem.set32(20, 0x80000000)
		*memmap.PtrUint8(0x5D4594, 1090116) = 0
		*memmap.PtrUint8(0x5D4594, 1090117) = 0
		for _, mode := range []uint32{2, 3, 4, 5} {
			ctest285SetRankGlobals(mode, 1, 6, 1, 0)
			r := ctest_sub_46F080(wRank, int32(uintptr(drawData)))
			add(fmt.Sprintf("rank_46F080_m%d", mode), r)
		}
	}

	add("sounds", len(sounds.evs))
	add("calls", len(calls))

	got := hex.EncodeToString(h.Sum(nil))
	t.Logf("hash=%s", got)
	const want = "0ee8bbd84d11d5b182cc281aa1a5f440c0c48321"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}

func TestShopSellMatchesItemByNetCode(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(200)
	newServerObjs(t, s, 16)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	sounds := traceSounds(t, s)

	oldGameFlags := noxflags.GetGame()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})
	noxflags.ResetGame()

	plUnit := s.Objs.NewObject(&server.ObjectType{})
	plUnit.NetCode = 11
	plUnit.Extent = 0
	plUnit.ObjClass = 4 // ClassPlayer
	plUD, freePlUD := alloc.New(server.PlayerUpdateData{})
	defer freePlUD()
	pl, freePl := alloc.New(server.Player{})
	defer freePl()
	pl.PlayerInd = 1
	pl.GoldVal = 100
	pl.PlayerUnit = plUnit
	plUD.Player = pl
	plUnit.UpdateData = unsafe.Pointer(plUD)

	item := s.Objs.NewObject(&server.ObjectType{})
	item.NetCode = 42
	item.Extent = 0 // dynamically spawned items in Quest mode have Extent != NetCode
	item.TypeInd = 5
	item.Worth = 250
	item.InvHolder = plUnit
	plUnit.InvFirstItem = item

	sess, freeSess := alloc.New(nox_trade_session_t{})
	defer freeSess()

	oldGlyph1 := *memmap.PtrUint32(0x5D4594, 2386556)
	oldGlyph2 := dword_5d4594_2386560
	t.Cleanup(func() {
		*memmap.PtrUint32(0x5D4594, 2386556) = oldGlyph1
		dword_5d4594_2386560 = oldGlyph2
	})
	*memmap.PtrUint32(0x5D4594, 2386556) = 999
	dword_5d4594_2386560 = 999

	// Query sell price: should find item by NetCode (42), not Extent (0), and send response packet.
	resQuery := sub_5109C0_trade((*int32)(plUnit.CObj()), int32(uintptr(unsafe.Pointer(sess))), (*uint32)(unsafe.Pointer(uintptr(42))))
	if resQuery == (*uint32)(unsafe.Pointer(uintptr(42))) {
		t.Fatalf("sub_5109C0_trade failed to match inventory item by NetCode")
	}

	// Accept sale: should find item by NetCode (42), remove it from inventory, add gold, and play sell sound (307).
	_ = sub_510BE0_trade((*int32)(plUnit.CObj()), int32(uintptr(unsafe.Pointer(sess))), (*uint32)(unsafe.Pointer(uintptr(42))))
	if plUnit.InvFirstItem != nil {
		t.Fatalf("expected item to be removed from player inventory after sale")
	}
	if pl.GoldVal <= 100 {
		t.Fatalf("expected player gold to increase after sale, got %d", pl.GoldVal)
	}
	if len(sounds.evs) == 0 || sounds.evs[len(sounds.evs)-1].id != 307 {
		t.Fatalf("expected sell sound 307, got %+v", sounds.evs)
	}
}
