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

func TestDifferentialMainExitDispatch(t *testing.T) {
	origRunArgs := runArgs
	origExit := osExit
	origStderr := stderr
	origArgs := os.Args
	t.Cleanup(func() {
		runArgs = origRunArgs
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
			args:     []string{"opennox", "-window"},
			runErr:   nil,
			wantExit: false,
		},
		{
			name:     "flag help exits cleanly without osExit",
			args:     []string{"opennox", "-h"},
			runErr:   flag.ErrHelp,
			wantExit: false,
		},
		{
			name:     "ErrExit propagates exit code without stderr",
			args:     []string{"opennox", "--version"},
			runErr:   opennox.ErrExit(7),
			wantExit: true,
			wantCode: 7,
		},
		{
			name:       "generic error writes stderr and exits 1",
			args:       []string{"opennox", "--bad"},
			runErr:     errors.New("startup failed"),
			wantExit:   true,
			wantCode:   1,
			wantStderr: "startup failed\n",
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
			runArgs = func(args []string) error {
				gotArgs = append([]string(nil), args...)
				return tc.runErr
			}
			osExit = func(code int) {
				exitCalled = true
				exitCode = code
			}

			main()

			if !reflect.DeepEqual(gotArgs, tc.args) {
				t.Fatalf("runArgs received %v, want %v", gotArgs, tc.args)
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
