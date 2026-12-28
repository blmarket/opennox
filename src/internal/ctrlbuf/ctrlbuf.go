package ctrlbuf

import (
	"github.com/opennox/libs/player"
)

const Cap = 128

type Event struct {
	Code   player.CtrlCode
	Data   uint32
	Active bool
}

func (e *Event) Uint8() byte {
	return byte(e.Data)
}

func (e *Event) Uint16() uint16 {
	return uint16(e.Data)
}

func (e *Event) Uint32() uint32 {
	return e.Data
}

type Buffer struct {
	events [Cap]Event
	read   int
	write  int
}

func (b *Buffer) Append(events []Event) {
	i := b.write
	if i+len(events) >= len(b.events) {
		return
	}
	b.write += copy(b.events[i:], events)
	b.dedup()
}

func (b *Buffer) dedup() {
	var code4, code5, code2 bool
	for i := b.write - 1; i >= 0; i-- {
		p := &b.events[i]
		if !p.Active {
			continue
		}
		if p.Code == player.CCMoveForward {
			if code2 {
				p.Active = false
			} else {
				code2 = true
			}
		} else if p.Code == player.CCMoveLeft {
			if code4 {
				p.Active = false
			} else {
				code4 = true
			}
		} else if p.Code == player.CCMoveRight {
			if code5 {
				p.Active = false
			} else {
				code5 = true
			}
		}
	}
}

func (b *Buffer) First() *Event {
	b.read = 0
	if b.write <= 0 {
		return nil
	}
	for !b.events[b.read].Active {
		b.read++
		if b.read >= b.write {
			return nil
		}
	}
	return &b.events[b.read]
}

func (b *Buffer) Next() *Event {
	b.read++
	if b.read >= b.write {
		return nil
	}
	for !b.events[b.read].Active {
		b.read++
		if b.read >= b.write {
			return nil
		}
	}
	return &b.events[b.read]
}

func (b *Buffer) Reset() {
	b.write = 0
}

func (b *Buffer) IsEmpty() bool {
	return b.write == 0
}
