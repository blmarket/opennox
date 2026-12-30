package legacy

import (
	"runtime"
	"testing"

	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/ccall"
	"github.com/opennox/opennox/v1/server"
)

func TestObjectCreateAndInitBehavior(t *testing.T) {
	t.Run("no_init", func(t *testing.T) {
		var obj server.Object
		obj.Init = nil
		obj.CallInit()
		if obj.Field34 != 0 || obj.Field38 != 0 {
			t.Fatalf("unexpected side effect: Field34=%d Field38=%d", obj.Field34, obj.Field38)
		}
	})

	t.Run("monster_create_late_bound_hook", func(t *testing.T) {
		old := Nox_xxx_monsterCreateFn_54C480
		defer func() { Nox_xxx_monsterCreateFn_54C480 = old }()

		var obj server.Object
		var calls int
		var gotObj *server.Object
		Nox_xxx_monsterCreateFn_54C480 = func(u *server.Object) {
			calls++
			gotObj = u
			u.Field34 = 123
		}
		createFuncMonster.Func()(&obj)
		if calls != 1 || gotObj != &obj || obj.Field34 != 123 {
			t.Fatalf("first monster create: calls=%d gotObj=%p want=%p field34=%d", calls, gotObj, &obj, obj.Field34)
		}

		var calls2 int
		Nox_xxx_monsterCreateFn_54C480 = func(u *server.Object) {
			calls2++
			u.Field34 = 456
		}
		createFuncMonster.Func()(&obj)
		if calls != 1 || calls2 != 1 || obj.Field34 != 456 {
			t.Fatalf("second monster create: calls=%d calls2=%d field34=%d", calls, calls2, obj.Field34)
		}
	})

	t.Run("obelisk_create_int32_adapter", func(t *testing.T) {
		obj, freeObj := alloc.New(server.Object{})
		defer freeObj()
		ud, freeUD := alloc.Malloc(4)
		defer freeUD()
		obj.UpdateData = ud
		obj.Field38 = 0

		createFuncObelisk.Func()(obj)
		if got := *(*uint32)(ud); got != 50 {
			t.Fatalf("obelisk UpdateData[0] = %d, want 50", got)
		}
		if obj.Field38 != 0xFFFFFFFF {
			t.Fatalf("obelisk Field38 = %#x, want 0xffffffff", obj.Field38)
		}
	})

	t.Run("chest_and_break_init_distinct_identity", func(t *testing.T) {
		if initFuncChest == initFuncBreak {
			t.Fatalf("ChestInit and BreakInit must keep distinct descriptor identities")
		}
		o1, free1 := alloc.New(server.Object{})
		defer free1()
		o1.Field5 = 0x2 // skips unitSetXStatus side effect
		o1.Init = initFuncChest
		o1.CallInit()

		o2, free2 := alloc.New(server.Object{})
		defer free2()
		o2.Field5 = 0x2
		o2.Init = initFuncBreak
		o2.CallInit()
		if o1.Field5 != o2.Field5 {
			t.Fatalf("Field5 mismatch: chest=%#x break=%#x", o1.Field5, o2.Field5)
		}
	})

	t.Run("gold_init_getter_identity", func(t *testing.T) {
		if Get_nox_xxx_unitInitGold_4F04B0() != initFuncGold {
			t.Fatalf("Get_nox_xxx_unitInitGold_4F04B0 identity mismatch")
		}
	})
}

func TestCreateAndInitDescriptorsUnique(t *testing.T) {
	creates := []*server.CreateFunc{
		createFuncMonster,
		createFuncArmor,
		createFuncWeapon,
		createFuncObelisk,
		createFuncAnim,
		createFuncTrigger,
		createFuncMonsterGen,
		createFuncRewardMarker,
	}
	if len(creates) != 8 {
		t.Fatalf("expected 8 create descriptors, got %d", len(creates))
	}
	seenCreatePtr := make(map[*server.CreateFunc]string, len(creates))
	seenCreateName := make(map[string]*server.CreateFunc, len(creates))
	for _, d := range creates {
		if d == nil || d.Name() == "" {
			t.Fatalf("invalid create descriptor: %v", d)
		}
		if prev, ok := seenCreatePtr[d]; ok {
			t.Fatalf("duplicate create descriptor pointer %p for %q and %q", d, prev, d.Name())
		}
		if prev, ok := seenCreateName[d.Name()]; ok {
			t.Fatalf("duplicate create descriptor name %q for %p and %p", d.Name(), prev, d)
		}
		seenCreatePtr[d] = d.Name()
		seenCreateName[d.Name()] = d
	}

	inits := []*server.InitFunc{
		initFuncMonster,
		initFuncPlayer,
		initFuncSpark,
		initFuncFrog,
		initFuncChest,
		initFuncBoulder,
		initFuncBreak,
		initFuncMonsterGen,
		initFuncSkull,
		initFuncDirection,
		initFuncGold,
	}
	if len(inits) != 11 {
		t.Fatalf("expected 11 init descriptors, got %d", len(inits))
	}
	seenInitPtr := make(map[*server.InitFunc]string, len(inits))
	seenInitName := make(map[string]*server.InitFunc, len(inits))
	for _, d := range inits {
		if d == nil || d.Name() == "" {
			t.Fatalf("invalid init descriptor: %v", d)
		}
		if prev, ok := seenInitPtr[d]; ok {
			t.Fatalf("duplicate init descriptor pointer %p for %q and %q", d, prev, d.Name())
		}
		if prev, ok := seenInitName[d.Name()]; ok {
			t.Fatalf("duplicate init descriptor name %q for %p and %p", d.Name(), prev, d)
		}
		seenInitPtr[d] = d.Name()
		seenInitName[d.Name()] = d
	}
}

func TestInitFuncGCSafety(t *testing.T) {
	old := Nox_xxx_monsterCreateFn_54C480
	defer func() { Nox_xxx_monsterCreateFn_54C480 = old }()

	var calls int
	Nox_xxx_monsterCreateFn_54C480 = func(u *server.Object) {
		calls++
		u.Field34 = 888
	}

	cls := alloc.NewClassT("test_gc_init_obj", server.Object{}, 4)
	defer cls.Free()
	obj := cls.NewObject()
	obj.Init = initFuncGold
	runtime.GC()
	runtime.GC()

	if obj.Init != initFuncGold {
		t.Fatalf("Init descriptor changed after GC: %p != %p", obj.Init, initFuncGold)
	}

	// Verify createFuncMonster remains live and callable after GC too.
	createFuncMonster.Func()(obj)
	if calls != 1 || obj.Field34 != 888 {
		t.Fatalf("unexpected create result after GC: calls=%d field34=%d", calls, obj.Field34)
	}
}

func benchInitCallback(obj *server.Object) {
	obj.Field34++
}

var (
	benchOldInitToken = ccall.Register("bench_init_callback", func(a *ccall.Args) ccall.Ret {
		benchInitCallback((*server.Object)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	benchNewInitDesc = server.NewInit("bench_init_callback", benchInitCallback)
)

func BenchmarkObjectInitDispatch(b *testing.B) {
	b.Run("ccall_token", func(b *testing.B) {
		var obj server.Object
		tok := benchOldInitToken
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			ccall.CallVoidPtr(tok, obj.CObj())
		}
	})

	b.Run("typed_descriptor", func(b *testing.B) {
		var obj server.Object
		obj.Init = benchNewInitDesc
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			obj.CallInit()
		}
	})
}
