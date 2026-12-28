package server

import (
	"github.com/opennox/libs/common"

	"github.com/opennox/opennox/v1/internal/ctrlbuf"
)

type serverCtrlBuf struct {
	byPlayer [common.MaxPlayers]ctrlbuf.Buffer
}

func (s *serverCtrlBuf) Player(pi int) *ctrlbuf.Buffer {
	return &s.byPlayer[pi]
}

type PlayerCtrl = ctrlbuf.Event
