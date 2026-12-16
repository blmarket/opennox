package legacy

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unsafe"

	"github.com/opennox/libs/ifs"
)

// The file search of compat.c (of the Windows API, by glob), ported to Go. It is of all the systems
// now, of the same semantics.

// findFile is the state of a file search: its paths, and the index of the next one.
type findFile struct {
	paths []string
	idx   int
}

var findFiles struct {
	sync.Mutex
	last uintptr
	byID map[uintptr]*findFile
}

// fillFindData sets the data of the file of the path.
func fillFindData(p string, fd *WIN32_FIND_DATAA) {
	*fd = WIN32_FIND_DATAA{}
	fd.FileAttributes = 0x80 // FILE_ATTRIBUTE_NORMAL
	if fi, err := os.Stat(p); err == nil {
		if fi.IsDir() {
			fd.FileAttributes = 0x10 // FILE_ATTRIBUTE_DIRECTORY
		}
		sz := uint64(fi.Size())
		fd.nFileSizeHigh = uint32(sz >> 32)
		fd.nFileSizeLow = uint32(sz)
	}
	copy(fd.cFileName[:len(fd.cFileName)-1], filepath.Base(p))
}

// globNoEscape is glob(3) of GLOB_NOESCAPE: the paths of the pattern, sorted, with no backslash
// escapes, and with no match of a leading dot by a wildcard.
func globNoEscape(pattern string) []string {
	pat := pattern
	// glob(3) accepts ! for class negation, while filepath.Glob requires ^.
	// Skip the rest of each class so [! inside a class stays literal.
	if strings.Contains(pat, "[!") {
		buf := []byte(pat)
		inClass := false
		for i, c := range buf {
			switch c {
			case '[':
				if !inClass && i+1 < len(buf) && buf[i+1] == '!' {
					buf[i+1] = '^'
				}
				inClass = true
			case ']':
				inClass = false
			}
		}
		pat = string(buf)
	}
	if filepath.Separator == '/' {
		// Escapes the backslashes, for filepath.Glob (which has no escapes on Windows).
		pat = strings.ReplaceAll(pat, `\`, `\\`)
	}
	matches, err := filepath.Glob(pat)
	if err != nil {
		return nil
	}
	pparts := strings.Split(filepath.ToSlash(filepath.Clean(pattern)), "/")
	var res []string
	for _, m := range matches {
		mparts := strings.Split(filepath.ToSlash(m), "/")
		ok := len(mparts) == len(pparts)
		for i := 0; ok && i < len(mparts); i++ {
			if strings.HasPrefix(mparts[i], ".") && !strings.HasPrefix(pparts[i], ".") {
				ok = false
			}
		}
		if ok {
			res = append(res, m)
		}
	}
	// (Sorted as by glob, of the whole paths.)
	sort.Strings(res)
	return res
}

// FindFirstFileA starts the search of the files of the pattern a1, and sets the data of the first
// one. It returns the handle of the search, or -1 if no file is found.
func FindFirstFileA(a1 *byte, f *WIN32_FIND_DATAA) uintptr {
	converted := ifs.Normalize(GoStringP(unsafe.Pointer(a1)))
	// glob is close enough to the semantics
	if strings.HasSuffix(converted, ".*") {
		converted = converted[:len(converted)-2]
	}
	paths := globNoEscape(converted)
	if len(paths) == 0 {
		return ^uintptr(0)
	}
	ff := &findFile{paths: paths}
	fillFindData(ff.paths[ff.idx], f)
	ff.idx++
	findFiles.Lock()
	defer findFiles.Unlock()
	if findFiles.byID == nil {
		findFiles.byID = make(map[uintptr]*findFile)
	}
	findFiles.last++
	h := findFiles.last
	findFiles.byID[h] = ff
	return h
}

// FindNextFileA sets the data of the next file of the search h. It returns 0 if there are none.
func FindNextFileA(h uintptr, f *WIN32_FIND_DATAA) int {
	findFiles.Lock()
	ff := findFiles.byID[h]
	findFiles.Unlock()
	if ff == nil || ff.idx >= len(ff.paths) {
		return 0
	}
	fillFindData(ff.paths[ff.idx], f)
	ff.idx++
	return 1
}

// FindClose ends the search h.
func FindClose(h uintptr) {
	findFiles.Lock()
	delete(findFiles.byID, h)
	findFiles.Unlock()
}

// WIN32_FIND_DATAA is the data of a found file (of the Windows API).
type WIN32_FIND_DATAA struct {
	FileAttributes     uint32
	ftCreationTime     FILETIME
	ftLastAccessTime   FILETIME
	ftLastWriteTime    FILETIME
	nFileSizeHigh      uint32
	nFileSizeLow       uint32
	dwReserved0        uint32
	dwReserved1        uint32
	cFileName          [260]byte // MAX_PATH
	cAlternateFileName [14]byte
}

var _ = [1]struct{}{}[320-unsafe.Sizeof(WIN32_FIND_DATAA{})]

// FILETIME is a time of a file (of the Windows API).
type FILETIME struct {
	dwLowDateTime  uint32
	dwHighDateTime uint32
}
