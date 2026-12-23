package legacy

import (
	"image"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

func TestGlobals296MapRWWallsPointerBehavior(t *testing.T) {
	s := newTestServer(t)
	s.Walls.Init()
	t.Cleanup(func() { s.Walls.Free() })

	oldCrypt := cryptfile.Global()
	cryptfile.SetGlobal(nil)
	t.Cleanup(func() { cryptfile.Close(); cryptfile.SetGlobal(oldCrypt) })

	// Save memmap wall counters touched by mapRW* functions.
	_ = cmemmap(0x5D4594, 741336, 20).restored(t)
	_ = cvar(ctestvar_dword_5d4594_251560_304()).restored(t)

	// Clear GameFlag22 (0x400000) so server wall paths are taken.
	setGameFlags(t, 1)

	// 1. nox_server_mapRWWindowWalls_4292C0: write then read back (even-sum grid (4, 4)).
	{
		w := s.Walls.CreateAtGrid(image.Pt(4, 4))
		require.NotNil(t, w)
		w.Flags4 = 0x40
		w.Field2 = 7

		path := t.TempDir() + "/window.bin"
		require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.WriteOnly, -1))
		require.Equal(t, int32(1), ctest_nox_server_mapRWWindowWalls_4292C0(nil))
		require.NoError(t, cryptfile.Close())

		// Clear flag and read back (ver 2 preserves Field2).
		w.Flags4 = 0
		w.Field2 = 9
		require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.ReadOnly, -1))
		require.Equal(t, int32(1), ctest_nox_server_mapRWWindowWalls_4292C0(nil))
		require.NoError(t, cryptfile.Close())
		require.Equal(t, uint8(0x40), ldU8(unsafe.Pointer(w), 4))
		require.Equal(t, uint8(9), ldU8(unsafe.Pointer(w), 2))

		// Test ver 1 stream: clears byte 2 (Field2 = 0) and sets 0x40 on byte 4.
		raw, err := os.ReadFile(path)
		require.NoError(t, err)
		raw[0], raw[1] = 1, 0 // version = 1
		pathV1 := t.TempDir() + "/window_v1.bin"
		require.NoError(t, os.WriteFile(pathV1, raw, 0600))
		w.Flags4 = 0
		w.Field2 = 9
		require.NoError(t, cryptfile.OpenGlobal(pathV1, cryptfile.ReadOnly, -1))
		require.Equal(t, int32(1), ctest_nox_server_mapRWWindowWalls_4292C0(nil))
		require.NoError(t, cryptfile.Close())
		require.Equal(t, uint8(0x40), ldU8(unsafe.Pointer(w), 4))
		require.Equal(t, uint8(0), ldU8(unsafe.Pointer(w), 2))
	}

	// 2. nox_server_mapRWDestructableWalls_429530: write then read back (even-sum grid (6, 6)).
	{
		w := s.Walls.CreateAtGrid(image.Pt(6, 6))
		require.NotNil(t, w)
		w.Flags4 = 0x08

		path := t.TempDir() + "/destruct.bin"
		require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.WriteOnly, -1))
		require.Equal(t, int32(1), ctest_nox_server_mapRWDestructableWalls_429530(nil))
		require.NoError(t, cryptfile.Close())

		w.Flags4 = 0
		w.Field10 = 0
		*memmap.PtrUint32(0x5D4594, 741344) = 100
		require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.ReadOnly, -1))
		require.Equal(t, int32(1), ctest_nox_server_mapRWDestructableWalls_429530(nil))
		require.NoError(t, cryptfile.Close())
		require.Equal(t, uint8(0x08), ldU8(unsafe.Pointer(w), 4))
		require.Equal(t, uint16(100), ldU16(unsafe.Pointer(w), 10))
		require.Equal(t, uint32(101), memmap.Uint32(0x5D4594, 741344))
	}

	// 3. nox_server_mapRWSecretWalls_4297C0: read ver 2 secret wall with flags&8 != 0 (open) and == 0 (closed).
	{
		wOpen := s.Walls.CreateAtGrid(image.Pt(8, 8))
		wClosed := s.Walls.CreateAtGrid(image.Pt(10, 10))
		require.NotNil(t, wOpen)
		require.NotNil(t, wClosed)

		// Build a ver 2 secret walls file directly:
		// int16 ver=2, uint16 count=2, then 2 records: (x, y, delay, flags, state, open, timer, field_28).
		path := t.TempDir() + "/secret.bin"
		require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.WriteOnly, -1))
		f := cryptfile.Global()
		f.WriteU16(2) // version
		f.WriteU16(2) // count
		// Record 1: (8,8), delay=10, flags=8 (starts open), state=0 -> becomes state=3, open=23
		f.WriteU32(8)
		f.WriteU32(8)
		f.WriteU32(10)
		f.WriteU8(8)
		f.WriteU8(0)
		f.WriteU8(0)
		f.WriteU32(0)
		f.WriteU32(0)
		// Record 2: (10,10), delay=20, flags=0 (starts closed), state=0 -> becomes state=1, open=0
		f.WriteU32(10)
		f.WriteU32(10)
		f.WriteU32(20)
		f.WriteU8(0)
		f.WriteU8(0)
		f.WriteU8(0)
		f.WriteU32(0)
		f.WriteU32(0)
		require.NoError(t, cryptfile.Close())

		*memmap.PtrUint32(0x5D4594, 741352) = 50
		require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.ReadOnly, -1))
		require.Equal(t, int32(1), ctest_nox_server_mapRWSecretWalls_4297C0(nil))
		require.NoError(t, cryptfile.Close())

		require.NotEqual(t, uint8(0), ldU8(unsafe.Pointer(wOpen), 4)&4)
		require.Equal(t, uint16(50), ldU16(unsafe.Pointer(wOpen), 10))
		require.NotNil(t, wOpen.Data)
		sdOpen := (*server.SecretWallData)(wOpen.Data)
		require.Equal(t, uint8(3), sdOpen.State)
		require.Equal(t, uint8(23), sdOpen.Progress)

		require.NotEqual(t, uint8(0), ldU8(unsafe.Pointer(wClosed), 4)&4)
		require.Equal(t, uint16(51), ldU16(unsafe.Pointer(wClosed), 10))
		require.NotNil(t, wClosed.Data)
		sdClosed := (*server.SecretWallData)(wClosed.Data)
		require.Equal(t, uint8(1), sdClosed.State)
		require.Equal(t, uint8(0), sdClosed.Progress)
	}
}
