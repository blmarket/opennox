package ccall

import (
	"fmt"
	"sync"
	"unsafe"
)

const maxFuncs = 4096

// funcSlots is a static BSS array whose element addresses serve as unique,
// stable, non-nil, GC-safe sentinel pointers. On 32-bit (GOARCH=386) they fit
// cleanly in uint32/int32 fields just like C function pointers.
var funcSlots [maxFuncs]byte

// Args carries up to 8 arguments across an indirect function-pointer call.
// Pointers passed via Ptr* call helpers are stored in P so Go's GC and stack
// growth always track them as live pointers; integer/uintptr values live in U.
type Args struct {
	P [8]unsafe.Pointer
	U [8]uintptr
}

//go:nosplit
func uptrToPtr(u uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&u))
}

// Ptr returns argument i as an unsafe.Pointer.
//
//go:nosplit
func (a *Args) Ptr(i int) unsafe.Pointer {
	if p := a.P[i]; p != nil {
		return p
	}
	return uptrToPtr(a.U[i])
}

// UPtr returns argument i as a uintptr.
func (a *Args) UPtr(i int) uintptr {
	if p := a.P[i]; p != nil {
		return uintptr(p)
	}
	return a.U[i]
}

// Int returns argument i as int.
func (a *Args) Int(i int) int { return int(a.UPtr(i)) }

// Int32 returns argument i as int32.
func (a *Args) Int32(i int) int32 { return int32(a.UPtr(i)) }

// Uint32 returns argument i as uint32.
func (a *Args) Uint32(i int) uint32 { return uint32(a.UPtr(i)) }

// Int16 returns argument i as int16.
func (a *Args) Int16(i int) int16 { return int16(a.UPtr(i)) }

// Uint16 returns argument i as uint16.
func (a *Args) Uint16(i int) uint16 { return uint16(a.UPtr(i)) }

// Int8 returns argument i as int8.
func (a *Args) Int8(i int) int8 { return int8(a.UPtr(i)) }

// Uint8 returns argument i as uint8.
func (a *Args) Uint8(i int) uint8 { return uint8(a.UPtr(i)) }

// Bool returns argument i as bool.
func (a *Args) Bool(i int) bool { return a.UPtr(i) != 0 }

// Ret carries the return value of an indirect function-pointer call.
type Ret struct {
	P unsafe.Pointer
	U uintptr
}

// Ptr returns the result as an unsafe.Pointer.
//
//go:nosplit
func (r Ret) Ptr() unsafe.Pointer {
	if r.P != nil {
		return r.P
	}
	return uptrToPtr(r.U)
}

// UPtr returns the result as a uintptr.
func (r Ret) UPtr() uintptr {
	if r.P != nil {
		return uintptr(r.P)
	}
	return r.U
}

func RetVoid() Ret                { return Ret{} }
func RetPtr(p unsafe.Pointer) Ret { return Ret{P: p} }
func RetUPtr(u uintptr) Ret       { return Ret{U: u} }
func RetInt(v int) Ret            { return Ret{U: uintptr(v)} }
func RetInt32(v int32) Ret        { return Ret{U: uintptr(uint32(v))} }
func RetUint32(v uint32) Ret      { return Ret{U: uintptr(v)} }
func RetInt16(v int16) Ret        { return Ret{U: uintptr(uint16(v))} }
func RetUint16(v uint16) Ret      { return Ret{U: uintptr(v)} }
func RetInt8(v int8) Ret          { return Ret{U: uintptr(uint8(v))} }
func RetUint8(v uint8) Ret        { return Ret{U: uintptr(v)} }
func RetBool(v bool) Ret {
	if v {
		return Ret{U: 1}
	}
	return Ret{}
}

// Handler is the universal dispatch signature for registered indirect functions.
type Handler func(a *Args) Ret

var (
	regMu    sync.Mutex
	nextSlot = 1 // slot 0 reserved so valid tokens are never nil or base
	handlers [maxFuncs]Handler
	names    [maxFuncs]string
)

// Register registers a Go function for indirect dispatch and returns a unique,
// stable unsafe.Pointer token.
func Register(name string, fn Handler) unsafe.Pointer {
	if fn == nil {
		panic("ccall: nil handler for " + name)
	}
	regMu.Lock()
	defer regMu.Unlock()
	if nextSlot >= maxFuncs {
		panic("ccall: function table overflow")
	}
	id := nextSlot
	nextSlot++
	handlers[id] = fn
	names[id] = name
	return unsafe.Pointer(&funcSlots[id])
}

// IsRegistered reports whether fnc is a registered Go function token.
func IsRegistered(fnc unsafe.Pointer) bool {
	if fnc == nil {
		return false
	}
	base := uintptr(unsafe.Pointer(&funcSlots[0]))
	addr := uintptr(fnc)
	if addr <= base || addr >= base+maxFuncs {
		return false
	}
	return handlers[addr-base] != nil
}

// FuncName returns the registered name for fnc, or "" if unregistered.
func FuncName(fnc unsafe.Pointer) string {
	if fnc == nil {
		return ""
	}
	base := uintptr(unsafe.Pointer(&funcSlots[0]))
	addr := uintptr(fnc)
	if addr <= base || addr >= base+maxFuncs {
		return ""
	}
	return names[addr-base]
}

func lookup(fnc unsafe.Pointer) Handler {
	if fnc == nil {
		panic("ccall: call to nil function pointer")
	}
	base := uintptr(unsafe.Pointer(&funcSlots[0]))
	addr := uintptr(fnc)
	if addr <= base || addr >= base+maxFuncs {
		panic(fmt.Sprintf("ccall: unregistered function pointer %p", fnc))
	}
	h := handlers[addr-base]
	if h == nil {
		panic(fmt.Sprintf("ccall: empty slot for function pointer %p", fnc))
	}
	return h
}

// Dispatch invokes a registered function token with arbitrary Args.
func Dispatch(fnc unsafe.Pointer, a *Args) Ret {
	return lookup(fnc)(a)
}
