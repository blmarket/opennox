package legacy

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf16"
	"unsafe"
)

func cByteAt(p unsafe.Pointer, i int) byte {
	return *(*byte)(unsafe.Add(p, i)) //pointeraudit:ignore NUL-terminated C string has no known length.
}

func cUint16At(p unsafe.Pointer, i int) uint16 {
	return *(*uint16)(unsafe.Add(p, i*2)) //pointeraudit:ignore NUL-terminated C string has no known length.
}

// noxPrintfArg converts a printf argument (an integer, a bool or a pointer) to its 32-bit stack slot value.
func noxPrintfArg(a any) uint32 {
	switch v := a.(type) {
	case int:
		return uint32(int32(v))
	case int32:
		return uint32(v)
	case uint32:
		return v
	case uintptr:
		return uint32(v)
	case unsafe.Pointer:
		return uint32(uintptr(v))
	case bool:
		if v {
			return 1
		}
		return 0
	}
	rv := reflect.ValueOf(a)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return uint32(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return uint32(rv.Uint())
	case reflect.Pointer, reflect.UnsafePointer:
		return uint32(rv.Pointer())
	case reflect.Invalid:
		return 0 // untyped nil
	}
	panic(fmt.Sprintf("noxPrintf: unsupported argument type %T", a))
}

// noxPrintfFloat converts a %f printf argument to float64.
func noxPrintfFloat(a any) float64 {
	rv := reflect.ValueOf(a)
	switch rv.Kind() {
	case reflect.Float32, reflect.Float64:
		return rv.Float()
	}
	panic(fmt.Sprintf("noxPrintf: unsupported float argument type %T", a))
}

// noxFormat is the formatter of nox_vsnprintf (wide=false) and nox_vsnwprintf (wide=true). It reads
// the format characters with fmtAt, and returns the output characters (without the terminating NUL).
// Only the wide formatter supports %f.
func noxFormat(wide bool, fmtAt func(i int) uint16, args []any) []uint16 {
	var out []uint16
	emit := func(c uint16) {
		if !wide {
			c &= 0xFF
		}
		out = append(out, c)
	}
	emitStr := func(s string) {
		for i := 0; i < len(s); i++ {
			emit(uint16(s[i]))
		}
	}
	next := 0
	nextArg := func() any {
		if next >= len(args) {
			panic("noxPrintf: not enough arguments")
		}
		a := args[next]
		next++
		return a
	}
	// strArg emits the string pointed by the argument, of wchar2_t if w, or of chars otherwise.
	strArg := func(w bool) {
		p := unsafe.Pointer(uintptr(noxPrintfArg(nextArg())))
		if p == nil {
			emitStr("(null)")
			return
		}
		if w {
			for j := 0; ; j++ {
				c := cUint16At(p, j)
				if c == 0 {
					break
				}
				emit(c)
			}
		} else {
			for j := 0; ; j++ {
				c := cByteAt(p, j)
				if c == 0 {
					break
				}
				emit(uint16(c))
			}
		}
	}
	i := 0
	for {
		ch := fmtAt(i)
		i++
		if ch == 0 {
			break
		}
		if ch != '%' {
			emit(ch)
			continue
		}
		var flag uint16
		width, precision := -1, -1
		ch = fmtAt(i)
		i++
		switch ch {
		case '+', '-', '0':
			flag = ch
			ch = fmtAt(i)
			i++
		}
		for ch >= '0' && ch <= '9' {
			if width < 0 {
				width = 0
			}
			width = width*10 + int(ch-'0')
			ch = fmtAt(i)
			i++
		}
		if ch == '.' {
			ch = fmtAt(i)
			i++
			precision = 0
			for ch >= '0' && ch <= '9' {
				precision = precision*10 + int(ch-'0')
				ch = fmtAt(i)
				i++
			}
		}
		switch ch {
		case 'c':
			emit(uint16(noxPrintfArg(nextArg())))
		case 's':
			strArg(wide)
		case 'S':
			strArg(!wide)
		case 'd', 'i', 'X', 'x', 'o', 'u':
			radix := 10
			switch ch {
			case 'o':
				radix = 8
			case 'x', 'X':
				radix = 16
			}
			// nox_itoa takes an int, so the unsigned values are formatted as signed ones too.
			s := strconv.FormatInt(int64(int32(noxPrintfArg(nextArg()))), radix)
			if ch == 'X' {
				s = strings.ToUpper(s)
			}
			n := len(s)
			if precision > 0 {
				n = precision
			}
			for j := 0; j < width-n; j++ {
				if flag == '0' {
					emit('0')
				} else {
					emit(' ')
				}
			}
			for j := 0; j < precision-len(s); j++ {
				emit('0')
			}
			emitStr(s)
		case 'f':
			if !wide {
				panic(fmt.Sprintf("noxPrintf: unhandled format character: '%c'", ch))
			}
			prec := 5
			if precision > 0 {
				prec = precision
			}
			switch v := noxPrintfFloat(nextArg()); {
			case math.IsNaN(v):
				if math.Signbit(v) {
					emitStr("-nan")
				} else {
					emitStr("nan")
				}
			case math.IsInf(v, 1):
				emitStr("inf")
			case math.IsInf(v, -1):
				emitStr("-inf")
			default:
				// snprintf wrote into a 32-byte buffer including the NUL.
				// A float64 has at most 1074 fractional decimal digits.
				s := strconv.FormatFloat(v, 'f', min(prec, 1074), 64)
				emitStr(s[:min(len(s), 31)])
			}
		case '%':
			emit('%')
		case '!':
			emit('!')
		default:
			panic(fmt.Sprintf("noxPrintf: unhandled format character: '%c'", rune(ch)))
		}
	}
	return out
}

// noxFmtReader reads the characters of the format: a Go string, or a C string (of chars, or of
// wchar2_t if wide).
func noxFmtReader(wide bool, format any) func(i int) uint16 {
	if str, ok := format.(string); ok {
		if !wide {
			return func(i int) uint16 {
				if i >= len(str) {
					return 0
				}
				return uint16(str[i])
			}
		}
		f := utf16.Encode([]rune(str))
		return func(i int) uint16 {
			if i >= len(f) {
				return 0
			}
			return f[i]
		}
	}
	p := unsafe.Pointer(uintptr(noxPrintfArg(format)))
	if wide {
		return func(i int) uint16 { return cUint16At(p, i) }
	}
	return func(i int) uint16 { return uint16(cByteAt(p, i)) }
}

// noxSprintf is nox_sprintf: it formats the format (a Go string, or a C string) with args into dst,
// and returns the length of the result (without the NUL).
func noxSprintf(dst unsafe.Pointer, format any, args ...any) int {
	out := noxFormat(false, noxFmtReader(false, format), args)
	buf := unsafe.Slice((*byte)(dst), len(out)+1)
	for i, c := range out {
		buf[i] = byte(c)
	}
	buf[len(out)] = 0
	return len(out)
}

// noxSwprintf is nox_swprintf: it formats the format (a Go string, or a wchar2_t string) with args
// into dst, and returns the length of the result (without the NUL).
func noxSwprintf(dst unsafe.Pointer, format any, args ...any) int {
	out := noxFormat(true, noxFmtReader(true, format), args)
	buf := unsafe.Slice((*uint16)(dst), len(out)+1)
	copy(buf, out)
	buf[len(out)] = 0
	return len(out)
}

// noxSprintfG is noxSprintf with a Go string format.
func noxSprintfG(dst unsafe.Pointer, format string, args ...any) int {
	return noxSprintf(dst, format, args...)
}

// noxSwprintfG is noxSwprintf with a Go string format.
func noxSwprintfG(dst unsafe.Pointer, format string, args ...any) int {
	return noxSwprintf(dst, format, args...)
}
