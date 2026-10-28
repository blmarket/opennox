package legacy

import (
	"os"
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/gcov"
)

func TestMain(m *testing.M) {
	code := m.Run()
	// For scripts/gcov-unit.sh in the nox repository: Go exits without running the C exit handlers.
	gcov.Dump()
	os.Exit(code)
}
