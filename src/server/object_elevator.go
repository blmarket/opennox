package server

import "github.com/opennox/libs/types"

type ElevatorUpdateData struct {
	Field_0 uint32  // 0, 0
	Target  *Object // 1, 4
	Field_2 uint32  // 2, 8
	Field_3 byte    // 3, 12
	_       [3]byte // 3, 13
	Field_4 uint32  // 4, 16
}

func (obj *Object) UpdateDataElevator() *ElevatorUpdateData {
	return (*ElevatorUpdateData)(obj.UpdateData)
}

type TransporterUpdateData struct {
	_      [12]byte
	Target *Object
	Extent uint32
}

type HoleCollideData struct {
	Script        ScriptCallback
	X, Y, Field16 uint32
	Field20       uint16
	_             uint16
	Field24       uint32
}

type ExitCollideData struct {
	MapName [80]byte
	Pos     types.Pointf
}
