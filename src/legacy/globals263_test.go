package legacy

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of fire, electricity, and poison protection, unit freeze, default
// object collision, projectile, spark, sulphur shot, death ball fragment, wall-reflect spark,
// trapdoor, and teleport wake collisions, gold initialization, field guide damage bonus, spell
// phoneme audio broadcast, distance threshold check, and point-on-line projection. The expected
// values are those of the original C code.

func TestFireElectrPoisonProtectFreezeCollideGoldGuideLine(t *testing.T) {
	s := newTestServer(t)
	vm := newTestScript(t, s)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	snd := traceSounds(t, s)
	names := []string{"ThrowingStone", "ImpShot", "Wolf", "Bat"}
	setTestTypes(t, s, names...)
	t.Cleanup(func() {
		s.Players.ResetAll()
		s.Abils.Reset()
		testDeleted, testMapDamages = nil, nil
		ctest263Callback5SetRet(0)
		ctest263Callback5Log()
	})

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	gd.Global["firespellprotection"] = balance.Array{0.1, 0.25, 0.5}
	gd.Global["electricityspellprotection"] = balance.Array{0.1, 0.25, 0.5}
	gd.Global["poisonspellprotection"] = balance.Array{0.1, 0.25, 0.5}
	gd.Global["urchinstonedamage"] = balance.Float(12.0)
	gd.Global["impshotdamage"] = balance.Float(18.0)
	gd.Global["fieldguidedamagebonus"] = balance.Float(1.25)

	fnFire := uint32(uintptr(ctestfn_sub_4DFD10()))
	fnElectr := uint32(uintptr(ctestfn_nox_xxx_buff_4DFD80()))
	fnPoison := uint32(uintptr(ctestfn_nox_xxx_checkPoisonProtectEnch_4DFDE0()))
	fnSulphur := uint32(uintptr(ctestfn_nox_xxx_collideSulphurShot_4E9E50()))
	cb5 := uint32(uintptr(ctest263Callback5()))

	g1567712 := cmemmap(0x5D4594, 1567712, 4).restored(t)
	g1567948 := cmemmap(0x5D4594, 1567948, 8).restored(t)
	mapOn := cvar(ctestvar_dword_5d4594_2488620()).restored(t)
	mapPos := cmemmap(0x5D4594, 2488612, 8).restored(t)
	cache := cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	need := cvar(ctestvar_nox_server_needInitNetCodeCache()).restored(t)
	t.Cleanup(func() { s.Objs.List = nil })

	q10256 := cvar(ctestvar_qword_581450_10256()).restored(t)
	*(*float64)(q10256.ptr(0)) = 0.5
	q10248 := cmemmap(0x581450, 10248, 24).restored(t)
	*(*float64)(q10248.ptr(0)) = 0.25
	*(*float64)(q10248.ptr(8)) = 0.5
	*(*float64)(q10248.ptr(16)) = 1.5

	guides := cmemmap(0x587000, 70500, 4*41).restored(t)
	var guideStrs testMems
	for _, n := range append(names, "Unknown") {
		guideStrs = append(guideStrs, newCstr(t, n))
	}

	var moveCalls []any
	var stateCalls []any
	var mems testMems
	oldMove := Nox_xxx_unitMove_4E7010
	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_unitMove_4E7010 = func(a1 *server.Object, a2 types.Pointf) {
		moveCalls = append(moveCalls, mems.ref(uint32(uintptr(unsafe.Pointer(a1)))), math.Float32bits(a2.X), math.Float32bits(a2.Y))
	}
	Nox_xxx_playerSetState_4FA020 = func(a1 *server.Object, a2 server.PlayerState) bool {
		stateCalls = append(stateCalls, mems.ref(uint32(uintptr(unsafe.Pointer(a1)))), int(a2))
		return true
	}
	t.Cleanup(func() {
		Nox_xxx_unitMove_4E7010 = oldMove
		Nox_xxx_playerSetState_4FA020 = oldSetState
	})

	newAlignedUD := func(t testing.TB) cmem {
		buf := newCmem(t, 2048)
		off := (256 - int(uintptr(buf.ptr(0))&0xFF)) & 0xFF
		return buf[off : off+1600]
	}

	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		snd.evs = snd.evs[:0]
		s.Players.ResetAll()
		s.Abils.Reset()
		testDeleted, testMapDamages = testDeleted[:0], nil
		moveCalls = moveCalls[:0]
		stateCalls = stateCalls[:0]
		mems = nil
		ctest263Callback5SetRet(0)
		ctest263Callback5Log()

		s.SetFrame(uint32(r.IntN(200) + 10))
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 4, 2048, 4096, 6148}[r.IntN(5)]))

		var ret any
		switch r.IntN(18) {
		case 0, 1, 2:
			which := r.IntN(3)
			targetFn := []uint32{fnFire, fnElectr, fnPoison}[which]
			otherFn := []uint32{fnElectr, fnPoison, fnFire}[which]
			buffBit := []int{17, 20, 18}[which]
			if r.IntN(6) == 0 {
				switch which {
				case 0:
					ret = math.Float64bits(ctest_nox_xxx_checkFireProtect_4DFE40(nil))
				case 1:
					ret = math.Float64bits(ctest_nox_xxx_checkElectrProtect_4DFF40(nil))
				case 2:
					ret = math.Float64bits(ctest_nox_xxx_getPoisonDmg_4E0040(nil))
				}
				break
			}
			u := newObject(t)
			u.set32(8, []uint32{0, 0x1000, 0x13001000}[r.IntN(3)])
			uMods := newCmem(t, 16)
			for j := 0; j < 4; j++ {
				if r.IntN(2) == 0 {
					m := newCmem(t, 128)
					m.set32(112, []uint32{targetFn, otherFn, 0}[r.IntN(3)])
					m.set32(120, math.Float32bits([]float32{0.0, 0.15, 0.3, 0.5, 0.8}[r.IntN(5)]))
					uMods.setPtr(4*j, m)
				}
			}
			u.setPtr(692, uMods)
			if r.IntN(3) != 0 {
				var head cmem
				for k := 0; k < 1+r.IntN(2); k++ {
					it := newObject(t)
					it.set32(16, []uint32{0, 0x100}[r.IntN(2)])
					it.set32(8, []uint32{0, 0x1000, 0x13001000}[r.IntN(3)])
					itMods := newCmem(t, 16)
					for j := 0; j < 4; j++ {
						if r.IntN(2) == 0 {
							m := newCmem(t, 128)
							m.set32(112, []uint32{targetFn, otherFn, 0}[r.IntN(3)])
							m.set32(120, math.Float32bits([]float32{0.0, 0.2, 0.4, 0.6}[r.IntN(4)]))
							itMods.setPtr(4*j, m)
						}
					}
					it.setPtr(692, itMods)
					it.setPtr(496, head)
					head = it
				}
				u.setPtr(504, head)
			}
			if r.IntN(2) == 0 {
				u.set32(340, 1<<buffBit)
				u[408+buffBit] = uint8(1 + r.IntN(3))
			}
			switch which {
			case 0:
				ret = math.Float64bits(ctest_nox_xxx_checkFireProtect_4DFE40(u.ptr(0)))
			case 1:
				ret = math.Float64bits(ctest_nox_xxx_checkElectrProtect_4DFF40(u.ptr(0)))
			case 2:
				ret = math.Float64bits(ctest_nox_xxx_getPoisonDmg_4E0040(u.ptr(0)))
			}
		case 3:
			g1567712.set32(0, []uint32{0, 77}[r.IntN(2)])
			u := newObject(t)
			setObjServer(t, u, s)
			ud := newAlignedUD(t)
			pi := newCmem(t, 4800)
			pi[2064] = uint8(r.IntN(4))
			ud.setPtr(276, pi)
			ud[544] = uint8(int8([]int{-1, 0, 1}[r.IntN(3)]))
			for i := 0; i < 4; i++ {
				ud.set32(552+24*i, []uint32{0, 1, 5}[r.IntN(3)])
				ud.set32(552+24*i+20, 0)
			}
			u.setPtr(748, ud)
			u.set32(8, []uint32{0, 2, 4, 6}[r.IntN(4)])
			u.set32(16, []uint32{0, 2, 0x8000}[r.IntN(3)])
			u.set32(36, uint32(r.IntN(50)+1))
			mems = append(mems, u, ud)
			if r.IntN(2) == 0 {
				var chHead cmem
				for k := 0; k < 2; k++ {
					ch := newObject(t)
					setObjServer(t, ch, s)
					chUD := newAlignedUD(t)
					chUD[1440] = []uint8{0, 0x80}[r.IntN(2)]
					chUD[544] = 0
					ch.setPtr(748, chUD)
					ch.set32(8, []uint32{0, 2}[r.IntN(2)])
					ch.set32(16, []uint32{0, 0x8000}[r.IntN(2)])
					ch.setPtr(512, chHead)
					chHead = ch
					mems = append(mems, ch, chUD)
				}
				u.setPtr(516, chHead)
			}
			v := ctest_nox_xxx_unitFreeze_4E79C0((*nox_object_t)(u.ptr(0)), int32(r.IntN(100)+1))
			ret = []any{v, u.u32(16), g1567712.u32(0), ud[544]}
		case 4:
			a3 := newCmem(t, 8)
			ret = ctest_nox_objectCollideDefault(int32(r.IntN(10)), int32(r.IntN(10)), a3.ptr(0))
		case 5:
			if r.IntN(3) == 0 {
				g1567948.set32(0, 0)
				g1567948.set32(4, 0)
			}
			a1 := newObject(t)
			d1 := newCmem(t, 8)
			d1.set32(0, uint32(r.IntN(50)+5))
			a1.setPtr(700, d1)
			a1.set16(4, uint16([]int{0, 1, 2, 3}[r.IntN(4)]))
			mems = append(mems, a1)
			var p2 int32
			if r.IntN(2) == 0 {
				a2 := newObject(t)
				a2.set32(716, cb5)
				mems = append(mems, a2)
				p2 = a2.addr(0)
				ctest263Callback5SetRet(int32(r.IntN(2)))
			} else {
				mapOn.set32(0, uint32(r.IntN(2)))
				mapPos.set32(0, uint32(r.IntN(40)))
				mapPos.set32(4, uint32(r.IntN(40)))
			}
			ctest_nox_xxx_collideProjectileGeneric_4E87B0(a1.addr(0), p2)
			ret = []any{g1567948.u32(0), g1567948.u32(4)}
		case 6:
			a1 := newObject(t)
			d1 := newCmem(t, 8)
			d1.set32(0, uint32(r.IntN(50)+5))
			a1.setPtr(700, d1)
			a1.set32(64, math.Float32bits(float32(r.IntN(200))))
			a1.set32(68, math.Float32bits(float32(r.IntN(200))))
			mems = append(mems, a1)
			var p2 int32
			if r.IntN(2) == 0 {
				a2 := newObject(t)
				a2.set32(716, cb5)
				mems = append(mems, a2)
				p2 = a2.addr(0)
				ctest263Callback5SetRet(int32(r.IntN(2)))
			}
			ctest_nox_xxx_collideProjectileSpark_4E8880(a1.addr(0), p2)
		case 7:
			a1 := newObject(t)
			d1 := newCmem(t, 8)
			d1.set32(0, uint32(r.IntN(30)+5))
			a1.setPtr(700, d1)
			a1.set32(696, []uint32{0, fnSulphur}[r.IntN(2)])
			a1.set32(64, math.Float32bits(float32(r.IntN(200))))
			a1.set32(68, math.Float32bits(float32(r.IntN(200))))
			a1.set32(80, math.Float32bits(float32(r.IntN(20)-10)))
			a1.set32(84, math.Float32bits(float32(r.IntN(20)-10)))
			a1[52] = []uint8{0, 1}[r.IntN(2)]
			mems = append(mems, a1)
			var p2 int32
			var p3 unsafe.Pointer
			switch r.IntN(3) {
			case 0:
				a2 := newObject(t)
				a2.set32(716, cb5)
				a2[52] = []uint8{0, 1}[r.IntN(2)]
				mems = append(mems, a2)
				p2 = a2.addr(0)
				ctest263Callback5SetRet(int32(r.IntN(2)))
			case 1:
				a3 := newCmem(t, 8)
				a3.set32(0, math.Float32bits(1.0))
				a3.set32(4, math.Float32bits(0.0))
				p3 = a3.ptr(0)
			}
			ctest_nox_xxx_collideSulphurShot2_4E9D80(a1.addr(0), p2, p3)
			ret = []any{a1.u32(80), a1.u32(84)}
		case 8:
			a1 := newObject(t)
			a1.set32(64, math.Float32bits(float32(r.IntN(200))))
			a1.set32(68, math.Float32bits(float32(r.IntN(200))))
			a1.set32(80, math.Float32bits(float32(r.IntN(20)-10)))
			a1.set32(84, math.Float32bits(float32(r.IntN(20)-10)))
			mems = append(mems, a1)
			var p2 int32
			var p3 unsafe.Pointer
			switch r.IntN(3) {
			case 0:
				a2 := newObject(t)
				a2.set32(716, cb5)
				mems = append(mems, a2)
				p2 = a2.addr(0)
				ctest263Callback5SetRet(int32(r.IntN(2)))
			case 1:
				a3 := newCmem(t, 8)
				a3.set32(0, math.Float32bits(0.0))
				a3.set32(4, math.Float32bits(1.0))
				p3 = a3.ptr(0)
			}
			ctest_nox_xxx_collideDeathBallFragment_4E9FE0(a1.addr(0), p2, p3)
			ret = []any{a1.u32(80), a1.u32(84)}
		case 9:
			a1 := newObject(t)
			d1 := newCmem(t, 8)
			d1.set32(0, uint32(r.IntN(30)+5))
			a1.setPtr(700, d1)
			a1.set32(64, math.Float32bits(float32(r.IntN(200))))
			a1.set32(68, math.Float32bits(float32(r.IntN(200))))
			a1.set32(80, math.Float32bits(float32(r.IntN(20)-10)))
			a1.set32(84, math.Float32bits(float32(r.IntN(20)-10)))
			mems = append(mems, a1)
			var p2 int32
			var p3 unsafe.Pointer
			switch r.IntN(3) {
			case 0:
				a2 := newObject(t)
				a2.set32(716, cb5)
				mems = append(mems, a2)
				p2 = a2.addr(0)
				ctest263Callback5SetRet(int32(r.IntN(2)))
			case 1:
				a3 := newCmem(t, 8)
				a3.set32(0, math.Float32bits([]float32{-1.0, 0.0, 1.0}[r.IntN(3)]))
				a3.set32(4, math.Float32bits([]float32{-1.0, 1.0}[r.IntN(2)]))
				p3 = a3.ptr(0)
			}
			ctest_nox_xxx_collideWallReflectSpark_4EA200(a1.addr(0), p2, (*float2)(p3))
			ret = []any{a1.u32(80), a1.u32(84)}
		case 10:
			a1 := newObject(t)
			d1 := newCmem(t, 8)
			d1.set32(0, uint32(r.IntN(30)+5))
			a1.setPtr(700, d1)
			ud1 := newCmem(t, 32)
			ud1.set32(12, []uint32{0, 4, 5}[r.IntN(3)])
			a1.setPtr(748, ud1)
			mems = append(mems, a1)
			var p2 int32
			var a2 cmem
			if r.IntN(2) == 0 {
				a2 = newObject(t)
				a2.set32(8, []uint32{0, 4}[r.IntN(2)])
				a2.set32(716, cb5)
				ud2 := newCmem(t, 300)
				pi2 := newCmem(t, 4800)
				pi2[2064] = uint8(r.IntN(4))
				ud2.setPtr(276, pi2)
				a2.setPtr(748, ud2)
				mems = append(mems, a2)
				p2 = a2.addr(0)
				ctest263Callback5SetRet(int32(r.IntN(2)))
			}
			ctest_nox_xxx_collideSpark_4EA300(a1.addr(0), p2, nil)
			if a2 != nil {
				ret = []any{a2[541], a2.u16(542)}
			}
		case 11:
			a1 := newObject(t)
			v2 := newCmem(t, 32)
			v2.set32(8, uint32(r.IntN(100)))
			v2.set32(12, uint32(r.IntN(100)))
			v2.set16(20, []uint16{0, 15}[r.IntN(2)])
			v2.set32(24, []uint32{0, 1}[r.IntN(2)])
			a1.setPtr(700, v2)
			a1.set32(16, []uint32{0, 0x1000000}[r.IntN(2)])
			a1.set32(56, math.Float32bits(100.0))
			a1.set32(60, math.Float32bits(100.0))
			a1.set32(172, []uint32{0, 2}[r.IntN(2)])
			a1.set32(176, math.Float32bits(50.0))
			a1.set32(184, math.Float32bits([]float32{10.0, 40.0}[r.IntN(2)]))
			a1.set32(188, math.Float32bits([]float32{10.0, 40.0}[r.IntN(2)]))
			if r.IntN(2) == 0 {
				a1.set32(192, math.Float32bits(10.0))
				a1.set32(196, math.Float32bits(-20.0))
				a1.set32(200, math.Float32bits(-10.0))
				a1.set32(204, math.Float32bits(20.0))
				a1.set32(208, math.Float32bits(10.0))
				a1.set32(212, math.Float32bits(10.0))
			}
			mems = append(mems, a1, v2)
			var p2 int32
			var a2 cmem
			if r.IntN(5) != 0 {
				a2 = newObject(t)
				a2.set32(8, []uint32{0, 4, 0x80}[r.IntN(3)])
				a2.set32(172, []uint32{1, 2, 3}[r.IntN(3)])
				a2.set32(56, math.Float32bits(100.0))
				a2.set32(60, math.Float32bits(100.0))
				a2.set32(176, math.Float32bits([]float32{10.0, 25.0}[r.IntN(2)]))
				a2.set32(184, math.Float32bits([]float32{5.0, 25.0}[r.IntN(2)]))
				a2.set32(188, math.Float32bits([]float32{5.0, 25.0}[r.IntN(2)]))
				if r.IntN(2) == 0 {
					d := s.Abils.GetFor((*server.Object)(a2.ptr(0)))
					d.ExecList = &server.ExecAbilityClass{Abil: 4}
				}
				mems = append(mems, a2)
				p2 = a2.addr(0)
			}
			ctest_nox_xxx_collideTrapDoor_4EAB60(a1.addr(0), p2)
			if a2 != nil {
				ret = []any{a2.u32(16), a2[156:172].clone(), v2[16:28].clone()}
			}
		case 12:
			a1 := newObject(t)
			v3 := newCmem(t, 8)
			v3.set32(0, uint32(r.IntN(500)))
			v3.set32(4, uint32(r.IntN(500)))
			a1.setPtr(700, v3)
			mems = append(mems, a1)
			var p2 int32
			var a2 cmem
			if r.IntN(3) != 0 {
				a2 = newObject(t)
				a2[8] = []uint8{2, 4, 0x80}[r.IntN(3)]
				a2.set32(56, math.Float32bits(50.0))
				a2.set32(60, math.Float32bits(60.0))
				mems = append(mems, a2)
				p2 = a2.addr(0)
			}
			ctest_sub_4EACA0((*server.Object)(intPtr(a1.addr(0))), p2)
			if a2 != nil {
				ret = a2[164:172].clone()
			}
		case 13:
			a1 := newObject(t)
			v2 := newCmem(t, 8)
			v2.set32(0, math.Float32bits(float32(r.IntN(500))))
			v2.set32(4, math.Float32bits(float32(r.IntN(500))))
			a1.setPtr(700, v2)
			if r.IntN(2) == 0 {
				ow := newObject(t)
				ow[8] = []uint8{0, 4}[r.IntN(2)]
				a1.setPtr(508, ow)
				mems = append(mems, ow)
			}
			mems = append(mems, a1)
			var p2 int32
			if r.IntN(4) != 0 {
				a2 := newObject(t)
				a2.set32(8, []uint32{0, 2, 4}[r.IntN(3)])
				a2.set32(340, []uint32{0, 1 << 0, 1 << 14}[r.IntN(3)])
				a2.set32(56, math.Float32bits(70.0))
				a2.set32(60, math.Float32bits(80.0))
				mems = append(mems, a2)
				p2 = a2.addr(0)
			}
			ctest_nox_xxx_collideTeleportWake_4EAE30((*server.Object)(intPtr(a1.addr(0))), p2)
		case 14:
			a1 := newObject(t)
			gold := newCmem(t, 4)
			gold.set32(0, []uint32{0, 0, 100}[r.IntN(3)])
			a1.setPtr(692, gold)
			for i, n := 0, r.IntN(3); i < n; i++ {
				pi := cmemAt(s.Players.NewRaw(i).C(), 4800)
				if r.IntN(2) == 0 {
					u := newObject(t)
					u.set32(28, math.Float32bits(float32(r.IntN(100)+10)))
					pi.setPtr(2056, u)
				}
			}
			v := ctest_nox_xxx_unitInitGold_4F04B0(a1.addr(0))
			if gold.u32(0) == 100 {
				ret = uint32(100)
			} else {
				ret = []any{v, gold.u32(0)}
			}
		case 15:
			for i := 0; i < 41; i++ {
				guides.setPtr(4*i, guideStrs[r.IntN(len(guideStrs))])
			}
			a1 := newObject(t)
			a2 := newObject(t)
			a1.set32(8, []uint32{0, 4}[r.IntN(2)])
			a2.set32(8, []uint32{0, 2}[r.IntN(2)])
			a2.set16(4, uint16(1+r.IntN(len(names))))
			ud := newCmem(t, 300)
			pi := newCmem(t, 4500)
			for i := 4244; i < 4500; i += 4 {
				pi.set32(i, uint32(r.IntN(2)))
			}
			ud.setPtr(276, pi)
			a1.setPtr(748, ud)
			a3 := newCmem(t, 4)
			a3.set32(0, uint32(r.IntN(50)+10))
			v := ctest_sub_4FB050((*server.Object)(intPtr(a1.addr(0))), a2.addr(0), a3.ptr(0))
			ret = []any{v, a3.u32(0)}
		case 16:
			setGameFlags(t, 1)
			need.set32(0, 1)
			for i := range cache {
				cache[i] = 0
			}
			a1 := newCmem(t, 9*ctestObjectSize)
			a1.set32(36, uint32(r.IntN(10)+1))
			s.Objs.List = (*server.Object)(a1.ptr(0))
			mems = append(mems, a1)
			for i, n := 0, r.IntN(3); i < n; i++ {
				pi := cmemAt(s.Players.NewRaw(i).C(), 4800)
				var u cmem
				if i == 0 && r.IntN(2) == 0 {
					u = a1
				} else {
					u = newObject(t)
					u.set32(36, uint32(20+i))
					mems = append(mems, u)
				}
				u.set32(8, 4)
				ud := newCmem(t, 280)
				ud.setPtr(276, pi)
				u.setPtr(748, ud)
				pi.setPtr(2056, u)
			}
			v := ctest_sub_4FC960(a1.addr(0), int8(r.IntN(10)))
			s.Objs.List = nil
			ret = mems.ref(uint32(v))
		case 17:
			if r.IntN(3) == 0 {
				a1 := newObject(t)
				a1.set32(56, math.Float32bits(100.0))
				a1.set32(60, math.Float32bits(200.0))
				a2 := newCmem(t, 8)
				a2.set32(0, math.Float32bits(100.0+[]float32{-8.0, -2.0, 2.0, 8.0}[r.IntN(4)]))
				a2.set32(4, math.Float32bits(200.0+[]float32{-8.0, -2.0, 2.0, 8.0}[r.IntN(4)]))
				ret = ctest_sub_4FEA70((*server.Object)(intPtr(a1.addr(0))), (*float2)(a2.ptr(0)))
			} else {
				a1 := newCmem(t, 16)
				a2 := newCmem(t, 8)
				a3 := newCmem(t, 8)
				x0 := float32(r.IntN(100) - 50)
				y0 := float32(r.IntN(100) - 50)
				dx := []float32{-30.0, 0.0, 10.0, 30.0}[r.IntN(4)]
				dy := []float32{-30.0, -10.0, 10.0, 30.0}[r.IntN(4)]
				a1.set32(0, math.Float32bits(x0))
				a1.set32(4, math.Float32bits(y0))
				a1.set32(8, math.Float32bits(x0+dx))
				a1.set32(12, math.Float32bits(y0+dy))
				a2.set32(0, math.Float32bits(x0+[]float32{-50.0, 0.5 * dx, 50.0}[r.IntN(3)]))
				a2.set32(4, math.Float32bits(y0+[]float32{-50.0, 0.5 * dy, 50.0}[r.IntN(3)]))
				if r.IntN(2) == 0 {
					a4 := float32(math.Hypot(float64(dx), float64(dy)))
					ctest_sub_57C790((*float4)(a1.ptr(0)), (*float2)(a2.ptr(0)), (*float2)(a3.ptr(0)), a4)
					ret = a3.clone()
				} else {
					v := ctest_nox_xxx_mathPointOnTheLine_57C8A0((*float4)(a1.ptr(0)), (*float2)(a2.ptr(0)), (*float2)(a3.ptr(0)))
					ret = []any{v, a3.clone()}
				}
			}
		}

		var delRefs []uint32
		for _, p := range testDeleted {
			delRefs = append(delRefs, mems.ref(uint32(p)))
		}
		var dmgs []any
		for i := 0; i+4 < len(testMapDamages); i += 5 {
			dmgs = append(dmgs, testMapDamages[i:i+4], mems.ref(uint32(testMapDamages[i+4].(uintptr))))
		}
		var cbLogs [][5]uint32
		for _, e := range ctest263Callback5Log() {
			cbLogs = append(cbLogs, [5]uint32{
				mems.ref(uint32(e[0])),
				mems.ref(uint32(e[1])),
				mems.ref(uint32(e[2])),
				uint32(e[3]),
				uint32(e[4]),
			})
		}
		res = append(res, ret, delRefs, dmgs, cbLogs, moveCalls, stateCalls, vm.refs(mems), net.sent(), nl.take(), snd.take(mems))
	}
	require.Equal(t, "b0c34ce9b9e6eed22ae95f1e1ec7152ddd73c06a", hashResults(res...))
}
