//go:build !gcov

package gcov

// Dump writes the gcov counters of the C code to their .gcda files. It does nothing without the
// gcov build tag.
func Dump() {}

// Flush adds the gcov counters of the C code to their .gcda files and resets them. It does nothing
// without the gcov build tag.
func Flush() {}
