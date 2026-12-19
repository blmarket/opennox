package legacy

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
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
	_, name := filepath.Split(p)
	copy(fd.cFileName[:len(fd.cFileName)-1], name)
}

// A leading ] belongs to the class. Consume named classes such as [:digit:]
// as a unit so their closing bracket doesn't terminate the outer class.
var globNamedClass = regexp.MustCompile(`^\[:[a-z]+:\]`)

// globBracket translates a bracket expression to a regexp, returning the
// number of bytes consumed. An unmatched opening bracket is literal.
func globBracket(part string) (string, int) {
	i := 1
	neg := i < len(part) && (part[i] == '!' || part[i] == '^')
	if neg {
		i++
	}
	var b strings.Builder
	b.WriteByte('[')
	if neg {
		b.WriteByte('^')
	}
	// File names cannot contain NUL. Include it so an empty range is valid.
	b.WriteString(`\x00`)
	start := i
	for i < len(part) {
		if part[i] == ']' && i != start {
			b.WriteByte(']')
			return b.String(), i + 1
		}
		if part[i] == '[' {
			if class := globNamedClass.FindString(part[i:]); class != "" {
				// Go regexp also accepts two non-POSIX names.
				if class == "[:ascii:]" || class == "[:word:]" {
					return "", 0
				}
				b.WriteString(class)
				i += len(class)
				continue
			}
		}
		lo := part[i]
		i++
		if i+1 < len(part) && part[i] == '-' && part[i+1] != ']' {
			hi := part[i+1]
			i += 2
			if lo <= hi {
				fmt.Fprintf(&b, `\x%02x-\x%02x`, lo, hi)
			}
		} else {
			fmt.Fprintf(&b, `\x%02x`, lo)
		}
	}
	return `\[`, 1
}

// globBytes maps each byte to one rune so regexp matches bytes as glob(3)
// does in the C locale, including for non-UTF-8 file names.
func globBytes(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] >= 128 {
			var b strings.Builder
			b.WriteString(s[:i])
			for ; i < len(s); i++ {
				b.WriteRune(rune(s[i]))
			}
			return b.String()
		}
	}
	return s
}

func globComponent(part string, foldCase bool) (*regexp.Regexp, error) {
	var b strings.Builder
	if foldCase {
		b.WriteString("(?i)")
	}
	b.WriteString("(?s)^")
	for len(part) > 0 {
		switch part[0] {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteByte('.')
		case '[':
			class, n := globBracket(part)
			if n == 0 {
				return nil, filepath.ErrBadPattern
			}
			b.WriteString(class)
			part = part[n:]
			continue
		default:
			b.WriteString(regexp.QuoteMeta(string(rune(part[0]))))
		}
		part = part[1:]
	}
	b.WriteByte('$')
	return regexp.Compile(b.String())
}

// globNoEscape matches each component separately so wildcards cannot cross
// separators or match a leading dot. Literal components require no directory scan.
func globNoEscape(pattern string) []string {
	if pattern == "" {
		return nil
	}
	// Preserve the final component and symlink traversal of literal paths.
	if !strings.ContainsAny(pattern, "*?[") {
		if _, err := os.Lstat(pattern); err != nil {
			return nil
		}
		return []string{pattern}
	}
	pattern = filepath.Clean(pattern)
	root := filepath.VolumeName(pattern)
	if filepath.IsAbs(pattern) {
		root += string(filepath.Separator)
	}
	paths := []string{root}
	for _, part := range strings.Split(pattern[len(root):], string(filepath.Separator)) {
		if !strings.ContainsAny(part, "*?[") {
			var next []string
			for _, dir := range paths {
				p := filepath.Join(dir, part)
				if _, err := os.Lstat(p); err == nil {
					next = append(next, p)
				}
			}
			paths = next
			continue
		}
		re, err := globComponent(part, runtime.GOOS == "windows")
		if err != nil {
			return nil
		}
		var next []string
		for _, dir := range paths {
			entries, _ := os.ReadDir(filepath.Clean(dir))
			for _, e := range entries {
				name := e.Name()
				if name[0] == '.' && part[0] != '.' {
					continue
				}
				if re.MatchString(globBytes(name)) {
					next = append(next, filepath.Join(dir, name))
				}
			}
		}
		paths = next
	}
	sort.Strings(paths)
	return paths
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
