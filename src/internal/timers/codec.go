package timers

import (
	"encoding/binary"
	"fmt"
	"io"
)

const FormatVersion uint16 = 1

type Record struct {
	Frame     uint32
	Callback  uint32
	Arg       uint32
	TriggerID uint32
	CallerID  uint32
}

// RebaseFrame translates the record's saved deadline from saveFrame to curFrame.
func (r Record) RebaseFrame(saveFrame, curFrame uint32) uint32 {
	return curFrame + (r.Frame - saveFrame)
}

func Encode(w io.Writer, frame uint32, records []Record) error {
	var hdr [10]byte
	binary.LittleEndian.PutUint16(hdr[0:2], FormatVersion)
	binary.LittleEndian.PutUint32(hdr[2:6], frame)
	binary.LittleEndian.PutUint32(hdr[6:10], uint32(len(records)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	var rec [20]byte
	for _, r := range records {
		binary.LittleEndian.PutUint32(rec[0:4], r.Frame)
		binary.LittleEndian.PutUint32(rec[4:8], r.Callback)
		binary.LittleEndian.PutUint32(rec[8:12], r.Arg)
		binary.LittleEndian.PutUint32(rec[12:16], r.TriggerID)
		binary.LittleEndian.PutUint32(rec[16:20], r.CallerID)
		if _, err := w.Write(rec[:]); err != nil {
			return err
		}
	}
	return nil
}

func Decode(r io.Reader) (frame uint32, records []Record, err error) {
	var hdr [10]byte
	if _, err := io.ReadFull(r, hdr[0:2]); err != nil {
		return 0, nil, err
	}
	vers := binary.LittleEndian.Uint16(hdr[0:2])
	if vers != FormatVersion {
		return 0, nil, fmt.Errorf("unsupported activators version: %v", vers)
	}
	if _, err := io.ReadFull(r, hdr[2:10]); err != nil {
		return 0, nil, err
	}
	frame = binary.LittleEndian.Uint32(hdr[2:6])
	cnt := binary.LittleEndian.Uint32(hdr[6:10])
	if cnt == 0 {
		return frame, nil, nil
	}
	var recBuf [20]byte
	for i := uint32(0); i < cnt; i++ {
		if _, err := io.ReadFull(r, recBuf[:]); err != nil {
			return 0, nil, err
		}
		records = append(records, Record{
			Frame:     binary.LittleEndian.Uint32(recBuf[0:4]),
			Callback:  binary.LittleEndian.Uint32(recBuf[4:8]),
			Arg:       binary.LittleEndian.Uint32(recBuf[8:12]),
			TriggerID: binary.LittleEndian.Uint32(recBuf[12:16]),
			CallerID:  binary.LittleEndian.Uint32(recBuf[16:20]),
		})
	}
	return frame, records, nil
}
