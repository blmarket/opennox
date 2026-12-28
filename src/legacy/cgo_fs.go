package legacy

import (
	"errors"
	"io"
	"os"
	"sync"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

var files struct {
	sync.RWMutex
	byHandle map[unsafe.Pointer]*binfile.File
}

func nox_fs_root() *int8 {
	return internCStr(datapath.Data())
}

func nox_fs_normalize(path *int8) *int8 {
	out := ifs.Normalize(GoString(path))
	return CString(out)
}

func nox_fs_remove(path *int8) bool {
	return ifs.Remove(GoString(path)) == nil
}

func nox_fs_mkdir(path *int8) bool {
	return ifs.Mkdir(GoString(path)) == nil
}

func nox_fs_set_workdir(path *int8) bool {
	return ifs.Chdir(GoString(path)) == nil
}

func nox_fs_copy(src, dst *int8) bool {
	return ifs.Copy(GoString(src), GoString(dst)) == nil
}

func nox_fs_move(src, dst *int8) bool {
	return ifs.Rename(GoString(src), GoString(dst)) == nil
}

func convWhence(mode int) int {
	var whence int
	switch int32(mode) {
	case SEEK_SET:
		whence = io.SeekStart
	case SEEK_CUR:
		whence = io.SeekCurrent
	case SEEK_END:
		whence = io.SeekEnd
	default:
		panic("unsupported seek mode")
	}
	return whence
}

func nox_fs_fseek(f *FILE, off int32, mode int) int {
	fp := fileByHandle(f)
	_, err := fp.Seek(int64(off), convWhence(mode))
	if err != nil {
		return -1
	}
	return 0
}

func nox_fs_ftell(f *FILE) int32 {
	fp := fileByHandle(f)
	off, err := fp.Seek(0, io.SeekCurrent)
	if err != nil {
		e := int64(-1)
		return int32(e)
	}
	return int32(off)
}

func nox_fs_fsize(f *FILE) int32 {
	fp := fileByHandle(f)
	size, err := fp.Size()
	if err != nil {
		e := int64(-1)
		return int32(e)
	}
	return int32(size)
}

func nox_fs_fread(f *FILE, dst unsafe.Pointer, sz int) int {
	fp := fileByHandle(f)
	n, _ := fp.Read(unsafe.Slice((*byte)(dst), sz))
	return n
}

func nox_fs_fwrite(f *FILE, dst unsafe.Pointer, sz int) int {
	fp := fileByHandle(f)
	n, _ := fp.Write(unsafe.Slice((*byte)(dst), sz))
	return n
}

func nox_fs_fgets(f *FILE, dst *int8, sz int) bool {
	fp := fileByHandle(f)
	out, err := fp.ReadString()
	if err != nil && !errors.Is(err, io.EOF) {
		return false
	}
	StrCopy(dst, sz, string(out))
	return bool(!errors.Is(err, io.EOF))
}

func nox_fs_fputs(f *FILE, str *int8) int {
	fp := fileByHandle(f)
	n, err := fp.WriteString(GoString(str))
	if err != nil {
		return -1
	}
	return n
}

func nox_fs_feof(f *FILE) bool {
	fp := fileByHandle(f)
	return fp.Err == io.EOF
}

func fileByHandle(f *FILE) *binfile.File {
	h := unsafe.Pointer(f)
	handles.AssertValidPtr(h)
	files.RLock()
	fp := files.byHandle[h]
	files.RUnlock()
	return fp
}

func nox_fs_close(f *FILE) {
	if f == nil {
		return
	}
	h := unsafe.Pointer(f)
	handles.AssertValidPtr(h)
	files.Lock()
	defer files.Unlock()
	fp := files.byHandle[h]
	if fp != nil {
		_ = fp.Close()
		delete(files.byHandle, h)
	}
}

func Nox_fs_close(f *FILE) {
	nox_fs_close(f)
}

func NewFileHandle(f *binfile.File) *FILE {
	if f.Handle != nil {
		return (*FILE)(f.Handle)
	}
	f.Handle = handles.NewPtr()
	files.Lock()
	defer files.Unlock()
	if files.byHandle == nil {
		files.byHandle = make(map[unsafe.Pointer]*binfile.File)
	}
	files.byHandle[f.Handle] = f
	return (*FILE)(f.Handle)
}

func nox_fs_access(path *int8, mode int) int {
	_, err := ifs.Stat(GoString(path))
	if os.IsNotExist(err) {
		return -1
	} else if err != nil {
		return -2
	}
	return 0
}

func nox_fs_open(path *int8) *FILE {
	f, err := ifs.Open(GoString(path))
	if err != nil {
		return nil
	}
	return NewFileHandle(binfile.NewFile(f))
}

func nox_fs_open_text(path *int8) *FILE {
	f, err := ifs.Open(GoString(path))
	if err != nil {
		return nil
	}
	return NewFileHandle(binfile.NewTextFile(f))
}

func nox_fs_create(path *int8) *FILE {
	f, err := ifs.Create(GoString(path))
	if err != nil {
		return nil
	}
	return NewFileHandle(binfile.NewFile(f))
}

func nox_fs_create_text(path *int8) *FILE {
	f, err := ifs.Create(GoString(path))
	if err != nil {
		return nil
	}
	return NewFileHandle(binfile.NewTextFile(f))
}

func nox_fs_open_rw(path *int8) *FILE {
	f, err := ifs.OpenFile(GoString(path), os.O_RDWR)
	if err != nil {
		return nil
	}
	return NewFileHandle(binfile.NewFile(f))
}
