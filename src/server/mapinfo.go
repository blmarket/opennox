package server

import "unsafe"

// MapInfo mirrors the 1464-byte (0x5B8) map header stored at memmap 0x973F18+2408.
type MapInfo struct {
	Summary       [64]byte  // 0    (2408)
	Description   [512]byte // 64   (2472)
	Version       uint16    // 576  (2984)
	_             [14]byte  // 578  (2986)
	Field592      uint32    // 592  (3000)
	_             [60]byte  // 596  (3004)
	Author        [64]byte  // 656  (3064)
	Email         [128]byte // 720  (3128)
	URL           [128]byte // 848  (3256)
	Field976      [256]byte // 976  (3384)
	Copyright     [128]byte // 1232 (3640)
	Date          [32]byte  // 1360 (3768)
	Flags         uint32    // 1392 (3800)
	MinPlayers    byte      // 1396 (3804)
	MaxPlayers    byte      // 1397 (3805)
	QIntroTitle   [32]byte  // 1398 (3806)
	QIntroGraphic [32]byte  // 1430 (3838)
	_             [2]byte   // 1462 (3870)
}

var _ = [1]struct{}{}[1464-unsafe.Sizeof(MapInfo{})]
