package legacy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of the file search of compat.c (FindFirstFileA, FindNextFileA, FindClose). The
// expected values are those of the original C code.

// findAll378 returns the names, attributes and sizes of the files found for the pattern, or nil if
// none are.
func findAll378(t *testing.T, pattern string) []any {
	p := append([]byte(pattern), 0)
	var fd WIN32_FIND_DATAA
	h := FindFirstFileA(&p[0], &fd)
	if int(h) == -1 {
		return nil
	}
	var res []any
	for {
		n := strings.IndexByte(string(fd.cFileName[:]), 0)
		res = append(res, string(fd.cFileName[:n]), fd.FileAttributes, fd.nFileSizeLow, fd.nFileSizeHigh)
		require.Zero(t, fd.dwReserved0)
		require.Zero(t, fd.ftLastWriteTime)
		fd = WIN32_FIND_DATAA{FileAttributes: 0xFFFF}
		if FindNextFileA(h, &fd) == 0 {
			break
		}
	}
	require.Equal(t, uint32(0xFFFF), fd.FileAttributes)
	require.Equal(t, 0, FindNextFileA(h, &fd))
	FindClose(h)
	return res
}

func TestFindFile378(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.dat"), nil, 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".hidden"), []byte("x"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "c[1].txt"), []byte("ab"), 0644))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "sub"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sub", "z.txt"), []byte("zzz"), 0644))

	all := []any{
		"a.txt", uint32(0x80), uint32(5), uint32(0),
		"b.dat", uint32(0x80), uint32(0), uint32(0),
		"c[1].txt", uint32(0x80), uint32(2), uint32(0),
		"sub", uint32(0x10), uint32(0), uint32(0),
	}
	got := findAll378(t, dir+"/*")
	require.Len(t, got, len(all))
	got[14] = uint32(0) // (the size of a directory is of the file system)
	require.Equal(t, all, got)
	got = findAll378(t, dir+"/*.*")
	got[14] = uint32(0)
	require.Equal(t, all, got)
	got = findAll378(t, strings.ReplaceAll(dir, "/", "\\")+"\\*")
	got[14] = uint32(0)
	require.Equal(t, all, got)

	require.Equal(t, []any{"a.txt", uint32(0x80), uint32(5), uint32(0), "c[1].txt", uint32(0x80), uint32(2), uint32(0)}, findAll378(t, dir+"/*.txt"))
	require.Equal(t, []any{"a.txt", uint32(0x80), uint32(5), uint32(0)}, findAll378(t, dir+"/?.txt"))
	require.Equal(t, []any{".hidden", uint32(0x80), uint32(1), uint32(0)}, findAll378(t, dir+"/.h*"))
	require.Equal(t, []any{"z.txt", uint32(0x80), uint32(3), uint32(0)}, findAll378(t, dir+"/*/*.txt"))
	got = findAll378(t, dir+"/sub")
	require.Len(t, got, 4)
	require.Equal(t, []any{"sub", uint32(0x10)}, got[:2])
	require.Equal(t, []any{"a.txt", uint32(0x80), uint32(5), uint32(0)}, findAll378(t, dir+"/a.txt"))
	require.Nil(t, findAll378(t, dir+"/nothing*"))
	require.Nil(t, findAll378(t, dir+"/missing"))
	require.Nil(t, findAll378(t, dir+"/c[1].txt"))
}

func TestFindFile378NegatedClass(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.txt", "b.txt"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0644))
	}

	// The original glob(3) search treats a leading ! as class negation.
	require.Equal(t, []any{"b.txt", uint32(0x80), uint32(0), uint32(0)}, findAll378(t, dir+"/[!a].txt"))

	require.NoError(t, os.WriteFile(filepath.Join(dir, "!.txt"), nil, 0644))
	// Both [ and ! are literal members of this class.
	require.Equal(t, []any{"!.txt", uint32(0x80), uint32(0), uint32(0)}, findAll378(t, dir+"/[[!].txt"))
}

func TestFindFile378LiteralClosingBracket(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "c[1].txt"), nil, 0644))

	// In glob(3), a closing bracket is literal when it starts a class.
	require.Equal(t, []any{"c[1].txt", uint32(0x80), uint32(0), uint32(0)}, findAll378(t, dir+"/c[[]1[]].txt"))
}

func TestFindFile378ClassSyntax(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"-.txt", "2.txt", "[.txt", "a.txt"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0644))
	}
	for pattern, name := range map[string]string{
		"[-z].txt":        "-.txt",
		"[z-].txt":        "-.txt",
		"[[:digit:]].txt": "2.txt",
		"[.txt":           "[.txt",
	} {
		t.Run(pattern, func(t *testing.T) {
			require.Equal(t, []any{name, uint32(0x80), uint32(0), uint32(0)}, findAll378(t, dir+"/"+pattern))
		})
	}
}

func TestFindFile378BytePatterns(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"é.txt", "a.txt", "!.txt"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0644))
	}
	// In the C locale glob counts bytes. A reversed range contributes no
	// members, and ! at the start of a class always indicates negation.
	require.Equal(t, []string{filepath.Join(dir, "é.txt")}, globNoEscape(dir+"/??.txt"))
	require.Equal(t, []string{filepath.Join(dir, "a.txt")}, globNoEscape(dir+"/[az-a].txt"))
	require.Empty(t, globNoEscape(dir+"/[!].txt"))
	// These Go regexp extensions are unknown to glob(3).
	require.Empty(t, globNoEscape(dir+"/[[:word:]].txt"))
	require.Empty(t, globNoEscape(dir+"/[[:ascii:]].txt"))
}

func TestFindFile378LiteralDirectory(t *testing.T) {
	dir := t.TempDir()
	// glob preserves the last component, including an empty one after '/'.
	for _, suffix := range []string{"", ".", ".."} {
		got := findAll378(t, dir+"/"+suffix)
		require.Len(t, got, 4)
		require.Equal(t, []any{suffix, uint32(0x10)}, got[:2])
	}
}

func TestMapRuleName(t *testing.T) {
	for file, want := range map[string]string{"Custom.Mode.rul": "Custom.Mode", "ARENA.rul": "", "User.RUL": "", ".rul": ""} {
		var fd WIN32_FIND_DATAA
		fillFindData(filepath.Join(t.TempDir(), file), &fd)
		require.Equal(t, want, mapRuleName(&fd, "arena"), file)
	}
}

func TestGlobPlayerExtension(t *testing.T) {
	for _, windows := range []bool{false, true} {
		re, err := globComponent("*.plr", windows)
		require.NoError(t, err)
		require.Equal(t, windows, re.MatchString("Hero.PLR"))
		require.True(t, re.MatchString("Hero.plr"))
		require.False(t, re.MatchString("Hero.plr.bak"))
	}
}
