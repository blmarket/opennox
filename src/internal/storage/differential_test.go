package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestDifferentialStoreNamespaces(t *testing.T) {
	root := filepath.Join(t.TempDir(), "nested", "store")
	store := New(root)

	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		t.Fatalf("New did not create directory %q: err=%v", root, err)
	}

	// Empty namespace maps to "default" for both Session and Persistent.
	if store.Session("") != store.Session("default") {
		t.Fatal("Session(\"\") and Session(\"default\") should return the same instance")
	}
	if store.Persistent("") != store.Persistent("default") {
		t.Fatal("Persistent(\"\") and Persistent(\"default\") should return the same instance")
	}

	// Verify isolation across namespaces and between session and persistent stores.
	if err := store.Session("").Set("k", []byte("sess-default")); err != nil {
		t.Fatal(err)
	}
	if err := store.Session("other").Set("k", []byte("sess-other")); err != nil {
		t.Fatal(err)
	}
	if err := store.Persistent("").Set("k", []byte("persist-default")); err != nil {
		t.Fatal(err)
	}
	if err := store.Persistent("ns/a").Set("k", []byte("persist-a")); err != nil {
		t.Fatal(err)
	}
	if err := store.Persistent("ns/b").Set("k", []byte("persist-b")); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		st   Storage
		want []byte
	}{
		{"session-default", store.Session("default"), []byte("sess-default")},
		{"session-other", store.Session("other"), []byte("sess-other")},
		{"persist-default", store.Persistent("default"), []byte("persist-default")},
		{"persist-a", store.Persistent("ns/a"), []byte("persist-a")},
		{"persist-b", store.Persistent("ns/b"), []byte("persist-b")},
	}
	for _, tc := range cases {
		got, err := tc.st.Get("k")
		if err != nil {
			t.Fatalf("%s: Get error: %v", tc.name, err)
		}
		if !bytes.Equal(got, tc.want) {
			t.Fatalf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestDifferentialTempStorage(t *testing.T) {
	st := New(t.TempDir()).Session("temp")

	// Missing key returns nil, nil.
	if got, err := st.Get("missing"); err != nil || got != nil {
		t.Fatalf("Get missing: got=%v err=%v", got, err)
	}

	// Defensive copies on Set and Get.
	in := []byte("alpha")
	if err := st.Set("k", in); err != nil {
		t.Fatal(err)
	}
	in[0] = 'Z'
	got, err := st.Get("k")
	if err != nil || !bytes.Equal(got, []byte("alpha")) {
		t.Fatalf("Get after input mutation: got=%q err=%v", got, err)
	}
	got[0] = 'Q'
	got2, err := st.Get("k")
	if err != nil || !bytes.Equal(got2, []byte("alpha")) {
		t.Fatalf("Get after output mutation: got=%q err=%v", got2, err)
	}

	// Clearing via empty slice and nil deletes key.
	if err := st.Set("k", []byte{}); err != nil {
		t.Fatal(err)
	}
	if got, err := st.Get("k"); err != nil || got != nil {
		t.Fatalf("Get after empty slice: got=%v err=%v", got, err)
	}

	if err := st.Set("k2", []byte("beta")); err != nil {
		t.Fatal(err)
	}
	if err := st.Set("k2", nil); err != nil {
		t.Fatal(err)
	}
	if got, err := st.Get("k2"); err != nil || got != nil {
		t.Fatalf("Get after nil: got=%v err=%v", got, err)
	}
}

func TestDifferentialFileStorage(t *testing.T) {
	dir := t.TempDir()
	s1 := New(dir)
	p1 := s1.Persistent("game/save")

	// Missing key: cache miss -> ErrNotExist -> cached nil -> RLock cache hit returns nil, nil.
	if got, err := p1.Get("absent"); err != nil || got != nil {
		t.Fatalf("first Get absent: got=%v err=%v", got, err)
	}
	if got, err := p1.Get("absent"); err != nil || got != nil {
		t.Fatalf("cached Get absent: got=%v err=%v", got, err)
	}

	// Set with special characters, defensive copy on Set and RLock Get.
	specialKey := "../dir/sub?k=1%20"
	in := []byte(`{"hp":100}`)
	if err := p1.Set(specialKey, in); err != nil {
		t.Fatal(err)
	}
	in[0] = '!'
	got, err := p1.Get(specialKey)
	if err != nil || !bytes.Equal(got, []byte(`{"hp":100}`)) {
		t.Fatalf("RLock Get after input mutation: got=%q err=%v", got, err)
	}
	got[0] = '?'
	got2, err := p1.Get(specialKey)
	if err != nil || !bytes.Equal(got2, []byte(`{"hp":100}`)) {
		t.Fatalf("RLock Get after output mutation: got=%q err=%v", got2, err)
	}

	// Empty file persisted and read back across reopen.
	if err := p1.Set("empty", nil); err != nil {
		t.Fatal(err)
	}
	if got, err := p1.Get("empty"); err != nil || got != nil {
		t.Fatalf("RLock Get empty: got=%v err=%v", got, err)
	}

	// Reopen store to test disk-read cache-miss paths for non-empty and empty files.
	s2 := New(dir)
	p2 := s2.Persistent("game/save")
	gotDisk, err := p2.Get(specialKey)
	if err != nil || !bytes.Equal(gotDisk, []byte(`{"hp":100}`)) {
		t.Fatalf("disk Get specialKey: got=%q err=%v", gotDisk, err)
	}
	gotDisk[0] = '#'
	gotDisk2, err := p2.Get(specialKey)
	if err != nil || !bytes.Equal(gotDisk2, []byte(`{"hp":100}`)) {
		t.Fatalf("disk Get defensive copy broken: got=%q err=%v", gotDisk2, err)
	}
	if gotEmpty, err := p2.Get("empty"); err != nil || gotEmpty != nil {
		t.Fatalf("disk Get empty: got=%v err=%v", gotEmpty, err)
	}
}

func TestDifferentialFileStorageErrorsAndDoubleCheck(t *testing.T) {
	dir := t.TempDir()
	store := New(dir)

	// os.MkdirAll error in Set: namespace directory path is an existing regular file.
	blocker := filepath.Join(dir, escapeKey("blocked-ns"))
	if err := os.WriteFile(blocker, []byte("file"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := store.Persistent("blocked-ns").Set("k", []byte("v")); err == nil {
		t.Fatal("expected MkdirAll error when namespace path is a regular file")
	}

	// os.ReadFile (non-ErrNotExist) error in Get and os.WriteFile error in Set:
	// target key file path is a directory.
	fs := store.Persistent("err-ns").(*fileStorage)
	dirKeyPath := fs.keyPath("is-dir")
	if err := os.MkdirAll(dirKeyPath, 0755); err != nil {
		t.Fatal(err)
	}
	if got, err := fs.Get("is-dir"); err == nil || got != nil {
		t.Fatalf("expected ReadFile error for directory keyPath, got val=%v err=%v", got, err)
	}
	if err := fs.Set("is-dir", []byte("v")); err == nil {
		t.Fatal("expected WriteFile error for directory keyPath")
	}

	// Double-checked locking cache-hit paths inside fileStorage.Get (non-empty and empty).
	t.Cleanup(func() { onFileStorageMiss = nil })

	fsDC := store.Persistent("double-check").(*fileStorage)

	// Case 1: another writer populates a non-empty value before Get acquires write lock.
	onFileStorageMiss = func() {
		if err := fsDC.Set("populated", []byte("concurrent-val")); err != nil {
			t.Errorf("hook Set populated: %v", err)
		}
	}
	got, err := fsDC.Get("populated")
	onFileStorageMiss = nil
	if err != nil || !bytes.Equal(got, []byte("concurrent-val")) {
		t.Fatalf("double-check populated: got=%q err=%v", got, err)
	}
	got[0] = 'X'
	gotAgain, err := fsDC.Get("populated")
	if err != nil || !bytes.Equal(gotAgain, []byte("concurrent-val")) {
		t.Fatalf("double-check defensive copy broken: got=%q err=%v", gotAgain, err)
	}

	// Case 2: another writer populates an empty value before Get acquires write lock.
	onFileStorageMiss = func() {
		if err := fsDC.Set("cleared", nil); err != nil {
			t.Errorf("hook Set cleared: %v", err)
		}
	}
	gotEmpty, err := fsDC.Get("cleared")
	onFileStorageMiss = nil
	if err != nil || gotEmpty != nil {
		t.Fatalf("double-check cleared: got=%v err=%v", gotEmpty, err)
	}
}
