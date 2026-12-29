package legacy

import (
	"github.com/opennox/opennox/v1/common/interp"
	"unsafe"
)

type soundEvent struct {
	Enabled                 uint32
	Mode, Field8            int32
	_                       uint32
	Volume                  interp.Timer
	Priority                int32
	Active                  uint32
	Field56, Field60        int32
	Delay, Field68, Field72 uint32
	Field76, Field80        int32
	Name                    *byte
	List                    [3]uint32
	Generation, Frame       uint32
	Rank                    int32
	Link                    [3]uint32
	Bucket                  uint32
	Samples                 [32]int16
	Count, Field196         uint32
}

func (e *soundEvent) addSample(id int16) {
	if e.Count >= uint32(len(e.Samples)) {
		return
	}
	e.Samples[e.Count] = id
	if id != -1 {
		e.Count++
	}
}

type soundInstance struct {
	Next                  *soundInstance
	_                     [2]uint32
	List                  [3]uint32 // 12
	Flags, State, Field32 uint32
	Event                 *soundEvent
	Samples               [32]unsafe.Pointer
	Count, Index          uint32
	Voice                 unsafe.Pointer
	_                     uint32
	Timers                interp.TimerGroup
	ID        uint32
	Delay     uint32
	Ticks     uint64 // 288
	Ready     uint32
	Priority  int32
	Order     [32]uint32
	Remaining uint32
	LoopCount uint32
	Pool      [32]uint32 // 440
	Field568  uint32
	_         uint32
}
