package netlist

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/common"

	"github.com/opennox/opennox/v1/common/ntype"
)

func TestDifferentialListLifecycleAndReset(t *testing.T) {
	s := New()
	s.Init()

	// Verify Init allocates Kind1 and Kind2 for all players, and Kind0 only for hostIndex.
	for i := ntype.PlayerInd(0); i < common.MaxPlayers; i++ {
		if i == hostIndex {
			if s.ByInd(i, Kind0) == nil {
				t.Fatalf("Kind0 for hostIndex (%d) is nil", hostIndex)
			}
		} else if s.ByInd(i, Kind0) != nil {
			t.Fatalf("Kind0 for non-host %d should be nil", i)
		}
		if s.ByInd(i, Kind1) == nil || s.ByInd(i, Kind2) == nil {
			t.Fatalf("Kind1/Kind2 for player %d is nil", i)
		}
	}

	// Nil MsgList methods are safe.
	nilList := s.ByInd(0, Kind0)
	if nilList.Count() != 0 || nilList.Size() != 0 || nilList.Get() != nil {
		t.Fatalf("nil MsgList returned non-zero values")
	}

	// Queue items across Kind0 (host), Kind1, and Kind2, then test ResetAllInd and ResetAll.
	if !s.AddToMsgListCli(hostIndex, Kind0, []byte("host0")) {
		t.Fatalf("AddToMsgListCli Kind0 failed")
	}
	if !s.AddToMsgListCli(0, Kind1, []byte("p0k1")) {
		t.Fatalf("AddToMsgListCli Kind1 failed")
	}
	if !s.AddToMsgListSrv(0, []byte("p0k2"), nil) {
		t.Fatalf("AddToMsgListSrv failed")
	}

	// ResetAllInd resets Kind0 (including skipping nil non-host lists) without touching Kind1/Kind2.
	s.ResetAllInd(Kind0)
	if s.ByInd(hostIndex, Kind0).Count() != 0 {
		t.Fatalf("Kind0 not reset")
	}
	if s.ByInd(0, Kind1).Count() != 1 || s.ByInd(0, Kind2).Count() != 1 {
		t.Fatalf("ResetAllInd(Kind0) affected Kind1/Kind2")
	}

	// ResetAll clears everything across all players.
	s.ResetAll()
	if s.ByInd(0, Kind1).Count() != 0 || s.ByInd(0, Kind2).Count() != 0 {
		t.Fatalf("ResetAll did not clear lists")
	}
	if s.buffersList[0][0].cur != 0 || s.buffersList[2][0].cur != 0 {
		t.Fatalf("ResetAll did not reset buffer cursors")
	}

	// Free clears all MsgList pointers.
	s.Free()
	for i := ntype.PlayerInd(0); i < common.MaxPlayers; i++ {
		for k := Kind0; k <= Kind2; k++ {
			if s.ByInd(i, k) != nil {
				t.Fatalf("ByInd(%d, %d) not nil after Free", i, k)
			}
		}
	}
}

func TestDifferentialClientQueuesAndCopyHandlers(t *testing.T) {
	s := New()
	s.Init()
	t.Cleanup(s.Free)

	const p = ntype.PlayerInd(1)

	// Empty buffer is a no-op returning true for AddToMsgListCli and ClientSend0.
	if !s.AddToMsgListCli(p, Kind1, nil) {
		t.Fatalf("AddToMsgListCli(nil) = false")
	}
	if !s.ClientSend0(p, Kind1, nil, 0) {
		t.Fatalf("ClientSend0(nil) = false")
	}
	if out := s.allocBufferRaw(p, Kind0, nil); out != nil {
		t.Fatalf("allocBufferRaw(nil) = %v, want nil", out)
	}

	// Kind1 size check in checkSizesA accounts for Kind2 size as well.
	big := bytes.Repeat([]byte{'A'}, 1500)
	if !s.AddToMsgListSrv(p, big, nil) {
		t.Fatalf("AddToMsgListSrv(1500) failed")
	}
	if s.AddToMsgListCli(p, Kind1, bytes.Repeat([]byte{'B'}, 600)) {
		t.Fatalf("Kind1 accepted 600 bytes when Kind2 already holds 1500 (1500+600 > 2048)")
	}
	// Kind0 (hostIndex) checkSizesA else branch: rejects > bufSize.
	if s.AddToMsgListCli(hostIndex, Kind0, bytes.Repeat([]byte{'C'}, bufSize+1)) {
		t.Fatalf("Kind0 accepted > bufSize")
	}

	// Reset Kind2 so Kind1 has full capacity.
	s.InitByInd(p)

	// ClientSend0 respects sz2 reservation.
	if s.ClientSend0(p, Kind1, bytes.Repeat([]byte{'D'}, 1000), 1100) {
		t.Fatalf("ClientSend0 accepted 1000 + 1100 > 2048")
	}
	if !s.ClientSend0(p, Kind1, []byte("hello"), 100) {
		t.Fatalf("ClientSend0(hello) failed")
	}
	if !s.AddToMsgListCli(p, Kind1, []byte("-world")) {
		t.Fatalf("AddToMsgListCli(-world) failed")
	}

	// CopyPacketsA concatenates queued packets in FIFO order.
	gotA := s.CopyPacketsA(p, Kind1)
	if string(gotA) != "hello-world" {
		t.Fatalf("CopyPacketsA = %q, want %q", gotA, "hello-world")
	}

	// Bump-allocator exhaustion without ResetByInd: MsgList.Size() == 0 so checkSizesA/B pass,
	// but allocBuffer returns nil because buffersList[Kind1+1][p].cur is near bufSize.
	s.ResetByInd(p, Kind1)
	chunk := bytes.Repeat([]byte{'Z'}, 1200)
	if !s.AddToMsgListCli(p, Kind1, chunk) {
		t.Fatalf("first 1200-byte add failed")
	}
	_ = s.CopyPacketsA(p, Kind1) // empties MsgList without resetting cur (cur == 1200)
	if s.AddToMsgListCli(p, Kind1, chunk) {
		t.Fatalf("AddToMsgListCli should fail when bump buffer is exhausted")
	}
	if s.ClientSend0(p, Kind1, chunk, 0) {
		t.Fatalf("ClientSend0 should fail when bump buffer is exhausted")
	}

	// HandlePacketsA delivers concatenated bytes and resets the list & cursor.
	s.ResetByInd(p, Kind1)
	if !s.AddToMsgListCli(p, Kind1, []byte("one")) || !s.AddToMsgListCli(p, Kind1, []byte("two")) {
		t.Fatalf("queueing for HandlePacketsA failed")
	}
	var handled []byte
	s.HandlePacketsA(p, Kind1, func(data []byte) {
		handled = append([]byte(nil), data...)
	})
	if string(handled) != "onetwo" {
		t.Fatalf("HandlePacketsA got %q, want %q", handled, "onetwo")
	}
	if s.buffersList[Kind1+1][p].cur != 0 || s.ByInd(p, Kind1).Count() != 0 {
		t.Fatalf("HandlePacketsA did not reset list and buffer cursor")
	}

	// Overflow guard branches in CopyPacketsA, HandlePacketsA, and CopyPacketsB.
	p1 := bytes.Repeat([]byte{'1'}, 1500)
	p2 := bytes.Repeat([]byte{'2'}, 1000)

	l1 := s.ByInd(p, Kind1)
	l1.add(p1, true)
	l1.add(p2, true)
	if out := s.CopyPacketsA(p, Kind1); !bytes.Equal(out, p1) {
		t.Fatalf("CopyPacketsA overflow returned len=%d, want %d", len(out), len(p1))
	}

	s.ResetByInd(p, Kind1)
	l1.add(p1, true)
	l1.add(p2, true)
	var hOut []byte
	s.HandlePacketsA(p, Kind1, func(data []byte) {
		hOut = append([]byte(nil), data...)
	})
	if !bytes.Equal(hOut, p1) {
		t.Fatalf("HandlePacketsA overflow returned len=%d, want %d", len(hOut), len(p1))
	}

	// CopyPacketsB puts back the packet that did not fit so the next call returns it.
	s.InitByInd(p)
	l2 := s.ByInd(p, Kind2)
	l2.add(p1, true)
	l2.add(p2, true)
	first := s.CopyPacketsB(p)
	if !bytes.Equal(first, p1) {
		t.Fatalf("CopyPacketsB first = len %d, want %d", len(first), len(p1))
	}
	second := s.CopyPacketsB(p)
	if !bytes.Equal(second, p2) {
		t.Fatalf("CopyPacketsB second (put-back) = len %d, want %d", len(second), len(p2))
	}
	if third := s.CopyPacketsB(p); len(third) != 0 {
		t.Fatalf("CopyPacketsB third = len %d, want 0", len(third))
	}
}

func TestDifferentialServerQueueFlushAndRetry(t *testing.T) {
	s := New()
	s.Init()
	t.Cleanup(s.Free)

	const p = ntype.PlayerInd(2)

	// Empty payload returns true without touching list.
	if !s.AddToMsgListSrv(p, nil, nil) {
		t.Fatalf("AddToMsgListSrv(nil) = false")
	}

	// Queue two header packets (len1 <= len2 so p.buf[len1:len2] is valid), then fill close to bufSize.
	hdr1 := []byte{0x01, 0x02, 0x03, 0x04}
	hdr2 := []byte{0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17}
	body := bytes.Repeat([]byte{'M'}, 2000)

	if !s.AddToMsgListSrv(p, hdr1, nil) || !s.AddToMsgListSrv(p, hdr2, nil) || !s.AddToMsgListSrv(p, body, nil) {
		t.Fatalf("initial AddToMsgListSrv calls failed")
	}

	// Adding 100 bytes exceeds bufSize -> invokes flush, re-queues headers, retries and succeeds.
	flushed := 0
	var flushedBytes []byte
	flushFn := func(ind ntype.PlayerInd) {
		flushed++
		flushedBytes = s.CopyPacketsB(ind)
		s.InitByInd(ind)
	}
	nextMsg := bytes.Repeat([]byte{'N'}, 100)
	if !s.AddToMsgListSrv(p, nextMsg, flushFn) {
		t.Fatalf("AddToMsgListSrv flush+retry failed")
	}
	if flushed != 1 || len(flushedBytes) != len(hdr1)+len(hdr2)+len(body) {
		t.Fatalf("unexpected flush result: count=%d len=%d", flushed, len(flushedBytes))
	}
	// Verify post-flush Kind2 contains the re-queued headers + nextMsg.
	l := s.ByInd(p, Kind2)
	if l.Count() != 3 {
		t.Fatalf("expected 3 items after flush+retry, got %d", l.Count())
	}

	// Adding a payload larger than remaining space even after flush (len1+len2+len(huge) > bufSize) returns false.
	huge := bytes.Repeat([]byte{'H'}, bufSize)
	if s.AddToMsgListSrv(p, huge, flushFn) {
		t.Fatalf("AddToMsgListSrv(bufSize) should return false when retry allocation fails")
	}
	if flushed != 2 {
		t.Fatalf("expected flush count 2, got %d", flushed)
	}
}

func TestDifferentialMsgListOperations(t *testing.T) {
	l := newMsgList()

	// FindAndFreeBuf on empty list is a safe no-op.
	a := []byte("aaa")
	b := []byte("bbb")
	c := []byte("ccc")
	missing := []byte("zzz")
	l.FindAndFreeBuf(a)

	// Prepend onto empty list (appnd=false, l.first == nil) and onto non-empty list (l.first != nil).
	l.add(b, false) // [b]
	l.add(a, false) // [a, b]
	l.add(c, true)  // [a, b, c]
	if l.Count() != 3 || l.Size() != 9 {
		t.Fatalf("unexpected list stats: count=%d size=%d", l.Count(), l.Size())
	}

	// Each with nil callback is a no-op; non-nil iterates and supports early break.
	l.Each(nil)
	var seen []string
	l.Each(func(buf []byte) bool {
		seen = append(seen, string(buf))
		return false
	})
	if len(seen) != 3 || seen[0] != "aaa" || seen[1] != "bbb" || seen[2] != "ccc" {
		t.Fatalf("Each full iteration = %v, want [aaa bbb ccc]", seen)
	}
	seen = nil
	l.Each(func(buf []byte) bool {
		seen = append(seen, string(buf))
		return true
	})
	if len(seen) != 1 || seen[0] != "aaa" {
		t.Fatalf("Each early break = %v, want [aaa]", seen)
	}

	// FindAndFreeBuf: missing item leaves list unchanged.
	l.FindAndFreeBuf(missing)
	if l.Count() != 3 {
		t.Fatalf("FindAndFreeBuf(missing) mutated count to %d", l.Count())
	}
	// Remove middle (prev != nil, next != nil): [a, b, c] -> [a, c].
	l.FindAndFreeBuf(b)
	if l.Count() != 2 || l.Size() != 6 {
		t.Fatalf("after removing middle: count=%d size=%d", l.Count(), l.Size())
	}
	// Remove last (prev != nil, next == nil): [a, c] -> [a].
	l.FindAndFreeBuf(c)
	if l.Count() != 1 || l.first != l.last {
		t.Fatalf("after removing last: count=%d", l.Count())
	}
	// Add back c, then remove first (prev == nil, next != nil): [a, c] -> [c].
	l.add(c, true)
	l.FindAndFreeBuf(a)
	if l.Count() != 1 || string(l.first.buf) != "ccc" {
		t.Fatalf("after removing first: count=%d first=%q", l.Count(), l.first.buf)
	}
	// Remove sole remaining item (prev == nil, next == nil): [c] -> [].
	l.FindAndFreeBuf(c)
	if l.Count() != 0 || l.Size() != 0 || l.first != nil || l.last != nil {
		t.Fatalf("after removing sole item: count=%d size=%d", l.Count(), l.Size())
	}

	// Verify Get() unlinks prev.next when first.prev is non-nil (defensive unlink path).
	sentinel := &netListItem{buf: []byte("sentinel")}
	n1 := &netListItem{buf: []byte("n1"), prev: sentinel}
	n2 := &netListItem{buf: []byte("n2"), prev: n1}
	sentinel.next = n1
	n1.next = n2
	l2 := &MsgList{first: n1, last: n2, count: 2, size: 4}
	if got := l2.Get(); string(got) != "n1" {
		t.Fatalf("Get() = %q, want %q", got, "n1")
	}
	if sentinel.next != n2 || n2.prev != sentinel || l2.Count() != 1 {
		t.Fatalf("Get() did not relink prev/next pointers properly")
	}
}
