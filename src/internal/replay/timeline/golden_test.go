package timeline

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	codec "github.com/opennox/opennox/v1/internal/replay"
)

var classNames = map[int]string{0: "warrior", 1: "wizard", 2: "conjurer"}

// TestGoldenRecordingInventory decodes every completed recording without
// running it and reports which replay transitions and packet families the
// corpus exercises. It never executes recorded commands.
func TestGoldenRecordingInventory(t *testing.T) {
	files := Recordings(t)
	if len(files) == 0 {
		t.Skip("no completed recordings")
	}
	total := map[netmsg.Op]int{}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		tl := Decode(data)
		name := filepath.Base(path)
		if tl.Err != nil {
			t.Errorf("%s: %v after %d entries", name, tl.Err, len(tl.Entries))
			continue
		}
		s := tl.Summarize()
		mode := "multiplayer"
		if tl.Solo {
			mode = "solo"
			if tl.Session.Slot != "" {
				mode += " campaign"
			} else {
				mode += " quest/character"
			}
			if tl.Session.Fresh {
				mode += " fresh"
			} else {
				mode += " restored"
			}
		}
		var ops []string
		for op, n := range s.Ops {
			ops = append(ops, fmt.Sprintf("%s=%d", OpName(op), n))
		}
		sort.Strings(ops)
		type kv struct {
			op netmsg.Op
			n  int
		}
		var pk []kv
		for op, n := range s.Packets {
			pk = append(pk, kv{op, n})
			total[op] += n
		}
		sort.Slice(pk, func(i, j int) bool { return pk[i].n > pk[j].n || pk[i].n == pk[j].n && pk[i].op < pk[j].op })
		var packets []string
		for _, p := range pk {
			packets = append(packets, fmt.Sprintf("%v=%d", p.op, p.n))
		}
		var maps []string
		for _, e := range tl.Entries {
			if e.Op == codec.OpInit {
				maps = append(maps, strings.TrimRight(e.MapName, "\x00"))
			}
		}
		t.Logf("%s: %s %s, %d entries, %d frames (%d idle), %d batches (%d paused, %d repeated paused, max %d per frame), %d checkpoints, maps %v, %d loads, %d saves, %d console, %d quest shutdowns, slots %v",
			name, mode, classNames[tl.Class()], s.Entries, s.Frames, s.IdleFrames, s.Batches, s.PausedBatches, s.RepeatedPaused, s.MaxBatchesPerFrame,
			s.Checkpoints, maps, s.Loads, s.Saves, s.Consoles, s.QuestShutdowns, s.Slots)
		t.Logf("%s: ops %s", name, strings.Join(ops, " "))
		t.Logf("%s: packets %s; %d payload bytes, %d unparsed bytes in %d messages", name, strings.Join(packets, " "), s.PacketBytes, s.UnparsedBytes, s.UnparsedMessages)
		var ctl []string
		for c, n := range s.Controls {
			ctl = append(ctl, fmt.Sprintf("%v=%d", c, n))
		}
		sort.Strings(ctl)
		t.Logf("%s: controls %s; %d malformed inputs", name, strings.Join(ctl, " "), s.BadInputs)
	}
	var all []string
	for op, n := range total {
		all = append(all, fmt.Sprintf("%v=%d", op, n))
	}
	sort.Strings(all)
	t.Logf("corpus: %d recordings; packets %s", len(files), strings.Join(all, " "))
}
