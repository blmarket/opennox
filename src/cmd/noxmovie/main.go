package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"log/slog"
	"os"

	"github.com/opennox/libs/client/seat/sdl"

	"github.com/opennox/opennox/v1/client/audio/ail"
	"github.com/opennox/opennox/v1/client/noxmovie"
	"github.com/opennox/opennox/v1/internal/alloc/handles"
)

var (
	fMovie = flag.String("i", "intro.vqa", "movie file to open")

	flagParse      = flag.Parse
	osExit         = os.Exit
	stderr         io.Writer = os.Stderr
	handlesInit    = handles.Init
	handlesRelease = handles.Release
	sdlNew         = sdl.New
	winClose       = (*sdl.Window).Close
	ailStartup     = ail.Startup
	ailWaveOutOpen = ail.WaveOutOpen
	ailLastError   = ail.LastError
	ailShutdown    = ail.Shutdown
	newPlayer      = noxmovie.NewPlayer
	playerClose    = (*noxmovie.MoviePlayer).Close
	playerStart    = (*noxmovie.MoviePlayer).Start
	playerPlay     = (*noxmovie.MoviePlayer).Play
)

func main() {
	flagParse()
	if err := run(*fMovie); err != nil {
		fmt.Fprintln(stderr, err)
		osExit(1)
	}
}

func run(fname string) error {
	// Handles needed for communication with C (currently used by audio backend).
	// TODO: move them to engine instead
	handlesInit()
	defer handlesRelease()

	// Initialize SDL window.
	sz := image.Pt(640, 480)
	win, err := sdlNew(slog.Default(), "Nox Movie Player", sz)
	if err != nil {
		return err
	}
	defer winClose(win)

	// Initialize audio.
	ailStartup()

	drv := ailWaveOutOpen()
	if e := ailLastError(); e != "" {
		return errors.New(e)
	}

	plr, err := newPlayer(fname, win, drv)
	if err != nil {
		return err
	}

	defer playerClose(plr)

	playerStart(plr)
	playerPlay(plr)

	plr2, err := newPlayer(fname, win, drv)
	if err != nil {
		return err
	}

	defer playerClose(plr2)

	playerStart(plr2)
	playerPlay(plr2)

	ailShutdown()
	return nil
}
