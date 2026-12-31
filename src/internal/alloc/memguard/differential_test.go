//go:build linux

package memguard

import (
	"errors"
	"os"
	"syscall"
	"testing"
	"unsafe"
)

func TestDifferentialPageSize(t *testing.T) {
	ps := PageSize()
	if ps <= 0 {
		t.Fatalf("PageSize() = %d, want > 0", ps)
	}
	if ps&(ps-1) != 0 {
		t.Fatalf("PageSize() = %d, want power of two", ps)
	}
	if want := os.Getpagesize(); ps != want {
		t.Fatalf("PageSize() = %d, want %d", ps, want)
	}
}

func TestDifferentialNewAndFree(t *testing.T) {
	page := PageSize()
	sizes := []int{1, page - 1, page, page + 1, 2 * page}
	for _, sz := range sizes {
		b, free := New(sz)
		if len(b) != sz {
			free()
			t.Fatalf("New(%d): len = %d, want %d", sz, len(b), sz)
		}
		addr := uintptr(unsafe.Pointer(&b[0]))
		if addr%uintptr(page) != 0 {
			free()
			t.Fatalf("New(%d): address %#x not aligned to page size %d", sz, addr, page)
		}
		wantCap := ((sz + page - 1) / page) * page
		if cap(b) != wantCap {
			free()
			t.Fatalf("New(%d): cap = %d, want %d", sz, cap(b), wantCap)
		}
		free()
	}
}

func TestDifferentialErrors(t *testing.T) {
	t.Run("mmap_zero_panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("expected panic from New(0)")
			}
		}()
		_, _ = New(0)
	})

	t.Run("munmap_error_panics", func(t *testing.T) {
		page := PageSize()
		b, free := New(page)
		var captured []byte
		sentinel := errors.New("synthetic munmap failure")
		orig := munmapFunc
		t.Cleanup(func() {
			munmapFunc = orig
			if captured != nil {
				_ = syscall.Munmap(captured)
			}
		})
		munmapFunc = func(buf []byte) error {
			captured = buf
			return sentinel
		}

		defer func() {
			r := recover()
			if r != sentinel {
				t.Fatalf("recover() = %v, want %v", r, sentinel)
			}
			if len(captured) != cap(b) {
				t.Fatalf("captured munmap len = %d, want %d", len(captured), cap(b))
			}
		}()
		free()
	})
}
