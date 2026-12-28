package server

import (
	"encoding/binary"
	"fmt"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/internal/timers"
)

type ActivatorArgs = timers.Args[*Object]

type pendingActivatorObjs struct {
	triggerID uint32
	callerID  uint32
}

type serverActivators struct {
	q       timers.Queue[*Object]
	pending map[uint32]pendingActivatorObjs
}

func (s *serverActivators) Cancel(id uint32) bool {
	delete(s.pending, id)
	return s.q.Cancel(id)
}

func (s *serverActivators) CancelAll() {
	s.pending = nil
	s.q.CancelAll()
}

func (s *serverActivators) ClearOnObject(obj *Object) {
	s.q.ClearObject(obj)
}

func (s *serverActivators) ResolveObjs(resolve func(id int) *Object) {
	if len(s.pending) == 0 {
		return
	}
	s.q.Each(func(id uint32, _ uint32, args *ActivatorArgs) {
		p, ok := s.pending[id]
		if !ok {
			return
		}
		if p.triggerID != 0 {
			args.Trigger = resolve(int(p.triggerID))
		}
		if p.callerID != 0 {
			args.Caller = resolve(int(p.callerID))
		}
	})
	s.pending = nil
}

func (s *serverActivators) newTimer(deadline uint32, callback int, arg uint32) uint32 {
	return s.q.Schedule(deadline, ActivatorArgs{Callback: callback, Arg: arg})
}

func (s *serverActivators) save(curFrame uint32, cf *cryptfile.CryptFile) error {
	var buf [4]byte
	binary.LittleEndian.PutUint16(buf[:], 1)
	cf.ReadWrite(buf[:2])
	binary.LittleEndian.PutUint32(buf[:], curFrame)
	cf.ReadWrite(buf[:4])

	binary.LittleEndian.PutUint32(buf[:], uint32(s.q.Len()))
	cf.ReadWrite(buf[:4])
	s.q.Each(func(_ uint32, frame uint32, args *ActivatorArgs) {
		binary.LittleEndian.PutUint32(buf[:], frame)
		cf.ReadWrite(buf[:4])
		binary.LittleEndian.PutUint32(buf[:], uint32(args.Callback))
		cf.ReadWrite(buf[:4])
		binary.LittleEndian.PutUint32(buf[:], args.Arg)
		cf.ReadWrite(buf[:4])
		oid := 0
		if args.Trigger != nil {
			oid = args.Trigger.ScriptIDVal
		}
		binary.LittleEndian.PutUint32(buf[:], uint32(oid))
		cf.ReadWrite(buf[:4])
		oid = 0
		if args.Caller != nil {
			oid = args.Caller.ScriptIDVal
		}
		binary.LittleEndian.PutUint32(buf[:], uint32(oid))
		cf.ReadWrite(buf[:4])
	})
	return nil
}

func (s *serverActivators) load(curFrame uint32, cf *cryptfile.CryptFile) error {
	var buf [4]byte
	cf.ReadWrite(buf[:2])
	vers := binary.LittleEndian.Uint16(buf[:])
	if vers > 1 || vers <= 0 {
		return fmt.Errorf("unsupported activators version: %v", vers)
	}
	cf.ReadWrite(buf[:4])
	saveFrame := binary.LittleEndian.Uint32(buf[:])
	cf.ReadWrite(buf[:4])
	cnt := int(binary.LittleEndian.Uint32(buf[:]))
	for i := 0; i < cnt; i++ {
		cf.ReadWrite(buf[:4])
		frame := binary.LittleEndian.Uint32(buf[:])
		cf.ReadWrite(buf[:4])
		callback := binary.LittleEndian.Uint32(buf[:])
		cf.ReadWrite(buf[:4])
		arg := binary.LittleEndian.Uint32(buf[:])
		cf.ReadWrite(buf[:4])
		trigger := binary.LittleEndian.Uint32(buf[:])
		cf.ReadWrite(buf[:4])
		caller := binary.LittleEndian.Uint32(buf[:])

		id := s.q.Schedule(curFrame+(frame-saveFrame), ActivatorArgs{
			Callback: int(callback),
			Arg:      arg,
		})
		if trigger != 0 || caller != 0 {
			if s.pending == nil {
				s.pending = make(map[uint32]pendingActivatorObjs)
			}
			s.pending[id] = pendingActivatorObjs{
				triggerID: trigger,
				callerID:  caller,
			}
		}
	}
	return nil
}

func (s *serverActivators) EachTriggered(curFrame uint32, fnc func(it ActivatorArgs)) {
	s.q.EachTriggered(curFrame, fnc)
}

func (s *Server) NewTimer(df int, callback int, arg uint32) uint32 {
	return s.Activators.newTimer(s.Frame()+uint32(df), callback, arg)
}

func (s *Server) SaveActivators(cf *cryptfile.CryptFile) error {
	return s.Activators.save(s.Frame(), cf)
}

func (s *Server) LoadActivators(cf *cryptfile.CryptFile) error {
	return s.Activators.load(s.Frame(), cf)
}
