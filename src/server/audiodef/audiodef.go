package audiodef

import (
	"fmt"

	"github.com/opennox/opennox/v1/common/sound"
)

const (
	MaxSounds      = 1024
	DefaultMaxDist = 600
	DistScale      = 15
)

type Reader interface {
	Skip(n int)
	ReadU8() uint8
	ReadU16() uint16
	ReadI16() int16
	ReadU32() uint32
	ReadString8() (string, error)
}

type Definition struct {
	MaxDist int
	Flags   uint32
	Field8  uint32
	Field12 uint32
	Field16 uint32
	Field20 int
}

type Definitions struct {
	bySound [MaxSounds]Definition
}

func New() *Definitions {
	d := &Definitions{}
	d.Reset()
	return d
}

func (d *Definitions) Reset() {
	for i := range d.bySound[:len(d.bySound)-1] {
		d.bySound[i] = Definition{
			MaxDist: DefaultMaxDist,
			Flags:   d.bySound[i].Flags,
		}
	}
}

func (d *Definitions) Lookup(id sound.ID) Definition {
	if int(id) < 0 || int(id) >= len(d.bySound) {
		return Definition{}
	}
	return d.bySound[id]
}

func (d *Definitions) ReadAUD(r Reader) error {
	n := int(r.ReadU32())
	if n <= 0 {
		return nil
	}
	for i := 0; i < n; i++ {
		if err := d.readAUDRec(r); err != nil {
			return err
		}
	}
	return nil
}

func (d *Definitions) readAUDRec(r Reader) error {
	name, err := r.ReadString8()
	if err != nil {
		return err
	}
	snd := sound.ByName(name)
	if snd == 0 || int(snd) >= len(d.bySound) {
		r.Skip(9)
		for {
			n := int(r.ReadU8())
			if n == 0 {
				break
			}
			r.Skip(n)
		}
		return nil
	}
	flags := r.ReadU16()
	field8 := r.ReadU8()
	dist := r.ReadI16()
	field20 := r.ReadU8()
	r.Skip(3)

	p := &d.bySound[snd]
	if dist > 0 {
		p.MaxDist = DistScale * int(dist)
	}
	p.Flags = uint32(flags)
	p.Field8 = uint32(field8)
	p.Field20 = int(field20)
	for {
		n := int(r.ReadU8())
		if n == 0 {
			break
		}
		r.Skip(n)
		p.Field12++
	}
	p.Field16 = 2
	return nil
}

func (d *Definitions) ReadAVNT(r Reader) error {
	name, err := r.ReadString8()
	if err != nil {
		return err
	}
	snd := sound.ByName(name)
	var p *Definition
	if snd != 0 && int(snd) < len(d.bySound) {
		p = &d.bySound[snd]
	}
	for {
		typ := r.ReadU8()
		if typ == 0 {
			return nil
		}
		switch typ {
		case 1, 5:
			r.Skip(1)
		case 2:
			v := r.ReadU8()
			if p != nil {
				p.Field16 = uint32(v)
			}
		case 3:
			v := r.ReadU8()
			if p != nil {
				p.Field8 = uint32(v)
			}
		case 4:
			v := r.ReadU8()
			if p != nil {
				p.Field20 = int(v)
			}
		case 6:
			r.Skip(2)
		case 7:
			for {
				n := r.ReadU8()
				if n == 0 {
					break
				}
				r.Skip(int(n))
				if p != nil {
					p.Field12++
				}
			}
		case 8:
			r.Skip(8)
		case 9:
			v := r.ReadU16()
			if p != nil {
				p.MaxDist = DistScale * int(v)
			}
		case 10:
			v := r.ReadU16()
			if p != nil {
				p.Flags = uint32(v)
			}
		default:
			return fmt.Errorf("unknown AVNT field type: %d", typ)
		}
	}
}
