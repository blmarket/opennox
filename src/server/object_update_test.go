package server

import (
	"errors"
	"testing"

	"github.com/opennox/libs/things"
)

func TestParseUpdateBaseline(t *testing.T) {
	// Duplicate-name registration must panic.
	dupName := "__test_dup_update__"
	t.Cleanup(func() {
		delete(updateFuncs, dupName)
		delete(updateParseFuncs, dupName)
	})
	RegisterObjectUpdate(dupName, nil, 0)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected duplicate RegisterObjectUpdate to panic")
			}
		}()
		RegisterObjectUpdate(dupName, nil, 0)
	}()

	// Nil ProcFunc is a no-op.
	var typ ObjectType
	if err := typ.parseUpdate(nil); err != nil {
		t.Fatalf("parseUpdate(nil): %v", err)
	}
	if typ.Update != nil || typ.UpdateData != nil || typ.UpdateDataSize != 0 {
		t.Fatalf("parseUpdate(nil) mutated type: Update=%v UpdateData=%v Size=%d", typ.Update, typ.UpdateData, typ.UpdateDataSize)
	}

	// Unknown update name logs and returns nil without allocating.
	typ = ObjectType{}
	if err := typ.parseUpdate(&things.ProcFunc{Name: "__definitely_unknown_update__"}); err != nil {
		t.Fatalf("parseUpdate(unknown): %v", err)
	}
	if typ.Update != nil || typ.UpdateData != nil || typ.UpdateDataSize != 0 {
		t.Fatalf("parseUpdate(unknown) mutated type: Update=%v UpdateData=%v Size=%d", typ.Update, typ.UpdateData, typ.UpdateDataSize)
	}

	// SpikeBlockUpdate has a nil callback and still allocates 2200 bytes.
	typ = ObjectType{}
	if err := typ.parseUpdate(&things.ProcFunc{Name: "SpikeBlockUpdate"}); err != nil {
		t.Fatalf("parseUpdate(SpikeBlockUpdate): %v", err)
	}
	if typ.Update != nil {
		t.Fatalf("SpikeBlockUpdate Update = %v, want nil", typ.Update)
	}
	if typ.UpdateDataSize != 2200 || typ.UpdateData == nil {
		t.Fatalf("SpikeBlockUpdate data = (%v, %d), want non-nil and 2200", typ.UpdateData, typ.UpdateDataSize)
	}

	// Parser errors propagate.
	wantErr := errors.New("boom parse error")
	parseName := "__test_parse_err_update__"
	t.Cleanup(func() {
		delete(updateFuncs, parseName)
		delete(updateParseFuncs, parseName)
	})
	RegisterObjectUpdate(parseName, nil, 16)
	RegisterObjectUpdateParse(parseName, func(_ *ObjectType, _ []string) error {
		return wantErr
	})
	typ = ObjectType{}
	if err := typ.parseUpdate(&things.ProcFunc{Name: parseName, Args: []string{"bad"}}); !errors.Is(err, wantErr) {
		t.Fatalf("parseUpdate(err) = %v, want %v", err, wantErr)
	}
	if typ.UpdateDataSize != 16 || typ.UpdateData == nil {
		t.Fatalf("parseUpdate(err) did not allocate update data: (%v, %d)", typ.UpdateData, typ.UpdateDataSize)
	}
}

func testSampleUpdate(obj *Object) {
	obj.Field34 = 77
}

func TestUpdateFuncDescriptor(t *testing.T) {
	a := NewUpdate("testSampleUpdate", testSampleUpdate)
	alias := a
	b := NewUpdate("testSampleUpdate", testSampleUpdate)
	if a != alias {
		t.Fatalf("expected alias equality: %p != %p", a, alias)
	}
	if a == b {
		t.Fatalf("expected distinct descriptors for separate NewUpdate calls")
	}
	if a.Name() != "testSampleUpdate" {
		t.Fatalf("Name() = %q, want %q", a.Name(), "testSampleUpdate")
	}

	var obj Object
	a.Func()(&obj)
	if obj.Field34 != 77 {
		t.Fatalf("Field34 = %d, want 77", obj.Field34)
	}

	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected NewUpdate with nil fn to panic")
			}
		}()
		NewUpdate("nilUpdate", nil)
	}()
}
