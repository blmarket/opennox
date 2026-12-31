package opennox

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"image"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

type failingRespWriter struct {
	hdr    http.Header
	status int
	limit  int
	wrote  int
}

func (w *failingRespWriter) Header() http.Header {
	if w.hdr == nil {
		w.hdr = make(http.Header)
	}
	return w.hdr
}

func (w *failingRespWriter) WriteHeader(code int) {
	w.status = code
}

func (w *failingRespWriter) Write(p []byte) (int, error) {
	if w.wrote+len(p) > w.limit {
		return 0, errors.New("write limit reached")
	}
	w.wrote += len(p)
	return len(p), nil
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestDifferentialDebugAPIs(t *testing.T) {
	s, c := setupDiffServerClient(t)

	// 1. api_common.go + api_drawables.go
	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	dr.NetCode32 = 123
	c.Objs.List1 = dr
	t.Cleanup(func() { c.Objs.List1 = nil })

	rec := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/drawable", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("/debug/nox/drawable unexpected: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}

	// 2. api_flags.go
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/flags", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/debug/nox/flags status = %d", rec.Code)
	}

	gameFlagStr := noxflags.GameHost.String()
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/flags/game?set="+gameFlagStr, nil))
	if !noxflags.HasGame(noxflags.GameHost) {
		t.Fatal("expected GameHost to be set")
	}
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/flags/game?unset="+gameFlagStr, nil))
	if noxflags.HasGame(noxflags.GameHost) {
		t.Fatal("expected GameHost to be unset")
	}

	engFlagStr := noxflags.EnginePause.String()
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/flags/engine?set="+engFlagStr, nil))
	if !noxflags.HasEngine(noxflags.EnginePause) {
		t.Fatal("expected EnginePause to be set")
	}
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/flags/engine?unset="+engFlagStr, nil))
	if noxflags.HasEngine(noxflags.EnginePause) {
		t.Fatal("expected EnginePause to be unset")
	}

	// 3. api_memmap.go
	func() {
		defer func() { _ = recover() }()
		rec = httptest.NewRecorder()
		http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/memmap/validate", nil))
	}()

	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/memmap/snapshot", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/debug/nox/memmap/snapshot status = %d", rec.Code)
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil || len(zr.File) == 0 {
		t.Fatalf("invalid memmap zip: err=%v files=%d", err, len(zr.File))
	}

	// Trigger zw.Create error path in /debug/nox/memmap/snapshot.
	fw := &failingRespWriter{limit: 10}
	http.DefaultServeMux.ServeHTTP(fw, httptest.NewRequest(http.MethodGet, "/debug/nox/memmap/snapshot", nil))

	// 4. api_noxscript.go
	ncBytes, err := os.ReadFile(filepath.Join(diffDataPath(t), "nc.obj"))
	if err != nil {
		t.Fatalf("read nc.obj: %v", err)
	}
	if err := s.noxScript.ReadScript(bytes.NewReader(ncBytes)); err != nil {
		t.Fatalf("ReadScript: %v", err)
	}
	funcs := s.noxScript.Funcs()
	if len(funcs) < 2 {
		t.Fatalf("expected >= 2 script funcs, got %d", len(funcs))
	}
	funcs[1].PosOff = image.Pt(10, 20)

	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/script/legacy", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"dpos"`) {
		t.Fatalf("/debug/nox/script/legacy unexpected: %d %s", rec.Code, rec.Body.String())
	}

	// 5. api_objects.go
	obj := diffNewServerObj(s)
	obj.Extent = 55
	obj.ObjFlags = object.FlagActive
	obj.PosVec = types.Pointf{X: 100, Y: 100}
	obj.NewPos = obj.PosVec
	obj.Shape.Kind = server.ShapeKindCircle
	obj.Shape.Circle.R = 10
	obj.Shape.Circle.R2 = 100
	s.Objs.List = obj
	s.Objs.UpdatableList = obj
	s.Objs.MissileList = nil
	t.Cleanup(func() {
		s.Objs.List = nil
		s.Objs.UpdatableList = nil
		s.Objs.MissileList = nil
	})
	s.Map.Init()
	s.Map.AddObjectToIndex(obj)

	if data, err := asObjectS(obj).MarshalJSON(); err != nil || len(data) == 0 {
		t.Fatalf("Object.MarshalJSON failed: err=%v", err)
	}

	for _, ep := range []string{
		"/debug/nox/types",
		"/debug/nox/objects",
		"/debug/nox/objects/updatable",
		"/debug/nox/objects/non-missiles",
		"/debug/nox/objects/missiles",
		"/debug/nox/objects/index",
	} {
		rec = httptest.NewRecorder()
		http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ep, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", ep, rec.Code)
		}
	}

	// /debug/nox/objects with bad ind -> 400
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/objects?ind=abc", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad ind status = %d, want 400", rec.Code)
	}

	// /debug/nox/objects with missing ind -> 302 (StatusFound)
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/objects?ind=99999", nil))
	if rec.Code != http.StatusFound {
		t.Fatalf("not found ind status = %d, want 302", rec.Code)
	}

	// /debug/nox/objects with invalid flag -> 400
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/objects?ind=55&flags=NO_SUCH_FLAG", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad flag status = %d, want 400", rec.Code)
	}

	// /debug/nox/objects with +set and -unset flags -> 200
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/objects?ind=55&flags=ENABLED,-NO_COLLIDE", nil))
	if rec.Code != http.StatusOK || !obj.Flags().Has(object.FlagEnabled) {
		t.Fatalf("flag update failed: code=%d flags=%v", rec.Code, obj.Flags())
	}

	// 6. api_players.go
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/players", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/debug/nox/players status = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/players?all=1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/debug/nox/players?all=1 status = %d", rec.Code)
	}

	// 7. api_spells.go
	tmpSpellDir := t.TempDir()
	datapath.SetData(tmpSpellDir)
	if err := things.WriteSpellsYAML(filepath.Join(tmpSpellDir, "spells.yml"), []things.Spell{
		{ID: "SPELL_FIREBALL", Title: "Fireball"},
	}); err != nil {
		t.Fatalf("WriteSpellsYAML: %v", err)
	}
	// SkipSpellsSect expects 4-byte section header/count.
	rawSpells := []byte{0, 0, 0, 0}
	mf := binfile.NewMemFile(unsafe.Pointer(&rawSpells[0]), len(rawSpells))
	if err := s.Spells.Read(mf, nil, false); err != nil {
		t.Fatalf("Spells.Read: %v", err)
	}
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/spells", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Fireball") {
		t.Fatalf("/debug/nox/spells unexpected: %d %s", rec.Code, rec.Body.String())
	}

	// 8. api_teams.go
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/teams", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/debug/nox/teams status = %d", rec.Code)
	}

	// 9. api_walls.go
	s.Walls.Init()
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/walls", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/debug/nox/walls status = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/walls?x=1&y=2", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/debug/nox/walls?x=1&y=2 status = %d", rec.Code)
	}

	// 10. api_wp.go
	rec = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/nox/waypoints", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/debug/nox/waypoints status = %d", rec.Code)
	}
}

func TestDifferentialServerAPI(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	origTokens := make(map[string]struct{}, len(apiTokens))
	for k := range apiTokens {
		origTokens[k] = struct{}{}
	}
	t.Cleanup(func() {
		apiTokens = origTokens
	})

	// loadAPITokenEnv with env set.
	t.Setenv("NOX_API_TOKEN", "env-secret-token")
	loadAPITokenEnv()
	if _, ok := apiTokens["env-secret-token"]; !ok {
		t.Fatal("expected env-secret-token in apiTokens")
	}

	// Trigger onConfigRead callbacks (including server_api.go's registration with non-empty token).
	viper.Set("server.api_token", "cfg-secret-token")
	t.Cleanup(func() { viper.Set("server.api_token", "") })
	for _, fn := range onConfigRead {
		fn()
	}
	if _, ok := apiTokens["cfg-secret-token"]; !ok {
		t.Fatal("expected cfg-secret-token in apiTokens")
	}

	// Set up Quest mode + 2 players so sort.Slice comparator runs.
	noxflags.SetGame(noxflags.GameModeQuest)
	s.Players.ResetAll()
	p1 := s.Players.NewRaw(1)
	p1.SetName("Zed")
	p1.Active = 1
	p2 := s.Players.NewRaw(2)
	p2.SetName("Ada")
	p2.Active = 1
	t.Cleanup(func() { s.Players.ResetAll() })

	// handleServerInfo: method not allowed -> 405.
	rec := httptest.NewRecorder()
	s.HTTP().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v0/game/info", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /info status = %d, want 405", rec.Code)
	}

	// handleServerInfo: canceled context -> 500.
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	rec = httptest.NewRecorder()
	s.HTTP().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v0/game/info", nil).WithContext(cctx))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("canceled GET /info status = %d, want 500", rec.Code)
	}

	// handleServerInfo: GET success while pumping loopHooks.
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			default:
				s.RunLoopHooks()
			}
		}
	}()
	t.Cleanup(func() { close(done) })

	rec = httptest.NewRecorder()
	s.HTTP().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v0/game/info", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /info status = %d", rec.Code)
	}
	var info gameInfoResp
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatalf("unmarshal info: %v", err)
	}
	if info.Quest == nil || info.Players.Cur != 2 || info.Players.List[0].Name != "Ada" || info.Players.List[1].Name != "Zed" {
		t.Fatalf("unexpected info: %+v", info)
	}

	// handleChangeMap & handleRunCmd via handlePostStr:
	// Disallowed method -> 405.
	rec = httptest.NewRecorder()
	s.HTTP().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v0/game/map", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /map status = %d, want 405", rec.Code)
	}

	// HEAD -> 200.
	rec = httptest.NewRecorder()
	s.HTTP().ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/api/v0/game/map", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("HEAD /map status = %d, want 200", rec.Code)
	}

	// POST without token -> 401.
	rec = httptest.NewRecorder()
	s.HTTP().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v0/game/map", strings.NewReader("")))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token status = %d, want 401", rec.Code)
	}

	// POST with body > limit -> 400.
	reqBig := httptest.NewRequest(http.MethodPost, "/api/v0/game/map", strings.NewReader(strings.Repeat("a", 300)))
	reqBig.Header.Set("X-Token", "cfg-secret-token")
	rec = httptest.NewRecorder()
	s.HTTP().ServeHTTP(rec, reqBig)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("oversize body status = %d, want 400", rec.Code)
	}

	// POST with failing body reader -> 400.
	reqErr := httptest.NewRequest(http.MethodPost, "/api/v0/game/cmd", io.NopCloser(errReader{}))
	reqErr.Header.Set("X-Token", "cfg-secret-token")
	rec = httptest.NewRecorder()
	s.HTTP().ServeHTTP(rec, reqErr)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("read err status = %d, want 400", rec.Code)
	}

	// POST valid /map and /cmd with empty string (safe no-op after queue).
	reqMap := httptest.NewRequest(http.MethodPost, "/api/v0/game/map", strings.NewReader("   "))
	reqMap.Header.Set("X-Token", "cfg-secret-token")
	rec = httptest.NewRecorder()
	s.HTTP().ServeHTTP(rec, reqMap)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /map status = %d, want 200", rec.Code)
	}

	reqCmd := httptest.NewRequest(http.MethodPost, "/api/v0/game/cmd", strings.NewReader("   "))
	reqCmd.Header.Set("X-Token", "cfg-secret-token")
	rec = httptest.NewRecorder()
	s.HTTP().ServeHTTP(rec, reqCmd)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /cmd status = %d, want 200", rec.Code)
	}
}

func TestDifferentialServerMetrics(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	s.SetTickRate(30)
	s.Players.ResetAll()
	t.Cleanup(func() { s.Players.ResetAll() })

	// Player without PlayerUnit -> continue branch.
	pNoUnit := s.Players.NewRaw(1)
	pNoUnit.SetName("NoUnit")
	pNoUnit.Active = 1

	// Player with PlayerUnit -> health & mana gauges updated.
	pWithUnit := s.Players.NewRaw(2)
	pWithUnit.SetName("Hero")
	pWithUnit.Active = 1
	u := diffNewServerObj(s)
	hp, freeHP := alloc.New(server.HealthData{Cur: 80, Max: 100})
	defer freeHP()
	u.HealthData = hp
	pWithUnit.PlayerUnit = u

	// RunTickHooks invokes the initMetrics TickHook closure (ticks==0 triggers updateMetrics).
	s.RunTickHooks()
	// Second tick (ticks==1) skips updateMetrics.
	s.RunTickHooks()
}

func TestDifferentialServerRcon(t *testing.T) {
	setupDiffServerClient(t)
	tmp := t.TempDir()
	datapath.SetData(tmp)

	// Pre-generate a fast 1024-bit RSA PEM key so NewRemoteConsole does not spend seconds generating 4096-bit keys.
	pk, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(pk),
	})
	diffWriteFile(t, filepath.Join(tmp, "server.pem"), pemBytes)
	customKey := filepath.Join(tmp, "custom.pem")
	diffWriteFile(t, customKey, pemBytes)

	execFn := func(ctx context.Context, cmd string) bool { return true }

	// Default KeyPath (empty -> datapath.Data("server.pem")).
	srv1, err := NewRemoteConsole("127.0.0.1:0", execFn, RconOptions{Pass: "secret"})
	if err != nil {
		t.Fatalf("NewRemoteConsole default key: %v", err)
	}
	_ = srv1.Close()

	// Explicit KeyPath.
	srv2, err := NewRemoteConsole("127.0.0.1:0", execFn, RconOptions{
		Pass:    "secret",
		KeyPath: customKey,
	})
	if err != nil {
		t.Fatalf("NewRemoteConsole custom key: %v", err)
	}
	_ = srv2.Close()
	_ = console.New(nil)
}

func TestDifferentialServerUpdate(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	s.Map.Init()
	s.Walls.Init()
	s.Players.ResetAll()
	t.Cleanup(func() {
		s.Players.ResetAll()
		s.Objs.UpdatableList = nil
		s.Objs.MissileList = nil
	})

	// 1. updateUnitsAAA with an active player unit.
	pl := s.Players.NewRaw(1)
	pl.PlayerInd = 1
	pl.Active = 1
	pu := diffNewServerObj(s)
	pu.ObjClass = object.ClassPlayer
	ud, freeUD := alloc.New(server.PlayerUpdateData{Player: pl})
	defer freeUD()
	pu.UpdateData = unsafe.Pointer(ud)
	pl.PlayerUnit = pu
	s.updateUnitsAAA()

	// 2. updateUnitsBBB covering all branches:
	// - oDead: FlagDestroyed -> continue
	oDead := diffNewServerObj(s)
	oDead.ObjFlags = object.FlagDestroyed

	// - oMovingPlayer: Obj130 destroyed with alive ObjOwner -> Obj130 becomes ObjOwner;
	//   Update != nil (and !FlagNoUpdate), ClassPlayer -> control reset, HealthData != nil, moving -> FlagStill cleared.
	oAliveOwner := diffNewServerObj(s)
	oDead130WithOwner := diffNewServerObj(s)
	oDead130WithOwner.ObjFlags = object.FlagDestroyed
	oDead130WithOwner.ObjOwner = oAliveOwner

	updateCalled := 0
	updFn := server.NewUpdate("diff_test_upd", func(o *server.Object) {
		updateCalled++
	})

	oMovingPlayer := diffNewServerObj(s)
	oMovingPlayer.ObjClass = object.ClassPlayer
	oMovingPlayer.ObjFlags = object.FlagStill | object.FlagOnObject
	oMovingPlayer.Obj130 = oDead130WithOwner
	oMovingPlayer.Update = updFn
	oMovingPlayer.UpdateData = unsafe.Pointer(ud)
	hp, freeHP := alloc.New(server.HealthData{Cur: 55, Max: 100})
	defer freeHP()
	oMovingPlayer.HealthData = hp
	oMovingPlayer.ForceVec = types.Pointf{X: 1.0, Y: 0}

	// - oStillMonster: Obj130 destroyed with nil ObjOwner -> Obj130 = nil;
	//   ClassMonster -> NeedSync(), still, Update == nil -> RemoveFromUpdatable.
	oDead130NoOwner := diffNewServerObj(s)
	oDead130NoOwner.ObjFlags = object.FlagDestroyed

	oStillMonster := diffNewServerObj(s)
	oStillMonster.ObjClass = object.ClassMonster
	oStillMonster.Obj130 = oDead130NoOwner
	oStillMonster.PosVec = types.Pointf{X: 50, Y: 50}
	oStillMonster.NewPos = types.Pointf{X: 50, Y: 50}

	// Link UpdatableList: oDead -> oMovingPlayer -> oStillMonster.
	oDead.UpdatableNext = oMovingPlayer
	oMovingPlayer.UpdatablePrev = oDead
	oMovingPlayer.UpdatableNext = oStillMonster
	oStillMonster.UpdatablePrev = oMovingPlayer
	s.Objs.UpdatableList = oDead

	s.updateUnitsBBB()

	if updateCalled != 1 {
		t.Fatalf("expected Update to be called once, got %d", updateCalled)
	}
	if oMovingPlayer.Obj130 != oAliveOwner {
		t.Fatal("expected Obj130 to be reassigned to alive ObjOwner")
	}
	if oStillMonster.Obj130 != nil {
		t.Fatal("expected Obj130 to be cleared when ObjOwner is nil")
	}
	if hp.Field2 != 55 {
		t.Fatalf("expected HealthData.Field2 = 55, got %d", hp.Field2)
	}
	if oMovingPlayer.Flags().Has(object.FlagStill) {
		t.Fatal("expected moving object to clear FlagStill")
	}
	if !oStillMonster.Flags().Has(object.FlagStill) {
		t.Fatal("expected still object to set FlagStill")
	}

	// 3. updateUnitsCallUpdate covering FlagNoUpdateMask continue + active missile.
	mSkip := diffNewServerObj(s)
	mSkip.ObjFlags = object.FlagNoUpdate

	mActive := diffNewServerObj(s)
	mActive.ObjClass = object.ClassMissile
	mActive.PosVec = types.Pointf{X: 200, Y: 200}
	mActive.NewPos = types.Pointf{X: 205, Y: 205}
	mActive.Direction2 = 32
	mActive.ForceVec = types.Pointf{X: 1, Y: 1}
	mActive.Update = updFn

	mSkip.ObjNext = mActive
	s.Objs.MissileList = mSkip

	s.updateUnitsCallUpdate()

	if updateCalled != 2 {
		t.Fatalf("expected missile Update to be called, got %d", updateCalled)
	}
	if mActive.PosVec != (types.Pointf{X: 205, Y: 205}) || mActive.Direction1 != 32 || mActive.ForceVec != (types.Pointf{}) {
		t.Fatalf("missile position/dir not updated: prev=%v pos=%v dir=%d force=%v", mActive.PrevPos, mActive.PosVec, mActive.Direction1, mActive.ForceVec)
	}
}
