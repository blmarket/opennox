//go:build !server

package opennox

import (
	"image"
	"log/slog"
	"unicode/utf16"

	"github.com/spf13/viper"
	"github.com/tawesoft/golib/v2/dialog"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/client/seat/sdl"
	"github.com/opennox/libs/env"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/render"
	"github.com/opennox/opennox/v1/internal/version"
	"github.com/opennox/opennox/v1/legacy"
)

func sdlNewSeat(log *slog.Logger, title string, sz image.Point) (seat.Seat, error) {
	return sdl.New(log, title, sz)
}

var (
	newSeatSDL      = sdlNewSeat
	newRenderWin    = render.New
	seatIsE2E       = env.IsE2E
	showDialogError = dialog.Error
)

func init() {
	viper.SetDefault(configVideoFiltering, true)
	viper.SetDefault(configVideoStretch, false)
}

func (c *Client) initSeat(sz image.Point) error {
	sst, err := newSeatSDL(c.Log, "OpenNox "+version.ClientVersion(), sz)
	if err != nil {
		return err
	}
	c.Seat = sst
	if seatIsE2E() {
		c.Seat = e2eWrapSeat(c.Seat)
	}
	c.Win, err = newRenderWin(c.Seat)
	if err != nil {
		_ = c.Seat.Close()
		return err
	}

	inp := input.New(c.Log, c.Seat, false, c.Strings().Lang())
	c.Inp = inp

	inp.OnQuit(mainloopStop)
	inp.OnToggleFullScreen(c.Win.ToggleWindowMode)
	inp.OnKeyPress(gameexOnKeyboardPress)
	inp.OnMouseWheel(func(dv int) {
		// mix event handler is triggered only for wheel events
		call_OnLibraryNotice_265(dv)
	})
	inp.OnInputString(func(str string) {
		for _, c := range utf16.Encode([]rune(str)) {
			legacy.NoxInputOnChar(c)
		}
	})

	c.Win.OnViewResize(inp.SetWinSize)
	OnPixBufferResize(inp.SetDrawWinSize)

	c.Win.SetFiltering(viper.GetBool(configVideoFiltering))
	c.Win.SetStretched(viper.GetBool(configVideoStretch))
	sst.SetGamma(getGamma())
	return nil
}

func (c *Client) freeSeat() {
	if c.Seat != nil {
		c.Seat.Close()
		c.Seat = nil
	}
}

func errorMessage(format string, args ...any) {
	showDialogError(format, args...)
}
