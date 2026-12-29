package server

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server/hitsound"
)

func (s *Server) Sub_532EC0(who *Object, mat uint16) {
	if id, ok := hitsound.Breakable(mat); ok {
		s.Audio.EventObj(id, who, 0, 0)
	}
}
func (s *Server) Sub_533010(mat uint16, who *Object) int {
	if who != nil {
		s.Sub_532EC0(who, mat)
	}
	return 1
}
func (s *Server) Sub_532930(obj *Object, a2 uint16, a3 uint16) {
	if id, ok := hitsound.Impact(a2, a3); ok {
		s.Audio.EventObj(id, obj, 0, 0)
	}
}
func (s *Server) Sub_532FE0(mat uint16, who *Object) int {
	if who != nil {
		s.Sub_532930(who, mat, who.Material)
	}
	return 1
}

func Nox_xxx_soundDefaultDamageSound_532E20(obj1 *Object, obj2 *Object) int {
	if obj1 != nil && obj1.Class().HasAny(object.ClassWeapon|object.ClassWand) && obj1.InvHolder != nil {
		return 1
	}
	s := obj1.Server()
	if !(obj2 != nil && obj2.Material != 0x4000 && sub_532F70(int32(obj1.Field131)) != 0) {
		return 1
	}
	hp := obj1.HealthData
	if hp != nil && hp.Max != 0 && sub_532FB0(obj1.Material) != 0 {
		s.Sub_532EC0(obj1, obj1.Material)
		return 1
	}
	s.Sub_532930(obj1, obj1.Material, obj2.Material)
	return 1
}

func sub_532F70(v int32) int32 {
	switch v {
	case 0, 2, 3, 10, 11:
		return 1
	default:
		return 0
	}
}

func sub_532FB0(v uint16) int32 {
	switch v {
	case 8, 32, 64:
		return 1
	default:
		return 0
	}
}
