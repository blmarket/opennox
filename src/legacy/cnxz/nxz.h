#ifndef NOX_CNXZ_NXZ_H
#define NOX_CNXZ_NXZ_H

#include <stdint.h>

typedef struct {
	uint32_t v1;
	uint32_t v2;
} uint32_vec2;

typedef struct {
	uint32_t v1;
	uint32_t v2;
	uint32_t v3;
} uint32_vec3;

// Decoder tables (nxz_decomp.c).
extern uint32_vec2 nxz_table_1[272]; // extra bits and base of the lengths of symbols 264..271
extern uint32_vec2 nxz_table_2[9];   // bits and base of the distance ranges, from -1
extern uint8_t nxz_table_3[548];     // initial symbols by code
extern uint32_t nxz_table_4[32];     // initial bits and base of the symbol groups

// Encoder tables (nxz_comp.c).
extern uint32_vec2 nxz_table_5[128]; // bits and code of the distances, by 512
extern uint32_t nxz_table_6[274];    // initial code (length, bits) of the symbols
extern uint32_vec3 nxz_table_7[16];  // symbol, extra bits and their base of the lengths 8..517

// Huffman encoder tables (sub_57DF00).
typedef struct nxz_enc_table_t {
	uint32_t counts;    // 0, 0; uint16_t[274] symbol counts (sub57DD90)
	uint32_t countdown; // 1, 4
	uint32_t table;     // 2, 8; copy of nxz_table_6
} nxz_enc_table_t;
_Static_assert(sizeof(nxz_enc_table_t) == 12, "wrong size of nxz_enc_table_t structure!");

// Compressor state (nxz_compress_new).
typedef struct nxz_compress_t {
	void* window;        // 0, 0; 0x10000 bytes
	void* pos;           // 1, 4
	nxz_enc_table_t enc; // 2, 8
	void* hash;          // 5, 20; 0x10000 bytes, uint16_t entries
} nxz_compress_t;
_Static_assert(sizeof(nxz_compress_t) == 24, "wrong size of nxz_compress_t structure!");

typedef struct nxz_dec_len_t {
	uint32_t bits; // 0, 0
	uint32_t base; // 1, 4
} nxz_dec_len_t;
_Static_assert(sizeof(nxz_dec_len_t) == 8, "wrong size of nxz_dec_len_t structure!");

// Huffman decoder tables (sub57E8A0).
typedef struct nxz_dec_table_t {
	uint32_t counts;        // 0, 0; uint16_t[274] symbol counts (sub57DD90)
	nxz_dec_len_t lens[16]; // 1, 4; copy of nxz_table_4
	uint32_t table;         // 33, 132; copy of nxz_table_3
} nxz_dec_table_t;
_Static_assert(sizeof(nxz_dec_table_t) == 136, "wrong size of nxz_dec_table_t structure!");

// Decompressor state (nxz_decompress_new).
typedef struct nxz_decompress_t {
	uint32_t window;     // 0, 0; 0x10000 bytes
	uint32_t pos;        // 1, 4
	nxz_dec_table_t dec; // 2, 8
	uint32_t bit_buf;    // 36, 144
	uint32_t bit_cnt;    // 37, 148
} nxz_decompress_t;
_Static_assert(sizeof(nxz_decompress_t) == 152, "wrong size of nxz_decompress_t structure!");

#endif // NOX_CNXZ_NXZ_H
