package server

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/mapsend"
)

const (
	mapSendMaxQueue = 2
)

type serverMapSend struct {
	s           *Server
	players     [common.MaxPlayers - 1]playerMapSend
	mapName     string
	currentData []byte // shared
	activeCnt   int

	OnEndReceive func(pli ntype.PlayerInd)
}

func (s *serverMapSend) init(srv *Server) {
	s.s = srv
}

type playerMapSend struct {
	PlayerInd ntype.PlayerInd
	mapsend.Transfer
}

func (s *serverMapSend) Active() int {
	return s.activeCnt
}

func (p *playerMapSend) Clear(pli ntype.PlayerInd) {
	if p == nil {
		return
	}
	p.PlayerInd = pli
	p.Transfer.Reset()
}

func (s *serverMapSend) CountQueued(pli ntype.PlayerInd) int {
	nind := s.players[pli].PlayerInd
	if nind == 0 || pli >= 32 {
		return 0
	}
	return s.s.NetStr.ConnByPlayerInd(nind).ReliableInQueue(netmsg.MSG_MAP_SEND_START, netmsg.MSG_MAP_SEND_PACKET)
}

func (s *serverMapSend) Reset() {
	s.currentData = nil
	s.activeCnt = 0
	for i := range s.players {
		s.players[i].Clear(ntype.PlayerInd(i))
	}
}

func (s *serverMapSend) Sub_51A100() {
	if s.activeCnt != 0 {
		s.AbortAll(0)
	}
	s.currentData = nil
}

func (s *serverMapSend) abort(p *playerMapSend, errCode byte) {
	if p == nil {
		return
	}
	buf := mapsend.EncodeAbort(errCode)
	s.s.NetStr.ConnByPlayerInd(p.PlayerInd).SendReliable(buf[:])
	if s.activeCnt != 0 {
		s.activeCnt--
	}
	format := s.s.Strings().GetStringInFile("downloadaborted", "mapsend.c")
	s.s.Print(console.ColorRed, fmt.Sprintf(format, int(p.PlayerInd), errCode))
}

func (s *serverMapSend) SendMore(p *playerMapSend) {
	if p == nil {
		return
	}
	conn := s.s.NetStr.ConnByPlayerInd(p.PlayerInd)
	startPkt, chunkPkt, done := p.NextStep(s.mapName, s.currentData)
	if startPkt != nil {
		if pl := s.s.Players.ByInd(p.PlayerInd); pl != nil {
			format := s.s.Strings().GetStringInFile("Downloadingmap", "mapsend.c")
			format = strings.ReplaceAll(format, "%S", "%s")
			s.s.Print(console.ColorRed, fmt.Sprintf(format, s.mapName, pl.Name()))
		}
		conn.SendReliable(startPkt)
	}
	conn.SendReliable(chunkPkt)
	if !done {
		return
	}
	sent, packets, speed, sec := p.Stats(platform.Ticks())
	if pl := s.s.Players.ByInd(p.PlayerInd); pl != nil {
		format := s.s.Strings().GetStringInFile("downloaddone", "mapsend.c")
		s.s.Print(console.ColorRed, fmt.Sprintf(format, sent, packets, speed, sec, pl.Name()))
	}
	if s.activeCnt != 0 {
		s.activeCnt--
	}
	format := s.s.Strings().GetStringInFile("InProgress", "mapsend.c")
	s.s.Print(console.ColorRed, fmt.Sprintf(format, s.activeCnt))
	p.Clear(p.PlayerInd)
}

func (s *serverMapSend) AbortAll(errCode byte) {
	for i := range s.players {
		it := &s.players[i]
		if !it.Active {
			continue
		}
		it.Active = false
		s.abort(it, errCode)
		it.Clear(ntype.PlayerInd(i))
	}
}

func (s *serverMapSend) EndReceive(pli ntype.PlayerInd) {
	if s.OnEndReceive != nil {
		s.OnEndReceive(s.players[pli].PlayerInd)
	}
}

func (s *serverMapSend) StartSendShared(pli ntype.PlayerInd) {
	s.activeCnt++
	p := &s.players[pli]
	if p.StartShared(len(s.currentData), platform.Ticks()) {
		str := s.s.Strings().GetStringInFile("Sending", "mapsend.c")
		s.s.Print(console.ColorRed, str)
	}
}

func (s *serverMapSend) ForceCopy() {
	for i := range s.players {
		it := &s.players[i]
		if !it.Active {
			s.abort(it, 1)
			continue
		}
		it.CopyFrom(s.currentData)
		str := s.s.Strings().GetStringInFile("ForceCopy", "mapsend.c")
		s.s.Print(console.ColorRed, str)
	}
}

func (s *serverMapSend) ReadMapFile() error {
	mname := s.s.CurrentMapXxx()
	if s.activeCnt != 0 {
		s.ForceCopy()
	}
	if mname == "" {
		str := s.s.Strings().GetStringInFile("CompressFail", "mapsend.c")
		s.s.Print(console.ColorRed, str)
		return errors.New("compress fail: empty map name")
	}
	mname2 := s.s.CurrentMapYyy()
	fname := datapath.Maps(mname2, mname2+".nxz")
	f, err := ifs.Open(fname)
	if err != nil {
		str := s.s.Strings().GetStringInFile("CompressFail", "mapsend.c")
		s.s.Print(console.ColorRed, str)
		return fmt.Errorf("compress fail: %w", err)
	}
	defer f.Close()

	s.mapName = mname
	data, err := io.ReadAll(f)
	if err != nil {
		s.currentData = nil
		str := s.s.Strings().GetStringInFile("CompressFail", "mapsend.c")
		s.s.Print(console.ColorRed, str)
		return fmt.Errorf("compress fail: %w", err)
	}
	s.currentData = data
	return nil
}

func (s *serverMapSend) Update() {
	if s.activeCnt == 0 {
		return
	}
	if len(s.currentData) == 0 {
		s.ReadMapFile()
	}
	for i := range s.players {
		it := &s.players[i]
		if !it.Active {
			continue
		}
		if s.CountQueued(ntype.PlayerInd(i)) <= mapSendMaxQueue {
			s.SendMore(it)
		}
	}
}

func (s *serverMapSend) Cancel(pli ntype.PlayerInd) {
	p := &s.players[pli]
	p.Active = false
	p.Clear(pli)
	if s.activeCnt != 0 {
		s.activeCnt--
	}
	if pl := s.s.Players.ByInd(pli); pl != nil {
		format := s.s.Strings().GetStringInFile("downloadcancelled", "mapsend.c")
		s.s.Print(console.ColorRed, fmt.Sprintf(format, pl.Name()))
	}
}
