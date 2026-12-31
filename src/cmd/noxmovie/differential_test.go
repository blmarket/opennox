package main

import (
	"bytes"
	"errors"
	"image"
	"log/slog"
	"reflect"
	"testing"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/client/seat/sdl"

	"github.com/opennox/opennox/v1/client/audio/ail"
	"github.com/opennox/opennox/v1/client/noxmovie"
)

func saveAndRestoreHooks(t *testing.T) {
	t.Helper()
	origMovie := *fMovie
	origFlagParse := flagParse
	origExit := osExit
	origStderr := stderr
	origHandlesInit := handlesInit
	origHandlesRelease := handlesRelease
	origSDLNew := sdlNew
	origWinClose := winClose
	origAILStartup := ailStartup
	origAILWaveOutOpen := ailWaveOutOpen
	origAILLastError := ailLastError
	origAILShutdown := ailShutdown
	origNewPlayer := newPlayer
	origPlayerClose := playerClose
	origPlayerStart := playerStart
	origPlayerPlay := playerPlay
	t.Cleanup(func() {
		*fMovie = origMovie
		flagParse = origFlagParse
		osExit = origExit
		stderr = origStderr
		handlesInit = origHandlesInit
		handlesRelease = origHandlesRelease
		sdlNew = origSDLNew
		winClose = origWinClose
		ailStartup = origAILStartup
		ailWaveOutOpen = origAILWaveOutOpen
		ailLastError = origAILLastError
		ailShutdown = origAILShutdown
		newPlayer = origNewPlayer
		playerClose = origPlayerClose
		playerStart = origPlayerStart
		playerPlay = origPlayerPlay
	})
}

func TestDifferentialMainAndRunSuccess(t *testing.T) {
	saveAndRestoreHooks(t)

	var trace []string
	var errBuf bytes.Buffer
	var exitCalled bool

	fakeWin := &sdl.Window{}
	fakeDrv := ail.Driver(0x42)
	fakeP1 := &noxmovie.MoviePlayer{}
	fakeP2 := &noxmovie.MoviePlayer{}
	playerCount := 0

	*fMovie = "custom.vqa"
	stderr = &errBuf
	flagParse = func() { trace = append(trace, "flagParse") }
	osExit = func(code int) { exitCalled = true }
	handlesInit = func() { trace = append(trace, "handlesInit") }
	handlesRelease = func() { trace = append(trace, "handlesRelease") }
	sdlNew = func(log *slog.Logger, title string, sz image.Point) (*sdl.Window, error) {
		if title != "Nox Movie Player" || sz != image.Pt(640, 480) {
			t.Fatalf("sdlNew args = (%q, %v), want (Nox Movie Player, (640,480))", title, sz)
		}
		trace = append(trace, "sdlNew")
		return fakeWin, nil
	}
	winClose = func(w *sdl.Window) error {
		if w != fakeWin {
			t.Fatalf("winClose received unexpected window pointer")
		}
		trace = append(trace, "winClose")
		return nil
	}
	ailStartup = func() int { trace = append(trace, "ailStartup"); return 1 }
	ailWaveOutOpen = func() ail.Driver {
		trace = append(trace, "ailWaveOutOpen")
		return fakeDrv
	}
	ailLastError = func() string {
		trace = append(trace, "ailLastError")
		return ""
	}
	ailShutdown = func() { trace = append(trace, "ailShutdown") }
	newPlayer = func(fname string, s seat.Seat, drv ail.Driver) (*noxmovie.MoviePlayer, error) {
		if fname != "custom.vqa" || s != fakeWin || drv != fakeDrv {
			t.Fatalf("newPlayer args = (%q, %v, %v)", fname, s, drv)
		}
		playerCount++
		if playerCount == 1 {
			trace = append(trace, "newPlayer1")
			return fakeP1, nil
		}
		trace = append(trace, "newPlayer2")
		return fakeP2, nil
	}
	playerStart = func(p *noxmovie.MoviePlayer) {
		if p == fakeP1 {
			trace = append(trace, "start1")
		} else if p == fakeP2 {
			trace = append(trace, "start2")
		} else {
			t.Fatalf("playerStart received unknown player")
		}
	}
	playerPlay = func(p *noxmovie.MoviePlayer) {
		if p == fakeP1 {
			trace = append(trace, "play1")
		} else if p == fakeP2 {
			trace = append(trace, "play2")
		} else {
			t.Fatalf("playerPlay received unknown player")
		}
	}
	playerClose = func(p *noxmovie.MoviePlayer) {
		if p == fakeP1 {
			trace = append(trace, "close1")
		} else if p == fakeP2 {
			trace = append(trace, "close2")
		} else {
			t.Fatalf("playerClose received unknown player")
		}
	}

	main()

	if exitCalled {
		t.Fatalf("osExit should not be called on success")
	}
	if errBuf.Len() != 0 {
		t.Fatalf("stderr should be empty on success, got %q", errBuf.String())
	}
	wantTrace := []string{
		"flagParse",
		"handlesInit",
		"sdlNew",
		"ailStartup",
		"ailWaveOutOpen",
		"ailLastError",
		"newPlayer1",
		"start1",
		"play1",
		"newPlayer2",
		"start2",
		"play2",
		"ailShutdown",
		"close2",
		"close1",
		"winClose",
		"handlesRelease",
	}
	if !reflect.DeepEqual(trace, wantTrace) {
		t.Fatalf("lifecycle trace mismatch:\ngot:  %v\nwant: %v", trace, wantTrace)
	}
}

func TestDifferentialRunErrorPathsAndMainExit(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(trace *[]string, fakeWin *sdl.Window, fakeP1 *noxmovie.MoviePlayer)
		wantErr    string
		wantTrace  []string
		viaMain    bool
	}{
		{
			name: "sdlNew failure triggers main exit",
			setup: func(trace *[]string, _ *sdl.Window, _ *noxmovie.MoviePlayer) {
				sdlNew = func(*slog.Logger, string, image.Point) (*sdl.Window, error) {
					*trace = append(*trace, "sdlNew")
					return nil, errors.New("no display")
				}
			},
			wantErr:   "no display",
			wantTrace: []string{"flagParse", "handlesInit", "sdlNew", "handlesRelease"},
			viaMain:   true,
		},
		{
			name: "ailLastError failure closes window and releases handles",
			setup: func(trace *[]string, _ *sdl.Window, _ *noxmovie.MoviePlayer) {
				ailLastError = func() string {
					*trace = append(*trace, "ailLastError")
					return "audio init failed"
				}
			},
			wantErr:   "audio init failed",
			wantTrace: []string{"handlesInit", "sdlNew", "ailStartup", "ailWaveOutOpen", "ailLastError", "winClose", "handlesRelease"},
		},
		{
			name: "first newPlayer failure cleans up window and handles",
			setup: func(trace *[]string, _ *sdl.Window, _ *noxmovie.MoviePlayer) {
				newPlayer = func(string, seat.Seat, ail.Driver) (*noxmovie.MoviePlayer, error) {
					*trace = append(*trace, "newPlayer1")
					return nil, errors.New("missing vqa")
				}
			},
			wantErr:   "missing vqa",
			wantTrace: []string{"handlesInit", "sdlNew", "ailStartup", "ailWaveOutOpen", "ailLastError", "newPlayer1", "winClose", "handlesRelease"},
		},
		{
			name: "second newPlayer failure closes first player, window, and handles",
			setup: func(trace *[]string, _ *sdl.Window, fakeP1 *noxmovie.MoviePlayer) {
				calls := 0
				newPlayer = func(string, seat.Seat, ail.Driver) (*noxmovie.MoviePlayer, error) {
					calls++
					if calls == 1 {
						*trace = append(*trace, "newPlayer1")
						return fakeP1, nil
					}
					*trace = append(*trace, "newPlayer2")
					return nil, errors.New("second open failed")
				}
			},
			wantErr:   "second open failed",
			wantTrace: []string{"handlesInit", "sdlNew", "ailStartup", "ailWaveOutOpen", "ailLastError", "newPlayer1", "start1", "play1", "newPlayer2", "close1", "winClose", "handlesRelease"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			saveAndRestoreHooks(t)

			var trace []string
			var errBuf bytes.Buffer
			var exitCode int
			var exitCalled bool
			fakeWin := &sdl.Window{}
			fakeP1 := &noxmovie.MoviePlayer{}

			*fMovie = "intro.vqa"
			stderr = &errBuf
			flagParse = func() { trace = append(trace, "flagParse") }
			osExit = func(code int) {
				exitCalled = true
				exitCode = code
			}
			handlesInit = func() { trace = append(trace, "handlesInit") }
			handlesRelease = func() { trace = append(trace, "handlesRelease") }
			sdlNew = func(*slog.Logger, string, image.Point) (*sdl.Window, error) {
				trace = append(trace, "sdlNew")
				return fakeWin, nil
			}
			winClose = func(*sdl.Window) error {
				trace = append(trace, "winClose")
				return nil
			}
			ailStartup = func() int { trace = append(trace, "ailStartup"); return 1 }
			ailWaveOutOpen = func() ail.Driver {
				trace = append(trace, "ailWaveOutOpen")
				return ail.Driver(1)
			}
			ailLastError = func() string {
				trace = append(trace, "ailLastError")
				return ""
			}
			ailShutdown = func() { trace = append(trace, "ailShutdown") }
			playerStart = func(*noxmovie.MoviePlayer) { trace = append(trace, "start1") }
			playerPlay = func(*noxmovie.MoviePlayer) { trace = append(trace, "play1") }
			playerClose = func(*noxmovie.MoviePlayer) { trace = append(trace, "close1") }

			tc.setup(&trace, fakeWin, fakeP1)

			if tc.viaMain {
				main()
				if !exitCalled || exitCode != 1 {
					t.Fatalf("main() exit=(%v, %d), want (true, 1)", exitCalled, exitCode)
				}
				if errBuf.String() != tc.wantErr+"\n" {
					t.Fatalf("stderr = %q, want %q", errBuf.String(), tc.wantErr+"\n")
				}
			} else {
				err := run("intro.vqa")
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("run() err = %v, want %q", err, tc.wantErr)
				}
			}

			if !reflect.DeepEqual(trace, tc.wantTrace) {
				t.Fatalf("trace mismatch:\ngot:  %v\nwant: %v", trace, tc.wantTrace)
			}
		})
	}
}
