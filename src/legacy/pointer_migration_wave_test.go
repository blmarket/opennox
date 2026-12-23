package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server/mapgen"
)

func TestMigratedCustomStructLayouts(t *testing.T) {
	// Wave 4 (game* & map_sprite)
	if unsafe.Sizeof(paletteRGBGame12{}) != 3 || unsafe.Sizeof(paletteRGBXGame12{}) != 4 {
		t.Fatalf("palette struct size mismatch: rgb=%d rgbx=%d", unsafe.Sizeof(paletteRGBGame12{}), unsafe.Sizeof(paletteRGBXGame12{}))
	}
	if unsafe.Sizeof(aliasEntGame52{}) != 8 || unsafe.Offsetof(aliasEntGame52{}.Time) != 4 {
		t.Fatalf("aliasEntGame52 layout mismatch")
	}
	if unsafe.Sizeof(mapPressurePlate{}) != 6 || unsafe.Sizeof(mapLightCounts{}) != 3 {
		t.Fatalf("map_sprite struct size mismatch")
	}

	// Wave 2 (globals278..305)
	if unsafe.Sizeof(spellRow278{}) != 5 {
		t.Fatalf("spellRow278 size=%d want 5", unsafe.Sizeof(spellRow278{}))
	}
	if unsafe.Sizeof(textBubblePacket292{}) != 11 ||
		unsafe.Offsetof(textBubblePacket292{}.NetCode) != 1 ||
		unsafe.Offsetof(textBubblePacket292{}.Field3) != 3 ||
		unsafe.Offsetof(textBubblePacket292{}.PosPacked) != 4 ||
		unsafe.Offsetof(textBubblePacket292{}.Length) != 8 ||
		unsafe.Offsetof(textBubblePacket292{}.Duration) != 9 {
		t.Fatalf("textBubblePacket292 layout mismatch: size=%d", unsafe.Sizeof(textBubblePacket292{}))
	}
	if unsafe.Sizeof(rayEffectPacket293{}) != 7 ||
		unsafe.Offsetof(rayEffectPacket293{}.NetCode1) != 3 ||
		unsafe.Offsetof(rayEffectPacket293{}.NetCode2) != 5 {
		t.Fatalf("rayEffectPacket293 layout mismatch: size=%d", unsafe.Sizeof(rayEffectPacket293{}))
	}
	if unsafe.Sizeof(regionPoly293{}) != 16 ||
		unsafe.Offsetof(regionPoly293{}.Indices) != 1 ||
		unsafe.Offsetof(regionPoly293{}.Name) != 12 {
		t.Fatalf("regionPoly293 layout mismatch: size=%d", unsafe.Sizeof(regionPoly293{}))
	}
	if unsafe.Sizeof(sentryUpdateData295{}) != 12 ||
		unsafe.Offsetof(sentryUpdateData295{}.BaseAngle) != 4 ||
		unsafe.Offsetof(sentryUpdateData295{}.Speed) != 8 {
		t.Fatalf("sentryUpdateData295 layout mismatch")
	}
	if unsafe.Sizeof(monsterPatrolArgs295{}) != 20 ||
		unsafe.Offsetof(monsterPatrolArgs295{}.X1) != 8 ||
		unsafe.Offsetof(monsterPatrolArgs295{}.SightRange) != 16 {
		t.Fatalf("monsterPatrolArgs295 layout mismatch")
	}
	if unsafe.Offsetof(windowWidgetInt299{}.WidgetData) != 32 ||
		unsafe.Offsetof(progressBarWin300{}.Width) != 8 ||
		unsafe.Offsetof(progressBarWin300{}.Height) != 12 ||
		unsafe.Offsetof(progressBarWin300{}.Value) != 32 {
		t.Fatalf("widget window overlay layout mismatch")
	}
	if unsafe.Sizeof(drawableFallEffect300{}) != 16 ||
		unsafe.Offsetof(drawableFallEffect300{}.Z) != 4 ||
		unsafe.Offsetof(drawableFallEffect300{}.VelZ) != 8 ||
		unsafe.Offsetof(drawableFallEffect300{}.Bounce) != 12 {
		t.Fatalf("drawableFallEffect300 layout mismatch")
	}
	if unsafe.Offsetof(playerScoreExtra302{}.Field2148) != 2148 ||
		unsafe.Offsetof(playerScoreExtra302{}.Field4816) != 4816 ||
		unsafe.Offsetof(playerScoreExtra302{}.Field4824) != 4824 ||
		unsafe.Offsetof(playerScoreExtra302{}.Field4825) != 4825 {
		t.Fatalf("playerScoreExtra302 layout mismatch")
	}
	if unsafe.Sizeof(meterSpan303{}) != 8 || unsafe.Offsetof(meterSpan303{}.Seq) != 4 {
		t.Fatalf("meterSpan303 layout mismatch")
	}
	if unsafe.Offsetof(playerView304a{}.Field2160) != 2160 ||
		unsafe.Offsetof(playerView304a{}.Field2243) != 2243 ||
		unsafe.Offsetof(playerView304a{}.Field2247) != 2247 ||
		unsafe.Offsetof(playerView304a{}.Field3652Lo) != 3652 {
		t.Fatalf("playerView304a layout mismatch")
	}
	if unsafe.Sizeof(deltaZEffect304b{}) != 16 ||
		unsafe.Offsetof(deltaZEffect304b{}.Field4) != 4 ||
		unsafe.Offsetof(deltaZEffect304b{}.Field8) != 8 ||
		unsafe.Offsetof(deltaZEffect304b{}.Field12) != 12 {
		t.Fatalf("deltaZEffect304b layout mismatch")
	}
	if unsafe.Offsetof(playerView304c{}.Latency) != 2148 ||
		unsafe.Offsetof(playerView304c{}.Field4816) != 4816 ||
		unsafe.Offsetof(playerView304c{}.Field4820) != 4820 ||
		unsafe.Offsetof(playerView304c{}.Field4824) != 4824 ||
		unsafe.Offsetof(playerView304c{}.Field4825) != 4825 {
		t.Fatalf("playerView304c layout mismatch")
	}

	// Wave 3 (globals327..345)
	if unsafe.Offsetof(arrowCollideData332{}.Owner) != 4 ||
		unsafe.Offsetof(playerShieldSlot333{}.Shield) != 2500 ||
		unsafe.Offsetof(spellFlyUpdateData334{}.SpellID) != 12 ||
		unsafe.Offsetof(antiSpellProjUpdateData334{}.Target) != 4 {
		t.Fatalf("globals332..334 layout mismatch")
	}
	if unsafe.Offsetof(staffUseData337{}.TypeID) != 84 ||
		unsafe.Offsetof(staffUseData337{}.SoundID) != 88 ||
		unsafe.Offsetof(staffUseData337{}.SpellID) != 92 ||
		unsafe.Offsetof(staffUseData337{}.Flags) != 96 ||
		unsafe.Offsetof(staffUseData337{}.Cooldown) != 100 ||
		unsafe.Offsetof(staffUseData337{}.LastUseFrame) != 104 {
		t.Fatalf("staffUseData337 layout mismatch")
	}
	if unsafe.Offsetof(pixieUpdateData337{}.Target) != 4 ||
		unsafe.Offsetof(pixieUpdateData337{}.SpellID) != 12 ||
		unsafe.Offsetof(pixieUpdateData337{}.ExpireFrame) != 20 ||
		unsafe.Offsetof(pixieUpdateData337{}.CreatedFrame) != 24 {
		t.Fatalf("pixieUpdateData337 layout mismatch")
	}
	if unsafe.Offsetof(spellFlyUpdate341{}.Owner) != 8 ||
		unsafe.Offsetof(spellFlyUpdate341{}.SpellID) != 12 ||
		unsafe.Offsetof(spellFlyUpdate341{}.SpellLvl) != 16 ||
		unsafe.Offsetof(flagUpdate342{}.DropFrame) != 8 ||
		unsafe.Offsetof(arrowCollideData343{}.Attacker) != 4 ||
		unsafe.Offsetof(crownUpdate344{}.Target) != 4 ||
		unsafe.Offsetof(flagUpdate344{}.DropFrame) != 8 {
		t.Fatalf("globals341..344 layout mismatch")
	}

	// Wave 5 & 6 (globals1..198)
	if unsafe.Offsetof(playerStats4{}.MaxMana) != 2243 ||
		unsafe.Offsetof(playerStats4{}.MaxHealth) != 2247 ||
		unsafe.Offsetof(audioDriver5{}.LockCnt) != 24 ||
		unsafe.Offsetof(wolServer5{}.Name) != 12 ||
		unsafe.Offsetof(wolServer5{}.ID) != 36 ||
		unsafe.Offsetof(wolServer5{}.Port) != 109 {
		t.Fatalf("globals4..5 layout mismatch")
	}
	if unsafe.Sizeof(importantRateRec{}) != 12 ||
		unsafe.Offsetof(importantRateRec{}.High) != 4 ||
		unsafe.Offsetof(importantRateRec{}.Low) != 8 {
		t.Fatalf("importantRateRec layout mismatch")
	}
	if unsafe.Sizeof(allyEntry56{}) != 16 ||
		unsafe.Offsetof(allyEntry56{}.X) != 6 ||
		unsafe.Offsetof(allyEntry56{}.Y) != 8 ||
		unsafe.Offsetof(allyEntry56{}.Active) != 12 {
		t.Fatalf("allyEntry56 layout mismatch")
	}
	if unsafe.Offsetof(invCell81{}.Field132) != 132 ||
		unsafe.Offsetof(invCell81{}.Count) != 140 ||
		unsafe.Offsetof(summonCancel90{}.Pos) != 74 ||
		unsafe.Offsetof(summonCancel90{}.Code) != 83 ||
		unsafe.Offsetof(summonCancel90{}.Cancelled) != 85 {
		t.Fatalf("globals81..90 layout mismatch")
	}
	if unsafe.Offsetof(durSpellUseData124{}.Flags) != 96 ||
		unsafe.Offsetof(tradeSlot137{}.Field136) != 136 ||
		unsafe.Offsetof(playerOptEntry140{}.ID) != 60 ||
		unsafe.Offsetof(playerOptEntry140{}.ColorID) != 64 ||
		unsafe.Offsetof(playerShield147{}.Shield) != 2500 ||
		unsafe.Offsetof(playerReportFrames155{}.HealthFrame) != 2176 ||
		unsafe.Offsetof(playerReportFrames155{}.ManaFrame) != 2180 {
		t.Fatalf("globals124..155 layout mismatch")
	}

	// Wave 7 & 8 (globals200..373)
	if unsafe.Offsetof(audioStream212{}.WaveFile) != 272 ||
		unsafe.Offsetof(audioStream212{}.CurFile) != 280 ||
		unsafe.Offsetof(audioStream212{}.BytesLeft) != 284 ||
		unsafe.Offsetof(audioDriverDef212{}.Flags) != 12 ||
		unsafe.Offsetof(audioDriverDef212{}.Destroy) != 24 {
		t.Fatalf("globals212 layout mismatch")
	}
	if unsafe.Sizeof(serverFilter316{}) != 44 ||
		unsafe.Offsetof(serverFilter316{}.checkVers) != 40 {
		t.Fatalf("serverFilter316 layout mismatch: size=%d", unsafe.Sizeof(serverFilter316{}))
	}
	if unsafe.Offsetof(mapgen.Theme{}.GridRadius) != 68 ||
		unsafe.Offsetof(mapgen.Theme{}.PrefabsHead) != 80 ||
		unsafe.Offsetof(mapgen.Theme{}.PrefabsCount) != 84 ||
		unsafe.Sizeof(mapgen.ModName{}) != 60 ||
		unsafe.Offsetof(mapgen.Theme{}.Debug) != 60 ||
		unsafe.Offsetof(mapgen.Theme{}.MidHallWidth) != 12 ||
		unsafe.Offsetof(mapgen.Theme{}.HallWidthVariance) != 16 {
		t.Fatalf("mapgen theme struct layout mismatch")
	}
}

func TestCStringScanHelpersAndCanTalk(t *testing.T) {
	// cstrstr
	buf, freeBuf := alloc.Make([]byte{}, 32)
	defer freeBuf()
	copy(buf, "hero's_game\x00trailing")
	base := unsafe.Pointer(&buf[0])

	if got := cstrstr(base, "'s_game"); got != unsafe.Pointer(&buf[4]) {
		t.Fatalf("cstrstr match got %p want %p", got, &buf[4])
	}
	if got := cstrstr(base, "hero"); got != base {
		t.Fatalf("cstrstr prefix got %p want %p", got, base)
	}
	if got := cstrstr(base, ""); got != base {
		t.Fatalf("cstrstr empty sub got %p want %p", got, base)
	}
	if got := cstrstr(base, "trailing"); got != nil {
		t.Fatalf("cstrstr read past NUL: got %p", got)
	}
	if got := cstrstr(base, "missing"); got != nil {
		t.Fatalf("cstrstr missing got %p want nil", got)
	}

	// Empty string edge case
	buf[0] = 0
	if got := cstrstr(base, ""); got != base {
		t.Fatalf("cstrstr(empty, empty) got %p want %p", got, base)
	}
	if got := cstrstr(base, "a"); got != nil {
		t.Fatalf("cstrstr(empty, a) got %p want nil", got)
	}

	// cstrchr
	copy(buf, "abca\x00z")
	if got := cstrchr(base, 'a'); got != base {
		t.Fatalf("cstrchr('a') got %p want %p", got, base)
	}
	if got := cstrchr(base, 'c'); got != unsafe.Pointer(&buf[2]) {
		t.Fatalf("cstrchr('c') got %p want %p", got, &buf[2])
	}
	if got := cstrchr(base, 0); got != unsafe.Pointer(&buf[4]) {
		t.Fatalf("cstrchr(NUL) got %p want %p", got, &buf[4])
	}
	if got := cstrchr(base, 'z'); got != nil {
		t.Fatalf("cstrchr past NUL got %p want nil", got)
	}

	// nox_xxx_cliCanTalkMB_4100F0
	wbuf, freeW := alloc.Make([]uint16{}, 8)
	defer freeW()
	wbuf[0], wbuf[1], wbuf[2] = 'H', 0xFF, 0
	if got := nox_xxx_cliCanTalkMB_4100F0((*_Ctype_short)(unsafe.Pointer(&wbuf[0]))); got != 1 {
		t.Fatalf("cliCanTalk(latin1) = %d want 1", got)
	}
	wbuf[1] = 0x100
	if got := nox_xxx_cliCanTalkMB_4100F0((*_Ctype_short)(unsafe.Pointer(&wbuf[0]))); got != 0 {
		t.Fatalf("cliCanTalk(non-latin1) = %d want 0", got)
	}
	wbuf[0] = 0
	if got := nox_xxx_cliCanTalkMB_4100F0((*_Ctype_short)(unsafe.Pointer(&wbuf[0]))); got != 1 {
		t.Fatalf("cliCanTalk(empty) = %d want 1", got)
	}
}

func TestGlobals355MapGenRoomHelpers(t *testing.T) {
	// Test sub_5227B0 point-in-room-object bounding box check.
	room, freeRoom := alloc.New(_Ctype_nox_mapgen_room_t{})
	defer freeRoom()
	obj1, freeObj1 := alloc.New(_Ctype_nox_mapgen_roomObj_t{})
	defer freeObj1()
	obj2, freeObj2 := alloc.New(_Ctype_nox_mapgen_roomObj_t{})
	defer freeObj2()

	obj1.min = _Ctype_float2{field_0: 10, field_4: 20}
	obj1.max = _Ctype_float2{field_0: 30, field_4: 40}
	obj2.min = _Ctype_float2{field_0: 100, field_4: 200}
	obj2.max = _Ctype_float2{field_0: 110, field_4: 210}
	obj1.next = obj2
	room.objs = obj1

	pt, freePt := alloc.New(_Ctype_float2{})
	defer freePt()

	// Inside first object
	*pt = _Ctype_float2{field_0: 20, field_4: 30}
	if sub_5227B0(room, &pt.field_0) != 1 {
		t.Fatalf("sub_5227B0 inside obj1 = 0 want 1")
	}
	// On boundary of second object
	*pt = _Ctype_float2{field_0: 100, field_4: 210}
	if sub_5227B0(room, &pt.field_0) != 1 {
		t.Fatalf("sub_5227B0 on obj2 edge = 0 want 1")
	}
	// Outside both objects
	*pt = _Ctype_float2{field_0: 50, field_4: 50}
	if sub_5227B0(room, &pt.field_0) != 0 {
		t.Fatalf("sub_5227B0 outside = 1 want 0")
	}

	// Test MapGen().SampleRoom with scale=0 (deterministic center) unblocked vs blocked.
	room.rect.field_0 = 0
	room.rect.field_4 = 0
	room.rect.field_8 = 20
	room.rect.field_C = 20
	room.objs = nil
	out, freeOut := alloc.New(_Ctype_float2{})
	defer freeOut()
	if got := MapGen().SampleRoom((*mapgen.Room)(unsafe.Pointer(room)), 0, (*types.Pointf)(unsafe.Pointer(out))); got != 1 {
		t.Fatalf("SampleRoom(unblocked) = %d want 1", got)
	}
	if out.field_0 != 10 || out.field_4 != 10 {
		t.Fatalf("SampleRoom(scale=0) = (%v, %v) want (10, 10)", out.field_0, out.field_4)
	}
	// Cover center (10, 10) so all 10 samples collide.
	obj1.min = _Ctype_float2{field_0: 5, field_4: 5}
	obj1.max = _Ctype_float2{field_0: 15, field_4: 15}
	obj1.next = nil
	room.objs = obj1
	if got := MapGen().SampleRoom((*mapgen.Room)(unsafe.Pointer(room)), 0, (*types.Pointf)(unsafe.Pointer(out))); got != 0 {
		t.Fatalf("SampleRoom(fully blocked) = %d want 0", got)
	}

	// Test nox_xxx_mapGenPrepareRoom_521990 reads mapgen.Theme fields cleanly.
	ts, freeTS := alloc.New(mapgen.Theme{})
	defer freeTS()
	ts.MidRoomSize = 10
	ts.RoomVariance = 2
	ts.UseDoors = 1
	r := nox_xxx_mapGenPrepareRoom_521990(_Ctype_int(uintptr(unsafe.Pointer(ts))))
	if r == nil {
		t.Fatalf("nox_xxx_mapGenPrepareRoom_521990 returned nil")
	}
	defer ctestFree(unsafe.Pointer(r))
	if r.kind != 1 || r.width < 5 || r.height < 5 {
		t.Fatalf("unexpected prepared room: kind=%d w=%d h=%d", r.kind, r.width, r.height)
	}
}
