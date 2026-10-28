#ifndef NOX_DEFS_H
#define NOX_DEFS_H

#include "memfile.h"
#include <ctype.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <wctype.h>

#define NOX_DEFAULT_WIDTH 640
#define NOX_DEFAULT_HEIGHT 480
#define NOX_DEFAULT_DEPTH 16

#ifdef NOX_HIGH_RES
#define NOX_MAX_WIDTH 3840
#define NOX_MAX_HEIGHT 2160
#define NOX_CLIENT_VERS_CODE 0x000F039A
#else // NOX_HIGH_RES
#define NOX_MAX_WIDTH 1024
#define NOX_MAX_HEIGHT 768
#define NOX_CLIENT_VERS_CODE 0x0001039A
#endif // NOX_HIGH_RES

#define NOX_PLAYER_MAX_LEVEL 10

#include "common/platform/platform.h"
#include "memmap.h"

#include "nox_wchar.h"
#include "noxstring.h"
#include "static_assert.h"

#include "client__gui__window.h"
#include "common/alloc/classes/alloc_class.h"

// '...' differs in levels of indirection from '... *'
#pragma warning(disable : 4047)

// incompatible types - from '... *' to '... *'
#pragma warning(disable : 4133)

// '...' undefined; assuming extern returning int
#pragma warning(disable : 4013)

// signed/unsigned mismatch
#pragma warning(disable : 4018)

// conversion from '...' to '...', possible loss of data
#pragma warning(disable : 4244)

// truncation from '...' to '...'
#pragma warning(disable : 4305)

// integral size mismatch in argument; conversion supplied
#pragma warning(disable : 4761)

#pragma warning(disable : 4028 4024 4700 4026 4070 4142 4022 4098 4113 4146 4090 4172 4101)

// For now bools are kept 1-byte long
//_Static_assert(sizeof(bool) == 4, "boolean values must be aligned to 32-bit int");

void nox_exit(int exitCode);

static void memset32(uint32_t* x, uint32_t y, size_t z) {
	while (z--)
		*x++ = y;
}

static float COERCE_FLOAT(uint32_t x) { return *(float*)&x; }

/* 293 */
typedef struct nox_player_polygon_check_data {
	int field_0[35];
} nox_player_polygon_check_data;

/* 300 */
typedef struct pixel888 {
	char field_0;
	char field_1;
	char field_2;
} pixel888;

/* 301 */
typedef struct pixel8888 {
	char field_0;
	char field_1;
	char field_2;
	char field_3;
} pixel8888;

/* 302 */
typedef struct float2 {
	float field_0;
	float field_4;
} float2;

/* 303 */
typedef struct float4 {
	float field_0;
	float field_4;
	float field_8;
	float field_C;
} float4;

/* 306 */
typedef struct int2 {
	int field_0;
	int field_4;
} int2;

/* 307 */
typedef struct int4 {
	int field_0;
	int field_4;
	int field_8;
	int field_C;
} int4;

typedef struct {
	int x;
	int y;
} nox_point;

typedef struct {
	float x;
	float y;
} nox_pointf;

typedef struct {
	int min_x;
	int min_y;
	int max_x;
	int max_y;
} nox_rect;

static inline int noxCopyRect(nox_rect* lprcDst, const nox_rect* lprcSrc) {
	*lprcDst = *lprcSrc;
	return true;
}
static inline int noxSetRect(nox_rect* lprc, int xLeft, int yTop, int xRight, int yBottom) {
	lprc->min_x = xLeft;
	lprc->min_y = yTop;
	lprc->max_x = xRight;
	lprc->max_y = yBottom;
	return true;
}

typedef struct nox_video_bag_image_t nox_video_bag_image_t;
int nox_video_bag_image_type(nox_video_bag_image_t* img);

typedef struct {
	char name[32]; // 0, 0
	nox_video_bag_image_t** data_32; // 8, 32
	int field_36; // 9, 36
	int field_40; // 10, 40
	uint16_t field_44; // 11, 44
	uint16_t field_46; // 11, 46
	uint32_t color_48; // 12, 48
	uint8_t field_52; // 13, 52
	uint8_t field_53; // 13, 53
	uint8_t field_54; // 13, 54
	uint8_t field_55; // 13, 55
	uint8_t field_56; // 14, 56
	uint8_t field_57; // 14, 57
	uint8_t field_58; // 14, 58
	uint8_t field_59; // 14, 59
} nox_tileDef_t;
_Static_assert(sizeof(nox_tileDef_t) == 60, "wrong size of nox_tileDef_t structure!");

typedef struct nox_mapgen_room_t nox_mapgen_room_t;

// mapgen: WEAPON/ARMOR entry of a weapon or armor set
typedef struct nox_mapgen_itemSet_t {
	char name[60];                     // 0, 0
	char obj_type[60];                 // 15, 60; object type name or "TEMPLATE"
	char* lists[4];                    // 30, 120; arrays of char[60]: EFFECTIVENESS/QUALITY, MATERIAL, PRIMARY_ENCHANTMENT, SECONDARY_ENCHANTMENT
	int list_cnt[4];                   // 34, 136
	struct nox_mapgen_itemSet_t* next; // 38, 152
} nox_mapgen_itemSet_t;
_Static_assert(sizeof(nox_mapgen_itemSet_t) == 156, "wrong size of nox_mapgen_itemSet_t structure!");

// mapgen: one entry of a CONTAINS list
typedef struct nox_mapgen_containsEntry_t {
	uint32_t kind; // 0, 0
	char name[60]; // 1, 4
} nox_mapgen_containsEntry_t;
_Static_assert(sizeof(nox_mapgen_containsEntry_t) == 64, "wrong size of nox_mapgen_containsEntry_t structure!");

// mapgen: CONTAINS block (alternatives separated by OR)
typedef struct nox_mapgen_contains_t {
	int chance;                             // 0, 0
	nox_mapgen_containsEntry_t entries[32]; // 1, 4
	int cnt;                                // 513, 2052
	struct nox_mapgen_contains_t* next;     // 514, 2056
} nox_mapgen_contains_t;
_Static_assert(sizeof(nox_mapgen_contains_t) == 2060, "wrong size of nox_mapgen_contains_t structure!");

// mapgen: FOREACH block
typedef struct nox_mapgen_foreach_t {
	uint32_t type_id;                  // 0, 0
	nox_mapgen_contains_t* contains;   // 1, 4
	struct nox_mapgen_foreach_t* next; // 2, 8
} nox_mapgen_foreach_t;
_Static_assert(sizeof(nox_mapgen_foreach_t) == 12, "wrong size of nox_mapgen_foreach_t structure!");

// mapgen: entry of a DECOR_SET
typedef struct nox_mapgen_decorItem_t {
	uint32_t kind;                         // 0, 0
	char name[60];                         // 1, 4
	uint32_t use_density;                  // 16, 64
	int min;                               // 17, 68
	int max;                               // 18, 72
	float density;                         // 19, 76
	nox_mapgen_contains_t* contains;       // 20, 80
	nox_mapgen_foreach_t* foreach;         // 21, 84
	struct nox_mapgen_decorItem_t* next;   // 22, 88
	struct nox_mapgen_decorItem_t* link_a; // 23, 92
	struct nox_mapgen_decorItem_t* link_b; // 24, 96
} nox_mapgen_decorItem_t;
_Static_assert(sizeof(nox_mapgen_decorItem_t) == 100, "wrong size of nox_mapgen_decorItem_t structure!");

// mapgen: DECOR_SET
typedef struct nox_mapgen_decorSet_t {
	int min;                            // 0, 0
	int max;                            // 1, 4
	nox_mapgen_decorItem_t* items;      // 2, 8
	int items_cnt;                      // 3, 12
	uint32_t field_16;                  // 4, 16
	struct nox_mapgen_decorSet_t* next; // 5, 20
} nox_mapgen_decorSet_t;
_Static_assert(sizeof(nox_mapgen_decorSet_t) == 24, "wrong size of nox_mapgen_decorSet_t structure!");

// mapgen: inner decoration of a WALL_FLOOR
typedef struct nox_mapgen_wallFloorItem_t {
	uint32_t kind;                           // 0, 0
	char wall[60];                           // 1, 4
	char floor[60];                          // 16, 64
	struct nox_mapgen_wallFloorItem_t* next; // 31, 124
} nox_mapgen_wallFloorItem_t;
_Static_assert(sizeof(nox_mapgen_wallFloorItem_t) == 128, "wrong size of nox_mapgen_wallFloorItem_t structure!");

// mapgen: WALL_FLOOR
typedef struct nox_mapgen_wallFloor_t {
	char wall[60];                       // 0, 0
	char floor[60];                      // 15, 60
	nox_mapgen_wallFloorItem_t* items;   // 30, 120
	struct nox_mapgen_wallFloor_t* next; // 31, 124
} nox_mapgen_wallFloor_t;
_Static_assert(sizeof(nox_mapgen_wallFloor_t) == 128, "wrong size of nox_mapgen_wallFloor_t structure!");

// mapgen: DECOR
typedef struct nox_mapgen_decor_t {
	char name[60];                      // 0, 0
	uint32_t kind;                      // 15, 60; 0 - ROOM, 1 - HALL, 2 - TEMPLATE, 3 - BACKDROP
	uint8_t occur_constraint;           // 16, 64
	uint8_t occur_limit;                // 16, 65
	uint8_t field_66;                   // 16, 66
	uint8_t must_occur;                 // 16, 67
	uint8_t field_68;                   // 17, 68
	uint8_t padding_69[3];              // 17, 69
	uint32_t frequency;                 // 18, 72
	int room_size_min;                  // 19, 76
	int room_size_max;                  // 20, 80
	nox_mapgen_wallFloor_t* wall_floor; // 21, 84
	int wall_floor_cnt;                 // 22, 88
	nox_mapgen_decorSet_t* decor_sets;  // 23, 92
	int decor_sets_cnt;                 // 24, 96
	char door[60];                      // 25, 100
	char double_door[60];               // 40, 160
	struct nox_mapgen_decor_t* next;    // 55, 220
} nox_mapgen_decor_t;
_Static_assert(sizeof(nox_mapgen_decor_t) == 224, "wrong size of nox_mapgen_decor_t structure!");

// mapgen: exit marker info of a prefab
typedef struct nox_mapgen_prefabExit_t {
	int x;       // 0, 0
	int y;       // 1, 4
	int cnt;     // 2, 8
	int present; // 3, 12
} nox_mapgen_prefabExit_t;
_Static_assert(sizeof(nox_mapgen_prefabExit_t) == 16, "wrong size of nox_mapgen_prefabExit_t structure!");

// mapgen: AREAMAP prefab
typedef struct nox_mapgen_prefab_t {
	char name[60];                    // 0, 0
	float width;                      // 15, 60
	float height;                     // 16, 64
	int id;                           // 17, 68
	uint32_t must_occur;              // 18, 72
	uint32_t placed;                  // 19, 76
	nox_mapgen_prefabExit_t exits[4]; // 20, 80; north, south, east, west
	int margin;                       // 36, 144
	nox_mapgen_room_t* room;          // 37, 148
	nox_mapgen_foreach_t* foreach;    // 38, 152
	struct nox_mapgen_prefab_t* next; // 39, 156
} nox_mapgen_prefab_t;
_Static_assert(sizeof(nox_mapgen_prefab_t) == 160, "wrong size of nox_mapgen_prefab_t structure!");

// mapgen: prefab name table entry
typedef struct nox_mapgen_prefabName_t {
	char name[60];  // 0, 0
	uint32_t flags; // 15, 60
} nox_mapgen_prefabName_t;
_Static_assert(sizeof(nox_mapgen_prefabName_t) == 64, "wrong size of nox_mapgen_prefabName_t structure!");

// mapgen: rectangle occupied inside of a room
typedef struct nox_mapgen_roomObj_t {
	uint32_t kind;                     // 0, 0
	float2 min;                        // 1, 4
	float2 max;                        // 3, 12
	int prefab_ind;                    // 5, 20
	struct nox_mapgen_roomObj_t* next; // 6, 24
} nox_mapgen_roomObj_t;
_Static_assert(sizeof(nox_mapgen_roomObj_t) == 28, "wrong size of nox_mapgen_roomObj_t structure!");

// mapgen: room or hall
struct nox_mapgen_room_t {
	uint32_t kind;                    // 0, 0; 1 - room, 2..5 - hall
	int2 grid_pos;                    // 1, 4
	int width;                        // 3, 12
	int height;                       // 4, 16
	float2 pos;                       // 5, 20
	float2 size;                      // 7, 28
	float4 rect;                      // 9, 36
	uint32_t flags;                   // 13, 52
	nox_mapgen_room_t* next;          // 14, 56
	nox_mapgen_room_t* prev;          // 15, 60
	nox_mapgen_room_t* dist_next;     // 16, 64
	nox_mapgen_room_t* dist_prev;     // 17, 68
	nox_mapgen_room_t* field_72;      // 18, 72
	uint32_t field_76;                // 19, 76
	uint32_t field_80;                // 20, 80
	nox_mapgen_room_t* field_84;      // 21, 84
	nox_mapgen_room_t* links[4][8];   // 22, 88
	uint8_t links_cnt[4];             // 54, 216
	uint8_t field_220;                // 55, 220
	uint8_t padding_221[3];           // 55, 221
	float2 points[16];                // 56, 224
	uint8_t points_cnt;               // 88, 352
	uint8_t padding_353[3];           // 88, 353
	float dist;                       // 89, 356
	float field_360;                  // 90, 360
	uint32_t field_364;               // 91, 364
	nox_mapgen_roomObj_t* objs;       // 92, 368
	nox_mapgen_decor_t* decor;        // 93, 372
};
_Static_assert(sizeof(nox_mapgen_room_t) == 376, "wrong size of nox_mapgen_room_t structure!");

// mapgen: grid cell
typedef struct nox_mapgen_gridCell_t {
	uint32_t field_0;        // 0, 0
	int x;                   // 1, 4
	int y;                   // 2, 8
	uint32_t field_12;       // 3, 12
	nox_mapgen_room_t* room; // 4, 16
} nox_mapgen_gridCell_t;
_Static_assert(sizeof(nox_mapgen_gridCell_t) == 20, "wrong size of nox_mapgen_gridCell_t structure!");

typedef enum { NOX_SHAPE_NONE = 0, NOX_SHAPE_CENTER = 1, NOX_SHAPE_CIRCLE = 2, NOX_SHAPE_BOX = 3 } nox_shape_kind;

typedef struct nox_shape {
	nox_shape_kind kind;      // 0, 0x0
	float circle_r;           // 1, 0x4
	float circle_r2;          // 2, 0x8
	float box_w;              // 3, 0xC
	float box_h;              // 4, 0x10
	float box_left_top;       // 5, 0x14
	float box_left_bottom;    // 6, 0x18
	float box_left_bottom_2;  // 7, 0x1C
	float box_left_top_2;     // 8, 0x20
	float box_right_top;      // 9, 0x24
	float box_right_bottom;   // 10, 0x28
	float box_right_bottom_2; // 11, 0x2C
	float box_right_top_2;    // 12, 0x30
} nox_shape;
_Static_assert(sizeof(nox_shape) == 52, "wrong size of nox_shape structure!");

typedef struct nox_thing nox_thing;
typedef struct nox_drawable nox_drawable;

typedef struct nox_thing {
	char* name;                                 // 0, 0x0
	wchar2_t* pretty_name;                       // 1, 0x4, 4
	wchar2_t* desc;                              // 2, 0x8, 8
	uint8_t hwidth;                             // 3, 0xc, 12
	uint8_t hheight;                            // 3, 0xd, 13
	uint8_t weight;                             // 3, 0xe, 14
	uint8_t field_f;                            // 3, 0xf, 15
	uint32_t field_10;                          // 4, 0x10, 16
	uint16_t shape_kind;                        // 5, 0x14, 20
	uint16_t z;                                 // 5, 0x16, 22
	uint16_t light_dir;                         // 6, 0x18, 24
	uint16_t light_penumbra;                    // 6, 0x1a, 26
	int field_1c;                               // 7, 0x1c, 28, ID? index?
	unsigned int pri_class;                     // 8, 0x20, 32
	uint32_t sub_class;                         // 9, 0x24, 36
	int flags;                                  // 10, 0x28, 40
	float light_intensity;                      // 11, 0x2c, 44
	int light_color_r;                          // 12, 0x30, 48
	int light_color_g;                          // 13, 0x34, 52
	int light_color_b;                          // 14, 0x38, 56
	uint32_t field_3c;                          // 15, 0x3c
	float shape_r;                              // 16, 0x40
	float zsize_min;                            // 17, 0x44, 68
	float zsize_max;                            // 18, 0x48, 72
	float shape_w;                              // 19, 0x4c
	float shape_h;                              // 20, 0x50
	uint32_t field_54;                          // 21, 0x54
	int (*draw_func)(uint32_t*, nox_drawable*); // 22, 0x58, 88, same as nox_drawable->draw_func
	void* field_5c;                             // 23, 0x5c, 92
	uint32_t field_60;                          // 24, 0x60
	uint32_t client_update;                     // 25, 0x64, 100
	uint32_t audio_loop;                        // 26, 0x68, 104
	nox_thing* next;                            // 27, 0x6c, 108
	uint32_t pretty_image;                      // 28, 0x70, 112
	uint32_t menuicon;                          // 29, 0x74, 116
	int lifetime;                               // 30, 0x78, 120
	uint16_t health;                            // 31, 0x7c, 124
	uint16_t field_7e;                          // 31, 0x7e, 126
} nox_thing;
_Static_assert(sizeof(nox_thing) == 128, "wrong size of nox_thing structure!");

typedef struct nox_object_t nox_object_t;
typedef struct nox_playerInfo nox_playerInfo;

// object field_189, allocated with game flags 22 or 23; see server.ObjectEditData
typedef struct nox_object_editData_t {
	char handlers[19][128]; // 0, 0; script handler names, by event
	uint8_t light[140];     // 608, 2432; copy of the light data read with the object
} nox_object_editData_t;
_Static_assert(sizeof(nox_object_editData_t) == 2572, "wrong size of nox_object_editData_t structure!");

typedef struct nox_object_t {
	const char* id;          // 0, 0
	unsigned short typ_ind;  // 1, 4
	uint16_t field_1_2;      // 1, 6
	unsigned int obj_class;  // 2, 8
	unsigned int obj_subclass; // 3, 12
	unsigned int obj_flags;  // 4, 16
	uint32_t field_5;        // 5, 20
	uint16_t material;       // 6, 24
	uint16_t field_6_2;      // 6, 26
	float experience;        // 7, 28
	uint32_t worth;          // 8, 32
	unsigned int net_code;   // 9, 36
	unsigned int extent;     // 10, 40
	int script_id;           // 11, 44
	uint32_t field_12;       // 12, 48
	uint32_t field_13;       // 13, 52, // TODO: first byte is team?
	float x;                 // 14, 56
	float y;                 // 15, 60
	float new_x;             // 16, 64
	float new_y;             // 17, 68
	float prev_x;            // 18, 72
	float prev_y;            // 19, 76
	float vel_x;             // 20, 80
	float vel_y;             // 21, 84
	float force_x;           // 22, 88
	float force_y;           // 23, 92
	float float_24;          // 24, 96, // TODO: something related to acceleration/direction
	float float_25;          // 25, 100, // TODO: something related to acceleration/direction
	float z;          // 26, 104
	uint32_t field_27;       // 27, 108
	float float_28;          // 28, 112, // TODO: damping/drag?
	uint32_t field_29;       // 29, 116
	float mass;              // 30, 120
	uint16_t direction1;     // 31, 124, // TODO: 124 is set to value of 126 in at least 51B100
	uint16_t direction2;     // 31, 126, // TODO: 126 accessed as word in at least 51B100, probably direction
	uint32_t field_32;       // 32, 128, TODO: some frame/timestamp
	uint32_t field_33;       // 33, 132
	uint32_t field_34;       // 34, 136, TODO: some frame/timestamp
	uint32_t field_35;       // 35, 140
	uint32_t field_36;       // 36, 144
	int field_37;            // 37, 148
	int field_38;            // 38, 152
	float float_39;          // 39, 156
	float float_40;          // 40, 160
	uint32_t field_41;       // 41, 164
	uint32_t field_42;       // 42, 168
	nox_shape shape;         // 43, 172
	float zsize1;            // 56, 224
	float zsize2;            // 57, 228
	float collide_x1;        // 58, 232
	float collide_y1;        // 59, 236
	float collide_x2;        // 60, 240
	float collide_y2;        // 61, 244
	uint32_t field_62;       // 62, 248
	uint32_t field_63;       // 63, 252
	uint32_t field_64;       // 64, 256
	uint32_t field_65;       // 65, 260
	uint32_t field_66;       // 66, 264
	uint32_t field_67;       // 67, 268
	uint32_t field_68;       // 68, 272
	uint32_t field_69;       // 69, 276
	uint32_t field_70;       // 70, 280
	uint32_t field_71;       // 71, 284
	uint32_t field_72;       // 72, 288
	uint32_t field_73;       // 73, 292
	uint32_t field_74;       // 74, 296
	uint32_t field_75;       // 75, 300
	uint32_t field_76;       // 76, 304
	uint32_t field_77;       // 77, 308
	uint32_t field_78;       // 78, 312
	uint32_t field_79;       // 79, 316
	uint32_t field_80;       // 80, 320
	uint32_t field_81;       // 81, 324
	uint32_t field_82;       // 82, 328
	uint32_t field_83;       // 83, 332
	uint32_t field_84;       // 84, 336
	uint32_t buffs;          // 85, 340
	uint16_t buffs_dur[32];  // 86, 344
	uint8_t  buffs_power[32];// 102, 408
	uint32_t field_110;      // 110, 440
	nox_object_t* object_next;  // 111, 444
	nox_object_t* object_prev;  // 112, 448
	nox_object_t* deleted_next; // 113, 452
	uint32_t deleted_at;    // 114, 456
	uint32_t field_115;      // 115, 460
	uint32_t field_116;      // 116, 464
	uint32_t field_117;      // 117, 468
	uint32_t field_118;      // 118, 472
	nox_object_t* updatable_next; // 119, 476
	nox_object_t* updatable_prev; // 120, 480
	uint32_t is_updatable;   // 121, 484
	uint8_t weight;          // 122, 488
	uint8_t field_122_1;     // 122, 489
	uint16_t carry_capacity; // 122, 490
	nox_object_t* inv_holder; // 123, 492 // Also health data, possibly same as 556, see 4E4560
	nox_object_t* inv_next_item; // 124, 496, TODO: next item
	nox_object_t* field_125; // 125, 500, TODO: a nox_object_t*? see 4ED0C0
	nox_object_t* inv_first_item; // 126, 504, TODO: first item
	nox_object_t* owner;     // 127, 508
	void* field_128;         // 128, 512
	void* field_129;         // 129, 516
	nox_object_t* obj_130;   // 130, 520
	uint32_t field_131;      // 131, 524
	uint32_t field_132;      // 132, 528
	uint32_t field_133;      // 133, 532
	uint32_t field_134;      // 134, 536, TODO: some timestamp
	uint32_t field_135;      // 135, 540, TODO: 541 accessed as byte
	float speed_cur;         // 136, 544
	float speed_2;           // 137, 548
	float float_138;         // 138, 552
	void* health_data;       // 139, 556
	uint32_t field_140;      // 140, 560
	uint32_t field_141;      // 141, 564
	uint32_t field_142;      // 142, 568
	uint32_t field_143;      // 143, 572
	uint32_t field_144;      // 144, 576
	uint32_t field_145;      // 145, 580
	uint32_t field_146;      // 146, 584
	uint32_t field_147;      // 147, 588
	uint32_t field_148;      // 148, 592
	uint32_t field_149;      // 149, 596
	uint32_t field_150;      // 150, 600
	uint32_t field_151;      // 151, 604
	uint32_t field_152;      // 152, 608
	uint32_t field_153;      // 153, 612
	uint32_t field_154;      // 154, 616
	uint32_t field_155;      // 155, 620
	uint32_t field_156;      // 156, 624
	uint32_t field_157;      // 157, 628
	uint32_t field_158;      // 158, 632
	uint32_t field_159;      // 159, 636
	uint32_t field_160;      // 160, 640
	uint32_t field_161;      // 161, 644
	uint32_t field_162;      // 162, 648
	uint32_t field_163;      // 163, 652
	uint32_t field_164;      // 164, 656
	uint32_t field_165;      // 165, 660
	uint32_t field_166;      // 166, 664
	uint32_t field_167;      // 167, 668
	uint32_t field_168;      // 168, 672
	uint32_t field_169;      // 169, 676
	uint32_t field_170;      // 170, 680
	uint32_t field_171;      // 171, 684
	void* func_init;         // 172, 688
	void* init_data;         // 173, 692, // TODO: struct pointer; struct at least 8 bytes wide. see 4F3030.
	void* func_collide;      // 174, 696
	void* collide_data;      // 175, 700
	int (*func_xfer)(nox_object_t*, int); // 176, 704
	int (*func_pickup)(nox_object_t*, nox_object_t*, int, int); // 177, 708
	void* func_drop;         // 178, 712
	int (*func_damage)(nox_object_t*, nox_object_t*, int, int, int); // 179, 716
	void* func_damage_sound; // 180, 720
	void* func_die;          // 181, 724
	void* die_data;          // 182, 728
	void* func_use;          // 183, 732
	void* use_data;          // 184, 736
	uint32_t field_185;      // 185, 740
	void (*func_update)(nox_object_t*); // 186, 744
	void* data_update;       // 187, 748
	uint32_t field_188;      // 188, 752
	nox_object_editData_t* field_189; // 189, 756
	uint32_t field_190;      // 190, 760
	uint32_t script_pickup_flags; // 191, 764
	int script_pickup_func;       // 192, 768
} nox_object_t;
_Static_assert(sizeof(nox_object_t) == 772, "wrong size of nox_object_t structure!");

typedef struct {
	nox_object_t* owner; // 0, 0
	nox_object_t* target; // 1, 4
	uint32_t field_8; // 2, 8
	int spellID; // 3, 12
	uint32_t field_16; // 4, 16
	uint32_t field_20; // 5, 20
	uint32_t field_24; // 6, 24
} nox_object_Missile_data_t;
_Static_assert(sizeof(nox_object_Missile_data_t) == 28, "wrong size of nox_object_Missile_data_t structure!");

typedef struct {
	uint32_t field_0;     // 0, 0
	uint32_t field_1;     // 1, 4
	uint32_t field_2;     // 2, 8
	uint8_t field_3;      // 3, 12
	uint8_t padding_3[3]; // 3, 13
	uint32_t field_4;     // 4, 16
} nox_object_Elevator_data_t;
_Static_assert(sizeof(nox_object_Elevator_data_t) == 20, "wrong size of nox_object_Elevator_data_t structure!");

typedef struct {
	uint8_t field_0;       // 0, 0
	uint8_t padding_0[3];  // 0, 1
	float field_1;         // 1, 4
	int32_t field_2;       // 2, 8
	uint32_t field_3;      // 3, 12
	uint32_t field_4;      // 4, 16
	uint32_t field_5;      // 5, 20
	uint32_t field_6;      // 6, 24
	nox_object_t* field_7; // 7, 28
	uint32_t field_8;      // 8, 32
} nox_object_Mover_data_t;
_Static_assert(sizeof(nox_object_Mover_data_t) == 36, "wrong size of nox_object_Mover_data_t structure!");

typedef struct nox_spawn_t {
	nox_object_t* obj;         // 0, 0
	struct nox_spawn_t* next;  // 1, 4
	struct nox_spawn_t* prev;  // 2, 8
} nox_spawn_t;
_Static_assert(sizeof(nox_spawn_t) == 12, "wrong size of nox_spawn_t structure!");

typedef struct nox_monster_list_t {
	nox_object_t* obj;                // 0, 0
	float avg_dist;                   // 1, 4
	uint32_t players;                 // 2, 8; bitmask of players seeing the monster
	float dist[32];                   // 3, 12; distance to each player
	struct nox_monster_list_t* next;  // 35, 140
	struct nox_monster_list_t* prev;  // 36, 144
} nox_monster_list_t;
_Static_assert(sizeof(nox_monster_list_t) == 148, "wrong size of nox_monster_list_t structure!");

typedef struct nox_trade_item_t {
	nox_object_t* item;            // 0, 0
	uint32_t cost;                 // 1, 4
	struct nox_trade_item_t* next; // 2, 8
	struct nox_trade_item_t* prev; // 3, 12
} nox_trade_item_t;
_Static_assert(sizeof(nox_trade_item_t) == 16, "wrong size of nox_trade_item_t structure!");

typedef struct nox_trade_session_t {
	uint32_t field_0;                 // 0, 0
	uint32_t start_frame;             // 1, 4
	uint32_t player1;                 // 2, 8; nox_object_t*
	uint32_t player2;                 // 3, 12; nox_object_t*
	uint32_t is_shop;                 // 4, 16
	nox_trade_item_t* shop_items;     // 5, 20
	uint32_t accept1;                 // 6, 24
	uint32_t accept2;                 // 7, 28
	nox_trade_item_t* offer1;         // 8, 32
	nox_trade_item_t* offer2;         // 9, 36
	uint32_t gold1;                   // 10, 40
	uint32_t gold2;                   // 11, 44
	uint32_t gold_obj1;               // 12, 48; nox_object_t*
	uint32_t gold_obj2;               // 13, 52; nox_object_t*
	struct nox_trade_session_t* next; // 14, 56
	struct nox_trade_session_t* prev; // 15, 60
} nox_trade_session_t;
_Static_assert(sizeof(nox_trade_session_t) == 64, "wrong size of nox_trade_session_t structure!");

typedef struct nox_pending_own_t {
	int obj_script_id;              // 0, 0
	int owner_script_id;            // 1, 4
	struct nox_pending_own_t* next; // 2, 8
} nox_pending_own_t;
_Static_assert(sizeof(nox_pending_own_t) == 12, "wrong size of nox_pending_own_t structure!");

typedef struct nox_collide_hit_t {
	struct nox_collide_hit_t* next_bucket; // 0, 0
	struct nox_collide_hit_t* next;        // 1, 4
	uint32_t obj1;                         // 2, 8; nox_object_t*
	uint32_t obj2;                         // 3, 12; nox_object_t* or a small code (<= 6)
	float2 normal;                         // 4, 16
	uint32_t bucket;                       // 6, 24
} nox_collide_hit_t;
_Static_assert(sizeof(nox_collide_hit_t) == 28, "wrong size of nox_collide_hit_t structure!");

typedef struct nox_vote_t {
	uint32_t kind;           // 0, 0
	uint8_t count;           // 1, 4
	uint8_t padding_1[3];    // 1, 5
	uint32_t players;        // 2, 8
	uint8_t needed;          // 3, 12
	uint8_t padding_3[3];    // 3, 13
	uint32_t team;           // 4, 16
	uint32_t field_20;       // 5, 20
	uint32_t frame;          // 6, 24
	uint32_t target;         // 7, 28; nox_object_t*
	uint32_t field_32;       // 8, 32
	uint32_t field_36;       // 9, 36
	uint32_t field_40;       // 10, 40
	struct nox_vote_t* next; // 11, 44
	struct nox_vote_t* prev; // 12, 48
} nox_vote_t;
_Static_assert(sizeof(nox_vote_t) == 52, "wrong size of nox_vote_t structure!");

typedef struct nox_important_msg_t {
	uint32_t frame;                    // 0, 0
	uint32_t sent_frame[32];           // 1, 4
	uint8_t timeout[32];               // 33, 132
	uint8_t retries;                   // 41, 164
	uint8_t padding_41[3];             // 41, 165
	uint32_t acked;                    // 42, 168
	uint32_t sent;                     // 43, 172
	uint32_t players;                  // 44, 176
	uint32_t field_180;                // 45, 180
	uint8_t has_seq;                   // 46, 184
	uint8_t padding_46;                // 46, 185
	uint16_t seq[32];                  // 46, 186
	uint8_t target;                    // 62, 250
	uint8_t data[150];                 // 62, 251
	uint8_t size;                      // 100, 401
	uint8_t padding_100[2];            // 100, 402
	uint32_t field_404;                // 101, 404; nox_object_t*
	struct nox_important_msg_t* next;  // 102, 408
	struct nox_important_msg_t* prev;  // 103, 412
} nox_important_msg_t;
_Static_assert(sizeof(nox_important_msg_t) == 416, "wrong size of nox_important_msg_t structure!");

typedef struct nox_respawn_t {
	uint32_t type_id;           // 0, 0
	uint32_t obj;               // 1, 4; nox_object_t*
	float2 pos;                 // 2, 8
	uint16_t dir;               // 4, 16
	uint16_t padding_4;         // 4, 18
	uint32_t frame;             // 5, 20
	uint32_t pending;           // 6, 24
	uint32_t modifiers[5];      // 7, 28
	uint8_t field_48;           // 12, 48
	uint8_t field_49;           // 12, 49
	uint16_t padding_12;        // 12, 50
	struct nox_respawn_t* next; // 13, 52
	struct nox_respawn_t* prev; // 14, 56
} nox_respawn_t;
_Static_assert(sizeof(nox_respawn_t) == 60, "wrong size of nox_respawn_t structure!");

typedef struct nox_friend_list_t {
	uint32_t net_code;              // 0, 0
	struct nox_friend_list_t* next; // 1, 4
} nox_friend_list_t;
_Static_assert(sizeof(nox_friend_list_t) == 8, "wrong size of nox_friend_list_t structure!");

typedef struct nox_health_change_t {
	uint32_t net_code;                // 0, 0
	int16_t delta;                    // 1, 4
	uint16_t padding_1;               // 1, 6
	uint32_t frame;                   // 2, 8
	struct nox_health_change_t* next; // 3, 12
	struct nox_health_change_t* prev; // 4, 16
} nox_health_change_t;
_Static_assert(sizeof(nox_health_change_t) == 20, "wrong size of nox_health_change_t structure!");

typedef struct nox_magic_entity_t {
	uint32_t field_0;                // 0, 0
	uint32_t caster;                 // 1, 4; nox_object_t*
	uint32_t spells[5];              // 2, 8
	uint8_t spell_ind;               // 7, 28
	uint8_t has_trap;                // 7, 29
	uint16_t padding_7;              // 7, 30
	void* phonemes;                  // 8, 32
	uint8_t phoneme_ind;             // 9, 36
	uint8_t padding_9[3];            // 9, 37
	uint32_t frame;                  // 10, 40
	uint32_t delay;                  // 11, 44
	uint32_t field_48;               // 12, 48
	struct nox_magic_entity_t* next; // 13, 52
	struct nox_magic_entity_t* prev; // 14, 56
} nox_magic_entity_t;
_Static_assert(sizeof(nox_magic_entity_t) == 60, "wrong size of nox_magic_entity_t structure!");

typedef struct nox_chat_bubble_t {
	wchar2_t text[318];             // 0, 0
	uint32_t field_636;             // 159, 636
	uint32_t frame;                 // 160, 640
	uint16_t field_644;             // 161, 644
	uint16_t field_646;             // 161, 646
	uint32_t x;                     // 162, 648
	uint32_t y;                     // 163, 652
	uint32_t net_code;              // 164, 656
	uint32_t visible;               // 165, 660
	uint32_t field_664;             // 166, 664
	uint32_t drawable;              // 167, 668; nox_drawable*
	uint32_t width;                 // 168, 672
	uint32_t height;                // 169, 676
	uint32_t index;                 // 170, 680
	struct nox_chat_bubble_t* next; // 171, 684
	struct nox_chat_bubble_t* prev; // 172, 688
} nox_chat_bubble_t;
_Static_assert(sizeof(nox_chat_bubble_t) == 692, "wrong size of nox_chat_bubble_t structure!");

typedef struct nox_things_imageRef_t {
	char name[32];    // 0, 0
	char name2[64];   // 8, 32
	void* field_24;     // 24, 96; void* when field_25_1 == 2, int when field_25_1 == 1
	char field_25_0;  // 25, 100
	char ref_kind;  // 25, 101
	short field_25_2; // 25, 102
} nox_things_imageRef_t;
_Static_assert(sizeof(nox_things_imageRef_t) == 104, "wrong size of nox_things_imageRef_t structure!");

typedef struct {
	uint32_t field_0;  // 0, 0
	wchar2_t text[256]; // 1, 4
	uint32_t field_129;  // 129, 516
	uint32_t field_130;  // 130, 520
} nox_scrollListBox_item;
_Static_assert(sizeof(nox_scrollListBox_item) == 524, "wrong size of nox_scrollListBox_item structure!");

typedef struct {
	uint16_t count; // 0, 0
	uint16_t line_height; // 0, 2
	uint32_t field_1; // 1, 4
	uint32_t field_2; // 2, 8
	uint32_t field_3; // 3, 12
	uint32_t field_4; // 4, 16
	uint32_t field_5; // 5, 20
	nox_scrollListBox_item* items; // 6, 24
	void* field_7; // 7, 28
	void* field_8; // 8, 32
	void* field_9; // 9, 36
	uint32_t field_10; // 10, 40
	uint16_t field_11_0; // 11, 44
	uint16_t field_11_1; // 11, 46
	uint32_t* field_12; // 12, 48, []*void? []int32?
	uint16_t field_13_0; // 13, 52
	uint16_t field_13_1; // 13, 54
} nox_scrollListBox_data;
_Static_assert(sizeof(nox_scrollListBox_data) == 56, "wrong size of nox_scrollListBox_data structure!");

typedef struct {
	wchar2_t* text;
	uint32_t center;
	uint32_t glow;
} nox_staticText_data;
_Static_assert(sizeof(nox_staticText_data) == 12, "wrong size of nox_staticText_data structure!");

typedef struct nox_window_yyy {
	nox_window* win;  // 0
	uint32_t field_1; // 4
	uint32_t field_2; // 8
	uint32_t color_1; // 12
	uint32_t color_2; // 16
} nox_window_yyy;
_Static_assert(sizeof(nox_window_yyy) == 20, "wrong size of nox_window_yyy structure!");

// StaticDraw (and WeaponDraw, ArmorDraw, BaseDraw) thing draw data
typedef struct nox_thing_static_draw_t {
	uint32_t size;              // 0, 0
	nox_video_bag_image_t* img; // 1, 4
} nox_thing_static_draw_t;
_Static_assert(sizeof(nox_thing_static_draw_t) == 8, "wrong size of nox_thing_static_draw_t structure!");

// StaticRandomDraw (and SlaveDraw, DoorDraw, BoulderDraw, ...) thing draw data; see client.StaticRandomDrawData
typedef struct nox_thing_static_random_draw_t {
	uint32_t size;                  // 0, 0
	nox_video_bag_image_t** images; // 1, 4; [count]
	uint8_t count;                  // 2, 8
	uint8_t padding_9[3];           // 2, 9
} nox_thing_static_random_draw_t;
_Static_assert(sizeof(nox_thing_static_random_draw_t) == 12, "wrong size of nox_thing_static_random_draw_t structure!");

// AnimateDraw (and GlyphDraw, FlagDraw, WeaponAnimateDraw, ...) thing draw data; see client.AnimateDrawData
typedef struct nox_thing_animate_draw_t {
	uint32_t size;                  // 0, 0
	nox_video_bag_image_t** images; // 1, 4; [count]
	uint8_t count;                  // 2, 8
	uint8_t frame_dur;              // 2, 9
	uint8_t padding_10[2];          // 2, 10
	uint32_t kind;                  // 3, 12; see get_animation_kind_id_44B4C0
} nox_thing_animate_draw_t;
_Static_assert(sizeof(nox_thing_animate_draw_t) == 16, "wrong size of nox_thing_animate_draw_t structure!");

// ConditionalAnimateDraw and MonsterGeneratorDraw thing draw data
typedef struct nox_thing_cond_animate_draw_t {
	uint32_t size;                     // 0, 0
	nox_video_bag_image_t** images[5]; // 1, 4; [count[i]]
	uint8_t count[5];                  // 6, 24
	uint8_t frame_dur[5];              // 7, 29
	uint8_t padding_34[2];             // 8, 34
	uint32_t kind[5];                  // 9, 36; see get_animation_kind_id_44B4C0
} nox_thing_cond_animate_draw_t;
_Static_assert(sizeof(nox_thing_cond_animate_draw_t) == 56, "wrong size of nox_thing_cond_animate_draw_t structure!");

// list item of the team and player lists in the server options player list (playrlst.c)
typedef struct nox_playrlst_item_t {
	void* list[3];         // 0, 0; nox_list_item_t
	wchar2_t name[24];     // 3, 12
	uint32_t field_60;     // 15, 60
	uint8_t field_64;      // 16, 64; color
	uint8_t padding_65[3]; // 16, 65
	uint32_t field_68;     // 17, 68
} nox_playrlst_item_t;
_Static_assert(sizeof(nox_playrlst_item_t) == 72, "wrong size of nox_playrlst_item_t structure!");

// see gui.SliderData
typedef struct nox_slider_data {
	uint32_t min;   // 0, 0
	uint32_t max;   // 1, 4
	float scale;    // 2, 8; pixels per unit
	uint32_t value; // 3, 12
} nox_slider_data;
_Static_assert(sizeof(nox_slider_data) == 16, "wrong size of nox_slider_data structure!");

// see gui.EntryFieldData
typedef struct nox_entryField_data {
	wchar2_t text[256];     // 0, 0
	wchar2_t ime_text[256]; // 128, 512; IME composition string
	uint32_t password;      // 256, 1024
	uint32_t field_1028;    // 257, 1028; digits only
	uint32_t field_1032;    // 258, 1032; alphanumeric only
	uint32_t field_1036;    // 259, 1036
	int16_t max_len;        // 260, 1040
	int16_t field_1042;     // 260, 1042; display width
	uint32_t field_1044;    // 261, 1044
	nox_window* field_1048; // 262, 1048; IME list box
	uint16_t text_len;      // 263, 1052
	uint16_t ime_len;       // 263, 1054
} nox_entryField_data;
_Static_assert(sizeof(nox_entryField_data) == 1056, "wrong size of nox_entryField_data structure!");

// sound sample cache, see sub_4BD340
typedef struct nox_audio_sample_cache_t {
	void* field_0;     // 0, 0; audio bag (see audioStructXxx)
	void* field_4;     // 1, 4; pool of (field_24 + 24) byte data chunks, see sub_4BD280
	void* field_8;     // 2, 8; pool of 84 byte sample entries, see sub_4BD280
	void* list[3];     // 3, 12; nox_list_item_t
	uint32_t field_24; // 6, 24; chunk size
} nox_audio_sample_cache_t;
_Static_assert(sizeof(nox_audio_sample_cache_t) == 28, "wrong size of nox_audio_sample_cache_t structure!");

typedef struct nox_audio_channel_t nox_audio_channel_t;

// audio driver instance, see sub_486FE0
typedef struct nox_audio_driver_t {
	void* list[3];                     // 0, 0; nox_list_item_t, in dword_587000_155144 list
	void* field_12;                    // 3, 12; driver definition (function table), see 0x587000+93992
	uint32_t field_16;                 // 4, 16; channel count
	uint32_t field_20;                 // 5, 20; max channels
	nox_audio_channel_t* channels[16]; // 6, 24
} nox_audio_driver_t;
_Static_assert(sizeof(nox_audio_driver_t) == 88, "wrong size of nox_audio_driver_t structure!");

// audio channel, see sub_4871C0
typedef struct nox_audio_channel_t {
	void* list[3];                // 0, 0; nox_list_item_t, in dword_587000_155144+12 list
	uint32_t field_12;            // 3, 12; flags
	uint32_t field_16;            // 4, 16; ref count
	nox_audio_driver_t* field_20; // 5, 20; driver
	uint32_t field_24;            // 6, 24; index in driver channels
	uint32_t field_28;            // 7, 28
	uint32_t field_32[7];         // 8, 32; sound format, see sub_487D00
	uint32_t field_60[7];         // 15, 60; sound format, see sub_487D00
	uint32_t field_88[24];        // 22, 88; timer.TimerGroup
	void* field_184;              // 46, 184; *timer.TimerGroup
	uint32_t field_188;           // 47, 188; channel id
	uint32_t field_192;           // 48, 192; voice count
	uint32_t field_196;           // 49, 196; max voices
	void* field_200[3];           // 50, 200; nox_list_item_t, voices list
	uint32_t field_212;           // 53, 212; lock counter
	int (*field_216)(int);        // 54, 216; update func, sub_4873C0
	uint32_t field_220;           // 55, 220
	uint64_t field_224;           // 56, 224; update interval
	uint64_t field_232;           // 58, 232
	uint64_t field_240;           // 60, 240
	uint64_t field_248;           // 62, 248; last update ticks
	void* field_256;              // 64, 256; voice function table, from driver definition
	uint32_t field_260;           // 65, 260
} nox_audio_channel_t;
_Static_assert(sizeof(nox_audio_channel_t) == 264, "wrong size of nox_audio_channel_t structure!");

// audio voice, see sub_4BD720
typedef struct nox_audio_voice_t {
	void* list[3];                 // 0, 0; nox_list_item_t, in channel voices list
	uint32_t field_12;             // 3, 12
	uint32_t field_16[24];         // 4, 16; timer.TimerGroup
	void* field_112;               // 28, 112; *timer.TimerGroup
	void* field_116;               // 29, 116; *timer.TimerGroup
	uint32_t field_120;            // 30, 120; priority
	uint32_t field_124;            // 31, 124; flags
	uint32_t field_128;            // 32, 128; loop count
	nox_audio_channel_t* field_132; // 33, 132; channel
	void* field_136;               // 34, 136; func
	void* field_140;               // 35, 140; func
	void* field_144;               // 36, 144; func
	void* field_148;               // 37, 148; func
	uint32_t field_152;            // 38, 152; owner
	uint32_t field_156;            // 39, 156
	uint32_t field_160;            // 40, 160
	uint32_t field_164;            // 41, 164
	uint32_t field_168;            // 42, 168
	void* field_172;               // 43, 172; voice function table, from channel
	uint32_t field_176[24];        // 44, 176; timer.TimerGroup
	void* field_272;               // 68, 272; AudioSample
	void* field_276;               // 69, 276; func, sub_4BD8C0
	void* field_280;               // 70, 280; func, sub_4BD940
	void* field_284;               // 71, 284; func, sub_4BD9B0
	uint32_t* field_288;           // 72, 288; sample
	uint32_t field_292;            // 73, 292
	uint32_t field_296;            // 74, 296
	uint32_t field_300;            // 75, 300
	uint32_t field_304;            // 76, 304
	uint32_t field_308;            // 77, 308
} nox_audio_voice_t;
_Static_assert(sizeof(nox_audio_voice_t) == 312, "wrong size of nox_audio_voice_t structure!");

typedef struct nox_drawable {
	uint32_t field_0;     // 0, 0
	uint32_t field_1;     // 1, 4
	void* field_2;        // 2, 8
	nox_point pos;        // 3, 12
	uint32_t field_5;     // 5, 20
	uint32_t field_6;     // 6, 24
	uint32_t field_7;     // 7, 28
	uint32_t field_8;     // 8, 32
	uint32_t field_9;     // 9, 36
	uint32_t field_10;    // 10, 40
	nox_shape shape;      // 11, 44
	float field_24;       // 24, 96
	float field_25;       // 25, 100
	uint16_t z;    // 26, 104
	uint16_t field_26_1;    // 26, 106
	uint32_t field_27;    // 27, 108, thing ID? pointer? union?
	unsigned int flags28; // 28, 112
	unsigned int flags29; // 29, 116
	unsigned int flags30; // 30, 120
	unsigned int buffs;   // 31, 124
	uint32_t field_32;    // 32, 128, npc ID?
	uint32_t field_33;    // 33, 132
	uint32_t light_flags;         // 34, 136, 0
	float light_intensity;        // 35, 140, 1
	uint32_t light_intensity_rad;  // 36, 144, 2
	uint32_t light_intensity_u16; // 37, 148, 3
	uint32_t light_color_r;    // 38, 152, 4
	uint32_t light_color_g;    // 39, 156, 5
	uint32_t light_color_b;    // 40, 160, 6
	uint16_t field_41_0;  // 41, 164
	uint16_t field_41_1;  // 41, 166
	uint32_t field_42;    // 42, 168
	uint32_t field_43;    // 43, 172
	uint32_t field_44;    // 44, 176
	uint32_t data_45[5];
	uint32_t data_50[10];
	uint32_t data_60[5];
	uint32_t field_65; // 65, 260
	uint32_t field_66;
	uint32_t field_67;
	uint32_t field_68;
	uint32_t field_69;                          // 69, 276
	unsigned int flags70;                       // 70, 280
	uint32_t field_71;                          // 71, 284
	uint32_t field_72;                          // 72, 288
	uint16_t field_73_1;                        // 73, 292
	uint16_t field_73_2;                        // 73, 294
	int8_t  vel_z;                              // 74, 296
	uint8_t field_74_2;                         // 74, 297
	uint8_t field_74_3;                         // 74, 298
	uint8_t field_74_4;                         // 74, 299
	int (*draw_func)(uint32_t*, nox_drawable*); // 75, 300, same as nox_thing->draw_func
	void* field_76;                             // 76, 304
	uint32_t field_77;                          // 77, 308
	uint32_t field_78;
	uint32_t field_79; // 79, 316
	uint32_t field_80; // 80, 320
	uint32_t field_81;
	uint32_t field_82;
	uint32_t field_83;
	uint32_t field_84;
	uint32_t field_85; // 85, 340, last draw frame number?
	uint32_t field_86;
	uint32_t field_87;
	uint32_t field_88;
	uint32_t field_89;
	nox_drawable* field_90; // 90, 360
	nox_drawable* field_91; // 91, 364
	nox_drawable* field_92; // 92, 368
	nox_drawable* field_93; // 93, 372
	uint32_t field_94;
	uint32_t field_95;
	uint32_t field_96;
	nox_drawable* field_97;  // 97, 388
	nox_drawable* field_98;  // 98, 392
	nox_drawable** field_99; // 99, 396
	nox_drawable* field_100; // 100, 400
	nox_drawable* field_101; // 101, 404
	uint32_t field_102;      // 102, 408
	uint32_t field_103;      // 103, 412
	nox_drawable* field_104; // 104, 416
	nox_drawable* field_105; // 105, 420
	uint32_t field_106;      // 106, 424
	uint32_t field_107;      // 107, 428
	uint8_t field_108_1;     // 108, 432 // TODO: union?
	uint8_t field_108_2;     // 108, 433
	uint16_t field_108_3;    // 108, 434
	uint32_t field_109;      // 109, 436, SE?
	uint32_t field_110;      // 110, 440, SW?
	uint32_t field_111;      // 111, 444, SW?
	uint32_t field_112;      // 112, 448, SE?
	uint32_t field_113;
	uint32_t field_114;
	uint32_t field_115;
	uint32_t field_116; // 116, 464
	uint32_t field_117;
	uint32_t field_118;
	uint32_t field_119;
	uint32_t field_120; // 120, 480
	uint32_t field_121; // 121, 484
	uint32_t field_122; // 122, 488
	uint32_t field_123; // 123, 492
	uint32_t field_124;
	uint32_t field_125;
	uint32_t field_126;
	uint32_t field_127;
} nox_drawable;
_Static_assert(sizeof(nox_drawable) == 512, "wrong size of nox_drawable structure!");

typedef struct nox_polygon_point_remap_t nox_polygon_point_remap_t;
typedef struct nox_polygon_point_remap_t {
	uint32_t ind;                    // 0, 0; point index assigned on load
	uint32_t file_ind;               // 1, 4; point index as stored in the map file
	nox_polygon_point_remap_t* next; // 2, 8
} nox_polygon_point_remap_t;
_Static_assert(sizeof(nox_polygon_point_remap_t) == 12, "wrong size of nox_polygon_point_remap_t structure!");

// script handler names of a polygon (editor mode only), polygon field 0
typedef struct nox_polygon_scripts_t {
	char field_0[128];   // 0, 0; name for the handler at polygon+112
	char field_128[128]; // 32, 128; name for the handler at polygon+120
} nox_polygon_scripts_t;
_Static_assert(sizeof(nox_polygon_scripts_t) == 256, "wrong size of nox_polygon_scripts_t structure!");

// map tile or subtile (edge) entry; also embedded into map cells
typedef struct nox_tile_t nox_tile_t;
typedef struct nox_tile_t {
	uint32_t image;     // 0, 0
	uint32_t variation; // 1, 4
	uint32_t field_8;   // 2, 8
	uint32_t field_12;  // 3, 12
	nox_tile_t* next;   // 4, 16, subtile list for a tile, next subtile for a subtile
} nox_tile_t;
_Static_assert(sizeof(nox_tile_t) == 20, "wrong size of nox_tile_t structure!");

// soundset.bin entry; sound fields are set by name via the table at 0x587000+64704
typedef struct nox_monster_soundset_t nox_monster_soundset_t;
typedef struct nox_monster_soundset_t {
	char* name;                          // 0, 0
	uint32_t listen_sound;               // 1, 4
	uint32_t taunt_sound;                // 2, 8
	uint32_t threaten_sound;             // 3, 12
	uint32_t idle_sound;                 // 4, 16
	uint32_t engage_sound;               // 5, 20
	uint32_t melee_attack_init_sound;    // 6, 24
	uint32_t melee_attack_sound;         // 7, 28
	uint32_t melee_attack_hitting_sound; // 8, 32
	uint32_t melee_attack_missing_sound; // 9, 36
	uint32_t missile_attack_init_sound;  // 10, 40
	uint32_t missile_attack_sound;       // 11, 44
	uint32_t flee_sound;                 // 12, 48
	uint32_t retreat_sound;              // 13, 52
	uint32_t spell_init_sound;           // 14, 56
	uint32_t die_sound;                  // 15, 60
	uint32_t injured_sound;              // 16, 64
	uint32_t recognize_sound;            // 17, 68
	uint32_t move_sound;                 // 18, 72
	nox_monster_soundset_t* next;        // 19, 76
	uint32_t field_80;                   // 20, 80
} nox_monster_soundset_t;
_Static_assert(sizeof(nox_monster_soundset_t) == 84, "wrong size of nox_monster_soundset_t structure!");

// secret wall state, wall field 28
typedef struct nox_wall_secret_t nox_wall_secret_t;
typedef struct nox_wall_secret_t {
	nox_wall_secret_t* next; // 0, 0
	int x;                   // 1, 4
	int y;                   // 2, 8
	uint32_t wall;           // 3, 12
	uint32_t delay;          // 4, 16; in seconds
	uint8_t flags;           // 5, 20
	uint8_t state;           // 5, 21
	uint8_t open;            // 5, 22; 0..23
	uint8_t padding_23;      // 5, 23
	uint32_t timer;          // 6, 24
	uint32_t field_28;       // 7, 28
} nox_wall_secret_t;
_Static_assert(sizeof(nox_wall_secret_t) == 32, "wrong size of nox_wall_secret_t structure!");

// 3108 = NOX_INVENTORY_ROW_COUNT * sizeof(nox_inventory_cell_t)
// 777 = NOX_INVENTORY_ROW_COUNT * (sizeof(nox_inventory_cell_t)/4)
// 37 = (sizeof(nox_inventory_cell_t)/4)
#define NOX_INVENTORY_ROW_COUNT 21
#define NOX_INVENTORY_COL_COUNT 4
#define NOX_INVENTORY_CELLS_MAX (NOX_INVENTORY_ROW_COUNT * NOX_INVENTORY_COL_COUNT)
typedef struct nox_inventory_cell_t {
	nox_drawable* field_0;
	uint32_t field_4;
	uint32_t data_4[30];
	uint32_t field_128;
	uint32_t field_132;
	uint32_t field_136;
	uint8_t field_140;
	uint8_t field_141;
	uint8_t field_142;
	uint8_t field_143;
	uint32_t field_144;
} nox_inventory_cell_t;
_Static_assert(sizeof(nox_inventory_cell_t) == 148, "wrong size of nox_inventory_cell_t structure!");

typedef struct nox_packet_field_t nox_packet_field_t;
typedef struct nox_packet_field_t {
	char id[4];               // 0, 0
	uint16_t data_type;       // 1, 4; 2: uint8, 3: int16, 4: uint16, 5: int32, 6: uint32, 7: string, 20: bytes
	uint16_t size;            // 1, 6
	void* data;               // 2, 8
	nox_packet_field_t* next; // 3, 12
} nox_packet_field_t;
_Static_assert(sizeof(nox_packet_field_t) == 16, "wrong size of nox_packet_field_t structure!");

typedef struct nox_packet_t {
	uint16_t size;            // 0, 0
	uint16_t id;              // 0, 2
	nox_packet_field_t* head; // 1, 4
	uint32_t field_8;         // 2, 8; never accessed, but the packets on the stack are 12 bytes
} nox_packet_t;
_Static_assert(sizeof(nox_packet_t) == 12, "wrong size of nox_packet_t structure!");

typedef struct obj_412ae0_t obj_412ae0_t;
typedef struct obj_412ae0_t {
	char* field_0;
	uint32_t field_1;
	wchar2_t* field_2;
	wchar2_t* field_3;
	wchar2_t* field_4;
	int field_5;
	uint32_t field_6;
	int field_7;
	int field_8;
	uint32_t field_9;
	void* field_10;
	float field_11;
	int field_12;
	void* field_13;
	float field_14;
	int field_15;
	void* field_16;
	float field_17;
	int field_18;
	void* field_19;
	float field_20;
	int field_21;
	void* field_22;
	float field_23;
	int field_24;
	void* field_25;
	float field_26;
	int field_27;
	void* field_28;
	void* field_29;
	float field_30;
	int field_31;
	float field_32;
	int field_33;
	obj_412ae0_t* field_34;
	obj_412ae0_t* field_35;
} obj_412ae0_t;
_Static_assert(sizeof(obj_412ae0_t) == 144, "wrong size of obj_412ae0_t structure!");

typedef struct table_26792_t {
	const char* name;
	void* fnc;
	int (*parse_fnc)(const char*, char*, obj_412ae0_t*);
} table_26792_t;

typedef struct table_27008_t {
	const char* name;
	void* fnc;
	int (*parse_fnc)(const char*, char*, obj_412ae0_t*);
} table_27008_t;

typedef struct table_27104_t {
	const char* name;
	void* fnc;
	int (*parse_fnc)(const char*, char*, obj_412ae0_t*);
} table_27104_t;

typedef struct table_27168_t {
	const char* name;
	void* fnc;
	int (*parse_fnc)(const char*, char*, obj_412ae0_t*);
} table_27168_t;

typedef struct table_28760_t {
	const char* name;
	int (*parse_fnc)(const char*, char*, obj_412ae0_t*);
} table_28760_t;

typedef struct nox_ctrlevent_code_info_t {
	const char* name;
	unsigned int has_data;
	unsigned int data_size; // in bytes; see nox_ctrlevent_xxx_t.data
} nox_ctrlevent_code_info_t;

typedef enum {
	CC_Null = 0,
	CC_Orientation = 1,
	CC_MoveForward = 2,
	CC_MoveBackward = 3,
	CC_MoveLeft = 4,
	CC_MoveRight = 5,
	CC_Action = 6,
	CC_Jump = 7,
	CC_Chat = 8,
	CC_TeamChat = 9,
	CC_ReadSpellbook = 10,
	CC_ToggleConsole = 11,
	// TODO: somewhere around here the indexes are off by +2 (e.g. CC_QuitMenu = 17)
	CC_IncreaseWindowSize = 12,
	CC_DecreaseWindowSize = 13,
	CC_Quit = 14,
	CC_QuitMenu = 15,
	CC_ReadMap = 16,
	CC_Inventory = 17,
	CC_SpellGestureUp = 18,
	CC_SpellGestureDown = 19,
	CC_SpellGestureLeft = 20,
	CC_SpellGestureRight = 21,
	CC_SpellGestureUpperRight = 22,
	CC_SpellGestureUpperLeft = 23,
	CC_SpellGestureLowerRight = 24,
	CC_SpellGestureLowerLeft = 25,
	CC_SpellPatternEnd = 26,
	CC_CastQueuedSpell = 27,
	CC_CastMostRecentSpell = 28,
	CC_CastSpell1 = 29,
	CC_CastSpell2 = 30,
	CC_CastSpell3 = 31,
	CC_CastSpell4 = 32,
	CC_CastSpell5 = 33,
	CC_MapZoomIn = 34,
	CC_MapZoomOut = 35,
	CC_NextWeapon = 36,
	CC_QuickHealthPotion = 37,
	CC_QuickManaPotion = 38,
	CC_QuickCurePoisonPotion = 39,
	CC_NextSpellSet = 40,
	CC_PreviousSpellSet = 41,
	CC_SelectSpellSet = 42,
	CC_BuildTrap = 43,
	CC_ServerOptions = 44,
	CC_Taunt = 45,
	CC_Laugh = 46,
	CC_Point = 47,
	CC_InvertSpellTarget = 48,
	CC_ToggleRank = 49,
	CC_ToggleNetstat = 50,
	CC_ToggleGUI = 51,
	CC_AutoSave = 52,
	CC_AutoLoad = 53,
	CC_ScreenShot = 54,
	CC_Unknown55 = 55,
	CC_Unknown56 = 56
} nox_ctrlevent_code;
_Static_assert(CC_Null == 0, "wrong value for CC_Null!");
_Static_assert(CC_Orientation == 1, "wrong value for CC_Orientation!");
_Static_assert(CC_ScreenShot == 54, "wrong value for CC_ScreenShot!");

typedef struct nox_parse_thing_draw_funcs_t {
	const char* name;
	void* draw;
	unsigned int kind;
} nox_parse_thing_draw_funcs_t;

typedef struct nox_render_mat_t {
	uint32_t field_0;  // 0, 0
	uint32_t field_1;  // 1, 4
	uint32_t field_2;  // 2, 8
	uint32_t field_3;  // 3, 12
	uint32_t field_4;  // 4, 16
	uint32_t field_5;  // 5, 20
	uint32_t color_r;  // 6, 24
	uint32_t color_g;  // 7, 28
	uint32_t color_b;  // 8, 32
	uint32_t field_9;  // 9, 36
	uint32_t color32;  // 10, 40
	uint32_t field_11; // 11, 44
} nox_render_mat_t;
_Static_assert(sizeof(nox_render_mat_t) == 48, "wrong size of nox_render_mat_t structure!");

typedef struct nox_render_data_t {
	int flag_0;         // 0, 0
	nox_rect clip;      // 1, 4
	nox_rect rect2;     // 5, 20; is usually set to [0,w-1] as opposed to clip, which is [0,w]
	nox_rect rect3;     // 9, 36
	uint32_t field_13;  // 13, 52
	uint32_t field_14;  // 14, 56
	uint32_t field_15;  // 15, 60
	uint32_t field_16;  // 16, 64
	uint32_t field_17;  // 17, 68
	uint32_t field_18;  // 18, 72
	uint32_t field_19;  // 19, 76
	uint32_t field_20;  // 20, 80
	uint32_t field_21;  // 21, 84
	uint32_t field_22;  // 22, 88
	uint32_t field_23;  // 23, 92
	uint32_t field_24;  // 24, 96
	uint32_t field_25;  // 25, 100
	uint32_t field_26;  // 26, 104
	uint32_t field_27;  // 27, 108
	uint32_t field_28;  // 28, 112
	uint32_t field_29;  // 29, 116
	uint32_t field_30;  // 30, 120
	uint32_t field_31;  // 31, 124
	uint32_t field_32;  // 32, 128
	uint32_t field_33;  // 33, 132
	uint32_t field_34;  // 34, 136
	uint32_t field_35;  // 35, 140
	uint32_t field_36;  // 36, 144
	uint32_t field_37;  // 37, 148
	uint32_t field_38;  // 38, 152
	uint32_t field_39;  // 39, 156
	uint32_t field_40;  // 40, 160
	uint32_t field_41;  // 41, 164
	uint32_t field_42;  // 42, 168
	uint32_t field_43;  // 43, 172
	uint32_t field_44;  // 44, 176
	uint32_t field_45;  // 45, 180
	uint32_t field_46;  // 46, 184
	uint32_t field_47;  // 47, 188
	uint32_t field_48;  // 48, 192
	uint32_t field_49;  // 49, 196
	uint32_t field_50;  // 50, 200
	uint32_t field_51;  // 51, 204
	uint32_t field_52;  // 52, 208
	uint32_t field_53;  // 53, 212
	uint32_t field_54;  // 54, 216
	uint32_t field_55;  // 55, 220
	uint32_t field_56;  // 56, 224
	uint32_t field_57;  // 57, 228
	uint32_t field_58;  // 58, 232
	uint32_t field_59;  // 59, 236
	uint32_t field_60;  // 60, 240
	uint32_t field_61;  // 61, 244
	uint32_t field_62;  // 62, 248
	uint32_t field_63;  // 63, 252
	uint32_t field_64;  // 64, 256
	uint32_t field_65;  // 65, 260
	nox_render_mat_t materials[16];  // 66, 264
	uint16_t field_258_0; // 258, 1032
	uint16_t field_258_2; // 258, 1034
	uint32_t field_259; // 259, 1036
	uint32_t field_260; // 260, 1040
	uint32_t field_261; // 261, 1044
	uint32_t field_262; // 262, 1048
	uint32_t field_263; // 263, 1052
} nox_render_data_t;
_Static_assert(sizeof(nox_render_data_t) == 1056, "wrong size of nox_render_data_t structure!");

typedef struct {
	void (*fnc)(int);
	int field_4;
	char name[12];
} obj_5D4594_754088_t;

typedef struct {
	uint8_t field_0;    // 0, 0
	uint8_t field_0_1;  // 0, 1
	uint16_t field_0_2; // 0, 2
	int field_1;        // 1, 4
	int field_2;        // 2, 8
	int field_3;        // 3, 12
	int field_4;        // 4, 16
	void* field_5;      // 5, 20
	int field_6;        // 6, 24
	int field_7;        // 7, 28
	int field_8;        // 8, 32
	int field_9;        // 9, 36
	void* field_10;     // 10, 40
} obj_5D4594_2650668_t;
_Static_assert(sizeof(obj_5D4594_2650668_t) == 44, "wrong size of obj_5D4594_2650668_t structure!");

typedef struct {
	void* value;
	void* next;
	void* prev;
} nox_dblLinkedList;
_Static_assert(sizeof(nox_dblLinkedList) == 12, "wrong size of nox_dblLinkedList structure!");

typedef struct {
	nox_dblLinkedList* firstFreeObject;
	nox_dblLinkedList* lastFreeObject;
	nox_dblLinkedList objArray[16];
	nox_dblLinkedList* firstUsedObject;
	nox_dblLinkedList* lastUsedObject;
} nox_server_netCodeCacheStruct;

typedef struct nox_screenParticle nox_screenParticle;
typedef struct nox_screenParticle {
	int (*draw_fnc)(void*, nox_screenParticle*); // 0, 0
	uint32_t field_4;                            // 1, 4
	uint32_t field_8;                            // 2, 8
	uint32_t field_12;                           // 3, 12, color
	uint32_t field_16;                           // 4, 16, vx
	uint32_t field_20;                           // 5, 20, vy
	uint32_t field_24;                           // 6, 24, x
	uint32_t field_28;                           // 7, 28, y
	uint32_t field_32;                           // 8, 32
	uint32_t field_36;                           // 9, 36
	uint8_t field_40[4];                         // 10, 40
	nox_screenParticle* field_44;                // 11, 44, next
	nox_screenParticle* field_48;                // 12, 48, prev
} nox_screenParticle;
_Static_assert(sizeof(nox_screenParticle) == 52, "wrong size of nox_screenParticle structure!");

typedef enum {
	NOX_GUI_ANIM_IN_DONE = 0,
	NOX_GUI_ANIM_OUT_DONE = 1,
	NOX_GUI_ANIM_OUT = 2,
	NOX_GUI_ANIM_IN = 3,
} nox_gui_anim_state;

typedef struct nox_gui_animation nox_gui_animation;
typedef struct nox_gui_animation {
	uint32_t field_0;          // 0, 0
	nox_window* win;           // 1, 4
	int x2;                    // 2, 8
	int y2;                    // 3, 12
	int x1;                    // 4, 16
	int y1;                    // 5, 20
	int out_dx;                // 6, 24
	int out_dy;                // 7, 28
	int in_dx;                 // 8, 32
	int in_dy;                 // 9, 36
	nox_gui_animation* next;   // 10, 40
	nox_gui_animation* prev;   // 11, 44
	int (*field_12)(void);     // 12, 48
	int (*field_13)(void);     // 13, 52
	int (*fnc_done_out)(void); // 14, 56
	void (*fnc_done_in)(void); // 15, 60
	nox_gui_anim_state state;  // 16, 64
} nox_gui_animation;
_Static_assert(sizeof(nox_gui_animation) == 68, "wrong size of nox_gui_animation structure!");

typedef struct nox_list_item_t nox_list_item_t;
typedef struct nox_list_item_t {
	nox_list_item_t* field_0; // 0, 0
	nox_list_item_t* field_1; // 1, 4
	nox_list_item_t* field_2; // 2, 8
} nox_list_item_t;
_Static_assert(sizeof(nox_list_item_t) == 12, "wrong size of nox_list_item_t structure!");

typedef struct nox_map_list_item nox_map_list_item;
typedef struct nox_map_list_item {
	nox_list_item_t list;    // 0, 0
	char name[12];           // 3, 12
	int field_6;             // 6, 24
	uint32_t field_7;        // 7, 28
	unsigned char field_8_0; // 8, 32
	unsigned char field_8_1; // 8, 33
	uint16_t field_8_2;      // 8, 34
} nox_map_list_item;
_Static_assert(sizeof(nox_map_list_item) == 36, "wrong size of nox_map_list_item structure!");

// ban list entry, list at 0x5D4594+371500
typedef struct nox_banned_user_t {
	nox_list_item_t list; // 0, 0
	wchar2_t name[26];    // 3, 12
	uint64_t until;       // 16, 64; ticks, 0 = permanent
	char serial[24];      // 18, 72
} nox_banned_user_t;
_Static_assert(sizeof(nox_banned_user_t) == 96, "wrong size of nox_banned_user_t structure!");

// allow list entry, list at 0x5D4594+371364
typedef struct nox_allowed_user_t {
	nox_list_item_t list; // 0, 0
	wchar2_t name[26];    // 3, 12
} nox_allowed_user_t;
_Static_assert(sizeof(nox_allowed_user_t) == 64, "wrong size of nox_allowed_user_t structure!");

// team requested by players on join (nox_playerInfo field_2068/field_2072), list at 0x5D4594+599460
typedef struct nox_player_team_t {
	nox_list_item_t list;    // 0, 0
	wchar2_t name[10];       // 3, 12
	int id;                  // 8, 32
	uint32_t team;           // 9, 36
	nox_list_item_t members; // 10, 40; nox_player_team_member_t
} nox_player_team_t;
_Static_assert(sizeof(nox_player_team_t) == 52, "wrong size of nox_player_team_t structure!");

typedef struct nox_player_team_member_t {
	nox_list_item_t list; // 0, 0
	int player_ind;       // 3, 12
} nox_player_team_member_t;
_Static_assert(sizeof(nox_player_team_member_t) == 16, "wrong size of nox_player_team_member_t structure!");

typedef struct nox_draw_viewport_t {
	int x1;            // 0, 0
	int y1;            // 1, 4
	int x2;            // 2, 8
	int y2;            // 3, 12
	int field_4;       // 4, 16
	int field_5;       // 5, 20
	int field_6;       // 6, 24
	int field_7;       // 7, 28
	int width;         // 8, 32
	int height;        // 9, 36
	uint32_t field_10; // 10, 40
	uint32_t field_11; // 11, 44
	int field_12;      // 12, 48
} nox_draw_viewport_t;
_Static_assert(sizeof(nox_draw_viewport_t) == 52, "wrong size of nox_draw_viewport_t structure!");

#define NOX_SPELLS_MAX 137
#define NOX_PLAYERINFO_MAX 32

typedef struct nox_playerInfo_journal nox_playerInfo_journal;
typedef struct nox_playerInfo_journal {
	char entry[64];               // 0, 0
	nox_playerInfo_journal* next; // 1, 64
	nox_playerInfo_journal* prev; // 2, 68
	uint16_t field_3;             // 3, 72
	uint16_t field_4;             // 4, 74, likely just padding
} nox_playerInfo_journal;
_Static_assert(sizeof(nox_playerInfo_journal) == 76, "wrong size of nox_playerInfo_journal structure!");

#pragma pack(push, 1)
typedef struct {
	wchar2_t name[25]; // 2185 (+0) // TODO: size is a guess
	uint32_t field_2235; // 2235 (+50)
	uint32_t field_2239; // 2239 (+54)
	uint32_t field_2243; // 2243 (+58)
	uint32_t field_2247; // 2247 (+62)
	unsigned char playerClass; // 562, 2251 (+66)
	unsigned char isFemale; // 562, 2252 (+67)
	uint16_t field_2253; // 2253 (+68)
	uint8_t field_2255; // 2255 (+70)
	uint16_t field_2256; // 2256 (+71)
	uint8_t field_2258; // 2258 (+73)
	uint16_t field_2259; // 2259 (+74)
	uint8_t field_2261; // 2261 (+76)
	uint16_t field_2262; // 2262 (+77)
	uint8_t field_2264; // 2264 (+79)
	uint16_t field_2265; // 2265 (+80)
	uint8_t field_2267; // 2267 (+82)
	uint8_t field_2268; // 2268 (+83)
	uint8_t field_2269; // 2269 (+84)
	uint8_t field_2270; // 2270 (+85)
	uint8_t field_2271; // 2271 (+86)
	uint8_t field_2272; // 2272 (+87)
	uint8_t field_2273; // 2273 (+88)
	wchar2_t name_suff[4]; // 2274 (+89)
} nox_playerInfo2;
#pragma pack(pop)
_Static_assert(sizeof(nox_playerInfo2) == 97, "wrong size of nox_playerInfo2 structure!");
_Static_assert(offsetof(nox_playerInfo2, name_suff) == 89, "wrong offset of nox_playerInfo2.name_suff field!");

typedef struct {
	uint16_t field_0; // 0, 0
	uint16_t field_4; // 0, 2
	uint32_t field_8; // 1, 4
} nox_playerInfo_net;

#pragma pack(push,1)
typedef struct nox_playerInfo {
	uint32_t field_0; // 0, 0
	uint32_t field_4; // 1, 4
	uint16_t field_8; // 2, 8
	uint16_t field_10; // 2, 10
	uint16_t field_12; // 3, 12
	uint16_t field_14; // 3, 14
	nox_playerInfo_net netData16[255]; // 4, 16
	nox_object_t* playerUnit; // 514, 2056
	unsigned int netCode;     // 515, 2060
	unsigned char playerInd;  // 516, 2064
	uint8_t field_2064_1;     // 516, 2065
	uint16_t field_2064_2;    // 516, 2066
	uint32_t field_2068;      // 517, 2068
	wchar2_t field_2072[10];   // 518, 2072
	unsigned int active;      // 523, 2092
	char field_2096[12]; // 524, 2096
	uint32_t field_2108; // 527, 2108
	char serial[22];   // 528, 2112
	uint8_t field_2134;
	uint8_t field_2135;
	int lessons; // 534, 2136
	uint32_t field_2140; // 535, 2140
	uint32_t field_2144; // 536, 2144
	uint32_t field_2148; // 537, 2148
	uint32_t field_2152; // 538, 2152
	uint32_t field_2156; // 539, 2156
	uint32_t field_2160; // 540, 2160
	uint32_t gold; // 541, 2164
	uint8_t data_2168[17];
	nox_playerInfo2 info; // 2185
	uint16_t field_2282;
	int cursor_x; // 2284
	int cursor_y; // 2288
	uint32_t data_2292[30];
	uint32_t data_2412[97];
	uint32_t data_2800[100];
	uint32_t data_3200[50];
	uint32_t data_3400[25];
	uint32_t data_3500[20];
	uint32_t field_3580;
	uint32_t field_3584;
	uint32_t field_3588;
	uint32_t field_3592;
	unsigned int frame_3596;
	uint32_t field_3600; // 900, 3600
	uint32_t field_3604; // 901, 3604
	uint32_t field_3608; // 902, 3608
	uint32_t field_3612; // 903, 3612
	uint32_t field_3616; // 904, 3616
	uint32_t field_3620; // 905, 3620
	uint32_t field_3624; // 906, 3624
	nox_object_t* camera_follow; // 907, 3628
	float pos_x_3632; // 908, 3632
	float pos_y_3636; // 909, 3636
	nox_object_t* obj_3640; // 910, 3640
	nox_playerInfo_journal* field_3644; // 911, 3644, pointer to journal
	uint32_t field_3648;
	uint32_t field_3652;
	uint32_t field_3656;
	uint32_t field_3660;
	uint32_t field_3664;
	uint32_t field_3668;
	uint32_t field_3672; // 3672
	uint8_t field_3676; // 3676, TODO: status?
	uint8_t field_3676_1;
	uint16_t field_3676_2;
	uint32_t field_3680; // 920, 3680, TODO: some flags?
	uint8_t field_3684; // 921, 3684 // TODO: level?
	uint8_t field_3685;
	uint16_t field_3686;
	uint32_t field_3688;
	uint32_t field_3692;
	unsigned int spell_lvl[NOX_SPELLS_MAX]; // 3696
	unsigned int beast_scroll_lvl[41];      // 4244
	uint32_t data_4408[23];
	uint32_t data_4500[20];
	void* field_4580; // 1145, 4580
	uint32_t prot_unit_hp_cur;       // 1146, 4584
	uint32_t prot_player_gold;       // 1147, 4588
	uint32_t prot_unit_hp_max;       // 1148, 4592
	uint32_t prot_unit_mana_cur;     // 1149, 4596
	uint32_t prot_unit_mana_max;     // 1150, 4600
	uint32_t prot_unit_experience;   // 1151, 4604
	uint32_t prot_unit_mass;         // 1152, 4608
	uint32_t prot_unit_buffs;        // 1153, 4612
	uint32_t prot_player_class;      // 1154, 4616
	uint32_t prot_player_field_2235; // 1155, 4620
	uint32_t prot_player_field_2239; // 1156, 4624
	uint32_t prot_player_orig_name;  // 1157, 4628
	uint32_t prot_4632; // 1158, 4632
	uint32_t prot_4636; // 1159, 4636
	uint32_t prot_4640; // 1160, 4640
	uint32_t prot_player_level; // 1161, 4644
	int field_4648; // 1162, 4648
	uint32_t field_4652; // 1163, 4652
	uint32_t field_4656; // 1164, 4656
	uint32_t field_4660; // 1165, 4660
	uint32_t field_4664; // 1166, 4664
	uint32_t field_4668; // 1167, 4668
	uint32_t field_4672; // 1168, 4672
	uint32_t field_4676; // 1169, 4676
	uint32_t field_4680; // 1170, 4680
	uint32_t field_4684; // 1171, 4684
	uint32_t field_4688; // 1172, 4688
	uint32_t field_4692; // 1173, 4692
	uint32_t field_4696; // 1174, 4696
	uint32_t field_4700; // 1175, 4700
	wchar2_t name_final[28]; // 4704, server-approved player name // TODO: size is a wild guess
	char    field_4760[4]; // 1190, 4760
	uint32_t field_4764; // 1191, 4764
	uint32_t field_4768; // 1192, 4768
	uint32_t field_4772; // 1193, 4772
	uint32_t field_4776; // 1194, 4776
	uint32_t field_4780; // 1195, 4780
	uint32_t field_4784; // 1196, 4784
	uint32_t field_4788; // 1197, 4788
	uint32_t field_4792; // 1198, 4792
	uint32_t field_4796; // 1199, 4796
	uint32_t data_4800[7];
} nox_playerInfo;
#pragma pack(pop)
_Static_assert(sizeof(nox_playerInfo) == 4828, "wrong size of nox_playerInfo structure!");
_Static_assert(offsetof(nox_playerInfo, info) == 2185, "wrong offset of nox_playerInfo.info field!");
_Static_assert(offsetof(nox_playerInfo, frame_3596) == 3596, "wrong offset of nox_playerInfo.frame_3596 field!");
_Static_assert(offsetof(nox_playerInfo, field_4580) == 4580, "wrong offset of nox_playerInfo.field_4580 field!");

typedef enum {
	NOX_ENGINE_FLAG_1 = 1u << 0u,
	NOX_ENGINE_FLAG_ENABLE_SHOW_EXTENTS = 1u << 1u,
	NOX_ENGINE_FLAG_3 = 1u << 2u,
	NOX_ENGINE_FLAG_ENABLE_SHOW_AI = 1u << 3u,
	NOX_ENGINE_FLAG_ADMIN = 1u << 4u,
	NOX_ENGINE_FLAG_GODMODE = 1u << 5u,
	NOX_ENGINE_FLAG_7 = 1u << 6u,
	NOX_ENGINE_FLAG_8 = 1u << 7u,
	NOX_ENGINE_FLAG_9 = 1u << 8u,
	NOX_ENGINE_FLAG_ENABLE_WINDOWED_MODE = 1u << 9u,
	NOX_ENGINE_FLAG_ENABLE_SOFT_SHADOW_EDGE = 1u << 10u,
	NOX_ENGINE_DISABLE_SOFT_LIGHTS = 1u << 11u,
	NOX_ENGINE_FLAG_GAMELOOP_MEMDUMP = 1u << 12u,
	NOX_ENGINE_FLAG_14 = 1u << 13u,
	NOX_ENGINE_FLAG_15 = 1u << 14u,
	NOX_ENGINE_FLAG_ENABLE_NET_DEBUG = 1u << 15u,
	NOX_ENGINE_FLAG_DISABLE_TEXT_RENDERING = 1u << 16u,
	NOX_ENGINE_FLAG_18 = 1u << 17u,
	NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING = 1u << 18u,
	NOX_ENGINE_FLAG_20 = 1u << 19u,
	NOX_ENGINE_FLAG_DISABLE_FLOOR_RENDERING = 1u << 20u,
	NOX_ENGINE_FLAG_REPLAY_WRITE = 1u << 21u,
	NOX_ENGINE_FLAG_REPLAY_READ = 1u << 22u,
	NOX_ENGINE_FLAG_LOG_TO_FILE = 1u << 23u,
	NOX_ENGINE_FLAG_LOG_TO_CONSOLE = 1u << 24u,
	NOX_ENGINE_FLAG_LOCK_VIDEO_RESOLUTION = 1u << 25u,
	NOX_ENGINE_FLAG_27 = 1u << 26u,
	NOX_ENGINE_FLAG_SAVE_DEBUG = 1u << 27u,
	NOX_ENGINE_FLAG_ADDITIONAL_NETWORK_TEST = 1u << 28u,
	NOX_ENGINE_FLAG_LOG_BAND = 1u << 29u,
	NOX_ENGINE_FLAG_SLEEP = 1u << 30u,
	NOX_ENGINE_FLAG_PAUSE = 1u << 31u,
} nox_engine_flag;

#pragma pack(push, 1)
typedef struct nox_gui_server_ent_t {
	uint32_t field_0;             // 0, 0
	uint32_t field_1;             // 1, 4
	int sort_key;                 // 2, 8
	char addr[16];                // 3, 12
	int field_7;                  // 7, 28
	uint32_t field_8;             // 8, 32
	uint32_t field_9;             // 9, 36, TODO: server index?
	uint32_t field_10;            // 10, 40
	short field_11_0;             // 11, 44
	short field_11_2;             // 11, 46
	uint32_t version;             // 12, 48
	uint32_t field_13;            // 13, 52
	uint32_t field_14;            // 14, 56
	uint32_t field_15;            // 15, 60
	uint32_t field_16;            // 16, 64
	uint32_t field_17;            // 17, 68
	uint32_t field_18;            // 18, 72
	uint32_t field_19;            // 19, 76
	uint32_t field_20;            // 20, 80
	uint32_t field_21;            // 21, 84
	uint32_t field_22;            // 22, 88
	uint32_t field_23;            // 23, 92
	int ping;                     // 24, 96
	unsigned char status;         // 25, 100
	uint8_t field_25_1;           // 25, 101
	uint8_t field_25_2;           // 25, 102
	unsigned char players;        // 25, 103
	unsigned char max_players;    // 26, 104
	uint16_t field_26_1;          // 26, 105
	uint16_t field_26_3;          // 26, 107
	unsigned short port;          // 27, 109
	char map_name[9];             // 27, 111
	char server_name[15];         // 30, 120
	unsigned char field_33_3[20]; // 33, 135, TODO: [20]byte
	uint32_t field_38_3;          // 38, 155
	uint32_t field_39_3;          // 39, 159
	unsigned short flags;         // 40, 163
	unsigned short quest_level;   // 41, 165
	uint8_t field_41_3;           // 41, 167
	uint8_t field_42;             // 42, 168
} nox_gui_server_ent_t;
#pragma pack(pop)
_Static_assert(sizeof(nox_gui_server_ent_t) == 169, "wrong size of nox_gui_server_ent_t structure!");

typedef struct nox_waypoint_t nox_waypoint_t;

typedef struct nox_waypoint_inner {
	nox_waypoint_t* waypoint;
	uint8_t ind;
	uint8_t padding[3];
} nox_waypoint_inner;

typedef struct nox_waypoint_t {
	uint32_t ind;                  // 0, 0
	uint32_t field_1;              // 1, 4
	float2 pos;                    // 2, 8
	char name[76];                 // 4, 16
	nox_waypoint_inner points[32]; // 92
	uint32_t field_6[32];          // 348
	uint8_t points_cnt;            // 476
	uint8_t flags_2;               // 477
	uint8_t padding_7[2];          // to pad field 7 to 4 bytes
	uint32_t flags;                // 480
	nox_waypoint_t* next;          // 484
	nox_waypoint_t* prev;          // 488
	uint16_t key_x;                // 492
	uint16_t key_y;                // 494
	nox_waypoint_t* field_12;      // 496
	nox_waypoint_t* field_13;      // 500
	uint32_t field_14;             // 504
	uint32_t field_15;             // 508
	uint32_t field_16;             // 512
} nox_waypoint_t;
_Static_assert(sizeof(nox_waypoint_t) == 516, "wrong size of nox_waypoint_t structure!");

typedef struct nox_monsterDef_t nox_monsterDef_t;
typedef struct nox_monsterDef_t {
	char name[64];                      // 0, 0
	uint32_t experience;                // 16, 64, EXPERIENCE
	uint32_t health;                    // 17, 68, HEALTH
	uint32_t questHealth;               // 18, 72, QUESTHEALTH
	uint32_t speed;                     // 19, 76, SPEED
	float retreatRatio;                 // 20, 80, RETREAT_RATIO
	float resumeRatio;                  // 21, 84, RESUME_RATIO
	float fleeRange;                    // 22, 88, FLEE_RANGE
	uint32_t status;                    // 23, 92, STATUS
	float runMultiplier;                // 24, 96, RUN_MULTIPLIER
	uint32_t moveSoundFrameA;           // 25, 100, MOVE_SOUND_FRAME_A
	uint32_t moveSoundFrameB;           // 26, 104, MOVE_SOUND_FRAME_B
	uint32_t meleeAttackFrame;          // 27, 108, MELEE_ATTACK_FRAME
	float meleeAttackRange;             // 28, 112, MELEE_ATTACK_RANGE
	uint32_t meleeAttackDamage;         // 29, 116, MELEE_ATTACK_DAMAGE
	float meleeAttackImpact;            // 30, 120, MELEE_ATTACK_IMPACT
	uint32_t meleeAttackDamageType;     // 31, 124, MELEE_ATTACK_DAMAGE_TYPE
	uint32_t meleeAttackMinDelay;       // 32, 128, MELEE_ATTACK_MIN_DELAY
	uint32_t meleeAttackMaxDelay;       // 33, 132, MELEE_ATTACK_MAX_DELAY
	uint32_t meleeAttackPoisonChance;   // 34, 136, MELEE_ATTACK_POISON_CHANCE
	uint32_t meleeAttackPoisonStrength; // 35, 140, MELEE_ATTACK_POISON_STRENGTH
	uint32_t meleeAttackPoisonMax;      // 36, 144, MELEE_ATTACK_POISON_MAX
	char missileName[64];               // 37, 148, MISSILE_NAME
	float missileAttackRange;           // 53, 212, MISSILE_ATTACK_RANGE
	uint32_t missileAttackFrame;        // 54, 216, MISSILE_ATTACK_FRAME
	uint32_t missileAttackMinDelay;     // 55, 220, MISSILE_ATTACK_MIN_DELAY
	uint32_t missileAttackMaxDelay;     // 56, 224, MISSILE_ATTACK_MAX_DELAY
	void* dieFunc;                      // 57, 228, DIE_FUNCTION
	void* deadFunc;                     // 58, 232, DEAD_FUNCTION
	void* meleeStrikeFunc;              // 59, 236, MELEE_STRIKE_FUNCTION
	uint32_t typeInd;                   // 60, 240
	nox_monsterDef_t* next;             // 61, 244
} nox_monsterDef_t;
_Static_assert(sizeof(nox_monsterDef_t) == 248, "wrong size of nox_monsterDef_t structure!");

typedef struct nox_script_callback_t {
	uint32_t flags; // 0, 0
	int32_t func;   // 1, 4
} nox_script_callback_t;
_Static_assert(sizeof(nox_script_callback_t) == 8, "wrong size of nox_script_callback_t structure!");

typedef struct nox_ai_stack_item_t {
	uint32_t action;  // 0, 0
	uint32_t args[4]; // 1, 4
	uint32_t field_5; // 5, 20
} nox_ai_stack_item_t;
_Static_assert(sizeof(nox_ai_stack_item_t) == 24, "wrong size of nox_ai_stack_item_t structure!");

typedef struct nox_color3_t {
	uint8_t r; // 0, 0
	uint8_t g; // 0, 1
	uint8_t b; // 0, 2
} nox_color3_t;
_Static_assert(sizeof(nox_color3_t) == 3, "wrong size of nox_color3_t structure!");

// Mirrors server.MonsterUpdateData in Go.
typedef struct nox_object_Monster_data_t {
	uint32_t field_0;                            // 0, 0
	uint32_t field_1;                            // 1, 4
	uint32_t field_2;                            // 2, 8
	float2 path[32];                             // 3, 12
	uint32_t field_67;                           // 67, 268
	float2 field_68;                             // 68, 272
	uint32_t field_70;                           // 70, 280
	uint32_t field_71;                           // 71, 284
	uint32_t field_72;                           // 72, 288
	uint32_t field_73;                           // 73, 292
	uint32_t field_74;                           // 74, 296
	uint32_t field_75;                           // 75, 300
	uint32_t field_76;                           // 76, 304
	uint32_t field_77;                           // 77, 308
	uint32_t field_78;                           // 78, 312
	uint32_t field_79;                           // 79, 316
	uint32_t field_80;                           // 80, 320
	uint32_t field_81;                           // 81, 324
	uint32_t field_82;                           // 82, 328
	uint32_t field_83;                           // 83, 332
	uint32_t field_84;                           // 84, 336
	uint32_t field_85;                           // 85, 340
	uint32_t field_86;                           // 86, 344
	uint32_t field_87;                           // 87, 348
	uint32_t field_88;                           // 88, 352
	uint32_t field_89;                           // 89, 356
	uint32_t field_90;                           // 90, 360
	uint32_t field_91;                           // 91, 364
	uint32_t field_92;                           // 92, 368
	uint32_t field_93;                           // 93, 372
	uint32_t direction;                          // 94, 376
	float2 pos;                                  // 95, 380
	uint32_t field_97;                           // 97, 388, TODO: hear sound ind
	uint32_t field_98;                           // 98, 392, TODO: some frame/timestamp
	float field_99;                              // 99, 396
	float field_100;                             // 100, 400
	uint32_t field_101;                          // 101, 404, TODO: hear frame/timestamp
	uint32_t field_102;                          // 102, 408, TODO: hear distance
	uint16_t healthGraph[32];                    // 103, 412
	void* field_119;                             // 119, 476
	uint8_t field_120_0;                         // 120, 480
	uint8_t field_120_1;                         // 120, 481
	uint8_t field_120_2;                         // 120, 482
	uint8_t field_120_3;                         // 120, 483
	nox_monsterDef_t* monsterDef;                // 121, 484
	void* soundSet;                              // 122, 488
	uint32_t field_123;                          // 123, 492
	uint32_t field_124;                          // 124, 496
	uint32_t field_125;                          // 125, 500
	uint32_t field_126;                          // 126, 504
	uint32_t field_127;                          // 127, 508
	uint32_t field_128;                          // 128, 512
	uint32_t field_129;                          // 129, 516, TODO: some timestamp
	uint32_t field_130;                          // 130, 520
	uint32_t field_131;                          // 131, 524
	uint32_t field_132;                          // 132, 528
	uint32_t field_133;                          // 133, 532
	uint32_t field_134;                          // 134, 536
	uint32_t field_135;                          // 135, 540
	int8_t aiStackInd;                           // 136, 544
	uint8_t field_136_1;                         // 136, 545
	uint16_t field_136_2;                        // 136, 546
	uint32_t field_137;                          // 137, 548
	nox_ai_stack_item_t aiStack[24];             // 138, 552
	uint8_t field_282_0;                         // 282, 1128, TODO: current stamina?
	uint8_t field_282_1;                         // 282, 1129
	uint16_t field_282_2;                        // 282, 1130
	uint32_t field_283;                          // 283, 1132
	uint32_t field_284;                          // 284, 1136
	uint32_t field_285;                          // 285, 1140
	uint32_t field_286;                          // 286, 1144
	uint32_t field_287;                          // 287, 1148
	uint32_t field_288;                          // 288, 1152
	uint32_t field_289;                          // 289, 1156
	uint32_t field_290;                          // 290, 1160
	uint32_t field_291;                          // 291, 1164
	uint32_t field_292;                          // 292, 1168
	uint32_t field_293;                          // 293, 1172
	uint32_t field_294;                          // 294, 1176
	uint32_t field_295;                          // 295, 1180
	uint32_t field_296;                          // 296, 1184
	uint32_t field_297;                          // 297, 1188
	uint32_t field_298;                          // 298, 1192
	nox_object_t* currentEnemy;                  // 299, 1196
	uint32_t field_300;                          // 300, 1200
	uint32_t field_301;                          // 301, 1204
	uint32_t field_302;                          // 302, 1208
	uint32_t field_303;                          // 303, 1212
	uint32_t field_304;                          // 304, 1216
	uint32_t field_305;                          // 305, 1220
	nox_script_callback_t scriptLookingForEnemy; // 306, 1224
	nox_script_callback_t scriptEnemySighted;    // 308, 1232
	nox_script_callback_t scriptChangeFocus;     // 310, 1240
	nox_script_callback_t scriptIsHit;           // 312, 1248
	nox_script_callback_t scriptRetreat;         // 314, 1256
	nox_script_callback_t scriptDeath;           // 316, 1264
	nox_script_callback_t scriptCollision;       // 318, 1272
	nox_script_callback_t scriptHearEnemy;       // 320, 1280
	nox_script_callback_t scriptEndOfWaypoint;   // 322, 1288
	nox_script_callback_t scriptLostEnemy;       // 324, 1296
	float aggression;                            // 326, 1304
	float aggression2;                           // 327, 1308
	float sightRange;                            // 328, 1312
	float field_329;                             // 329, 1316
	float field_330;                             // 330, 1320
	uint32_t field_331;                          // 331, 1324, TODO: strength stat?
	float field_332;                             // 332, 1328, TODO: speed stat?
	uint32_t field_333;                          // 333, 1332, TODO: roam flags?
	float retreatLevel;                          // 334, 1336
	uint32_t field_335;                          // 335, 1340
	float resumeLevel;                           // 336, 1344
	uint32_t field_337;                          // 337, 1348
	float field_338;                             // 338, 1352, TODO: something health-related
	float fleeRange;                             // 339, 1356
	uint32_t aiAction;                           // 340, 1360
	uint32_t field_341;                          // 341, 1364
	uint32_t field_342;                          // 342, 1368
	uint32_t field_343;                          // 343, 1372
	uint32_t field_344;                          // 344, 1376
	uint32_t field_345;                          // 345, 1380
	uint32_t field_346;                          // 346, 1384
	uint32_t field_347;                          // 347, 1388
	uint32_t field_348;                          // 348, 1392
	uint32_t field_349;                          // 349, 1396
	uint32_t field_350;                          // 350, 1400
	uint32_t field_351;                          // 351, 1404
	uint32_t field_352;                          // 352, 1408
	uint32_t field_353;                          // 353, 1412
	uint32_t field_354;                          // 354, 1416
	uint32_t field_355;                          // 355, 1420
	uint32_t field_356;                          // 356, 1424
	uint32_t field_357;                          // 357, 1428
	uint32_t field_358;                          // 358, 1432
	uint32_t field_359;                          // 359, 1436
	uint32_t statusFlags;                        // 360, 1440
	uint32_t field_361;                          // 361, 1444
	uint16_t field_362_0;                        // 362, 1448
	uint16_t field_362_2;                        // 362, 1450
	uint32_t field_363;                          // 363, 1452
	uint16_t field_364_0;                        // 364, 1456
	uint16_t field_364_2;                        // 364, 1458
	uint32_t field_365;                          // 365, 1460
	uint16_t field_366_0;                        // 366, 1464
	uint16_t field_366_2;                        // 366, 1466
	uint32_t field_367;                          // 367, 1468
	uint16_t field_368_0;                        // 368, 1472
	uint16_t field_368_2;                        // 368, 1474
	uint32_t field_369;                          // 369, 1476
	uint16_t field_370_0;                        // 370, 1480
	uint16_t field_370_2;                        // 370, 1482
	uint32_t field_371;                          // 371, 1484
	uint32_t field_372;                          // 372, 1488
	uint32_t field_373;                          // 373, 1492
	uint32_t field_374;                          // 374, 1496
	uint32_t field_375;                          // 375, 1500
	uint32_t field_376;                          // 376, 1504
	uint32_t field_377;                          // 377, 1508
	uint32_t field_378;                          // 378, 1512
	uint32_t field_379;                          // 379, 1516
	uint32_t field_380;                          // 380, 1520
	uint32_t field_381;                          // 381, 1524
	uint32_t field_382;                          // 382, 1528
	uint32_t field_383;                          // 383, 1532
	uint32_t field_384;                          // 384, 1536
	uint32_t field_385;                          // 385, 1540
	uint32_t field_386;                          // 386, 1544
	uint32_t field_387;                          // 387, 1548
	uint32_t field_388;                          // 388, 1552
	uint32_t field_389;                          // 389, 1556
	uint32_t field_390;                          // 390, 1560
	uint32_t field_391;                          // 391, 1564
	uint32_t field_392;                          // 392, 1568
	uint32_t field_393;                          // 393, 1572
	uint32_t field_394;                          // 394, 1576
	uint32_t field_395;                          // 395, 1580
	uint32_t field_396;                          // 396, 1584
	uint32_t field_397;                          // 397, 1588
	uint32_t field_398;                          // 398, 1592
	uint32_t field_399;                          // 399, 1596
	uint32_t field_400;                          // 400, 1600
	uint32_t field_401;                          // 401, 1604
	uint32_t field_402;                          // 402, 1608
	uint32_t field_403;                          // 403, 1612
	uint32_t field_404;                          // 404, 1616
	uint32_t field_405;                          // 405, 1620
	uint32_t field_406;                          // 406, 1624
	uint32_t field_407;                          // 407, 1628
	uint32_t field_408;                          // 408, 1632
	uint32_t field_409;                          // 409, 1636
	uint32_t field_410;                          // 410, 1640
	uint32_t field_411;                          // 411, 1644
	uint32_t field_412;                          // 412, 1648
	uint32_t field_413;                          // 413, 1652
	uint32_t field_414;                          // 414, 1656
	uint32_t field_415;                          // 415, 1660
	uint32_t field_416;                          // 416, 1664
	uint32_t field_417;                          // 417, 1668
	uint32_t field_418;                          // 418, 1672
	uint32_t field_419;                          // 419, 1676
	uint32_t field_420;                          // 420, 1680
	uint32_t field_421;                          // 421, 1684
	uint32_t field_422;                          // 422, 1688
	uint32_t field_423;                          // 423, 1692
	uint32_t field_424;                          // 424, 1696
	uint32_t field_425;                          // 425, 1700
	uint32_t field_426;                          // 426, 1704
	uint32_t field_427;                          // 427, 1708
	uint32_t field_428;                          // 428, 1712
	uint32_t field_429;                          // 429, 1716
	uint32_t field_430;                          // 430, 1720
	uint32_t field_431;                          // 431, 1724
	uint32_t field_432;                          // 432, 1728
	uint32_t field_433;                          // 433, 1732
	uint32_t field_434;                          // 434, 1736
	uint32_t field_435;                          // 435, 1740
	uint32_t field_436;                          // 436, 1744
	uint32_t field_437;                          // 437, 1748
	uint32_t field_438;                          // 438, 1752
	uint32_t field_439;                          // 439, 1756
	uint32_t field_440;                          // 440, 1760
	uint32_t field_441;                          // 441, 1764
	uint32_t field_442;                          // 442, 1768
	uint32_t field_443;                          // 443, 1772
	uint32_t field_444;                          // 444, 1776
	uint32_t field_445;                          // 445, 1780
	uint32_t field_446;                          // 446, 1784
	uint32_t field_447;                          // 447, 1788
	uint32_t field_448;                          // 448, 1792
	uint32_t field_449;                          // 449, 1796
	uint32_t field_450;                          // 450, 1800
	uint32_t field_451;                          // 451, 1804
	uint32_t field_452;                          // 452, 1808
	uint32_t field_453;                          // 453, 1812
	uint32_t field_454;                          // 454, 1816
	uint32_t field_455;                          // 455, 1820
	uint32_t field_456;                          // 456, 1824
	uint32_t field_457;                          // 457, 1828
	uint32_t field_458;                          // 458, 1832
	uint32_t field_459;                          // 459, 1836
	uint32_t field_460;                          // 460, 1840
	uint32_t field_461;                          // 461, 1844
	uint32_t field_462;                          // 462, 1848
	uint32_t field_463;                          // 463, 1852
	uint32_t field_464;                          // 464, 1856
	uint32_t field_465;                          // 465, 1860
	uint32_t field_466;                          // 466, 1864
	uint32_t field_467;                          // 467, 1868
	uint32_t field_468;                          // 468, 1872
	uint32_t field_469;                          // 469, 1876
	uint32_t field_470;                          // 470, 1880
	uint32_t field_471;                          // 471, 1884
	uint32_t field_472;                          // 472, 1888
	uint32_t field_473;                          // 473, 1892
	uint32_t field_474;                          // 474, 1896
	uint32_t field_475;                          // 475, 1900
	uint32_t field_476;                          // 476, 1904
	uint32_t field_477;                          // 477, 1908
	uint32_t field_478;                          // 478, 1912
	uint32_t field_479;                          // 479, 1916
	uint32_t field_480;                          // 480, 1920
	uint32_t field_481;                          // 481, 1924
	uint32_t field_482;                          // 482, 1928
	uint32_t field_483;                          // 483, 1932
	uint32_t field_484;                          // 484, 1936
	uint32_t field_485;                          // 485, 1940
	uint32_t field_486;                          // 486, 1944
	uint32_t field_487;                          // 487, 1948
	uint32_t field_488;                          // 488, 1952
	uint32_t field_489;                          // 489, 1956
	uint32_t field_490;                          // 490, 1960
	uint32_t field_491;                          // 491, 1964
	uint32_t field_492;                          // 492, 1968
	uint32_t field_493;                          // 493, 1972
	uint32_t field_494;                          // 494, 1976
	uint32_t field_495;                          // 495, 1980
	uint32_t field_496;                          // 496, 1984
	uint32_t field_497;                          // 497, 1988
	uint32_t field_498;                          // 498, 1992
	uint32_t field_499;                          // 499, 1996
	uint32_t field_500;                          // 500, 2000
	uint32_t field_501;                          // 501, 2004
	uint32_t field_502;                          // 502, 2008
	uint32_t field_503;                          // 503, 2012
	uint32_t field_504;                          // 504, 2016
	uint32_t field_505;                          // 505, 2020
	uint32_t field_506;                          // 506, 2024
	uint32_t field_507;                          // 507, 2028
	uint32_t field_508;                          // 508, 2032
	uint32_t field_509;                          // 509, 2036
	uint32_t field_510;                          // 510, 2040
	uint32_t field_511;                          // 511, 2044
	uint32_t field_512;                          // 512, 2048
	uint32_t field_513;                          // 513, 2052
	uint32_t field_514;                          // 514, 2056, TODO: weapon damage type?
	uint32_t field_515;                          // 515, 2060
	uint32_t field_516;                          // 516, 2064
	uint32_t field_517;                          // 517, 2068
	uint32_t field_518;                          // 518, 2072
	nox_color3_t color[6];                       // 519, 2076
	uint8_t field_523_2;                         // 523, 2094
	uint8_t field_523_3;                         // 523, 2095
	int32_t dialogStartFunc;                     // 524, 2096
	int32_t dialogEndFunc;                       // 525, 2100
	uint8_t dialogFlags;                         // 526, 2104
	uint8_t dialogResult;                        // 526, 2105
	uint8_t dialogPortraitBuf[30];               // 526, 2106, TODO: size is a wild guess
	uint32_t field_534;                          // 534, 2136
	uint32_t field_535[8];                       // 535, 2140
	uint8_t field_543_0;                         // 543, 2172
	uint8_t field_543_1;                         // 543, 2173
	uint16_t field_543_2;                        // 543, 2174
	nox_object_t* field_544;                     // 544, 2176, TODO: correct type?
	uint32_t field_545;                          // 545, 2180
	uint32_t field_546;                          // 546, 2184
	uint32_t field_547;                          // 547, 2188
	nox_object_t* field_548;                     // 548, 2192
	uint32_t field_549;                          // 549, 2196
} nox_object_Monster_data_t;
_Static_assert(sizeof(nox_object_Monster_data_t) == 2200, "wrong size of nox_object_Monster_data_t structure!");

typedef struct nox_playerName_list_item_t {
	nox_list_item_t list; // 0, 0
	char name[12];        // 3, 12, copy of nox_playerInfo.field_2096
	uint32_t field_24;    // 6, 24, copy of nox_playerInfo.field_2068
	uint8_t playerClass;  // 7, 28
	uint8_t padding_7[3]; // 7, 29
} nox_playerName_list_item_t;
_Static_assert(sizeof(nox_playerName_list_item_t) == 32, "wrong size of nox_playerName_list_item_t structure!");

typedef struct nox_playerInfo_list_item_t {
	nox_list_item_t list;   // 0, 0
	nox_playerInfo* player; // 3, 12
} nox_playerInfo_list_item_t;
_Static_assert(sizeof(nox_playerInfo_list_item_t) == 16, "wrong size of nox_playerInfo_list_item_t structure!");

typedef struct nox_journalQuest_t nox_journalQuest_t;
typedef struct nox_journalQuest_t {
	char name[132];           // 0, 0
	uint32_t type;            // 33, 132, 0 - int, 1 - bool
	uint32_t value;           // 34, 136, also read as float
	nox_journalQuest_t* next; // 35, 140
	nox_journalQuest_t* prev; // 36, 144
} nox_journalQuest_t;
_Static_assert(sizeof(nox_journalQuest_t) == 148, "wrong size of nox_journalQuest_t structure!");

typedef struct nox_mapgen_prefabIndex_t {
	char name[64];       // 0, 0
	float field_64;      // 16, 64
	float field_68;      // 17, 68
	uint32_t fileOffset; // 18, 72
} nox_mapgen_prefabIndex_t;
_Static_assert(sizeof(nox_mapgen_prefabIndex_t) == 76, "wrong size of nox_mapgen_prefabIndex_t structure!");

typedef struct nox_mapgen_tile_item_t nox_mapgen_tile_item_t;
typedef struct nox_mapgen_tile_item_t {
	nox_tile_t* tile;             // 0, 0
	float x;                      // 1, 4
	float y;                      // 2, 8
	uint8_t field_12;             // 3, 12
	uint8_t padding_3[3];         // 3, 13
	nox_mapgen_tile_item_t* next; // 4, 16
	nox_mapgen_tile_item_t* prev; // 5, 20
} nox_mapgen_tile_item_t;
_Static_assert(sizeof(nox_mapgen_tile_item_t) == 24, "wrong size of nox_mapgen_tile_item_t structure!");

// Mirrors server.Wall in Go.
typedef struct nox_wall_t nox_wall_t;
typedef struct nox_wall_t {
	uint8_t dir;            // 0, 0
	uint8_t tile;           // 0, 1
	uint8_t field_2;        // 0, 2
	uint8_t field_3;        // 0, 3
	uint8_t flags;          // 1, 4
	uint8_t x;              // 1, 5
	uint8_t y;              // 1, 6
	uint8_t health;         // 1, 7
	uint16_t field_8;       // 2, 8
	uint16_t field_10;      // 2, 10
	uint32_t field_12;      // 3, 12
	nox_wall_t* nextByPos;  // 4, 16
	nox_wall_t* next;       // 5, 20
	nox_wall_t* nextByY;    // 6, 24
	void* data;             // 7, 28
	uint32_t field_32;      // 8, 32
} nox_wall_t;
_Static_assert(sizeof(nox_wall_t) == 36, "wrong size of nox_wall_t structure!");

typedef struct nox_protection_t nox_protection_t;
typedef struct nox_protection_t {
	uint32_t key;           // 0, 0
	uint32_t value;         // 1, 4
	nox_protection_t* next; // 2, 8
	nox_protection_t* prev; // 3, 12
} nox_protection_t;
_Static_assert(sizeof(nox_protection_t) == 16, "wrong size of nox_protection_t structure!");

typedef struct nox_wstring_list_item_t {
	nox_list_item_t list; // 0, 0
	wchar2_t text[256];   // 3, 12
} nox_wstring_list_item_t;
_Static_assert(sizeof(nox_wstring_list_item_t) == 524, "wrong size of nox_wstring_list_item_t structure!");

uint32_t gameFrame();
uint32_t gameFPS();

typedef struct {
  uint16_t wYear;
  uint16_t wMonth;
  uint16_t wDayOfWeek;
  uint16_t wDay;
  uint16_t wHour;
  uint16_t wMinute;
  uint16_t wSecond;
  uint16_t wMilliseconds;
} noxSYSTEMTIME;
_Static_assert(sizeof(noxSYSTEMTIME) == 16, "wrong size of SYSTEMTIME structure!");

void noxGetLocalTime(noxSYSTEMTIME* lpSystemTime);

// See timer.go for definition
typedef struct timer timer;

// See timer.go for definition
typedef struct timerGroup timerGroup;

#endif // NOX_DEFS_H
