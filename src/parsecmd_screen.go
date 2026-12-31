package opennox

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"sync/atomic"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
)

func init() {
	noxConsole.Register(&console.Command{
		Token:  "image",
		HelpID: "imagehelp",
		Flags:  console.ClientServer,
		Func:   cmdScreenshot,
	})
}

func cmdScreenshot(ctx context.Context, c *console.Console, tokens []string) bool {
	makeScreenshot()
	return true
}

var (
	screenshotSeq     uint32
	screenshotCapture = func(ctx context.Context) (image.Image, error) {
		return noxClient.Screenshot(ctx)
	}
	screenshotOpenFile = func(name string) (io.WriteCloser, error) {
		return os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	}
)

func makeScreenshot() {
	// Screenshot will wait for the next clean frame, so must run in a goroutine
	go func() {
		log := noxClient.Log
		img, err := screenshotCapture(context.Background())
		if err != nil {
			log.Error("cannot take screenshot", "err", err)
			return
		}
		base := datapath.Data("nox")
		var w io.WriteCloser
		for {
			i := atomic.AddUint32(&screenshotSeq, 1)
			f, err := screenshotOpenFile(fmt.Sprintf("%s%d.png", base, i))
			if os.IsExist(err) {
				continue
			} else if err != nil {
				log.Error("cannot save screenshot", "err", err)
				return
			}
			w = f
			break
		}
		defer w.Close()
		err = png.Encode(w, img)
		if err != nil {
			log.Error("cannot encode screenshot", "err", err)
			return
		}
		err = w.Close()
		if err != nil {
			log.Error("cannot save screenshot", "err", err)
			return
		}
	}()
}
