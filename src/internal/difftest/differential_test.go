package difftest

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func runSubT(fn func(*testing.T)) bool {
	ft := &testing.T{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn(ft)
	}()
	<-done
	return ft.Failed()
}

type failWriteCloser struct {
	writeErr error
	closeErr error
}

func (f failWriteCloser) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	return len(p), nil
}

func (f failWriteCloser) Close() error {
	return f.closeErr
}

func TestDifferentialCompare(t *testing.T) {
	var cleanups int
	setup := func(t *testing.T) []int {
		s := []int{1, 2, 3}
		t.Cleanup(func() { cleanups++ })
		return s
	}
	sumRef := func(s []int) int {
		total := 0
		for _, v := range s {
			total += v
		}
		return total
	}
	sumCand := func(s []int) int {
		return s[0] + s[1] + s[2]
	}
	Compare(t, setup, sumRef, sumCand)
	require.Equal(t, 2, cleanups)

	// Subtest skip path when reference or candidate skips.
	t.Run("skip_reference", func(t *testing.T) {
		Compare(t,
			func(t *testing.T) int {
				t.Skip("skip reference")
				return 0
			},
			func(v int) int { return v },
			func(v int) int { return v },
		)
	})
	t.Run("skip_candidate", func(t *testing.T) {
		calls := 0
		Compare(t,
			func(t *testing.T) int {
				calls++
				if calls == 2 {
					t.Skip("skip candidate")
				}
				return calls
			},
			func(v int) int { return v },
			func(v int) int { return v },
		)
	})
}

func TestDifferentialGolden(t *testing.T) {
	type payload struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	path := filepath.Join(t.TempDir(), "golden.json")
	want := "{\n  \"name\": \"opennox\",\n  \"count\": 7\n}\n"
	require.NoError(t, os.WriteFile(path, []byte(want), 0644))
	Golden(t, path, payload{Name: "opennox", Count: 7})
}

func TestDifferentialOriginal(t *testing.T) {
	dir := t.TempDir()
	rec := filepath.Join(dir, "ref.txt")
	require.NoError(t, os.WriteFile(rec, []byte("a = 1\nb = 2\n"), 0644))

	t.Run("default_match", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "")
		Original(t, "drv", rec, map[string]string{"b": "2", "a": "1"})
	})

	t.Run("empty_cases", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "")
		require.True(t, runSubT(func(ft *testing.T) {
			Original(ft, "drv", rec, nil)
		}))
	})

	t.Run("unknown_mode", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "invalid")
		require.True(t, runSubT(func(ft *testing.T) {
			Original(ft, "drv", rec, map[string]string{"a": "1"})
		}))
	})

	t.Run("missing_recording", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "")
		require.True(t, runSubT(func(ft *testing.T) {
			Original(ft, "drv", filepath.Join(dir, "missing.txt"), map[string]string{"a": "1"})
		}))
	})

	t.Run("recording_count_mismatch", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "")
		require.True(t, runSubT(func(ft *testing.T) {
			Original(ft, "drv", rec, map[string]string{"a": "1"})
		}))
	})

	t.Run("recording_key_mismatch", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "")
		badRec := filepath.Join(dir, "badkey.txt")
		require.NoError(t, os.WriteFile(badRec, []byte("x = 1\nb = 2\n"), 0644))
		require.True(t, runSubT(func(ft *testing.T) {
			Original(ft, "drv", badRec, map[string]string{"a": "1", "b": "2"})
		}))
	})

	t.Run("value_mismatch", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "")
		require.True(t, runSubT(func(ft *testing.T) {
			Original(ft, "drv", rec, map[string]string{"a": "1", "b": "999"})
		}))
	})

	hookCmd := func(t *testing.T, script string) {
		t.Helper()
		orig := originalCommand
		t.Cleanup(func() { originalCommand = orig })
		originalCommand = func(name string, arg ...string) *exec.Cmd {
			return exec.Command("/bin/sh", "-c", script)
		}
	}

	t.Run("live_driver_error", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "live")
		hookCmd(t, "exit 1")
		require.True(t, runSubT(func(ft *testing.T) {
			Original(ft, "drv", rec, map[string]string{"a": "1", "b": "2"})
		}))
	})

	t.Run("live_wrong_line_count", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "live")
		hookCmd(t, "printf '1\\n'")
		require.True(t, runSubT(func(ft *testing.T) {
			Original(ft, "drv", rec, map[string]string{"a": "1", "b": "2"})
		}))
	})

	t.Run("live_differs_from_recording", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "live")
		hookCmd(t, "printf '1\\n99\\n'")
		require.True(t, runSubT(func(ft *testing.T) {
			Original(ft, "drv", rec, map[string]string{"a": "1", "b": "99"})
		}))
	})

	t.Run("record_creates_and_verifies", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "record")
		hookCmd(t, "printf '10\\n20\\n'")
		newRec := filepath.Join(dir, "recorded.txt")
		Original(t, "drv", newRec, map[string]string{"a": "10", "b": "20"})
		data, err := os.ReadFile(newRec)
		require.NoError(t, err)
		require.Equal(t, "a = 10\nb = 20\n", string(data))

		// Recording again over existing file fails because of O_EXCL.
		require.True(t, runSubT(func(ft *testing.T) {
			Original(ft, "drv", newRec, map[string]string{"a": "10", "b": "20"})
		}))
	})

	t.Run("record_write_and_close_error", func(t *testing.T) {
		t.Setenv("NOX_DIFF_ORIGINAL", "record")
		hookCmd(t, "printf '1\\n'")
		origOpen := openOriginalFile
		t.Cleanup(func() { openOriginalFile = origOpen })
		openOriginalFile = func(name string) (io.WriteCloser, error) {
			return failWriteCloser{writeErr: errors.New("disk full"), closeErr: errors.New("close failed")}, nil
		}
		require.True(t, runSubT(func(ft *testing.T) {
			Original(ft, "drv", filepath.Join(dir, "err.txt"), map[string]string{"a": "1"})
		}))
	})
}
