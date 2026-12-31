package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/opennox/opennox/v1"
)

var (
	runServerArgs           = opennox.RunServerArgs
	osExit                  = os.Exit
	stderr        io.Writer = os.Stderr
)

func main() {
	if err := runServerArgs(os.Args); err != nil && err != flag.ErrHelp {
		if code, ok := err.(opennox.ErrExit); ok {
			osExit(int(code))
		} else {
			fmt.Fprintln(stderr, err)
			osExit(1)
		}
	}
}
