package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

type testScript270 struct {
	*testScript
	ret unsafe.Pointer
}

func (s *testScript270) ScriptCallback(b *server.ScriptCallback, caller, trigger *server.Object, ev server.ScriptEventType) unsafe.Pointer {
	s.testScript.ScriptCallback(b, caller, trigger, ev)
	return s.ret
}

type testScriptServer270 struct {
	*testServer
	vm *testScript270
}

func (s *testScriptServer270) NoxScriptC() NoxScript { return s.vm }
