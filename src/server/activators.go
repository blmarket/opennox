package server

import (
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
	records := make([]timers.Record, 0, s.q.Len())
	s.q.Each(func(_ uint32, frame uint32, args *ActivatorArgs) {
		var triggerID, callerID uint32
		if args.Trigger != nil {
			triggerID = uint32(args.Trigger.ScriptIDVal)
		}
		if args.Caller != nil {
			callerID = uint32(args.Caller.ScriptIDVal)
		}
		records = append(records, timers.Record{
			Frame:     frame,
			Callback:  uint32(args.Callback),
			Arg:       args.Arg,
			TriggerID: triggerID,
			CallerID:  callerID,
		})
	})
	return timers.Encode(cf, curFrame, records)
}

func (s *serverActivators) load(curFrame uint32, cf *cryptfile.CryptFile) error {
	saveFrame, records, err := timers.Decode(cf)
	if err != nil {
		return err
	}
	for _, r := range records {
		id := s.q.Schedule(r.RebaseFrame(saveFrame, curFrame), ActivatorArgs{
			Callback: int(r.Callback),
			Arg:      r.Arg,
		})
		if r.TriggerID != 0 || r.CallerID != 0 {
			if s.pending == nil {
				s.pending = make(map[uint32]pendingActivatorObjs)
			}
			s.pending[id] = pendingActivatorObjs{
				triggerID: r.TriggerID,
				callerID:  r.CallerID,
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
