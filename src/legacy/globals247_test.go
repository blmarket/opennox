package legacy

import (
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
)

// Unit tests of C functions of the loads of the types of the sparks (of the particles), of the
// loads of the drawables of the reflective shields, of the images of the shopkeepers, and of the
// draws of the blue rain (of the sprites of its sparks). The expected values are those of the
// original C code.

// testClient247 is a test client (of a client of the server and the GUI of the test, of the types
// of things of the test) of its new drawables of the types of things and its loads of the
// sprites.
type testClient247 struct {
	Client
	c     *client.Client
	newDr func(i int) *client.Drawable
	load  func(thingInd int, pos image.Point) *client.Drawable
}

func (c *testClient247) Cli() *client.Client { return c.c }

func (c *testClient247) Nox_new_drawable_for_thing(i int) *client.Drawable { return c.newDr(i) }

func (c *testClient247) Nox_xxx_spriteLoadAdd_45A360_drawable(thingInd int, pos image.Point) *client.Drawable {
	return c.load(thingInd, pos)
}

// setThingTypes247 makes the types of things of the names of the client cl (of the indexes from
// 1), as testThingTypesNamed does, but of no cleanup (of the one of the test).
func setThingTypes247(t testing.TB, cl *client.Client, names []string) {
	cl.Things.Nox_things_free_44C580_B()
	for _, name := range names {
		p, _ := alloc.Malloc(uintptr(1 + len(name)))
		data := cmemAt(p, 1+len(name))
		data[0] = uint8(len(name))
		copy(data[1:], name)
		f := binfile.NewMemFile(data.ptr(0), len(data))
		require.NoError(t, cl.Things.ReadType(f, nil))
		f.Free()
	}
}

func TestSparksShieldsShopPicsBlueRain(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	cl := &client.Client{GUI: tg.g, Server: s}
	// (Of the free of the types of things at the end of the test.)
	testThingTypesNamed(t, cl)
	setGameFlags(t, 0)
	// The heads of the lists 3 and 4 of the drawables of the client (of the sprites added).
	objs := reflect.ValueOf(&cl.Objs).Elem()
	head := func(name string) **client.Drawable {
		return (**client.Drawable)(unsafe.Pointer(objs.FieldByName(name).UnsafeAddr()))
	}
	heads := []**client.Drawable{head("list3"), head("List4")}
	t.Cleanup(func() {
		for _, h := range heads {
			*h = nil
		}
	})
	// The names of the types: of the sparks, of the table of the sparks (at 161216 of 0x587000, of
	// 5 names: of the ones of the game, and others; and of the word past it, of a name too), of
	// the reflective shields, of the shopkeepers, of the blue rain, and others.
	table := cmemmap(0x587000, 161216, 24).restored(t)
	tableNames := []string{"PitifulFireball", "WeakFireball", "Fireball", "StrongFireball", "TitanFireball",
		"TableSparkA", "TableSparkB", "TableSparkC"}
	var tableStrs testMems
	for _, name := range tableNames {
		tableStrs = append(tableStrs, newCstr(t, name))
	}
	sparks := []string{"Spark", "BlueSpark", "YellowSpark", "CyanSpark", "GreenSpark", "Puff", "VioletSpark"}
	var shields []string
	for _, dir := range []string{"NW", "N", "NE", "W", "E", "SW", "S", "SE"} {
		shields = append(shields, "ReflectiveShield"+dir)
	}
	shops := []string{"Shopkeeper", "ShopkeeperWarriorsRealm", "ShopkeeperConjurerRealm", "ShopkeeperWizardRealm",
		"ShopkeeperLandOfTheDead", "ShopkeeperMagicShop", "ShopkeeperPurple", "ShopkeeperYellow"}
	others := []string{"BlueRainSpark", "OtherA", "OtherB"}

	// The globals: the types of the sparks (at 1200772 to 1200832 of 0x5D4594, and the word past
	// them, of the blue and the violet ones in their own globals), the drawables of the reflective
	// shields (at 1217468 to 1217508), the window of the shop, the types of the shopkeepers (of 8,
	// from 1097292 to 1098572, of the flag of their load at 1107040), and the type of the sparks of
	// the blue rain (at 1313716).
	sparkTypes := cmemmap(0x5D4594, 1200772, 64).restored(t)
	blueSpark := cvar(ctestvar_dword_5d4594_1200776()).restored(t)
	violetSpark := cvar(ctestvar_dword_5d4594_1200796()).restored(t)
	shieldDrs := cmemmap(0x5D4594, 1217468, 40).restored(t)
	shopWin := cvar(ctestvar_dword_5d4594_1098576()).restored(t)
	shopTypes := cmemmap(0x5D4594, 1097292, 1098576-1097292).restored(t)
	shopOffs := []int{1098396, 1098560, 1098556, 1098564, 1098572, 1098568, 1098484, 1097292}
	shopLoaded := cmemmap(0x5D4594, 1107040, 4).restored(t)
	rainType := cmemmap(0x5D4594, 1313716, 4).restored(t)

	var (
		rnd   = newTestRand(0)
		calls []any
		mems  testMems
	)
	// The blocks of the tests: the drawables (new ones and sprites loaded), the drawable and the
	// viewport of the draws.
	var blocks []cmem
	for i := 0; i < 10; i++ {
		b := newCmem(t, ctestDrawableSize)
		blocks = append(blocks, b)
		mems = append(mems, b)
	}
	dr := newCmem(t, ctestDrawableSize)
	vp := newCmem(t, 40)
	mems = append(mems, dr, vp)
	// The images (of 4 handles of C memory, or none) of the shopkeepers.
	var (
		imgs []*noxrender.Image
		hnds []uint32
	)
	for i := 0; i < 4; i++ {
		h := newCmem(t, 4)
		img := &noxrender.Image{}
		f := reflect.ValueOf(img).Elem().FieldByName("h")
		*(*noxrender.ImageHandle)(unsafe.Pointer(f.UnsafeAddr())) = noxrender.ImageHandle(h.ptr(0))
		imgs = append(imgs, img)
		hnds = append(hnds, uint32(h.addr(0)))
	}
	imgs = append(imgs, nil)
	oldImg := Nox_xxx_gLoadImg
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "image", name)
		return imgs[rnd.IntN(len(imgs))]
	}
	t.Cleanup(func() { Nox_xxx_gLoadImg = oldImg })
	// img is the index of the image of the word v, or v.
	img := func(v uint32) any {
		for i, h := range hnds {
			if v == h {
				return []int{i}
			}
		}
		return v
	}
	// words are the words of the block b, of the links of the lists 3 and 4 (at 388 and 392, of
	// the drawables) as refs.
	words := func(b cmem) []uint32 {
		var res []uint32
		for off := 0; off+4 <= len(b); off += 4 {
			v := b.u32(off)
			if off == 388 || off == 392 {
				v = mems.ref(v)
			}
			res = append(res, v)
		}
		return res
	}
	// The new drawables (of a random block of the first 9, or none) and the loads of the sprites
	// (of a random block, of the drawable of the draws, or none).
	tc := &testClient247{c: cl}
	tc.newDr = func(i int) *client.Drawable {
		calls = append(calls, "new", i)
		if rnd.IntN(10) == 0 {
			calls = append(calls, -1)
			return nil
		}
		k := rnd.IntN(9)
		calls = append(calls, k)
		return (*client.Drawable)(blocks[k].ptr(0))
	}
	tc.load = func(thingInd int, pos image.Point) *client.Drawable {
		calls = append(calls, "load", thingInd, pos.X, pos.Y)
		switch rnd.IntN(8) {
		case 0:
			calls = append(calls, -1)
			return nil
		case 1:
			calls = append(calls, -2)
			return (*client.Drawable)(dr.ptr(0))
		}
		k := rnd.IntN(len(blocks))
		calls = append(calls, k)
		return (*client.Drawable)(blocks[k].ptr(0))
	}
	oldClient := GetClient
	GetClient = func() Client { return tc }
	t.Cleanup(func() { GetClient = oldClient })

	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd = newTestRand(seed)
		tg.reset()
		resetTestServer(s)
		s.Rand.Other.Reset(int(seed))
		s.SetFrame([]uint32{0, 1, 0xFFFFFFFF, 0xFFFFFF80, 0x7FFFFFFF, uint32(rnd.IntN(10000)), rnd.Uint32()}[rnd.IntN(7)])
		calls = calls[:0]
		for _, h := range heads {
			*h = nil
		}
		k := rnd.IntN(4)
		// The types of things (of all the names, of all but one, or of a random part of them, in
		// a random order).
		var names []string
		for _, l := range [][]string{sparks, tableNames, shields, shops, others} {
			names = append(names, l...)
		}
		switch rnd.IntN(4) {
		case 0:
			i := rnd.IntN(len(names))
			names = append(names[:i:i], names[i+1:]...)
		case 1:
			var part []string
			for _, name := range names {
				if rnd.IntN(4) != 0 {
					part = append(part, name)
				}
			}
			names = part
		}
		rnd.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
		setThingTypes247(t, cl, names)
		// The blocks (of random words, of no links of the lists 3 and 4).
		for _, b := range mems {
			for off := 0; off+4 <= len(b); off += 4 {
				b.set32(off, rnd.Uint32())
			}
			if len(b) > 392 {
				b.set32(388, 0)
				b.set32(392, 0)
			}
		}
		var ret any
		switch k {
		case 0:
			// The names of the table: of the game (in their order), or random ones (and a random one
			// past it).
			for i := 0; i < 5; i++ {
				j := i
				if rnd.IntN(2) == 0 {
					j = rnd.IntN(len(tableStrs))
				}
				table.setPtr(4*i, tableStrs[j])
			}
			table.setPtr(20, tableStrs[rnd.IntN(len(tableStrs))])
			for off := 0; off < len(sparkTypes); off += 4 {
				sparkTypes.set32(off, rnd.Uint32())
			}
			blueSpark.set32(0, rnd.Uint32())
			violetSpark.set32(0, rnd.Uint32())
			ret = []any{ctest_sub_494F00(), sparkTypes.clone(), blueSpark.u32(0), violetSpark.u32(0)}
		case 1:
			for off := 0; off < len(shieldDrs); off += 4 {
				shieldDrs.set32(off, rnd.Uint32())
			}
			v := ctest_nox_xxx_loadReflSheild_499360()
			// (Of the drawables as refs, but the word past them, of a random one or of 0.)
			var drs []uint32
			for off := 0; off < 36; off += 4 {
				drs = append(drs, mems.ref(shieldDrs.u32(off)))
			}
			ret = []any{v, drs, shieldDrs.u32(36)}
		case 2:
			// The window of the shop: a root (of the id of the picture or not) of 0 to 3 children
			// (of the id or not), of one of the id at least.
			ids := []uint{3805, 3805, 3804, 1, 0}
			root := tg.add(nil, ids[rnd.IntN(len(ids))], 0)
			win := tg.wins[0]
			for i, n := 0, rnd.IntN(4); i < n; i++ {
				tg.add(win, ids[rnd.IntN(len(ids))], 0)
			}
			found := false
			for _, w := range tg.wins {
				found = found || w.ID() == 3805
			}
			if !found {
				tg.wins[rnd.IntN(len(tg.wins))].SetID(3805)
			}
			for _, w := range tg.wins {
				cmemAt(w.C(), 404).set32(60, rnd.Uint32())
			}
			shopWin.set32(0, root)
			// The types of the shopkeepers (to load, or loaded: of random or small values).
			loaded := []uint32{0, 0, 1, rnd.Uint32()}[rnd.IntN(4)]
			shopLoaded.set32(0, loaded)
			for _, off := range shopOffs {
				shopTypes.set32(off-1097292, rnd.Uint32())
				if loaded != 0 {
					shopTypes.set32(off-1097292, []uint32{0, uint32(rnd.IntN(40)), rnd.Uint32()}[rnd.IntN(3)])
				}
			}
			// The type of the shopkeeper: of one of the names (or of a type of the cache), or of
			// another one.
			var a1 int32
			switch rnd.IntN(4) {
			case 0:
				a1 = int32(cl.Things.IndByID(shops[rnd.IntN(len(shops))]))
			case 1:
				a1 = int32(shopTypes.u32(shopOffs[rnd.IntN(len(shopOffs))] - 1097292))
			case 2:
				a1 = int32(rnd.IntN(45))
			default:
				a1 = []int32{-1, 0, int32(rnd.Uint32())}[rnd.IntN(3)]
			}
			v := uint32(uintptr(ctest_nox_xxx_getShopPic_4790F0(a1)))
			var pics []any
			for _, w := range tg.wins {
				pics = append(pics, img(cmemAt(w.C(), 404).u32(60)))
			}
			var types []uint32
			for _, off := range shopOffs {
				types = append(types, shopTypes.u32(off-1097292))
			}
			ret = []any{a1, img(v), pics, types, shopLoaded.u32(0)}
		default:
			setFlags := []uint32{0, 0, 0x200000, 0x200000 | rnd.Uint32(), rnd.Uint32() &^ 0x200000, 0x1FFFFF}[rnd.IntN(6)]
			noxflags.UnsetGame(noxflags.GetGame())
			noxflags.SetGame(noxflags.GameFlag(setFlags))
			rainType.set32(0, []uint32{0, 0, uint32(rnd.IntN(40)), rnd.Uint32()}[rnd.IntN(4)])
			coord := func() uint32 {
				return []uint32{0, 1, 10, 0xFFFFFFFF, 0xFFFFFFF6, 0x7FFFFFFF, 0x80000000, 0x7FFFF, 0xFFF80000, uint32(rnd.IntN(6000)), rnd.Uint32()}[rnd.IntN(11)]
			}
			dr.set32(12, coord())
			dr.set32(16, coord())
			vp.set16(20, []uint16{0, 1, 0xFFFF, 0x8000, uint16(rnd.IntN(6000)), uint16(rnd.Uint32())}[rnd.IntN(6)])
			a1 := vp.addr(0)
			ret = []any{ctest_nox_thing_blue_rain_draw((*noxrender.Viewport)(intPtr(a1)), (*nox_drawable)(dr.ptr(0))), rainType.u32(0)}
		}
		res = append(res, k, ret, append([]any(nil), calls...))
		for _, b := range mems {
			res = append(res, words(b))
		}
		for _, h := range heads {
			res = append(res, mems.ref(uint32(uintptr(unsafe.Pointer(*h)))))
		}
		res = append(res, s.Rand.Other.Int(0, 1<<30))
	}
	require.Equal(t, "0614c09f40723a17a12c9916811475ef989e54db", hashResults(res...))
}
