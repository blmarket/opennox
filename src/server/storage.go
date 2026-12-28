package server

import (
	"sync"

	"github.com/opennox/libs/datapath"

	"github.com/opennox/opennox/v1/internal/storage"
)

type Storage = storage.Storage

type serverStorage struct {
	global *storage.Store
	pmu    sync.Mutex
	player map[string]*storage.Store
}

func (s *serverStorage) init() {
	s.global = storage.New(datapath.Data("data", "global"))
	s.player = make(map[string]*storage.Store)
}

func (s *serverStorage) playerKey(p *Player) string {
	return p.Serial() + "_" + p.OrigName()
}

func (s *serverStorage) forPlayer(p *Player) *storage.Store {
	s.pmu.Lock()
	defer s.pmu.Unlock()
	key := s.playerKey(p)
	store := s.player[key]
	if store == nil {
		store = storage.New(datapath.Data("data", "player", key))
		s.player[key] = store
	}
	return store
}

func (s *serverStorage) Session(name string) Storage {
	return s.global.Session(name)
}

func (s *serverStorage) Persistent(name string) Storage {
	return s.global.Persistent(name)
}

func (s *serverStorage) PlayerSession(p *Player, name string) Storage {
	return s.forPlayer(p).Session(name)
}

func (s *serverStorage) PlayerPersistent(p *Player, name string) Storage {
	return s.forPlayer(p).Persistent(name)
}
