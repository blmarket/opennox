package opennox

import (
	"time"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type mapInfoHeader struct {
	Summary     [64]byte  // 0
	Description [512]byte // 64
	Version     uint16    // 576
	_           [14]byte  // 578
	Field592    uint32    // 592
	_           [60]byte  // 596
	Author      [64]byte  // 656
	Email       [128]byte // 720
	URL         [128]byte // 848
	Field976    [256]byte // 976
	Copyright   [128]byte // 1232
	Date        [32]byte  // 1360
	Flags       uint32    // 1392
}

func nox_xxx_mapGenMakeInfo_4D5DB0(p unsafe.Pointer) {
	info := (*mapInfoHeader)(p)
	alloc.StrCopy(info.Summary[:], "Generated Map")
	alloc.StrCopy(info.Description[:64], "Generated Map") // TODO: size is a guess
	info.Version = memmap.Uint16(0x587000, 198380)
	info.Field592 = memmap.Uint32(0x587000, 198384)
	alloc.StrCopy(info.Author[:], "http://www.westwood.com")
	alloc.StrCopy(info.Email[:], "http://www.westwood.com")
	alloc.StrCopy(info.URL[:], "http://www.westwood.com")
	alloc.StrCopy(info.Field976[:], "Generated Map")
	alloc.StrCopy(info.Copyright[:], "Westwood Studios")
	date := time.Now().Format("Mon, Jan 2 2006")
	alloc.StrCopy(info.Date[:], date)
	info.Flags = 3
}
