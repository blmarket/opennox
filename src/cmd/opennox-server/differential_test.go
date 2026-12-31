package main

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"reflect"
	"testing"

	"github.com/opennox/opennox/v1"
)

func TestDifferentialServerMainExitDispatch(t *testing.T) {
	origRunServerArgs := runServerArgs
	origExit := osExit
	origStderr := stderr
	origArgs := os.Args
	t.Cleanup(func() {
		runServerArgs = origRunServerArgs
		osExit = origExit
		stderr = origStderr
		os.Args = origArgs
	})

	cases := []struct {
		name       string
		args       []string
		runErr     error
		wantExit   bool
		wantCode   int
		wantStderr string
	}{
		{
			name:     "success",
			args:     []string{"opennox-server", "-port", "18590"},
			runErr:   nil,
			wantExit: false,
		},
		{
			name:     "flag help exits cleanly without osExit",
			args:     []string{"opennox-server", "-h"},
			runErr:   flag.ErrHelp,
			wantExit: false,
		},
		{
			name:     "ErrExit propagates exit code without stderr",
			args:     []string{"opennox-server", "--check"},
			runErr:   opennox.ErrExit(3),
			wantExit: true,
			wantCode: 3,
		},
		{
			name:       "generic error writes stderr and exits 1",
			args:       []string{"opennox-server", "--bad"},
			runErr:     errors.New("bind failed"),
			wantExit:   true,
			wantCode:   1,
			wantStderr: "bind failed\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotArgs []string
			var exitCalled bool
			var exitCode int
			var errBuf bytes.Buffer

			os.Args = tc.args
			stderr = &errBuf
			runServerArgs = func(args []string) error {
				gotArgs = append([]string(nil), args...)
				return tc.runErr
			}
			osExit = func(code int) {
				exitCalled = true
				exitCode = code
			}

			main()

			if !reflect.DeepEqual(gotArgs, tc.args) {
				t.Fatalf("runServerArgs received %v, want %v", gotArgs, tc.args)
			}
			if exitCalled != tc.wantExit || (tc.wantExit && exitCode != tc.wantCode) {
				t.Fatalf("osExit called=%v code=%d, want called=%v code=%d", exitCalled, exitCode, tc.wantExit, tc.wantCode)
			}
			if errBuf.String() != tc.wantStderr {
				t.Fatalf("stderr = %q, want %q", errBuf.String(), tc.wantStderr)
			}
		})
	}
}
