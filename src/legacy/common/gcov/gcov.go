// Package gcov previously flushed gcov counters for C code coverage builds.
// All legacy C sources have been migrated to Go, so Dump and Flush are no-ops.
package gcov

// Dump is a no-op now that no C sources remain.
func Dump() {}

// Flush is a no-op now that no C sources remain.
func Flush() {}
