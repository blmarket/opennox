package cnxz

/*
#include <stdint.h>
#include <stdlib.h>
#include "nxz.h"

void* nxz_decompress_new();
void nxz_decompress_free(void* p);
int nxz_decompress(void* p, uint8_t* a2, int* a3, uint8_t* a4, int* a5);

void* nxz_compress_new();
void nxz_compress_free(void* p);
int nxz_compress(void* a1p, uint8_t* a2p, uint8_t* a3p, int a4p);

nxz_enc_table_t* sub_57DF00(nxz_enc_table_t* this);
void sub57DF70(nxz_enc_table_t* this);
int sub_57DFC0(nxz_enc_table_t* this, int* a2);
*/
import "C"
import (
	"encoding/binary"
	"errors"
	"io"
	"unsafe"

	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// only works on 32bit
var _ = [1]struct{}{}[unsafe.Sizeof(int(0))-4]

func DecompressFile(src, dst string) error {
	if src == "" {
		return errors.New("empty source path")
	}
	if dst == "" {
		return errors.New("empty destination path")
	}
	r, err := ifs.Open(src)
	if err != nil {
		return err
	}
	defer r.Close()
	fi, err := r.Stat()
	if err != nil {
		return err
	}
	srcSz := int(fi.Size() - 4)
	var buf [4]byte
	if _, err = io.ReadFull(r, buf[:4]); err != nil {
		return err
	}
	dstSz := int(binary.LittleEndian.Uint32(buf[:]))

	sbuf, sfree := alloc.Make([]byte{}, srcSz)
	defer sfree()
	_, err = io.ReadFull(r, sbuf)
	if err != nil {
		return err
	}

	dbuf, dfree := alloc.Make([]byte{}, dstSz)
	defer dfree()

	sleft := srcSz
	dleft := dstSz

	d := newDecompressor()
	for sleft > 0 && dleft > 0 {
		if !d.decompress(dbuf[dstSz-dleft:], &dleft, sbuf[srcSz-sleft:], &sleft) {
			break
		}
	}
	d.free()

	w, err := ifs.Create(dst)
	if err != nil {
		return err
	}
	defer w.Close()
	if _, err = w.Write(dbuf); err != nil {
		return err
	}
	return w.Close()
}

func compBufferSize(sz int) int {
	return sz + sz/2 + 32
}

func CompressFile(src, dst string) error {
	if src == "" {
		return errors.New("empty source path")
	}
	if dst == "" {
		return errors.New("empty destination path")
	}
	r, err := ifs.Open(src)
	if err != nil {
		return err
	}
	defer r.Close()
	fi, err := r.Stat()
	if err != nil {
		return err
	}

	srcSz := int(fi.Size())
	sbuf, sfree := alloc.Make([]byte{}, srcSz)
	defer sfree()
	if _, err = io.ReadFull(r, sbuf); err != nil {
		return err
	}

	dbuf, dfree := alloc.Make([]byte{}, compBufferSize(srcSz))
	defer dfree()

	c := newCompressor()
	cnt := 0
	for i := 0; i < srcSz; i += 500000 {
		v := srcSz - i
		if v > 500000 {
			v = 500000
		}
		cnt += c.compress(dbuf[cnt:], sbuf[i:i+v])
	}
	c.free()

	w, err := ifs.Create(dst)
	if err != nil {
		return err
	}
	defer w.Close()

	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:4], uint32(srcSz))
	if _, err := w.Write(buf[:4]); err != nil {
		return err
	}
	if _, err := w.Write(dbuf[:cnt]); err != nil {
		return err
	}
	return w.Close()
}

// decompressor is the decompressor state (nxz_decompress_t), kept between the parts of a stream.
type decompressor struct {
	p unsafe.Pointer
}

func newDecompressor() decompressor {
	return decompressor{p: C.nxz_decompress_new()}
}

func (d decompressor) free() {
	C.nxz_decompress_free(d.p)
}

// decompress decompresses src into dst, as nxz_decompress: *dleft and *sleft are the sizes of dst
// and src. It returns false when it stops at the end of src or dst; it then leaves *dleft and *sleft
// as they are, even if it wrote or read some of them. When it reaches the end of a block, it
// returns true and subtracts the sizes it wrote and read from *dleft and *sleft.
func (d decompressor) decompress(dst []byte, dleft *int, src []byte, sleft *int) bool {
	return C.nxz_decompress(d.p,
		(*C.uchar)(unsafe.SliceData(dst)), (*C.int)(unsafe.Pointer(dleft)),
		(*C.uchar)(unsafe.SliceData(src)), (*C.int)(unsafe.Pointer(sleft)),
	) != 0
}

// compressor is the compressor state (nxz_compress_t), kept between the parts of a stream.
type compressor struct {
	p unsafe.Pointer
}

func newCompressor() compressor {
	return compressor{p: C.nxz_compress_new()}
}

func (c compressor) free() {
	C.nxz_compress_free(c.p)
}

// compress compresses src into dst, as nxz_compress, and returns the size it wrote. dst must have
// room for compBufferSize(len(src)) bytes.
func (c compressor) compress(dst, src []byte) int {
	return int(C.nxz_compress(c.p,
		(*C.uchar)(unsafe.SliceData(dst)),
		(*C.uchar)(unsafe.SliceData(src)),
		C.int(len(src)),
	))
}

// encTable rebuilds the encoder tables from the symbol counts, as the compressor does every 4096
// symbols (sub_57DFC0). It returns the code lengths of the 16 symbol groups and the code (length and
// bits) of each symbol, and halves the counts. Counts must be below 0x8000, as they are in a stream.
func encTable(counts *[274]uint16) (groups [16]int32, codes [274][2]uint16) {
	var t C.nxz_enc_table_t
	C.sub_57DF00(&t)
	defer C.sub57DF70(&t)
	cnt := unsafe.Slice((*uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&t.counts))), len(counts))
	copy(cnt, counts[:])
	var g [16]C.int
	C.sub_57DFC0(&t, &g[0])
	copy(counts[:], cnt)
	for i := range groups {
		groups[i] = int32(g[i])
	}
	tbl := unsafe.Slice((*[2]uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&t.table))), len(codes))
	copy(codes[:], tbl)
	return groups, codes
}
