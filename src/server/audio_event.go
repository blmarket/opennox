package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server/audiodef"
)

type audioEventObj struct {
	ID   sound.ID
	Obj  *Object
	Kind int
	Code uint32
}

type audioEventPos struct {
	ID   sound.ID
	Pos  types.Pointf
	Kind int
	Code uint32
}

type OnSoundFunc func(id sound.ID, kind int, obj *Object, pos types.Pointf)

type serverAudio struct {
	s          *Server
	alloc      alloc.ClassT[AudioEvent]
	inited     bool
	head       *AudioEvent
	defs       audiodef.Definitions
	lists      [audiodef.MaxSounds]*AudioEvent
	bitmap     [32]uint32
	onSound    []OnSoundFunc
	delayedObj []audioEventObj
	delayedPos []audioEventPos
	// inAudio indicates that the server is currently accepting audio events.
	//
	// If this flag is set, all audio events will be added directly to the list.
	// And if not, we will queue them for the next frame.
	inAudio bool

	// Trace, if set, sees every audio event (of an object, or a position) as it is made, before it
	// is queued or played; the tests use it to check the sounds.
	Trace func(id sound.ID, obj *Object, pos *types.Pointf, kind int, code uint32)
}

type AudioEvent struct {
	next0  *AudioEvent
	Sound  sound.ID
	Pos    types.Pointf
	Obj    *Object
	Kind   int
	Code   uint32
	list28 *AudioEvent
	Perc   int
}

func (s *serverAudio) Init(srv *Server) {
	if s.inited {
		return
	}
	s.s = srv
	s.alloc = alloc.NewClassT("AudEvent", AudioEvent{}, 128)
	s.defs.Reset()
	s.lists = [audiodef.MaxSounds]*AudioEvent{}
	s.inited = true
}

func (s *serverAudio) Free() {
	if s.inited {
		s.alloc.Free()
		s.head = nil
		s.onSound = nil
		s.inAudio = false
		s.delayedObj = nil
		s.delayedPos = nil
		s.inited = false
	}
}

func (s *serverAudio) Reset() {
	s.alloc.FreeAllObjects()
	s.head = nil
	s.inAudio = true
	// Replay events queued outside the audio loop.
	for _, a := range s.delayedObj {
		s.eventObj(a.ID, a.Obj, a.Kind, a.Code)
	}
	s.delayedObj = s.delayedObj[:0]
	for _, a := range s.delayedPos {
		s.eventPos(a.ID, a.Pos, a.Kind, a.Code)
	}
	s.delayedPos = s.delayedPos[:0]
}

func (s *serverAudio) OnSound(fnc OnSoundFunc) {
	s.onSound = append(s.onSound, fnc)
}

func (s *serverAudio) ResetBitmap() {
	s.bitmap = [32]uint32{}
	s.inAudio = false
}

func (s *serverAudio) Flags(id sound.ID) int {
	return int(s.defs.Lookup(id).Flags)
}

func (s *serverAudio) MaxDist(id sound.ID) int {
	return s.defs.Lookup(id).MaxDist
}

func (s *serverAudio) Field12(id sound.ID) int32 {
	return int32(s.defs.Lookup(id).Field12)
}

func (s *serverAudio) Field20(id sound.ID) int {
	return s.defs.Lookup(id).Field20
}

func (s *serverAudio) newAudioEventObj(id sound.ID, iobj Obj, kind int, code uint32) {
	obj := ToObject(iobj)
	if noxflags.HasGame(noxflags.GameFlag20) {
		return
	}
	if id == 0 || obj == nil || s.Field12(id) <= 0 {
		return
	}
	p := s.alloc.NewObject()
	if p == nil {
		return
	}
	p.Sound = id
	if obj.Flags().Has(object.FlagDestroyed) {
		p.Obj = nil
	} else {
		p.Obj = obj
	}
	p.Pos = obj.Pos()
	p.Kind = kind
	p.Code = code
	p.next0 = s.head
	s.head = p
}

func (s *serverAudio) newAudioEventPos(id sound.ID, pos types.Pointf, kind int, code uint32) {
	if noxflags.HasGame(noxflags.GameFlag20) {
		return
	}
	if id == 0 || s.Field12(id) <= 0 {
		return
	}
	p := s.alloc.NewObject()
	if p == nil {
		return
	}
	p.Sound = id
	p.Pos = pos
	p.Obj = nil
	p.Kind = kind
	p.Code = code
	p.next0 = s.head
	s.head = p
}

func (s *serverAudio) AddAudio(p *AudioEvent, perc int) {
	if !s.bitmapHas(p.Sound) {
		s.setBitmap(p.Sound)
		s.lists[p.Sound] = nil
	}
	p.Perc = perc
	s.addToList(p.Sound, p)
}

func (s *serverAudio) setBitmap(id sound.ID) {
	s.bitmap[id/32] |= 1 << (id % 32)
}

func (s *serverAudio) bitmapHas(id sound.ID) bool {
	return s.bitmap[id/32]&(1<<(id%32)) != 0
}

func (s *serverAudio) addToList(id sound.ID, a2 *AudioEvent) {
	head := &s.lists[id]
	if *head == nil {
		a2.list28 = *head
		*head = a2
		return
	}
	def := s.defs.Lookup(id)
	result := *head
	v3 := *head
	v8 := *head

	v5 := a2.Perc
	for v4 := 1; ; {
		v6 := result.Perc
		v7 := v5 - v6
		if v7 < 0 {
			v7 = -v7
		}
		if v7 >= 5 {
			if v5 > v6 {
				break
			}
		} else if def.Field16&0x10 != 0 {
			break
		}
		v4++
		if v4 > def.Field20 {
			return
		}
		v3 = result
		result = result.list28
		if result == nil {
			break
		}
	}
	a2.list28 = result
	if result == v8 {
		*head = a2
	} else {
		v3.list28 = a2
	}
}

func (s *serverAudio) EachEvent(fnc func(ev *AudioEvent)) {
	for it := s.head; it != nil; it = it.next0 {
		fnc(it)
	}
}

func (s *serverAudio) EachEventBitmap(fnc func(ev *AudioEvent)) {
	for i := 0; i < 32; i++ {
		mask := s.bitmap[i]
		if mask == 0 {
			continue
		}
		for j := 0; j < 32; j++ {
			if mask&(1<<j) == 0 {
				continue
			}
			id := sound.ID(32*i + j)
			cnt := s.defs.Lookup(id).Field20
			for it := s.lists[id]; it != nil; it = it.list28 {
				cnt--
				if cnt < 0 {
					break
				}
				fnc(it)
			}
		}
	}
}

func (s *serverAudio) ReadAUD(f File) bool {
	if !s.inited {
		var tmp audiodef.Definitions
		return tmp.ReadAUD(f) == nil
	}
	return s.defs.ReadAUD(f) == nil
}

func (s *serverAudio) ReadAVNT(f File) bool {
	if !s.inited {
		var tmp audiodef.Definitions
		return tmp.ReadAVNT(f) == nil
	}
	return s.defs.ReadAVNT(f) == nil
}

func (s *serverAudio) EventObj(id sound.ID, iobj Obj, kind int, code uint32) {
	obj := ToObject(iobj)
	if s.Trace != nil {
		s.Trace(id, obj, nil, kind, code)
	}
	s.eventObj(id, obj, kind, code)
}

func (s *serverAudio) eventObj(id sound.ID, obj *Object, kind int, code uint32) {
	if !s.inAudio {
		s.delayedObj = append(s.delayedObj, audioEventObj{
			ID: id, Obj: obj, Kind: kind, Code: code,
		})
		return
	}
	if noxflags.HasGame(noxflags.GameFlag20) {
		return
	}
	if id == 0 || obj == nil || s.Field12(id) <= 0 {
		return
	}
	if noxflags.HasGame(noxflags.GameModeQuest) && obj.Class().Has(object.ClassPlayer) && s.s.Players.CheckXxx(obj) {
		return
	}
	s.newAudioEventObj(id, obj, kind, code)
	for _, fnc := range s.onSound {
		fnc(id, kind, obj, obj.Pos())
	}
}

func (s *serverAudio) EventPos(id sound.ID, pos types.Pointf, kind int, code uint32) {
	if s.Trace != nil {
		s.Trace(id, nil, &pos, kind, code)
	}
	s.eventPos(id, pos, kind, code)
}

func (s *serverAudio) eventPos(id sound.ID, pos types.Pointf, kind int, code uint32) {
	if !s.inAudio {
		s.delayedPos = append(s.delayedPos, audioEventPos{
			ID: id, Pos: pos, Kind: kind, Code: code,
		})
		return
	}
	if noxflags.HasGame(noxflags.GameFlag20) {
		return
	}
	if id == 0 || s.Field12(id) <= 0 {
		return
	}
	s.newAudioEventPos(id, pos, kind, code)
	for _, fnc := range s.onSound {
		fnc(id, kind, nil, pos)
	}
}
