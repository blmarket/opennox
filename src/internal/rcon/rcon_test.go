package rcon

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/opennox/libs/console"
)

func writeTempKey(t *testing.T) string {
	t.Helper()
	pk, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	path := filepath.Join(t.TempDir(), "server.pem")
	if err := os.WriteFile(path, encodePEM(pk), 0600); err != nil {
		t.Fatalf("write key: %v", err)
	}
	return path
}

func startTestServer(t *testing.T, exec console.ExecFunc, opts Options) (*Server, <-chan error) {
	t.Helper()
	if opts.KeyPath == "" {
		opts.KeyPath = writeTempKey(t)
	}
	srv, err := New("127.0.0.1:0", exec, opts)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		done <- srv.Serve()
	}()
	return srv, done
}

func dialSSH(t *testing.T, addr, user string, auth []ssh.AuthMethod) (*ssh.Client, error) {
	t.Helper()
	cfg := &ssh.ClientConfig{
		User:            user,
		Auth:            auth,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}
	return ssh.Dial("tcp", addr, cfg)
}

func waitForContains(t *testing.T, mu *sync.Mutex, buf *bytes.Buffer, substr string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		got := buf.String()
		mu.Unlock()
		if strings.Contains(got, substr) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	got := buf.String()
	mu.Unlock()
	t.Fatalf("timed out waiting for %q in output %q", substr, got)
}

func TestCommandDispatchOutputAndShutdown(t *testing.T) {
	cmds := make(chan string, 8)
	var srv *Server
	srv, done := startTestServer(t, func(ctx context.Context, cmd string) bool {
		cmds <- cmd
		srv.Printf(console.ColorGreen, "ran: %s", cmd)
		return true
	}, Options{Pass: "secret"})

	// Rejected password must fail handshake.
	if c, err := dialSSH(t, srv.Addr().String(), "admin", []ssh.AuthMethod{ssh.Password("wrong")}); err == nil {
		_ = c.Close()
		t.Fatalf("expected auth failure for wrong password")
	}

	// Valid password connects and opens a shell.
	client, err := dialSSH(t, srv.Addr().String(), "admin", []ssh.AuthMethod{ssh.Password("secret")})
	if err != nil {
		t.Fatalf("dialSSH: %v", err)
	}
	defer client.Close()

	sess, err := client.NewSession()
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	defer sess.Close()

	stdin, err := sess.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe: %v", err)
	}
	stdout, err := sess.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}

	var outMu sync.Mutex
	var outBuf bytes.Buffer
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		tmp := make([]byte, 256)
		for {
			n, err := stdout.Read(tmp)
			if n > 0 {
				outMu.Lock()
				outBuf.Write(tmp[:n])
				outMu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()

	if err := sess.RequestPty("xterm", 80, 24, ssh.TerminalModes{}); err != nil {
		t.Fatalf("RequestPty: %v", err)
	}
	if err := sess.Shell(); err != nil {
		t.Fatalf("Shell: %v", err)
	}

	waitForContains(t, &outMu, &outBuf, "admin@opennox")

	// Send a command with a typo fixed by backspace.
	if _, err := io.WriteString(stdin, "helpx\b status\r"); err != nil {
		t.Fatalf("write cmd: %v", err)
	}

	select {
	case got := <-cmds:
		if got != "help status" {
			t.Fatalf("unexpected command: got %q, want %q", got, "help status")
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for command dispatch")
	}

	// Verify command output and out-of-band Print forwarding.
	waitForContains(t, &outMu, &outBuf, "\033[0;32mran: help status\033[0m")
	srv.Print(console.ColorRed, "broadcast alert")
	waitForContains(t, &outMu, &outBuf, "\033[0;31mbroadcast alert\033[0m")

	// Recall previous command using Up arrow and execute it again.
	if _, err := io.WriteString(stdin, "\033[A\r"); err != nil {
		t.Fatalf("write history recall: %v", err)
	}
	select {
	case got := <-cmds:
		if got != "help status" {
			t.Fatalf("unexpected recalled command: got %q, want %q", got, "help status")
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for recalled command")
	}

	// Quit shell cleanly.
	if _, err := io.WriteString(stdin, "quit\r"); err != nil {
		t.Fatalf("write quit: %v", err)
	}
	if err := sess.Wait(); err != nil {
		t.Fatalf("sess.Wait: %v", err)
	}
	<-readDone

	// Shutdown stops Serve cleanly.
	if err := srv.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatalf("expected non-nil error from Serve after Close")
		}
		if !strings.Contains(err.Error(), net.ErrClosed.Error()) {
			t.Fatalf("unexpected Serve error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("Serve did not exit after Close")
	}
}

func TestNoAuthAndMissingKeyPath(t *testing.T) {
	if _, err := New("127.0.0.1:0", nil, Options{}); err == nil {
		t.Fatalf("expected error for empty key path")
	}

	cmds := make(chan string, 1)
	srv, done := startTestServer(t, func(ctx context.Context, cmd string) bool {
		cmds <- cmd
		return true
	}, Options{})
	defer func() {
		_ = srv.Close()
		<-done
	}()

	client, err := dialSSH(t, srv.Addr().String(), "guest", nil)
	if err != nil {
		t.Fatalf("dialSSH without auth: %v", err)
	}
	defer client.Close()

	sess, err := client.NewSession()
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	defer sess.Close()

	stdin, err := sess.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe: %v", err)
	}
	if err := sess.Shell(); err != nil {
		t.Fatalf("Shell: %v", err)
	}
	if _, err := io.WriteString(stdin, "ping\rq\r"); err != nil {
		t.Fatalf("write: %v", err)
	}
	select {
	case got := <-cmds:
		if got != "ping" {
			t.Fatalf("got %q, want %q", got, "ping")
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for command")
	}
	if err := sess.Wait(); err != nil {
		t.Fatalf("sess.Wait: %v", err)
	}
}

func TestInvalidKeyFile(t *testing.T) {
	badKey := filepath.Join(t.TempDir(), "bad.pem")
	if err := os.WriteFile(badKey, []byte("not a pem"), 0600); err != nil {
		t.Fatalf("write bad key: %v", err)
	}
	if _, err := New("127.0.0.1:0", nil, Options{KeyPath: badKey}); err == nil {
		t.Fatalf("expected error for invalid PEM key file")
	}
}
