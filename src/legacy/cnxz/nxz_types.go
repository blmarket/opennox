package cnxz

/*
#include "nxz.h"
*/
import "C"

// Go names of the C structures and tables of nxz.h.
type (
	uint32Vec2    = C.uint32_vec2
	uint32Vec3    = C.uint32_vec3
	nxzEncTable   = C.nxz_enc_table_t
	nxzCompress   = C.nxz_compress_t
	nxzDecLen     = C.nxz_dec_len_t
	nxzDecTable   = C.nxz_dec_table_t
	nxzDecompress = C.nxz_decompress_t
)

var (
	nxzTable1 = &C.nxz_table_1
	nxzTable2 = &C.nxz_table_2
	nxzTable3 = &C.nxz_table_3
	nxzTable4 = &C.nxz_table_4
	nxzTable5 = &C.nxz_table_5
	nxzTable6 = &C.nxz_table_6
	nxzTable7 = &C.nxz_table_7
)
