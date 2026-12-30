package legacy

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

func setup367(t *testing.T) (*server.Server, cmem, cmem) {
	s := newTestServer(t)
	setGameFlags(t, 0)
	setTestTypes(t, s, "Wolf", "Glyph", "GameBall", "MediumFlame", "TelekinesisHand")
	t.Cleanup(s.Types.Free)
	newServerObjs(t, s, 64)
	newTestNetList(t, s)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	require.NotZero(t, s.Walls.Init())
	t.Cleanup(s.Walls.Free)
	s.SetTickRate(30)
	s.SetFrame(100)
	cvar(glyph367(), 4).restored(t).set32(0, 0)
	clear(cmemmap(0x5D4594, 2487728, 8).restored(t))
	cmemmap(0x5D4594, 1569740, 8).restored(t).set32(0, 999)
	created, forces := testCreatedAt, testForces
	testCreatedAt, testForces = nil, nil
	t.Cleanup(func() { testCreatedAt, testForces = created, forces })
	gd := &balance.File{Global: make(balance.Config)}
	for key, value := range map[string]balance.Float{"PushPowerCoeff": 2, "PullPowerCoeff": 3, "BurnDuration": 123, "ShockEnchantDuration": 44, "ConfuseEnchantDuration": 55, "StunEnchantDuration": 66} {
		gd.Global[key] = value
		gd.Global[strings.ToLower(key)] = value
	}
	for key, value := range map[string]balance.Float{"FistSpeed": 7, "MeteorSpeed": 11, "ToxicCloudLifetime": 2.5, "LesserHealAmount": 10, "EarthquakeRange": 100} {
		gd.Global[key] = value
		gd.Global[strings.ToLower(key)] = value
	}
	for key, value := range map[string]balance.Array{"FistOfVengeanceDamage": {12, 24, 36, 48, 60}, "MeteorDamage": {21, 42}, "EarthquakeDamage": {50, 100}, "EarthquakeJiggle": {1, 2}, "ChannelLifeCoeff": {1.75}, "ShieldDuration": {60, 90}, "ShieldHealth": {20, 40}} {
		gd.Global[key] = value
		gd.Global[strings.ToLower(key)] = value
	}
	gd.Global["ManaDrainRange"] = balance.Float(150)
	gd.Global["manadrainrange"] = gd.Global["ManaDrainRange"]
	gd.Global["ManaDrainCoeff"] = balance.Array{1.75}
	gd.Global["manadraincoeff"] = gd.Global["ManaDrainCoeff"]
	for key, v := range map[string]float64{"LightningRange": 150, "LightningSearchTime": 15, "EnergyBoltGlyphDamage": 25} {
		gd.Global[key] = balance.Float(v)
		gd.Global[strings.ToLower(key)] = gd.Global[key]
	}
	gd.Global["EnergyBoltDamage"] = balance.Array{2.75}
	gd.Global["energyboltdamage"] = gd.Global["EnergyBoltDamage"]
	gd.Global["FireballSpeedCoeff"] = balance.Array{1, 2}
	gd.Global["fireballspeedcoeff"] = gd.Global["FireballSpeedCoeff"]
	gd.Global["ShockTrapDamage"] = balance.Array{5, 11, 22}
	gd.Global["shocktrapdamage"] = gd.Global["ShockTrapDamage"]
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	p := cmemAt(s.NewObjectByTypeID("Wolf").CObj(), 768)
	p.setf32(56, 500)
	p.setf32(60, 500)
	p.setPtr(556, newCmem(t, 32))
	p.setPtr(748, newCmem(t, 2400))
	return s, p, newCmem(t, 12)
}

func TestSpells367Targets(t *testing.T) {
	_, p, args := setup367(t)
	for _, name := range []string{"heal", "mana", "fumble", "confuse", "stun", "shock", "poison", "cure", "hand"} {
		require.Zero(t, cast367(name, 0, args.ptr(0), 1), name)
	}
	args.setPtr(0, p)
	hp := cmemAt(ldPtr(p.ptr(0), 556), 32)
	hp.set16(4, 87)
	require.Equal(t, 1, cast367("heal", 0, args.ptr(0), 2))
	require.Equal(t, uint16(87), hp.u16(0))
	require.Equal(t, uint16(87), hp.u16(2))
	require.Equal(t, 1, cast367("mana", 0, args.ptr(0), 2))
	require.Equal(t, 1, cast367("hand", 0, args.ptr(0), 2))
	require.Equal(t, 1, cast367("poison", 0, args.ptr(0), 3))
	require.Equal(t, byte(3), p[540])
	for i, level := range []int{1, 2, 1} {
		require.Equal(t, 1, cast367("cure", 0, args.ptr(0), level))
		require.Equal(t, []byte{2, 0, 0}[i], p[540])
	}
	require.Equal(t, 1, cast367("cure", p.addr(0), args.ptr(0), 1))
}

func TestSpells367Enchantments(t *testing.T) {
	s, p, args := setup367(t)
	args.setPtr(0, p)
	ud := cmemAt(ldPtr(p.ptr(0), 748), 2400)
	pl := newCmem(t, 4800)
	ud.setPtr(276, pl)
	for _, tc := range []struct {
		name           string
		class          uint32
		mass           float32
		role           byte
		buff, duration int
	}{
		{"confuse", 2, 10, 0, 3, 55}, {"stun", 2, 15, 0, 5, 66}, {"stun", 2, 16, 0, 4, 66}, {"stun", 4, 10, 0, 4, 66}, {"stun", 4, 10, 1, 5, 66}, {"shock", 2, 10, 0, 22, 44}, {"hand", 4, 10, 0, 24, 600},
	} {
		p.set32(8, tc.class)
		p.setf32(120, tc.mass)
		pl[2251] = tc.role
		clear(p[340:440])
		require.Equal(t, 1, cast367(tc.name, 0, args.ptr(0), 2))
		require.Equal(t, uint32(1<<tc.buff), p.u32(340), tc)
		require.Equal(t, uint16(tc.duration), p.u16(344+2*tc.buff), tc)
		require.Equal(t, byte(2), p[408+tc.buff])
	}
	require.Len(t, testCreatedAt, 4)
	require.Equal(t, uint32(p.addr(0)), testCreatedAt[1])
	ud.set16(4, 5)
	ud.set16(8, 100)
	require.Equal(t, 1, cast367("mana", 0, args.ptr(0), 1))
	require.Equal(t, uint16(100), ud.u16(4))
	glyph := s.NewObjectByTypeID("Glyph")
	g332ResetDmg()
	p.set32(716, g332DamageCbPtr())
	require.Equal(t, 1, cast367("shock", int32(uintptr(glyph.CObj())), args.ptr(0), 2))
	calls, dmg := g332DmgStats()
	require.Equal(t, int32(1), calls)
	require.Equal(t, int32(11), dmg)
}

func TestSpells367Fumble(t *testing.T) {
	s, p, args := setup367(t)
	args.setPtr(0, p)
	p.set32(8, 2)
	p.set32(12, 0x2000)
	require.Equal(t, 1, cast367("fumble", p.addr(0), args.ptr(0), 1))
	require.Empty(t, testForces)
	p.set32(12, 0)
	require.Equal(t, 1, cast367("fumble", p.addr(0), args.ptr(0), 1))
	require.Equal(t, float64(50), testForces[3])
	p.set32(12, 0x10)
	for _, class := range []uint32{0x1000, 0x2000000, 8} {
		item := newObject(t)
		item.set32(8, class)
		item.set32(12, 2)
		item.set32(16, 0x100)
		(*server.Object)(item.ptr(0)).Drop = dropFunc367()
		item.set32(496, p.u32(504))
		p.setPtr(504, item)
	}
	ball := s.NewObjectByTypeID("GameBall")
	s.ObjSetOwner((*server.Object)(p.ptr(0)), ball)
	s.ObjSetOwner((*server.Object)(p.ptr(0)), s.NewObjectByTypeID("Wolf"))
	require.Equal(t, 1, cast367("fumble", p.addr(0), args.ptr(0), 1))
	require.Nil(t, ball.ObjOwner)
	require.Equal(t, float64(100), testForces[7])
	item := ldPtr(p.ptr(0), 504)
	require.Equal(t, uint32(0x100), ldU32(item, 16))
	require.Zero(t, ldU32(ldPtr(item, 496), 16))
	require.Zero(t, ldU32(ldPtr(ldPtr(item, 496), 496), 16))
}

func TestSpells367Burn(t *testing.T) {
	s, p, args := setup367(t)
	args.setf32(4, 520)
	args.setf32(8, 510)
	require.Zero(t, cast367("burn", 0, args.ptr(0), 0))
	require.Zero(t, cast367("burn", p.addr(0), nil, 0))
	p.set32(8, 4)
	cmemAt(ldPtr(p.ptr(0), 748), 2400).setPtr(276, newCmem(t, 4800))
	p.setf32(56, -500)
	require.Zero(t, cast367("burn", p.addr(0), args.ptr(0), 0))
	p.setf32(56, 500)
	for i, x := range []float32{520, 500} {
		if i == 1 {
			p.set16(4, uint16(s.Types.IndByID("Glyph")))
		}
		require.Equal(t, 1, cast367("burn", p.addr(0), args.ptr(0), 0))
		require.Equal(t, math.Float32bits(x), testCreatedAt[4*i+2])
		flame := u32Ptr(testCreatedAt[4*i].(uint32))
		require.Equal(t, uint32(223), ldU32(flame, 136))
	}
}

func TestSpells367Force(t *testing.T) {
	s, p, _ := setup367(t)
	target := s.NewObjectByTypeID("Wolf")
	m := cmemAt(target.CObj(), 768)
	m.set32(16, uint32(object.FlagActive))
	m.setf32(56, 503)
	m.setf32(60, 504)
	m.setf32(120, 2)
	m.set32(172, 2)
	m.setf32(176, 1)
	target.NewPos = target.Pos()
	s.Map.AddObjectToIndex(target)
	for _, tc := range []struct {
		name  string
		force float64
	}{{"pull", -30}, {"push", 20}} {
		clear(m[88:96])
		require.Equal(t, 1, cast367(tc.name, p.addr(0), nil, 2))
		require.InDelta(t, tc.force*3/5.1, ldF32(m.ptr(0), 88), 0.001)
		require.InDelta(t, tc.force*4/5.1, ldF32(m.ptr(0), 92), 0.001)
	}
	args, out := newCmem(t, 28), newCmem(t, 8)
	args.setPtr(0, p[56:])
	args.setf32(4, 10)
	args.setf32(8, 1)
	args.setf32(12, 100)
	args.set32(20, pushAddr367())
	args.setPtr(24, out)
	clear(m[88:96])
	push367(m.addr(0), (*radialPush)(args.ptr(0)))
	require.Equal(t, uint32(m.addr(0)), out.u32(0))
	require.InDelta(t, 5.1, ldF32(out.ptr(0), 4), 0.001)
	require.InDelta(t, 50*(1-4.1/9)*3/5.1, ldF32(m.ptr(0), 88), 0.001)
	for _, tc := range []struct {
		flags     uint32
		radius, x float32
	}{
		{0x20, 10, 500},  // destroyed
		{0, 4, 500},      // out of range
		{0, 10000, -500}, // ray starts outside the map
	} {
		m.set32(16, tc.flags)
		args.setf32(4, tc.radius)
		p.setf32(56, tc.x)
		clear(m[88:96])
		clear(out)
		push367(m.addr(0), (*radialPush)(args.ptr(0)))
		require.Zero(t, m.u32(88))
		require.Zero(t, out.u32(0))
	}
}
