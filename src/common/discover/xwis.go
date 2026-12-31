package discover

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"net/netip"
	"time"

	"github.com/opennox/lobby"
	"github.com/opennox/xwis"
)

type xwisGame interface {
	Update(ctx context.Context, info xwis.GameInfo) error
}

type xwisClient interface {
	Close() error
	ListRooms(ctx context.Context) ([]xwis.Room, error)
	RegisterGame(ctx context.Context, info xwis.GameInfo) (xwisGame, error)
}

type xwisClientAdapter struct {
	*xwis.Client
}

func (c xwisClientAdapter) RegisterGame(ctx context.Context, info xwis.GameInfo) (xwisGame, error) {
	return c.Client.RegisterGame(ctx, info)
}

var (
	xwisAddress   = xwis.DefaultAddress
	newXWISClient = func(ctx context.Context, login, pass string) (xwisClient, error) {
		cli, err := xwis.NewClientWithAddress(ctx, xwisAddress, login, pass)
		if err != nil {
			return nil, err
		}
		return xwisClientAdapter{cli}, nil
	}
)

func init() {
	xwisRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	xwisName := fmt.Sprintf("jack%06x", xwisRand.Intn(0x1000000))
	const backend = "xwis"
	RegisterFallback("xwis", func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
		log.Info("using name", "user", xwisName)
		cli, err := newXWISClient(ctx, xwisName, xwisName)
		if err != nil {
			return err
		}
		defer cli.Close()

		rooms, err := cli.ListRooms(ctx)
		if err != nil {
			return err
		}

		for _, r := range rooms {
			if r.Game == nil {
				continue
			}
			log := log.With("addr", r.Game.Addr, "name", r.Game.Name)
			ip, err := netip.ParseAddr(r.Game.Addr)
			if err != nil {
				log.Warn("cannot parse", "err", err)
				continue
			}
			log.Info("result")
			select {
			case <-ctx.Done():
				return ctx.Err()
			case out <- Server{
				IP:       ip,
				Source:   backend,
				Priority: priorityXWIS,
				NoPing:   true,
				Game:     *lobby.GameFromXWIS(r.Game),
			}:
			}
		}
		return nil
	})
}
