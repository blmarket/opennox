package storage

import (
	"bytes"
	"testing"
)

func testStorageContract(t *testing.T, newStorage func() Storage) {
	t.Helper()
	st := newStorage()

	// Missing key returns nil, nil.
	got, err := st.Get("missing")
	if err != nil {
		t.Fatalf("Get missing: %v", err)
	}
	if got != nil {
		t.Fatalf("Get missing: got %q, want nil", got)
	}

	// Set and Get with byte-slice copying on input and output.
	input := []byte(`{"score":42}`)
	if err := st.Set("k1", input); err != nil {
		t.Fatalf("Set k1: %v", err)
	}
	input[0] = 'X' // mutate caller slice after Set

	got, err = st.Get("k1")
	if err != nil {
		t.Fatalf("Get k1: %v", err)
	}
	if !bytes.Equal(got, []byte(`{"score":42}`)) {
		t.Fatalf("Get k1 after caller mutation: got %q", got)
	}
	got[0] = 'Y' // mutate returned slice after Get

	got2, err := st.Get("k1")
	if err != nil {
		t.Fatalf("Get k1 second time: %v", err)
	}
	if !bytes.Equal(got2, []byte(`{"score":42}`)) {
		t.Fatalf("Get k1 after output mutation: got %q", got2)
	}

	// Empty values clear the entry and return nil, nil.
	if err := st.Set("k1", []byte{}); err != nil {
		t.Fatalf("Set empty slice: %v", err)
	}
	got, err = st.Get("k1")
	if err != nil {
		t.Fatalf("Get after empty slice: %v", err)
	}
	if got != nil {
		t.Fatalf("Get after empty slice: got %q, want nil", got)
	}

	if err := st.Set("k2", []byte("abc")); err != nil {
		t.Fatalf("Set k2: %v", err)
	}
	if err := st.Set("k2", nil); err != nil {
		t.Fatalf("Set nil: %v", err)
	}
	got, err = st.Get("k2")
	if err != nil {
		t.Fatalf("Get after nil: %v", err)
	}
	if got != nil {
		t.Fatalf("Get after nil: got %q, want nil", got)
	}

	// Keys containing path separators or special characters are safely escaped.
	specialKey := "../dir/sub?key=1"
	if err := st.Set(specialKey, []byte("safe")); err != nil {
		t.Fatalf("Set special key: %v", err)
	}
	got, err = st.Get(specialKey)
	if err != nil {
		t.Fatalf("Get special key: %v", err)
	}
	if !bytes.Equal(got, []byte("safe")) {
		t.Fatalf("Get special key: got %q, want %q", got, "safe")
	}
}

func TestSessionStorage(t *testing.T) {
	store := New(t.TempDir())
	testStorageContract(t, func() Storage {
		return store.Session("sess")
	})
}

func TestPersistentStorage(t *testing.T) {
	store := New(t.TempDir())
	testStorageContract(t, func() Storage {
		return store.Persistent("persist")
	})
}

func TestNamespaceIsolation(t *testing.T) {
	store := New(t.TempDir())

	// Empty name maps to "default".
	if err := store.Session("").Set("k", []byte("default-sess")); err != nil {
		t.Fatal(err)
	}
	got, err := store.Session("default").Get("k")
	if err != nil || !bytes.Equal(got, []byte("default-sess")) {
		t.Fatalf("default session mismatch: got=%q err=%v", got, err)
	}

	// Different session namespaces are isolated.
	if err := store.Session("other").Set("k", []byte("other-sess")); err != nil {
		t.Fatal(err)
	}
	got, _ = store.Session("default").Get("k")
	if !bytes.Equal(got, []byte("default-sess")) {
		t.Fatalf("session namespace leak: got=%q", got)
	}

	// Session and persistent namespaces with the same name are isolated.
	if err := store.Persistent("default").Set("k", []byte("default-persist")); err != nil {
		t.Fatal(err)
	}
	got, _ = store.Session("default").Get("k")
	if !bytes.Equal(got, []byte("default-sess")) {
		t.Fatalf("session/persistent leak: got=%q", got)
	}

	// Different persistent namespaces are isolated.
	if err := store.Persistent("ns/a").Set("k", []byte("val-a")); err != nil {
		t.Fatal(err)
	}
	if err := store.Persistent("ns/b").Set("k", []byte("val-b")); err != nil {
		t.Fatal(err)
	}
	gotA, _ := store.Persistent("ns/a").Get("k")
	gotB, _ := store.Persistent("ns/b").Get("k")
	if !bytes.Equal(gotA, []byte("val-a")) || !bytes.Equal(gotB, []byte("val-b")) {
		t.Fatalf("persistent namespace isolation failed: a=%q b=%q", gotA, gotB)
	}
}

func TestPersistenceAcrossReopen(t *testing.T) {
	dir := t.TempDir()

	s1 := New(dir)
	if err := s1.Session("ns").Set("k", []byte("ephemeral")); err != nil {
		t.Fatal(err)
	}
	if err := s1.Persistent("ns").Set("k", []byte("durable")); err != nil {
		t.Fatal(err)
	}
	if err := s1.Persistent("ns").Set("cleared", []byte("temp")); err != nil {
		t.Fatal(err)
	}
	if err := s1.Persistent("ns").Set("cleared", nil); err != nil {
		t.Fatal(err)
	}

	// Reopen store at the same directory.
	s2 := New(dir)
	gotSess, err := s2.Session("ns").Get("k")
	if err != nil || gotSess != nil {
		t.Fatalf("session should not persist across reopen: got=%q err=%v", gotSess, err)
	}

	gotPersist, err := s2.Persistent("ns").Get("k")
	if err != nil || !bytes.Equal(gotPersist, []byte("durable")) {
		t.Fatalf("persistent value across reopen: got=%q err=%v", gotPersist, err)
	}

	gotCleared, err := s2.Persistent("ns").Get("cleared")
	if err != nil || gotCleared != nil {
		t.Fatalf("cleared persistent value across reopen: got=%q err=%v", gotCleared, err)
	}

	// Missing key on reopened store is cached without error.
	gotMissing, err := s2.Persistent("ns").Get("nope")
	if err != nil || gotMissing != nil {
		t.Fatalf("missing persistent value across reopen: got=%q err=%v", gotMissing, err)
	}
}
