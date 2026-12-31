package opennox_test

import (
	"bytes"
	"context"
	"debug/elf"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netmsg"
)

// TestNoFirstPartyCGO asserts that no first-party package in the repository
// imports "C" or ships .c/.h files, and that the dedicated server builds with
// CGO_ENABLED=0 and zero CGO packages anywhere in its dependency graph.
func TestNoFirstPartyCGO(t *testing.T) {
	srcDir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("abs dir: %v", err)
	}

	var cFiles []string
	var cgoImports []string
	fset := token.NewFileSet()
	err = filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(srcDir, path)
		switch strings.ToLower(filepath.Ext(path)) {
		case ".c", ".h", ".cc", ".cpp", ".hpp":
			cFiles = append(cFiles, rel)
		case ".go":
			f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			if err != nil {
				return fmt.Errorf("parse %s: %w", rel, err)
			}
			for _, imp := range f.Imports {
				if imp.Path.Value == `"C"` {
					cgoImports = append(cgoImports, rel)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk src: %v", err)
	}
	if len(cFiles) > 0 {
		t.Fatalf("unexpected C/C++ source or header files in src/: %v", cFiles)
	}
	if len(cgoImports) > 0 {
		t.Fatalf("unexpected import \"C\" in first-party Go files: %v", cgoImports)
	}

	// Verify `go list` reports zero CgoFiles for all first-party packages (even with CGO_ENABLED=1).
	cmd := exec.Command("go", "list", "-f", "{{if .CgoFiles}}{{.ImportPath}}{{end}}", "./...")
	cmd.Dir = srcDir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1", "GOARCH=386")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list ./... failed: %v\n%s", err, out)
	}
	if trimmed := strings.TrimSpace(string(out)); trimmed != "" {
		t.Fatalf("first-party packages with CgoFiles:\n%s", trimmed)
	}

	// Verify dedicated server dependency graph has zero CGO packages under CGO_ENABLED=0.
	cmd = exec.Command("go", "list", "-tags", "server", "-deps", "-f", "{{if .CgoFiles}}{{.ImportPath}}{{end}}", "./cmd/opennox", "./cmd/opennox-server")
	cmd.Dir = srcDir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOARCH=386")
	out, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list server deps failed: %v\n%s", err, out)
	}
	if trimmed := strings.TrimSpace(string(out)); trimmed != "" {
		t.Fatalf("dedicated server dependency graph still has CgoFiles:\n%s", trimmed)
	}
}

type e2eGameInfoResp struct {
	Name    string `json:"name"`
	Map     string `json:"map"`
	Mode    string `json:"mode"`
	Vers    string `json:"vers"`
	Players struct {
		Cur int `json:"cur"`
		Max int `json:"max"`
	} `json:"players"`
}

func allocFreeDualPort(t *testing.T) int {
	t.Helper()
	for i := 0; i < 32; i++ {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen tcp: %v", err)
		}
		port := ln.Addr().(*net.TCPAddr).Port
		pc, err := net.ListenPacket("udp", fmt.Sprintf("127.0.0.1:%d", port))
		ln.Close()
		if err != nil {
			continue
		}
		pc.Close()
		return port
	}
	t.Fatalf("failed to allocate free TCP+UDP port")
	return 0
}

func queryUDPDiscover(t *testing.T, port int, nonce [4]byte) (mapName, serverName string) {
	t.Helper()
	addr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port}
	conn, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		t.Fatalf("dial udp: %v", err)
	}
	defer conn.Close()

	req := make([]byte, 12)
	req[2] = byte(netmsg.MSG_SERVER_DISCOVER)
	copy(req[8:12], nonce[:])

	var buf [256]byte
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := conn.Write(req); err != nil {
			t.Fatalf("write discover packet: %v", err)
		}
		_ = conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		n, err := conn.Read(buf[:])
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			t.Fatalf("read discover response: %v", err)
		}
		if n < 73 {
			t.Fatalf("short MSG_SERVER_INFO packet: got %d bytes", n)
		}
		if op := netmsg.Op(buf[2]); op != netmsg.MSG_SERVER_INFO {
			t.Fatalf("unexpected reply opcode: got %v, want %v", op, netmsg.MSG_SERVER_INFO)
		}
		if !bytes.Equal(buf[44:48], nonce[:]) {
			t.Fatalf("nonce mismatch: got %x, want %x", buf[44:48], nonce)
		}
		mapEnd := bytes.IndexByte(buf[10:19], 0)
		if mapEnd < 0 {
			mapEnd = 9
		}
		mapName = strings.ToLower(string(buf[10 : 10+mapEnd]))
		srvEnd := bytes.IndexByte(buf[72:n], 0)
		if srvEnd < 0 {
			srvEnd = n - 72
		}
		serverName = string(buf[72 : 72+srvEnd])
		return mapName, serverName
	}
	t.Fatalf("timed out waiting for UDP MSG_SERVER_INFO reply on port %d", port)
	return "", ""
}

func fetchGameInfo(ctx context.Context, client *http.Client, url string) (*e2eGameInfoResp, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}
	var info e2eGameInfoResp
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	return &info, nil
}

func postAPI(t *testing.T, client *http.Client, url, token, payload string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(payload))
	if err != nil {
		t.Fatalf("new request %s: %v", url, err)
	}
	req.Header.Set("X-Token", token)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("post %s: %v", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("post %s status %d: %s", url, resp.StatusCode, string(body))
	}
}

// TestE2EPureGoDedicatedServer builds the dedicated server with CGO_ENABLED=0,
// verifies it has zero dynamic C library dependencies, boots it against real
// Nox game data, and exercises HTTP API, UDP discovery (netstr FIONREAD),
// server commands, map switching, simulation ticks, and clean shutdown.
func TestE2EPureGoDedicatedServer(t *testing.T) {
	noxData := os.Getenv("NOX_DATA")
	if noxData == "" {
		noxData = datapath.FindData()
	}
	if noxData == "" {
		t.Skip("NOX_DATA not set and Nox data directory not found")
	}

	srcDir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("abs dir: %v", err)
	}
	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "opennox-server")
	if runtime.GOOS == "windows" {
		binPath += ".exe"
	}

	// 1. Build dedicated server binaries strictly with CGO_ENABLED=0 GOARCH=386.
	buildCmd := exec.Command("go", "build", "-tags", "server", "-o", binPath, "./cmd/opennox-server")
	buildCmd.Dir = srcDir
	buildCmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOARCH=386")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("CGO_ENABLED=0 cmd/opennox-server build failed: %v\n%s", err, out)
	}

	// Verify cmd/opennox (-tags server, as built by noxbuild) also compiles cleanly with CGO_ENABLED=0.
	altBinPath := filepath.Join(tmpDir, "opennox-server-alt")
	buildCmd2 := exec.Command("go", "build", "-tags", "server", "-o", altBinPath, "./cmd/opennox")
	buildCmd2.Dir = srcDir
	buildCmd2.Env = append(os.Environ(), "CGO_ENABLED=0", "GOARCH=386")
	if out, err := buildCmd2.CombinedOutput(); err != nil {
		t.Fatalf("CGO_ENABLED=0 cmd/opennox -tags server build failed: %v\n%s", err, out)
	}

	// 2. Verify ELF binaries have zero dynamic C library dependencies on Linux.
	if runtime.GOOS == "linux" {
		for _, p := range []string{binPath, altBinPath} {
			ef, err := elf.Open(p)
			if err != nil {
				t.Fatalf("open ELF %s: %v", p, err)
			}
			if ef.Machine != elf.EM_386 {
				ef.Close()
				t.Fatalf("%s: expected EM_386 binary, got %v", p, ef.Machine)
			}
			libs, err := ef.ImportedLibraries()
			ef.Close()
			if err != nil {
				t.Fatalf("inspect ELF imported libraries (%s): %v", p, err)
			}
			if len(libs) != 0 {
				t.Fatalf("%s: expected static pure-Go binary with 0 dynamic libraries, got %v", p, libs)
			}
		}
	}

	// Map loading rewrites nc.obj. Keep the installation intact for other tests.
	dataDir := filepath.Join(tmpDir, "data")
	if err := os.CopyFS(dataDir, os.DirFS(noxData)); err != nil {
		t.Fatalf("copy game data: %v", err)
	}

	// Each mode needs a fresh server because mode switches are restricted.
	cases := []struct{ target, mode string }{
		{"estate", "arena"},
		{"capflag", "ctf"},
		{"flagball", "flagball"},
	}
	for _, tc := range cases {
		t.Run(tc.target, func(t *testing.T) {
			testDedicatedMap(t, binPath, dataDir, tc.target, tc.mode)
		})
	}
}

func testDedicatedMap(t *testing.T, binPath, noxData, target, mode string) {
	tmpDir := t.TempDir()
	// 3. Boot the pure-Go server against real Nox data.
	port := allocFreeDualPort(t)
	cfgPath := filepath.Join(tmpDir, "opennox.yml")
	logDir := filepath.Join(tmpDir, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatalf("mkdir logs: %v", err)
	}
	const apiToken = "e2e-pure-go-token"

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var srvOut bytes.Buffer
	srv := exec.CommandContext(ctx, binPath,
		"-data="+noxData,
		"-config="+cfgPath,
		"-logs="+logDir,
		fmt.Sprintf("-port=%d", port),
		"-autoexec=load estate",
	)
	srv.Dir = tmpDir
	srv.Stdout = &srvOut
	srv.Stderr = &srvOut
	srv.Env = append(os.Environ(),
		"NOX_API_TOKEN="+apiToken,
		"NOX_NET_NAT=false",
		"NOX_XWIS=false",
	)
	if err := srv.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	waitDone := make(chan struct{})
	var waitErr error
	go func() {
		waitErr = srv.Wait()
		close(waitDone)
	}()
	defer func() {
		select {
		case <-waitDone:
			return
		default:
		}
		if srv.Process != nil {
			_ = srv.Process.Signal(syscall.SIGTERM)
			select {
			case <-waitDone:
			case <-time.After(5 * time.Second):
				_ = srv.Process.Kill()
				<-waitDone
			}
		}
	}()

	httpClient := &http.Client{Timeout: 2 * time.Second}
	baseURL := fmt.Sprintf("http://127.0.0.1:%d/api/v0/game", port)

	waitForInfo := func(desc string, pred func(*e2eGameInfoResp) bool) *e2eGameInfoResp {
		t.Helper()
		deadline := time.Now().Add(20 * time.Second)
		var lastInfo *e2eGameInfoResp
		var lastErr error
		for time.Now().Before(deadline) {
			select {
			case <-waitDone:
				t.Fatalf("server exited prematurely while waiting for %s: %v\noutput:\n%s", desc, waitErr, srvOut.String())
			default:
			}
			info, err := fetchGameInfo(ctx, httpClient, baseURL+"/info")
			if err == nil {
				lastInfo = info
				if pred(info) {
					return info
				}
			} else {
				lastErr = err
			}
			time.Sleep(150 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for %s (lastInfo=%+v, lastErr=%v)\noutput:\n%s", desc, lastInfo, lastErr, srvOut.String())
		return nil
	}

	// 4. Verify initial boot + so_beach map load + simulation ticking.
	info := waitForInfo("initial map load", func(info *e2eGameInfoResp) bool {
		return strings.HasPrefix(info.Map, "so_beach") && info.Players.Max > 0
	})
	t.Logf("initial server info: %+v", info)

	// 5. Verify live UDP discovery (exercises netstr pure-Go FIONREAD & legacy packet builder).
	udpMap, udpName := queryUDPDiscover(t, port, [4]byte{0xde, 0xad, 0xbe, 0xef})
	if !strings.HasPrefix(udpMap, "so_beach") {
		t.Fatalf("UDP discover map = %q, want so_beach", udpMap)
	}
	t.Logf("initial UDP discover: map=%q name=%q", udpMap, udpName)

	// 6. Exercise server console command via HTTP API -> verify in both HTTP & UDP.
	postAPI(t, httpClient, baseURL+"/cmd", apiToken, "set name PureGoE2E")
	info = waitForInfo("server name update", func(info *e2eGameInfoResp) bool {
		return info.Name == "PureGoE2E"
	})
	_, udpName = queryUDPDiscover(t, port, [4]byte{0x11, 0x22, 0x33, 0x44})
	if udpName != "PureGoE2E" {
		t.Fatalf("UDP discover name after set = %q, want PureGoE2E", udpName)
	}

	// The reported map can change before the server finishes setting its mode.
	postAPI(t, httpClient, baseURL+"/map", apiToken, target)
	info = waitForInfo(target+" map load", func(info *e2eGameInfoResp) bool {
		return strings.TrimSuffix(info.Map, ".map") == target && (mode == "" || info.Mode == mode)
	})
	udpMap, _ = queryUDPDiscover(t, port, [4]byte{0xca, 0xfe, 0xba, 0xbe})
	if strings.TrimSuffix(udpMap, ".map") != target {
		t.Fatalf("UDP discover map after switch = %q, want %s", udpMap, target)
	}
	t.Logf("after map switch: info=%+v udpMap=%q", info, udpMap)

	// Let the new map tick briefly to exercise frame/AI/update callbacks.
	time.Sleep(500 * time.Millisecond)

	// 8. Clean shutdown via SIGINT and verify no Go panic / fatal error in output.
	if err := srv.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatalf("signal SIGINT: %v", err)
	}
	select {
	case <-waitDone:
		// SIGINT may exit 0 or with signal status depending on signal handler;
		// ensure no runtime panic/fatal occurred.
		outStr := srvOut.String()
		if strings.Contains(outStr, "panic:") || strings.Contains(outStr, "fatal error:") || strings.Contains(outStr, "SIGSEGV") {
			t.Fatalf("server crashed during run/shutdown (%v):\n%s", waitErr, outStr)
		}
		t.Logf("server exited cleanly: err=%v", waitErr)
	case <-time.After(10 * time.Second):
		t.Fatalf("timed out waiting for server shutdown\noutput:\n%s", srvOut.String())
	}
}
