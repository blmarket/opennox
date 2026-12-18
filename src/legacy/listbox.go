package legacy

import "unsafe"

// Signed runtime view of gui.ScrollListBoxData. Selection is an index
// (including -1 and -2) or a native address when Multi is set.
type listBoxState struct {
	Capacity, LineHeight                                       uint16
	AutoScroll, DropOldest, HasSlider, Multi, RequireSelection uint32
	Items                                                      *listBoxRow
	Up, Down, Slider                                           uint32
	TotalHeight                                                int32
	Used, Cursor                                               int16
	Selection                                                  int32
	VisibleHeight, ScrollTop                                   int16
}
type listBoxRow struct {
	Bottom  int32
	Text    [256]uint16
	Color   uint32
	Height  byte
	Padding [3]byte
}

func (s *listBoxState) rows() []listBoxRow {
	return unsafe.Slice(s.Items, s.Capacity)
}
func (s *listBoxState) selections() []int32 {
	return unsafe.Slice((*int32)(unsafe.Pointer(uintptr(uint32(s.Selection)))), s.Capacity)
}
func (s *listBoxState) resetSelections() {
	values := s.selections()
	for i := range values {
		values[i] = -1
	}
}
func (s *listBoxState) toggleSelection(index int32) {
	values := s.selections()
	for i, v := range values {
		if v < 0 {
			values[i] = index
			if i+1 < len(values) {
				values[i+1] = -1
			}
			return
		}
		if v == index {
			removeListSelection(values, i)
			return
		}
	}
}
func removeListSelection(values []int32, i int) {
	if len(values) == 0 {
		return
	}
	if i >= 0 && i < len(values) {
		copy(values[i:], values[i+1:])
	}
	values[len(values)-1] = -1
}
