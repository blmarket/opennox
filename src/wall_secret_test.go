package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestWallSecretGetFirstWall(t *testing.T) {
	orig := legacy.Get_dword_5d4594_251560()
	t.Cleanup(func() {
		legacy.Set_dword_5d4594_251560(orig)
	})

	legacy.Set_dword_5d4594_251560(nil)
	require.Nil(t, nox_xxx_wallSecretGetFirstWall_410780())

	w2 := &server.SecretWallData{
		X:       10,
		Y:       20,
		Flags:   0,
		Players: 1 << 3,
	}
	w1 := &server.SecretWallData{
		Next:    w2,
		X:       2,
		Y:       3,
		Flags:   8,
		Players: 0,
	}
	legacy.Set_dword_5d4594_251560(unsafe.Pointer(w1))

	first := nox_xxx_wallSecretGetFirstWall_410780()
	require.Same(t, w1, first)
	require.Same(t, w2, first.Next)
	require.Nil(t, first.Next.Next)

	// sub_4DF2A0 sets bit (1 << a1) when Flags&8 != 0 and clears it otherwise.
	sub_4DF2A0(3)
	require.Equal(t, int32(1<<3), w1.Players)
	require.Equal(t, int32(0), w2.Players)

	// nox_xxx_secretWallCheckUnits_517F00 visits walls inside rect using typed Next traversal.
	var s Server
	var visited []*server.SecretWallData
	rect := types.Rectf{
		Min: types.Pointf{X: 1 * common.GridStep, Y: 1 * common.GridStep},
		Max: types.Pointf{X: 5 * common.GridStep, Y: 5 * common.GridStep},
	}
	s.nox_xxx_secretWallCheckUnits_517F00(rect, func(it unsafe.Pointer) {
		visited = append(visited, (*server.SecretWallData)(it))
	})
	require.Equal(t, []*server.SecretWallData{w1}, visited)
}
