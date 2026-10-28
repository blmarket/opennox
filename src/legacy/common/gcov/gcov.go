//go:build gcov

// Package gcov writes the gcov counters of the C code of a coverage build (built with the gcov tag
// and CGO_CFLAGS=--coverage). Go exits without running the C exit handlers, so the counters are
// only written when Dump or Flush is called.
package gcov

/*
extern void __gcov_dump(void);
extern void __gcov_reset(void);
*/
import "C"

// Dump writes the gcov counters of the C code to their .gcda files.
func Dump() {
	C.__gcov_dump()
}

// Flush adds the gcov counters of the C code to their .gcda files and resets them, so that the
// counts so far are kept if the process crashes.
func Flush() {
	C.__gcov_dump()
	C.__gcov_reset()
}
