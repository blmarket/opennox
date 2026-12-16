package legacy

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestMapPathBuffers(t *testing.T) {
	oldA, oldB := Get_dword_5d4594_1599588(), Get_dword_5d4594_1599592()
	defer Set_dword_5d4594_1599588(oldA)
	defer Set_dword_5d4594_1599592(oldB)
	Set_dword_5d4594_1599588(nil)
	Set_dword_5d4594_1599592(nil)
	EnsureMapPathBuffers()
	a, b := Get_dword_5d4594_1599588(), Get_dword_5d4594_1599592()
	defer alloc.FreePtr(a)
	defer alloc.FreePtr(b)
	require.NotEqual(t, a, b)
	require.Zero(t, *(*mapPathBuffer)(a))
	require.Zero(t, *(*mapPathBuffer)(b))
	long := strings.Repeat("x", 2100)
	ctest_sub_502A50(newCstr(t, long).ptr(0))
	ctest_sub_502AB0(newCstr(t, "second").ptr(0))
	EnsureMapPathBuffers()
	require.Equal(t, a, Get_dword_5d4594_1599588())
	require.Equal(t, b, Get_dword_5d4594_1599592())
	require.Equal(t, long[:2047], alloc.GoStringS((*mapPathBuffer)(a)[:]))
	require.Equal(t, "second", alloc.GoStringS((*mapPathBuffer)(b)[:]))
	ctest_sub_502AB0(newCstr(t, long).ptr(0))
	require.Equal(t, long[:2047], alloc.GoStringS((*mapPathBuffer)(b)[:]))
	require.Zero(t, (*mapPathBuffer)(b)[2047])
}
