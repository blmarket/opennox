package legacy

import (
	"strconv"
	"time"
	"unsafe"

	"github.com/opennox/libs/env"
	"github.com/opennox/libs/platform"
)

func nox_itoa(val int32, s *int8, radix int) *int8 {
	str := strconv.FormatInt(int64(val), radix)
	buf := unsafe.Slice((*byte)(unsafe.Pointer(s)), len(str)+1)
	i := copy(buf, str)
	buf[i] = 0
	return s
}

func noxGetLocalTime(p *noxSYSTEMTIME) {
	tm := time.Now()
	if env.IsE2E() {
		tm = time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC).Add(platform.Ticks())
	}
	p.wYear = uint16(tm.Year())
	p.wMonth = uint16(tm.Month())
	p.wDayOfWeek = uint16(tm.Weekday())
	p.wDay = uint16(tm.Day())
	p.wHour = uint16(tm.Hour())
	p.wMinute = uint16(tm.Minute())
	p.wSecond = uint16(tm.Second())
	p.wMilliseconds = uint16(tm.Nanosecond() / 1e6)
}
