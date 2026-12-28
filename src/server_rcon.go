package opennox

import (
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/log"

	"github.com/opennox/opennox/v1/internal/rcon"
)

const (
	rconDefaultHost = "127.0.0.1:18522"
)

var rconLog = log.New("rcon")

type RconOptions = rcon.Options
type RemoteConsole = rcon.Server

func NewRemoteConsole(host string, exec console.ExecFunc, opts RconOptions) (*RemoteConsole, error) {
	if opts.KeyPath == "" {
		opts.KeyPath = datapath.Data("server.pem")
	}
	return rcon.New(host, exec, opts)
}
