package alloc

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc/handles"
)

func TestDifferentialAllocAndPinned(t *testing.T) {
	// Malloc error paths and normal lifecycle.
	assertPanics(t, "Malloc(0)", func() { Malloc(0) })
	assertPanics(t, "Malloc(oversized)", func() { Malloc(maxAllocBytes + 1) })
	mp, mfree := Malloc(16)
	if sz, ok := PinnedSize(mp); !ok || sz != 16 {
		t.Fatalf("PinnedSize(mp) = (%d, %v), want (16, true)", sz, ok)
	}
	if sz, ok := PinnedSize(nil); ok || sz != 0 {
		t.Fatalf("PinnedSize(nil) = (%d, %v), want (0, false)", sz, ok)
	}

	// New / NewT / Make / CloneSlice / FreeSlice.
	val, valFree := New(uint32(0x12345678))
	if *val != 0x12345678 {
		t.Fatalf("New got %x", *val)
	}
	valFree()
	if sz, ok := PinnedSize(unsafe.Pointer(val)); ok || sz != 0 {
		t.Fatalf("expected freed pointer unknown, got (%d, %v)", sz, ok)
	}

	assertPanics(t, "Make negative", func() { Make([]byte{1, 2}, -1) })
	cloned, _ := CloneSlice([]uint16{10, 20, 30})
	if len(cloned) != 3 || cloned[0] != 10 || cloned[2] != 30 {
		t.Fatalf("CloneSlice got %v", cloned)
	}
	FreeSlice(cloned)

	// Calloc error paths and normal lifecycle.
	assertPanics(t, "Calloc(0, 4)", func() { Calloc(0, 4) })
	assertPanics(t, "Calloc(4, 0)", func() { Calloc(4, 0) })
	assertPanics(t, "Calloc(overflow)", func() { Calloc(int(maxAllocBytes), 2) })
	cp, cfree := Calloc(4, 8)
	cfree()
	assertPanics(t, "double FreePtr", func() { FreePtr(cp) })

	// Realloc: error paths, nil pointer, growth, shrink.
	assertPanics(t, "Realloc zero", func() { Realloc(mp, 0) })
	assertPanics(t, "Realloc oversized", func() { Realloc(mp, maxAllocBytes+1) })
	var stackByte byte
	assertPanics(t, "Realloc unknown", func() { Realloc(unsafe.Pointer(&stackByte), 8) })

	rpNil := Realloc(nil, 8)
	copy(unsafe.Slice((*byte)(rpNil), 8), []byte("abcdefgh"))
	rpGrown := Realloc(rpNil, 16)
	if !bytes.Equal(unsafe.Slice((*byte)(rpGrown), 8), []byte("abcdefgh")) {
		t.Fatal("Realloc growth corrupted data")
	}
	rpShrunk := Realloc(rpGrown, 4)
	if !bytes.Equal(unsafe.Slice((*byte)(rpShrunk), 4), []byte("abcd")) {
		t.Fatal("Realloc shrink corrupted data")
	}
	FreePtr(rpShrunk)

	// AllocPinned / AllocPinnedT / ReallocPinned / FreePinned / LiveStats.
	if p := AllocPinned(2, maxAllocBytes); p != nil {
		FreePinned(p)
		t.Fatal("expected nil on AllocPinned overflow")
	}
	lp := AllocPinnedT[uint64]()
	*lp = 0xfeedface

	// LiveStats with both tracked (mp) and legacy (lp) live blocks.
	tc, tb, lc, lb := LiveStats()
	if tc < 1 || tb < 16 || lc < 1 || lb < 8 {
		t.Fatalf("unexpected LiveStats: tracked=(%d,%d) legacy=(%d,%d)", tc, tb, lc, lb)
	}
	mfree()
	FreePinned(unsafe.Pointer(lp))
	FreePinned(nil)
	assertPanics(t, "FreePinned unknown", func() { FreePinned(unsafe.Pointer(&stackByte)) })

	// ReallocPinned: nil ptr, zero-sized block (hits ownedBlock.bytes() size==0), oversized, unknown, newSize==0.
	pNil := ReallocPinned(nil, 12)
	if sz, ok := PinnedSize(pNil); !ok || sz != 12 {
		t.Fatalf("ReallocPinned(nil, 12) size = (%d, %v)", sz, ok)
	}
	if bad := ReallocPinned(pNil, maxAllocBytes+1); bad != nil {
		t.Fatal("expected nil on oversized ReallocPinned")
	}
	if pZero := ReallocPinned(pNil, 0); pZero != nil {
		t.Fatal("expected nil on ReallocPinned(_, 0)")
	}
	assertPanics(t, "ReallocPinned unknown", func() { ReallocPinned(unsafe.Pointer(&stackByte), 8) })

	z := AllocPinned(0, 8)
	zGrown := ReallocPinned(z, 8)
	if sz, ok := PinnedSize(zGrown); !ok || sz != 8 {
		t.Fatalf("ReallocPinned from zero-sized block: (%d, %v)", sz, ok)
	}
	FreePinned(zGrown)

	// Memset, Memcpy, Memcmp (including size == 0 and v == 0 / v != 0).
	bufA := make([]byte, 8)
	bufB := make([]byte, 8)
	pA := unsafe.Pointer(&bufA[0])
	pB := unsafe.Pointer(&bufB[0])
	if Memset(pA, 0xAB, 0) != pA {
		t.Fatal("Memset size 0")
	}
	Memset(pA, 0x5A, 8)
	for i, b := range bufA {
		if b != 0x5A {
			t.Fatalf("Memset nonzero[%d] = %x", i, b)
		}
	}
	Memset(pA, 0, 4)
	if bufA[0] != 0 || bufA[3] != 0 || bufA[4] != 0x5A {
		t.Fatalf("Memset zero got %x", bufA)
	}
	if Memcpy(pB, pA, 0) != pB {
		t.Fatal("Memcpy size 0")
	}
	Memcpy(pB, pA, 8)
	if Memcmp(pA, pB, 0) != 0 || Memcmp(pA, pB, 8) != 0 {
		t.Fatal("Memcmp equal mismatch")
	}
	bufB[0] = 1
	if Memcmp(pA, pB, 8) >= 0 {
		t.Fatal("Memcmp less mismatch")
	}

	// strlen / strlenN / strlenS / ZeroTermLen / StrLen* / Strcpy / Strcat / Strcmp.
	if ZeroTermLen((*byte)(nil)) != 0 {
		t.Fatal("ZeroTermLen(nil)")
	}
	if StrLen((*byte)(nil)) != 0 || StrLenN((*byte)(nil), 5) != 0 || StrLenS([]byte(nil)) != 0 {
		t.Fatal("nil StrLen* should be 0")
	}
	if strlenS([]byte(nil)) != 0 {
		t.Fatal("strlenS(nil) should be 0")
	}
	cBuf := []byte{'a', 'b', 'c', 0, 'x'}
	if ZeroTermLen(&cBuf[0]) != 3 || Strlen(unsafe.Pointer(&cBuf[0])) != 3 {
		t.Fatal("Strlen mismatch")
	}
	if StrLenN(&cBuf[0], 0) != 0 || StrLenN(&cBuf[0], -1) != 3 || StrLenN(&cBuf[0], 5) != 3 || StrLenN(&cBuf[0], 2) != 2 {
		t.Fatal("StrLenN mismatch")
	}
	if StrLenS(cBuf) != 3 || StrLenS([]byte{'a', 'b'}) != 2 {
		t.Fatal("StrLenS mismatch")
	}

	dst := make([]byte, 16)
	src1 := []byte("hi\x00")
	src2 := []byte("!\x00")
	Strcpy(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src1[0]))
	Strcat(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src2[0]))
	if Strcmp(unsafe.Pointer(&dst[0]), unsafe.Pointer(&[]byte("hi!\x00")[0])) != 0 {
		t.Fatalf("Strcpy/Strcat/Strcmp got %q", GoStringS(dst))
	}
}

func TestDifferentialMemlog(t *testing.T) {
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	origEnable := atomic.LoadUint32(&logEnable)
	t.Cleanup(func() {
		atomic.StoreUint32(&logEnable, origEnable)
		logMu.Lock()
		if logFile != nil {
			_ = logFile.Close()
			logFile = nil
		}
		logEnc = nil
		logSeen = make(map[memlog]struct{})
		logOnce = sync.Once{}
		logMu.Unlock()
		_ = os.Chdir(origWD)
	})

	// Test initMemlog with NOX_MEMLOG=1 and unset.
	EnableMemlog(false)
	t.Setenv("NOX_MEMLOG", "1")
	initMemlog()
	if atomic.LoadUint32(&logEnable) != 1 {
		t.Fatal("initMemlog did not enable memlog when NOX_MEMLOG=1")
	}
	EnableMemlog(false)
	t.Setenv("NOX_MEMLOG", "")
	initMemlog()
	if atomic.LoadUint32(&logEnable) != 0 {
		t.Fatal("initMemlog should keep memlog disabled when NOX_MEMLOG is empty")
	}

	tmpDir := t.TempDir()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	logMu.Lock()
	if logFile != nil {
		_ = logFile.Close()
		logFile = nil
	}
	logEnc = nil
	logSeen = make(map[memlog]struct{})
	logOnce = sync.Once{}
	logMu.Unlock()

	blob := make([]byte, 64)
	memmap.RegisterBlobData(0x99123400, "diff_test_memlog_blob", blob)

	EnableMemlog(true)

	// Unregistered pointer hits b == nil early return.
	nonBlob := make([]byte, 8)
	Memset(unsafe.Pointer(&nonBlob[0]), 1, 4)

	// Registered blob triggers read, write, read-str, write-str + deduplication.
	p0 := unsafe.Pointer(&blob[0])
	p16 := unsafe.Pointer(&blob[16])
	Memset(p0, 'a', 3)
	Memset(p0, 'a', 3) // duplicate -> skipped by logSeen
	Memcpy(p16, p0, 4)
	_ = Memcmp(p0, p16, 4)
	Strcpy(p16, p0)
	Strcat(p16, p0)
	_ = Strcmp(p0, p16)
	_ = StrLen(&blob[0])
	_ = StrLenN(&blob[0], 4)
	_ = StrLenS(blob[:4])

	data, err := os.ReadFile(filepath.Join(tmpDir, "memlog.json"))
	if err != nil {
		t.Fatalf("read memlog.json: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) < 4 {
		t.Fatalf("expected >=4 memlog entries, got %d:\n%s", len(lines), data)
	}
	var entry memlog
	if err := json.Unmarshal([]byte(lines[0]), &entry); err != nil {
		t.Fatalf("unmarshal memlog line: %v", err)
	}
	if entry.Base != 0x99123400 {
		t.Fatalf("unexpected entry base: %x", entry.Base)
	}

	// Closing logFile makes subsequent new encode fail and panic.
	_ = logFile.Close()
	assertPanics(t, "logMem encode error", func() {
		logMem(unsafe.Pointer(&blob[32]), 7, memlogWrite, "")
	})

	// ensureLog os.Create error panics when memlog.json is a directory.
	errDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(errDir, "memlog.json"), 0o755); err != nil {
		t.Fatalf("mkdir memlog.json: %v", err)
	}
	if err := os.Chdir(errDir); err != nil {
		t.Fatalf("Chdir errDir: %v", err)
	}
	logOnce = sync.Once{}
	assertPanics(t, "ensureLog create error", func() {
		ensureLog()
	})
}

func TestDifferentialClassesAndObjList(t *testing.T) {
	handles.Init()
	origDebug := debugClasses
	t.Cleanup(func() {
		debugClasses = origDebug
		handles.Release()
	})

	// list unit tests: AddFirst, AddLast, Contains, Remove, PopFirst, Each, Clear.
	var l list
	if l.PopFirst() != nil || l.Count() != 0 {
		t.Fatal("empty list invariants failed")
	}
	o1, o2, o3 := &object{}, &object{}, &object{}
	l.AddFirst(o1)
	assertPanics(t, "AddFirst duplicate", func() { l.AddFirst(o1) })
	l.AddFirst(o2)
	l.AddLast(o3)
	assertPanics(t, "AddLast duplicate", func() { l.AddLast(o3) })
	if l.Count() != 3 || !l.Contains(o2) || l.Contains(&object{}) {
		t.Fatal("list state mismatch")
	}
	assertPanics(t, "Remove missing", func() { l.Remove(&object{}) })
	// Remove middle (prev != nil, next != nil), then tail, then head.
	l.Remove(o1)
	l.Remove(o3)
	if popped := l.PopFirst(); popped != o2 {
		t.Fatalf("PopFirst = %p, want %p", popped, o2)
	}
	// AddLast onto empty list sets first = obj.
	l.AddLast(o1)
	if l.first != o1 || l.last != o1 {
		t.Fatal("AddLast empty list failed")
	}
	l.Clear()

	// IsDead: false for nil, true for DeadWord.
	if IsDead(nil) {
		t.Fatal("IsDead(nil) should be false")
	}
	deadVal := uintptr(DeadWord)
	deadPtr := *(*unsafe.Pointer)(unsafe.Pointer(&deadVal))
	if !IsDead(deadPtr) {
		t.Fatal("IsDead(DeadWord) should be true")
	}

	// Nil receiver guards and object.Free guards.
	var nilClass *Class
	if nilClass.UPtr() != nil || nilClass.NewObject() != nil || AsClass(nil) != nil {
		t.Fatal("nil Class guards failed")
	}
	nilClass.Free()
	nilClass.freeAllDynamic()
	nilClass.FreeAllObjects()
	(*object)(nil).Free()
	(&object{}).Free()

	// NewClass validation panics.
	assertPanics(t, "NewClass empty name", func() { NewClass("", 8, 1) })
	assertPanics(t, "NewClass zero size", func() { NewClass("bad", 0, 1) })
	assertPanics(t, "NewClass zero cnt", func() { NewClass("bad", 8, 0) })

	// Enable debugClasses to cover all debug logging paths cleanly.
	debugClasses = true

	type item struct {
		A uint32
		B uint32
	}
	staticCls := NewClassT("StaticDiff", item{}, 2)
	if staticCls.String() != "StaticDiff (Allocation Class)" {
		t.Fatalf("String() = %q", staticCls.String())
	}
	assertPanics(t, "Keep invalid offset", func() { staticCls.Keep(6) })
	staticCls.Keep(4)

	h := staticCls.UPtr()
	if h == nil || staticCls.UPtr() != h {
		t.Fatal("UPtr should return stable non-nil handle")
	}
	if AsClass(h) != staticCls.Class || AsClassT[item](h).Class != staticCls.Class {
		t.Fatal("AsClass/AsClassT lookup mismatch")
	}

	s1 := staticCls.NewObject()
	s2 := staticCls.NewObject()
	if staticCls.NewObject() != nil {
		t.Fatal("static class should return nil when exhausted")
	}
	staticCls.ResetStats()
	if staticCls.active.max != 2 {
		t.Fatalf("ResetStats max = %d, want 2", staticCls.active.max)
	}
	// Static object.Free with obj.free == nil.
	staticCls.FreeObjectFirst(nil)
	staticCls.FreeObjectLast(nil)
	staticCls.FreeObjectFirst(s1)
	staticCls.FreeObjectLast(s2)
	s3 := staticCls.NewObject()
	staticCls.FreeAllObjects()
	if s3 == nil || staticCls.active.Count() != 0 {
		t.Fatal("FreeAllObjects static failed")
	}
	// Cover static object Free (no obj.free) and double Class.Free (freeAllStatic nil guard).
	rawStatic := staticCls.Class
	rawStatic.Free()
	rawStatic.Free() // second Free hits al.static.ptr == nil
	if AsClass(h) != nil {
		t.Fatal("handle should be removed after Free")
	}

	// Dynamic class: static alloc, dynamic alloc, dynamic reuse, FreeObjectFirst/Last on dynamic, gcDynamic, FreeAllObjects, Free.
	dynCls := NewDynamicClassT("DynDiff", item{}, 1)
	dStatic := dynCls.NewObject()
	dDyn1 := dynCls.NewObject() // dynamic alloc
	dDyn2 := dynCls.NewObject() // dynamic alloc
	dDyn3 := dynCls.NewObject() // dynamic alloc
	if dStatic == nil || dDyn1 == nil || dDyn2 == nil || dDyn3 == nil {
		t.Fatal("expected non-nil objects")
	}

	// FreeObjectFirst and FreeObjectLast on dynamic objects.
	dynCls.FreeObjectFirst(dDyn1)
	dynCls.FreeObjectLast(dDyn2)

	// Reuse dynamic object via NewObject (hits dynamic reuse branch).
	reused := dynCls.NewObject()
	if reused != dDyn1 {
		t.Fatalf("expected LIFO dynamic reuse %p, got %p", dDyn1, reused)
	}

	// Exercise gcDynamic:
	// 1. Force lastGC != now with unexpired dynamic object (dDyn2 has expires = now+10s -> kept).
	dynCls.lastGC = 0
	dynCls.gcDynamic()
	if dynCls.dynamic.Count() != 1 {
		t.Fatalf("unexpired dynamic object should remain, count=%d", dynCls.dynamic.Count())
	}
	// 2. Call gcDynamic again in same ms -> hits now == al.lastGC early return.
	dynCls.gcDynamic()
	// 3. Expire dDyn2 and reset lastGC -> gcDynamic collects and frees it.
	dynCls.dynamic.first.expires = time.Nanosecond
	dynCls.lastGC = 0
	dynCls.gcDynamic()
	if dynCls.dynamic.Count() != 0 {
		t.Fatalf("expired dynamic object should be GC'd, count=%d", dynCls.dynamic.Count())
	}

	// FreeAllObjects with active static (dStatic) + active dynamic (reused, dDyn3) + pooled dynamic.
	dDyn4 := dynCls.NewObject()
	dynCls.FreeObjectFirst(dDyn4)
	dynCls.FreeAllObjects()
	if dynCls.active.Count() != 0 || dynCls.dynamic.Count() != 0 || dynCls.static.Count() != 1 {
		t.Fatalf("FreeAllObjects dynamic state mismatch: active=%d dyn=%d static=%d",
			dynCls.active.Count(), dynCls.dynamic.Count(), dynCls.static.Count())
	}

	// Re-allocate static + dynamic and test ClassT.Free() cleanup (covers freeAllDynamic on active & pooled).
	_ = dynCls.NewObject()
	dActive := dynCls.NewObject()
	dPooled := dynCls.NewObject()
	dynCls.FreeObjectLast(dPooled)
	_ = dActive
	dynCls.Free()
}

func TestDifferentialStrings8And16(t *testing.T) {
	t.Cleanup(func() {
		FreeStrings()
	})

	// 8-bit CString / GoString / GoStringS / InternCString / FreeStrings.
	cs, cfree := CString("hello")
	defer cfree()
	if GoString(cs) != "hello" || GoString(nil) != "" {
		t.Fatal("GoString mismatch")
	}
	if GoStringS([]byte("abc\x00def")) != "abc" || GoStringS(nil) != "" {
		t.Fatal("GoStringS mismatch")
	}

	p1 := InternCString("intern-8")
	p2 := InternCString("intern-8") // RLock hit
	if p1 != p2 || GoString(p1) != "intern-8" {
		t.Fatal("InternCString mismatch")
	}
	// Deterministic race-free coverage of double-checked lock hit path.
	smu8.Lock()
	p3 := internCStringLocked("intern-8")
	smu8.Unlock()
	if p3 != p1 {
		t.Fatal("internCStringLocked hit mismatch")
	}

	// StrCopyP / StrCopyZeroP / StrCopyS / StrCopyZeroS / StrCopy / StrCopyZero.
	dst := make([]byte, 4)
	if n := StrCopyP(dst, cs); n != 4 || string(dst) != "hell" {
		t.Fatalf("StrCopyP trunc: n=%d dst=%q", n, dst)
	}
	dst = make([]byte, 8)
	dst[5] = 'X'
	if n := StrCopyP(dst, cs); n != 5 || dst[5] != 0 {
		t.Fatalf("StrCopyP fit: n=%d dst=%v", n, dst)
	}

	dst = make([]byte, 4)
	if n := StrCopyZeroP(dst, cs); n != 3 || string(dst[:3]) != "hel" || dst[3] != 0 {
		t.Fatalf("StrCopyZeroP trunc: n=%d dst=%v", n, dst)
	}
	dst = make([]byte, 8)
	if n := StrCopyZeroP(dst, cs); n != 5 || dst[5] != 0 {
		t.Fatalf("StrCopyZeroP fit: n=%d dst=%v", n, dst)
	}

	srcSlice := []byte("hello\x00world")
	dst = make([]byte, 4)
	if n := StrCopyS(dst, srcSlice); n != 4 || string(dst) != "hell" {
		t.Fatalf("StrCopyS trunc: n=%d", n)
	}
	dst = make([]byte, 8)
	dst[5] = 'X'
	if n := StrCopyS(dst, srcSlice); n != 5 || dst[5] != 0 {
		t.Fatalf("StrCopyS fit: n=%d", n)
	}

	dst = make([]byte, 4)
	if n := StrCopyZeroS(dst, srcSlice); n != 3 || dst[3] != 0 {
		t.Fatalf("StrCopyZeroS trunc: n=%d", n)
	}
	dst = make([]byte, 8)
	if n := StrCopyZeroS(dst, srcSlice); n != 5 || dst[5] != 0 {
		t.Fatalf("StrCopyZeroS fit: n=%d", n)
	}

	dst = make([]byte, 4)
	if n := StrCopy(dst, "hello"); n != 4 || string(dst) != "hell" {
		t.Fatalf("StrCopy trunc: n=%d", n)
	}
	dst = make([]byte, 8)
	dst[5] = 'X'
	if n := StrCopy(dst, "hello"); n != 5 || dst[5] != 0 {
		t.Fatalf("StrCopy fit: n=%d", n)
	}

	dst = make([]byte, 4)
	if n := StrCopyZero(dst, "hello"); n != 3 || dst[3] != 0 {
		t.Fatalf("StrCopyZero trunc: n=%d", n)
	}
	dst = make([]byte, 8)
	if n := StrCopyZero(dst, "hello"); n != 5 || dst[5] != 0 {
		t.Fatalf("StrCopyZero fit: n=%d", n)
	}

	// 16-bit CString16 / GoString16 / GoString16S / GoString16B / InternCString16.
	cs16, cfree16 := CString16("hi\u00e9")
	defer cfree16()
	if GoString16(cs16) != "hi\u00e9" || GoString16(nil) != "" {
		t.Fatal("GoString16 mismatch")
	}
	if GoString16S(nil) != "" || GoString16S([]uint16{'a', 'b', 0, 'c'}) != "ab" {
		t.Fatal("GoString16S mismatch")
	}
	if GoString16B(nil) != "" {
		t.Fatal("GoString16B(nil) mismatch")
	}
	b16 := make([]byte, 12)
	if n := StrCopy16B(b16, "ab"); n != 2 || GoString16B(b16) != "ab" {
		t.Fatalf("StrCopy16B/GoString16B fit: n=%d got=%q", n, GoString16B(b16))
	}
	b16Exact := make([]byte, 4)
	if n := StrCopy16B(b16Exact, "ab"); n != 2 || GoString16B(b16Exact) != "ab" {
		t.Fatalf("StrCopy16B exact: n=%d got=%q", n, GoString16B(b16Exact))
	}
	b16Empty := []byte{1, 2, 3, 4}
	if n := StrCopy16B(b16Empty, ""); n != 0 || b16Empty[0] != 0 || b16Empty[1] != 0 {
		t.Fatalf("StrCopy16B empty: n=%d buf=%v", n, b16Empty)
	}

	w1 := InternCString16("intern-16")
	w2 := InternCString16("intern-16") // RLock hit
	if w1 != w2 || GoString16(w1) != "intern-16" {
		t.Fatal("InternCString16 mismatch")
	}
	smu16.Lock()
	w3 := internCString16Locked("intern-16")
	smu16.Unlock()
	if w3 != w1 {
		t.Fatal("internCString16Locked hit mismatch")
	}

	// StrCopy16P / StrCopyZero16P / StrCopy16S / StrCopyZero16S / StrCopy16 / StrCopyZero16.
	dst16 := make([]uint16, 2)
	if n := StrCopy16P(dst16, cs16); n != 2 {
		t.Fatalf("StrCopy16P trunc: n=%d", n)
	}
	dst16 = make([]uint16, 6)
	dst16[3] = 0xFFFF
	if n := StrCopy16P(dst16, cs16); n != 3 || dst16[3] != 0 {
		t.Fatalf("StrCopy16P fit: n=%d", n)
	}

	dst16 = make([]uint16, 2)
	if n := StrCopyZero16P(dst16, cs16); n != 1 || dst16[1] != 0 {
		t.Fatalf("StrCopyZero16P trunc: n=%d", n)
	}
	dst16 = make([]uint16, 6)
	if n := StrCopyZero16P(dst16, cs16); n != 3 || dst16[3] != 0 {
		t.Fatalf("StrCopyZero16P fit: n=%d", n)
	}

	src16 := []uint16{'x', 'y', 'z', 0, 'w'}
	dst16 = make([]uint16, 2)
	if n := StrCopy16S(dst16, src16); n != 2 {
		t.Fatalf("StrCopy16S trunc: n=%d", n)
	}
	dst16 = make([]uint16, 6)
	dst16[3] = 0xFFFF
	if n := StrCopy16S(dst16, src16); n != 3 || dst16[3] != 0 {
		t.Fatalf("StrCopy16S fit: n=%d", n)
	}

	dst16 = make([]uint16, 2)
	if n := StrCopyZero16S(dst16, src16); n != 1 || dst16[1] != 0 {
		t.Fatalf("StrCopyZero16S trunc: n=%d", n)
	}
	dst16 = make([]uint16, 6)
	if n := StrCopyZero16S(dst16, src16); n != 3 || dst16[3] != 0 {
		t.Fatalf("StrCopyZero16S fit: n=%d", n)
	}

	dst16 = make([]uint16, 2)
	if n := StrCopy16(dst16, "xyz"); n != 2 {
		t.Fatalf("StrCopy16 trunc: n=%d", n)
	}
	dst16 = make([]uint16, 6)
	dst16[3] = 0xFFFF
	if n := StrCopy16(dst16, "xyz"); n != 3 || dst16[3] != 0 {
		t.Fatalf("StrCopy16 fit: n=%d", n)
	}

	dst16 = make([]uint16, 2)
	if n := StrCopyZero16(dst16, "xyz"); n != 1 || dst16[1] != 0 {
		t.Fatalf("StrCopyZero16 trunc: n=%d", n)
	}
	dst16 = make([]uint16, 6)
	if n := StrCopyZero16(dst16, "xyz"); n != 3 || dst16[3] != 0 {
		t.Fatalf("StrCopyZero16 fit: n=%d", n)
	}

	FreeStrings()
}
