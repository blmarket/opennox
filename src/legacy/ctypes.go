// Pure-Go layout-compatible definitions extracted from legacy C headers.
package legacy

import "unsafe"

var _ = unsafe.Sizeof(0)

type wchar2_t = uint16

const (
	NOX_CLIENT_VERS_CODE                       = 0x000F039A
	NOX_CONSOLE_RED                            = 6
	NOX_CONSOLE_WHITE                          = 4
	NOX_DEFAULT_WIDTH                          = 640
	NOX_DEFAULT_HEIGHT                         = 480
	NOX_MAX_WIDTH                              = 3840
	NOX_MAX_HEIGHT                             = 2160
	NOX_ENGINE_FLAG_ENABLE_SHOW_AI             = 0x8
	NOX_ENGINE_FLAG_GODMODE                    = 0x20
	NOX_ENGINE_FLAG_ENABLE_NET_DEBUG           = 0x8000
	NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING = 0x40000
	NOX_ENGINE_FLAG_DISABLE_FLOOR_RENDERING    = 0x100000
	NOX_ENGINE_FLAG_REPLAY_READ                = 0x400000
	NOX_ENGINE_FLAG_ADDITIONAL_NETWORK_TEST    = 0x10000000
	NOX_GUI_ANIM_OUT_DONE                      = 1
	NOX_GUI_ANIM_OUT                           = 2
	NOX_GUI_ANIM_IN                            = 3
	NOX_INVENTORY_ROW_COUNT                    = 21
	NOX_INVENTORY_COL_COUNT                    = 4
	NOX_INVENTORY_CELLS_MAX                    = 84
	NOX_PLAYERINFO_MAX                         = 32
	NOX_PLAYER_MAX_LEVEL                       = 10
	NOX_WIN_LAYER_BACK                         = 64
	SEEK_SET                                   = 0
	SEEK_CUR                                   = 1
	SEEK_END                                   = 2
)

const (
	sizeof_nox_collide_hit_t      = unsafe.Sizeof(nox_collide_hit_t{})
	sizeof_nox_entryField_data    = unsafe.Sizeof(nox_entryField_data{})
	sizeof_nox_friend_list_t      = unsafe.Sizeof(nox_friend_list_t{})
	sizeof_nox_gui_server_ent_t   = uintptr(169)
	sizeof_nox_health_change_t    = unsafe.Sizeof(nox_health_change_t{})
	sizeof_nox_inventory_cell_t   = unsafe.Sizeof(nox_inventory_cell_t{})
	sizeof_nox_monster_list_t     = unsafe.Sizeof(nox_monster_list_t{})
	sizeof_nox_pending_own_t      = unsafe.Sizeof(nox_pending_own_t{})
	sizeof_nox_respawn_t          = unsafe.Sizeof(nox_respawn_t{})
	sizeof_nox_savegame_xxx       = uintptr(1278)
	sizeof_nox_scrollListBox_item = unsafe.Sizeof(nox_scrollListBox_item{})
	sizeof_nox_spawn_t            = unsafe.Sizeof(nox_spawn_t{})
	sizeof_nox_trade_item_t       = unsafe.Sizeof(nox_trade_item_t{})
	sizeof_nox_trade_session_t    = unsafe.Sizeof(nox_trade_session_t{})
	sizeof_nox_vote_t             = unsafe.Sizeof(nox_vote_t{})
	sizeof_nox_window_yyy         = unsafe.Sizeof(nox_window_yyy{})
	sizeof_obj_5D4594_2650668_t   = unsafe.Sizeof(obj_5D4594_2650668_t{})
)

type FILE = c_struct__IO_FILE

type HSAMPLE *c_struct__SAMPLE

type HSTREAM *c_struct__STREAM

type float2 = c_struct_float2

type float4 = c_struct_float4

type int2 = c_struct_int2

type int4 = c_struct_int4

type noxSYSTEMTIME = cstruct_3

type nox_alloc_class = c_struct_nox_alloc_class

type nox_allowed_user_t = c_struct_nox_allowed_user_t

type nox_audio_channel_t = c_struct_nox_audio_channel_t

type nox_audio_driver_t = c_struct_nox_audio_driver_t

type nox_audio_sample_cache_t = c_struct_nox_audio_sample_cache_t

type nox_audio_voice_t = c_struct_nox_audio_voice_t

type nox_banned_user_t = c_struct_nox_banned_user_t

type nox_chat_bubble_t = c_struct_nox_chat_bubble_t

type nox_collide_hit_t = c_struct_nox_collide_hit_t

type nox_draw_viewport_t = c_struct_nox_draw_viewport_t

type nox_drawable = c_struct_nox_drawable

type nox_engine_flag uint32

type nox_entryField_data = c_struct_nox_entryField_data

type nox_friend_list_t = c_struct_nox_friend_list_t

type nox_group_fn_t *[0]byte

type nox_gui_anim_state uint32

type nox_gui_animation = c_struct_nox_gui_animation

type nox_gui_server_ent_t = c_struct_nox_gui_server_ent_t

type nox_health_change_t = c_struct_nox_health_change_t

type nox_important_msg_t = c_struct_nox_important_msg_t

type nox_inventory_cell_t = c_struct_nox_inventory_cell_t

type nox_journalQuest_t = c_struct_nox_journalQuest_t

type nox_list_item_t = c_struct_nox_list_item_t

type nox_magic_entity_t = c_struct_nox_magic_entity_t

type nox_map_list_item = c_struct_nox_map_list_item

type nox_mapgen_contains_t = c_struct_nox_mapgen_contains_t

type nox_mapgen_decorItem_t = c_struct_nox_mapgen_decorItem_t

type nox_mapgen_decorSet_t = c_struct_nox_mapgen_decorSet_t

type nox_mapgen_decor_t = c_struct_nox_mapgen_decor_t

type nox_mapgen_foreach_t = c_struct_nox_mapgen_foreach_t

type nox_mapgen_gridCell_t = c_struct_nox_mapgen_gridCell_t

type nox_mapgen_itemSet_t = c_struct_nox_mapgen_itemSet_t

type nox_mapgen_prefab_t = c_struct_nox_mapgen_prefab_t

type nox_mapgen_roomObj_t = c_struct_nox_mapgen_roomObj_t

type nox_mapgen_room_t = c_struct_nox_mapgen_room_t

type nox_mapgen_wallFloorItem_t = c_struct_nox_mapgen_wallFloorItem_t

type nox_mapgen_wallFloor_t = c_struct_nox_mapgen_wallFloor_t

type nox_memfile = cstruct_2

type nox_monsterDef_t = c_struct_nox_monsterDef_t

type nox_monster_list_t = c_struct_nox_monster_list_t

type nox_monster_soundset_t = c_struct_nox_monster_soundset_t

type nox_object_Monster_data_t = c_struct_nox_object_Monster_data_t

type nox_object_t = c_struct_nox_object_t

type nox_packet_field_t = c_struct_nox_packet_field_t

type nox_packet_t = c_struct_nox_packet_t

type nox_pending_own_t = c_struct_nox_pending_own_t

type nox_playerInfo = c_struct_nox_playerInfo

type nox_playerInfo_journal = c_struct_nox_playerInfo_journal

type nox_playerInfo_list_item_t = c_struct_nox_playerInfo_list_item_t

type nox_playerName_list_item_t = c_struct_nox_playerName_list_item_t

type nox_player_polygon_check_data = c_struct_nox_player_polygon_check_data

type nox_player_team_member_t = c_struct_nox_player_team_member_t

type nox_player_team_t = c_struct_nox_player_team_t

type nox_playrlst_item_t = c_struct_nox_playrlst_item_t

type nox_point = cstruct_0

type nox_polygon_point_remap_t = c_struct_nox_polygon_point_remap_t

type nox_protection_t = c_struct_nox_protection_t

type nox_rect = cstruct_93

type nox_render_data_t = c_struct_nox_render_data_t

type nox_respawn_t = c_struct_nox_respawn_t

type nox_savegame_xxx = c_struct_nox_savegame_xxx

type nox_screenParticle = c_struct_nox_screenParticle

type nox_scrollListBox_data = cstruct_46

type nox_scrollListBox_item = cstruct_47

type nox_shape = c_struct_nox_shape

type nox_shape_kind uint32

type nox_slider_data = c_struct_nox_slider_data

type nox_spawn_t = c_struct_nox_spawn_t

type nox_staticText_data = cstruct_138

type nox_team_t = cstruct_59

type nox_thing = c_struct_nox_thing

type nox_thing_animate_draw_t = c_struct_nox_thing_animate_draw_t

type nox_thing_cond_animate_draw_t = c_struct_nox_thing_cond_animate_draw_t

type nox_thing_static_draw_t = c_struct_nox_thing_static_draw_t

type nox_thing_static_random_draw_t = c_struct_nox_thing_static_random_draw_t

type nox_things_imageRef_t = c_struct_nox_things_imageRef_t

type nox_tileDef_t = cstruct_86

type nox_tile_t = c_struct_nox_tile_t

type nox_trade_item_t = c_struct_nox_trade_item_t

type nox_trade_session_t = c_struct_nox_trade_session_t

type nox_video_bag_image_t = c_struct_nox_video_bag_image_t

type nox_vote_t = c_struct_nox_vote_t

type nox_wall_secret_t = c_struct_nox_wall_secret_t

type nox_waypoint_t = c_struct_nox_waypoint_t

type nox_window = c_struct_nox_window

type nox_window_data = c_struct_nox_window_data

type nox_window_flags uint32

type nox_window_yyy = c_struct_nox_window_yyy

type nox_wstring_list_item_t = c_struct_nox_wstring_list_item_t

type obj_412ae0_t = c_struct_obj_412ae0_t

type obj_5D4594_2650668_t = cstruct_105

type obj_5D4594_754088_t = cstruct_43

type pixel8888 = c_struct_pixel8888

type c_struct__IO_FILE struct{ _ [0]byte }

type c_struct__SAMPLE struct{ _ [0]byte }

type c_struct__STREAM struct{ _ [0]byte }

type cstruct_0 struct {
	x int32
	y int32
}

type cstruct_105 struct {
	field_0   uint8
	field_0_1 uint8
	field_0_2 uint16
	field_1   int32
	field_2   int32
	field_3   int32
	field_4   int32
	field_5   unsafe.Pointer
	field_6   int32
	field_7   int32
	field_8   int32
	field_9   int32
	field_10  unsafe.Pointer
}

type cstruct_138 struct {
	text   *uint16
	center uint32
	glow   uint32
}

type cstruct_2 struct {
	data *int8
	size int32
	cur  int32
	end  int32
}

type cstruct_3 struct {
	wYear         uint16
	wMonth        uint16
	wDayOfWeek    uint16
	wDay          uint16
	wHour         uint16
	wMinute       uint16
	wSecond       uint16
	wMilliseconds uint16
}

type cstruct_43 struct {
	fnc     *[0]byte
	field_4 int32
	name    [12]int8
}

type cstruct_46 struct {
	count       uint16
	line_height uint16
	field_1     uint32
	field_2     uint32
	field_3     uint32
	field_4     uint32
	field_5     uint32
	items       *cstruct_47
	field_7     unsafe.Pointer
	field_8     unsafe.Pointer
	field_9     unsafe.Pointer
	field_10    uint32
	field_11_0  uint16
	field_11_1  uint16
	field_12    *uint32
	field_13_0  uint16
	field_13_1  uint16
}

type cstruct_47 struct {
	field_0   uint32
	text      [256]uint16
	field_129 uint32
	field_130 uint32
}

type cstruct_59 struct {
	name     [21]uint16
	field_42 uint16
	field_44 uint32
	field_48 uint32
	lessons  int32
	def_ind  uint8
	field_57 uint8
	ind      uint8
	field_59 uint8
	field_60 uint32
	active   uint32
	field_68 uint32
	field_72 unsafe.Pointer
	field_76 uint32
}

type cstruct_6 struct {
	field_0 uint16
	field_4 uint16
	field_8 uint32
}

type cstruct_86 struct {
	name     [32]int8
	data_32  **c_struct_nox_video_bag_image_t
	field_36 int32
	field_40 int32
	field_44 uint16
	field_46 uint16
	color_48 uint32
	field_52 uint8
	field_53 uint8
	field_54 uint8
	field_55 uint8
	field_56 uint8
	field_57 uint8
	field_58 uint8
	field_59 uint8
}

type cstruct_93 struct {
	min_x int32
	min_y int32
	max_x int32
	max_y int32
}

type c_struct_float2 struct {
	field_0 float32
	field_4 float32
}

type c_struct_float4 struct {
	field_0 float32
	field_4 float32
	field_8 float32
	field_C float32
}

type c_struct_int2 struct {
	field_0 int32
	field_4 int32
}

type c_struct_int4 struct {
	field_0 int32
	field_4 int32
	field_8 int32
	field_C int32
}

type c_struct_nox_ai_stack_item_t struct {
	action  uint32
	args    [4]uint32
	field_5 uint32
}

type c_struct_nox_alloc_class struct{ _ [0]byte }

type c_struct_nox_allowed_user_t struct {
	list c_struct_nox_list_item_t
	name [26]uint16
}

type c_struct_nox_audio_channel_t struct {
	list      [3]unsafe.Pointer
	field_12  uint32
	field_16  uint32
	field_20  *c_struct_nox_audio_driver_t
	field_24  uint32
	field_28  uint32
	field_32  [7]uint32
	field_60  [7]uint32
	field_88  [24]uint32
	field_184 unsafe.Pointer
	field_188 uint32
	field_192 uint32
	field_196 uint32
	field_200 [3]unsafe.Pointer
	field_212 uint32
	field_216 *[0]byte
	field_220 uint32
	field_224 uint64
	field_232 uint64
	field_240 uint64
	field_248 uint64
	field_256 unsafe.Pointer
	field_260 uint32
}

type c_struct_nox_audio_driver_t struct {
	list     [3]unsafe.Pointer
	field_12 unsafe.Pointer
	field_16 uint32
	field_20 uint32
	channels [16]*c_struct_nox_audio_channel_t
}

type c_struct_nox_audio_sample_cache_t struct {
	field_0  unsafe.Pointer
	field_4  unsafe.Pointer
	field_8  unsafe.Pointer
	list     [3]unsafe.Pointer
	field_24 uint32
}

type c_struct_nox_audio_voice_t struct {
	list      [3]unsafe.Pointer
	field_12  uint32
	field_16  [24]uint32
	field_112 unsafe.Pointer
	field_116 unsafe.Pointer
	field_120 uint32
	field_124 uint32
	field_128 uint32
	field_132 *c_struct_nox_audio_channel_t
	field_136 unsafe.Pointer
	field_140 unsafe.Pointer
	field_144 unsafe.Pointer
	field_148 unsafe.Pointer
	field_152 uint32
	field_156 uint32
	field_160 uint32
	field_164 uint32
	field_168 uint32
	field_172 unsafe.Pointer
	field_176 [24]uint32
	field_272 unsafe.Pointer
	field_276 unsafe.Pointer
	field_280 unsafe.Pointer
	field_284 unsafe.Pointer
	field_288 *uint32
	field_292 uint32
	field_296 uint32
	field_300 uint32
	field_304 uint32
	field_308 uint32
}

type c_struct_nox_banned_user_t struct {
	list   c_struct_nox_list_item_t
	name   [26]uint16
	until  uint64
	serial [24]int8
}

type c_struct_nox_chat_bubble_t struct {
	text      [318]uint16
	field_636 uint32
	frame     uint32
	field_644 uint16
	field_646 uint16
	x         uint32
	y         uint32
	net_code  uint32
	visible   uint32
	field_664 uint32
	drawable  uint32
	width     uint32
	height    uint32
	index     uint32
	next      *c_struct_nox_chat_bubble_t
	prev      *c_struct_nox_chat_bubble_t
}

type c_struct_nox_collide_hit_t struct {
	next_bucket *c_struct_nox_collide_hit_t
	next        *c_struct_nox_collide_hit_t
	obj1        uint32
	obj2        uint32
	normal      c_struct_float2
	bucket      uint32
}

type c_struct_nox_color3_t struct {
	r uint8
	g uint8
	b uint8
}

type c_struct_nox_draw_viewport_t struct {
	x1       int32
	y1       int32
	x2       int32
	y2       int32
	field_4  int32
	field_5  int32
	field_6  int32
	field_7  int32
	width    int32
	height   int32
	field_10 uint32
	field_11 uint32
	field_12 int32
}

type c_struct_nox_drawable struct {
	field_0             uint32
	field_1             uint32
	field_2             unsafe.Pointer
	pos                 cstruct_0
	field_5             uint32
	field_6             uint32
	field_7             uint32
	field_8             uint32
	field_9             uint32
	field_10            uint32
	shape               c_struct_nox_shape
	field_24            float32
	field_25            float32
	z                   uint16
	field_26_1          uint16
	field_27            uint32
	flags28             uint32
	flags29             uint32
	flags30             uint32
	buffs               uint32
	field_32            uint32
	field_33            uint32
	light_flags         uint32
	light_intensity     float32
	light_intensity_rad uint32
	light_intensity_u16 uint32
	light_color_r       uint32
	light_color_g       uint32
	light_color_b       uint32
	field_41_0          uint16
	field_41_1          uint16
	field_42            uint32
	field_43            uint32
	field_44            uint32
	data_45             [5]uint32
	data_50             [10]uint32
	data_60             [5]uint32
	field_65            uint32
	field_66            uint32
	field_67            uint32
	field_68            uint32
	field_69            uint32
	flags70             uint32
	field_71            uint32
	field_72            uint32
	field_73_1          uint16
	field_73_2          uint16
	vel_z               int8
	field_74_2          uint8
	field_74_3          uint8
	field_74_4          uint8
	draw_func           *[0]byte
	field_76            unsafe.Pointer
	field_77            uint32
	field_78            uint32
	field_79            uint32
	field_80            uint32
	field_81            uint32
	field_82            uint32
	field_83            uint32
	field_84            uint32
	field_85            uint32
	field_86            uint32
	field_87            uint32
	field_88            uint32
	field_89            uint32
	field_90            *c_struct_nox_drawable
	field_91            *c_struct_nox_drawable
	field_92            *c_struct_nox_drawable
	field_93            *c_struct_nox_drawable
	field_94            uint32
	field_95            uint32
	field_96            uint32
	field_97            *c_struct_nox_drawable
	field_98            *c_struct_nox_drawable
	field_99            **c_struct_nox_drawable
	field_100           *c_struct_nox_drawable
	field_101           *c_struct_nox_drawable
	field_102           uint32
	field_103           uint32
	field_104           *c_struct_nox_drawable
	field_105           *c_struct_nox_drawable
	field_106           uint32
	field_107           uint32
	field_108_1         uint8
	field_108_2         uint8
	field_108_3         uint16
	field_109           uint32
	field_110           uint32
	field_111           uint32
	field_112           uint32
	field_113           uint32
	field_114           uint32
	field_115           uint32
	field_116           uint32
	field_117           uint32
	field_118           uint32
	field_119           uint32
	field_120           uint32
	field_121           uint32
	field_122           uint32
	field_123           uint32
	field_124           uint32
	field_125           uint32
	field_126           uint32
	field_127           uint32
}

type c_struct_nox_entryField_data struct {
	text       [256]uint16
	ime_text   [256]uint16
	password   uint32
	field_1028 uint32
	field_1032 uint32
	field_1036 uint32
	max_len    int16
	field_1042 int16
	field_1044 uint32
	field_1048 *c_struct_nox_window
	text_len   uint16
	ime_len    uint16
}

type c_struct_nox_friend_list_t struct {
	net_code uint32
	next     *c_struct_nox_friend_list_t
}

type c_struct_nox_gui_animation struct {
	field_0      uint32
	win          *c_struct_nox_window
	x2           int32
	y2           int32
	x1           int32
	y1           int32
	out_dx       int32
	out_dy       int32
	in_dx        int32
	in_dy        int32
	next         *c_struct_nox_gui_animation
	prev         *c_struct_nox_gui_animation
	field_12     *[0]byte
	field_13     *[0]byte
	fnc_done_out *[0]byte
	fnc_done_in  *[0]byte
	state        nox_gui_anim_state
}

type c_struct_nox_gui_server_ent_t struct {
	field_0     uint32
	field_1     uint32
	sort_key    int32
	addr        [16]int8
	field_7     int32
	field_8     uint32
	field_9     uint32
	field_10    uint32
	field_11_0  int16
	field_11_2  int16
	version     uint32
	field_13    uint32
	field_14    uint32
	field_15    uint32
	field_16    uint32
	field_17    uint32
	field_18    uint32
	field_19    uint32
	field_20    uint32
	field_21    uint32
	field_22    uint32
	field_23    uint32
	ping        int32
	status      uint8
	field_25_1  uint8
	field_25_2  uint8
	players     uint8
	max_players uint8
	_           [6]byte
	map_name    [9]int8
	server_name [15]int8
	field_33_3  [20]uint8
	_           [12]byte
	field_41_3  uint8
	field_42    uint8
}

type c_struct_nox_health_change_t struct {
	net_code  uint32
	delta     int16
	padding_1 uint16
	frame     uint32
	next      *c_struct_nox_health_change_t
	prev      *c_struct_nox_health_change_t
}

type c_struct_nox_important_msg_t struct {
	frame       uint32
	sent_frame  [32]uint32
	timeout     [32]uint8
	retries     uint8
	padding_41  [3]uint8
	acked       uint32
	sent        uint32
	players     uint32
	field_180   uint32
	has_seq     uint8
	padding_46  uint8
	seq         [32]uint16
	target      uint8
	data        [150]uint8
	size        uint8
	padding_100 [2]uint8
	field_404   uint32
	next        *c_struct_nox_important_msg_t
	prev        *c_struct_nox_important_msg_t
}

type c_struct_nox_inventory_cell_t struct {
	field_0   *c_struct_nox_drawable
	field_4   uint32
	data_4    [30]uint32
	field_128 uint32
	field_132 uint32
	field_136 uint32
	field_140 uint8
	field_141 uint8
	field_142 uint8
	field_143 uint8
	field_144 uint32
}

type c_struct_nox_journalQuest_t struct {
	name  [132]int8
	_type uint32
	value uint32
	next  *c_struct_nox_journalQuest_t
	prev  *c_struct_nox_journalQuest_t
}

type c_struct_nox_list_item_t struct {
	field_0 *c_struct_nox_list_item_t
	field_1 *c_struct_nox_list_item_t
	field_2 *c_struct_nox_list_item_t
}

type c_struct_nox_magic_entity_t struct {
	field_0     uint32
	caster      uint32
	spells      [5]uint32
	spell_ind   uint8
	has_trap    uint8
	padding_7   uint16
	phonemes    unsafe.Pointer
	phoneme_ind uint8
	padding_9   [3]uint8
	frame       uint32
	delay       uint32
	field_48    uint32
	next        *c_struct_nox_magic_entity_t
	prev        *c_struct_nox_magic_entity_t
}

type c_struct_nox_map_list_item struct {
	list      c_struct_nox_list_item_t
	name      [12]int8
	field_6   int32
	field_7   uint32
	field_8_0 uint8
	field_8_1 uint8
	field_8_2 uint16
}

type c_struct_nox_mapgen_containsEntry_t struct {
	kind uint32
	name [60]int8
}

type c_struct_nox_mapgen_contains_t struct {
	chance  int32
	entries [32]c_struct_nox_mapgen_containsEntry_t
	cnt     int32
	next    *c_struct_nox_mapgen_contains_t
}

type c_struct_nox_mapgen_decorItem_t struct {
	kind        uint32
	name        [60]int8
	use_density uint32
	min         int32
	max         int32
	density     float32
	contains    *c_struct_nox_mapgen_contains_t
	foreach     *c_struct_nox_mapgen_foreach_t
	next        *c_struct_nox_mapgen_decorItem_t
	link_a      *c_struct_nox_mapgen_decorItem_t
	link_b      *c_struct_nox_mapgen_decorItem_t
}

type c_struct_nox_mapgen_decorSet_t struct {
	min       int32
	max       int32
	items     *c_struct_nox_mapgen_decorItem_t
	items_cnt int32
	field_16  uint32
	next      *c_struct_nox_mapgen_decorSet_t
}

type c_struct_nox_mapgen_decor_t struct {
	name             [60]int8
	kind             uint32
	occur_constraint uint8
	occur_limit      uint8
	field_66         uint8
	must_occur       uint8
	field_68         uint8
	padding_69       [3]uint8
	frequency        uint32
	room_size_min    int32
	room_size_max    int32
	wall_floor       *c_struct_nox_mapgen_wallFloor_t
	wall_floor_cnt   int32
	decor_sets       *c_struct_nox_mapgen_decorSet_t
	decor_sets_cnt   int32
	door             [60]int8
	double_door      [60]int8
	next             *c_struct_nox_mapgen_decor_t
}

type c_struct_nox_mapgen_foreach_t struct {
	type_id  uint32
	contains *c_struct_nox_mapgen_contains_t
	next     *c_struct_nox_mapgen_foreach_t
}

type c_struct_nox_mapgen_gridCell_t struct {
	field_0  uint32
	x        int32
	y        int32
	field_12 uint32
	room     *c_struct_nox_mapgen_room_t
}

type c_struct_nox_mapgen_itemSet_t struct {
	name     [60]int8
	obj_type [60]int8
	lists    [4]*int8
	list_cnt [4]int32
	next     *c_struct_nox_mapgen_itemSet_t
}

type c_struct_nox_mapgen_prefabExit_t struct {
	x       int32
	y       int32
	cnt     int32
	present int32
}

type c_struct_nox_mapgen_prefab_t struct {
	name       [60]int8
	width      float32
	height     float32
	id         int32
	must_occur uint32
	placed     uint32
	exits      [4]c_struct_nox_mapgen_prefabExit_t
	margin     int32
	room       *c_struct_nox_mapgen_room_t
	foreach    *c_struct_nox_mapgen_foreach_t
	next       *c_struct_nox_mapgen_prefab_t
}

type c_struct_nox_mapgen_roomObj_t struct {
	kind       uint32
	min        c_struct_float2
	max        c_struct_float2
	prefab_ind int32
	next       *c_struct_nox_mapgen_roomObj_t
}

type c_struct_nox_mapgen_room_t struct {
	kind        uint32
	grid_pos    c_struct_int2
	width       int32
	height      int32
	pos         c_struct_float2
	size        c_struct_float2
	rect        c_struct_float4
	flags       uint32
	next        *c_struct_nox_mapgen_room_t
	prev        *c_struct_nox_mapgen_room_t
	dist_next   *c_struct_nox_mapgen_room_t
	dist_prev   *c_struct_nox_mapgen_room_t
	field_72    *c_struct_nox_mapgen_room_t
	field_76    uint32
	field_80    uint32
	field_84    *c_struct_nox_mapgen_room_t
	links       [4][8]*c_struct_nox_mapgen_room_t
	links_cnt   [4]uint8
	field_220   uint8
	padding_221 [3]uint8
	points      [16]c_struct_float2
	points_cnt  uint8
	padding_353 [3]uint8
	dist        float32
	field_360   float32
	field_364   uint32
	objs        *c_struct_nox_mapgen_roomObj_t
	decor       *c_struct_nox_mapgen_decor_t
}

type c_struct_nox_mapgen_wallFloorItem_t struct {
	kind  uint32
	wall  [60]int8
	floor [60]int8
	next  *c_struct_nox_mapgen_wallFloorItem_t
}

type c_struct_nox_mapgen_wallFloor_t struct {
	wall  [60]int8
	floor [60]int8
	items *c_struct_nox_mapgen_wallFloorItem_t
	next  *c_struct_nox_mapgen_wallFloor_t
}

type c_struct_nox_monsterDef_t struct {
	name                      [64]int8
	experience                uint32
	health                    uint32
	questHealth               uint32
	speed                     uint32
	retreatRatio              float32
	resumeRatio               float32
	fleeRange                 float32
	status                    uint32
	runMultiplier             float32
	moveSoundFrameA           uint32
	moveSoundFrameB           uint32
	meleeAttackFrame          uint32
	meleeAttackRange          float32
	meleeAttackDamage         uint32
	meleeAttackImpact         float32
	meleeAttackDamageType     uint32
	meleeAttackMinDelay       uint32
	meleeAttackMaxDelay       uint32
	meleeAttackPoisonChance   uint32
	meleeAttackPoisonStrength uint32
	meleeAttackPoisonMax      uint32
	missileName               [64]int8
	missileAttackRange        float32
	missileAttackFrame        uint32
	missileAttackMinDelay     uint32
	missileAttackMaxDelay     uint32
	dieFunc                   unsafe.Pointer
	deadFunc                  unsafe.Pointer
	meleeStrikeFunc           unsafe.Pointer
	typeInd                   uint32
	next                      *c_struct_nox_monsterDef_t
}

type c_struct_nox_monster_list_t struct {
	obj      *c_struct_nox_object_t
	avg_dist float32
	players  uint32
	dist     [32]float32
	next     *c_struct_nox_monster_list_t
	prev     *c_struct_nox_monster_list_t
}

type c_struct_nox_monster_soundset_t struct {
	name                       *int8
	listen_sound               uint32
	taunt_sound                uint32
	threaten_sound             uint32
	idle_sound                 uint32
	engage_sound               uint32
	melee_attack_init_sound    uint32
	melee_attack_sound         uint32
	melee_attack_hitting_sound uint32
	melee_attack_missing_sound uint32
	missile_attack_init_sound  uint32
	missile_attack_sound       uint32
	flee_sound                 uint32
	retreat_sound              uint32
	spell_init_sound           uint32
	die_sound                  uint32
	injured_sound              uint32
	recognize_sound            uint32
	move_sound                 uint32
	next                       *c_struct_nox_monster_soundset_t
	field_80                   uint32
}

type c_struct_nox_object_Monster_data_t struct {
	field_0               uint32
	field_1               uint32
	field_2               uint32
	path                  [32]c_struct_float2
	field_67              uint32
	field_68              c_struct_float2
	field_70              uint32
	field_71              uint32
	field_72              uint32
	field_73              uint32
	field_74              uint32
	field_75              uint32
	field_76              uint32
	field_77              uint32
	field_78              uint32
	field_79              uint32
	field_80              uint32
	field_81              uint32
	field_82              uint32
	field_83              uint32
	field_84              uint32
	field_85              uint32
	field_86              uint32
	field_87              uint32
	field_88              uint32
	field_89              uint32
	field_90              uint32
	field_91              uint32
	field_92              uint32
	field_93              uint32
	direction             uint32
	pos                   c_struct_float2
	field_97              uint32
	field_98              uint32
	field_99              float32
	field_100             float32
	field_101             uint32
	field_102             uint32
	healthGraph           [32]uint16
	field_119             unsafe.Pointer
	field_120_0           uint8
	field_120_1           uint8
	field_120_2           uint8
	field_120_3           uint8
	monsterDef            *c_struct_nox_monsterDef_t
	soundSet              unsafe.Pointer
	field_123             uint32
	field_124             uint32
	field_125             uint32
	field_126             uint32
	field_127             uint32
	field_128             uint32
	field_129             uint32
	field_130             uint32
	field_131             uint32
	field_132             uint32
	field_133             uint32
	field_134             uint32
	field_135             uint32
	aiStackInd            int8
	field_136_1           uint8
	field_136_2           uint16
	field_137             uint32
	aiStack               [24]c_struct_nox_ai_stack_item_t
	field_282_0           uint8
	field_282_1           uint8
	field_282_2           uint16
	field_283             uint32
	field_284             uint32
	field_285             uint32
	field_286             uint32
	field_287             uint32
	field_288             uint32
	field_289             uint32
	field_290             uint32
	field_291             uint32
	field_292             uint32
	field_293             uint32
	field_294             uint32
	field_295             uint32
	field_296             uint32
	field_297             uint32
	field_298             uint32
	currentEnemy          *c_struct_nox_object_t
	field_300             uint32
	field_301             uint32
	field_302             uint32
	field_303             uint32
	field_304             uint32
	field_305             uint32
	scriptLookingForEnemy c_struct_nox_script_callback_t
	scriptEnemySighted    c_struct_nox_script_callback_t
	scriptChangeFocus     c_struct_nox_script_callback_t
	scriptIsHit           c_struct_nox_script_callback_t
	scriptRetreat         c_struct_nox_script_callback_t
	scriptDeath           c_struct_nox_script_callback_t
	scriptCollision       c_struct_nox_script_callback_t
	scriptHearEnemy       c_struct_nox_script_callback_t
	scriptEndOfWaypoint   c_struct_nox_script_callback_t
	scriptLostEnemy       c_struct_nox_script_callback_t
	aggression            float32
	aggression2           float32
	sightRange            float32
	field_329             float32
	field_330             float32
	field_331             uint32
	field_332             float32
	field_333             uint32
	retreatLevel          float32
	field_335             uint32
	resumeLevel           float32
	field_337             uint32
	field_338             float32
	fleeRange             float32
	aiAction              uint32
	field_341             uint32
	field_342             uint32
	field_343             uint32
	field_344             uint32
	field_345             uint32
	field_346             uint32
	field_347             uint32
	field_348             uint32
	field_349             uint32
	field_350             uint32
	field_351             uint32
	field_352             uint32
	field_353             uint32
	field_354             uint32
	field_355             uint32
	field_356             uint32
	field_357             uint32
	field_358             uint32
	field_359             uint32
	statusFlags           uint32
	field_361             uint32
	field_362_0           uint16
	field_362_2           uint16
	field_363             uint32
	field_364_0           uint16
	field_364_2           uint16
	field_365             uint32
	field_366_0           uint16
	field_366_2           uint16
	field_367             uint32
	field_368_0           uint16
	field_368_2           uint16
	field_369             uint32
	field_370_0           uint16
	field_370_2           uint16
	field_371             uint32
	field_372             uint32
	field_373             uint32
	field_374             uint32
	field_375             uint32
	field_376             uint32
	field_377             uint32
	field_378             uint32
	field_379             uint32
	field_380             uint32
	field_381             uint32
	field_382             uint32
	field_383             uint32
	field_384             uint32
	field_385             uint32
	field_386             uint32
	field_387             uint32
	field_388             uint32
	field_389             uint32
	field_390             uint32
	field_391             uint32
	field_392             uint32
	field_393             uint32
	field_394             uint32
	field_395             uint32
	field_396             uint32
	field_397             uint32
	field_398             uint32
	field_399             uint32
	field_400             uint32
	field_401             uint32
	field_402             uint32
	field_403             uint32
	field_404             uint32
	field_405             uint32
	field_406             uint32
	field_407             uint32
	field_408             uint32
	field_409             uint32
	field_410             uint32
	field_411             uint32
	field_412             uint32
	field_413             uint32
	field_414             uint32
	field_415             uint32
	field_416             uint32
	field_417             uint32
	field_418             uint32
	field_419             uint32
	field_420             uint32
	field_421             uint32
	field_422             uint32
	field_423             uint32
	field_424             uint32
	field_425             uint32
	field_426             uint32
	field_427             uint32
	field_428             uint32
	field_429             uint32
	field_430             uint32
	field_431             uint32
	field_432             uint32
	field_433             uint32
	field_434             uint32
	field_435             uint32
	field_436             uint32
	field_437             uint32
	field_438             uint32
	field_439             uint32
	field_440             uint32
	field_441             uint32
	field_442             uint32
	field_443             uint32
	field_444             uint32
	field_445             uint32
	field_446             uint32
	field_447             uint32
	field_448             uint32
	field_449             uint32
	field_450             uint32
	field_451             uint32
	field_452             uint32
	field_453             uint32
	field_454             uint32
	field_455             uint32
	field_456             uint32
	field_457             uint32
	field_458             uint32
	field_459             uint32
	field_460             uint32
	field_461             uint32
	field_462             uint32
	field_463             uint32
	field_464             uint32
	field_465             uint32
	field_466             uint32
	field_467             uint32
	field_468             uint32
	field_469             uint32
	field_470             uint32
	field_471             uint32
	field_472             uint32
	field_473             uint32
	field_474             uint32
	field_475             uint32
	field_476             uint32
	field_477             uint32
	field_478             uint32
	field_479             uint32
	field_480             uint32
	field_481             uint32
	field_482             uint32
	field_483             uint32
	field_484             uint32
	field_485             uint32
	field_486             uint32
	field_487             uint32
	field_488             uint32
	field_489             uint32
	field_490             uint32
	field_491             uint32
	field_492             uint32
	field_493             uint32
	field_494             uint32
	field_495             uint32
	field_496             uint32
	field_497             uint32
	field_498             uint32
	field_499             uint32
	field_500             uint32
	field_501             uint32
	field_502             uint32
	field_503             uint32
	field_504             uint32
	field_505             uint32
	field_506             uint32
	field_507             uint32
	field_508             uint32
	field_509             uint32
	field_510             uint32
	field_511             uint32
	field_512             uint32
	field_513             uint32
	field_514             uint32
	field_515             uint32
	field_516             uint32
	field_517             uint32
	field_518             uint32
	color                 [6]c_struct_nox_color3_t
	field_523_2           uint8
	field_523_3           uint8
	dialogStartFunc       int32
	dialogEndFunc         int32
	dialogFlags           uint8
	dialogResult          uint8
	dialogPortraitBuf     [30]uint8
	field_534             uint32
	field_535             [8]uint32
	field_543_0           uint8
	field_543_1           uint8
	field_543_2           uint16
	field_544             *c_struct_nox_object_t
	field_545             uint32
	field_546             uint32
	field_547             uint32
	field_548             *c_struct_nox_object_t
	field_549             uint32
}

type c_struct_nox_object_editData_t struct {
	handlers [19][128]int8
	light    [140]uint8
}

type c_struct_nox_object_t struct {
	id                  *int8
	typ_ind             uint16
	field_1_2           uint16
	obj_class           uint32
	obj_subclass        uint32
	obj_flags           uint32
	field_5             uint32
	material            uint16
	field_6_2           uint16
	experience          float32
	worth               uint32
	net_code            uint32
	extent              uint32
	script_id           int32
	field_12            uint32
	field_13            uint32
	x                   float32
	y                   float32
	new_x               float32
	new_y               float32
	prev_x              float32
	prev_y              float32
	vel_x               float32
	vel_y               float32
	force_x             float32
	force_y             float32
	float_24            float32
	float_25            float32
	z                   float32
	field_27            uint32
	float_28            float32
	field_29            uint32
	mass                float32
	direction1          uint16
	direction2          uint16
	field_32            uint32
	field_33            uint32
	field_34            uint32
	field_35            uint32
	field_36            uint32
	field_37            int32
	field_38            int32
	float_39            float32
	float_40            float32
	field_41            uint32
	field_42            uint32
	shape               c_struct_nox_shape
	zsize1              float32
	zsize2              float32
	collide_x1          float32
	collide_y1          float32
	collide_x2          float32
	collide_y2          float32
	field_62            uint32
	field_63            uint32
	field_64            uint32
	field_65            uint32
	field_66            uint32
	field_67            uint32
	field_68            uint32
	field_69            uint32
	field_70            uint32
	field_71            uint32
	field_72            uint32
	field_73            uint32
	field_74            uint32
	field_75            uint32
	field_76            uint32
	field_77            uint32
	field_78            uint32
	field_79            uint32
	field_80            uint32
	field_81            uint32
	field_82            uint32
	field_83            uint32
	field_84            uint32
	buffs               uint32
	buffs_dur           [32]uint16
	buffs_power         [32]uint8
	field_110           uint32
	object_next         *c_struct_nox_object_t
	object_prev         *c_struct_nox_object_t
	deleted_next        *c_struct_nox_object_t
	deleted_at          uint32
	field_115           uint32
	field_116           uint32
	field_117           uint32
	field_118           uint32
	updatable_next      *c_struct_nox_object_t
	updatable_prev      *c_struct_nox_object_t
	is_updatable        uint32
	weight              uint8
	field_122_1         uint8
	carry_capacity      uint16
	inv_holder          *c_struct_nox_object_t
	inv_next_item       *c_struct_nox_object_t
	field_125           *c_struct_nox_object_t
	inv_first_item      *c_struct_nox_object_t
	owner               *c_struct_nox_object_t
	field_128           unsafe.Pointer
	field_129           unsafe.Pointer
	obj_130             *c_struct_nox_object_t
	field_131           uint32
	field_132           uint32
	field_133           uint32
	field_134           uint32
	field_135           uint32
	speed_cur           float32
	speed_2             float32
	float_138           float32
	health_data         unsafe.Pointer
	field_140           uint32
	field_141           uint32
	field_142           uint32
	field_143           uint32
	field_144           uint32
	field_145           uint32
	field_146           uint32
	field_147           uint32
	field_148           uint32
	field_149           uint32
	field_150           uint32
	field_151           uint32
	field_152           uint32
	field_153           uint32
	field_154           uint32
	field_155           uint32
	field_156           uint32
	field_157           uint32
	field_158           uint32
	field_159           uint32
	field_160           uint32
	field_161           uint32
	field_162           uint32
	field_163           uint32
	field_164           uint32
	field_165           uint32
	field_166           uint32
	field_167           uint32
	field_168           uint32
	field_169           uint32
	field_170           uint32
	field_171           uint32
	func_init           unsafe.Pointer
	init_data           unsafe.Pointer
	func_collide        unsafe.Pointer
	collide_data        unsafe.Pointer
	func_xfer           *[0]byte
	func_pickup         *[0]byte
	func_drop           unsafe.Pointer
	func_damage         *[0]byte
	func_damage_sound   unsafe.Pointer
	func_die            unsafe.Pointer
	die_data            unsafe.Pointer
	func_use            unsafe.Pointer
	use_data            unsafe.Pointer
	field_185           uint32
	func_update         *[0]byte
	data_update         unsafe.Pointer
	field_188           uint32
	field_189           *c_struct_nox_object_editData_t
	field_190           uint32
	script_pickup_flags uint32
	script_pickup_func  int32
}

type c_struct_nox_packet_field_t struct {
	id        [4]int8
	data_type uint16
	size      uint16
	data      unsafe.Pointer
	next      *c_struct_nox_packet_field_t
}

type c_struct_nox_packet_t struct {
	size    uint16
	id      uint16
	head    *c_struct_nox_packet_field_t
	field_8 uint32
}

type c_struct_nox_pending_own_t struct {
	obj_script_id   int32
	owner_script_id int32
	next            *c_struct_nox_pending_own_t
}

type c_struct_nox_playerInfo struct {
	field_0                uint32
	field_4                uint32
	field_8                uint16
	field_10               uint16
	field_12               uint16
	field_14               uint16
	netData16              [255]cstruct_6
	playerUnit             *c_struct_nox_object_t
	netCode                uint32
	playerInd              uint8
	field_2064_1           uint8
	field_2064_2           uint16
	field_2068             uint32
	field_2072             [10]uint16
	active                 uint32
	field_2096             [12]int8
	field_2108             uint32
	serial                 [22]int8
	field_2134             uint8
	field_2135             uint8
	lessons                int32
	field_2140             uint32
	field_2144             uint32
	field_2148             uint32
	field_2152             uint32
	field_2156             uint32
	field_2160             uint32
	gold                   uint32
	data_2168              [17]uint8
	_                      [97]byte
	field_2282             uint16
	cursor_x               int32
	cursor_y               int32
	data_2292              [30]uint32
	data_2412              [97]uint32
	data_2800              [100]uint32
	data_3200              [50]uint32
	data_3400              [25]uint32
	data_3500              [20]uint32
	field_3580             uint32
	field_3584             uint32
	field_3588             uint32
	field_3592             uint32
	frame_3596             uint32
	field_3600             uint32
	field_3604             uint32
	field_3608             uint32
	field_3612             uint32
	field_3616             uint32
	field_3620             uint32
	field_3624             uint32
	camera_follow          *c_struct_nox_object_t
	pos_x_3632             float32
	pos_y_3636             float32
	obj_3640               *c_struct_nox_object_t
	field_3644             *c_struct_nox_playerInfo_journal
	field_3648             uint32
	field_3652             uint32
	field_3656             uint32
	field_3660             uint32
	field_3664             uint32
	field_3668             uint32
	field_3672             uint32
	field_3676             uint8
	field_3676_1           uint8
	field_3676_2           uint16
	field_3680             uint32
	field_3684             uint8
	field_3685             uint8
	field_3686             uint16
	field_3688             uint32
	field_3692             uint32
	spell_lvl              [137]uint32
	beast_scroll_lvl       [41]uint32
	data_4408              [23]uint32
	data_4500              [20]uint32
	field_4580             unsafe.Pointer
	prot_unit_hp_cur       uint32
	prot_player_gold       uint32
	prot_unit_hp_max       uint32
	prot_unit_mana_cur     uint32
	prot_unit_mana_max     uint32
	prot_unit_experience   uint32
	prot_unit_mass         uint32
	prot_unit_buffs        uint32
	prot_player_class      uint32
	prot_player_field_2235 uint32
	prot_player_field_2239 uint32
	prot_player_orig_name  uint32
	prot_4632              uint32
	prot_4636              uint32
	prot_4640              uint32
	prot_player_level      uint32
	field_4648             int32
	field_4652             uint32
	field_4656             uint32
	field_4660             uint32
	field_4664             uint32
	field_4668             uint32
	field_4672             uint32
	field_4676             uint32
	field_4680             uint32
	field_4684             uint32
	field_4688             uint32
	field_4692             uint32
	field_4696             uint32
	field_4700             uint32
	name_final             [28]uint16
	field_4760             [4]int8
	field_4764             uint32
	field_4768             uint32
	field_4772             uint32
	field_4776             uint32
	field_4780             uint32
	field_4784             uint32
	field_4788             uint32
	field_4792             uint32
	field_4796             uint32
	data_4800              [7]uint32
}

type c_struct_nox_playerInfo_journal struct {
	entry   [64]int8
	next    *c_struct_nox_playerInfo_journal
	prev    *c_struct_nox_playerInfo_journal
	field_3 uint16
	field_4 uint16
}

type c_struct_nox_playerInfo_list_item_t struct {
	list   c_struct_nox_list_item_t
	player *c_struct_nox_playerInfo
}

type c_struct_nox_playerName_list_item_t struct {
	list        c_struct_nox_list_item_t
	name        [12]int8
	field_24    uint32
	playerClass uint8
	padding_7   [3]uint8
}

type c_struct_nox_player_polygon_check_data struct {
	field_0 [35]int32
}

type c_struct_nox_player_team_member_t struct {
	list       c_struct_nox_list_item_t
	player_ind int32
}

type c_struct_nox_player_team_t struct {
	list    c_struct_nox_list_item_t
	name    [10]uint16
	id      int32
	team    uint32
	members c_struct_nox_list_item_t
}

type c_struct_nox_playrlst_item_t struct {
	list       [3]unsafe.Pointer
	name       [24]uint16
	field_60   uint32
	field_64   uint8
	padding_65 [3]uint8
	field_68   uint32
}

type c_struct_nox_polygon_point_remap_t struct {
	ind      uint32
	file_ind uint32
	next     *c_struct_nox_polygon_point_remap_t
}

type c_struct_nox_protection_t struct {
	key   uint32
	value uint32
	next  *c_struct_nox_protection_t
	prev  *c_struct_nox_protection_t
}

type c_struct_nox_render_data_t struct {
	flag_0      int32
	clip        cstruct_93
	rect2       cstruct_93
	rect3       cstruct_93
	field_13    uint32
	field_14    uint32
	field_15    uint32
	field_16    uint32
	field_17    uint32
	field_18    uint32
	field_19    uint32
	field_20    uint32
	field_21    uint32
	field_22    uint32
	field_23    uint32
	field_24    uint32
	field_25    uint32
	field_26    uint32
	field_27    uint32
	field_28    uint32
	field_29    uint32
	field_30    uint32
	field_31    uint32
	field_32    uint32
	field_33    uint32
	field_34    uint32
	field_35    uint32
	field_36    uint32
	field_37    uint32
	field_38    uint32
	field_39    uint32
	field_40    uint32
	field_41    uint32
	field_42    uint32
	field_43    uint32
	field_44    uint32
	field_45    uint32
	field_46    uint32
	field_47    uint32
	field_48    uint32
	field_49    uint32
	field_50    uint32
	field_51    uint32
	field_52    uint32
	field_53    uint32
	field_54    uint32
	field_55    uint32
	field_56    uint32
	field_57    uint32
	field_58    uint32
	field_59    uint32
	field_60    uint32
	field_61    uint32
	field_62    uint32
	field_63    uint32
	field_64    uint32
	field_65    uint32
	materials   [16]c_struct_nox_render_mat_t
	field_258_0 uint16
	field_258_2 uint16
	field_259   uint32
	field_260   uint32
	field_261   uint32
	field_262   uint32
	field_263   uint32
}

type c_struct_nox_render_mat_t struct {
	field_0  uint32
	field_1  uint32
	field_2  uint32
	field_3  uint32
	field_4  uint32
	field_5  uint32
	color_r  uint32
	color_g  uint32
	color_b  uint32
	field_9  uint32
	color32  uint32
	field_11 uint32
}

type c_struct_nox_respawn_t struct {
	type_id    uint32
	obj        uint32
	pos        c_struct_float2
	dir        uint16
	padding_4  uint16
	frame      uint32
	pending    uint32
	modifiers  [5]uint32
	field_48   uint8
	field_49   uint8
	padding_12 uint16
	next       *c_struct_nox_respawn_t
	prev       *c_struct_nox_respawn_t
}

type c_struct_nox_savegame_xxx struct {
	flags        uint32
	path         [1024]int8
	field_1028   [128]uint8
	map_name     [32]int8
	timestamp    cstruct_3
	field_1204   [20]uint8
	player_name  [25]uint16
	player_class uint8
	field_1275   uint8
	field_1276   uint8
	stage        uint8
}

type c_struct_nox_screenParticle struct {
	draw_fnc *[0]byte
	field_4  uint32
	field_8  uint32
	field_12 uint32
	field_16 uint32
	field_20 uint32
	field_24 uint32
	field_28 uint32
	field_32 uint32
	field_36 uint32
	field_40 [4]uint8
	field_44 *c_struct_nox_screenParticle
	field_48 *c_struct_nox_screenParticle
}

type c_struct_nox_script_callback_t struct {
	flags uint32
	_func int32
}

type c_struct_nox_shape struct {
	kind               nox_shape_kind
	circle_r           float32
	circle_r2          float32
	box_w              float32
	box_h              float32
	box_left_top       float32
	box_left_bottom    float32
	box_left_bottom_2  float32
	box_left_top_2     float32
	box_right_top      float32
	box_right_bottom   float32
	box_right_bottom_2 float32
	box_right_top_2    float32
}

type c_struct_nox_slider_data struct {
	min   uint32
	max   uint32
	scale float32
	value uint32
}

type c_struct_nox_spawn_t struct {
	obj  *c_struct_nox_object_t
	next *c_struct_nox_spawn_t
	prev *c_struct_nox_spawn_t
}

type c_struct_nox_thing struct {
	name            *int8
	pretty_name     *uint16
	desc            *uint16
	hwidth          uint8
	hheight         uint8
	weight          uint8
	field_f         uint8
	field_10        uint32
	shape_kind      uint16
	z               uint16
	light_dir       uint16
	light_penumbra  uint16
	field_1c        int32
	pri_class       uint32
	sub_class       uint32
	flags           int32
	light_intensity float32
	light_color_r   int32
	light_color_g   int32
	light_color_b   int32
	field_3c        uint32
	shape_r         float32
	zsize_min       float32
	zsize_max       float32
	shape_w         float32
	shape_h         float32
	field_54        uint32
	draw_func       *[0]byte
	field_5c        unsafe.Pointer
	field_60        uint32
	client_update   uint32
	audio_loop      uint32
	next            *c_struct_nox_thing
	pretty_image    uint32
	menuicon        uint32
	lifetime        int32
	health          uint16
	field_7e        uint16
}

type c_struct_nox_thing_animate_draw_t struct {
	size       uint32
	images     **c_struct_nox_video_bag_image_t
	count      uint8
	frame_dur  uint8
	padding_10 [2]uint8
	kind       uint32
}

type c_struct_nox_thing_cond_animate_draw_t struct {
	size       uint32
	images     [5]**c_struct_nox_video_bag_image_t
	count      [5]uint8
	frame_dur  [5]uint8
	padding_34 [2]uint8
	kind       [5]uint32
}

type c_struct_nox_thing_static_draw_t struct {
	size uint32
	img  *c_struct_nox_video_bag_image_t
}

type c_struct_nox_thing_static_random_draw_t struct {
	size      uint32
	images    **c_struct_nox_video_bag_image_t
	count     uint8
	padding_9 [3]uint8
}

type c_struct_nox_things_imageRef_t struct {
	name       [32]int8
	name2      [64]int8
	field_24   unsafe.Pointer
	field_25_0 int8
	ref_kind   int8
	field_25_2 int16
}

type c_struct_nox_tile_t struct {
	image     uint32
	variation uint32
	field_8   uint32
	field_12  uint32
	next      *c_struct_nox_tile_t
}

type c_struct_nox_trade_item_t struct {
	item *c_struct_nox_object_t
	cost uint32
	next *c_struct_nox_trade_item_t
	prev *c_struct_nox_trade_item_t
}

type c_struct_nox_trade_session_t struct {
	field_0     uint32
	start_frame uint32
	player1     uint32
	player2     uint32
	is_shop     uint32
	shop_items  *c_struct_nox_trade_item_t
	accept1     uint32
	accept2     uint32
	offer1      *c_struct_nox_trade_item_t
	offer2      *c_struct_nox_trade_item_t
	gold1       uint32
	gold2       uint32
	gold_obj1   uint32
	gold_obj2   uint32
	next        *c_struct_nox_trade_session_t
	prev        *c_struct_nox_trade_session_t
}

type c_struct_nox_video_bag_image_t struct{ _ [0]byte }

type c_struct_nox_vote_t struct {
	kind      uint32
	count     uint8
	padding_1 [3]uint8
	players   uint32
	needed    uint8
	padding_3 [3]uint8
	team      uint32
	field_20  uint32
	frame     uint32
	target    uint32
	field_32  uint32
	field_36  uint32
	field_40  uint32
	next      *c_struct_nox_vote_t
	prev      *c_struct_nox_vote_t
}

type c_struct_nox_wall_secret_t struct {
	next       *c_struct_nox_wall_secret_t
	x          int32
	y          int32
	wall       uint32
	delay      uint32
	flags      uint8
	state      uint8
	open       uint8
	padding_23 uint8
	timer      uint32
	field_28   uint32
}

type c_struct_nox_waypoint_inner struct {
	waypoint *c_struct_nox_waypoint_t
	ind      uint8
	padding  [3]uint8
}

type c_struct_nox_waypoint_t struct {
	ind        uint32
	field_1    uint32
	pos        c_struct_float2
	name       [76]int8
	points     [32]c_struct_nox_waypoint_inner
	field_6    [32]uint32
	points_cnt uint8
	flags_2    uint8
	padding_7  [2]uint8
	flags      uint32
	next       *c_struct_nox_waypoint_t
	prev       *c_struct_nox_waypoint_t
	key_x      uint16
	key_y      uint16
	field_12   *c_struct_nox_waypoint_t
	field_13   *c_struct_nox_waypoint_t
	field_14   uint32
	field_15   uint32
	field_16   uint32
}

type c_struct_nox_window struct {
	id           int32
	flags        nox_window_flags
	width        int32
	height       int32
	off_x        int32
	off_y        int32
	end_x        int32
	end_y        int32
	widget_data  unsafe.Pointer
	draw_data    c_struct_nox_window_data
	field_92     uint32
	field_93     *[0]byte
	field_94     *[0]byte
	draw_func    *[0]byte
	tooltip_func *[0]byte
	prev         *c_struct_nox_window
	next         *c_struct_nox_window
	parent       *c_struct_nox_window
	field_100    *c_struct_nox_window
}

type c_struct_nox_window_data struct {
	field_0    uint32
	group      int32
	style      int32
	status     int32
	win        *c_struct_nox_window
	bg_color   uint32
	bg_image   unsafe.Pointer
	en_color   uint32
	en_image   unsafe.Pointer
	hl_color   uint32
	hl_image   unsafe.Pointer
	dis_color  uint32
	dis_image  unsafe.Pointer
	sel_color  uint32
	sel_image  unsafe.Pointer
	img_px     int32
	img_py     int32
	text_color uint32
	text       [64]uint16
	font       unsafe.Pointer
	tooltip    [64]uint16
}

type c_struct_nox_window_yyy struct {
	win     *c_struct_nox_window
	field_1 uint32
	field_2 uint32
	color_1 uint32
	color_2 uint32
}

type c_struct_nox_wstring_list_item_t struct {
	list c_struct_nox_list_item_t
	text [256]uint16
}

type c_struct_obj_412ae0_t struct {
	field_0  *int8
	field_1  uint32
	field_2  *uint16
	field_3  *uint16
	field_4  *uint16
	field_5  int32
	field_6  uint32
	field_7  int32
	field_8  int32
	field_9  uint32
	field_10 unsafe.Pointer
	field_11 float32
	field_12 int32
	field_13 unsafe.Pointer
	field_14 float32
	field_15 int32
	field_16 unsafe.Pointer
	field_17 float32
	field_18 int32
	field_19 unsafe.Pointer
	field_20 float32
	field_21 int32
	field_22 unsafe.Pointer
	field_23 float32
	field_24 int32
	field_25 unsafe.Pointer
	field_26 float32
	field_27 int32
	field_28 unsafe.Pointer
	field_29 unsafe.Pointer
	field_30 float32
	field_31 int32
	field_32 float32
	field_33 int32
	field_34 *c_struct_obj_412ae0_t
	field_35 *c_struct_obj_412ae0_t
}

type c_struct_pixel8888 struct {
	field_0 int8
	field_1 int8
	field_2 int8
	field_3 int8
}

func cNoxSetRect(rc *nox_rect, left, top, right, bottom int32) int32 {
	rc.min_x = left
	rc.min_y = top
	rc.max_x = right
	rc.max_y = bottom
	return 1
}
