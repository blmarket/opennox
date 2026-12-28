package ccall

import (
	"testing"
	"unsafe"
)

func TestRegistryDispatchAndIdentity(t *testing.T) {
	fnAdd := Register("test_add", func(a *Args) Ret {
		return RetInt32(a.Int32(0) + a.Int32(1))
	})
	fnMut := Register("test_mut", func(a *Args) Ret {
		p := (*int32)(a.Ptr(0))
		*p += a.Int32(1)
		return RetPtr(unsafe.Pointer(p))
	})

	if fnAdd == nil || fnMut == nil {
		t.Fatal("expected non-nil function tokens")
	}
	if fnAdd == fnMut {
		t.Fatal("expected distinct function tokens")
	}
	if !IsRegistered(fnAdd) || !IsRegistered(fnMut) {
		t.Fatal("expected tokens to be registered")
	}
	if IsRegistered(nil) {
		t.Fatal("nil must not be registered")
	}
	if got := FuncName(fnAdd); got != "test_add" {
		t.Fatalf("FuncName = %q, want test_add", got)
	}

	var a Args
	a.U[0] = 17
	a.U[1] = 25
	if got := int32(Dispatch(fnAdd, &a).UPtr()); got != 42 {
		t.Fatalf("Dispatch(add) = %d, want 42", got)
	}

	// Pointer + integer mixed call + uint32 round-trip of function token.
	val := int32(100)
	var b Args
	b.P[0] = unsafe.Pointer(&val)
	b.U[1] = 23
	tokenU32 := uint32(uintptr(fnMut))
	ret := Dispatch(uptrToPtr(uintptr(tokenU32)), &b)
	if val != 123 {
		t.Fatalf("val = %d, want 123", val)
	}
	if ret.Ptr() != unsafe.Pointer(&val) {
		t.Fatalf("ret.Ptr() = %p, want %p", ret.Ptr(), &val)
	}
}
