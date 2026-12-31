package opennox

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc/handles"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

var diffInitBlobOnce sync.Once

func init() {
	handles.Init()
	if os.Getenv("ALSOFT_DRIVERS") == "" {
		_ = os.Setenv("ALSOFT_DRIVERS", "null")
	}
}

func diffDataPath(t testing.TB) string {
	t.Helper()
	for _, p := range []string{
		os.Getenv("NOX_DATA"),
		"/home/blmarket/proj/nox-data",
	} {
		if p == "" {
			continue
		}
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	t.Skip("nox-data directory not available")
	return ""
}

func diffQuietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func saveDiffFlags(t testing.TB) {
	t.Helper()
	origGame := noxflags.GetGame()
	origEngine := noxflags.GetEngine()
	origGameplay := noxflags.GetGamePlay()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(origGame)
		noxflags.ResetEngine()
		noxflags.SetEngine(origEngine)
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(origGameplay)
	})
}

func saveMemmapBytes(t testing.TB, base, off uintptr, size int) {
	t.Helper()
	dst := unsafe.Slice((*byte)(memmap.PtrOff(base, off)), size)
	backup := make([]byte, size)
	copy(backup, dst)
	t.Cleanup(func() {
		copy(dst, backup)
	})
}

func setupDiffServerClient(t testing.TB) (*Server, *Client) {
	t.Helper()
	diffInitBlobOnce.Do(legacy.InitBlobData)
	saveDiffFlags(t)
	origServer := noxServer
	origClient := noxClient
	origData := datapath.Data()
	origOnConfigRead := append([]func(){}, onConfigRead...)
	origConfigPath := configPath
	origConfigDirty := configDirty
	origConfigReadOnly := configReadOnly

	sm := strman.New()
	pr := console.New(nil)
	lg := diffQuietLogger()
	s := NewServer(lg, pr, sm)
	s.Objs.Init(64)
	c, err := NewClient(lg, pr, s)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	noxServer = s
	noxClient = c

	t.Cleanup(func() {
		noxServer = origServer
		noxClient = origClient
		datapath.SetData(origData)
		onConfigRead = origOnConfigRead
		configPath = origConfigPath
		configDirty = origConfigDirty
		configReadOnly = origConfigReadOnly
	})
	return s, c
}

func diffNewServerObj(s *Server) *server.Object {
	return s.Objs.NewObject(&server.ObjectType{})
}

func diffWriteFile(t testing.TB, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
