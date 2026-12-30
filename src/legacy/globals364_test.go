package legacy

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

type vision364 struct {
	s          *server.Server
	vm         *testScript
	unit, data cmem
}

func target364(t *testing.T, dx float32) cmem {
	p := newObject(t)
	p.set16(4, uint16(GetServer().S().Types.IndByID("Target")))
	p.set32(8, 2)
	p.set32(16, uint32(object.FlagActive))
	p.set32(36, uint32(dx+500))
	p.setf32(56, 500+dx)
	p.setf32(60, 500)
	p.setf32(72, 500+dx)
	p.setf32(76, 500)
	p.setPtr(748, newCmem(t, 2400))
	p.setPtr(556, newCmem(t, 16))
	o := (*server.Object)(p.ptr(0))
	o.NewPos = o.Pos()
	p.set32(172, 2)
	p.setf32(176, 5)
	return p
}

func setup364(t *testing.T) vision364 {
	setGameFlags(t, 0)
	s := newTestServer(t)
	s.Map.Init()
	require.NotZero(t, s.Walls.Init())
	s.SetTickRate(30)
	s.SetFrame(100)
	vm := &testScript{}
	GetServer = func() Server {
		return &testScriptServer270{testServer: &testServer{s: s}, vm: &testScript270{testScript: vm}}
	}
	s.Types.Free()
	t.Cleanup(s.Types.Free)
	for _, name := range []string{"FishSmall", "Target"} {
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: name}))
	}
	cmemmap(0x5D4594, 2488532, 8).restored(t).set32(0, 999)
	cmemmap(0x5D4594, 2487684, 4).restored(t).set32(0, 0)
	p := target364(t, 0)
	p.set16(4, uint16(s.Types.FishSmallID()))
	return vision364{s, vm, p, cmemAt(ldPtr(p.ptr(0), 748), 2400)}
}

func TestMonster364Sight(t *testing.T) {
	v := setup364(t)
	d, a := v.data, v.unit.addr(0)
	d.setPtr(488, newCmem(t, 80))
	far, near := target364(t, 40), target364(t, 10)
	g364See(a, far.addr(0))
	require.Equal(t, testScriptCall{uintptr(d.ptr(1232)), uintptr(far.ptr(0)), uintptr(v.unit.ptr(0)), 14}, v.vm.calls[0])
	require.GreaterOrEqual(t, d.u32(536), uint32(160))
	require.LessOrEqual(t, d.u32(536), uint32(220))
	g364See(a, near.addr(0))
	g364Select(a)
	require.Equal(t, uint32(near.addr(0)), d.u32(1196))
	d.setPtr(1216, far)
	g364Select(a)
	require.Equal(t, uint32(far.addr(0)), d.u32(1196))
	require.Equal(t, uint32(2), g364Remove(a, a))
	require.Equal(t, uint32(d.addr(1136)), g364Remove(a, far.addr(0)))
	require.Zero(t, d.u32(1196))
	require.Equal(t, far.u32(36), d.u32(1200))
	require.Equal(t, uint32(near.addr(0)), d.u32(1132))
	require.Equal(t, testScriptCall{uintptr(d.ptr(1296)), uintptr(far.ptr(0)), uintptr(v.unit.ptr(0)), 15}, v.vm.calls[2])
	v.s.Objs.UpdatableList = (*server.Object)(v.unit.ptr(0))
	require.Zero(t, g364Forget((*nox_object_t)(near.ptr(0))))
	require.Zero(t, d[1129])
}

func TestMonster364FullList(t *testing.T) {
	v := setup364(t)
	a := v.unit.addr(0)
	for i := 16; i > 0; i-- {
		g364See(a, target364(t, float32(i)).addr(0))
	}
	g364See(a, target364(t, 16).addr(0))
	require.Len(t, v.vm.calls, 16)
	p := target364(t, 0)
	g364See(a, p.addr(0))
	require.Equal(t, byte(16), v.data[1129])
	require.Equal(t, uint32(p.addr(0)), v.data.u32(1192))
	require.Len(t, v.vm.calls, 18)
	require.Equal(t, server.ScriptEventType(15), v.vm.calls[16].event)
	require.Equal(t, server.ScriptEventType(14), v.vm.calls[17].event)
}

func TestMonster364Scan(t *testing.T) {
	v := setup364(t)
	a := v.unit.addr(0)
	dir := cmemmap(0x587000, 194136, 8).restored(t)
	dir.setf32(0, 1)
	dir.setf32(4, 0)
	back, front := target364(t, -20), target364(t, 20)
	g364Scan(a, a)
	g364Scan(a, back.addr(0))
	require.Zero(t, v.data[1129])
	g364Scan(a, front.addr(0))
	g364Scan(a, front.addr(0))
	require.Equal(t, byte(1), v.data[1129])
	v.data.set32(1440, 0x500)
	g364Scan(a, back.addr(0))
	require.Equal(t, byte(2), v.data[1129])
}

func TestMonster364Update(t *testing.T) {
	v := setup364(t)
	p, d := v.unit, v.data
	p.set32(16, 0x8000)
	g364Update((*nox_object_t)(p.ptr(0)))
	require.Zero(t, d.u32(1204))
	p.set32(16, 0)
	g364Update((*nox_object_t)(p.ptr(0)))
	require.Equal(t, uint32(100), d.u32(1212))
	require.Equal(t, uint32(250), d.u32(1208))
	far := target364(t, 625)
	v.s.Map.AddObjectToIndex((*server.Object)(far.ptr(0)))
	v.s.SetFrame(250)
	g364Update((*nox_object_t)(p.ptr(0)))
	require.Equal(t, uint32(335), d.u32(1208))
	near := target364(t, 30)
	v.s.Map.AddObjectToIndex((*server.Object)(near.ptr(0)))
	v.s.SetFrame(335)
	d.set32(1440, 0x100)
	near.set32(556, 0)
	g364Update((*nox_object_t)(p.ptr(0)))
	require.Equal(t, byte(1), d[1129])
	require.Zero(t, d.u32(1196))
	require.GreaterOrEqual(t, d.u32(1208), uint32(340))
	require.LessOrEqual(t, d.u32(1208), uint32(345))
	near.setPtr(556, newCmem(t, 16))
	d.setPtr(1196, far)
	v.s.SetFrame(400)
	g364Update((*nox_object_t)(p.ptr(0)))
	require.Equal(t, uint32(near.addr(0)), d.u32(1196))
	require.Equal(t, far.u32(36), d.u32(1200))
	near.set32(16, 0x20)
	v.s.SetFrame(401)
	g364Update((*nox_object_t)(p.ptr(0)))
	require.Zero(t, d[1129])
	require.Zero(t, d.u32(1196))
}

func TestMonster364Reevaluate(t *testing.T) {
	v := setup364(t)
	setGameFlags(t, 4096)
	p, d := v.unit, v.data
	target := target364(t, 500)
	d.set32(1208, 200)
	d.set32(1204, 99)
	g364See(p.addr(0), target.addr(0))
	d.setPtr(1196, target)
	target.set32(340, 1<<28)
	target.set32(556, 0)
	g364Update((*nox_object_t)(p.ptr(0)))
	require.Equal(t, byte(1), d[1129])
	require.Zero(t, d.u32(1196))
	require.Equal(t, uint32(99), d.u32(1204))
	p.setf32(72, 400)
	g364Update((*nox_object_t)(p.ptr(0)))
	require.Zero(t, d[1129])
}

func TestMonster364Command(t *testing.T) {
	nl, add := net360Setup(t)
	unit := newObject(t)
	unit.set32(36, 0x1234)
	unit.setf32(56, -3.75)
	unit.setf32(60, 513.75)
	a := unit.addr(0)
	add(0, 0)
	player, _ := add(0, 0)
	packet := []byte{0xa8, 0x34, 0x12, 8, 0xfd, 0xff, 1, 2, 5, 0xfe, 0xff, 's', 't', 'a', 'y', 0}
	require.Equal(t, a, g364Command(a, a, "stay"))
	require.Empty(t, nl.take())
	require.Equal(t, int32(1), g364Command(a, player.addr(0), "stay"))
	require.Equal(t, []any{1, 1, packet}, nl.take())
	require.Zero(t, g364Command(a, 0, "stay"))
	require.Equal(t, []any{0, 1, packet, 1, 1, packet}, nl.take())
}
