# Pointer parameter audit

At `a6572d424`, **767 parameters in 620 test functions** convert an argument to the exact pointer type already accepted by a production function. These are the closest matches to `ctest_sub_510320`. The first two sections give the existing destination parameter for each one.

## Example and recommended change

[The wrapper](legacy/ctest_globals123_test.go#L17) still accepts `a1 int32` and `a2 unsafe.Pointer`. Commit `cc0e15519` (HEAD~1) changed [the implementation](legacy/globals123.go#L43) to accept both pointers directly. The wrapper can use the same signature.

```go
func ctest_sub_510320(a1 *server.Object, a2 *server.TradeSession) {
    sub_510320(a1, a2)
}
```

The [test fixture](legacy/globals123_test.go#L96) can build typed pointers from `it.ptr(0)` and `ts.ptr(0)` and use `nil` for both missing values. Calling the implementation directly would also remove the pass-through wrapper. The wrapper file has a generated header, so account for regeneration when applying the change.

## Inventory

The scan found **2,643 direct parameters** in 2,158 functions and **2,093 additional forwarded parameters**. Each parameter appears once below. A function can appear in multiple sections.

| Section | Parameters | Functions |
|---|---:|---:|
| [Test wrappers with server types](#test-wrappers-with-server-types) | 46 | 29 |
| [Test wrappers with other typed callees](#test-wrappers-with-other-typed-callees) | 721 | 592 |
| [Other direct test uses](#other-direct-test-uses) | 16 | 13 |
| [Production with one pointer type](#production-with-one-pointer-type) | 1,393 | 1,221 |
| [Production with multiple views](#production-with-multiple-views) | 404 | 341 |
| [Production with function-local types](#production-with-function-local-types) | 46 | 44 |
| [Conversion helpers](#conversion-helpers) | 17 | 17 |
| [Production forwarding](#production-forwarding) | 352 | 314 |
| [Test forwarding](#test-forwarding) | 1,741 | 1,391 |

## How to read the results

- Scanned all 1,939 tracked Go files under `src` using Go syntax trees, including tests and all build tags. Locations are relative to `src`. Each row links to the declaration. The evidence column gives the use line in the same file.
- The current type is a 32-bit word on 386, an opaque pointer, or a pointer to primitive storage such as `*uint32`. A direct match requires a cast to a named layout or a known conversion helper, including through integer conversions and single-assignment local copies. Already typed record pointers, scalar-only casts, anonymous layouts and pointers loaded from a field are outside the inventory.
- The first two sections match the converted argument to a unique same-package production declaration by name, argument position and type spelling. The destination column names its formal parameter. The type shown is the one in use, including legacy layouts such as `*nox_object_t`.
- Forwarding follows same-package calls to the nearest matching parameter when no direct cast was found. The evidence names the first call and its one-based argument position. These rows depend on the callee. Search its name to follow the chain.
- This is a candidate list. It does not prove that every path uses a pointer, that all callers can change, or that a callback signature is flexible. Reassignment, indirect calls, methods, pointer arithmetic and build-specific declarations can obscure or change the inferred type. Check for sentinel values and integer uses before changing a signature.

## Test wrappers with server types

These include the trade and shop wrappers touched by the previous migration.

### `legacy/ctest_globals16_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_50F6B0`](legacy/ctest_globals16_test.go#L53) | `a1 unsafe.Pointer` | `*server.TradeItem` | [`sub_50F6B0(a1)`](legacy/globals16.go#L98) |

### `legacy/ctest_globals21_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_510000`](legacy/ctest_globals21_test.go#L25) | `a1 unsafe.Pointer` | `*server.TradeSession` | [`sub_510000(a1)`](legacy/globals21.go#L58) |

### `legacy/ctest_globals31_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_50E820`](legacy/ctest_globals31_test.go#L13) | `a1 int32` | `*server.Object` | [`sub_50E820(a1)`](legacy/globals31.go#L32) |
| [`ctest_sub_50E820`](legacy/ctest_globals31_test.go#L13) | `a2 int32` | `*server.Object` | [`sub_50E820(a2)`](legacy/globals31.go#L32) |
| [`ctest_sub_50F2B0`](legacy/ctest_globals31_test.go#L17) | `a1 int32` | `*server.Object` | [`sub_50F2B0(a1)`](legacy/globals31.go#L36) |
| [`ctest_sub_50F2B0`](legacy/ctest_globals31_test.go#L17) | `a2 unsafe.Pointer` | `*server.TradeItem` | [`sub_50F2B0(a2)`](legacy/globals31.go#L36) |
| [`ctest_sub_50F450`](legacy/ctest_globals31_test.go#L21) | `a1 int32` | `*server.Object` | [`sub_50F450(a1)`](legacy/globals31.go#L46) |
| [`ctest_nox_xxx_sendEndTradeMsg_50F560`](legacy/ctest_globals31_test.go#L25) | `a1 int32` | `*server.Object` | [`nox_xxx_sendEndTradeMsg_50F560(a1)`](legacy/globals31.go#L50) |
| [`ctest_sub_50F6E0`](legacy/ctest_globals31_test.go#L29) | `a1 int32` | `*server.Object` | [`sub_50F6E0(a1)`](legacy/globals31.go#L54) |
| [`ctest_sub_50F720`](legacy/ctest_globals31_test.go#L33) | `a1 int32` | `*server.Object` | [`sub_50F720(a1)`](legacy/globals31.go#L58) |
| [`ctest_sub_50F720`](legacy/ctest_globals31_test.go#L33) | `a2 unsafe.Pointer` | `*server.TradeSession` | [`sub_50F720(a2)`](legacy/globals31.go#L58) |
| [`ctest_nox_xxx_tradeP2PUpdStuff_50FA00`](legacy/ctest_globals31_test.go#L37) | `a1 int32` | `*server.Object` | [`nox_xxx_tradeP2PUpdStuff_50FA00(a1)`](legacy/globals31.go#L77) |
| [`ctest_nox_xxx_tradeP2PUpdStuff_50FA00`](legacy/ctest_globals31_test.go#L37) | `a2 unsafe.Pointer` | `*server.TradeSession` | [`nox_xxx_tradeP2PUpdStuff_50FA00(a2)`](legacy/globals31.go#L77) |
| [`ctest_sub_50FF90`](legacy/ctest_globals31_test.go#L41) | `a1 int32` | `*server.Object` | [`sub_50FF90(a1)`](legacy/globals31.go#L100) |
| [`ctest_sub_50FF90`](legacy/ctest_globals31_test.go#L41) | `a3 int32` | `*server.Object` | [`sub_50FF90(a3)`](legacy/globals31.go#L100) |
| [`ctest_sub_50FAE0`](legacy/ctest_globals31_test.go#L45) | `a1 int32` | `*server.Object` | [`sub_50FAE0(a1)`](legacy/globals31.go#L104) |
| [`ctest_sub_50FAE0`](legacy/ctest_globals31_test.go#L45) | `a2 int32` | `*server.Object` | [`sub_50FAE0(a2)`](legacy/globals31.go#L104) |
| [`ctest_sub_50FAE0`](legacy/ctest_globals31_test.go#L45) | `a4 int32` | `*server.Object` | [`sub_50FAE0(a4)`](legacy/globals31.go#L104) |
| [`ctest_sub_5104F0`](legacy/ctest_globals31_test.go#L49) | `a1 int32` | `*server.Object` | [`sub_5104F0(a1)`](legacy/globals31.go#L109) |

### `legacy/ctest_globals33_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_50E7A0`](legacy/ctest_globals33_test.go#L21) | `a1 unsafe.Pointer` | `*server.TradeSession` | [`sub_50E7A0(a1)`](legacy/globals33.go#L61) |
| [`ctest_sub_50E7A0`](legacy/ctest_globals33_test.go#L21) | `a2 int32` | `*server.Object` | [`sub_50E7A0(a2)`](legacy/globals33.go#L61) |

### `legacy/ctest_globals41_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_servSendShopItems_50F280`](legacy/ctest_globals41_test.go#L29) | `a1 int32` | `*server.Object` | [`nox_xxx_servSendShopItems_50F280(a1)`](legacy/globals41.go#L46) |
| [`ctest_nox_xxx_servSendShopItems_50F280`](legacy/ctest_globals41_test.go#L29) | `a2 unsafe.Pointer` | `*server.TradeSession` | [`nox_xxx_servSendShopItems_50F280(a2)`](legacy/globals41.go#L46) |
| [`ctest_sub_5105D0`](legacy/ctest_globals41_test.go#L33) | `a1 int32` | `*server.Object` | [`sub_5105D0(a1)`](legacy/globals41.go#L65) |
| [`ctest_sub_510540`](legacy/ctest_globals41_test.go#L37) | `a1 int32` | `*server.Object` | [`sub_510540(a1)`](legacy/globals41.go#L75) |

### `legacy/ctest_globals43_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_50EEC0`](legacy/ctest_globals43_test.go#L21) | `a1 unsafe.Pointer` | `*server.TradeItem` | [`sub_50EEC0(a1)`](legacy/globals43.go#L41) |

### `legacy/ctest_globals71_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_getSomeShopData_5103A0`](legacy/ctest_globals71_test.go#L13) | `a1 unsafe.Pointer` | `*server.TradeSession` | [`nox_xxx_getSomeShopData_5103A0(a1)`](legacy/globals71.go#L16) |
| [`ctest_nox_xxx_getSomeShopData_5103A0`](legacy/ctest_globals71_test.go#L13) | `a2 int32` | `*server.Object` | [`nox_xxx_getSomeShopData_5103A0(a2)`](legacy/globals71.go#L16) |
| [`ctest_sub_5103F0`](legacy/ctest_globals71_test.go#L17) | `a1 int32` | `*server.Object` | [`sub_5103F0(o)`](legacy/globals71.go#L38) |

### `legacy/ctest_globals123_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_510320`](legacy/ctest_globals123_test.go#L17) | `a1 int32` | `*server.Object` | [`sub_510320(a1)`](legacy/globals123.go#L43) |
| [`ctest_sub_510320`](legacy/ctest_globals123_test.go#L17) | `a2 unsafe.Pointer` | `*server.TradeSession` | [`sub_510320(a2)`](legacy/globals123.go#L43) |

### `legacy/ctest_globals126_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_shopExit_50F4C0`](legacy/ctest_globals126_test.go#L13) | `a1 unsafe.Pointer` | `*server.TradeSession` | [`nox_xxx_shopExit_50F4C0(a1)`](legacy/globals126.go#L14) |

### `legacy/ctest_globals294_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_tradeAccept_50F5A0`](legacy/ctest_globals294_test.go#L29) | `a1 unsafe.Pointer` | `*server.TradeSession` | [`nox_xxx_tradeAccept_50F5A0(a1)`](legacy/globals294.go#L776) |
| [`ctest_nox_xxx_tradeAccept_50F5A0`](legacy/ctest_globals294_test.go#L29) | `a2 int32` | `*server.Object` | [`nox_xxx_tradeAccept_50F5A0(a2)`](legacy/globals294.go#L776) |
| [`ctest_sub_50FB90`](legacy/ctest_globals294_test.go#L33) | `a1 unsafe.Pointer` | `*server.TradeSession` | [`sub_50FB90(a1)`](legacy/globals294.go#L842) |
| [`ctest_nox_xxx_shopGetItemCost_50E3D0`](legacy/ctest_globals294_test.go#L45) | `a2 unsafe.Pointer` | `*server.TradeSession` | [`nox_xxx_shopGetItemCost_50E3D0(a2)`](legacy/globals294.go#L498) |
| [`ctest_nox_xxx_shopGetItemCost_50E3D0`](legacy/ctest_globals294_test.go#L45) | `a3 unsafe.Pointer` | `*server.Object` | [`nox_xxx_shopGetItemCost_50E3D0(p3)`](legacy/globals294.go#L498) |
| [`ctest_sub_50F7F0`](legacy/ctest_globals294_test.go#L49) | `a1 int32` | `*server.Object` | [`sub_50F7F0(a1)`](legacy/globals294.go#L835) |
| [`ctest_sub_50F7F0`](legacy/ctest_globals294_test.go#L49) | `a2 int32` | `*server.Object` | [`sub_50F7F0(a2)`](legacy/globals294.go#L835) |
| [`ctest_nox_xxx_tradeP2PAddOfferMB_50FE20`](legacy/ctest_globals294_test.go#L53) | `a1 unsafe.Pointer` | `*server.TradeSession` | [`nox_xxx_tradeP2PAddOfferMB_50FE20(a1)`](legacy/globals294.go#L900) |
| [`ctest_sub_5108D0`](legacy/ctest_globals294_test.go#L57) | `a1 int32` | `*server.Object` | [`sub_5108D0(a1)`](legacy/globals294.go#L961) |
| [`ctest_sub_5108D0`](legacy/ctest_globals294_test.go#L57) | `a2 int32` | `*server.TradeSession` | [`sub_5108D0(a2)`](legacy/globals294.go#L961) |
| [`ctest_sub_510AE0`](legacy/ctest_globals294_test.go#L61) | `a1 *int32` | `*server.Object` | [`sub_510AE0(a1)`](legacy/globals294.go#L994) |
| [`ctest_sub_510AE0`](legacy/ctest_globals294_test.go#L61) | `a2 int32` | `*server.TradeSession` | [`sub_510AE0(a2)`](legacy/globals294.go#L994) |
| [`ctest_sub_510D10`](legacy/ctest_globals294_test.go#L65) | `a1 *int32` | `*server.Object` | [`sub_510D10(a1)`](legacy/globals294.go#L1024) |
| [`ctest_sub_510D10`](legacy/ctest_globals294_test.go#L65) | `a2 int32` | `*server.TradeSession` | [`sub_510D10(a2)`](legacy/globals294.go#L1024) |

## Test wrappers with other typed callees

The largest families here are object, drawable and coordinate layouts.

### `legacy/ctest_game1_1_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_monsterGetSoundSet_424300`](legacy/ctest_game1_1_test.go#L33) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterGetSoundSet_424300(a1)`](legacy/game1_1.go#L52) |
| [`ctest_nox_common_list_clear_425760`](legacy/ctest_game1_1_test.go#L57) | `a1 unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_clear_425760(list)`](legacy/game1_1.go#L148) |
| [`ctest_nox_xxx_journalUpdateEntry_4276B0`](legacy/ctest_game1_1_test.go#L81) | `a1 unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_journalUpdateEntry_4276B0(a1)`](legacy/game1_1.go#L210) |

### `legacy/ctest_game1_2_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_428170`](legacy/ctest_game1_2_test.go#L9) | `a2 unsafe.Pointer` | `*int4` | [`sub_428170(a2)`](legacy/mapio_exports.go#L180) |
| [`ctest_nox_xxx_pointInRect_4281F0`](legacy/ctest_game1_2_test.go#L13) | `a1 unsafe.Pointer` | `*int2` | [`nox_xxx_pointInRect_4281F0(a1)`](legacy/mapio_exports.go#L184) |
| [`ctest_nox_xxx_pointInRect_4281F0`](legacy/ctest_game1_2_test.go#L13) | `a2 unsafe.Pointer` | `*int4` | [`nox_xxx_pointInRect_4281F0(a2)`](legacy/mapio_exports.go#L184) |
| [`ctest_nox_client_drawable_testBuff_4356C0`](legacy/ctest_game1_2_test.go#L29) | `a1 unsafe.Pointer` | `*nox_drawable` | [`nox_client_drawable_testBuff_4356C0(dr)`](legacy/game1_2.go#L101) |
| [`ctest_nox_window_get_size`](legacy/ctest_game1_2_test.go#L37) | `a1 unsafe.Pointer` | `*nox_window` | [`nox_window_get_size(win)`](legacy/game1_2.go#L134) |

### `legacy/ctest_game2_1_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_46B630`](legacy/ctest_game2_1_test.go#L61) | `a1 unsafe.Pointer` | `*nox_window` | [`sub_46B630(a1)`](legacy/game2_1.go#L113) |
| [`ctest_nox_xxx_wnd_46C2A0`](legacy/ctest_game2_1_test.go#L65) | `a1 unsafe.Pointer` | `*nox_window` | [`nox_xxx_wnd_46C2A0(a1)`](legacy/game2_1.go#L138) |
| [`ctest_sub_4739E0`](legacy/ctest_game2_1_test.go#L77) | `a2 unsafe.Pointer` | `*int2` | [`sub_4739E0(a2)`](legacy/game2_1.go#L152) |
| [`ctest_sub_4739E0`](legacy/ctest_game2_1_test.go#L77) | `a3 unsafe.Pointer` | `*int2` | [`sub_4739E0(a3)`](legacy/game2_1.go#L152) |
| [`ctest_sub_473A10`](legacy/ctest_game2_1_test.go#L81) | `a2 unsafe.Pointer` | `*int2` | [`sub_473A10(a2)`](legacy/game2_1.go#L160) |
| [`ctest_nox_xxx_sprite_4756E0_drawable`](legacy/ctest_game2_1_test.go#L85) | `a1 unsafe.Pointer` | `*nox_drawable` | [`nox_xxx_sprite_4756E0_drawable(dr)`](legacy/game2_1.go#L174) |
| [`ctest_nox_xxx_sprite_475740_drawable`](legacy/ctest_game2_1_test.go#L89) | `a1 unsafe.Pointer` | `*nox_drawable` | [`nox_xxx_sprite_475740_drawable(dr)`](legacy/game2_1.go#L185) |
| [`ctest_nox_xxx_sprite_4757A0_drawable`](legacy/ctest_game2_1_test.go#L93) | `a1 unsafe.Pointer` | `*nox_drawable` | [`nox_xxx_sprite_4757A0_drawable(dr)`](legacy/game2_1.go#L201) |
| [`ctest_sub_4757D0_drawable`](legacy/ctest_game2_1_test.go#L97) | `a1 unsafe.Pointer` | `*nox_drawable` | [`sub_4757D0_drawable(dr)`](legacy/game2_1.go#L210) |

### `legacy/ctest_game2_2_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_487590`](legacy/ctest_game2_2_test.go#L37) | `a1 unsafe.Pointer` | `*nox_audio_channel_t` | [`sub_487590(a1)`](legacy/game2_2.go#L77) |

### `legacy/ctest_game2_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_459DB0`](legacy/ctest_game2_test.go#L57) | `a1 unsafe.Pointer` | `*nox_drawable` | [`sub_459DB0(dr)`](legacy/game2.go#L113) |
| [`ctest_sub_45A010`](legacy/ctest_game2_test.go#L61) | `a1 unsafe.Pointer` | `*nox_drawable` | [`sub_45A010(dr)`](legacy/game2.go#L118) |
| [`ctest_nox_drawable_next_45A070`](legacy/ctest_game2_test.go#L65) | `a1 unsafe.Pointer` | `*nox_drawable` | [`nox_drawable_next_45A070(a1)`](legacy/game2.go#L122) |

### `legacy/ctest_game3_1_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4BD420`](legacy/ctest_game3_1_test.go#L25) | `a1 unsafe.Pointer` | `*nox_audio_sample_cache_t` | [`sub_4BD420(a1)`](legacy/game3_1.go#L47) |

### `legacy/ctest_game3_2_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_netNewPlayerMakePacket_4DDA90`](legacy/ctest_game3_2_test.go#L61) | `a2 unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_netNewPlayerMakePacket_4DDA90(pl)`](legacy/game3_2.go#L253) |

### `legacy/ctest_game3_3_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_unitNeedSync_4E44F0`](legacy/ctest_game3_3_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitNeedSync_4E44F0(a1)`](legacy/game3_3.go#L19) |
| [`ctest_sub_4E4500`](legacy/ctest_game3_3_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4E4500(a1)`](legacy/game3_3.go#L23) |
| [`ctest_sub_4E4C00`](legacy/ctest_game3_3_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4E4C00(item)`](legacy/game3_3.go#L41) |
| [`ctest_sub_4E4C10`](legacy/ctest_game3_3_test.go#L21) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4E4C10(item)`](legacy/game3_3.go#L48) |
| [`ctest_nox_object_getInitData_4E4C30`](legacy/ctest_game3_3_test.go#L25) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_object_getInitData_4E4C30(item)`](legacy/game3_3.go#L55) |
| [`ctest_sub_4E4C80`](legacy/ctest_game3_3_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4E4C80(item)`](legacy/game3_3.go#L62) |
| [`ctest_sub_4E7DE0`](legacy/ctest_game3_3_test.go#L57) | `a2 unsafe.Pointer` | `*nox_object_t` | [`sub_4E7DE0(item)`](legacy/game3_3.go#L127) |
| [`ctest_nox_xxx_unitRemoveChild_4EC470`](legacy/ctest_game3_3_test.go#L77) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitRemoveChild_4EC470(a1)`](legacy/game3_3.go#L182) |
| [`ctest_nox_xxx_unitGetHP_4EE780`](legacy/ctest_game3_3_test.go#L97) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitGetHP_4EE780(item)`](legacy/game3_3.go#L250) |

### `legacy/ctest_game4_2_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_521900`](legacy/ctest_game4_2_test.go#L9) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521900(a1)`](legacy/mapgen_exports.go#L362) |
| [`ctest_sub_521900`](legacy/ctest_game4_2_test.go#L9) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521900(a2)`](legacy/mapgen_exports.go#L362) |
| [`ctest_sub_521AA0`](legacy/ctest_game4_2_test.go#L13) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521AA0(a1)`](legacy/mapgen_exports.go#L387) |
| [`ctest_nox_xxx_mapGenCheckRoomType_5238F0`](legacy/ctest_game4_2_test.go#L21) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_mapGenCheckRoomType_5238F0(a1)`](legacy/mapgen_exports.go#L503) |
| [`ctest_nox_xxx_mapGenDecorChkConstaint_5241C0`](legacy/ctest_game4_2_test.go#L33) | `a1 unsafe.Pointer` | `*nox_mapgen_decor_t` | [`nox_xxx_mapGenDecorChkConstaint_5241C0(a1)`](legacy/mapgen_exports.go#L552) |
| [`ctest_nox_xxx_mapGenDecorChkConstaint_5241C0`](legacy/ctest_game4_2_test.go#L33) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_mapGenDecorChkConstaint_5241C0(a2)`](legacy/mapgen_exports.go#L552) |
| [`ctest_nox_xxx_mapGenChkDecorFillsRoom_5241F0`](legacy/ctest_game4_2_test.go#L37) | `a1 unsafe.Pointer` | `*nox_mapgen_decor_t` | [`nox_xxx_mapGenChkDecorFillsRoom_5241F0(a1)`](legacy/mapgen_exports.go#L556) |
| [`ctest_nox_xxx_mapGenChkDecorFillsRoom_5241F0`](legacy/ctest_game4_2_test.go#L37) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_mapGenChkDecorFillsRoom_5241F0(a2)`](legacy/mapgen_exports.go#L556) |
| [`ctest_nox_xxx_checkIsKillable_528190`](legacy/ctest_game4_2_test.go#L41) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_checkIsKillable_528190(a1)`](legacy/game4_2.go#L14) |

### `legacy/ctest_game4_3_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_monsterCanCast_534300`](legacy/ctest_game4_3_test.go#L33) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterCanCast_534300(a1)`](legacy/game4_3.go#L60) |
| [`ctest_sub_5347A0`](legacy/ctest_game4_3_test.go#L53) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_5347A0(a1)`](legacy/game4_3.go#L106) |

### `legacy/ctest_game4_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4F9A80`](legacy/ctest_game4_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4F9A80(a1)`](legacy/game4.go#L43) |
| [`ctest_nox_object_getGold_4FA6D0`](legacy/ctest_game4_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_object_getGold_4FA6D0(a1)`](legacy/game4.go#L71) |
| [`ctest_nox_xxx_testUnitBuffs_4FF350`](legacy/ctest_game4_test.go#L45) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_testUnitBuffs_4FF350(unit)`](legacy/game4.go#L140) |
| [`ctest_nox_xxx_unitGetBuffTimer_4FF550`](legacy/ctest_game4_test.go#L49) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitGetBuffTimer_4FF550(unit)`](legacy/game4.go#L147) |
| [`ctest_nox_xxx_buffGetPower_4FF570`](legacy/ctest_game4_test.go#L53) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_buffGetPower_4FF570(unit)`](legacy/game4.go#L154) |

### `legacy/ctest_game5_2_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_579EE0`](legacy/ctest_game5_2_test.go#L37) | `a1 unsafe.Pointer` | `*nox_waypoint_t` | [`sub_579EE0(a1)`](legacy/game5_2.go#L79) |

### `legacy/ctest_globals1_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_wallSecretBlock_410760`](legacy/ctest_globals1_test.go#L145) | `a1 unsafe.Pointer` | `*nox_wall_secret_t` | [`nox_xxx_wallSecretBlock_410760(a1)`](legacy/globals1.go#L47) |

### `legacy/ctest_globals2_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_client_addScreenParticle_431680`](legacy/ctest_globals2_test.go#L157) | `a1 unsafe.Pointer` | `*nox_screenParticle` | [`nox_client_addScreenParticle_431680(p)`](legacy/globals2.go#L41) |
| [`ctest_sub_4316C0`](legacy/ctest_globals2_test.go#L173) | `a1 unsafe.Pointer` | `*nox_screenParticle` | [`sub_4316C0(p)`](legacy/globals2.go#L53) |

### `legacy/ctest_globals6_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_gui_getWindowOffs_46AA20`](legacy/ctest_globals6_test.go#L273) | `a1 unsafe.Pointer` | `*nox_window` | [`nox_gui_getWindowOffs_46AA20(win)`](legacy/globals6.go#L13) |
| [`ctest_nox_xxx_voteAddMB_506AD0`](legacy/ctest_globals6_test.go#L297) | `a1 unsafe.Pointer` | `*nox_vote_t` | [`nox_xxx_voteAddMB_506AD0(a1)`](legacy/globals6.go#L109) |
| [`ctest_sub_50E110`](legacy/ctest_globals6_test.go#L301) | `a1 unsafe.Pointer` | `*nox_spawn_t` | [`sub_50E110(a1)`](legacy/globals6.go#L121) |

### `legacy/ctest_globals7_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_520E60`](legacy/ctest_globals7_test.go#L97) | `a1 unsafe.Pointer` | `*int2` | [`sub_520E60(a1)`](legacy/mapgen_exports.go#L292) |
| [`ctest_sub_50DE60`](legacy/ctest_globals7_test.go#L109) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_50DE60(a1)`](legacy/globals7.go#L108) |
| [`ctest_sub_511DE0`](legacy/ctest_globals7_test.go#L137) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_511DE0(a1)`](legacy/globals7.go#L185) |
| [`ctest_nox_xxx_unitNewAddShadow_4DA9A0`](legacy/ctest_globals7_test.go#L145) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitNewAddShadow_4DA9A0(a1)`](legacy/globals7.go#L65) |
| [`ctest_sub_506810`](legacy/ctest_globals7_test.go#L153) | `a1 unsafe.Pointer` | `*nox_vote_t` | [`sub_506810(a1)`](legacy/globals7.go#L96) |
| [`ctest_sub_50E1B0`](legacy/ctest_globals7_test.go#L157) | `a1 unsafe.Pointer` | `*nox_spawn_t` | [`sub_50E1B0(a1)`](legacy/globals7.go#L117) |
| [`ctest_sub_56F720`](legacy/ctest_globals7_test.go#L169) | `a1 unsafe.Pointer` | `*nox_protection_t` | [`sub_56F720(a1)`](legacy/globals7.go#L293) |
| [`ctest_sub_56F720`](legacy/ctest_globals7_test.go#L169) | `a2 unsafe.Pointer` | `*nox_protection_t` | [`sub_56F720(a2)`](legacy/globals7.go#L293) |
| [`ctest_nox_xxx_action_4DA9F0`](legacy/ctest_globals7_test.go#L189) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_action_4DA9F0(a1)`](legacy/globals7.go#L79) |

### `legacy/ctest_globals8_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_client_wndGetPosition_46AA60`](legacy/ctest_globals8_test.go#L61) | `a1 unsafe.Pointer` | `*nox_window` | [`nox_client_wndGetPosition_46AA60(win)`](legacy/globals8.go#L148) |
| [`ctest_sub_4ECFA0`](legacy/ctest_globals8_test.go#L125) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4ECFA0(a1)`](legacy/globals8.go#L272) |

### `legacy/ctest_globals9_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_463370`](legacy/ctest_globals9_test.go#L33) | `a2 unsafe.Pointer` | `*nox_point` | [`sub_463370(pos)`](legacy/globals9.go#L84) |
| [`ctest_sub_521290`](legacy/ctest_globals9_test.go#L49) | `a1 unsafe.Pointer` | `*int2` | [`sub_521290(a1)`](legacy/mapgen_exports.go#L314) |
| [`ctest_nox_xxx_decay_5116F0`](legacy/ctest_globals9_test.go#L65) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_decay_5116F0(item)`](legacy/globals9.go#L139) |
| [`ctest_nox_xxx_xferIndexedDirection_509E20`](legacy/ctest_globals9_test.go#L73) | `a2 unsafe.Pointer` | `*int2` | [`nox_xxx_xferIndexedDirection_509E20(a2)`](legacy/xfer_exports.go#L147) |

### `legacy/ctest_globals10_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_unit_511810`](legacy/ctest_globals10_test.go#L33) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unit_511810(a1)`](legacy/globals10.go#L257) |

### `legacy/ctest_globals11_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_tileCheckRedrawMB_482570`](legacy/ctest_globals11_test.go#L29) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | [`nox_xxx_tileCheckRedrawMB_482570(vp)`](legacy/globals11.go#L114) |
| [`ctest_nox_thing_read_EDGE_411850`](legacy/ctest_globals11_test.go#L33) | `a1 unsafe.Pointer` | `*nox_memfile` | [`nox_thing_read_EDGE_411850(f)`](legacy/globals11.go#L14) |

### `legacy/ctest_globals13_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_521A10`](legacy/ctest_globals13_test.go#L69) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521A10(lpMem)`](legacy/mapgen_exports.go#L374) |

### `legacy/ctest_globals16_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_49A880`](legacy/ctest_globals16_test.go#L57) | `a1 unsafe.Pointer` | `*nox_health_change_t` | [`sub_49A880(a1)`](legacy/globals16.go#L107) |
| [`ctest_sub_4E4FC0`](legacy/ctest_globals16_test.go#L61) | `a1 unsafe.Pointer` | `*nox_important_msg_t` | [`sub_4E4FC0(a1)`](legacy/globals16.go#L15) |
| [`ctest_sub_4E54D0`](legacy/ctest_globals16_test.go#L69) | `a2 unsafe.Pointer` | `*nox_important_msg_t` | [`sub_4E54D0(a2)`](legacy/globals16.go#L30) |

### `legacy/ctest_globals18_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_56F2F0`](legacy/ctest_globals18_test.go#L29) | `a1 unsafe.Pointer` | `*nox_protection_t` | [`sub_56F2F0(a1)`](legacy/globals18.go#L17) |
| [`ctest_nox_xxx_unitSetDecayTime_511660`](legacy/ctest_globals18_test.go#L41) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitSetDecayTime_511660(a1p)`](legacy/globals18.go#L134) |

### `legacy/ctest_globals20_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_unitIsDangerous_547120`](legacy/ctest_globals20_test.go#L61) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitIsDangerous_547120(a1p)`](legacy/globals20.go#L128) |
| [`ctest_nox_xxx_unitIsDangerous_547120`](legacy/ctest_globals20_test.go#L61) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitIsDangerous_547120(a2p)`](legacy/globals20.go#L128) |

### `legacy/ctest_globals27_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_5067B0`](legacy/ctest_globals27_test.go#L17) | `a1 unsafe.Pointer` | `*nox_vote_t` | [`sub_5067B0(a1)`](legacy/globals27.go#L36) |
| [`ctest_sub_506740`](legacy/ctest_globals27_test.go#L25) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_506740(a1)`](legacy/globals27.go#L93) |

### `legacy/ctest_globals28_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_netReportCharges_4D82B0`](legacy/ctest_globals28_test.go#L45) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netReportCharges_4D82B0(item)`](legacy/globals28.go#L90) |
| [`ctest_nox_xxx_netReportDequip_4D8590`](legacy/ctest_globals28_test.go#L49) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netReportDequip_4D8590(object)`](legacy/globals28.go#L94) |
| [`ctest_nox_xxx_itemReportHealth_4D87A0`](legacy/ctest_globals28_test.go#L69) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_itemReportHealth_4D87A0(item)`](legacy/globals28.go#L138) |
| [`ctest_nox_xxx_netReportDrop_4D8B50`](legacy/ctest_globals28_test.go#L93) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netReportDrop_4D8B50(object)`](legacy/globals28.go#L186) |
| [`ctest_nox_xxx_netReportLesson_4D8EF0`](legacy/ctest_globals28_test.go#L117) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netReportLesson_4D8EF0(a1p)`](legacy/globals28.go#L232) |

### `legacy/ctest_globals29_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_netSendJournalAdd_4D9440`](legacy/ctest_globals29_test.go#L29) | `a2 unsafe.Pointer` | `*nox_playerInfo_journal` | [`nox_xxx_netSendJournalAdd_4D9440(a2p)`](legacy/globals29.go#L56) |
| [`ctest_sub_4D9D20`](legacy/ctest_globals29_test.go#L85) | `a2 unsafe.Pointer` | `*nox_object_t` | [`sub_4D9D20(a2p)`](legacy/globals29.go#L117) |

### `legacy/ctest_globals30_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_netReportPlayerStatus_417630`](legacy/ctest_globals30_test.go#L9) | `a1 unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_netReportPlayerStatus_417630(pl)`](legacy/globals30.go#L9) |

### `legacy/ctest_globals32_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_getNextPlayerUnit_4DA7F0`](legacy/ctest_globals32_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_getNextPlayerUnit_4DA7F0(obj)`](legacy/globals32.go#L27) |

### `legacy/ctest_globals34_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4E6150`](legacy/ctest_globals34_test.go#L9) | `a1 unsafe.Pointer` | `*nox_playerInfo` | [`sub_4E6150(a1p)`](legacy/globals34.go#L16) |

### `legacy/ctest_globals35_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4D7E50`](legacy/ctest_globals35_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4D7E50(a1)`](legacy/globals35.go#L18) |

### `legacy/ctest_globals36_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_netReportDequip_4D84C0`](legacy/ctest_globals36_test.go#L21) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netReportDequip_4D84C0(object)`](legacy/globals36.go#L70) |
| [`ctest_nox_xxx_netReportAcquireCreature_4D91A0`](legacy/ctest_globals36_test.go#L25) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netReportAcquireCreature_4D91A0(a2p)`](legacy/globals36.go#L87) |
| [`ctest_nox_xxx_netReportPickup_4D8A60`](legacy/ctest_globals36_test.go#L41) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netReportPickup_4D8A60(item)`](legacy/globals36.go#L127) |
| [`ctest_nox_xxx_netReportModifiablePickup_4D8AD0`](legacy/ctest_globals36_test.go#L45) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netReportModifiablePickup_4D8AD0(item)`](legacy/globals36.go#L136) |
| [`ctest_sub_4DDE10`](legacy/ctest_globals36_test.go#L53) | `a2 unsafe.Pointer` | `*nox_playerInfo` | [`sub_4DDE10(a2p)`](legacy/globals36.go#L163) |

### `legacy/ctest_globals38_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_mobInformOwnerHP_4EE4C0`](legacy/ctest_globals38_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_mobInformOwnerHP_4EE4C0(obj)`](legacy/globals38.go#L47) |

### `legacy/ctest_globals39_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_isUnit_4E5B50`](legacy/ctest_globals39_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_isUnit_4E5B50(a1p)`](legacy/globals39.go#L26) |
| [`ctest_sub_4E5B80`](legacy/ctest_globals39_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4E5B80(a1p)`](legacy/globals39.go#L64) |

### `legacy/ctest_globals40_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4E81D0`](legacy/ctest_globals40_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4E81D0(a1p)`](legacy/globals40.go#L50) |
| [`ctest_sub_4E7540`](legacy/ctest_globals40_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4E7540(a1)`](legacy/globals40.go#L66) |
| [`ctest_sub_4E7540`](legacy/ctest_globals40_test.go#L17) | `a2 unsafe.Pointer` | `*nox_object_t` | [`sub_4E7540(a2)`](legacy/globals40.go#L66) |

### `legacy/ctest_globals42_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_507000`](legacy/ctest_globals42_test.go#L13) | `a1 unsafe.Pointer` | `*nox_vote_t` | [`sub_507000(a1)`](legacy/globals42.go#L23) |

### `legacy/ctest_globals43_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_scriptPrepareFoundUnit_511D70`](legacy/ctest_globals43_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_scriptPrepareFoundUnit_511D70(obj)`](legacy/globals43.go#L72) |

### `legacy/ctest_globals44_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_netNeedTimestampStatus_4174F0`](legacy/ctest_globals44_test.go#L13) | `a1 unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_netNeedTimestampStatus_4174F0(a1p)`](legacy/globals44.go#L45) |

### `legacy/ctest_globals53_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_mobGetMoveAttemptTime_534810`](legacy/ctest_globals53_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_mobGetMoveAttemptTime_534810(a1)`](legacy/globals53.go#L25) |

### `legacy/ctest_globals58_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4D6000`](legacy/ctest_globals58_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4D6000(a1p)`](legacy/globals58.go#L61) |

### `legacy/ctest_globals59_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_unitTransferSlaves_4EC4B0`](legacy/ctest_globals59_test.go#L41) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitTransferSlaves_4EC4B0(a1p)`](legacy/globals59.go#L100) |

### `legacy/ctest_globals60_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4D79C0`](legacy/ctest_globals60_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4D79C0(a1p)`](legacy/globals60.go#L21) |

### `legacy/ctest_globals61_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4EF660`](legacy/ctest_globals61_test.go#L21) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4EF660(a1p)`](legacy/globals61.go#L34) |

### `legacy/ctest_globals63_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_netReportDestroyObject_5289D0`](legacy/ctest_globals63_test.go#L25) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netReportDestroyObject_5289D0(a1p)`](legacy/globals63.go#L76) |

### `legacy/ctest_globals64_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4F7950`](legacy/ctest_globals64_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4F7950(a1p)`](legacy/globals64.go#L65) |

### `legacy/ctest_globals65_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_sprite_4C3220`](legacy/ctest_globals65_test.go#L53) | `a1 unsafe.Pointer` | `*nox_drawable` | [`nox_xxx_sprite_4C3220(a1)`](legacy/globals65.go#L98) |

### `legacy/ctest_globals67_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_countNonEliminatedPlayersInTeam_40A830`](legacy/ctest_globals67_test.go#L13) | `a1 unsafe.Pointer` | `*nox_team_t` | [`nox_xxx_countNonEliminatedPlayersInTeam_40A830(a1p)`](legacy/globals67.go#L37) |

### `legacy/ctest_globals68_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_playerConfusedGetDirection_4F7A40`](legacy/ctest_globals68_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerConfusedGetDirection_4F7A40(a1p)`](legacy/globals68.go#L56) |
| [`ctest_nox_xxx_playerMapTracksObj_4173D0`](legacy/ctest_globals68_test.go#L17) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerMapTracksObj_4173D0(a2p)`](legacy/globals68.go#L76) |
| [`ctest_nox_xxx_playerCanMove_4F9BC0`](legacy/ctest_globals68_test.go#L21) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerCanMove_4F9BC0(a1p)`](legacy/globals68.go#L105) |
| [`ctest_nox_xxx_playerSubStamina_4F7D30`](legacy/ctest_globals68_test.go#L25) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerSubStamina_4F7D30(a1p)`](legacy/globals68.go#L132) |
| [`ctest_sub_4F9E10`](legacy/ctest_globals68_test.go#L37) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4F9E10(a1p)`](legacy/globals68.go#L194) |

### `legacy/ctest_globals69_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_495FC0`](legacy/ctest_globals69_test.go#L17) | `a2 unsafe.Pointer` | `*nox_drawable` | [`sub_495FC0(a2p)`](legacy/globals69.go#L44) |
| [`ctest_sub_425B60`](legacy/ctest_globals69_test.go#L33) | `a1 unsafe.Pointer` | `*nox_player_team_t` | [`sub_425B60(lpMem)`](legacy/globals69.go#L119) |

### `legacy/ctest_globals70_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_journalEntryRemove_427590`](legacy/ctest_globals70_test.go#L9) | `a1 unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_journalEntryRemove_427590(a1p)`](legacy/globals70.go#L30) |
| [`ctest_sub_4277B0`](legacy/ctest_globals70_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4277B0(a1p)`](legacy/globals70.go#L44) |

### `legacy/ctest_globals71_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_5103F0`](legacy/ctest_globals71_test.go#L17) | `a2 int32` | `*shopItemRec` | [`sub_5103F0(e)`](legacy/globals71.go#L38) |

### `legacy/ctest_globals80_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_playerInitColors_461460`](legacy/ctest_globals80_test.go#L13) | `a1 unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_playerInitColors_461460(pl)`](legacy/globals80.go#L14) |

### `legacy/ctest_globals81_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_42C770`](legacy/ctest_globals81_test.go#L33) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42C770(this)`](legacy/globals81.go#L125) |

### `legacy/ctest_globals82_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_42C9A0`](legacy/ctest_globals82_test.go#L9) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42C9A0(this)`](legacy/globals82.go#L35) |
| [`ctest_sub_42CA00`](legacy/ctest_globals82_test.go#L13) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42CA00(this)`](legacy/globals82.go#L39) |
| [`ctest_sub_42CB20`](legacy/ctest_globals82_test.go#L17) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42CB20(this)`](legacy/globals82.go#L44) |
| [`ctest_sub_42CB80`](legacy/ctest_globals82_test.go#L21) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42CB80(this)`](legacy/globals82.go#L49) |
| [`ctest_sub_42CBF0`](legacy/ctest_globals82_test.go#L25) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42CBF0(this)`](legacy/globals82.go#L53) |
| [`ctest_sub_42CC50`](legacy/ctest_globals82_test.go#L29) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42CC50(this)`](legacy/globals82.go#L57) |
| [`ctest_sub_42C7F0`](legacy/ctest_globals82_test.go#L33) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42C7F0(this)`](legacy/globals82.go#L61) |
| [`ctest_sub_42C820`](legacy/ctest_globals82_test.go#L37) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42C820(this)`](legacy/globals82.go#L67) |
| [`ctest_sub_42C8B0`](legacy/ctest_globals82_test.go#L41) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42C8B0(this)`](legacy/globals82.go#L73) |
| [`ctest_sub_42C8E0`](legacy/ctest_globals82_test.go#L45) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42C8E0(this)`](legacy/globals82.go#L79) |
| [`ctest_sub_42C910`](legacy/ctest_globals82_test.go#L49) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42C910(this)`](legacy/globals82.go#L85) |
| [`ctest_sub_42C330`](legacy/ctest_globals82_test.go#L53) | `a1 unsafe.Pointer` | `*nox_packet_t` | [`sub_42C330(this)`](legacy/globals82.go#L91) |

### `legacy/ctest_globals83_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_checkFacade_4117E0`](legacy/ctest_globals83_test.go#L13) | `a1 unsafe.Pointer` | `*nox_tileDef_t` | [`nox_xxx_checkFacade_4117E0(tile)`](legacy/globals83.go#L21) |

### `legacy/ctest_globals84_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_49C520`](legacy/ctest_globals84_test.go#L25) | `a1 unsafe.Pointer` | `*nox_drawable` | [`sub_49C520(a1p)`](legacy/globals84.go#L140) |

### `legacy/ctest_globals88_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_53A6C0`](legacy/ctest_globals88_test.go#L49) | `a2 unsafe.Pointer` | `*nox_object_t` | [`sub_53A6C0(item)`](legacy/globals88.go#L90) |

### `legacy/ctest_globals90_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_monsterPlayHurtSound_532800`](legacy/ctest_globals90_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterPlayHurtSound_532800(a1p)`](legacy/globals90.go#L20) |

### `legacy/ctest_globals91_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_unitHunt_5157A0`](legacy/ctest_globals91_test.go#L37) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitHunt_5157A0(obj)`](legacy/globals91.go#L86) |
| [`ctest_nox_xxx_unitIdle_515820`](legacy/ctest_globals91_test.go#L41) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitIdle_515820(obj)`](legacy/globals91.go#L88) |

### `legacy/ctest_globals95_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_itemApplyEngageEffect_4F2FF0`](legacy/ctest_globals95_test.go#L21) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_itemApplyEngageEffect_4F2FF0(item)`](legacy/globals95.go#L35) |
| [`ctest_nox_xxx_itemApplyDisengageEffect_4F3030`](legacy/ctest_globals95_test.go#L25) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_itemApplyDisengageEffect_4F3030(object)`](legacy/globals95.go#L39) |

### `legacy/ctest_globals97_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_516090`](legacy/ctest_globals97_test.go#L21) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_516090(a1)`](legacy/globals97.go#L69) |

### `legacy/ctest_globals98_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_objectSetOff_4E7600`](legacy/ctest_globals98_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_objectSetOff_4E7600(obj)`](legacy/globals98.go#L15) |
| [`ctest_nox_server_scriptFleeFrom_515F70`](legacy/ctest_globals98_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_server_scriptFleeFrom_515F70(a1)`](legacy/globals98.go#L36) |

### `legacy/ctest_globals99_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_unitUnFreeze_4E7A60`](legacy/ctest_globals99_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitUnFreeze_4E7A60(obj)`](legacy/globals99.go#L18) |

### `legacy/ctest_globals101_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_npcSetItemEquipFlags_4E4B20`](legacy/ctest_globals101_test.go#L9) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_npcSetItemEquipFlags_4E4B20(item)`](legacy/globals101.go#L9) |

### `legacy/ctest_globals104_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_modifSetItemAttrs_4E4990`](legacy/ctest_globals104_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_modifSetItemAttrs_4E4990(a1p)`](legacy/globals104.go#L14) |

### `legacy/ctest_globals107_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_gameCaptureMagic_4FDC10`](legacy/ctest_globals107_test.go#L13) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_gameCaptureMagic_4FDC10(a2p)`](legacy/globals107.go#L32) |

### `legacy/ctest_globals111_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4FD0E0`](legacy/ctest_globals111_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4FD0E0(a1p)`](legacy/globals111.go#L9) |

### `legacy/ctest_globals112_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_playerCancelSpells_4FEAE0`](legacy/ctest_globals112_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerCancelSpells_4FEAE0(a1p)`](legacy/globals112.go#L9) |

### `legacy/ctest_globals115_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_netPriMsgToPlayer_4DA2C0`](legacy/ctest_globals115_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netPriMsgToPlayer_4DA2C0(a1p)`](legacy/globals115.go#L33) |

### `legacy/ctest_globals116_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_cancelAllSpells_4FEE90`](legacy/ctest_globals116_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_cancelAllSpells_4FEE90(a1p)`](legacy/globals116.go#L13) |

### `legacy/ctest_globals117_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4E9A30`](legacy/ctest_globals117_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4E9A30(a1p)`](legacy/globals117.go#L34) |
| [`ctest_sub_4E9A30`](legacy/ctest_globals117_test.go#L13) | `a2 unsafe.Pointer` | `*nox_object_t` | [`sub_4E9A30(a2p)`](legacy/globals117.go#L34) |

### `legacy/ctest_globals118_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4133D0`](legacy/ctest_globals118_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4133D0(a1p)`](legacy/globals118.go#L13) |

### `legacy/ctest_globals121_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_unitPostCreateNotify_4E7F10`](legacy/ctest_globals121_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitPostCreateNotify_4E7F10(a1p)`](legacy/globals121.go#L9) |

### `legacy/ctest_globals123_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_journalEntryAdd_427490`](legacy/ctest_globals123_test.go#L21) | `a1 unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_journalEntryAdd_427490(a1p)`](legacy/globals123.go#L76) |

### `legacy/ctest_globals125_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_50E210`](legacy/ctest_globals125_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_50E210(a1p)`](legacy/globals125.go#L13) |

### `legacy/ctest_globals128_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_clientCollideOrUse_42E810`](legacy/ctest_globals128_test.go#L17) | `a1 unsafe.Pointer` | `*nox_drawable` | [`nox_xxx_clientCollideOrUse_42E810(a1p)`](legacy/globals128.go#L25) |
| [`ctest_nox_xxx_clientDrop_465BE0`](legacy/ctest_globals128_test.go#L25) | `a1 unsafe.Pointer` | `*int2` | [`nox_xxx_clientDrop_465BE0(a1)`](legacy/globals128.go#L46) |

### `legacy/ctest_globals129_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_clientTrade_42E850`](legacy/ctest_globals129_test.go#L13) | `a1 unsafe.Pointer` | `*nox_drawable` | [`nox_xxx_clientTrade_42E850(a1p)`](legacy/globals129.go#L20) |
| [`ctest_nox_xxx_clientTalk_42E7B0`](legacy/ctest_globals129_test.go#L17) | `a1 unsafe.Pointer` | `*nox_drawable` | [`nox_xxx_clientTalk_42E7B0(a1p)`](legacy/globals129.go#L27) |

### `legacy/ctest_globals136_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4B94E0`](legacy/ctest_globals136_test.go#L17) | `a1 unsafe.Pointer` | `*nox_drawable` | [`sub_4B94E0(dr)`](legacy/globals136.go#L38) |

### `legacy/ctest_globals140_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_42CC70`](legacy/ctest_globals140_test.go#L9) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42CC70(this)`](legacy/globals140.go#L15) |
| [`ctest_sub_42CCE0`](legacy/ctest_globals140_test.go#L13) | `a1 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42CCE0(this)`](legacy/globals140.go#L30) |

### `legacy/ctest_globals143_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_57B450`](legacy/ctest_globals143_test.go#L37) | `a1 unsafe.Pointer` | `*nox_drawable` | [`sub_57B450(a1p)`](legacy/globals143.go#L54) |

### `legacy/ctest_globals147_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_980523`](legacy/ctest_globals147_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_980523(unit)`](legacy/globals147.go#L19) |

### `legacy/ctest_globals148_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_5244D0`](legacy/ctest_globals148_test.go#L9) | `a1 unsafe.Pointer` | `*nox_mapgen_decor_t` | [`sub_5244D0(a1)`](legacy/mapgen_exports.go#L568) |
| [`ctest_sub_4D5D20`](legacy/ctest_globals148_test.go#L13) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_4D5D20(a1)`](legacy/mapgen_exports.go#L65) |
| [`ctest_sub_521A70`](legacy/ctest_globals148_test.go#L17) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521A70(a1)`](legacy/mapgen_exports.go#L383) |
| [`ctest_sub_521A70`](legacy/ctest_globals148_test.go#L17) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521A70(a2)`](legacy/mapgen_exports.go#L383) |
| [`ctest_sub_521C10`](legacy/ctest_globals148_test.go#L21) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521C10(a1)`](legacy/mapgen_exports.go#L411) |

### `legacy/ctest_globals149_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_script_forcedialog_548CD0`](legacy/ctest_globals149_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_script_forcedialog_548CD0(a1p)`](legacy/globals149.go#L20) |
| [`ctest_nox_xxx_script_forcedialog_548CD0`](legacy/ctest_globals149_test.go#L13) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_script_forcedialog_548CD0(a2p)`](legacy/globals149.go#L20) |
| [`ctest_nox_xxx_scriptDialog_548D30`](legacy/ctest_globals149_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_scriptDialog_548D30(a1p)`](legacy/globals149.go#L36) |

### `legacy/ctest_globals150_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_monsterRemoveMonitors_4E7B60`](legacy/ctest_globals150_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterRemoveMonitors_4E7B60(a1p)`](legacy/globals150.go#L36) |
| [`ctest_nox_xxx_monsterRemoveMonitors_4E7B60`](legacy/ctest_globals150_test.go#L17) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterRemoveMonitors_4E7B60(a2p)`](legacy/globals150.go#L36) |

### `legacy/ctest_globals152_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_scriptMonsterRoam_512930`](legacy/ctest_globals152_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_scriptMonsterRoam_512930(obj)`](legacy/globals152.go#L13) |
| [`ctest_nox_xxx_unitSetFollow_5158C0`](legacy/ctest_globals152_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitSetFollow_5158C0(obj1)`](legacy/globals152.go#L32) |
| [`ctest_nox_xxx_unitSetFollow_5158C0`](legacy/ctest_globals152_test.go#L13) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitSetFollow_5158C0(obj2)`](legacy/globals152.go#L32) |
| [`ctest_nox_xxx_mobSetFightTarg_515D30`](legacy/ctest_globals152_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_mobSetFightTarg_515D30(a1p)`](legacy/globals152.go#L46) |
| [`ctest_nox_xxx_mobSetFightTarg_515D30`](legacy/ctest_globals152_test.go#L17) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_mobSetFightTarg_515D30(a2p)`](legacy/globals152.go#L46) |

### `legacy/ctest_globals157_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_respawnAdd_4EC5E0`](legacy/ctest_globals157_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_respawnAdd_4EC5E0(a1p)`](legacy/globals157.go#L13) |

### `legacy/ctest_globals160_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_48C580`](legacy/ctest_globals160_test.go#L9) | `a1 unsafe.Pointer` | `*pixel8888` | [`sub_48C580(a1)`](legacy/globals160.go#L8) |

### `legacy/ctest_globals163_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4761B0`](legacy/ctest_globals163_test.go#L13) | `a1 unsafe.Pointer` | `*nox_drawable` | [`sub_4761B0(a1p)`](legacy/globals163.go#L48) |

### `legacy/ctest_globals164_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_521EB0`](legacy/ctest_globals164_test.go#L9) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521EB0(a1)`](legacy/mapgen_exports.go#L424) |
| [`ctest_sub_521EB0`](legacy/ctest_globals164_test.go#L9) | `a2 unsafe.Pointer` | `*nox_mapgen_roomObj_t` | [`sub_521EB0(a2)`](legacy/mapgen_exports.go#L424) |

### `legacy/ctest_globals165_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_playerCheckStrength_4F3180`](legacy/ctest_globals165_test.go#L21) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerCheckStrength_4F3180(a1p)`](legacy/globals165.go#L65) |
| [`ctest_nox_xxx_playerCheckStrength_4F3180`](legacy/ctest_globals165_test.go#L21) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerCheckStrength_4F3180(item)`](legacy/globals165.go#L65) |

### `legacy/ctest_globals167_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_spellGetPower_4FE7B0`](legacy/ctest_globals167_test.go#L9) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_spellGetPower_4FE7B0(a2p)`](legacy/globals167.go#L12) |

### `legacy/ctest_globals168_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_playerUnsetStatus_417530`](legacy/ctest_globals168_test.go#L9) | `a1 unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_playerUnsetStatus_417530(a1p)`](legacy/globals168.go#L15) |
| [`ctest_nox_xxx_checkWinkFlags_4F7DF0`](legacy/ctest_globals168_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_checkWinkFlags_4F7DF0(a1p)`](legacy/globals168.go#L57) |

### `legacy/ctest_globals169_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_unitHasCollideOrUpdateFn_537610`](legacy/ctest_globals169_test.go#L25) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitHasCollideOrUpdateFn_537610(a1p)`](legacy/globals169.go#L67) |

### `legacy/ctest_globals175_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_42BCE0`](legacy/ctest_globals175_test.go#L9) | `a1 unsafe.Pointer` | `*nox_packet_t` | [`sub_42BCE0(this)`](legacy/globals175.go#L14) |
| [`ctest_sub_42BD50`](legacy/ctest_globals175_test.go#L13) | `a1 unsafe.Pointer` | `*nox_packet_t` | [`sub_42BD50(this)`](legacy/globals175.go#L24) |
| [`ctest_sub_42BDC0`](legacy/ctest_globals175_test.go#L17) | `a1 unsafe.Pointer` | `*nox_packet_t` | [`sub_42BDC0(this)`](legacy/globals175.go#L33) |
| [`ctest_sub_42BE30`](legacy/ctest_globals175_test.go#L21) | `a1 unsafe.Pointer` | `*nox_packet_t` | [`sub_42BE30(this)`](legacy/globals175.go#L42) |
| [`ctest_sub_42BEA0`](legacy/ctest_globals175_test.go#L25) | `a1 unsafe.Pointer` | `*nox_packet_t` | [`sub_42BEA0(this)`](legacy/globals175.go#L51) |

### `legacy/ctest_globals176_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_removePoison_4EE9D0`](legacy/ctest_globals176_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_removePoison_4EE9D0(a1p)`](legacy/globals176.go#L75) |
| [`ctest_nox_xxx_updatePoison_4EE8F0`](legacy/ctest_globals176_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_updatePoison_4EE8F0(a1p)`](legacy/globals176.go#L61) |

### `legacy/ctest_globals179_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_56FB60`](legacy/ctest_globals179_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_56FB60(item)`](legacy/globals179.go#L39) |

### `legacy/ctest_globals180_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_objectSetOn_4E75B0`](legacy/ctest_globals180_test.go#L51) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_objectSetOn_4E75B0(obj)`](legacy/globals180.go#L113) |
| [`ctest_sub_5117F0`](legacy/ctest_globals180_test.go#L55) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_5117F0(a1)`](legacy/globals180.go#L132) |

### `legacy/ctest_globals181_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_protect_56FBF0`](legacy/ctest_globals181_test.go#L9) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_protect_56FBF0(item)`](legacy/globals181.go#L33) |
| [`ctest_nox_xxx_protect_56FC50`](legacy/ctest_globals181_test.go#L13) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_protect_56FC50(object)`](legacy/globals181.go#L38) |

### `legacy/ctest_globals183_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4BD7C0`](legacy/ctest_globals183_test.go#L61) | `a1 unsafe.Pointer` | `*nox_audio_voice_t` | [`sub_4BD7C0(a1)`](legacy/globals183.go#L15) |
| [`ctest_sub_4BD9B0`](legacy/ctest_globals183_test.go#L73) | `a1 unsafe.Pointer` | `*nox_audio_voice_t` | [`sub_4BD9B0(a2)`](legacy/globals183.go#L93) |

### `legacy/ctest_globals188_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4BD7A0`](legacy/ctest_globals188_test.go#L21) | `a1 unsafe.Pointer` | `*nox_audio_voice_t` | [`sub_4BD7A0(lpMem)`](legacy/globals188.go#L47) |
| [`ctest_sub_4BD840`](legacy/ctest_globals188_test.go#L25) | `a1 unsafe.Pointer` | `*nox_audio_voice_t` | [`sub_4BD840(a3)`](legacy/globals188.go#L54) |

### `legacy/ctest_globals189_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_common_mapPlrActionToStateId_4FA2B0`](legacy/ctest_globals189_test.go#L25) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_common_mapPlrActionToStateId_4FA2B0(a1)`](legacy/globals189.go#L193) |

### `legacy/ctest_globals192_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_40AA70`](legacy/ctest_globals192_test.go#L9) | `a1 unsafe.Pointer` | `*nox_playerInfo` | [`sub_40AA70(pl)`](legacy/globals192.go#L12) |

### `legacy/ctest_globals196_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_inventoryPutImpl_4F3070`](legacy/ctest_globals196_test.go#L21) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_inventoryPutImpl_4F3070(a1p)`](legacy/globals196.go#L161) |
| [`ctest_nox_xxx_inventoryPutImpl_4F3070`](legacy/ctest_globals196_test.go#L21) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_inventoryPutImpl_4F3070(item)`](legacy/globals196.go#L161) |
| [`ctest_nox_xxx_playerRespawnItem_4EF750`](legacy/ctest_globals196_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerRespawnItem_4EF750(a1p)`](legacy/globals196.go#L241) |

### `legacy/ctest_globals197_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_script_readInt_542B70`](legacy/ctest_globals197_test.go#L13) | `a1 unsafe.Pointer` | `*FILE` | [`nox_script_readInt_542B70(f)`](legacy/globals197.go#L12) |
| [`ctest_nox_script_writeInt_542BB0`](legacy/ctest_globals197_test.go#L17) | `a2 unsafe.Pointer` | `*FILE` | [`nox_script_writeInt_542BB0(f)`](legacy/globals197.go#L38) |
| [`ctest_nox_script_readFloat_542B90`](legacy/ctest_globals197_test.go#L21) | `a1 unsafe.Pointer` | `*FILE` | [`nox_script_readFloat_542B90(f)`](legacy/globals197.go#L19) |
| [`ctest_nox_script_writeFloat_542BD0`](legacy/ctest_globals197_test.go#L25) | `a2 unsafe.Pointer` | `*FILE` | [`nox_script_writeFloat_542BD0(f)`](legacy/globals197.go#L31) |
| [`ctest_nox_script_readWriteIii_541D80`](legacy/ctest_globals197_test.go#L29) | `a1 unsafe.Pointer` | `*FILE` | [`nox_script_readWriteIii_541D80(a1)`](legacy/globals197.go#L79) |
| [`ctest_nox_script_readWriteIii_541D80`](legacy/ctest_globals197_test.go#L29) | `a2 unsafe.Pointer` | `*FILE` | [`nox_script_readWriteIii_541D80(a2)`](legacy/globals197.go#L79) |
| [`ctest_nox_script_readWriteJjj_5418C0`](legacy/ctest_globals197_test.go#L33) | `a1 unsafe.Pointer` | `*FILE` | [`nox_script_readWriteJjj_5418C0(a1)`](legacy/globals197.go#L43) |
| [`ctest_nox_script_readWriteJjj_5418C0`](legacy/ctest_globals197_test.go#L33) | `a2 unsafe.Pointer` | `*FILE` | [`nox_script_readWriteJjj_5418C0(a2)`](legacy/globals197.go#L43) |
| [`ctest_nox_script_readWriteJjj_5418C0`](legacy/ctest_globals197_test.go#L33) | `a3 unsafe.Pointer` | `*FILE` | [`nox_script_readWriteJjj_5418C0(a3)`](legacy/globals197.go#L43) |

### `legacy/ctest_globals198_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_42C480`](legacy/ctest_globals198_test.go#L9) | `a1 unsafe.Pointer` | `*nox_packet_t` | [`sub_42C480(this)`](legacy/globals198.go#L14) |

### `legacy/ctest_globals206_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4BD720`](legacy/ctest_globals206_test.go#L29) | `a1 unsafe.Pointer` | `*nox_audio_channel_t` | [`sub_4BD720(a1)`](legacy/globals206.go#L93) |

### `legacy/ctest_globals207_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4730D0`](legacy/ctest_globals207_test.go#L17) | `a1 unsafe.Pointer` | `*int2` | [`sub_4730D0(a1)`](legacy/globals207.go#L39) |

### `legacy/ctest_globals208_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_drawShield_499810`](legacy/ctest_globals208_test.go#L21) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | [`nox_xxx_drawShield_499810(vp)`](legacy/globals208.go#L15) |
| [`ctest_nox_xxx_drawShield_499810`](legacy/ctest_globals208_test.go#L21) | `a2 unsafe.Pointer` | `*nox_drawable` | [`nox_xxx_drawShield_499810(dr)`](legacy/globals208.go#L15) |

### `legacy/ctest_globals209_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_drawShinySpot_4C4F40`](legacy/ctest_globals209_test.go#L17) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | [`nox_xxx_drawShinySpot_4C4F40(vp)`](legacy/globals209.go#L44) |
| [`ctest_nox_xxx_drawShinySpot_4C4F40`](legacy/ctest_globals209_test.go#L17) | `a2 unsafe.Pointer` | `*nox_drawable` | [`nox_xxx_drawShinySpot_4C4F40(dr)`](legacy/globals209.go#L44) |

### `legacy/ctest_globals212_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_487030`](legacy/ctest_globals212_test.go#L9) | `a1 unsafe.Pointer` | `*nox_audio_driver_t` | [`sub_487030(lpMem)`](legacy/globals212.go#L66) |

### `legacy/ctest_globals213_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_517140`](legacy/ctest_globals213_test.go#L25) | `a1 unsafe.Pointer` | `*FILE` | [`sub_517140(a1)`](legacy/globals213.go#L10) |
| [`ctest_sub_51E630`](legacy/ctest_globals213_test.go#L29) | `a1 unsafe.Pointer` | `*FILE` | [`sub_51E630(a1)`](legacy/mapgen_exports.go#L175) |

### `legacy/ctest_globals214_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_thing_arrow_tail_link_draw`](legacy/ctest_globals214_test.go#L9) | `a2 unsafe.Pointer` | `*nox_drawable` | [`nox_thing_arrow_tail_link_draw(dr)`](legacy/globals214.go#L38) |
| [`ctest_nox_thing_weak_arrow_tail_link_draw`](legacy/ctest_globals214_test.go#L13) | `a2 unsafe.Pointer` | `*nox_drawable` | [`nox_thing_weak_arrow_tail_link_draw(dr)`](legacy/globals214.go#L43) |
| [`ctest_nox_thing_player_waypoint_draw`](legacy/ctest_globals214_test.go#L17) | `a2 unsafe.Pointer` | `*nox_drawable` | [`nox_thing_player_waypoint_draw(dr)`](legacy/globals214.go#L48) |
| [`ctest_nox_thing_black_powder_draw`](legacy/ctest_globals214_test.go#L21) | `a2 unsafe.Pointer` | `*nox_drawable` | [`nox_thing_black_powder_draw(dr)`](legacy/globals214.go#L76) |

### `legacy/ctest_globals215_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_thing_spider_spit_draw`](legacy/ctest_globals215_test.go#L9) | `a2 unsafe.Pointer` | `*nox_drawable` | [`nox_thing_spider_spit_draw(dr)`](legacy/globals215.go#L14) |
| [`ctest_nox_thing_particle_draw`](legacy/ctest_globals215_test.go#L13) | `a2 unsafe.Pointer` | `*nox_drawable` | [`nox_thing_particle_draw(dr)`](legacy/globals215.go#L55) |

### `legacy/ctest_globals216_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4B95D0`](legacy/ctest_globals216_test.go#L17) | `a1 unsafe.Pointer` | `*nox_drawable` | [`sub_4B95D0(dr)`](legacy/globals216.go#L86) |
| [`ctest_sub_4B96F0`](legacy/ctest_globals216_test.go#L21) | `a1 unsafe.Pointer` | `*nox_drawable` | [`sub_4B96F0(dr)`](legacy/globals216.go#L90) |

### `legacy/ctest_globals225_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_48E480`](legacy/ctest_globals225_test.go#L17) | `a1 unsafe.Pointer` | `*nox_chat_bubble_t` | [`sub_48E480(a1)`](legacy/globals225.go#L72) |
| [`ctest_sub_48E480`](legacy/ctest_globals225_test.go#L17) | `a2 unsafe.Pointer` | `*nox_chat_bubble_t` | [`sub_48E480(a2)`](legacy/globals225.go#L72) |

### `legacy/ctest_globals226_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4872C0`](legacy/ctest_globals226_test.go#L68) | `a1 unsafe.Pointer` | `*nox_audio_channel_t` | [`sub_4872C0(lpMem)`](legacy/globals226.go#L63) |

### `legacy/ctest_globals228_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_readStr_517090`](legacy/ctest_globals228_test.go#L13) | `a1 unsafe.Pointer` | `*FILE` | [`nox_xxx_readStr_517090(a1)`](legacy/globals228.go#L61) |
| [`ctest_sub_51E570`](legacy/ctest_globals228_test.go#L17) | `a1 unsafe.Pointer` | `*FILE` | [`sub_51E570(a1)`](legacy/mapgen_exports.go#L171) |
| [`ctest_nox_xxx_parseString_409470`](legacy/ctest_globals228_test.go#L21) | `a1 unsafe.Pointer` | `*FILE` | [`nox_xxx_parseString_409470(a1)`](legacy/globals228.go#L67) |

### `legacy/ctest_globals231_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_mapGenFreeStr_51F1F0`](legacy/ctest_globals231_test.go#L9) | `a1 unsafe.Pointer` | `*nox_mapgen_itemSet_t` | [`nox_xxx_mapGenFreeStr_51F1F0(lpMem)`](legacy/mapgen_exports.go#L203) |
| [`ctest_sub_4BD3C0`](legacy/ctest_globals231_test.go#L13) | `a1 unsafe.Pointer` | `*nox_audio_sample_cache_t` | [`sub_4BD3C0(lpMem)`](legacy/globals231.go#L41) |

### `legacy/ctest_globals232_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_monsterTestBlockShield_533E70`](legacy/ctest_globals232_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterTestBlockShield_533E70(a1)`](legacy/globals232.go#L189) |

### `legacy/ctest_globals240_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4871C0`](legacy/ctest_globals240_test.go#L21) | `a1 unsafe.Pointer` | `*nox_audio_driver_t` | [`sub_4871C0(a1)`](legacy/globals240.go#L31) |

### `legacy/ctest_globals241_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_474B40`](legacy/ctest_globals241_test.go#L13) | `a1 unsafe.Pointer` | `*nox_drawable` | [`sub_474B40(dr)`](legacy/globals241.go#L31) |

### `legacy/ctest_globals243_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4E39F0_obj_db`](legacy/ctest_globals243_test.go#L21) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4E39F0_obj_db(a1p)`](legacy/globals243.go#L101) |

### `legacy/ctest_globals247_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_thing_blue_rain_draw`](legacy/ctest_globals247_test.go#L29) | `a2 unsafe.Pointer` | `*nox_drawable` | [`nox_thing_blue_rain_draw(dr)`](legacy/globals247.go#L130) |

### `legacy/ctest_globals248_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_mapgenMakeScript_502790`](legacy/ctest_globals248_test.go#L13) | `a1 unsafe.Pointer` | `*FILE` | [`nox_xxx_mapgenMakeScript_502790(a1)`](legacy/globals248.go#L41) |

### `legacy/ctest_globals250_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_41A000`](legacy/ctest_globals250_test.go#L55) | `a2 unsafe.Pointer` | `*nox_savegame_xxx` | [`sub_41A000(sv)`](legacy/globals250.go#L59) |

### `legacy/ctest_globals251_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_parse_thing_pretty_image`](legacy/ctest_globals251_test.go#L13) | `a1 unsafe.Pointer` | `*nox_thing` | [`nox_parse_thing_pretty_image(obj)`](legacy/globals251.go#L31) |
| [`ctest_nox_parse_thing_pretty_image`](legacy/ctest_globals251_test.go#L13) | `a2 unsafe.Pointer` | `*nox_memfile` | [`nox_parse_thing_pretty_image(f)`](legacy/globals251.go#L31) |
| [`ctest_nox_things_static_draw_parse`](legacy/ctest_globals251_test.go#L17) | `a1 unsafe.Pointer` | `*nox_thing` | [`nox_things_static_draw_parse(obj)`](legacy/globals251.go#L55) |
| [`ctest_nox_things_static_draw_parse`](legacy/ctest_globals251_test.go#L17) | `a2 unsafe.Pointer` | `*nox_memfile` | [`nox_things_static_draw_parse(f)`](legacy/globals251.go#L55) |
| [`ctest_sub_44BE90`](legacy/ctest_globals251_test.go#L21) | `a2 unsafe.Pointer` | `*nox_memfile` | [`sub_44BE90(f)`](legacy/globals251.go#L79) |
| [`ctest_nox_xxx_spriteLoadStaticRandomData_44C000`](legacy/ctest_globals251_test.go#L25) | `a2 unsafe.Pointer` | `*nox_memfile` | [`nox_xxx_spriteLoadStaticRandomData_44C000(f)`](legacy/globals251.go#L110) |
| [`ctest_nox_things_animate_draw_parse`](legacy/ctest_globals251_test.go#L29) | `a1 unsafe.Pointer` | `*nox_thing` | [`nox_things_animate_draw_parse(obj)`](legacy/globals251.go#L145) |
| [`ctest_nox_things_animate_draw_parse`](legacy/ctest_globals251_test.go#L29) | `a2 unsafe.Pointer` | `*nox_memfile` | [`nox_things_animate_draw_parse(f)`](legacy/globals251.go#L145) |

### `legacy/ctest_globals254_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_thing_read_FLOR_411540`](legacy/ctest_globals254_test.go#L13) | `a1 unsafe.Pointer` | `*nox_memfile` | [`nox_thing_read_FLOR_411540(f)`](legacy/globals254.go#L27) |
| [`ctest_nox_thing_read_floor_485B30`](legacy/ctest_globals254_test.go#L17) | `a1 unsafe.Pointer` | `*nox_memfile` | [`nox_thing_read_floor_485B30(f)`](legacy/globals254.go#L83) |
| [`ctest_nox_thing_read_edge_485D40`](legacy/ctest_globals254_test.go#L21) | `a1 unsafe.Pointer` | `*nox_memfile` | [`nox_thing_read_edge_485D40(f)`](legacy/globals254.go#L132) |
| [`ctest_nox_things_cond_animate_draw_parse`](legacy/ctest_globals254_test.go#L25) | `a1 unsafe.Pointer` | `*nox_thing` | [`nox_things_cond_animate_draw_parse(obj)`](legacy/globals254.go#L188) |
| [`ctest_nox_things_cond_animate_draw_parse`](legacy/ctest_globals254_test.go#L25) | `a2 unsafe.Pointer` | `*nox_memfile` | [`nox_things_cond_animate_draw_parse(f)`](legacy/globals254.go#L188) |
| [`ctest_nox_xxx_loadVectorAnimated_44BC50`](legacy/ctest_globals254_test.go#L29) | `a2 unsafe.Pointer` | `*nox_memfile` | [`nox_xxx_loadVectorAnimated_44BC50(f)`](legacy/globals254.go#L231) |

### `legacy/ctest_globals256_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_48E6A0`](legacy/ctest_globals256_test.go#L117) | `a2 unsafe.Pointer` | `*nox_chat_bubble_t` | [`sub_48E6A0(a2)`](legacy/globals256.go#L180) |
| [`ctest_sub_48E6A0`](legacy/ctest_globals256_test.go#L117) | `a3 unsafe.Pointer` | `*nox_chat_bubble_t` | [`sub_48E6A0(a3)`](legacy/globals256.go#L180) |

### `legacy/ctest_globals257_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_524090`](legacy/ctest_globals257_test.go#L21) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_524090(a1)`](legacy/mapgen_exports.go#L548) |

### `legacy/ctest_globals259_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_mobAction_50A910`](legacy/ctest_globals259_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_mobAction_50A910(a1p)`](legacy/globals259.go#L143) |

### `legacy/ctest_globals260_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_unitRaise_4E46F0`](legacy/ctest_globals260_test.go#L69) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitRaise_4E46F0(obj)`](legacy/globals260.go#L104) |
| [`ctest_nox_xxx_map_57B850`](legacy/ctest_globals260_test.go#L89) | `a1 unsafe.Pointer` | `*float2` | [`nox_xxx_map_57B850(a1)`](legacy/globals260.go#L167) |
| [`ctest_nox_xxx_map_57B850`](legacy/ctest_globals260_test.go#L89) | `a3 unsafe.Pointer` | `*float2` | [`nox_xxx_map_57B850(a3)`](legacy/globals260.go#L167) |

### `legacy/ctest_globals261_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_mapGenFixCoords_4D3D90`](legacy/ctest_globals261_test.go#L13) | `a1 unsafe.Pointer` | `*float2` | [`nox_xxx_mapGenFixCoords_4D3D90(a1)`](legacy/mapgen_exports.go#L28) |
| [`ctest_nox_xxx_mapGenFixCoords_4D3D90`](legacy/ctest_globals261_test.go#L13) | `a2 unsafe.Pointer` | `*float2` | [`nox_xxx_mapGenFixCoords_4D3D90(a2)`](legacy/mapgen_exports.go#L28) |
| [`ctest_sub_4D3E30`](legacy/ctest_globals261_test.go#L17) | `a1 unsafe.Pointer` | `*float2` | [`sub_4D3E30(a1)`](legacy/globals261.go#L19) |
| [`ctest_sub_4D3E30`](legacy/ctest_globals261_test.go#L17) | `a2 unsafe.Pointer` | `*float2` | [`sub_4D3E30(a2)`](legacy/globals261.go#L19) |
| [`ctest_nox_xxx_netSendSimpleObject2_4DF360`](legacy/ctest_globals261_test.go#L29) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netSendSimpleObject2_4DF360(a2p)`](legacy/globals261.go#L74) |
| [`ctest_nox_xxx_calcDistance_4E6C00`](legacy/ctest_globals261_test.go#L77) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_calcDistance_4E6C00(a1p)`](legacy/globals261.go#L270) |
| [`ctest_nox_xxx_calcDistance_4E6C00`](legacy/ctest_globals261_test.go#L77) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_calcDistance_4E6C00(a2p)`](legacy/globals261.go#L270) |
| [`ctest_nox_xxx_objectUnkUpdateCoords_4E7290`](legacy/ctest_globals261_test.go#L81) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_objectUnkUpdateCoords_4E7290(a1p)`](legacy/globals261.go#L306) |

### `legacy/ctest_globals262_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_tileNFromPoint_411160`](legacy/ctest_globals262_test.go#L29) | `a1 unsafe.Pointer` | `*float2` | [`nox_xxx_tileNFromPoint_411160(a1)`](legacy/globals262.go#L35) |
| [`ctest_nox_xxx_mapTileAllowTeleport_411A90`](legacy/ctest_globals262_test.go#L33) | `a1 unsafe.Pointer` | `*float2` | [`nox_xxx_mapTileAllowTeleport_411A90(a1)`](legacy/globals262.go#L91) |
| [`ctest_sub_4E6CE0`](legacy/ctest_globals262_test.go#L61) | `a1 unsafe.Pointer` | `*float2` | [`sub_4E6CE0(a1)`](legacy/globals262.go#L236) |
| [`ctest_sub_4E6CE0`](legacy/ctest_globals262_test.go#L61) | `a2 unsafe.Pointer` | `*float2` | [`sub_4E6CE0(a2)`](legacy/globals262.go#L236) |
| [`ctest_nox_server_testTwoPointsAndDirection_4E6E50`](legacy/ctest_globals262_test.go#L65) | `a1 unsafe.Pointer` | `*float2` | [`nox_server_testTwoPointsAndDirection_4E6E50(a1)`](legacy/globals262.go#L287) |
| [`ctest_nox_server_testTwoPointsAndDirection_4E6E50`](legacy/ctest_globals262_test.go#L65) | `a3 unsafe.Pointer` | `*float2` | [`nox_server_testTwoPointsAndDirection_4E6E50(a3)`](legacy/globals262.go#L287) |

### `legacy/ctest_globals263_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_unitFreeze_4E79C0`](legacy/ctest_globals263_test.go#L62) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitFreeze_4E79C0(obj)`](legacy/globals263.go#L71) |
| [`ctest_nox_xxx_collideWallReflectSpark_4EA200`](legacy/ctest_globals263_test.go#L90) | `a3 unsafe.Pointer` | `*float2` | [`nox_xxx_collideWallReflectSpark_4EA200(a3)`](legacy/globals263.go#L211) |
| [`ctest_sub_4FEA70`](legacy/ctest_globals263_test.go#L118) | `a2 unsafe.Pointer` | `*float2` | [`sub_4FEA70(a2)`](legacy/globals263.go#L413) |
| [`ctest_sub_57C790`](legacy/ctest_globals263_test.go#L122) | `a1 unsafe.Pointer` | `*float4` | [`sub_57C790(a1)`](legacy/globals263.go#L429) |
| [`ctest_sub_57C790`](legacy/ctest_globals263_test.go#L122) | `a2 unsafe.Pointer` | `*float2` | [`sub_57C790(a2)`](legacy/globals263.go#L429) |
| [`ctest_sub_57C790`](legacy/ctest_globals263_test.go#L122) | `a3 unsafe.Pointer` | `*float2` | [`sub_57C790(a3)`](legacy/globals263.go#L429) |
| [`ctest_nox_xxx_mathPointOnTheLine_57C8A0`](legacy/ctest_globals263_test.go#L126) | `a1 unsafe.Pointer` | `*float4` | [`nox_xxx_mathPointOnTheLine_57C8A0(a1)`](legacy/globals263.go#L482) |
| [`ctest_nox_xxx_mathPointOnTheLine_57C8A0`](legacy/ctest_globals263_test.go#L126) | `a2 unsafe.Pointer` | `*float2` | [`nox_xxx_mathPointOnTheLine_57C8A0(a2)`](legacy/globals263.go#L482) |
| [`ctest_nox_xxx_mathPointOnTheLine_57C8A0`](legacy/ctest_globals263_test.go#L126) | `a3 unsafe.Pointer` | `*float2` | [`nox_xxx_mathPointOnTheLine_57C8A0(a3)`](legacy/globals263.go#L482) |

### `legacy/ctest_globals264_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_spell_4FE680`](legacy/ctest_globals264_test.go#L42) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_spell_4FE680(a1p)`](legacy/globals264.go#L44) |
| [`ctest_nox_xxx_utilNormalizeVector_509F20`](legacy/ctest_globals264_test.go#L70) | `a1 unsafe.Pointer` | `*float2` | [`nox_xxx_utilNormalizeVector_509F20(a1)`](legacy/globals264.go#L170) |
| [`ctest_nox_xxx_updateNPCAnimData_50A850`](legacy/ctest_globals264_test.go#L74) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_updateNPCAnimData_50A850(a1p)`](legacy/globals264.go#L178) |
| [`ctest_nox_xxx_monsterLookAt_5125A0`](legacy/ctest_globals264_test.go#L94) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterLookAt_5125A0(obj)`](legacy/globals264.go#L301) |
| [`ctest_sub_51B810`](legacy/ctest_globals264_test.go#L106) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_51B810(a1p)`](legacy/globals264.go#L375) |
| [`ctest_nox_xxx_mapGenRoundFloatToPtr_520DF0`](legacy/ctest_globals264_test.go#L110) | `a1 unsafe.Pointer` | `*float2` | [`nox_xxx_mapGenRoundFloatToPtr_520DF0(a1)`](legacy/mapgen_exports.go#L288) |
| [`ctest_nox_xxx_mapGenUpdateRoomRect_521850`](legacy/ctest_globals264_test.go#L114) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_mapGenUpdateRoomRect_521850(a1)`](legacy/mapgen_exports.go#L350) |

### `legacy/ctest_globals265_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_mapGenSetRoomPos_521880`](legacy/ctest_globals265_test.go#L11) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_mapGenSetRoomPos_521880(a1)`](legacy/mapgen_exports.go#L354) |
| [`ctest_nox_xxx_mapGenSetRoomPos_521880`](legacy/ctest_globals265_test.go#L11) | `a2 unsafe.Pointer` | `*float2` | [`nox_xxx_mapGenSetRoomPos_521880(a2)`](legacy/mapgen_exports.go#L354) |
| [`ctest_sub_521B00`](legacy/ctest_globals265_test.go#L15) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521B00(a1)`](legacy/mapgen_exports.go#L391) |
| [`ctest_sub_521B00`](legacy/ctest_globals265_test.go#L15) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521B00(a2)`](legacy/mapgen_exports.go#L391) |
| [`ctest_sub_521B30`](legacy/ctest_globals265_test.go#L19) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521B30(a1)`](legacy/mapgen_exports.go#L395) |
| [`ctest_sub_521B30`](legacy/ctest_globals265_test.go#L19) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521B30(a2)`](legacy/mapgen_exports.go#L395) |
| [`ctest_sub_521B60`](legacy/ctest_globals265_test.go#L23) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521B60(a1)`](legacy/mapgen_exports.go#L399) |
| [`ctest_sub_521B60`](legacy/ctest_globals265_test.go#L23) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521B60(a2)`](legacy/mapgen_exports.go#L399) |
| [`ctest_sub_521B90`](legacy/ctest_globals265_test.go#L27) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521B90(a1)`](legacy/mapgen_exports.go#L403) |
| [`ctest_sub_521B90`](legacy/ctest_globals265_test.go#L27) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521B90(a2)`](legacy/mapgen_exports.go#L403) |
| [`ctest_sub_523C30`](legacy/ctest_globals265_test.go#L39) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_523C30(a1)`](legacy/mapgen_exports.go#L524) |
| [`ctest_sub_523CB0`](legacy/ctest_globals265_test.go#L43) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_523CB0(a1)`](legacy/mapgen_exports.go#L528) |
| [`ctest_sub_524070`](legacy/ctest_globals265_test.go#L47) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_524070(a2)`](legacy/mapgen_exports.go#L544) |
| [`ctest_sub_526260`](legacy/ctest_globals265_test.go#L51) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_526260(a1)`](legacy/mapgen_exports.go#L683) |
| [`ctest_sub_534120`](legacy/ctest_globals265_test.go#L75) | `a2 unsafe.Pointer` | `*float2` | [`sub_534120(a2)`](legacy/globals265.go#L102) |
| [`ctest_nox_xxx_monsterCanAttackAtWill_534390`](legacy/ctest_globals265_test.go#L83) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterCanAttackAtWill_534390(a1)`](legacy/globals265.go#L115) |
| [`ctest_nox_xxx_mobCastRandomRecoil_541490`](legacy/ctest_globals265_test.go#L95) | `a3 unsafe.Pointer` | `*float2` | [`nox_xxx_mobCastRandomRecoil_541490(a3)`](legacy/globals265.go#L134) |

### `legacy/ctest_globals266_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_findObjectAtCursor_54AF40`](legacy/ctest_globals266_test.go#L65) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_findObjectAtCursor_54AF40(a1p)`](legacy/globals266.go#L169) |
| [`ctest_sub_54E810`](legacy/ctest_globals266_test.go#L73) | `a2 unsafe.Pointer` | `*float2` | [`sub_54E810(a2)`](legacy/globals266.go#L188) |
| [`ctest_sub_5502F0`](legacy/ctest_globals266_test.go#L89) | `a1 unsafe.Pointer` | `*float2` | [`sub_5502F0(a1)`](legacy/globals266.go#L250) |
| [`ctest_sub_5502F0`](legacy/ctest_globals266_test.go#L89) | `a6 unsafe.Pointer` | `*float2` | [`sub_5502F0(a6)`](legacy/globals266.go#L250) |
| [`ctest_sub_5502F0`](legacy/ctest_globals266_test.go#L89) | `a7 unsafe.Pointer` | `*float2` | [`sub_5502F0(a7)`](legacy/globals266.go#L250) |
| [`ctest_sub_551780`](legacy/ctest_globals266_test.go#L93) | `a1 unsafe.Pointer` | `*float4` | [`sub_551780(a1)`](legacy/globals266.go#L269) |
| [`ctest_sub_551780`](legacy/ctest_globals266_test.go#L93) | `a5 unsafe.Pointer` | `*float2` | [`sub_551780(a5)`](legacy/globals266.go#L269) |
| [`ctest_sub_551870`](legacy/ctest_globals266_test.go#L97) | `a1 unsafe.Pointer` | `*float4` | [`sub_551870(a1)`](legacy/globals266.go#L294) |
| [`ctest_sub_551870`](legacy/ctest_globals266_test.go#L97) | `a5 unsafe.Pointer` | `*float2` | [`sub_551870(a5)`](legacy/globals266.go#L294) |
| [`ctest_sub_551A90`](legacy/ctest_globals266_test.go#L101) | `a1 unsafe.Pointer` | `*float2` | [`sub_551A90(a1)`](legacy/globals266.go#L319) |
| [`ctest_sub_551A90`](legacy/ctest_globals266_test.go#L101) | `a2 unsafe.Pointer` | `*float4` | [`sub_551A90(a2)`](legacy/globals266.go#L319) |

### `legacy/ctest_globals267_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_unitAdjustHP_4EE460`](legacy/ctest_globals267_test.go#L15) | `unit unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitAdjustHP_4EE460(unitp)`](legacy/globals267.go#L18) |
| [`ctest_nox_xxx_spellBuffOff_4FF5B0`](legacy/ctest_globals267_test.go#L23) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_spellBuffOff_4FF5B0(a1p)`](legacy/globals267.go#L57) |
| [`ctest_nox_xxx_updateUnitBuffs_4FF620`](legacy/ctest_globals267_test.go#L27) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_updateUnitBuffs_4FF620(a1p)`](legacy/globals267.go#L76) |
| [`ctest_nox_xxx_monsterMimicCheckMorph_534950`](legacy/ctest_globals267_test.go#L39) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterMimicCheckMorph_534950(a1p)`](legacy/globals267.go#L136) |
| [`ctest_nox_xxx_traceRay_5374B0`](legacy/ctest_globals267_test.go#L55) | `a1 unsafe.Pointer` | `*float4` | [`nox_xxx_traceRay_5374B0(a1)`](legacy/globals267.go#L252) |

### `legacy/ctest_globals268_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_tileSubtile_544310`](legacy/ctest_globals268_test.go#L91) | `a1 *float32` | `*float2` | [`nox_xxx_tileSubtile_544310(a1)`](legacy/globals268.go#L487) |

### `legacy/ctest_globals269_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_547DB0`](legacy/ctest_globals269_test.go#L43) | `a2 unsafe.Pointer` | `*float2` | [`sub_547DB0(a2)`](legacy/globals269.go#L336) |
| [`ctest_nox_xxx_collSysAddCollision_548630`](legacy/ctest_globals269_test.go#L47) | `a3 unsafe.Pointer` | `*float2` | [`nox_xxx_collSysAddCollision_548630(a3)`](legacy/globals269.go#L369) |
| [`ctest_nox_xxx_monsterLoadStrikeFn_549040`](legacy/ctest_globals269_test.go#L59) | `a1 unsafe.Pointer` | `*nox_monsterDef_t` | [`nox_xxx_monsterLoadStrikeFn_549040(a1)`](legacy/globals269.go#L513) |
| [`ctest_nox_xxx_monsterLoadDieFn_5490E0`](legacy/ctest_globals269_test.go#L63) | `a1 unsafe.Pointer` | `*nox_monsterDef_t` | [`nox_xxx_monsterLoadDieFn_5490E0(a1)`](legacy/globals269.go#L522) |
| [`ctest_nox_xxx_monsterLoadDeadFn_549180`](legacy/ctest_globals269_test.go#L67) | `a1 unsafe.Pointer` | `*nox_monsterDef_t` | [`nox_xxx_monsterLoadDeadFn_549180(a1)`](legacy/globals269.go#L531) |

### `legacy/ctest_globals270_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_monsterAutoSpells_54C0C0`](legacy/ctest_globals270_test.go#L73) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterAutoSpells_54C0C0(a1p)`](legacy/globals270.go#L359) |
| [`ctest_sub_550380`](legacy/ctest_globals270_test.go#L137) | `a3 unsafe.Pointer` | `*float2` | [`sub_550380(a3)`](legacy/globals270.go#L949) |

### `legacy/ctest_globals271_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_monsterMainAIFn_547210`](legacy/ctest_globals271_test.go#L21) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterMainAIFn_547210(a1p)`](legacy/globals271.go#L147) |
| [`ctest_sub_548100`](legacy/ctest_globals271_test.go#L29) | `a1 unsafe.Pointer` | `*int2` | [`sub_548100(a1)`](legacy/globals271.go#L394) |
| [`ctest_sub_54B810`](legacy/ctest_globals271_test.go#L41) | `a4 unsafe.Pointer` | `*int2` | [`sub_54B810(a4)`](legacy/mapgen_exports.go#L800) |

### `legacy/ctest_globals272_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_mobGeneratorPick_54EBA0`](legacy/ctest_globals272_test.go#L13) | `a2 unsafe.Pointer` | `*float2` | [`nox_xxx_mobGeneratorPick_54EBA0(a2)`](legacy/globals272.go#L132) |
| [`ctest_nox_xxx_mgenSetCreaturePos_54ED50`](legacy/ctest_globals272_test.go#L17) | `a2 unsafe.Pointer` | `*float2` | [`nox_xxx_mgenSetCreaturePos_54ED50(a2)`](legacy/globals272.go#L183) |
| [`ctest_sub_54FFC0`](legacy/ctest_globals272_test.go#L25) | `a1 unsafe.Pointer` | `*int2` | [`sub_54FFC0(a1)`](legacy/globals272.go#L345) |
| [`ctest_sub_550580`](legacy/ctest_globals272_test.go#L29) | `a1 unsafe.Pointer` | `*int2` | [`sub_550580(a1)`](legacy/globals272.go#L421) |
| [`ctest_sub_551960`](legacy/ctest_globals272_test.go#L45) | `a1 unsafe.Pointer` | `*float4` | [`sub_551960(a1)`](legacy/globals272.go#L770) |
| [`ctest_sub_551960`](legacy/ctest_globals272_test.go#L45) | `a2 unsafe.Pointer` | `*float4` | [`sub_551960(a2)`](legacy/globals272.go#L770) |
| [`ctest_sub_551960`](legacy/ctest_globals272_test.go#L45) | `a3 unsafe.Pointer` | `*float4` | [`sub_551960(a3)`](legacy/globals272.go#L770) |
| [`ctest_sub_551960`](legacy/ctest_globals272_test.go#L45) | `a4 unsafe.Pointer` | `*float2` | [`sub_551960(a4)`](legacy/globals272.go#L770) |

### `legacy/ctest_globals273_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_57F1D0`](legacy/ctest_globals273_test.go#L53) | `a1 unsafe.Pointer` | `*float2` | [`sub_57F1D0(a1)`](legacy/globals273.go#L172) |
| [`ctest_sub_57F2A0`](legacy/ctest_globals273_test.go#L57) | `a1 unsafe.Pointer` | `*float2` | [`sub_57F2A0(a1)`](legacy/globals273.go#L198) |

### `legacy/ctest_globals274_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_list_items_ptr`](legacy/ctest_globals274_test.go#L26) | `head unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_getFirstSafe_425890(list)`](legacy/lists.go#L29) |
| [`ctest_sub_57CDB0`](legacy/ctest_globals274_test.go#L86) | `a1 unsafe.Pointer` | `*int2` | [`sub_57CDB0(a1)`](legacy/globals274.go#L507) |
| [`ctest_sub_57CDB0`](legacy/ctest_globals274_test.go#L86) | `a3 unsafe.Pointer` | `*float2` | [`sub_57CDB0(a3)`](legacy/globals274.go#L507) |

### `legacy/ctest_globals275_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_thing_base_draw`](legacy/ctest_globals275_test.go#L5) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_base_draw(dr)`](legacy/globals275.go#L12) |
| [`ctest_nox_thing_armor_draw`](legacy/ctest_globals275_test.go#L9) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_armor_draw(dr)`](legacy/globals275.go#L17) |
| [`ctest_nox_thing_armor_animate_draw`](legacy/ctest_globals275_test.go#L13) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_armor_animate_draw(dr)`](legacy/globals275.go#L22) |
| [`ctest_nox_thing_slave_draw`](legacy/ctest_globals275_test.go#L17) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_slave_draw(dr)`](legacy/globals275.go#L27) |
| [`ctest_nox_things_slave_draw_parse`](legacy/ctest_globals275_test.go#L21) | `obj unsafe.Pointer` | `*nox_thing` | [`nox_things_slave_draw_parse(obj)`](legacy/globals275.go#L34) |
| [`ctest_nox_things_slave_draw_parse`](legacy/ctest_globals275_test.go#L21) | `f unsafe.Pointer` | `*nox_memfile` | [`nox_things_slave_draw_parse(f)`](legacy/globals275.go#L34) |
| [`ctest_nox_thing_static_draw`](legacy/ctest_globals275_test.go#L25) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_static_draw(dr)`](legacy/globals275.go#L42) |
| [`ctest_nox_thing_static_random_draw`](legacy/ctest_globals275_test.go#L29) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_static_random_draw(dr)`](legacy/globals275.go#L50) |
| [`ctest_nox_things_static_random_draw_parse`](legacy/ctest_globals275_test.go#L33) | `obj unsafe.Pointer` | `*nox_thing` | [`nox_things_static_random_draw_parse(obj)`](legacy/globals275.go#L57) |
| [`ctest_nox_things_static_random_draw_parse`](legacy/ctest_globals275_test.go#L33) | `f unsafe.Pointer` | `*nox_memfile` | [`nox_things_static_random_draw_parse(f)`](legacy/globals275.go#L57) |
| [`ctest_nox_thing_falling_sparks_draw_4B7740`](legacy/ctest_globals275_test.go#L37) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_falling_sparks_draw_4B7740(dr)`](legacy/globals275.go#L63) |
| [`ctest_nox_thing_levelup_draw`](legacy/ctest_globals275_test.go#L41) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_levelup_draw(dr)`](legacy/globals275.go#L82) |
| [`ctest_nox_thing_oblivion_up_draw`](legacy/ctest_globals275_test.go#L45) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_oblivion_up_draw(dr)`](legacy/globals275.go#L93) |
| [`ctest_nox_thing_flag_draw`](legacy/ctest_globals275_test.go#L49) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_flag_draw(dr)`](legacy/globals275.go#L104) |
| [`ctest_nox_thing_trigger_draw`](legacy/ctest_globals275_test.go#L53) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_trigger_draw(dr)`](legacy/globals275.go#L126) |
| [`ctest_nox_xxx_clientPickup_46C140`](legacy/ctest_globals275_test.go#L65) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_xxx_clientPickup_46C140(a1p)`](legacy/globals275.go#L198) |

### `legacy/ctest_globals276_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_thing_weapon_draw`](legacy/ctest_globals276_test.go#L17) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_weapon_draw(dr)`](legacy/globals276.go#L13) |
| [`ctest_nox_thing_weapon_animate_draw`](legacy/ctest_globals276_test.go#L21) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_weapon_animate_draw(dr)`](legacy/globals276.go#L18) |
| [`ctest_nox_thing_spherical_shield_draw`](legacy/ctest_globals276_test.go#L25) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_spherical_shield_draw(dr)`](legacy/globals276.go#L23) |
| [`ctest_nox_thing_glyph_draw`](legacy/ctest_globals276_test.go#L29) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_glyph_draw(dr)`](legacy/globals276.go#L42) |
| [`ctest_nox_thing_cond_animate_draw`](legacy/ctest_globals276_test.go#L33) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_cond_animate_draw(dr)`](legacy/globals276.go#L72) |
| [`ctest_nox_xxx_netSendChat_528AC0`](legacy/ctest_globals276_test.go#L41) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netSendChat_528AC0(a1p)`](legacy/globals276.go#L129) |
| [`ctest_nox_thing_maiden_draw`](legacy/ctest_globals276_test.go#L49) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_maiden_draw(dr)`](legacy/globals276.go#L200) |
| [`ctest_nox_thing_boulder_draw`](legacy/ctest_globals276_test.go#L53) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_boulder_draw(dr)`](legacy/globals276.go#L225) |
| [`ctest_nox_thing_arrow_draw`](legacy/ctest_globals276_test.go#L57) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_arrow_draw(dr)`](legacy/globals276.go#L298) |
| [`ctest_nox_thing_weak_arrow_draw`](legacy/ctest_globals276_test.go#L61) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_weak_arrow_draw(dr)`](legacy/globals276.go#L302) |
| [`ctest_nox_client_screenParticleDraw_489700`](legacy/ctest_globals276_test.go#L65) | `p unsafe.Pointer` | `*nox_screenParticle` | [`nox_client_screenParticleDraw_489700(p)`](legacy/globals276.go#L306) |

### `legacy/ctest_globals277_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_thing_undead_killer_draw`](legacy/ctest_globals277_test.go#L21) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_undead_killer_draw(dr)`](legacy/globals277.go#L73) |
| [`ctest_nox_thing_pressure_plate_draw`](legacy/ctest_globals277_test.go#L33) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_pressure_plate_draw(dr)`](legacy/globals277.go#L224) |
| [`ctest_nox_thing_harpoon_draw`](legacy/ctest_globals277_test.go#L41) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_harpoon_draw(dr)`](legacy/globals277.go#L332) |
| [`ctest_nox_thing_harpoon_rope_draw`](legacy/ctest_globals277_test.go#L45) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_harpoon_rope_draw(dr)`](legacy/globals277.go#L336) |
| [`ctest_nox_thing_vortex_draw`](legacy/ctest_globals277_test.go#L69) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_vortex_draw(dr)`](legacy/globals277.go#L638) |
| [`ctest_nox_thing_summon_effect_draw`](legacy/ctest_globals277_test.go#L73) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_summon_effect_draw(dr)`](legacy/globals277.go#L708) |

### `legacy/ctest_globals278_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_thing_door_draw`](legacy/ctest_globals278_test.go#L5) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_door_draw(dr)`](legacy/globals278.go#L16) |
| [`ctest_nox_thing_monster_gen_draw`](legacy/ctest_globals278_test.go#L9) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_monster_gen_draw(dr)`](legacy/globals278.go#L84) |
| [`ctest_nox_thing_bubble_draw`](legacy/ctest_globals278_test.go#L13) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_bubble_draw(dr)`](legacy/globals278.go#L161) |
| [`ctest_nox_thing_animate_draw`](legacy/ctest_globals278_test.go#L73) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_animate_draw(dr)`](legacy/globals278.go#L872) |

### `legacy/ctest_globals279_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_499950`](legacy/ctest_globals279_test.go#L5) | `a2 unsafe.Pointer` | `*int2` | [`sub_499950(a2)`](legacy/globals279.go#L19) |
| [`ctest_sub_499950`](legacy/ctest_globals279_test.go#L5) | `a3 unsafe.Pointer` | `*int2` | [`sub_499950(a3)`](legacy/globals279.go#L19) |
| [`ctest_nox_xxx_makeLightningParticles_4999D0`](legacy/ctest_globals279_test.go#L9) | `a2 unsafe.Pointer` | `*int2` | [`nox_xxx_makeLightningParticles_4999D0(a2)`](legacy/globals279.go#L36) |
| [`ctest_nox_xxx_makeLightningParticles_4999D0`](legacy/ctest_globals279_test.go#L9) | `a3 unsafe.Pointer` | `*int2` | [`nox_xxx_makeLightningParticles_4999D0(a3)`](legacy/globals279.go#L36) |
| [`ctest_sub_49A150`](legacy/ctest_globals279_test.go#L13) | `a1 unsafe.Pointer` | `*int2` | [`sub_49A150(a1)`](legacy/globals279.go#L71) |
| [`ctest_nox_xxx_spellGrantToPlayer_4FB550`](legacy/ctest_globals279_test.go#L21) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_spellGrantToPlayer_4FB550(a1p)`](legacy/globals279.go#L116) |
| [`ctest_nox_gui_newScrollListBox_4A4310`](legacy/ctest_globals279_test.go#L57) | `a1 unsafe.Pointer` | `*nox_window` | [`nox_gui_newScrollListBox_4A4310(a1p)`](legacy/globals279.go#L713) |
| [`ctest_nox_gui_newScrollListBox_4A4310`](legacy/ctest_globals279_test.go#L57) | `opts unsafe.Pointer` | `*nox_scrollListBox_data` | [`nox_gui_newScrollListBox_4A4310(opts)`](legacy/globals279.go#L713) |

### `legacy/ctest_globals280_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_mix_MouseKeyboardWeaponRoll`](legacy/ctest_globals280_test.go#L17) | `p unsafe.Pointer` | `*nox_object_t` | [`mix_MouseKeyboardWeaponRoll(playerObjP)`](legacy/globals280.go#L84) |
| [`ctest_nox_thing_magic_draw`](legacy/ctest_globals280_test.go#L25) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_magic_draw(dr)`](legacy/globals280.go#L161) |
| [`ctest_nox_thing_magic_missle_draw`](legacy/ctest_globals280_test.go#L29) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_magic_missle_draw(dr)`](legacy/globals280.go#L188) |
| [`ctest_nox_thing_magic_missle_tail_link_draw`](legacy/ctest_globals280_test.go#L33) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_magic_missle_tail_link_draw(dr)`](legacy/globals280.go#L215) |
| [`ctest_nox_thing_magic_tail_link_draw`](legacy/ctest_globals280_test.go#L37) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_magic_tail_link_draw(dr)`](legacy/globals280.go#L245) |
| [`ctest_nox_xxx_playerCanCarryItem_513B00`](legacy/ctest_globals280_test.go#L41) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerCanCarryItem_513B00(a1p)`](legacy/globals280.go#L279) |
| [`ctest_nox_xxx_playerCanCarryItem_513B00`](legacy/ctest_globals280_test.go#L41) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerCanCarryItem_513B00(a2p)`](legacy/globals280.go#L279) |
| [`ctest_nox_server_gotoHome`](legacy/ctest_globals280_test.go#L45) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_server_gotoHome(obj)`](legacy/globals280.go#L323) |

### `legacy/ctest_globals281_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_parse_thing_light_dir`](legacy/ctest_globals281_test.go#L11) | `obj unsafe.Pointer` | `*nox_thing` | [`nox_parse_thing_light_dir(obj)`](legacy/globals281.go#L29) |
| [`ctest_nox_parse_thing_light_dir`](legacy/ctest_globals281_test.go#L11) | `f unsafe.Pointer` | `*nox_memfile` | [`nox_parse_thing_light_dir(f)`](legacy/globals281.go#L29) |
| [`ctest_nox_parse_thing_light_penumbra`](legacy/ctest_globals281_test.go#L15) | `obj unsafe.Pointer` | `*nox_thing` | [`nox_parse_thing_light_penumbra(obj)`](legacy/globals281.go#L44) |
| [`ctest_nox_parse_thing_light_penumbra`](legacy/ctest_globals281_test.go#L15) | `f unsafe.Pointer` | `*nox_memfile` | [`nox_parse_thing_light_penumbra(f)`](legacy/globals281.go#L44) |
| [`ctest_nox_parse_thing_client_update`](legacy/ctest_globals281_test.go#L19) | `obj unsafe.Pointer` | `*nox_thing` | [`nox_parse_thing_client_update(obj)`](legacy/globals281.go#L58) |
| [`ctest_nox_parse_thing_client_update`](legacy/ctest_globals281_test.go#L19) | `f unsafe.Pointer` | `*nox_memfile` | [`nox_parse_thing_client_update(f)`](legacy/globals281.go#L58) |
| [`ctest_sub_478B10`](legacy/ctest_globals281_test.go#L43) | `a1 unsafe.Pointer` | `*int2` | [`sub_478B10(a1)`](legacy/globals281.go#L221) |
| [`ctest_nox_xxx_wndSummonCreateList_4C2560`](legacy/ctest_globals281_test.go#L63) | `a1 unsafe.Pointer` | `*int2` | [`nox_xxx_wndSummonCreateList_4C2560(a1)`](legacy/globals281.go#L382) |
| [`ctest_nox_thing_plasma_draw`](legacy/ctest_globals281_test.go#L79) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_plasma_draw(dr)`](legacy/globals281.go#L629) |

### `legacy/ctest_globals282_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_clientAskInfoMb_4BF050`](legacy/ctest_globals282_test.go#L23) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_xxx_clientAskInfoMb_4BF050(a1p)`](legacy/globals282.go#L439) |
| [`ctest_sub_4B6770`](legacy/ctest_globals282_test.go#L27) | `dr unsafe.Pointer` | `*nox_drawable` | [`sub_4B6770(dr)`](legacy/globals282.go#L669) |
| [`ctest_nox_thing_magic_sparkle_draw`](legacy/ctest_globals282_test.go#L30) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_magic_sparkle_draw(dr)`](legacy/globals282.go#L701) |
| [`ctest_nox_thing_pixie_draw`](legacy/ctest_globals282_test.go#L33) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_pixie_draw(dr)`](legacy/globals282.go#L708) |
| [`ctest_nox_thing_pixie_dust_draw`](legacy/ctest_globals282_test.go#L36) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_pixie_dust_draw(dr)`](legacy/globals282.go#L744) |
| [`ctest_nox_thing_blue_rain_spark_draw`](legacy/ctest_globals282_test.go#L39) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_blue_rain_spark_draw(dr)`](legacy/globals282.go#L751) |
| [`ctest_nox_thing_rain_orb_draw`](legacy/ctest_globals282_test.go#L42) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_rain_orb_draw(dr)`](legacy/globals282.go#L785) |
| [`ctest_nox_thing_red_spark_draw`](legacy/ctest_globals282_test.go#L45) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_red_spark_draw(dr)`](legacy/globals282.go#L853) |
| [`ctest_nox_thing_blue_spark_draw`](legacy/ctest_globals282_test.go#L48) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_blue_spark_draw(dr)`](legacy/globals282.go#L857) |
| [`ctest_nox_thing_cyan_spark_draw`](legacy/ctest_globals282_test.go#L51) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_cyan_spark_draw(dr)`](legacy/globals282.go#L861) |
| [`ctest_nox_thing_green_spark_draw`](legacy/ctest_globals282_test.go#L54) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_green_spark_draw(dr)`](legacy/globals282.go#L865) |
| [`ctest_nox_thing_yellow_spark_draw`](legacy/ctest_globals282_test.go#L57) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_yellow_spark_draw(dr)`](legacy/globals282.go#L869) |
| [`ctest_nox_thing_violet_spark_draw`](legacy/ctest_globals282_test.go#L60) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_violet_spark_draw(dr)`](legacy/globals282.go#L873) |
| [`ctest_nox_thing_death_ball_spark_draw`](legacy/ctest_globals282_test.go#L63) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_death_ball_spark_draw(dr)`](legacy/globals282.go#L877) |
| [`ctest_nox_thing_white_spark_draw`](legacy/ctest_globals282_test.go#L66) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_white_spark_draw(dr)`](legacy/globals282.go#L881) |
| [`ctest_nox_thing_glow_orb_draw`](legacy/ctest_globals282_test.go#L69) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_glow_orb_draw(dr)`](legacy/globals282.go#L885) |
| [`ctest_nox_thing_glow_orb_move_draw`](legacy/ctest_globals282_test.go#L72) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_glow_orb_move_draw(dr)`](legacy/globals282.go#L889) |

### `legacy/ctest_globals284_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch`](legacy/ctest_globals284_test.go#L85) | `v8p unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(v8p)`](legacy/globals284.go#L252) |
| [`ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch`](legacy/ctest_globals284_test.go#L85) | `unitp unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(unitp)`](legacy/globals284.go#L252) |
| [`ctest_nox_xxx_lightningProc2_4BAE60`](legacy/ctest_globals284_test.go#L112) | `a1 unsafe.Pointer` | `*int2` | [`nox_xxx_lightningProc2_4BAE60(a1)`](legacy/globals284.go#L1155) |
| [`ctest_nox_xxx_lightningProc2_4BAE60`](legacy/ctest_globals284_test.go#L112) | `a2 unsafe.Pointer` | `*int2` | [`nox_xxx_lightningProc2_4BAE60(a2)`](legacy/globals284.go#L1155) |
| [`ctest_nox_thing_lightning_draw`](legacy/ctest_globals284_test.go#L115) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_lightning_draw(dr)`](legacy/globals284.go#L1296) |
| [`ctest_nox_thing_chain_lightning_bolt_draw`](legacy/ctest_globals284_test.go#L118) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_chain_lightning_bolt_draw(dr)`](legacy/globals284.go#L1313) |
| [`ctest_nox_thing_energy_bolt_draw`](legacy/ctest_globals284_test.go#L121) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_energy_bolt_draw(dr)`](legacy/globals284.go#L1351) |
| [`ctest_nox_thing_green_bolt_draw`](legacy/ctest_globals284_test.go#L124) | `dr unsafe.Pointer` | `*nox_drawable` | [`nox_thing_green_bolt_draw(dr)`](legacy/globals284.go#L1367) |

### `legacy/ctest_globals285_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_script_readWriteYyy_542380`](legacy/ctest_globals285_test.go#L10) | `f1 unsafe.Pointer` | `*FILE` | [`nox_script_readWriteYyy_542380(f1)`](legacy/globals285.go#L31) |
| [`ctest_nox_script_readWriteYyy_542380`](legacy/ctest_globals285_test.go#L10) | `f2 unsafe.Pointer` | `*FILE` | [`nox_script_readWriteYyy_542380(f2)`](legacy/globals285.go#L31) |
| [`ctest_nox_script_readWriteWww_5417C0`](legacy/ctest_globals285_test.go#L13) | `a1 unsafe.Pointer` | `*FILE` | [`nox_script_readWriteWww_5417C0(a1)`](legacy/globals285.go#L271) |
| [`ctest_nox_script_readWriteWww_5417C0`](legacy/ctest_globals285_test.go#L13) | `a2 unsafe.Pointer` | `*FILE` | [`nox_script_readWriteWww_5417C0(a2)`](legacy/globals285.go#L271) |
| [`ctest_nox_script_readWriteWww_5417C0`](legacy/ctest_globals285_test.go#L13) | `a3 unsafe.Pointer` | `*FILE` | [`nox_script_readWriteWww_5417C0(a3)`](legacy/globals285.go#L271) |
| [`ctest285Fclose`](legacy/ctest_globals285_test.go#L42) | `f unsafe.Pointer` | `*FILE` | [`nox_fs_close(f)`](legacy/cgo_fs.go#L140) |

### `legacy/ctest_globals288_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest288HandleClientConsole`](legacy/ctest_globals288_test.go#L45) | `pl unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_serverHandleClientConsole_443E90(pl)`](legacy/globals288.go#L451) |
| [`ctest288NewServerLine`](legacy/ctest_globals288_test.go#L98) | `srv unsafe.Pointer` | `*nox_gui_server_ent_t` | [`nox_gui_wol_newServerLine_43B7C0(srv)`](legacy/globals288.go#L1458) |

### `legacy/ctest_globals289_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest289Sub466660`](legacy/ctest_globals289_test.go#L26) | `pt *int32` | `*int2` | [`sub_466660(a2)`](legacy/globals289.go#L1133) |

### `legacy/ctest_globals290_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest290ThingReadAudio`](legacy/ctest_globals290_test.go#L7) | `mf unsafe.Pointer` | `*nox_memfile` | [`nox_thing_read_audio_415660(a1p)`](legacy/globals290.go#L71) |
| [`ctest290Sub4184D0`](legacy/ctest_globals290_test.go#L34) | `p unsafe.Pointer` | `*nox_team_t` | [`sub_4184D0(a1p)`](legacy/globals290.go#L565) |
| [`ctest290ListClear`](legacy/ctest_globals290_test.go#L35) | `p unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_clear_425760(list)`](legacy/game1_1.go#L148) |

### `legacy/ctest_globals291_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_54A990`](legacy/ctest_globals291_test.go#L17) | `a1 unsafe.Pointer` | `*float2` | [`sub_54A990(a1)`](legacy/globals291.go#L448) |
| [`ctest_sub_54A990`](legacy/ctest_globals291_test.go#L17) | `a4 unsafe.Pointer` | `*float2` | [`sub_54A990(a4)`](legacy/globals291.go#L448) |
| [`ctest_sub_550760`](legacy/ctest_globals291_test.go#L29) | `a2 unsafe.Pointer` | `*float2` | [`sub_550760(a2)`](legacy/globals291.go#L1310) |
| [`ctest_sub_550760`](legacy/ctest_globals291_test.go#L29) | `a3 unsafe.Pointer` | `*float2` | [`sub_550760(a3)`](legacy/globals291.go#L1310) |
| [`ctest_sub_550760`](legacy/ctest_globals291_test.go#L29) | `a4 unsafe.Pointer` | `*float4` | [`sub_550760(a4)`](legacy/globals291.go#L1310) |
| [`ctest_sub_550760`](legacy/ctest_globals291_test.go#L29) | `a5 unsafe.Pointer` | `*float2` | [`sub_550760(a5)`](legacy/globals291.go#L1310) |
| [`ctest_sub_550A10`](legacy/ctest_globals291_test.go#L33) | `a2 unsafe.Pointer` | `*float2` | [`sub_550A10(a2)`](legacy/globals291.go#L1391) |
| [`ctest_sub_550A10`](legacy/ctest_globals291_test.go#L33) | `a3 unsafe.Pointer` | `*float2` | [`sub_550A10(a3)`](legacy/globals291.go#L1391) |
| [`ctest_sub_550A10`](legacy/ctest_globals291_test.go#L33) | `a4 unsafe.Pointer` | `*float4` | [`sub_550A10(a4)`](legacy/globals291.go#L1391) |
| [`ctest_sub_550A10`](legacy/ctest_globals291_test.go#L33) | `a5 unsafe.Pointer` | `*float2` | [`sub_550A10(a5)`](legacy/globals291.go#L1391) |
| [`ctest_sub_550CB0`](legacy/ctest_globals291_test.go#L37) | `a1 unsafe.Pointer` | `*float2` | [`sub_550CB0(a1)`](legacy/globals291.go#L1473) |
| [`ctest_sub_550CB0`](legacy/ctest_globals291_test.go#L37) | `a2 unsafe.Pointer` | `*float2` | [`sub_550CB0(a2)`](legacy/globals291.go#L1473) |
| [`ctest_sub_5516A0`](legacy/ctest_globals291_test.go#L41) | `a1 unsafe.Pointer` | `*float4` | [`sub_5516A0(a1)`](legacy/globals291.go#L1481) |
| [`ctest_sub_5516A0`](legacy/ctest_globals291_test.go#L41) | `a2 unsafe.Pointer` | `*float4` | [`sub_5516A0(a2)`](legacy/globals291.go#L1481) |
| [`ctest_sub_5516A0`](legacy/ctest_globals291_test.go#L41) | `a3 unsafe.Pointer` | `*float2` | [`sub_5516A0(a3)`](legacy/globals291.go#L1481) |

### `legacy/ctest_globals292_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_48E000`](legacy/ctest_globals292_test.go#L17) | `a1 unsafe.Pointer` | `*int4` | [`sub_48E000(a1)`](legacy/globals292.go#L466) |
| [`ctest_sub_48E240`](legacy/ctest_globals292_test.go#L21) | `a2 unsafe.Pointer` | `*nox_chat_bubble_t` | [`sub_48E240(a2)`](legacy/globals292.go#L546) |
| [`ctest_sub_48E5C0`](legacy/ctest_globals292_test.go#L25) | `a1 unsafe.Pointer` | `*nox_chat_bubble_t` | [`sub_48E5C0(a1)`](legacy/globals292.go#L637) |
| [`ctest_sub_48D990`](legacy/ctest_globals292_test.go#L78) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | [`sub_48D990(a1p)`](legacy/globals292.go#L257) |

### `legacy/ctest_globals293_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_495BB0`](legacy/ctest_globals293_test.go#L9) | `dr unsafe.Pointer` | `*nox_drawable` | [`sub_495BB0(dr)`](legacy/globals293.go#L161) |
| [`ctest_sub_495BB0`](legacy/ctest_globals293_test.go#L9) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | [`sub_495BB0(vp)`](legacy/globals293.go#L161) |
| [`ctest_sub_49A6A0`](legacy/ctest_globals293_test.go#L23) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | [`sub_49A6A0(vp)`](legacy/globals293.go#L423) |
| [`ctest_sub_49A6A0`](legacy/ctest_globals293_test.go#L23) | `dr unsafe.Pointer` | `*nox_drawable` | [`sub_49A6A0(dr)`](legacy/globals293.go#L423) |
| [`ctest_nox_wol_servers_addResult_4A0030`](legacy/ctest_globals293_test.go#L43) | `srv unsafe.Pointer` | `*nox_gui_server_ent_t` | [`nox_wol_servers_addResult_4A0030(srv)`](legacy/globals293.go#L750) |
| [`ctest293_listClear`](legacy/ctest_globals293_test.go#L67) | `l unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_clear_425760(list)`](legacy/game1_1.go#L148) |
| [`ctest293_listFirst`](legacy/ctest_globals293_test.go#L71) | `l unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_getFirstSafe_425890(list)`](legacy/lists.go#L29) |
| [`ctest293_listNext`](legacy/ctest_globals293_test.go#L75) | `it unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_getNextSafe_4258A0(list)`](legacy/lists.go#L22) |
| [`ctest293_listFreeAll`](legacy/ctest_globals293_test.go#L79) | `l unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_getFirstSafe_425890(list)`](legacy/lists.go#L29) |

### `legacy/ctest_globals294_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_509C30`](legacy/ctest_globals294_test.go#L9) | `pl unsafe.Pointer` | `*nox_playerInfo` | [`sub_509C30(pl)`](legacy/globals294.go#L18) |
| [`ctest_nox_xxx_math_509ED0`](legacy/ctest_globals294_test.go#L13) | `a1 unsafe.Pointer` | `*float2` | [`nox_xxx_math_509ED0(a1)`](legacy/globals294.go#L30) |

### `legacy/ctest_globals295_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_monsterWalkTo_514110`](legacy/ctest_globals295_test.go#L23) | `obj unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterWalkTo_514110(obj)`](legacy/globals295.go#L200) |
| [`ctest_nox_xxx_monsterGoPatrol_515680`](legacy/ctest_globals295_test.go#L27) | `obj unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterGoPatrol_515680(a1p)`](legacy/globals295.go#L217) |
| [`ctest_sub_516D00`](legacy/ctest_globals295_test.go#L31) | `obj unsafe.Pointer` | `*nox_object_t` | [`sub_516D00(a1p)`](legacy/globals295.go#L286) |
| [`ctest_nox_xxx_netPlayerObjSend_518C30`](legacy/ctest_globals295_test.go#L43) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netPlayerObjSend_518C30(a1p)`](legacy/globals295.go#L557) |
| [`ctest_nox_xxx_netPlayerObjSend_518C30`](legacy/ctest_globals295_test.go#L43) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netPlayerObjSend_518C30(a2p)`](legacy/globals295.go#L557) |
| [`ctest_nox_xxx_updateFallLogic_51B870`](legacy/ctest_globals295_test.go#L55) | `obj unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_updateFallLogic_51B870(a1p)`](legacy/globals295.go#L835) |
| [`ctest_sub_51D3F0`](legacy/ctest_globals295_test.go#L59) | `a1 unsafe.Pointer` | `*float2` | [`sub_51D3F0(a1)`](legacy/mapgen_exports.go#L143) |
| [`ctest_sub_51D3F0`](legacy/ctest_globals295_test.go#L59) | `a2 unsafe.Pointer` | `*float2` | [`sub_51D3F0(a2)`](legacy/mapgen_exports.go#L143) |

### `legacy/ctest_globals296_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_wallMath_427F30`](legacy/ctest_globals296_test.go#L5) | `a1 unsafe.Pointer` | `*int2` | [`nox_xxx_wallMath_427F30(a1)`](legacy/mapio_exports.go#L176) |
| [`ctest_sub_428220`](legacy/ctest_globals296_test.go#L8) | `a1 unsafe.Pointer` | `*float2` | [`sub_428220(a1)`](legacy/mapio_exports.go#L188) |
| [`ctest_sub_428220`](legacy/ctest_globals296_test.go#L8) | `a2 unsafe.Pointer` | `*float4` | [`sub_428220(a2)`](legacy/mapio_exports.go#L188) |
| [`ctest_nox_shape_box_calc`](legacy/ctest_globals296_test.go#L11) | `s unsafe.Pointer` | `*nox_shape` | [`nox_shape_box_calc(s)`](legacy/globals296.go#L11) |

### `legacy/ctest_globals297_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_client_screenParticlesDraw_431720`](legacy/ctest_globals297_test.go#L35) | `rdr unsafe.Pointer` | `*nox_draw_viewport_t` | [`nox_client_screenParticlesDraw_431720(rdr)`](legacy/globals297.go#L345) |

### `legacy/ctest_globals298_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4BEAD0`](legacy/ctest_globals298_test.go#L55) | `a1 unsafe.Pointer` | `*int2` | [`sub_4BEAD0(a1)`](legacy/globals298.go#L391) |
| [`ctest_sub_4BEAD0`](legacy/ctest_globals298_test.go#L55) | `a2 unsafe.Pointer` | `*int2` | [`sub_4BEAD0(a2)`](legacy/globals298.go#L391) |
| [`ctest_sub_4BEAD0`](legacy/ctest_globals298_test.go#L55) | `a3 unsafe.Pointer` | `*int2` | [`sub_4BEAD0(a3)`](legacy/globals298.go#L391) |
| [`ctest_sub_4BEAD0`](legacy/ctest_globals298_test.go#L55) | `a4 unsafe.Pointer` | `*int2` | [`sub_4BEAD0(a4)`](legacy/globals298.go#L391) |
| [`ctest_sub_4BEDE0_pts`](legacy/ctest_globals298_test.go#L58) | `a1 unsafe.Pointer` | `*int2` | [`sub_4BEDE0(a1)`](legacy/globals298.go#L490) |
| [`ctest_sub_4BEDE0_pts`](legacy/ctest_globals298_test.go#L58) | `a2 unsafe.Pointer` | `*int2` | [`sub_4BEDE0(a2)`](legacy/globals298.go#L490) |
| [`ctest_sub_4BEDE0_pts`](legacy/ctest_globals298_test.go#L58) | `a3 unsafe.Pointer` | `*int2` | [`sub_4BEDE0(a3)`](legacy/globals298.go#L490) |
| [`ctest_sub_4BEDE0_pts`](legacy/ctest_globals298_test.go#L58) | `a4 unsafe.Pointer` | `*int2` | [`sub_4BEDE0(a4)`](legacy/globals298.go#L490) |

### `legacy/ctest_globals299_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_wndSummonGet_4C2410`](legacy/ctest_globals299_test.go#L26) | `a1 unsafe.Pointer` | `*int2` | [`nox_xxx_wndSummonGet_4C2410(a1)`](legacy/globals299.go#L532) |

### `legacy/ctest_globals300_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4C5060`](legacy/ctest_globals300_test.go#L5) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | [`sub_4C5060(a1p)`](legacy/globals300.go#L284) |

### `legacy/ctest_globals301_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4658A0`](legacy/ctest_globals301_test.go#L32) | `a2 unsafe.Pointer` | `*int2` | [`sub_4658A0(a2)`](legacy/globals301.go#L564) |

### `legacy/ctest_globals303_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_drawWalls_473C10`](legacy/ctest_globals303_test.go#L26) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | [`nox_xxx_drawWalls_473C10(vp)`](legacy/globals303.go#L603) |
| [`ctest_nox_xxx_drawAllMB_475810_draw_B`](legacy/ctest_globals303_test.go#L29) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | [`nox_xxx_drawAllMB_475810_draw_B(vp)`](legacy/globals303.go#L898) |

### `legacy/ctest_globals306_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_polygonGetIdxA_421790`](legacy/ctest_globals306_test.go#L64) | `a1 unsafe.Pointer` | `*int2` | [`nox_xxx_polygonGetIdxA_421790(a1)`](legacy/mapio_exports.go#L97) |
| [`ctest_nox_xxx_polygonIsPlayerInPolygon_4217B0`](legacy/ctest_globals306_test.go#L68) | `a1 unsafe.Pointer` | `*int2` | [`nox_xxx_polygonIsPlayerInPolygon_4217B0(a1)`](legacy/mapio_exports.go#L101) |
| [`ctest_sub_421990`](legacy/ctest_globals306_test.go#L76) | `a1 unsafe.Pointer` | `*int2` | [`sub_421990(a1)`](legacy/mapio_exports.go#L109) |
| [`ctest_nox_xxx_questCheckSecretArea_421C70`](legacy/ctest_globals306_test.go#L84) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_questCheckSecretArea_421C70(a1p)`](legacy/mapio_exports.go#L125) |
| [`ctest_nox_xxx_monsterPolygonEnter_421FF0`](legacy/ctest_globals306_test.go#L92) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_monsterPolygonEnter_421FF0(a1p)`](legacy/mapio_exports.go#L133) |

### `legacy/ctest_globals307_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_common_list_append_4258E0`](legacy/ctest_globals307_test.go#L25) | `list unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_append_4258E0(list)`](legacy/globals307.go#L63) |
| [`ctest_nox_common_list_append_4258E0`](legacy/ctest_globals307_test.go#L25) | `cur unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_append_4258E0(cur)`](legacy/globals307.go#L63) |
| [`ctest_list_clear_307`](legacy/ctest_globals307_test.go#L29) | `list unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_clear_425760(list)`](legacy/game1_1.go#L148) |
| [`ctest_list_next_307`](legacy/ctest_globals307_test.go#L33) | `it unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_getNext_425940(list)`](legacy/lists.go#L13) |
| [`ctest_sub_425F10`](legacy/ctest_globals307_test.go#L41) | `pl unsafe.Pointer` | `*nox_playerInfo` | [`sub_425F10(pl)`](legacy/globals307.go#L172) |

### `legacy/ctest_globals308_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest308_maplist_next`](legacy/ctest_globals308_test.go#L20) | `it unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_getNextSafe_4258A0(list)`](legacy/lists.go#L22) |
| [`ctest_nox_common_maplist_add_4D0760`](legacy/ctest_globals308_test.go#L64) | `m unsafe.Pointer` | `*nox_map_list_item` | [`nox_common_maplist_add_4D0760(m)`](legacy/globals308.go#L462) |

### `legacy/ctest_globals309_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4D5350`](legacy/ctest_globals309_test.go#L18) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_4D5350(a1)`](legacy/mapgen_exports.go#L53) |
| [`ctest_sub_4D7480`](legacy/ctest_globals309_test.go#L34) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4D7480(a1p)`](legacy/globals309.go#L103) |

### `legacy/ctest_globals310_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4DF3C0`](legacy/ctest_globals310_test.go#L17) | `pl unsafe.Pointer` | `*nox_playerInfo` | [`sub_4DF3C0(pl)`](legacy/globals310.go#L438) |

### `legacy/ctest_globals311_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest311_list_clear`](legacy/ctest_globals311_test.go#L10) | `l unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_clear_425760(list)`](legacy/game1_1.go#L148) |
| [`ctest311_list_append`](legacy/ctest_globals311_test.go#L14) | `l unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_append_4258E0(list)`](legacy/globals307.go#L63) |
| [`ctest311_list_append`](legacy/ctest_globals311_test.go#L14) | `cur unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_append_4258E0(cur)`](legacy/globals307.go#L63) |
| [`ctest_nox_xxx_wndListboxProcPre_4A30D0`](legacy/ctest_globals311_test.go#L42) | `win unsafe.Pointer` | `*nox_window` | [`nox_xxx_wndListboxProcPre_4A30D0(win)`](legacy/globals311.go#L389) |

### `legacy/ctest_globals314_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_476AE0`](legacy/ctest_globals314_test.go#L39) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | [`sub_476AE0(vp)`](legacy/globals314.go#L10) |
| [`ctest_sub_476AE0`](legacy/ctest_globals314_test.go#L39) | `dr unsafe.Pointer` | `*nox_drawable` | [`sub_476AE0(dr)`](legacy/globals314.go#L10) |

### `legacy/ctest_globals320_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g320ReadAVNT`](legacy/ctest_globals320_test.go#L37) | `mf unsafe.Pointer` | `*nox_memfile` | [`nox_thing_read_AVNT_452890(f)`](legacy/globals320.go#L486) |
| [`g320InitCommonList`](legacy/ctest_globals320_test.go#L98) | `p unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_clear_425760(list)`](legacy/game1_1.go#L148) |

### `legacy/ctest_globals322_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g322InitList`](legacy/ctest_globals322_test.go#L71) | `p unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_clear_425760(list)`](legacy/game1_1.go#L148) |

### `legacy/ctest_globals326_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g326PlayerAttack`](legacy/ctest_globals326_test.go#L5) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerAttack_538960(a1p)`](legacy/globals326.go#L35) |

### `legacy/ctest_globals331_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g331OrderUnit`](legacy/ctest_globals331_test.go#L16) | `owner unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_orderUnit_533900(ownerp)`](legacy/globals331.go#L15) |
| [`g331OrderUnit`](legacy/ctest_globals331_test.go#L16) | `creature unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_orderUnit_533900(creaturep)`](legacy/globals331.go#L15) |
| [`g331Sub537770`](legacy/ctest_globals331_test.go#L28) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_537770(a1p)`](legacy/globals331.go#L197) |
| [`g331ProjectileTraceHit`](legacy/ctest_globals331_test.go#L31) | `a3 unsafe.Pointer` | `*float2` | [`nox_xxx_projectileTraceHit_537850(a3)`](legacy/globals331.go#L233) |

### `legacy/ctest_globals333_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g333PlayerDequipWeapon`](legacy/ctest_globals333_test.go#L11) | `item unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerDequipWeapon_53A140(item)`](legacy/globals333.go#L62) |
| [`g333NPCEquipWeapon`](legacy/ctest_globals333_test.go#L14) | `item unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_NPCEquipWeapon_53A2C0(item)`](legacy/globals333.go#L124) |
| [`g333PlayerEquipWeapon`](legacy/ctest_globals333_test.go#L20) | `item unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerEquipWeapon_53A420(item)`](legacy/globals333.go#L182) |
| [`g333Sub53A720`](legacy/ctest_globals333_test.go#L26) | `item unsafe.Pointer` | `*nox_object_t` | [`sub_53A720(item)`](legacy/globals333.go#L283) |
| [`g333OblivionPickup`](legacy/ctest_globals333_test.go#L29) | `item unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_sendMsgOblivionPickup_53A9C0(item)`](legacy/globals333.go#L365) |

### `legacy/ctest_globals336_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g336Sub53E3A0`](legacy/ctest_globals336_test.go#L5) | `obj unsafe.Pointer` | `*nox_object_t` | [`sub_53E3A0(obj)`](legacy/globals336.go#L14) |
| [`g336Sub53E430`](legacy/ctest_globals336_test.go#L8) | `obj unsafe.Pointer` | `*nox_object_t` | [`sub_53E430(obj)`](legacy/globals336.go#L40) |
| [`g336PlayerEquipArmor`](legacy/ctest_globals336_test.go#L17) | `item unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerEquipArmor_53E650(item)`](legacy/globals336.go#L140) |

### `legacy/ctest_globals337_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g337MobActionCast`](legacy/ctest_globals337_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_mobActionCast_5413B0(a1p)`](legacy/globals337.go#L338) |

### `legacy/ctest_globals339_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g339UnitSetHP`](legacy/ctest_globals339_test.go#L35) | `obj unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitSetHP_4E4560(obj)`](legacy/globals339.go#L369) |

### `legacy/ctest_globals340_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g340PlayerRemoveSpawnedStuff`](legacy/ctest_globals340_test.go#L14) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerRemoveSpawnedStuff_4E5AD0(a1p)`](legacy/globals340.go#L121) |
| [`g340PlayerLeaveObserver`](legacy/ctest_globals340_test.go#L23) | `pl unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_playerLeaveObserver_0_4E6AA0(pl)`](legacy/globals340.go#L180) |

### `legacy/ctest_globals344_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g344Sub4ED0C0`](legacy/ctest_globals344_test.go#L8) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_4ED0C0(a1p)`](legacy/globals344.go#L49) |
| [`g344Sub4ED0C0`](legacy/ctest_globals344_test.go#L8) | `obj unsafe.Pointer` | `*nox_object_t` | [`sub_4ED0C0(object)`](legacy/globals344.go#L49) |
| [`g344DropDefault`](legacy/ctest_globals344_test.go#L11) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_dropDefault_4ED290(a1p)`](legacy/globals344.go#L106) |
| [`g344DropDefault`](legacy/ctest_globals344_test.go#L11) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_dropDefault_4ED290(a2p)`](legacy/globals344.go#L106) |
| [`g344DropDefault`](legacy/ctest_globals344_test.go#L11) | `a3 unsafe.Pointer` | `*float2` | [`nox_xxx_dropDefault_4ED290(a3)`](legacy/globals344.go#L106) |
| [`g344GlyphDrop`](legacy/ctest_globals344_test.go#L14) | `a3 unsafe.Pointer` | `*float2` | [`nox_GlyphDrop_4ED500(a3)`](legacy/globals344.go#L184) |
| [`g344DropTrap`](legacy/ctest_globals344_test.go#L17) | `a3 unsafe.Pointer` | `*float2` | [`nox_xxx_dropTrap_4ED580(a3)`](legacy/globals344.go#L206) |
| [`g344Drop4ED790`](legacy/ctest_globals344_test.go#L26) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_drop_4ED790(a1p)`](legacy/globals344.go#L277) |
| [`g344Drop4ED790`](legacy/ctest_globals344_test.go#L26) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_drop_4ED790(a2p)`](legacy/globals344.go#L277) |
| [`g344Drop4ED790`](legacy/ctest_globals344_test.go#L26) | `a3 unsafe.Pointer` | `*float2` | [`nox_xxx_drop_4ED790(a3)`](legacy/globals344.go#L277) |
| [`g344Sub4ED970`](legacy/ctest_globals344_test.go#L35) | `a2 unsafe.Pointer` | `*float2` | [`sub_4ED970(a2)`](legacy/globals344.go#L343) |
| [`g344Sub4ED970`](legacy/ctest_globals344_test.go#L35) | `a3 unsafe.Pointer` | `*float2` | [`sub_4ED970(a3)`](legacy/globals344.go#L343) |

### `legacy/ctest_globals345_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g345UnitDamageClear`](legacy/ctest_globals345_test.go#L9) | `unit unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitDamageClear_4EE5E0(unitp)`](legacy/globals345.go#L155) |
| [`g345PlayerManaAdd`](legacy/ctest_globals345_test.go#L17) | `unit unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerManaAdd_4EEB80(unitp)`](legacy/globals345.go#L258) |
| [`g345PlrReadVals`](legacy/ctest_globals345_test.go#L33) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_plrReadVals_4EEDC0(a1p)`](legacy/globals345.go#L343) |

### `legacy/ctest_globals346_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g346UnitInitPlayer`](legacy/ctest_globals346_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitInitPlayer_4EFE80(a1p)`](legacy/globals346.go#L180) |

### `legacy/ctest_globals348_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g348PlayerTryEquip`](legacy/ctest_globals348_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerTryEquip_4F2F70(a1)`](legacy/globals348.go#L265) |
| [`g348PlayerTryEquip`](legacy/ctest_globals348_test.go#L29) | `item unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerTryEquip_4F2F70(item)`](legacy/globals348.go#L265) |
| [`g348PlayerTryDequip`](legacy/ctest_globals348_test.go#L33) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerTryDequip_4F2FB0(a1)`](legacy/globals348.go#L273) |
| [`g348PlayerTryDequip`](legacy/ctest_globals348_test.go#L33) | `item unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerTryDequip_4F2FB0(object)`](legacy/globals348.go#L273) |
| [`g348PickupAmmo`](legacy/ctest_globals348_test.go#L45) | `item unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_pickupAmmo_4F3B00(item)`](legacy/globals348.go#L357) |

### `legacy/ctest_globals349_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g349Xfer`](legacy/ctest_globals349_test.go#L5) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_xfer_4F3E30(a2p)`](legacy/xfer_exports.go#L10) |
| [`g349ServMapLoadPlaceObj`](legacy/ctest_globals349_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_servMapLoadPlaceObj_4F3F50(a1p)`](legacy/xfer_exports.go#L14) |
| [`g349MapReadWriteObjData`](legacy/ctest_globals349_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_mapReadWriteObjData_4F4530(a1p)`](legacy/xfer_exports.go#L26) |

### `legacy/ctest_globals352_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g352MapGenReadLine`](legacy/ctest_globals352_test.go#L35) | `f unsafe.Pointer` | `*FILE` | [`nox_xxx_mapGenReadLine_51E540(a1)`](legacy/mapgen_exports.go#L167) |
| [`g352Sub51E670`](legacy/ctest_globals352_test.go#L39) | `f unsafe.Pointer` | `*FILE` | [`sub_51E670(a1)`](legacy/mapgen_exports.go#L177) |
| [`g352Sub51E720`](legacy/ctest_globals352_test.go#L43) | `f unsafe.Pointer` | `*FILE` | [`sub_51E720(a1)`](legacy/mapgen_exports.go#L179) |
| [`g352Sub51E780`](legacy/ctest_globals352_test.go#L47) | `f unsafe.Pointer` | `*FILE` | [`sub_51E780(a1)`](legacy/mapgen_exports.go#L181) |
| [`g352GenReadAlgData`](legacy/ctest_globals352_test.go#L59) | `f unsafe.Pointer` | `*FILE` | [`nox_xxx_genReadAlgData_51EBB0(a2)`](legacy/mapgen_exports.go#L191) |

### `legacy/ctest_globals353_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g353GenReadSpellSet`](legacy/ctest_globals353_test.go#L5) | `f unsafe.Pointer` | `*FILE` | [`nox_xxx_genReadSpellSet_51EFB0(a2)`](legacy/mapgen_exports.go#L195) |
| [`g353GenReadWeaponSet`](legacy/ctest_globals353_test.go#L9) | `f unsafe.Pointer` | `*FILE` | [`nox_xxx_genReadWeaponSet_51F030(a2)`](legacy/mapgen_exports.go#L199) |
| [`g353Sub51F230`](legacy/ctest_globals353_test.go#L13) | `item unsafe.Pointer` | `*nox_mapgen_itemSet_t` | [`sub_51F230(a1)`](legacy/mapgen_exports.go#L207) |
| [`g353Sub51F230`](legacy/ctest_globals353_test.go#L13) | `f unsafe.Pointer` | `*FILE` | [`sub_51F230(a2)`](legacy/mapgen_exports.go#L207) |
| [`g353GenReadArmorSet`](legacy/ctest_globals353_test.go#L17) | `f unsafe.Pointer` | `*FILE` | [`nox_xxx_genReadArmorSet_51F640(a2)`](legacy/mapgen_exports.go#L211) |
| [`g353GenReadExit`](legacy/ctest_globals353_test.go#L21) | `f unsafe.Pointer` | `*FILE` | [`nox_xxx_genReadExit_51F800(a2)`](legacy/mapgen_exports.go#L215) |
| [`g353GenReadDecor`](legacy/ctest_globals353_test.go#L25) | `f unsafe.Pointer` | `*FILE` | [`nox_xxx_genReadDecor_51F9F0(a2)`](legacy/mapgen_exports.go#L219) |
| [`g353GenDecorReadWallFloor`](legacy/ctest_globals353_test.go#L29) | `decor unsafe.Pointer` | `*nox_mapgen_decor_t` | [`nox_xxx_genDecorReadWallFloor_51FE00(a1)`](legacy/mapgen_exports.go#L223) |
| [`g353GenDecorReadWallFloor`](legacy/ctest_globals353_test.go#L29) | `f unsafe.Pointer` | `*FILE` | [`nox_xxx_genDecorReadWallFloor_51FE00(a2)`](legacy/mapgen_exports.go#L223) |
| [`g353Sub51FEC0`](legacy/ctest_globals353_test.go#L33) | `wf unsafe.Pointer` | `*nox_mapgen_wallFloor_t` | [`sub_51FEC0(a1)`](legacy/mapgen_exports.go#L227) |
| [`g353Sub51FEC0`](legacy/ctest_globals353_test.go#L33) | `f unsafe.Pointer` | `*FILE` | [`sub_51FEC0(a3)`](legacy/mapgen_exports.go#L227) |

### `legacy/ctest_globals354_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g354DecorSet`](legacy/ctest_globals354_test.go#L5) | `a1 unsafe.Pointer` | `*nox_mapgen_decor_t` | [`nox_xxx_genDecorReadDecorSet_51FFA0(d)`](legacy/mapgen_exports.go#L231) |
| [`g354DecorSet`](legacy/ctest_globals354_test.go#L5) | `a2 unsafe.Pointer` | `*FILE` | [`nox_xxx_genDecorReadDecorSet_51FFA0(f)`](legacy/mapgen_exports.go#L231) |
| [`g354Contains`](legacy/ctest_globals354_test.go#L9) | `a1 unsafe.Pointer` | `*FILE` | [`nox_xxx_gen_520380(f)`](legacy/mapgen_exports.go#L235) |
| [`g354Foreach`](legacy/ctest_globals354_test.go#L13) | `a1 unsafe.Pointer` | `*FILE` | [`nox_xxx_gen_5205B0(f)`](legacy/mapgen_exports.go#L239) |
| [`g354Copy`](legacy/ctest_globals354_test.go#L17) | `a2 unsafe.Pointer` | `*nox_mapgen_decor_t` | [`nox_xxx_genDecorReadCopy_520660(d)`](legacy/mapgen_exports.go#L243) |
| [`g354Copy`](legacy/ctest_globals354_test.go#L17) | `a3 unsafe.Pointer` | `*FILE` | [`nox_xxx_genDecorReadCopy_520660(f)`](legacy/mapgen_exports.go#L243) |
| [`g354Constraint`](legacy/ctest_globals354_test.go#L21) | `a1 unsafe.Pointer` | `*nox_mapgen_decor_t` | [`nox_xxx_genDecorReadOccurConstraint_520810(d)`](legacy/mapgen_exports.go#L247) |
| [`g354Constraint`](legacy/ctest_globals354_test.go#L21) | `a2 unsafe.Pointer` | `*FILE` | [`nox_xxx_genDecorReadOccurConstraint_520810(f)`](legacy/mapgen_exports.go#L247) |
| [`g354Limit`](legacy/ctest_globals354_test.go#L25) | `a1 unsafe.Pointer` | `*nox_mapgen_decor_t` | [`nox_xxx_genDecorReadOccurLimit_5208D0(d)`](legacy/mapgen_exports.go#L251) |
| [`g354Limit`](legacy/ctest_globals354_test.go#L25) | `a2 unsafe.Pointer` | `*FILE` | [`nox_xxx_genDecorReadOccurLimit_5208D0(f)`](legacy/mapgen_exports.go#L251) |
| [`g354Frequency`](legacy/ctest_globals354_test.go#L29) | `a1 unsafe.Pointer` | `*nox_mapgen_decor_t` | [`nox_xxx_genDecorReadFrequency_520910(d)`](legacy/mapgen_exports.go#L255) |
| [`g354Frequency`](legacy/ctest_globals354_test.go#L29) | `a2 unsafe.Pointer` | `*FILE` | [`nox_xxx_genDecorReadFrequency_520910(f)`](legacy/mapgen_exports.go#L255) |
| [`g354RoomSize`](legacy/ctest_globals354_test.go#L33) | `a1 unsafe.Pointer` | `*nox_mapgen_decor_t` | [`nox_xxx_genDecorReadRoomSizeCon_5209F0(d)`](legacy/mapgen_exports.go#L259) |
| [`g354RoomSize`](legacy/ctest_globals354_test.go#L33) | `a2 unsafe.Pointer` | `*FILE` | [`nox_xxx_genDecorReadRoomSizeCon_5209F0(f)`](legacy/mapgen_exports.go#L259) |
| [`g354Door`](legacy/ctest_globals354_test.go#L37) | `a1 unsafe.Pointer` | `*nox_mapgen_decor_t` | [`nox_xxx_genDecorReadDoor_520A90(d)`](legacy/mapgen_exports.go#L263) |
| [`g354Door`](legacy/ctest_globals354_test.go#L37) | `a2 unsafe.Pointer` | `*FILE` | [`nox_xxx_genDecorReadDoor_520A90(f)`](legacy/mapgen_exports.go#L263) |
| [`g354DoubleDoor`](legacy/ctest_globals354_test.go#L41) | `a1 unsafe.Pointer` | `*nox_mapgen_decor_t` | [`nox_xxx_genDecorReadDoubleDoor_520AB0(d)`](legacy/mapgen_exports.go#L267) |
| [`g354DoubleDoor`](legacy/ctest_globals354_test.go#L41) | `a2 unsafe.Pointer` | `*FILE` | [`nox_xxx_genDecorReadDoubleDoor_520AB0(f)`](legacy/mapgen_exports.go#L267) |
| [`g354Prefab`](legacy/ctest_globals354_test.go#L45) | `a2 unsafe.Pointer` | `*FILE` | [`nox_xxx_genReadPrefab_520BF0(f)`](legacy/mapgen_exports.go#L275) |
| [`g354AreaMap`](legacy/ctest_globals354_test.go#L49) | `a2 unsafe.Pointer` | `*FILE` | [`sub_520CE0(f)`](legacy/mapgen_exports.go#L279) |
| [`g354Mark`](legacy/ctest_globals354_test.go#L53) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521100(r)`](legacy/mapgen_exports.go#L302) |
| [`g354Clear`](legacy/ctest_globals354_test.go#L57) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521180(r)`](legacy/mapgen_exports.go#L306) |
| [`g354Find`](legacy/ctest_globals354_test.go#L61) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521200(r)`](legacy/mapgen_exports.go#L310) |
| [`g354Separate`](legacy/ctest_globals354_test.go#L65) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_5212B0(r)`](legacy/mapgen_exports.go#L318) |
| [`g354Separate`](legacy/ctest_globals354_test.go#L65) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_5212B0(block)`](legacy/mapgen_exports.go#L318) |
| [`g354Add`](legacy/ctest_globals354_test.go#L69) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_mapGenAddNewRoom_521730(r)`](legacy/mapgen_exports.go#L334) |
| [`g354Remove`](legacy/ctest_globals354_test.go#L73) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521760(r)`](legacy/mapgen_exports.go#L338) |
| [`g354InBounds`](legacy/ctest_globals354_test.go#L77) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_5217A0(r)`](legacy/mapgen_exports.go#L342) |
| [`g354Available`](legacy/ctest_globals354_test.go#L81) | `a2 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521820(r)`](legacy/mapgen_exports.go#L346) |
| [`g354AddObject`](legacy/ctest_globals354_test.go#L93) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521BC0(r)`](legacy/mapgen_exports.go#L407) |
| [`g354AddObject`](legacy/ctest_globals354_test.go#L93) | `a2 unsafe.Pointer` | `*float2` | [`sub_521BC0(pos)`](legacy/mapgen_exports.go#L407) |
| [`g354Overlap`](legacy/ctest_globals354_test.go#L97) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521F10(r)`](legacy/mapgen_exports.go#L428) |
| [`g354Overlap`](legacy/ctest_globals354_test.go#L97) | `a2 unsafe.Pointer` | `*nox_mapgen_roomObj_t` | [`sub_521F10(q)`](legacy/mapgen_exports.go#L428) |
| [`g354Sample`](legacy/ctest_globals354_test.go#L101) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_5226D0(r)`](legacy/mapgen_exports.go#L460) |
| [`g354Inside`](legacy/ctest_globals354_test.go#L105) | `a1 unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_5227B0(r)`](legacy/mapgen_exports.go#L464) |
| [`g354Populate`](legacy/ctest_globals354_test.go#L109) | `room unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_mapgen_522340(r)`](legacy/mapgen_exports.go#L448) |
| [`g354Place`](legacy/ctest_globals354_test.go#L112) | `room unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_mapgen_5224B0(r)`](legacy/mapgen_exports.go#L456) |
| [`g354Place`](legacy/ctest_globals354_test.go#L112) | `item unsafe.Pointer` | `*nox_mapgen_decorItem_t` | [`nox_xxx_mapgen_5224B0(item)`](legacy/mapgen_exports.go#L456) |

### `legacy/ctest_globals356_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g356Place`](legacy/ctest_globals356_test.go#L6) | `room unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_521CB0(r)`](legacy/mapgen_exports.go#L420) |
| [`g356Place`](legacy/ctest_globals356_test.go#L6) | `item unsafe.Pointer` | `*nox_mapgen_decorItem_t` | [`sub_521CB0(item)`](legacy/mapgen_exports.go#L420) |
| [`g356Each`](legacy/ctest_globals356_test.go#L9) | `rule unsafe.Pointer` | `*nox_mapgen_foreach_t` | [`nox_xxx_mapgen_521C60(rules)`](legacy/mapgen_exports.go#L416) |
| [`g356Item`](legacy/ctest_globals356_test.go#L12) | `sets unsafe.Pointer` | `*nox_mapgen_itemSet_t` | [`nox_xxx_mapGenMakeEnchantedItem_5221A0(set)`](legacy/mapgen_exports.go#L440) |

### `legacy/ctest_globals357_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g357Point`](legacy/ctest_globals357_test.go#L11) | `room unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_522CA0(r)`](legacy/mapgen_exports.go#L488) |

### `legacy/ctest_globals358_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g358Trim`](legacy/ctest_globals358_test.go#L9) | `r unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_523A10(hall)`](legacy/mapgen_exports.go#L520) |
| [`g358Trim`](legacy/ctest_globals358_test.go#L9) | `b unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_523A10(room)`](legacy/mapgen_exports.go#L520) |
| [`g358Point`](legacy/ctest_globals358_test.go#L12) | `r unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_523D30(hall)`](legacy/mapgen_exports.go#L532) |
| [`g358Dist`](legacy/ctest_globals358_test.go#L15) | `r unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_5259F0(r)`](legacy/mapgen_exports.go#L654) |
| [`g358Dist`](legacy/ctest_globals358_test.go#L15) | `prev unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_5259F0(prev)`](legacy/mapgen_exports.go#L654) |
| [`g358Rank`](legacy/ctest_globals358_test.go#L18) | `r unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_525AF0(start)`](legacy/mapgen_exports.go#L658) |

### `legacy/ctest_globals359_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g359Lookup`](legacy/ctest_globals359_test.go#L8) | `p unsafe.Pointer` | `*float2` | [`sub_526DD0(pos)`](legacy/mapgen_exports.go#L733) |
| [`g359Delete`](legacy/ctest_globals359_test.go#L9) | `p unsafe.Pointer` | `*float2` | [`sub_527030(pos)`](legacy/mapgen_exports.go#L741) |
| [`g359Line`](legacy/ctest_globals359_test.go#L10) | `p unsafe.Pointer` | `*float2` | [`sub_524500(origin)`](legacy/mapgen_exports.go#L572) |
| [`g359Door`](legacy/ctest_globals359_test.go#L16) | `room unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_mapgen_5258E0(r)`](legacy/mapgen_exports.go#L646) |
| [`g359Door`](legacy/ctest_globals359_test.go#L16) | `p unsafe.Pointer` | `*float2` | [`nox_xxx_mapgen_5258E0(p)`](legacy/mapgen_exports.go#L646) |
| [`g359Move`](legacy/ctest_globals359_test.go#L29) | `p unsafe.Pointer` | `*float2` | [`nox_xxx_mapGenMoveObject_527A10(pos)`](legacy/mapgen_exports.go#L764) |
| [`g359Spawn`](legacy/ctest_globals359_test.go#L32) | `p unsafe.Pointer` | `*float2` | [`nox_xxx_mapGenPlaceObj_5279B0(pos)`](legacy/mapgen_exports.go#L760) |

### `legacy/ctest_globals360_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g360Point`](legacy/ctest_globals360_test.go#L5) | `p unsafe.Pointer` | `*float2` | [`nox_xxx_netSendPointFx_522FF0(pos)`](legacy/globals360.go#L31) |
| [`g360Spawn`](legacy/ctest_globals360_test.go#L15) | `p unsafe.Pointer` | `*int4` | [`nox_xxx_sendGeneratorSpawnFX_523830(coords)`](legacy/globals360.go#L59) |
| [`g360Update`](legacy/ctest_globals360_test.go#L19) | `player unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netUpdateObjectSpecial_527E50(player)`](legacy/globals360.go#L78) |
| [`g360Update`](legacy/ctest_globals360_test.go#L19) | `obj unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_netUpdateObjectSpecial_527E50(obj)`](legacy/globals360.go#L78) |

### `legacy/ctest_globals361_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g361Floor`](legacy/ctest_globals361_test.go#L8) | `room unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_gen_524680(r)`](legacy/mapgen_exports.go#L590) |
| [`g361Floor`](legacy/ctest_globals361_test.go#L8) | `style unsafe.Pointer` | `*nox_mapgen_wallFloor_t` | [`nox_xxx_gen_524680(style)`](legacy/mapgen_exports.go#L590) |
| [`g361Draw`](legacy/ctest_globals361_test.go#L11) | `room unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_gen_524E00(r)`](legacy/mapgen_exports.go#L606) |
| [`g361Join`](legacy/ctest_globals361_test.go#L12) | `room unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_524FB0(r)`](legacy/mapgen_exports.go#L610) |
| [`g361Join`](legacy/ctest_globals361_test.go#L12) | `other unsafe.Pointer` | `*nox_mapgen_room_t` | [`sub_524FB0(other)`](legacy/mapgen_exports.go#L610) |
| [`g361Remove`](legacy/ctest_globals361_test.go#L16) | `pt unsafe.Pointer` | `*float2` | [`sub_525330(origin)`](legacy/mapgen_exports.go#L614) |
| [`g361Doors`](legacy/ctest_globals361_test.go#L23) | `room unsafe.Pointer` | `*nox_mapgen_room_t` | [`nox_xxx_mapgen_525510(r)`](legacy/mapgen_exports.go#L626) |

### `legacy/ctest_globals363_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g363Read`](legacy/ctest_globals363_test.go#L17) | `f unsafe.Pointer` | `*nox_mapgen_prefab_t` | [`sub_5262F0(f)`](legacy/mapgen_exports.go#L687) |
| [`g363Nearest`](legacy/ctest_globals363_test.go#L20) | `f unsafe.Pointer` | `*nox_mapgen_prefab_t` | [`sub_526550(f)`](legacy/mapgen_exports.go#L691) |

### `legacy/ctest_globals364_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g364Update`](legacy/ctest_globals364_test.go#L5) | `p unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitUpdateSightMB_5281F0(obj)`](legacy/globals364.go#L137) |
| [`g364Forget`](legacy/ctest_globals364_test.go#L6) | `p unsafe.Pointer` | `*nox_object_t` | [`sub_528990(target)`](legacy/globals364.go#L125) |

### `legacy/ctest_globals366_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`g366Monster`](legacy/ctest_globals366_test.go#L3) | `a int32` | `*nox_object_t` | [`nox_xxx_XFerMonster_528DB0(obj)`](legacy/xfer_exports.go#L163) |
| [`g366NPC`](legacy/ctest_globals366_test.go#L6) | `a int32` | `*nox_object_t` | [`nox_xxx_XFerNPC_52ADE0(obj)`](legacy/xfer_exports.go#L167) |

### `legacy/ctest_globals369_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`cast369`](legacy/ctest_globals369_test.go#L26) | `owner int32` | `*nox_object_t` | [`nox_xxx_spellCastCleansingFlame_52D5C0(owner)`](legacy/globals369.go#L92) |
| [`cast369`](legacy/ctest_globals369_test.go#L26) | `caster int32` | `*nox_object_t` | [`nox_xxx_spellCastCleansingFlame_52D5C0(caster)`](legacy/globals369.go#L92) |
| [`cast369`](legacy/ctest_globals369_test.go#L26) | `source int32` | `*nox_object_t` | [`nox_xxx_spellCastCleansingFlame_52D5C0(source)`](legacy/globals369.go#L92) |

### `legacy/ctest_lists_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_sub_4168F0`](legacy/ctest_lists_test.go#L9) | `a1 unsafe.Pointer` | `*nox_allowed_user_t` | [`sub_4168F0(a1)`](legacy/lists.go#L38) |
| [`ctest_sub_416910`](legacy/ctest_lists_test.go#L13) | `a1 unsafe.Pointer` | `*nox_banned_user_t` | [`sub_416910(a1)`](legacy/lists.go#L42) |
| [`ctest_nox_common_list_getFirstSafe_425890`](legacy/ctest_lists_test.go#L17) | `a1 unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_getFirstSafe_425890(list)`](legacy/lists.go#L29) |
| [`ctest_nox_common_list_getNextSafe_4258A0`](legacy/ctest_lists_test.go#L21) | `a1 unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_getNextSafe_4258A0(list)`](legacy/lists.go#L22) |
| [`ctest_nox_common_list_getNext_425940`](legacy/ctest_lists_test.go#L25) | `a1 unsafe.Pointer` | `*nox_list_item_t` | [`nox_common_list_getNext_425940(list)`](legacy/lists.go#L13) |
| [`ctest_sub_425A60`](legacy/ctest_lists_test.go#L29) | `a1 unsafe.Pointer` | `*nox_player_team_t` | [`sub_425A60(a1)`](legacy/lists.go#L46) |
| [`ctest_sub_425BC0`](legacy/ctest_lists_test.go#L33) | `a1 unsafe.Pointer` | `*nox_player_team_t` | [`sub_425BC0(a1)`](legacy/lists.go#L50) |
| [`ctest_sub_425BE0`](legacy/ctest_lists_test.go#L37) | `a1 unsafe.Pointer` | `*nox_player_team_member_t` | [`sub_425BE0(a1)`](legacy/lists.go#L55) |
| [`ctest_sub_427C80`](legacy/ctest_lists_test.go#L41) | `a1 unsafe.Pointer` | `*int4` | [`sub_427C80(a1)`](legacy/lists.go#L63) |
| [`ctest_sub_427C80`](legacy/ctest_lists_test.go#L41) | `a2 unsafe.Pointer` | `*int4` | [`sub_427C80(a2)`](legacy/lists.go#L63) |
| [`ctest_sub_42C360`](legacy/ctest_lists_test.go#L45) | `a1 unsafe.Pointer` | `*nox_packet_t` | [`sub_42C360(this)`](legacy/lists.go#L108) |
| [`ctest_sub_42C360`](legacy/ctest_lists_test.go#L45) | `a2 unsafe.Pointer` | `*nox_packet_field_t` | [`sub_42C360(a2)`](legacy/lists.go#L108) |
| [`ctest_nox_gui_windowCopyDrawData_46AF80`](legacy/ctest_lists_test.go#L49) | `a1 unsafe.Pointer` | `*nox_window` | [`nox_gui_windowCopyDrawData_46AF80(win)`](legacy/lists.go#L114) |
| [`ctest_sub_486E90`](legacy/ctest_lists_test.go#L53) | `a1 unsafe.Pointer` | `*nox_audio_voice_t` | [`sub_486E90(a1)`](legacy/lists.go#L126) |
| [`ctest_nox_xxx_utilRect_49F930`](legacy/ctest_lists_test.go#L81) | `a1 unsafe.Pointer` | `*int4` | [`nox_xxx_utilRect_49F930(a1)`](legacy/lists.go#L205) |
| [`ctest_nox_xxx_utilRect_49F930`](legacy/ctest_lists_test.go#L81) | `a2 unsafe.Pointer` | `*int4` | [`nox_xxx_utilRect_49F930(a2)`](legacy/lists.go#L205) |
| [`ctest_nox_xxx_utilRect_49F930`](legacy/ctest_lists_test.go#L81) | `a3 unsafe.Pointer` | `*int4` | [`nox_xxx_utilRect_49F930(a3)`](legacy/lists.go#L205) |
| [`ctest_nox_common_maplist_next_4D09C0`](legacy/ctest_lists_test.go#L85) | `a1 unsafe.Pointer` | `*nox_map_list_item` | [`nox_common_maplist_next_4D09C0(list)`](legacy/lists.go#L59) |
| [`ctest_sub_9805EB`](legacy/ctest_lists_test.go#L89) | `a1 unsafe.Pointer` | `*nox_object_t` | [`sub_9805EB(unit)`](legacy/lists.go#L219) |
| [`ctest_nox_window_is_child`](legacy/ctest_lists_test.go#L93) | `a1 unsafe.Pointer` | `*nox_window` | [`nox_window_is_child(a1)`](legacy/lists.go#L231) |
| [`ctest_nox_window_is_child`](legacy/ctest_lists_test.go#L93) | `a2 unsafe.Pointer` | `*nox_window` | [`nox_window_is_child(a2)`](legacy/lists.go#L231) |

### `legacy/ctest_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctestModifNext`](legacy/ctest_test.go#L59) | `p unsafe.Pointer` | `*obj_412ae0_t` | [`nox_xxx_modifNext_4133C0(a1)`](legacy/game1.go#L65) |

### `legacy/ctest_things_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_thing_skip_AUD_414D40`](legacy/ctest_things_test.go#L9) | `a1 unsafe.Pointer` | `*nox_memfile` | [`nox_thing_skip_AUD_414D40(f)`](legacy/thing_readers.go#L32) |
| [`ctest_nox_thing_read_EDGE_414E70`](legacy/ctest_things_test.go#L13) | `a1 unsafe.Pointer` | `*nox_memfile` | [`nox_thing_read_EDGE_414E70(f)`](legacy/thing_readers.go#L48) |
| [`ctest_nox_thing_read_WALL_414F60`](legacy/ctest_things_test.go#L17) | `a1 unsafe.Pointer` | `*nox_memfile` | [`nox_thing_read_WALL_414F60(f)`](legacy/thing_readers.go#L77) |
| [`ctest_nox_thing_skip_AVNT_452B00`](legacy/ctest_things_test.go#L21) | `a1 unsafe.Pointer` | `*nox_memfile` | [`nox_thing_skip_AVNT_452B00(f)`](legacy/thing_readers.go#L122) |
| [`ctest_nox_thing_skip_AVNT_inner_452B30`](legacy/ctest_things_test.go#L25) | `a1 unsafe.Pointer` | `*nox_memfile` | [`nox_thing_skip_AVNT_inner_452B30(f)`](legacy/thing_readers.go#L127) |
| [`ctest_nox_xxx_loadVectorAnimated_44B8B0`](legacy/ctest_things_test.go#L29) | `a2 unsafe.Pointer` | `*nox_memfile` | [`nox_xxx_loadVectorAnimated_44B8B0(f)`](legacy/thing_readers.go#L152) |

### `legacy/ctest_tier2a_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_playerObserverFindGoodSlave0_4E6280`](legacy/ctest_tier2a_test.go#L57) | `a1 unsafe.Pointer` | `*nox_playerInfo` | [`nox_xxx_playerObserverFindGoodSlave0_4E6280(a1)`](legacy/tier2a.go#L151) |
| [`ctest_sub_4E7EC0`](legacy/ctest_tier2a_test.go#L61) | `a2 unsafe.Pointer` | `*nox_object_t` | [`sub_4E7EC0(item)`](legacy/tier2a.go#L175) |
| [`ctest_nox_xxx_unitsHaveSameTeam_4EC520`](legacy/ctest_tier2a_test.go#L65) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitsHaveSameTeam_4EC520(a1)`](legacy/tier2a.go#L187) |
| [`ctest_nox_xxx_unitsHaveSameTeam_4EC520`](legacy/ctest_tier2a_test.go#L65) | `a2 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_unitsHaveSameTeam_4EC520(a2)`](legacy/tier2a.go#L187) |
| [`ctest_nox_xxx_playerCanAttack_4F9C40`](legacy/ctest_tier2a_test.go#L69) | `a1 unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_playerCanAttack_4F9C40(a1)`](legacy/tier2a.go#L202) |

### `legacy/ctest_tier2b_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_nox_xxx_wnd_46ABB0`](legacy/ctest_tier2b_test.go#L69) | `a1 unsafe.Pointer` | `*nox_window` | [`nox_xxx_wnd_46ABB0(win)`](legacy/tier2b.go#L76) |

### `legacy/ctest_wave6_test.go`

| Function | Parameter | Pointer type | Destination |
|---|---|---|---|
| [`ctest_w6_sub_470F40_draw`](legacy/ctest_wave6_test.go#L115) | `w unsafe.Pointer` | `*nox_window` | [`sub_470F40_draw(win)`](legacy/globals302.go#L948) |
| [`ctest_w6_sub_53A720`](legacy/ctest_wave6_test.go#L135) | `item unsafe.Pointer` | `*nox_object_t` | [`sub_53A720(item)`](legacy/globals333.go#L283) |
| [`ctest_w6_nox_xxx_sendMsgOblivionPickup_53A9C0`](legacy/ctest_wave6_test.go#L138) | `item unsafe.Pointer` | `*nox_object_t` | [`nox_xxx_sendMsgOblivionPickup_53A9C0(item)`](legacy/globals333.go#L365) |

## Other direct test uses

These use a named layout without a matching production parameter in the scan.

### `client/audio/sample_cache_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`listClear`](client/audio/sample_cache_test.go#L62) | `head unsafe.Pointer` | `*ListItem` | 63 `(*ListItem)(head)` |
| [`listPushFront`](client/audio/sample_cache_test.go#L70) | `head unsafe.Pointer` | `*ListItem` | 71 `(*ListItem)(head)` |
| [`listPushFront`](client/audio/sample_cache_test.go#L70) | `item unsafe.Pointer` | `*ListItem` | 72 `(*ListItem)(item)` |

### `legacy/ctest_globals274_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_prot_freeList`](legacy/ctest_globals274_test.go#L9) | `headPtr uint32` | `*nox_protection_t` | 10 `(*nox_protection_t)(intPtr(int32(headPtr)))` |
| [`ctest_prot_walk`](legacy/ctest_globals274_test.go#L18) | `headPtr uint32` | `*nox_protection_t` | 19 `(*nox_protection_t)(intPtr(int32(headPtr)))` |

### `legacy/ctest_globals276_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_focus_restore`](legacy/ctest_globals276_test.go#L10) | `p1 unsafe.Pointer` | `*obj_5D4594_754088_t` | 11 `(*obj_5D4594_754088_t)(p1)` |
| [`ctest_focus_restore`](legacy/ctest_globals276_test.go#L10) | `p2 unsafe.Pointer` | `*obj_5D4594_754088_t` | 13 `(*obj_5D4594_754088_t)(p2)` |

### `legacy/ctest_globals284_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest284SetQuitMenu`](legacy/ctest_globals284_test.go#L153) | `p unsafe.Pointer` | `*nox_window` | 153 `(*nox_window)(p)` |

### `legacy/ctest_globals288_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest288SetNoxworldWindows`](legacy/ctest_globals288_test.go#L112) | `world unsafe.Pointer` | `*nox_window` | 113 `(*nox_window)(world)` |
| [`ctest288SetNoxworldWindows`](legacy/ctest_globals288_test.go#L112) | `w5004 unsafe.Pointer` | `*nox_window` | 119 `(*nox_window)(w5004)` |

### `legacy/ctest_globals312_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest312_setAnim1307732`](legacy/ctest_globals312_test.go#L41) | `p unsafe.Pointer` | `*nox_gui_animation` | 42 `(*nox_gui_animation)(p)` |

### `legacy/ctest_globals321_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g321AttachStub`](legacy/ctest_globals321_test.go#L88) | `w unsafe.Pointer` | `*nox_window` | 89 `(*nox_window)(w)` |

### `legacy/ctest_globals322_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g322SetServOptWins`](legacy/ctest_globals322_test.go#L63) | `w512 unsafe.Pointer` | `*nox_window` | 66 `(*nox_window)(w512)` |

### `legacy/ctest_globals323_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g323SetBookWins`](legacy/ctest_globals323_test.go#L45) | `unk1 unsafe.Pointer` | `*nox_window` | 46 `(*nox_window)(unk1)` |

### `legacy/ctest_globals353_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g353FreeItemSetList`](legacy/ctest_globals353_test.go#L45) | `head unsafe.Pointer` | `*nox_mapgen_itemSet_t` | 46 `(*nox_mapgen_itemSet_t)(head)` |

### `legacy/globals21_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`(*serverObjs).addAt`](legacy/globals21_test.go#L49) | `p uint32` | `*server.Object` | 51 `(*server.Object)(unsafe.Pointer(uintptr(p)))` |

## Production with one pointer type

Each parameter has one observed direct target. For example, `nox_xxx_attribContinualReplen_4E02C0` uses `a1` as a modifier. Its second parameter appears in the next section.

### `audio_ail.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_43EFD0`](audio_ail.go#L33) | `a1 unsafe.Pointer` | `*legacy.AudioVoice` | 34 `(*legacy.AudioVoice)(a1)` |
| [`sub_43EC30`](audio_ail.go#L44) | `a1 unsafe.Pointer` | `*legacy.AudioVoice` | 47 `(*legacy.AudioVoice)(a1)` |
| [`sub_43ECB0`](audio_ail.go#L65) | `a1 unsafe.Pointer` | `*legacy.AudioVoice` | 66 `(*legacy.AudioVoice)(a1)` |
| [`sub_43E940`](audio_ail.go#L85) | `a1 unsafe.Pointer` | `*audioDriverState` | 99 `(*audioDriverState)(a1)` |
| [`sub_43EA20`](audio_ail.go#L122) | `a1 unsafe.Pointer` | `*legacy.AudioChannel` | 123 `(*legacy.AudioChannel)(a1)` |
| [`sub_43ED00`](audio_ail.go#L174) | `a1p unsafe.Pointer` | `*legacy.AudioVoice` | 175 `(*legacy.AudioVoice)(a1p)` |
| [`sub_43F060`](audio_ail.go#L200) | `a1p unsafe.Pointer` | `*legacy.AudioVoice` | 201 `(*legacy.AudioVoice)(a1p)` |

### `audio_event.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`(*Server).NetUpdateRemotePlrAudioEvents`](audio_event.go#L11) | `v2 unsafe.Pointer` | `*server.PlayerUpdateData` | 30 `(*server.PlayerUpdateData)(v2)` |

### `gui_options.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4C3A90`](gui_options.go#L194) | `a3 unsafe.Pointer` | `*gui.Window` | 202 `legacy.AsWindowP(a3)` |
| [`sub_4CBE70`](gui_options.go#L219) | `a3 unsafe.Pointer` | `*gui.Window` | 227 `legacy.AsWindowP(a3)` |

### `legacy/audio_ail.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_43F010`](legacy/audio_ail.go#L84) | `a1 unsafe.Pointer` | `*AudioVoice` | 85 `(*AudioVoice)(a1)` |
| [`sub_486620`](legacy/audio_ail.go#L146) | `v unsafe.Pointer` | `*interp.TimerGroup` | 147 `(*interp.TimerGroup)(v)` |
| [`sub_486570`](legacy/audio_ail.go#L150) | `a1 unsafe.Pointer` | `*interp.TimerGroup` | 151 `(*interp.TimerGroup)(a1)` |
| [`sub_486570`](legacy/audio_ail.go#L150) | `a2 unsafe.Pointer` | `*interp.TimerGroup` | 151 `(*interp.TimerGroup)(a2)` |
| [`sub_486550`](legacy/audio_ail.go#L154) | `a1 unsafe.Pointer` | `*interp.TimerGroup` | 155 `(*interp.TimerGroup)(a1)` |
| [`sub_486520`](legacy/audio_ail.go#L158) | `a2 unsafe.Pointer` | `*interp.TimerGroup` | 159 `(*interp.TimerGroup)(a2)` |
| [`sub_486320`](legacy/audio_ail.go#L219) | `a1 unsafe.Pointer` | `*interp.Timer` | 220 `(*interp.Timer)(a1)` |
| [`sub_486350`](legacy/audio_ail.go#L224) | `p unsafe.Pointer` | `*interp.Timer` | 225 `(*interp.Timer)(p)` |
| [`sub_4863B0`](legacy/audio_ail.go#L229) | `p unsafe.Pointer` | `*interp.Timer` | 230 `(*interp.Timer)(p)` |
| [`sub_4864A0`](legacy/audio_ail.go#L249) | `a3 unsafe.Pointer` | `*interp.TimerGroup` | 250 `(*interp.TimerGroup)(a3)` |
| [`sub_486380`](legacy/audio_ail.go#L254) | `a1 unsafe.Pointer` | `*interp.Timer` | 255 `(*interp.Timer)(a1)` |
| [`sub_4862E0`](legacy/audio_ail.go#L259) | `a1 unsafe.Pointer` | `*interp.Timer` | 260 `(*interp.Timer)(a1)` |

### `legacy/cshims.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_window_call_field_94_int`](legacy/cshims.go#L70) | `w int32` | `*nox_window` | 71 `(*nox_window)(intPtr(w))` |
| [`nox_window_call_field_94_ptr`](legacy/cshims.go#L74) | `w unsafe.Pointer` | `*nox_window` | 75 `(*nox_window)(w)` |
| [`c297_call93`](legacy/cshims.go#L108) | `win unsafe.Pointer` | `*nox_window` | 109 `(*nox_window)(win)` |
| [`nox_go_call_dr300_286`](legacy/cshims.go#L219) | `dr uint32` | `*nox_drawable` | 220 `(*nox_drawable)(intPtr(int32(dr)))` |
| [`g306_localtime`](legacy/cshims.go#L386) | `p unsafe.Pointer` | `*noxSYSTEMTIME` | 387 `(*noxSYSTEMTIME)(p)` |
| [`g312_call_fn372`](legacy/cshims.go#L401) | `win uint32` | `*nox_window` | 402 `(*nox_window)(intPtr(int32(win)))` |
| [`g318_call_dmg716`](legacy/cshims.go#L444) | `a2 int32` | `*nox_object_t` | 445 `(*nox_object_t)(intPtr(a2))` |
| [`g327_call_damage`](legacy/cshims.go#L482) | `target uint32` | `*nox_object_t` | 483 `(*nox_object_t)(intPtr(int32(target)))` |
| [`g331_call_collide`](legacy/cshims.go#L501) | `a1 int32` | `*nox_object_t` | 502 `(*nox_object_t)(intPtr(a1))` |
| [`g332_call_damage`](legacy/cshims.go#L512) | `target int32` | `*nox_object_t` | 513 `(*nox_object_t)(intPtr(target))` |

### `legacy/draw.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_video_drawAnimatedImageOrCursorAt_4BE6D0`](legacy/draw.go#L287) | `a1 int` | `*ImageRef` | 288 `AsImageRefP(unsafe.Pointer(uintptr(a1)))` |

### `legacy/game1_1.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_teamCheckSmth_418C60`](legacy/game1_1.go#L23) | `a1 int32` | `*server.Team` | 27 `(*server.Team)(intPtr(a1))` |
| [`nox_xxx_servObjectHasTeam_419130`](legacy/game1_1.go#L37) | `a1 int32` | `*server.ObjectTeam` | 41 `(*server.ObjectTeam)(intPtr(a1))` |
| [`nox_xxx_servCompareTeams_419150`](legacy/game1_1.go#L44) | `a1 int32` | `*server.ObjectTeam` | 48 `(*server.ObjectTeam)(intPtr(a1))` |
| [`nox_xxx_servCompareTeams_419150`](legacy/game1_1.go#L44) | `a2 int32` | `*server.ObjectTeam` | 49 `(*server.ObjectTeam)(intPtr(a2))` |
| [`nox_xxx_setNPCVoiceSet_424320`](legacy/game1_1.go#L60) | `a1 int32` | `*server.Object` | 65 `AsObjectP(p)` |
| [`bitReaderInit`](legacy/game1_1.go#L79) | `st unsafe.Pointer` | `*bitStream` | 80 `(*bitStream)(st)` |
| [`bitWriterInit`](legacy/game1_1.go#L87) | `st unsafe.Pointer` | `*bitStream` | 88 `(*bitStream)(st)` |
| [`bitStreamNext`](legacy/game1_1.go#L95) | `p unsafe.Pointer` | `*bitStream` | 96 `(*bitStream)(p)` |
| [`sub_425770`](legacy/game1_1.go#L158) | `a1 unsafe.Pointer` | `*listNode` | 159 `(*listNode)(a1)` |
| [`sub_4258C0`](legacy/game1_1.go#L167) | `a1 **uint32` | `*listNode` | 170 `(*listNode)(unsafe.Pointer(a1))` |
| [`sub_425900`](legacy/game1_1.go#L183) | `a1 *uint32` | `*listNode` | 185 `(*listNode)(unsafe.Pointer(a1))` |
| [`sub_425900`](legacy/game1_1.go#L183) | `a2 *uint32` | `*listNode` | 186 `(*listNode)(unsafe.Pointer(a2))` |
| [`nox_common_list_remove_425920`](legacy/game1_1.go#L194) | `a1 unsafe.Pointer` | `*listNode` | 195 `(*listNode)(a1)` |
| [`sub_425960`](legacy/game1_1.go#L202) | `a1 int32` | `*listNode` | 203 `(*listNode)(intPtr(a1))` |
| [`MonsterInjuredSound`](legacy/game1_1.go#L223) | `set unsafe.Pointer` | `*monsterSoundSet` | 224 `(*monsterSoundSet)(set)` |

### `legacy/game1_2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_435120`](legacy/game1_2.go#L83) | `a1 unsafe.Pointer` | `*paletteRGBXGame12` | 85 `(*paletteRGBXGame12)(a1)` |
| [`sub_435120`](legacy/game1_2.go#L83) | `a2 unsafe.Pointer` | `*paletteRGBGame12` | 86 `(*paletteRGBGame12)(a2)` |
| [`sub_435150`](legacy/game1_2.go#L92) | `a1 *uint8` | `*paletteRGBGame12` | 94 `(*paletteRGBGame12)(unsafe.Pointer(a1))` |
| [`sub_435150`](legacy/game1_2.go#L92) | `a2 *int8` | `*paletteRGBXGame12` | 95 `(*paletteRGBXGame12)(unsafe.Pointer(a2))` |
| [`nox_xxx_wnd_46AD60`](legacy/game1_2.go#L145) | `a1 int32` | `*gui.Window` | 149 `AsWindowP(intPtr(a1))` |
| [`nox_xxx_wndClearFlag_46AD80`](legacy/game1_2.go#L154) | `a1 int32` | `*gui.Window` | 158 `AsWindowP(intPtr(a1))` |
| [`nox_xxx_wndGetFlags_46ADA0`](legacy/game1_2.go#L163) | `a1 int32` | `*gui.Window` | 167 `AsWindowP(intPtr(a1))` |
| [`nox_xxx_wnd_46B280`](legacy/game1_2.go#L170) | `a1 int32` | `*gui.Window` | 174 `AsWindowP(intPtr(a1))` |

### `legacy/game2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4526D0`](legacy/game2.go#L30) | `a1 int32` | `*nox_audio_voice_t` | 31 `(*nox_audio_voice_t)(intPtr(a1))` |
| [`sub_452E90`](legacy/game2.go#L35) | `a2 int32` | `*soundInstance` | 41 `(*soundInstance)(intPtr(a2))` |
| [`sub_452F10`](legacy/game2.go#L60) | `a1 int32` | `*soundInstance` | 62 `(*soundInstance)(intPtr(a1))` |
| [`nox_xxx_spriteSetActiveMB_45A990_drawable`](legacy/game2.go#L129) | `a1 int32` | `*client.Drawable` | 130 `AsDrawableP(intPtr(a1))` |
| [`nox_xxx_spriteSetFrameMB_45AB80`](legacy/game2.go#L134) | `a1 int32` | `*client.Drawable` | 136 `AsDrawableP(p)` |
| [`sub_45F500`](legacy/game2.go#L149) | `a2 int32` | `*quickBar` | 151 `(*quickBar)(intPtr(a2))` |

### `legacy/game2_1.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4622E0`](legacy/game2_1.go#L15) | `a1 int32` | `*client.Drawable` | 16 `(*client.Drawable)(intPtr(a1))` |
| [`sub_46AE10`](legacy/game2_1.go#L66) | `a1 int32` | `*gui.Window` | 70 `(*gui.Window)(intPtr(a1))` |
| [`nox_xxx_wndSetOffsetMB_46AE40`](legacy/game2_1.go#L74) | `a1 int32` | `*gui.Window` | 78 `(*gui.Window)(intPtr(a1))` |
| [`nox_xxx_wndSetIcon_46AE60`](legacy/game2_1.go#L82) | `a1 int32` | `*gui.Window` | 86 `(*gui.Window)(intPtr(a1))` |
| [`nox_xxx_wndSetIconLit_46AEA0`](legacy/game2_1.go#L90) | `a1 int32` | `*gui.Window` | 94 `(*gui.Window)(intPtr(a1))` |
| [`sub_46AEC0`](legacy/game2_1.go#L98) | `a1 int32` | `*gui.Window` | 102 `(*gui.Window)(intPtr(a1))` |
| [`sub_46AF40`](legacy/game2_1.go#L106) | `a1 unsafe.Pointer` | `*gui.Window` | 110 `(*gui.Window)(a1)` |

### `legacy/game2_2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_486640`](legacy/game2_2.go#L68) | `a1 unsafe.Pointer` | `*interp.TimerGroup` | 70 `(*interp.TimerGroup)(a1)` |
| [`sub_487D00`](legacy/game2_2.go#L82) | `a1 *uint32` | `*AudioFormat` | 84 `(*AudioFormat)(unsafe.Pointer(a1))` |
| [`sub_487D60`](legacy/game2_2.go#L93) | `a1 int32` | `*AudioFormat` | 94 `(*AudioFormat)(intPtr(a1))` |

### `legacy/game3.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4A4800`](legacy/game3.go#L34) | `a1 int32` | `*gui.ScrollListBoxData` | 37 `(*gui.ScrollListBoxData)(intPtr(a1))` |

### `legacy/game3_1.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4BD650`](legacy/game3_1.go#L68) | `a1 int32` | `*refCountRec` | 69 `(*refCountRec)(intPtr(a1))` |
| [`sub_4BD660`](legacy/game3_1.go#L73) | `a1 int32` | `*refCountRec` | 74 `(*refCountRec)(intPtr(a1))` |
| [`sub_4BD680`](legacy/game3_1.go#L83) | `a1 int32` | `*refCountRec` | 84 `(*refCountRec)(intPtr(a1))` |
| [`sub_4BDB20`](legacy/game3_1.go#L91) | `a1 int32` | `*nox_audio_voice_t` | 92 `(*nox_audio_voice_t)(intPtr(a1))` |
| [`sub_4BDB30`](legacy/game3_1.go#L96) | `a1 int32` | `*nox_audio_voice_t` | 97 `(*nox_audio_voice_t)(intPtr(a1))` |
| [`tradeIndex`](legacy/game3_1.go#L117) | `a1 int32` | `*shopGridSlot281` | 118 `(*shopGridSlot281)(intPtr(a1))` |
| [`sub_4C1710`](legacy/game3_1.go#L127) | `a1 int32` | `*shopGridSlot281` | 128 `(*shopGridSlot281)(intPtr(a1))` |
| [`sub_4C1760`](legacy/game3_1.go#L143) | `a1 int32` | `*shopGridSlot281` | 144 `(*shopGridSlot281)(intPtr(a1))` |

### `legacy/game3_2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4D3C80`](legacy/game3_2.go#L55) | `a1 *uint32` | `*mapCorners` | 58 `(*mapCorners)(unsafe.Pointer(a1))` |
| [`playerStat`](legacy/game3_2.go#L135) | `a1 int32` | `*server.Object` | 136 `AsObjectP(intPtr(a1))` |
| [`sub_4D60E0`](legacy/game3_2.go#L156) | `a1 int32` | `*server.Object` | 158 `AsObjectP(p)` |
| [`nox_xxx_changeScore_4D8E90`](legacy/game3_2.go#L197) | `a1 int32` | `*server.Object` | 199 `AsObjectP(p)` |
| [`nox_xxx_playerSubLessons_4D8EC0`](legacy/game3_2.go#L207) | `a1 int32` | `*server.Object` | 209 `AsObjectP(p)` |
| [`sub_4DA5C0`](legacy/game3_2.go#L217) | `a1 int32` | `*server.Object` | 220 `AsObjectP(p)` |
| [`sub_4DA660`](legacy/game3_2.go#L239) | `a1 int32` | `*server.Object` | 242 `AsObjectP(p)` |
| [`nox_xxx_inversionEffect_4E03D0`](legacy/game3_2.go#L290) | `a1 int32` | `*spellEffectArg` | 291 `(*spellEffectArg)(intPtr(a1))` |
| [`nox_xxx_gripEffect_4E0480`](legacy/game3_2.go#L295) | `a1 int32` | `*spellEffectArg` | 296 `(*spellEffectArg)(intPtr(a1))` |
| [`sub_4E1400`](legacy/game3_2.go#L300) | `a1 int32` | `*server.Object` | 302 `AsObjectP(intPtr(a1))` |
| [`sub_4E1400`](legacy/game3_2.go#L300) | `a2 *uint32` | `*server.Object` | 309 `AsObjectP(unsafe.Pointer(a2))` |
| [`sub_4E1470`](legacy/game3_2.go#L328) | `a1 int32` | `*server.Object` | 333 `AsObjectP(p)` |
| [`nox_xxx_itemApplyDefendEffect2_4E1320`](legacy/game3_2.go#L339) | `a1 int32` | `*server.Object` | 351 `AsObjectP(intPtr(a1))` |

### `legacy/game3_3.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4E7700`](legacy/game3_3.go#L69) | `a1 int32` | `*server.Object` | 70 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_inventoryGetFirst_4E7980`](legacy/game3_3.go#L83) | `a1 int32` | `*server.Object` | 84 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_inventoryGetNext_4E7990`](legacy/game3_3.go#L87) | `a1 int32` | `*server.Object` | 91 `AsObjectP(intPtr(a1))` |
| [`sub_4E7BC0`](legacy/game3_3.go#L94) | `a1 int32` | `*server.Object` | 98 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_unitCountSlaves_4E7CF0`](legacy/game3_3.go#L101) | `a1 int32` | `*server.Object` | 106 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_inventoryCountObjects_4E7D30`](legacy/game3_3.go#L114) | `a1 int32` | `*server.Object` | 119 `AsObjectP(intPtr(a1))` |
| [`sub_4E7DE0`](legacy/game3_3.go#L127) | `a1 int32` | `*server.Object` | 128 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_collidePentagram_4EAB20`](legacy/game3_3.go#L148) | `a1 int32` | `*server.Object` | 149 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_collideSign_4EAB40`](legacy/game3_3.go#L153) | `a1 int32` | `*server.Object` | 155 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_collideSign_4EAB40`](legacy/game3_3.go#L153) | `a2 int32` | `*server.Object` | 154 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_playerObserverFindGoodSlave2_4EC3E0`](legacy/game3_3.go#L168) | `a1 int32` | `*server.Object` | 172 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_playerObserverFindGoodSlave_4EC420`](legacy/game3_3.go#L175) | `a1 int32` | `*server.Object` | 176 `AsObjectP(intPtr(a1))` |
| [`sub_4ECDE0`](legacy/game3_3.go#L202) | `a1 *uint32` | `*legacyChain` | 203 `(*legacyChain)(unsafe.Pointer(a1))` |
| [`sub_4ECDE0`](legacy/game3_3.go#L202) | `a2 int32` | `*legacyLink` | 203 `(*legacyLink)(intPtr(a2))` |
| [`sub_4ECE10`](legacy/game3_3.go#L215) | `a1 *uint32` | `*legacyChain` | 216 `(*legacyChain)(unsafe.Pointer(a1))` |
| [`sub_4ECE10`](legacy/game3_3.go#L215) | `a2 int32` | `*legacyLink` | 216 `(*legacyLink)(intPtr(a2))` |
| [`nox_xxx_unitDropCheckSome_4EDCD0`](legacy/game3_3.go#L230) | `a1 int32` | `*server.Object` | 232 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_unitDropCheckSome_4EDCD0`](legacy/game3_3.go#L230) | `a2 int32` | `*server.Object` | 231 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_playerHP_4EE730`](legacy/game3_3.go#L235) | `a1 int32` | `*server.Object` | 236 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_unitGetMaxHP_4EE7A0`](legacy/game3_3.go#L257) | `a1 int32` | `*server.Object` | 261 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_unitSetMaxHP_4EE7C0`](legacy/game3_3.go#L268) | `a1 int32` | `*server.Object` | 272 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_unitGetOldMana_4EEC80`](legacy/game3_3.go#L279) | `unit int32` | `*server.Object` | 283 `AsObjectP(intPtr(unit))` |
| [`nox_xxx_playerGetMaxMana_4EECB0`](legacy/game3_3.go#L293) | `unit int32` | `*server.Object` | 294 `AsObjectP(intPtr(unit))` |
| [`nox_xxx_playerSetMaxMana_4EECD0`](legacy/game3_3.go#L300) | `unit int32` | `*server.Object` | 301 `AsObjectP(intPtr(unit))` |
| [`nox_xxx_unitSparkInit_4F0390`](legacy/game3_3.go#L309) | `a1 int32` | `*server.Object` | 313 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_unitBoulderInit_4F0420`](legacy/game3_3.go#L318) | `a1 *uint32` | `*server.Object` | 319 `AsObjectP(unsafe.Pointer(a1))` |

### `legacy/game4.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_equipedItemByCode_4F7920`](legacy/game4.go#L12) | `a1 int32` | `*server.Object` | 13 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_unitGetStrength_4F9FD0`](legacy/game4.go#L49) | `a1 int32` | `*server.Object` | 54 `AsObjectP(p)` |
| [`nox_xxx_mobMorphFromPlayer_4FAAC0`](legacy/game4.go#L81) | `a1 *uint32` | `*server.Object` | 82 `(*server.Object)(unsafe.Pointer(a1))` |
| [`nox_xxx_mobMorphToPlayer_4FAAF0`](legacy/game4.go#L91) | `a1 *uint32` | `*server.Object` | 92 `(*server.Object)(unsafe.Pointer(a1))` |
| [`nox_xxx_monsterActionToPlrState_4FABC0`](legacy/game4.go#L101) | `a1 int32` | `*server.Object` | 102 `(*server.Object)(intPtr(a1))` |

### `legacy/game4_1.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_monsterIsActionScheduled_50A090`](legacy/game4_1.go#L27) | `a1 int32` | `*server.Object` | 29 `AsObjectP(intPtr(a1))` |
| [`sub_515C80`](legacy/game4_1.go#L48) | `a1 int32` | `*server.Object` | 50 `AsObjectP(p)` |
| [`sub_51D300`](legacy/game4_1.go#L58) | `a1 int32` | `*server.Waypoint` | 61 `asWaypoint(intPtr(a1))` |
| [`sub_51D300`](legacy/game4_1.go#L58) | `a2 int32` | `*server.Waypoint` | 71 `asWaypoint(intPtr(a2))` |

### `legacy/game4_2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_528950`](legacy/game4_2.go#L22) | `a1 int32` | `*server.Object` | 23 `AsObjectP(intPtr(a1))` |
| [`sub_52BA70`](legacy/game4_2.go#L42) | `a1 int32` | `*server.Object` | 49 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_isObjectMovable_52E020`](legacy/game4_2.go#L72) | `a1 int32` | `*server.Object` | 74 `AsObjectP(p)` |
| [`sub_52F650`](legacy/game4_2.go#L80) | `a1 int32` | `*server.DurSpell` | 81 `asDurSpell(intPtr(a1))` |

### `legacy/game4_3.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_530250`](legacy/game4_3.go#L14) | `a1 int32` | `*server.DurSpell` | 15 `asDurSpell(intPtr(a1))` |
| [`sub_5319E0`](legacy/game4_3.go#L24) | `a1 int32` | `*server.DurSpell` | 29 `asDurSpell(intPtr(a1))` |
| [`sub_534020`](legacy/game4_3.go#L38) | `a1 int32` | `*server.Object` | 39 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_monsterCanShoot_534280`](legacy/game4_3.go#L42) | `a1 int32` | `*server.Object` | 44 `AsObjectP(p)` |
| [`nox_xxx_monsterHasShield_5342C0`](legacy/game4_3.go#L51) | `a1 int32` | `*server.Object` | 53 `AsObjectP(p)` |
| [`monsterAction`](legacy/game4_3.go#L66) | `a1 int32` | `*server.Object` | 67 `AsObjectP(intPtr(a1))` |
| [`sub_534710`](legacy/game4_3.go#L79) | `a1 int32` | `*server.Object` | 80 `AsObjectP(intPtr(a1))` |
| [`sub_534750`](legacy/game4_3.go#L86) | `a1 int32` | `*server.Object` | 87 `AsObjectP(intPtr(a1))` |
| [`sub_534780`](legacy/game4_3.go#L96) | `a1 int32` | `*server.Object` | 97 `AsObjectP(intPtr(a1))` |
| [`sub_5347C0`](legacy/game4_3.go#L110) | `a1 int32` | `*server.Object` | 112 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_isNotPoisoned_5347F0`](legacy/game4_3.go#L120) | `a1 int32` | `*server.Object` | 121 `AsObjectP(intPtr(a1))` |
| [`sub_537580`](legacy/game4_3.go#L124) | `a1 int32` | `*server.Object` | 125 `AsObjectP(intPtr(a1))` |
| [`sub_537750`](legacy/game4_3.go#L128) | `a1 int32` | `*server.Object` | 132 `AsObjectP(intPtr(a1))` |
| [`sub_53B300`](legacy/game4_3.go#L135) | `a1 int32` | `*server.Object` | 137 `AsObjectP(p)` |
| [`nox_xxx_rechargeItem_53C520`](legacy/game4_3.go#L147) | `a1 int32` | `*server.Object` | 148 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_armorHaveSameSubclass_53E7B0`](legacy/game4_3.go#L166) | `a1 int32` | `*server.Object` | 167 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_armorHaveSameSubclass_53E7B0`](legacy/game4_3.go#L166) | `a2 int32` | `*server.Object` | 168 `AsObjectP(intPtr(a2))` |
| [`sub_544F70`](legacy/game4_3.go#L184) | `a1 int32` | `*server.Object` | 185 `AsObjectP(intPtr(a1))` |

### `legacy/game5.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_545790`](legacy/game5.go#L12) | `a1 int32` | `*server.Object` | 13 `AsObjectP(intPtr(a1))` |
| [`sub_5457C0`](legacy/game5.go#L19) | `a1 int32` | `*server.Object` | 20 `AsObjectP(intPtr(a1))` |
| [`sub_545B00`](legacy/game5.go#L25) | `a1 int32` | `*server.MonsterUpdateData` | 28 `asMonsterUpdate(p)` |
| [`sub_5485B0`](legacy/game5.go#L43) | `a1 int32` | `*server.Object` | 44 `AsObjectP(intPtr(a1))` |
| [`sub_5485B0`](legacy/game5.go#L43) | `a2 int32` | `*server.Object` | 45 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_createTrigger_54CA60`](legacy/game5.go#L59) | `a1 int32` | `*server.Object` | 60 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_createMonsterGen_54CA90`](legacy/game5.go#L65) | `a1 int32` | `*server.Object` | 66 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_createRewardMarker_54CAC0`](legacy/game5.go#L76) | `a1 int32` | `*server.Object` | 77 `AsObjectP(intPtr(a1))` |

### `legacy/game5_2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netGetUnitCodeCli_578B00`](legacy/game5_2.go#L42) | `a1 int32` | `*client.Drawable` | 47 `AsDrawableP(p)` |
| [`nox_xxx_waypointNext_579870`](legacy/game5_2.go#L65) | `a1 int32` | `*server.Waypoint` | 69 `asWaypoint(intPtr(a1))` |
| [`sub_5798A0`](legacy/game5_2.go#L72) | `a1 int32` | `*server.Waypoint` | 76 `asWaypoint(intPtr(a1))` |
| [`nox_xxx_cliGenerateAlias_57B9A0`](legacy/game5_2.go#L93) | `a1 int32` | `*aliasEntGame52` | 96 `(*aliasEntGame52)(intPtr(a1))` |
| [`sub_57BA10`](legacy/game5_2.go#L115) | `a1 int32` | `*aliasEntGame52` | 116 `(*aliasEntGame52)(intPtr(a1))` |

### `legacy/globals1.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_424CB0`](legacy/globals1.go#L126) | `a1 int32` | `*nox_object_t` | 132 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals3.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_451FE0`](legacy/globals3.go#L25) | `a1 int32` | `*soundInstance` | 27 `(*soundInstance)(intPtr(a1))` |
| [`sub_4522A0`](legacy/globals3.go#L60) | `a1 int32` | `*soundEvent` | 64 `(*soundEvent)(intPtr(a1))` |

### `legacy/globals6.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spriteScanForShield_4B81E0`](legacy/globals6.go#L40) | `a1 int32` | `*client.Drawable` | 44 `AsDrawableP(intPtr(a1))` |

### `legacy/globals7.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_sentryUpdateList_510FD0`](legacy/globals7.go#L129) | `a1 *uint32` | `*server.Object` | 133 `AsObjectP(p)` |

### `legacy/globals9.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spellBoxPointToWnd_45DE60`](legacy/globals9.go#L72) | `a1 int32` | `*quickBar` | 75 `(*quickBar)(intPtr(a1))` |
| [`sub_463370`](legacy/globals9.go#L84) | `a1 *uint32` | `*nox_window` | 87 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_wndPointInWnd_46AAB0`](legacy/globals9.go#L95) | `a1 *uint32` | `*nox_window` | 98 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_wndScrollBoxDraw_4B5620`](legacy/globals9.go#L133) | `a1 *uint32` | `*nox_window` | 135 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_5375A0`](legacy/globals9.go#L179) | `a1 int32` | `*server.Object` | 182 `AsObjectP(p)` |
| [`sub_548860`](legacy/globals9.go#L206) | `a1 int32` | `*server.Object` | 209 `AsObjectP(intPtr(a1))` |

### `legacy/globals10.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4798A0`](legacy/globals10.go#L198) | `a1 *uint32` | `*int2` | 209 `(*int2)(unsafe.Pointer(a1))` |

### `legacy/globals12.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_500790`](legacy/globals12.go#L80) | `lpMem unsafe.Pointer` | `*nox_journalQuest_t` | 81 `(*nox_journalQuest_t)(lpMem)` |

### `legacy/globals16.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_431700`](legacy/globals16.go#L93) | `a1 *uint64` | `*nox_screenParticle` | 94 `(*nox_screenParticle)(unsafe.Pointer(a1))` |
| [`sub_50E140`](legacy/globals16.go#L175) | `a1 int32` | `*server.Object` | 184 `AsObjectP(intPtr(a1))` |

### `legacy/globals19.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_543E60`](legacy/globals19.go#L98) | `a1 int32` | `*subtileNode` | 101 `(*subtileNode)(intPtr(a1))` |
| [`nox_xxx_tile_543C50`](legacy/globals19.go#L113) | `a1 *uint32` | `*subtileNode` | 117 `(*subtileNode)(unsafe.Pointer(a1))` |
| [`sub_51DA70`](legacy/globals19.go#L196) | `a3 int32` | `*tilePlacement` | 199 `(*tilePlacement)(intPtr(a3))` |
| [`sub_543BC0`](legacy/globals19.go#L276) | `a5 int32` | `*tilePlacement` | 292 `(*tilePlacement)(intPtr(a5))` |

### `legacy/globals20.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`droppableItem`](legacy/globals20.go#L35) | `a1 int32` | `*server.Object` | 43 `AsObjectP(intPtr(a1))` |
| [`sub_4C2DD0`](legacy/globals20.go#L85) | `a1 int32` | `*summonSlotRec` | 89 `(*summonSlotRec)(intPtr(a1))` |
| [`sub_4C2D90`](legacy/globals20.go#L107) | `a1 int32` | `*summonSlotRec` | 108 `(*summonSlotRec)(intPtr(a1))` |

### `legacy/globals22.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`winAt`](legacy/globals22.go#L13) | `v uint32` | `*nox_window` | 14 `(*nox_window)(intPtr(int32(v)))` |

### `legacy/globals24.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_46AD20`](legacy/globals24.go#L126) | `a1 *uint32` | `*nox_window` | 129 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_4A61E0`](legacy/globals24.go#L174) | `a1 *uint32` | `*windowWidgetInt24` | 203 `(*windowWidgetInt24)(unsafe.Pointer(a1))` |

### `legacy/globals27.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`voterInfo`](legacy/globals27.go#L21) | `unit unsafe.Pointer` | `*server.Object` | 22 `AsObjectP(unit)` |
| [`sub_506A20`](legacy/globals27.go#L55) | `a2 int32` | `*server.Object` | 57 `AsObjectP(intPtr(a2))` |
| [`sub_506DE0`](legacy/globals27.go#L113) | `a1 int32` | `*server.Object` | 115 `AsObjectP(intPtr(a1))` |
| [`unvotePlayer`](legacy/globals27.go#L181) | `a1 int32` | `*server.Object` | 182 `AsObjectP(intPtr(a1))` |

### `legacy/globals28.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`unitCode`](legacy/globals28.go#L20) | `p unsafe.Pointer` | `*nox_object_t` | 21 `(*nox_object_t)(p)` |
| [`unitPlayerInfo`](legacy/globals28.go#L25) | `unit unsafe.Pointer` | `*server.Object` | 26 `AsObjectP(unit)` |
| [`sub_4D6A20`](legacy/globals28.go#L50) | `a2 int32` | `*server.Object` | 51 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_netReportAnimFrame_4D81F0`](legacy/globals28.go#L75) | `a2 *uint32` | `*server.Object` | 77 `AsObjectP(p)` |
| [`nox_xxx_netReportXStatus_4D8230`](legacy/globals28.go#L80) | `a2 *uint32` | `*server.Object` | 82 `AsObjectP(p)` |
| [`nox_xxx_netReportPlrStatus_4D8270`](legacy/globals28.go#L85) | `a1 int32` | `*server.Object` | 87 `AsObjectP(p)` |
| [`nox_xxx_netReportTotalHealth_4D85C0`](legacy/globals28.go#L98) | `a2 *uint32` | `*server.Object` | 100 `AsObjectP(p)` |
| [`nox_xxx_netReportUnitCurrentHP_4D8620`](legacy/globals28.go#L109) | `a2 *uint32` | `*server.Object` | 111 `AsObjectP(p)` |
| [`nox_xxx_netSendTeam_4D8670`](legacy/globals28.go#L119) | `a2 *uint32` | `*server.Object` | 122 `AsObjectP(p)` |
| [`nox_xxx_netReportStamina_4D8800`](legacy/globals28.go#L149) | `a2 int32` | `*server.Object` | 151 `AsObjectP(p)` |
| [`sub_4D8840`](legacy/globals28.go#L157) | `a2 int32` | `*server.Object` | 158 `AsObjectP(intPtr(a2))` |
| [`sub_4D8870`](legacy/globals28.go#L161) | `a2 int32` | `*server.Object` | 163 `AsObjectP(p)` |
| [`nox_xxx_servSendStats_4D8990`](legacy/globals28.go#L169) | `a2 int32` | `*server.Object` | 171 `AsObjectP(p)` |
| [`nox_xxx_netSendDMWinner_4D8B90`](legacy/globals28.go#L191) | `a1 int32` | `*server.Object` | 194 `AsObjectP(intPtr(a1))` |
| [`teamOf`](legacy/globals28.go#L203) | `a1 int32` | `*server.Team` | 207 `asTeamP(intPtr(a1))` |
| [`nox_xxx_netFlagballWinner_4D8C40`](legacy/globals28.go#L214) | `a1 int32` | `*server.Team` | 215 `asTeamP(intPtr(a1))` |
| [`nox_xxx_scavengerHuntReport_4D8CD0`](legacy/globals28.go#L222) | `a1 int32` | `*server.Object` | 224 `AsObjectP(p)` |

### `legacy/globals29.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netReportEnchant_4D8F90`](legacy/globals29.go#L8) | `a2 *uint32` | `*server.Object` | 10 `AsObjectP(p)` |
| [`nox_xxx_netReportObjHidden_4D8FD0`](legacy/globals29.go#L13) | `a2 *uint32` | `*server.Object` | 15 `AsObjectP(p)` |
| [`nox_xxx_netFxShield_0_4D9200`](legacy/globals29.go#L25) | `a2 int32` | `*server.Object` | 26 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_netSendJournalUpdate_4D9500`](legacy/globals29.go#L64) | `a2 int32` | `*nox_playerInfo_journal` | 65 `(*nox_playerInfo_journal)(intPtr(a2))` |
| [`sub_4D9D60`](legacy/globals29.go#L121) | `a2 int32` | `*server.Object` | 123 `AsObjectP(p)` |
| [`sub_4D9DF0`](legacy/globals29.go#L126) | `a2 int32` | `*server.Object` | 127 `AsObjectP(intPtr(a2))` |
| [`sub_4D9E30`](legacy/globals29.go#L130) | `a2 int32` | `*server.Object` | 131 `AsObjectP(intPtr(a2))` |

### `legacy/globals30.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netChangeTeamID_419090`](legacy/globals30.go#L14) | `a1 int32` | `*server.Team` | 19 `asTeamP(p)` |
| [`unitPlayerOf`](legacy/globals30.go#L26) | `a1 int32` | `*server.Object` | 27 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_netSendRewardNotify_4FAD50`](legacy/globals30.go#L33) | `a3 int32` | `*server.Object` | 52 `AsObjectP(intPtr(a3))` |
| [`nox_xxx_netNotifyPlayerDied_54DF00`](legacy/globals30.go#L86) | `a1 int32` | `*server.Object` | 87 `AsObjectP(intPtr(a1))` |

### `legacy/globals35.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netSendInterestingId_4D7BE0`](legacy/globals35.go#L9) | `a1 int32` | `*server.Object` | 11 `AsObjectP(p)` |

### `legacy/globals36.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`itemMods`](legacy/globals36.go#L15) | `item unsafe.Pointer` | `*server.Object` | 16 `AsObjectP(item)` |
| [`holderCode`](legacy/globals36.go#L29) | `item unsafe.Pointer` | `*server.Object` | 30 `AsObjectP(item)` |
| [`nox_xxx_netMonitorCreature_4D9250`](legacy/globals36.go#L97) | `a2 int32` | `*server.Object` | 99 `AsObjectP(p)` |
| [`manaMsg`](legacy/globals36.go#L105) | `a2 int32` | `*server.Object` | 107 `AsObjectP(p)` |

### `legacy/globals37.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netReportTeamBase_4D92D0`](legacy/globals37.go#L13) | `a2 int32` | `*server.Object` | 21 `AsObjectP(p)` |
| [`nox_xxx_wallSendDestroyed_4DF0A0`](legacy/globals37.go#L36) | `a1 int32` | `*server.Wall` | 38 `(*server.Wall)(intPtr(a1))` |
| [`nox_xxx_sendAllPlayerIDs_4DE270`](legacy/globals37.go#L45) | `a1 int32` | `*server.Player` | 50 `AsPlayerP(pi)` |
| [`sub_4DF120`](legacy/globals37.go#L58) | `a1 unsafe.Pointer` | `*server.Wall` | 59 `(*server.Wall)(a1)` |
| [`sub_4DF180`](legacy/globals37.go#L62) | `a1 unsafe.Pointer` | `*server.Wall` | 63 `(*server.Wall)(a1)` |

### `legacy/globals38.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4E8390`](legacy/globals38.go#L32) | `a1 int32` | `*server.Object` | 33 `AsObjectP(intPtr(a1))` |

### `legacy/globals39.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`hasChild`](legacy/globals39.go#L47) | `a1 int32` | `*server.Object` | 48 `AsObjectP(intPtr(a1))` |

### `legacy/globals40.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4EB9B0`](legacy/globals40.go#L78) | `a1 int32` | `*server.Object` | 80 `AsObjectP(intPtr(a1))` |
| [`sub_4EB9B0`](legacy/globals40.go#L78) | `a2 int32` | `*nox_object_t` | 83 `(*nox_object_t)(intPtr(a2))` |
| [`sub_4ECBD0`](legacy/globals40.go#L137) | `a1 int32` | `*server.Object` | 139 `AsObjectP(p)` |

### `legacy/globals41.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F7DB0`](legacy/globals41.go#L19) | `a1 int32` | `*server.Object` | 22 `AsObjectP(p)` |
| [`sub_500CA0`](legacy/globals41.go#L29) | `a2 int32` | `*server.Object` | 30 `AsObjectP(intPtr(a2))` |

### `legacy/globals42.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_506C90`](legacy/globals42.go#L8) | `a2 int32` | `*server.Object` | 10 `AsObjectP(intPtr(a2))` |

### `legacy/globals43.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_509D80`](legacy/globals43.go#L106) | `a1 int32` | `*server.Player` | 109 `(*server.Player)(intPtr(a1))` |

### `legacy/globals44.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_sendAllClientStatus_4175C0`](legacy/globals44.go#L57) | `a1 int32` | `*server.Player` | 66 `AsPlayerP(intPtr(a1))` |
| [`nox_xxx_comJournalEntryUpdate_427720`](legacy/globals44.go#L87) | `a1 int32` | `*server.Object` | 91 `AsObjectP(intPtr(a1))` |

### `legacy/globals47.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`typeOf`](legacy/globals47.go#L13) | `a1 int32` | `*server.Object` | 14 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_unitIsZombie_534A40`](legacy/globals47.go#L25) | `a1 int32` | `*server.Object` | 30 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_unitIsMagicMissile_540B60`](legacy/globals47.go#L33) | `a1 int32` | `*server.Object` | 36 `AsObjectP(p)` |
| [`sub_532880`](legacy/globals47.go#L53) | `a1 int32` | `*server.Object` | 54 `AsObjectP(intPtr(a1))` |

### `legacy/globals51.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_457120`](legacy/globals51.go#L41) | `a1 int32` | `*server.Team` | 43 `asTeamP(intPtr(a1))` |
| [`sub_479880`](legacy/globals51.go#L104) | `a1 *uint32` | `*int2` | 105 `(*int2)(unsafe.Pointer(a1))` |

### `legacy/globals52.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mapGetTypeMB_4CFFA0`](legacy/globals52.go#L27) | `a1 unsafe.Pointer` | `*mapHeader52` | 28 `(*mapHeader52)(a1)` |
| [`sub_4CFFC0`](legacy/globals52.go#L31) | `a1 int32` | `*mapListItem52` | 32 `(*mapListItem52)(intPtr(a1))` |
| [`sub_4E6BD0`](legacy/globals52.go#L125) | `a1 int32` | `*server.Object` | 128 `AsObjectP(p)` |

### `legacy/globals55.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F0490`](legacy/globals55.go#L22) | `a1 int32` | `*server.Object` | 25 `AsObjectP(p)` |
| [`sub_435690`](legacy/globals55.go#L100) | `a1 *uint32` | `*pair55` | 101 `(*pair55)(unsafe.Pointer(a1))` |

### `legacy/globals56.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_469B90`](legacy/globals56.go#L73) | `a1 *int32` | `*rgb56` | 75 `(*rgb56)(unsafe.Pointer(a1))` |

### `legacy/globals57.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sameTeam`](legacy/globals57.go#L10) | `a1 int32` | `*nox_object_t` | 11 `(*nox_object_t)(intPtr(a1))` |
| [`sameTeam`](legacy/globals57.go#L10) | `a2 int32` | `*nox_object_t` | 11 `(*nox_object_t)(intPtr(a2))` |
| [`sub_54E730`](legacy/globals57.go#L14) | `a1 int32` | `*server.Object` | 21 `AsObjectP(p1)` |
| [`sub_519710`](legacy/globals57.go#L68) | `a1 unsafe.Pointer` | `*server.PlayerUpdateData` | 71 `asPlayerUpdate(a1)` |

### `legacy/globals58.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_playerCanTalkMB_57A160`](legacy/globals58.go#L54) | `a1 int32` | `*server.Player` | 58 `AsPlayerP(intPtr(a1))` |

### `legacy/globals59.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_532040`](legacy/globals59.go#L78) | `a1 int32` | `*server.Object` | 81 `AsObjectP(p)` |
| [`sub_532040`](legacy/globals59.go#L78) | `a2 int32` | `*server.MonsterUpdateData` | 81 `asMonsterUpdate(intPtr(a2))` |

### `legacy/globals65.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mapWall_426A80`](legacy/globals65.go#L27) | `a1 *int32` | `*mapPoint` | 28 `(*mapPoint)(unsafe.Pointer(a1))` |

### `legacy/globals66.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F7CE0`](legacy/globals66.go#L14) | `a1 int32` | `*server.Object` | 17 `AsObjectP(intPtr(a1))` |

### `legacy/globals67.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_teamCompare2_419180`](legacy/globals67.go#L15) | `a1 unsafe.Pointer` | `*server.ObjectTeam` | 17 `(*server.ObjectTeam)(a1)` |
| [`sub_4F0450`](legacy/globals67.go#L119) | `a1 int32` | `*server.Object` | 123 `AsObjectP(p)` |

### `legacy/globals69.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_495FC0`](legacy/globals69.go#L44) | `a1 unsafe.Pointer` | `*client.DrawableFX` | 52 `(*client.DrawableFX)(a1)` |
| [`sub_51A500`](legacy/globals69.go#L199) | `a1 int32` | `*server.Object` | 208 `AsObjectP(intPtr(a1))` |

### `legacy/globals70.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`playerCounted`](legacy/globals70.go#L75) | `pi unsafe.Pointer` | `*server.Player` | 76 `AsPlayerP(pi)` |
| [`sub_530270`](legacy/globals70.go#L134) | `a1 int32` | `*server.DurSpell` | 137 `asDurSpell(intPtr(a1))` |

### `legacy/globals74.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`playerValue`](legacy/globals74.go#L87) | `a1 unsafe.Pointer` | `*server.Player` | 94 `AsPlayerP(a1)` |

### `legacy/globals75.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4FB000`](legacy/globals75.go#L15) | `a1 int32` | `*server.Object` | 17 `AsObjectP(intPtr(a1))` |
| [`sub_41B3E0`](legacy/globals75.go#L28) | `a1 int32` | `*server.Object` | 31 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_initFrog_4F03B0`](legacy/globals75.go#L86) | `a1 int32` | `*server.Object` | 89 `AsObjectP(p)` |

### `legacy/globals76.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_createFnAnim_54CA50`](legacy/globals76.go#L33) | `a1 int32` | `*nox_object_t` | 34 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals79.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_50CAC0`](legacy/globals79.go#L20) | `a1 int32` | `*nox_object_t` | 22 `(*nox_object_t)(intPtr(a1))` |
| [`sub_50CAC0`](legacy/globals79.go#L20) | `a2 int32` | `*nox_object_t` | 22 `(*nox_object_t)(intPtr(a2))` |

### `legacy/globals83.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4C4EC0`](legacy/globals83.go#L34) | `a1 *uint32` | `*nox_draw_viewport_t` | 40 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |
| [`sub_4C4EC0`](legacy/globals83.go#L34) | `a2 int32` | `*client.Drawable` | 41 `AsDrawableP(intPtr(a2))` |

### `legacy/globals84.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4C2FD0`](legacy/globals84.go#L95) | `a1 int32` | `*summonSlotRec` | 98 `(*summonSlotRec)(intPtr(a1))` |
| [`sub_4197C0`](legacy/globals84.go#L157) | `a1 *uint16` | `*server.Team` | 163 `asTeamP(p)` |

### `legacy/globals86.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`takeRandom`](legacy/globals86.go#L10) | `pi unsafe.Pointer` | `*server.Player` | 26 `AsPlayerP(pi)` |
| [`sub_54CE00`](legacy/globals86.go#L33) | `a1 int32` | `*server.Object` | 36 `AsObjectP(intPtr(a1))` |
| [`sub_54CEE0`](legacy/globals86.go#L45) | `a1 int32` | `*server.Object` | 48 `AsObjectP(intPtr(a1))` |

### `legacy/globals87.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4A3090`](legacy/globals87.go#L8) | `a1 *int16` | `*listBoxState` | 9 `(*listBoxState)(unsafe.Pointer(a1))` |

### `legacy/globals88.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_diePotion_54CBB0`](legacy/globals88.go#L30) | `a1 int32` | `*nox_object_t` | 31 `(*nox_object_t)(intPtr(a1))` |
| [`sub_4EAAD0`](legacy/globals88.go#L58) | `a1 int32` | `*server.Object` | 61 `AsObjectP(intPtr(a1))` |
| [`sub_4EAAD0`](legacy/globals88.go#L58) | `a2 int32` | `*server.Object` | 60 `AsObjectP(intPtr(a2))` |
| [`sub_4F3DD0`](legacy/globals88.go#L65) | `a2 int32` | `*nox_object_t` | 72 `(*nox_object_t)(intPtr(a2))` |
| [`materialSound`](legacy/globals88.go#L79) | `a1 int32` | `*nox_object_t` | 82 `(*nox_object_t)(intPtr(a1))` |
| [`sub_53AAB0`](legacy/globals88.go#L96) | `a1 int32` | `*nox_object_t` | 98 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals89.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_enchantItemTestInventory_4DFBB0`](legacy/globals89.go#L14) | `a1 int32` | `*server.Object` | 21 `AsObjectP(intPtr(a1))` |
| [`sub_4E0170`](legacy/globals89.go#L61) | `a2 int32` | `*server.Object` | 62 `AsObjectP(intPtr(a2))` |

### `legacy/globals90.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_summonCancel_5011C0`](legacy/globals90.go#L43) | `a1 int32` | `*summonCancel90` | 46 `(*summonCancel90)(intPtr(a1))` |

### `legacy/globals91.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`pushAction`](legacy/globals91.go#L17) | `u unsafe.Pointer` | `*nox_object_t` | 18 `(*nox_object_t)(u)` |
| [`nox_xxx_monsterAction_50A360`](legacy/globals91.go#L49) | `a1 int32` | `*server.Object` | 52 `AsObjectP(p)` |
| [`nox_xxx_mobActionHunt_5449D0`](legacy/globals91.go#L62) | `a1 int32` | `*server.Object` | 65 `AsObjectP(p)` |

### `legacy/globals92.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateLifetime_53B8F0`](legacy/globals92.go#L28) | `unit int32` | `*server.Object` | 31 `AsObjectP(p)` |
| [`nox_xxx_collideDie_4E99B0`](legacy/globals92.go#L36) | `unit int32` | `*nox_object_t` | 38 `(*nox_object_t)(intPtr(unit))` |

### `legacy/globals93.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_540CE0`](legacy/globals93.go#L52) | `a1 int32` | `*nox_object_t` | 56 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals95.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`applyEffects`](legacy/globals95.go#L16) | `item unsafe.Pointer` | `*server.Object` | 17 `AsObjectP(item)` |

### `legacy/globals96.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_useByNetCode_53F8E0`](legacy/globals96.go#L28) | `a1 int32` | `*nox_object_t` | 38 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_useByNetCode_53F8E0`](legacy/globals96.go#L28) | `a2 int32` | `*server.Object` | 34 `AsObjectP(intPtr(a2))` |

### `legacy/globals97.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_531C10`](legacy/globals97.go#L28) | `a2 int32` | `*server.Object` | 40 `AsObjectP(intPtr(a2))` |
| [`sub_545DA0`](legacy/globals97.go#L47) | `a1 int32` | `*server.Object` | 51 `AsObjectP(p)` |

### `legacy/globals98.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_server_scriptFleeFrom_515F70`](legacy/globals98.go#L36) | `a2 unsafe.Pointer` | `*fleeArgs98` | 43 `(*fleeArgs98)(a2)` |

### `legacy/globals103.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_531D50`](legacy/globals103.go#L75) | `a1 int32` | `*server.Object` | 81 `AsObjectP(p)` |
| [`sub_531D50`](legacy/globals103.go#L75) | `a2 int32` | `*server.Object` | 90 `AsObjectP(t)` |

### `legacy/globals104.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_modifSetItemAttrs_4E4990`](legacy/globals104.go#L14) | `a2 *int32` | `*server.ModifierInitData` | 22 `(*server.ModifierInitData)(unsafe.Pointer(a2))` |

### `legacy/globals108.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spellCheckSmth_4FCEF0`](legacy/globals108.go#L13) | `a1 int32` | `*server.Object` | 23 `AsObjectP(intPtr(a1))` |

### `legacy/globals109.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideMonsterEventProc_4E83B0`](legacy/globals109.go#L14) | `a1 int32` | `*server.Object` | 16 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_collideMonsterGen_4EBE10`](legacy/globals109.go#L20) | `a1 int32` | `*server.Object` | 26 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_collideMonsterGen_4EBE10`](legacy/globals109.go#L20) | `a2 int32` | `*server.Object` | 23 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_netSendPlayerRespawn_4EFC30`](legacy/globals109.go#L33) | `a1 int32` | `*server.Object` | 38 `AsObjectP(intPtr(a1))` |

### `legacy/globals112.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4FEB60`](legacy/globals112.go#L36) | `a1 int32` | `*nox_object_t` | 44 `(*nox_object_t)(intPtr(a1))` |
| [`sub_4FEB60`](legacy/globals112.go#L36) | `a2 int32` | `*server.Object` | 39 `AsObjectP(intPtr(a2))` |

### `legacy/globals114.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netMarkMinimapForAll_4174B0`](legacy/globals114.go#L9) | `a1 int32` | `*nox_object_t` | 13 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_netUnmarkMinimapSpec_417470`](legacy/globals114.go#L18) | `a1 int32` | `*nox_object_t` | 22 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals120.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideMimic_4E83D0`](legacy/globals120.go#L12) | `a1 int32` | `*nox_object_t` | 19 `(*nox_object_t)(p)` |

### `legacy/globals123.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_attribContinualReplen_4E02C0`](legacy/globals123.go#L13) | `a1 int32` | `*server.ModifierEff` | 20 `(*server.ModifierEff)(intPtr(a1))` |

### `legacy/globals124.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_530100`](legacy/globals124.go#L16) | `a1 *uint32` | `*server.DurSpell` | 20 `asDurSpell(unsafe.Pointer(a1))` |

### `legacy/globals128.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netSendReportNPC_4D93A0`](legacy/globals128.go#L59) | `a2 int32` | `*server.Object` | 66 `AsObjectP(p)` |

### `legacy/globals129.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sendRaySpell`](legacy/globals129.go#L79) | `p unsafe.Pointer` | `*server.DurSpell` | 80 `asDurSpell(p)` |
| [`nox_xxx_netStartDurationRaySpell_4FF130`](legacy/globals129.go#L91) | `a1 int32` | `*server.DurSpell` | 96 `asDurSpell(p)` |

### `legacy/globals130.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_452EE0`](legacy/globals130.go#L9) | `a1 int32` | `*soundInstance` | 11 `(*soundInstance)(intPtr(a1))` |
| [`sub_452F50`](legacy/globals130.go#L16) | `a1 int32` | `*soundInstance` | 18 `(*soundInstance)(intPtr(a1))` |
| [`sub_452F80`](legacy/globals130.go#L21) | `a1 int32` | `*soundInstance` | 23 `(*soundInstance)(intPtr(a1))` |
| [`sub_452FE0`](legacy/globals130.go#L26) | `a1 int32` | `*soundInstance` | 28 `(*soundInstance)(intPtr(a1))` |
| [`sub_46ACE0`](legacy/globals130.go#L31) | `a1 *uint32` | `*nox_window` | 34 `(*nox_window)(unsafe.Pointer(a1))` |

### `legacy/globals131.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_46AEE0`](legacy/globals131.go#L38) | `a1 int32` | `*nox_window` | 40 `(*nox_window)(intPtr(a1))` |
| [`sub_46DC00`](legacy/globals131.go#L44) | `a1 int32` | `*nox_window` | 46 `(*nox_window)(intPtr(a1))` |

### `legacy/globals134.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sendTeam`](legacy/globals134.go#L17) | `a1 int32` | `*server.Team` | 21 `asTeamP(intPtr(a1))` |
| [`sendTeam`](legacy/globals134.go#L17) | `a2 int32` | `*server.ObjectTeam` | 23 `(*server.ObjectTeam)(intPtr(a2))` |
| [`sub_451920`](legacy/globals134.go#L75) | `a2 *uint32` | `*soundEvent` | 77 `(*soundEvent)(unsafe.Pointer(a2))` |
| [`nox_xxx_clientSetAltWeapon_461550`](legacy/globals134.go#L136) | `a1 int32` | `*shopGridSlot281` | 150 `(*shopGridSlot281)(intPtr(a1))` |

### `legacy/globals135.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_452690`](legacy/globals135.go#L31) | `a3 int32` | `*soundInstance` | 34 `(*soundInstance)(intPtr(a3))` |

### `legacy/globals139.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4526F0`](legacy/globals139.go#L82) | `a1 int32` | `*soundHolder139` | 85 `(*soundHolder139)(intPtr(a1))` |

### `legacy/globals141.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`swapSlots`](legacy/globals141.go#L14) | `p1 unsafe.Pointer` | `*quickRow` | 15 `(*quickRow)(p1)` |
| [`swapSlots`](legacy/globals141.go#L14) | `p2 unsafe.Pointer` | `*quickRow` | 15 `(*quickRow)(p2)` |
| [`setSlotTooltip`](legacy/globals141.go#L21) | `p unsafe.Pointer` | `*quickBar` | 23 `(*quickBar)(p)` |
| [`nox_xxx_clientSwapQuickbarKeys_45F300`](legacy/globals141.go#L26) | `a1 int32` | `*quickBar` | 29 `(*quickBar)(p)` |
| [`sub_45F390`](legacy/globals141.go#L34) | `a2 int32` | `*quickRow` | 38 `(*quickRow)(intPtr(a2))` |

### `legacy/globals142.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_486A10`](legacy/globals142.go#L53) | `a1 int32` | `*sortedNameTable142` | 56 `(*sortedNameTable142)(intPtr(a1))` |

### `legacy/globals145.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_5365B0`](legacy/globals145.go#L15) | `a2 int32` | `*server.TriggerUpdateData` | 17 `(*server.TriggerUpdateData)(intPtr(a2))` |
| [`nox_xxx_collideDamageLoad_536E10`](legacy/globals145.go#L36) | `a2 int32` | `*collideDamage145` | 39 `(*collideDamage145)(intPtr(a2))` |

### `legacy/globals151.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_ai_action_pop_532100`](legacy/globals151.go#L14) | `a1 int32` | `*nox_object_t` | 15 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals154.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`removableArmor`](legacy/globals154.go#L14) | `p unsafe.Pointer` | `*server.Object` | 15 `AsObjectP(p)` |
| [`sub_54CFB0`](legacy/globals154.go#L42) | `a1 int32` | `*server.Object` | 46 `AsObjectP(intPtr(a1))` |

### `legacy/globals155.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_528030`](legacy/globals155.go#L31) | `a1 int32` | `*server.Object` | 37 `AsObjectP(p)` |

### `legacy/globals158.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_guiBottleSlotProc_471B90`](legacy/globals158.go#L19) | `a1 int32` | `*bottleSlotWin158` | 24 `(*bottleSlotWin158)(intPtr(a1))` |
| [`sub_4AB340`](legacy/globals158.go#L34) | `a1 int32` | `*nox_window` | 44 `(*nox_window)(intPtr(a1))` |
| [`sub_46AB20`](legacy/globals158.go#L49) | `a1 *uint32` | `*nox_window` | 55 `(*nox_window)(unsafe.Pointer(a1))` |

### `legacy/globals159.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4B69F0`](legacy/globals159.go#L16) | `a1 int32` | `*client.Drawable` | 20 `AsDrawableP(intPtr(a1))` |

### `legacy/globals163.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_476080`](legacy/globals163.go#L18) | `a1 *uint8` | `*server.Wall` | 21 `asWallP(unsafe.Pointer(a1))` |

### `legacy/globals166.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_itemCheckReadinessEffect_4E0960`](legacy/globals166.go#L10) | `a1 int32` | `*server.Object` | 15 `AsObjectP(p)` |

### `legacy/globals167.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_53AB90`](legacy/globals167.go#L69) | `a2 int32` | `*nox_object_t` | 78 `(*nox_object_t)(intPtr(a2))` |

### `legacy/globals169.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_495B50`](legacy/globals169.go#L42) | `a1p unsafe.Pointer` | `*effectNode169` | 45 `(*effectNode169)(a1p)` |

### `legacy/globals170.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_pickupUse_4F34D0`](legacy/globals170.go#L7) | `a1 int32` | `*nox_object_t` | 14 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_pickupTrap_4F3510`](legacy/globals170.go#L17) | `a2 int32` | `*nox_object_t` | 20 `(*nox_object_t)(intPtr(a2))` |
| [`nox_xxx_pickupSpellbook_4F3C60`](legacy/globals170.go#L33) | `a1 int32` | `*nox_object_t` | 43 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_pickupAbilitybook_4F3CE0`](legacy/globals170.go#L54) | `a1 int32` | `*nox_object_t` | 63 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals173.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`applyModEffects`](legacy/globals173.go#L16) | `item unsafe.Pointer` | `*server.Object` | 17 `AsObjectP(item)` |
| [`nox_xxx_shootApplyEffects_539F40`](legacy/globals173.go#L46) | `a2 int32` | `*server.Object` | 53 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_shootApplyEffects_539F40`](legacy/globals173.go#L46) | `a3 int32` | `*server.Object` | 52 `AsObjectP(intPtr(a3))` |

### `legacy/globals176.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_pickupFood_4F3350`](legacy/globals176.go#L84) | `a1 int32` | `*nox_object_t` | 93 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals177.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`moveSound`](legacy/globals177.go#L55) | `p unsafe.Pointer` | `*nox_object_t` | 56 `(*nox_object_t)(p)` |
| [`nox_xxx_monsterMoveAudio_534030`](legacy/globals177.go#L63) | `a1 int32` | `*server.Object` | 70 `AsObjectP(p)` |
| [`nox_xxx_playerPreAttackEffects_538290`](legacy/globals177.go#L97) | `a1 int32` | `*nox_object_t` | 107 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_playerPreAttackEffects_538290`](legacy/globals177.go#L97) | `a3 int32` | `*server.Object` | 105 `AsObjectP(intPtr(a3))` |
| [`nox_xxx_summonFinish_5010D0`](legacy/globals177.go#L127) | `a1 int32` | `*summonSpellData` | 134 `(*summonSpellData)(intPtr(a1))` |

### `legacy/globals179.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_428540`](legacy/globals179.go#L20) | `a1 int32` | `*textBufRec179` | 23 `(*textBufRec179)(intPtr(a1))` |

### `legacy/globals180.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`damageObj`](legacy/globals180.go#L18) | `a2 int32` | `*server.Object` | 20 `AsObjectP(intPtr(a2))` |
| [`damageObj`](legacy/globals180.go#L18) | `a1 int32` | `*nox_object_t` | 19 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_collideDamage_4E9430`](legacy/globals180.go#L39) | `a1 int32` | `*server.Object` | 42 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_collideDamage_4E9430`](legacy/globals180.go#L39) | `a2 int32` | `*server.Object` | 43 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_collideMonsterArrow_4EB800`](legacy/globals180.go#L88) | `a2 int32` | `*server.Object` | 101 `AsObjectP(intPtr(a2))` |

### `legacy/globals181.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F2700`](legacy/globals181.go#L72) | `a1 int32` | `*server.Object` | 77 `AsObjectP(p)` |

### `legacy/globals183.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4BD8C0`](legacy/globals183.go#L37) | `a1 int32` | `*nox_audio_voice_t` | 46 `(*nox_audio_voice_t)(intPtr(a1))` |
| [`sub_4BDA80`](legacy/globals183.go#L107) | `a1 int32` | `*nox_audio_voice_t` | 111 `(*nox_audio_voice_t)(intPtr(a1))` |

### `legacy/globals186.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_51B860`](legacy/globals186.go#L16) | `a1 int32` | `*nox_object_t` | 18 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_unusedCheckGripEffect_4E03F0`](legacy/globals186.go#L48) | `a3 int32` | `*server.Object` | 52 `AsObjectP(p)` |
| [`nox_xxx_checkInversionEffect_4FA4F0`](legacy/globals186.go#L68) | `a1 int32` | `*server.Object` | 72 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_checkInversionEffect_4FA4F0`](legacy/globals186.go#L68) | `a2 int32` | `*nox_object_t` | 80 `(*nox_object_t)(intPtr(a2))` |
| [`sub_54CC40`](legacy/globals186.go#L91) | `a1 int32` | `*server.Object` | 96 `AsObjectP(intPtr(a1))` |

### `legacy/globals189.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`equipModifiers`](legacy/globals189.go#L78) | `e unsafe.Pointer` | `*server.EquipmentData` | 80 `(*server.EquipmentData)(e)` |
| [`nox_xxx_mobActionToAnimation_533790`](legacy/globals189.go#L140) | `a1 int32` | `*server.Object` | 145 `AsObjectP(intPtr(a1))` |

### `legacy/globals190.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_52BAF0`](legacy/globals190.go#L32) | `a1 int32` | `*server.Object` | 38 `AsObjectP(intPtr(a1))` |

### `legacy/globals194.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4198A0`](legacy/globals194.go#L46) | `a1 int32` | `*server.ObjectTeam` | 56 `(*server.ObjectTeam)(intPtr(a1))` |
| [`nox_xxx_monsterGetObjEscortName_546600`](legacy/globals194.go#L59) | `a1 int32` | `*server.Object` | 66 `AsObjectP(intPtr(a1))` |

### `legacy/globals195.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_monsterCastOffensive_540F20`](legacy/globals195.go#L36) | `a2 int32` | `*nox_object_t` | 49 `(*nox_object_t)(intPtr(a2))` |
| [`nox_xxx_mobCastRelated2_540D90`](legacy/globals195.go#L90) | `a2 int32` | `*nox_object_t` | 123 `(*nox_object_t)(intPtr(a2))` |

### `legacy/globals196.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_setSomePoisonData_4EEA90`](legacy/globals196.go#L117) | `a1 int32` | `*server.Object` | 127 `AsObjectP(p)` |
| [`nox_xxx_rewardAbilityBook_4F0C70`](legacy/globals196.go#L197) | `a1 int32` | `*server.Object` | 202 `AsObjectP(intPtr(a1))` |

### `legacy/globals199.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_451E80`](legacy/globals199.go#L10) | `a1 int32` | `*soundInstance` | 15 `(*soundInstance)(intPtr(a1))` |

### `legacy/globals200.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`winPos`](legacy/globals200.go#L13) | `p unsafe.Pointer` | `*nox_window` | 15 `(*nox_window)(p)` |
| [`sub_4560D0`](legacy/globals200.go#L19) | `a1 int32` | `*gui.Window` | 27 `AsWindowP(win)` |
| [`sub_4560D0`](legacy/globals200.go#L19) | `a2 int32` | `*gui.WindowData` | 24 `asWindowDataP(intPtr(a2))` |
| [`sub_479CB0`](legacy/globals200.go#L34) | `a2 int32` | `*gui.WindowData` | 36 `asWindowDataP(intPtr(a2))` |
| [`sub_4A49D0`](legacy/globals200.go#L41) | `a1 int32` | `*gui.Window` | 47 `AsWindowP(win)` |
| [`drawWinImage`](legacy/globals200.go#L55) | `p unsafe.Pointer` | `*gui.Window` | 57 `AsWindowP(p)` |
| [`sub_4ADEF0`](legacy/globals200.go#L72) | `a1 *uint32` | `*gui.Window` | 76 `AsWindowP(p)` |

### `legacy/globals205.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`listLineHeight`](legacy/globals205.go#L11) | `v uint32` | `*gui.Window` | 12 `AsWindowP(intPtr(int32(v)))` |
| [`setListHeight`](legacy/globals205.go#L17) | `v uint32` | `*gui.Window` | 19 `AsWindowP(p)` |
| [`drawServOptsList`](legacy/globals205.go#L61) | `a2 int32` | `*gui.WindowData` | 65 `asWindowDataP(intPtr(a2))` |

### `legacy/globals206.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4BDA60`](legacy/globals206.go#L72) | `lpMem unsafe.Pointer` | `*nox_audio_voice_t` | 75 `(*nox_audio_voice_t)(lpMem)` |
| [`sub_4BDB40`](legacy/globals206.go#L114) | `a2 int32` | `*nox_audio_voice_t` | 119 `(*nox_audio_voice_t)(intPtr(a2))` |

### `legacy/globals207.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4733B0`](legacy/globals207.go#L24) | `a1 *uint32` | `*int2` | 26 `(*int2)(unsafe.Pointer(a1))` |
| [`sub_473420`](legacy/globals207.go#L31) | `a1 *uint32` | `*int2` | 33 `(*int2)(unsafe.Pointer(a1))` |

### `legacy/globals208.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_465D50_draw`](legacy/globals208.go#L74) | `a1 int32` | `*gui.Window` | 78 `AsWindowP(intPtr(a1))` |

### `legacy/globals210.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_wndRadioButtonDrawNoImg_4A8820`](legacy/globals210.go#L35) | `a1 int32` | `*gui.Window` | 49 `AsWindowP(win)` |
| [`nox_xxx_wndRadioButtonDraw_4A8A20`](legacy/globals210.go#L95) | `a1 int32` | `*gui.Window` | 108 `AsWindowP(win)` |
| [`nox_xxx_wndScrollBoxDraw_4B5540`](legacy/globals210.go#L158) | `a1 int32` | `*gui.Window` | 169 `AsWindowP(win)` |
| [`nox_xxx_wndScrollBoxDraw_4B5540`](legacy/globals210.go#L158) | `a2 int32` | `*gui.WindowData` | 165 `asWindowDataP(intPtr(a2))` |

### `legacy/globals211.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updDrawTeleportWake_4CD8D0`](legacy/globals211.go#L27) | `a2 int32` | `*client.Drawable` | 35 `AsDrawableP(p)` |
| [`nox_xxx_updDrawSparkleTrail_4CDBF0`](legacy/globals211.go#L53) | `a2 *uint32` | `*client.Drawable` | 61 `AsDrawableP(p)` |
| [`nox_xxx_updDrawMagic_4CDD80`](legacy/globals211.go#L89) | `a2 *uint32` | `*client.Drawable` | 101 `AsDrawableP(p)` |
| [`nox_xxx_updDrawMagicMissile_4CD9E0`](legacy/globals211.go#L145) | `a2 *uint32` | `*client.Drawable` | 162 `AsDrawableP(p)` |
| [`nox_xxx_updDrawVortexSource_4CC950`](legacy/globals211.go#L203) | `a2 int32` | `*client.Drawable` | 221 `AsDrawableP(p)` |

### `legacy/globals212.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_486DB0`](legacy/globals212.go#L30) | `a1 int32` | `*audioStream212` | 33 `(*audioStream212)(intPtr(a1))` |
| [`sub_486E00`](legacy/globals212.go#L52) | `a1 int32` | `*audioStream212` | 55 `(*audioStream212)(intPtr(a1))` |

### `legacy/globals214.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`drawArrowTail`](legacy/globals214.go#L16) | `vp *uint32` | `*noxrender.Viewport` | 19 `asViewportP(v)` |
| [`nox_thing_player_waypoint_draw`](legacy/globals214.go#L48) | `a1 int32` | `*noxrender.Viewport` | 55 `asViewportP(v)` |
| [`nox_thing_black_powder_draw`](legacy/globals214.go#L76) | `a1 *uint32` | `*noxrender.Viewport` | 80 `asViewportP(v)` |

### `legacy/globals215.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_thing_spider_spit_draw`](legacy/globals215.go#L14) | `a1 *uint32` | `*noxrender.Viewport` | 20 `asViewportP(v)` |

### `legacy/globals216.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`setClassMaterials`](legacy/globals216.go#L44) | `c unsafe.Pointer` | `*server.Modifier` | 45 `(*server.Modifier)(c)` |
| [`setDrawableMaterials`](legacy/globals216.go#L58) | `c unsafe.Pointer` | `*server.Modifier` | 63 `(*server.Modifier)(c)` |

### `legacy/globals217.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F2590`](legacy/globals217.go#L69) | `a1 int32` | `*server.Object` | 89 `AsObjectP(intPtr(a1))` |

### `legacy/globals218.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4523D0`](legacy/globals218.go#L14) | `a1p unsafe.Pointer` | `*soundInstance` | 19 `(*soundInstance)(a1p)` |
| [`sub_452120`](legacy/globals218.go#L52) | `a1 int32` | `*soundInstance` | 57 `(*soundInstance)(intPtr(a1))` |
| [`sub_451BE0`](legacy/globals218.go#L86) | `a1 int32` | `*soundInstance` | 94 `(*soundInstance)(intPtr(a1))` |
| [`sub_452510`](legacy/globals218.go#L142) | `a3 int32` | `*soundInstance` | 147 `(*soundInstance)(p)` |

### `legacy/globals220.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_455CD0`](legacy/globals220.go#L14) | `a1 *uint8` | `*gui.Window` | 33 `AsWindowP(win)` |
| [`sub_455CD0`](legacy/globals220.go#L14) | `a2 *uint32` | `*gui.WindowData` | 20 `(*gui.WindowData)(unsafe.Pointer(a2))` |
| [`sub_4A6D20`](legacy/globals220.go#L59) | `a1 int32` | `*gui.Window` | 65 `AsWindowP(win)` |

### `legacy/globals221.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4B51E0`](legacy/globals221.go#L31) | `a1 int32` | `*gui.Window` | 41 `AsWindowP(win)` |
| [`sub_4B51E0`](legacy/globals221.go#L31) | `a2 int32` | `*gui.WindowData` | 37 `asWindowDataP(intPtr(a2))` |
| [`sub_4B52C0`](legacy/globals221.go#L61) | `a1 int32` | `*gui.Window` | 67 `AsWindowP(win)` |
| [`sub_4B52C0`](legacy/globals221.go#L61) | `a2 int32` | `*gui.WindowData` | 64 `asWindowDataP(intPtr(a2))` |
| [`sub_4C0030`](legacy/globals221.go#L76) | `a1 int32` | `*nox_window` | 86 `(*nox_window)(intPtr(a1))` |

### `legacy/globals222.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`updDrawAddRndSparks`](legacy/globals222.go#L29) | `a1 int32` | `*client.Drawable` | 38 `AsDrawableP(p)` |
| [`sub_4CE200`](legacy/globals222.go#L58) | `a2 int32` | `*client.Drawable` | 77 `AsDrawableP(p)` |
| [`spawnUpOrb`](legacy/globals222.go#L144) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 145 `asViewportP(vp)` |
| [`spawnUpOrb`](legacy/globals222.go#L144) | `dr unsafe.Pointer` | `*client.Drawable` | 152 `AsDrawableP(dr)` |

### `legacy/globals223.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_client_57B400`](legacy/globals223.go#L106) | `a1 int32` | `*client.Drawable` | 119 `AsDrawableP(intPtr(a1))` |

### `legacy/globals225.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_46E080`](legacy/globals225.go#L45) | `a1 int32` | `*server.Player` | 51 `AsPlayerP(p)` |

### `legacy/globals226.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_487070`](legacy/globals226.go#L24) | `lpMem unsafe.Pointer` | `*nox_audio_driver_t` | 28 `(*nox_audio_driver_t)(lpMem)` |
| [`sub_486FE0`](legacy/globals226.go#L39) | `a1 int32` | `*audioDriverVtable` | 47 `(*audioDriverVtable)(intPtr(a1))` |

### `legacy/globals231.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_draw_44C780`](legacy/globals231.go#L16) | `a1 int32` | `*drawImageTable` | 19 `(*drawImageTable)(intPtr(a1))` |

### `legacy/globals234.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_438E30`](legacy/globals234.go#L15) | `a1 *uint32` | `*nox_window` | 22 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_4625D0`](legacy/globals234.go#L40) | `a1 *uint32` | `*nox_window` | 50 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_48C9F0`](legacy/globals234.go#L72) | `a1 *int32` | `*nox_window` | 76 `(*nox_window)(unsafe.Pointer(a1))` |

### `legacy/globals235.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`setListLines4`](legacy/globals235.go#L15) | `v1 unsafe.Pointer` | `*gui.Window` | 16 `AsWindowP(v1)` |

### `legacy/globals239.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_499490`](legacy/globals239.go#L15) | `a2 *uint16` | `*orbEndpoints` | 20 `(*orbEndpoints)(unsafe.Pointer(a2))` |
| [`sub_499520`](legacy/globals239.go#L35) | `a2 *int16` | `*orbEndpoints` | 43 `(*orbEndpoints)(unsafe.Pointer(a2))` |
| [`nox_xxx_updDrawDBallCharge_4CE0C0`](legacy/globals239.go#L129) | `a2 int32` | `*client.Drawable` | 138 `AsDrawableP(p)` |
| [`nox_xxx_updDrawManabombCharge_4CCAC0`](legacy/globals239.go#L156) | `a2 *uint32` | `*client.Drawable` | 179 `AsDrawableP(p)` |

### `legacy/globals240.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_487680`](legacy/globals240.go#L13) | `lpMem unsafe.Pointer` | `*nox_audio_channel_t` | 17 `(*nox_audio_channel_t)(lpMem)` |

### `legacy/globals241.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_418BC0`](legacy/globals241.go#L14) | `a1 int32` | `*server.Team` | 23 `asTeamP(intPtr(a1))` |

### `legacy/globals242.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_inventoryDrawProc_466580`](legacy/globals242.go#L74) | `a1 *uint32` | `*nox_window` | 78 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_478BC0`](legacy/globals242.go#L98) | `a1 *int32` | `*nox_point` | 109 `AsPoint(unsafe.Pointer(a1))` |

### `legacy/globals243.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_readNPCVoiceSet_52AD10`](legacy/globals243.go#L73) | `a1 int32` | `*nox_object_t` | 91 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals246.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4CB1A0`](legacy/globals246.go#L30) | `a2 int32` | `*gui.WindowData` | 43 `asWindowDataP(intPtr(a2))` |
| [`flagAt`](legacy/globals246.go#L58) | `v uint32` | `*gui.Window` | 59 `AsWindowP(intPtr(int32(v)))` |
| [`sub_4CEED0`](legacy/globals246.go#L62) | `a2 int32` | `*gui.WindowData` | 71 `asWindowDataP(intPtr(a2))` |

### `legacy/globals247.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_thing_blue_rain_draw`](legacy/globals247.go#L130) | `a1 int32` | `*noxrender.Viewport` | 158 `asViewportP(intPtr(a1))` |

### `legacy/globals251.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_44BE90`](legacy/globals251.go#L79) | `a1 int32` | `*client.AnimationVector` | 83 `(*client.AnimationVector)(intPtr(a1))` |

### `legacy/globals252.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_418E40`](legacy/globals252.go#L29) | `a1p unsafe.Pointer` | `*server.Team` | 39 `asTeamP(a1p)` |
| [`sub_418E40`](legacy/globals252.go#L29) | `a2p unsafe.Pointer` | `*server.ObjectTeam` | 40 `(*server.ObjectTeam)(a2p)` |
| [`nox_server_scriptMoveTo_5123C0`](legacy/globals252.go#L102) | `a2 int32` | `*server.Waypoint` | 121 `asWaypoint(wp)` |

### `legacy/globals253.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4BA8B0`](legacy/globals253.go#L112) | `a1 *int32` | `*int2` | 120 `(*int2)(unsafe.Pointer(a1))` |
| [`sub_4BA8B0`](legacy/globals253.go#L112) | `a2 *int32` | `*int2` | 120 `(*int2)(unsafe.Pointer(a2))` |

### `legacy/globals256.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_466C40`](legacy/globals256.go#L76) | `a1 int32` | `*nox_window` | 114 `(*nox_window)(intPtr(a1))` |

### `legacy/globals257.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_50E030`](legacy/globals257.go#L15) | `a1 int32` | `*server.Object` | 40 `AsObjectP(intPtr(a1))` |

### `legacy/globals258.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`setClassAndThingMaterials`](legacy/globals258.go#L24) | `cl unsafe.Pointer` | `*clothClass258` | 25 `(*clothClass258)(cl)` |

### `legacy/globals259.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_unitNPCActionToAnim_533D00`](legacy/globals259.go#L16) | `a1 int32` | `*server.Object` | 27 `AsObjectP(p)` |
| [`sub_545C60`](legacy/globals259.go#L268) | `a1 int32` | `*server.MonsterUpdateData` | 297 `asMonsterUpdate(p)` |
| [`sub_545C60`](legacy/globals259.go#L268) | `a2 int32` | `*server.Waypoint` | 275 `asWaypoint(wp)` |

### `legacy/globals260.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_objectGetMass_4E4A70`](legacy/globals260.go#L113) | `a1 int32` | `*server.Object` | 114 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_collideReflect_57B810`](legacy/globals260.go#L152) | `a1 *float32` | `*types.Pointf` | 153 `(*types.Pointf)(unsafe.Pointer(a1))` |
| [`nox_xxx_collideReflect_57B810`](legacy/globals260.go#L152) | `a2 int32` | `*types.Pointf` | 154 `(*types.Pointf)(intPtr(a2))` |
| [`nox_xxx_map_57B850`](legacy/globals260.go#L167) | `a2 *float32` | `*server.Shape` | 169 `(*server.Shape)(unsafe.Pointer(a2))` |

### `legacy/globals261.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4D81A0`](legacy/globals261.go#L46) | `a1 int32` | `*server.Object` | 48 `AsObjectP(p)` |
| [`nox_xxx_earthquakeSend_4D9110`](legacy/globals261.go#L56) | `a1 *float32` | `*types.Pointf` | 57 `(*types.Pointf)(unsafe.Pointer(a1))` |
| [`nox_xxx_effectSpeedEngage_4DFC30`](legacy/globals261.go#L84) | `a1 int32` | `*server.ModifierEff` | 94 `(*server.ModifierEff)(p1)` |
| [`nox_xxx_effectSpeedDisengage_4DFCA0`](legacy/globals261.go#L101) | `a1 int32` | `*server.ModifierEff` | 113 `(*server.ModifierEff)(p1)` |
| [`sub_4E0370`](legacy/globals261.go#L120) | `a1 int32` | `*server.ModifierEff` | 121 `(*server.ModifierEff)(intPtr(a1))` |
| [`sub_4E0380`](legacy/globals261.go#L125) | `a1 int32` | `*server.ModifierEff` | 126 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_effectDamageMultiplier_4E04C0`](legacy/globals261.go#L131) | `a1 int32` | `*server.ModifierEff` | 132 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_recoilEffect_4E0640`](legacy/globals261.go#L136) | `a1 int32` | `*server.ModifierEff` | 138 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_recoilEffect_4E0640`](legacy/globals261.go#L136) | `a2 int32` | `*server.Object` | 138 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_recoilEffect_4E0640`](legacy/globals261.go#L136) | `a4 int32` | `*nox_object_t` | 138 `(*nox_object_t)(intPtr(a4))` |
| [`nox_xxx_effectProjectileSpeed_4E09B0`](legacy/globals261.go#L142) | `a1 int32` | `*server.ModifierEff` | 144 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_effectProjectileSpeed_4E09B0`](legacy/globals261.go#L142) | `a5 int32` | `*server.Object` | 144 `AsObjectP(p5)` |
| [`nox_xxx_projectileReflect_4E0A70`](legacy/globals261.go#L148) | `a1 int32` | `*server.Object` | 150 `AsObjectP(p1)` |
| [`nox_xxx_projectileReflect_4E0A70`](legacy/globals261.go#L148) | `a2 int32` | `*server.Object` | 152 `AsObjectP(p2)` |
| [`nox_xxx_playerDamageWeapon_4E1560`](legacy/globals261.go#L175) | `a1 int32` | `*server.Object` | 180 `AsObjectP(p1)` |
| [`nox_xxx_playerDamageWeapon_4E1560`](legacy/globals261.go#L175) | `a2 int32` | `*server.Object` | 202 `AsObjectP(p2)` |
| [`nox_xxx_equipDamage_4E16D0`](legacy/globals261.go#L213) | `a1 int32` | `*server.Object` | 218 `AsObjectP(p1)` |
| [`nox_xxx_equipDamage_4E16D0`](legacy/globals261.go#L213) | `a2 int32` | `*server.Object` | 236 `AsObjectP(p2)` |
| [`nox_xxx_playerDecrementHPMana_4E20F0`](legacy/globals261.go#L246) | `a1 int32` | `*server.Object` | 251 `AsObjectP(p1)` |
| [`sub_4EE2A0`](legacy/globals261.go#L313) | `a1 int32` | `*server.Object` | 315 `AsObjectP(p)` |
| [`nox_xxx_calcBoltDamage_4EF1E0`](legacy/globals261.go#L331) | `a2 int32` | `*server.Modifier` | 335 `(*server.Modifier)(intPtr(a2))` |

### `legacy/globals262.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_415BD0`](legacy/globals262.go#L135) | `a1 int32` | `*server.Object` | 136 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_itemApplyDefendEffect_415C00`](legacy/globals262.go#L145) | `a1 int32` | `*server.Object` | 151 `AsObjectP(p)` |
| [`nox_xxx_playerDamageItems_4E2180`](legacy/globals262.go#L168) | `a1 int32` | `*server.Object` | 170 `AsObjectP(p1)` |
| [`sub_4E2220`](legacy/globals262.go#L190) | `a1 int32` | `*server.Object` | 192 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_teleportToMB_4E7190`](legacy/globals262.go#L295) | `a2 *float32` | `*float2` | 300 `(*float2)(unsafe.Pointer(a2))` |
| [`nox_xxx_fnFindCloseDoors_4E8340`](legacy/globals262.go#L304) | `a1 *float32` | `*server.Object` | 306 `AsObjectP(p1)` |
| [`nox_xxx_fnFindCloseDoors_4E8340`](legacy/globals262.go#L304) | `a2 int32` | `*ntype.Point32` | 309 `(*ntype.Point32)(intPtr(a2))` |
| [`sub_4E86E0`](legacy/globals262.go#L319) | `a1 int32` | `*server.Object` | 324 `AsObjectP(p1)` |
| [`sub_4E86E0`](legacy/globals262.go#L319) | `a2 *float32` | `*server.Object` | 326 `AsObjectP(p2)` |
| [`nox_xxx_collideFist_4EADF0`](legacy/globals262.go#L355) | `a2 int32` | `*server.Object` | 362 `AsObjectP(p2)` |
| [`sub_4EB250`](legacy/globals262.go#L366) | `a1 int32` | `*server.Object` | 374 `AsObjectP(p1)` |
| [`sub_4EB340`](legacy/globals262.go#L405) | `a2 int32` | `*types.Pointf` | 414 `(*types.Pointf)(intPtr(a2))` |
| [`nox_xxx_unitInitGenerator_4F0590`](legacy/globals262.go#L427) | `a1 int32` | `*server.Object` | 434 `AsObjectP(p1)` |

### `legacy/globals263.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideProjectileGeneric_4E87B0`](legacy/globals263.go#L107) | `a2 int32` | `*server.Object` | 128 `AsObjectP(p2)` |
| [`nox_xxx_collideProjectileSpark_4E8880`](legacy/globals263.go#L142) | `a2 int32` | `*server.Object` | 150 `AsObjectP(p2)` |
| [`nox_xxx_collideDeathBallFragment_4E9FE0`](legacy/globals263.go#L191) | `a2 int32` | `*server.Object` | 197 `AsObjectP(p2)` |
| [`nox_xxx_collideWallReflectSpark_4EA200`](legacy/globals263.go#L211) | `a2 int32` | `*server.Object` | 219 `AsObjectP(p2)` |
| [`nox_xxx_collideTrapDoor_4EAB60`](legacy/globals263.go#L283) | `a1 int32` | `*server.Object` | 285 `AsObjectP(p1)` |
| [`sub_4EACA0`](legacy/globals263.go#L324) | `a1 int32` | `*server.Object` | 326 `AsObjectP(p1)` |
| [`nox_xxx_collideTeleportWake_4EAE30`](legacy/globals263.go#L340) | `a1 int32` | `*server.Object` | 342 `AsObjectP(p1)` |
| [`nox_xxx_unitInitGold_4F04B0`](legacy/globals263.go#L364) | `a1 int32` | `*server.Object` | 367 `AsObjectP(p1)` |
| [`sub_4FEA70`](legacy/globals263.go#L413) | `a1 int32` | `*server.Object` | 415 `AsObjectP(p1)` |

### `legacy/globals264.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_50DFB0`](legacy/globals264.go#L248) | `a1 *float32` | `*server.Object` | 250 `AsObjectP(p1)` |
| [`sub_50DFB0`](legacy/globals264.go#L248) | `a2 int32` | `*server.Object` | 255 `AsObjectP(p2)` |
| [`nox_xxx_sentry_511020`](legacy/globals264.go#L266) | `a2 int32` | `*sentryArgs` | 269 `(*sentryArgs)(intPtr(a2))` |
| [`sub_511250`](legacy/globals264.go#L289) | `a2 *float32` | `*server.Object` | 291 `AsObjectP(p2)` |

### `legacy/globals265.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_sendSummonStartFX_5236F0`](legacy/globals265.go#L40) | `a2 *float32` | `*types.Pointf` | 44 `(*types.Pointf)(p2)` |
| [`sub_52BEB0`](legacy/globals265.go#L53) | `a3 int32` | `*nox_object_t` | 56 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a3))))` |
| [`sub_52D060`](legacy/globals265.go#L62) | `a1 int32` | `*server.Object` | 64 `AsObjectP(p1)` |
| [`nox_xxx_projAddVelocitySmth_533080`](legacy/globals265.go#L88) | `a1 int32` | `*server.Object` | 90 `AsObjectP(p1)` |
| [`nox_xxx_projAddVelocitySmth_533080`](legacy/globals265.go#L88) | `a2 int32` | `*server.Object` | 92 `AsObjectP(p2)` |
| [`nox_xxx_projAddVelocitySmth_533080`](legacy/globals265.go#L88) | `a4 int32` | `*types.Pointf` | 97 `(*types.Pointf)(p4)` |
| [`sub_534120`](legacy/globals265.go#L102) | `a1 int32` | `*server.Object` | 104 `AsObjectP(p1)` |
| [`nox_xxx_monsterIsMoveing_534320`](legacy/globals265.go#L110) | `a1 int32` | `*server.Object` | 112 `AsObjectP(p1)` |
| [`sub_5343C0`](legacy/globals265.go#L120) | `a1 int32` | `*server.Object` | 122 `AsObjectP(p1)` |
| [`sub_534400`](legacy/globals265.go#L127) | `a1 int32` | `*server.Object` | 129 `AsObjectP(p1)` |
| [`nox_xxx_mobCastRandomRecoil_541490`](legacy/globals265.go#L134) | `a1 int32` | `*server.Object` | 138 `AsObjectP(p1)` |
| [`nox_xxx_mobCastRandomRecoil_541490`](legacy/globals265.go#L134) | `a2 *float32` | `*server.Object` | 137 `AsObjectP(p2)` |
| [`sub_544AE0`](legacy/globals265.go#L149) | `a1 int32` | `*server.Object` | 153 `AsObjectP(p1)` |

### `legacy/globals266.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_534440`](legacy/globals266.go#L18) | `a1 int32` | `*server.Object` | 20 `AsObjectP(p1)` |
| [`sub_534470`](legacy/globals266.go#L24) | `a1 int32` | `*server.Object` | 26 `AsObjectP(p1)` |
| [`nox_xxx_mobActionRandomWalk_545020`](legacy/globals266.go#L31) | `a1 int32` | `*server.Object` | 33 `AsObjectP(p1)` |
| [`sub_545090`](legacy/globals266.go#L52) | `a1 int32` | `*server.Object` | 54 `AsObjectP(p1)` |
| [`nox_xxx_monsterCanResumeAttack_545520`](legacy/globals266.go#L78) | `a1 int32` | `*server.Object` | 80 `AsObjectP(p1)` |
| [`nox_xxx_strikeOgre_549220`](legacy/globals266.go#L92) | `p1 unsafe.Pointer` | `*server.Object` | 93 `AsObjectP(p1)` |
| [`nox_xxx_monsterPickMeleeTarget_549440`](legacy/globals266.go#L104) | `a3 int32` | `*server.Object` | 106 `AsObjectP(p3)` |
| [`nox_xxx_sendEquakeAfterGolem_549800`](legacy/globals266.go#L128) | `p1 unsafe.Pointer` | `*server.Object` | 129 `AsObjectP(p1)` |
| [`sub_549E70`](legacy/globals266.go#L157) | `a1 int32` | `*server.Object` | 159 `AsObjectP(p1)` |
| [`sub_54A250`](legacy/globals266.go#L163) | `a1 int32` | `*server.Object` | 165 `AsObjectP(p1)` |
| [`sub_54EF00`](legacy/globals266.go#L198) | `a3 *float32` | `*float2` | 200 `(*float2)(p3)` |
| [`sub_54FBF0`](legacy/globals266.go#L213) | `a3 int32` | `*server.Object` | 215 `AsObjectP(p3)` |
| [`sub_550280`](legacy/globals266.go#L228) | `a1 int32` | `*float2` | 229 `(*float2)(intPtr(a1))` |
| [`sub_550280`](legacy/globals266.go#L228) | `a6 int32` | `*float2` | 230 `(*float2)(intPtr(a6))` |
| [`sub_550280`](legacy/globals266.go#L228) | `a7 int32` | `*float2` | 231 `(*float2)(intPtr(a7))` |

### `legacy/globals267.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_dropAnkhTradable_4EE370`](legacy/globals267.go#L14) | `a1 int32` | `*nox_object_t` | 15 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_dropAnkhTradable_4EE370`](legacy/globals267.go#L14) | `a2 int32` | `*nox_object_t` | 15 `(*nox_object_t)(intPtr(a2))` |
| [`nox_xxx_dropAnkhTradable_4EE370`](legacy/globals267.go#L14) | `a3 *int32` | `*float2` | 15 `(*float2)(unsafe.Pointer(a3))` |
| [`sub_5341D0`](legacy/globals267.go#L114) | `a1 int32` | `*nox_object_t` | 115 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_updatePush_53B030`](legacy/globals267.go#L256) | `a1 int32` | `*server.Object` | 263 `AsObjectP(p1)` |
| [`nox_xxx_fnElevatorShaft_53B410`](legacy/globals267.go#L297) | `a2 int32` | `*server.Object` | 301 `AsObjectP(p2)` |
| [`nox_xxx_elevatorFn_53B750`](legacy/globals267.go#L364) | `a2 int32` | `*server.Object` | 368 `AsObjectP(p2)` |
| [`nox_xxx_updateInvisiblePentagram_53C0C0`](legacy/globals267.go#L592) | `a1 int32` | `*server.Object` | 594 `AsObjectP(p1)` |
| [`sub_53C140`](legacy/globals267.go#L612) | `a1 *float32` | `*server.Object` | 614 `AsObjectP(p1)` |
| [`nox_xxx_updateBlow_53C160`](legacy/globals267.go#L619) | `a3 int32` | `*server.Object` | 621 `AsObjectP(p3)` |

### `legacy/globals268.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_waterBarrel_53CC30`](legacy/globals268.go#L35) | `a2 int32` | `*types.Pointf` | 38 `(*types.Pointf)(intPtr(a2))` |
| [`nox_xxx_recalculateArmorVal_53E300`](legacy/globals268.go#L278) | `a1 *uint32` | `*server.Object` | 280 `AsObjectP(p1)` |
| [`nox_xxx_mobMayHealThis_5412A0`](legacy/globals268.go#L473) | `a2 int32` | `*nox_object_t` | 476 `(*nox_object_t)(p2)` |
| [`nox_xxx_zombieBurnDeleteCheck_544CA0`](legacy/globals268.go#L674) | `a1 *uint32` | `*server.Object` | 676 `AsObjectP(p1)` |

### `legacy/globals269.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mobRetreatCheckEdibles_5455E0`](legacy/globals269.go#L86) | `a1 int32` | `*nox_object_t` | 92 `(*nox_object_t)(p1)` |
| [`sub_547DB0`](legacy/globals269.go#L336) | `a1 int32` | `*server.Object` | 338 `AsObjectP(p1)` |
| [`nox_xxx_collSysAddCollision_548630`](legacy/globals269.go#L369) | `a1 int32` | `*server.Object` | 373 `AsObjectP(p1)` |
| [`nox_xxx_collSysAddCollision_548630`](legacy/globals269.go#L369) | `a2 uint32` | `*server.Object` | 375 `AsObjectP(u32Ptr(u2))` |
| [`sub_549270`](legacy/globals269.go#L540) | `a2 int32` | `*server.Object` | 547 `AsObjectP(p2)` |
| [`nox_xxx_strikeMonsterDefault_549380`](legacy/globals269.go#L575) | `p1 unsafe.Pointer` | `*server.Object` | 577 `AsObjectP(p1)` |
| [`nox_xxx_strikeScorpion_5495B0`](legacy/globals269.go#L601) | `p1 unsafe.Pointer` | `*server.Object` | 603 `AsObjectP(p1)` |
| [`sub_549690`](legacy/globals269.go#L630) | `a1 int32` | `*server.Object` | 632 `AsObjectP(p1)` |
| [`nox_xxx_strikeVileZombie_549700`](legacy/globals269.go#L645) | `p1 unsafe.Pointer` | `*server.Object` | 647 `AsObjectP(p1)` |
| [`nox_xxx_strikeWasp_549980`](legacy/globals269.go#L704) | `p1 unsafe.Pointer` | `*server.Object` | 706 `AsObjectP(p1)` |
| [`nox_xxx_strikeSpider_549BC0`](legacy/globals269.go#L776) | `p1 unsafe.Pointer` | `*server.Object` | 778 `AsObjectP(p1)` |

### `legacy/globals270.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_545210`](legacy/globals270.go#L14) | `a1 int32` | `*server.Object` | 16 `AsObjectP(p1)` |
| [`sub_5481C0`](legacy/globals270.go#L31) | `a1 int32` | `*server.Object` | 33 `AsObjectP(p1)` |
| [`sub_548220`](legacy/globals270.go#L48) | `a1 *int32` | `*server.Object` | 58 `AsObjectP(p1)` |
| [`sub_548220`](legacy/globals270.go#L48) | `a2 *float32` | `*server.Object` | 54 `AsObjectP(p2)` |
| [`sub_54A390`](legacy/globals270.go#L226) | `a1 int32` | `*server.Object` | 234 `AsObjectP(p1)` |
| [`sub_54C950`](legacy/globals270.go#L477) | `a1 int32` | `*server.Object` | 479 `AsObjectP(p1)` |
| [`sub_54CBD0`](legacy/globals270.go#L505) | `a1 int32` | `*server.Object` | 507 `AsObjectP(p1)` |
| [`sub_54E850`](legacy/globals270.go#L674) | `a1 int32` | `*server.Object` | 682 `AsObjectP(p1)` |
| [`sub_54EF60`](legacy/globals270.go#L711) | `a1 *float32` | `*server.Object` | 713 `AsObjectP(p1)` |
| [`sub_54EF60`](legacy/globals270.go#L711) | `a2 int32` | `*float2` | 715 `(*float2)(intPtr(a2))` |
| [`sub_54EF90`](legacy/globals270.go#L721) | `a2 int32` | `*types.Pointf` | 722 `(*types.Pointf)(intPtr(a2))` |
| [`sub_54EF90`](legacy/globals270.go#L721) | `a3 int32` | `*types.Pointf` | 723 `(*types.Pointf)(intPtr(a3))` |
| [`sub_54EF90`](legacy/globals270.go#L721) | `a4 int32` | `*server.Object` | 724 `AsObjectP(intPtr(a4))` |
| [`nox_xxx_updateShootingTrap_54F9A0`](legacy/globals270.go#L764) | `a1 int32` | `*server.Object` | 766 `AsObjectP(p1)` |
| [`sub_54FBB0`](legacy/globals270.go#L808) | `a1 int32` | `*server.Object` | 810 `AsObjectP(p1)` |
| [`nox_xxx_collideTrigger_54FCD0`](legacy/globals270.go#L834) | `a1 int32` | `*server.Object` | 836 `AsObjectP(p1)` |
| [`nox_xxx_collideTrigger_54FCD0`](legacy/globals270.go#L834) | `a2 int32` | `*server.Object` | 842 `AsObjectP(p2)` |
| [`nox_xxx_createSpark_54FD80`](legacy/globals270.go#L869) | `a8 int32` | `*nox_object_t` | 883 `(*nox_object_t)(intPtr(a8))` |
| [`sub_54FEF0`](legacy/globals270.go#L929) | `a2 int32` | `*server.Object` | 930 `AsObjectP(intPtr(a2))` |
| [`sub_5504B0`](legacy/globals270.go#L981) | `a2 int32` | `*server.Object` | 983 `AsObjectP(p2)` |

### `legacy/globals271.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_monsterRoamDeadEnd_545BB0`](legacy/globals271.go#L120) | `a2 int32` | `*server.Waypoint` | 131 `(*server.Waypoint)(p2)` |
| [`sub_547F20`](legacy/globals271.go#L382) | `a2 *float32` | `*float2` | 387 `(*float2)(unsafe.Pointer(a2))` |
| [`sub_548100`](legacy/globals271.go#L394) | `a2 int32` | `*server.Object` | 405 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_createWeapon_54C710`](legacy/globals271.go#L444) | `a1 int32` | `*server.Object` | 446 `AsObjectP(p1)` |

### `legacy/globals272.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mgenSetCreaturePos_54ED50`](legacy/globals272.go#L183) | `a1 int32` | `*server.Object` | 185 `AsObjectP(p1)` |
| [`nox_xxx_mgenSetCreaturePos_54ED50`](legacy/globals272.go#L183) | `a3 int32` | `*server.Object` | 191 `AsObjectP(p3)` |
| [`nox_xxx_mgenSetCreaturePos_54ED50`](legacy/globals272.go#L183) | `a4 int32` | `*server.Object` | 187 `AsObjectP(intPtr(a4))` |
| [`sub_54FFC0`](legacy/globals272.go#L345) | `a2 int32` | `*server.Object` | 347 `AsObjectP(p2)` |
| [`sub_550580`](legacy/globals272.go#L421) | `a2 *float32` | `*server.Object` | 423 `AsObjectP(p2)` |
| [`sub_551AE0`](legacy/globals272.go#L801) | `a1 int32` | `*server.Object` | 803 `AsObjectP(p1)` |
| [`sub_551C40`](legacy/globals272.go#L833) | `a1 int32` | `*server.Object` | 835 `AsObjectP(p1)` |

### `legacy/globals274.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_57A1E0`](legacy/globals274.go#L142) | `a1 *int32` | `*server.Settings2` | 148 `(*server.Settings2)(unsafe.Pointer(a1))` |
| [`sub_57A4D0`](legacy/globals274.go#L230) | `a3 int32` | `*nox_list_item_t` | 279 `(*nox_list_item_t)(intPtr(a3))` |
| [`sub_57A620`](legacy/globals274.go#L303) | `a3 int32` | `*server.Settings2` | 320 `(*server.Settings2)(intPtr(a3))` |
| [`sub_57AAA0`](legacy/globals274.go#L417) | `a2 *int8` | `*server.Settings2` | 418 `(*server.Settings2)(unsafe.Pointer(a2))` |
| [`sub_57AAA0`](legacy/globals274.go#L417) | `a3 *int32` | `*nox_list_item_t` | 460 `(*nox_list_item_t)(unsafe.Pointer(a3))` |
| [`sub_57CDB0`](legacy/globals274.go#L507) | `a2 *float32` | `*float2` | 509 `(*float2)(unsafe.Pointer(a2))` |

### `legacy/globals275.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_thing_slave_draw`](legacy/globals275.go#L27) | `a1 *int32` | `*nox_draw_viewport_t` | 30 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |
| [`nox_thing_static_draw`](legacy/globals275.go#L42) | `a1 *uint32` | `*nox_draw_viewport_t` | 45 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |
| [`nox_thing_static_random_draw`](legacy/globals275.go#L50) | `a1 *uint32` | `*nox_draw_viewport_t` | 53 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |
| [`nox_thing_falling_sparks_draw_4B7740`](legacy/globals275.go#L63) | `a2 int32` | `*noxrender.Viewport` | 75 `asViewportP(p2)` |
| [`nox_thing_flag_draw`](legacy/globals275.go#L104) | `a1 *int32` | `*noxrender.Viewport` | 110 `asViewportP(p1)` |
| [`nox_thing_trigger_draw`](legacy/globals275.go#L126) | `a1 *uint32` | `*noxrender.Viewport` | 128 `asViewportP(p1)` |

### `legacy/globals276.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_thing_cond_animate_draw`](legacy/globals276.go#L72) | `a1 *uint32` | `*nox_draw_viewport_t` | 97 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |
| [`nox_thing_maiden_draw`](legacy/globals276.go#L200) | `a1 *uint32` | `*nox_draw_viewport_t` | 209 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |
| [`nox_thing_boulder_draw`](legacy/globals276.go#L225) | `a1 *int32` | `*nox_draw_viewport_t` | 238 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |
| [`nox_client_screenParticleDraw_489700`](legacy/globals276.go#L306) | `a1p unsafe.Pointer` | `*noxrender.Viewport` | 311 `asViewportP(a1p)` |
| [`nox_xxx_plyrGiveExp_4EF3A0_exp_level`](legacy/globals276.go#L437) | `a1 int32` | `*server.Object` | 439 `AsObjectP(p1)` |

### `legacy/globals277.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_530A30_spell_execdur`](legacy/globals277.go#L29) | `a1 int32` | `*server.DurSpell` | 32 `asDurSpell(v1)` |
| [`nox_thing_undead_killer_draw`](legacy/globals277.go#L73) | `a1 *int32` | `*noxrender.Viewport` | 96 `asViewportP(p1)` |
| [`sub_4CCEA0`](legacy/globals277.go#L173) | `a1 *uint32` | `*client.Drawable` | 178 `AsDrawableP(v2)` |
| [`nox_thing_pressure_plate_draw`](legacy/globals277.go#L224) | `a1 *uint32` | `*noxrender.Viewport` | 231 `asViewportP(p1)` |
| [`nox_thing_harpoon_rope_draw`](legacy/globals277.go#L336) | `a1 *int32` | `*noxrender.Viewport` | 345 `asViewportP(p1)` |
| [`nox_xxx_guiObjlistLoad_4530C0`](legacy/globals277.go#L395) | `a1 int32` | `*nox_window` | 404 `(*nox_window)(intPtr(a1))` |
| [`nox_xxx_unitGiveXP_4EF270`](legacy/globals277.go#L451) | `a1 int32` | `*server.Object` | 453 `AsObjectP(p1)` |
| [`nox_xxx_soloMonsterKillReward_4EE500_obj_health`](legacy/globals277.go#L466) | `a1 int32` | `*server.Object` | 474 `AsObjectP(p1)` |
| [`nox_thing_vortex_draw`](legacy/globals277.go#L638) | `a1 *int32` | `*noxrender.Viewport` | 658 `asViewportP(p1)` |

### `legacy/globals278.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_thing_door_draw`](legacy/globals278.go#L16) | `a1 *uint32` | `*nox_draw_viewport_t` | 20 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |
| [`nox_thing_monster_gen_draw`](legacy/globals278.go#L84) | `a1 *int32` | `*nox_draw_viewport_t` | 144 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |
| [`nox_thing_bubble_draw`](legacy/globals278.go#L161) | `a1 *uint32` | `*noxrender.Viewport` | 184 `asViewportP(p1)` |
| [`sub_4CBF60`](legacy/globals278.go#L363) | `a1 int32` | `*nox_window` | 367 `(*nox_window)(intPtr(a1))` |
| [`sub_4CBF60`](legacy/globals278.go#L363) | `a3 int32` | `*nox_window` | 377 `(*nox_window)(intPtr(a3))` |
| [`sub_4A22A0`](legacy/globals278.go#L412) | `a1 int32` | `*nox_window` | 413 `(*nox_window)(intPtr(a1))` |
| [`sub_4A22A0`](legacy/globals278.go#L412) | `a2 *int32` | `*nox_window_data` | 414 `(*nox_window_data)(unsafe.Pointer(a2))` |
| [`nox_xxx_gui_4AD320`](legacy/globals278.go#L632) | `a1 int32` | `*nox_window` | 643 `(*nox_window)(intPtr(a1))` |
| [`sub_4A4A20`](legacy/globals278.go#L691) | `a3 *int32` | `*nox_window` | 696 `(*nox_window)(unsafe.Pointer(a3))` |
| [`nox_thing_animate_draw`](legacy/globals278.go#L872) | `a1 *uint32` | `*nox_draw_viewport_t` | 929 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |

### `legacy/globals279.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_451CF0`](legacy/globals279.go#L349) | `a1 *uint32` | `*soundInstance` | 350 `(*soundInstance)(unsafe.Pointer(a1))` |
| [`sub_451DC0`](legacy/globals279.go#L382) | `a1 int32` | `*soundInstance` | 383 `(*soundInstance)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`sub_452580`](legacy/globals279.go#L411) | `a1 *uint32` | `*soundInstance` | 412 `(*soundInstance)(unsafe.Pointer(a1))` |
| [`nox_xxx_createAtImpl_4191D0`](legacy/globals279.go#L597) | `a2p unsafe.Pointer` | `*server.ObjectTeam` | 603 `(*server.ObjectTeam)(a2p)` |
| [`nox_gui_newScrollListBox_4A4310`](legacy/globals279.go#L713) | `a7 int32` | `*nox_window_data` | 714 `(*nox_window_data)(intPtr(a7))` |

### `legacy/globals280.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`playerInfoStructParser_0`](legacy/globals280.go#L27) | `a1p unsafe.Pointer` | `*playerInfoLookup280` | 31 `(*playerInfoLookup280)(a1p)` |
| [`playerInfoStructParser_1`](legacy/globals280.go#L55) | `a1p unsafe.Pointer` | `*playerInfoLookup280` | 59 `(*playerInfoLookup280)(a1p)` |
| [`playerDropATrap`](legacy/globals280.go#L135) | `playerObj int32` | `*server.Object` | 139 `AsObjectP(unsafe.Pointer(uintptr(uint32(playerObj))))` |
| [`nox_thing_magic_draw`](legacy/globals280.go#L161) | `a1 *int32` | `*noxrender.Viewport` | 162 `asViewportP(unsafe.Pointer(a1))` |
| [`nox_thing_magic_missle_draw`](legacy/globals280.go#L188) | `a1 *int32` | `*noxrender.Viewport` | 189 `asViewportP(unsafe.Pointer(a1))` |
| [`nox_thing_magic_missle_tail_link_draw`](legacy/globals280.go#L215) | `a1 *uint32` | `*noxrender.Viewport` | 216 `asViewportP(unsafe.Pointer(a1))` |
| [`nox_thing_magic_tail_link_draw`](legacy/globals280.go#L245) | `a1 *uint32` | `*noxrender.Viewport` | 246 `asViewportP(unsafe.Pointer(a1))` |
| [`sub_4C15D0`](legacy/globals280.go#L466) | `a1 int32` | `*tradeRequest` | 470 `(*tradeRequest)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`sub_4C3CD0`](legacy/globals280.go#L620) | `a1 int32` | `*nox_window` | 626 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`sub_4C3CD0`](legacy/globals280.go#L620) | `a3 int32` | `*nox_window` | 634 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a3))))` |
| [`nox_xxx_guiSpelllistLoad_453850`](legacy/globals280.go#L676) | `a1 int32` | `*nox_window` | 682 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`sub_453C00`](legacy/globals280.go#L741) | `a3 *int32` | `*nox_window` | 756 `(*nox_window)(unsafe.Pointer(a3))` |

### `legacy/globals281.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4C27F0`](legacy/globals281.go#L432) | `a1 *uint32` | `*nox_window` | 438 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_thing_plasma_draw`](legacy/globals281.go#L629) | `a1 *int32` | `*noxrender.Viewport` | 630 `asViewportP(unsafe.Pointer(a1))` |

### `legacy/globals282.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_menuGameOnButton_445840`](legacy/globals282.go#L26) | `a1 *uint32` | `*nox_window` | 62 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_menuGameOnButton_445840`](legacy/globals282.go#L26) | `a3 *int32` | `*nox_window` | 30 `(*nox_window)(unsafe.Pointer(a3))` |
| [`nox_xxx_guiServerPlayersLoad_456270`](legacy/globals282.go#L205) | `a1 int32` | `*nox_window` | 218 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`sub_4567C0`](legacy/globals282.go#L261) | `a3 *int32` | `*nox_window` | 265 `(*nox_window)(unsafe.Pointer(a3))` |
| [`sub_457010`](legacy/globals282.go#L367) | `a1 int32` | `*server.Team` | 380 `asTeamP(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`sub_4B6770`](legacy/globals282.go#L669) | `a1 *int32` | `*noxrender.Viewport` | 670 `asViewportP(unsafe.Pointer(a1))` |
| [`nox_thing_pixie_draw`](legacy/globals282.go#L708) | `a1 *int32` | `*noxrender.Viewport` | 709 `asViewportP(unsafe.Pointer(a1))` |
| [`nox_thing_rain_orb_draw`](legacy/globals282.go#L785) | `a1 *uint32` | `*noxrender.Viewport` | 786 `asViewportP(unsafe.Pointer(a1))` |

### `legacy/globals283.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`wnd283`](legacy/globals283.go#L14) | `addr uint32` | `*nox_window` | 15 `(*nox_window)(unsafe.Pointer(uintptr(addr)))` |
| [`sub_471160`](legacy/globals283.go#L467) | `a1 int32` | `*nox_window` | 468 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |

### `legacy/globals284.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_43EE00`](legacy/globals284.go#L100) | `a1p unsafe.Pointer` | `*AudioSample` | 101 `(*AudioSample)(a1p)` |
| [`nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch`](legacy/globals284.go#L252) | `v10p unsafe.Pointer` | `*server.PlayerUpdateData` | 262 `(*server.PlayerUpdateData)(v10p)` |
| [`nox_xxx_bookDrawList_45BD40`](legacy/globals284.go#L654) | `a1 int32` | `*nox_window` | 664 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_xxx_bookDrawFn_45C7D0`](legacy/globals284.go#L914) | `a1 *uint32` | `*nox_window` | 927 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_lightningProc2_4BAE60`](legacy/globals284.go#L1155) | `a4 *int16` | `*int2` | 1192 `(*int2)(unsafe.Pointer(a4))` |
| [`lightningEndpoints284`](legacy/globals284.go#L1243) | `a1 *int32` | `*noxrender.Viewport` | 1244 `(*noxrender.Viewport)(unsafe.Pointer(a1))` |
| [`nox_thing_chain_lightning_bolt_draw`](legacy/globals284.go#L1313) | `a1 *int32` | `*noxrender.Viewport` | 1314 `(*noxrender.Viewport)(unsafe.Pointer(a1))` |

### `legacy/globals285.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`listBoxLineCount285`](legacy/globals285.go#L14) | `winAddr uint32` | `*nox_window` | 15 `(*nox_window)(unsafe.Pointer(uintptr(winAddr)))` |
| [`sub_46F080`](legacy/globals285.go#L920) | `a1 int32` | `*nox_window` | 936 `(*nox_window)(unsafe.Pointer(a1p))` |
| [`sub_46F080`](legacy/globals285.go#L920) | `a2 int32` | `*nox_window_data` | 937 `(*nox_window_data)(unsafe.Pointer(a2p))` |

### `legacy/globals286.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`wndDrawData286`](legacy/globals286.go#L11) | `addr uint32` | `*nox_window` | 12 `(*nox_window)(unsafe.Pointer(uintptr(addr)))` |
| [`sub_44E8E0`](legacy/globals286.go#L86) | `a2 int32` | `*nox_window_data` | 87 `(*nox_window_data)(unsafe.Pointer(uintptr(uint32(a2))))` |
| [`sub_44F0F0`](legacy/globals286.go#L244) | `a2 int32` | `*nox_window_data` | 245 `(*nox_window_data)(unsafe.Pointer(uintptr(uint32(a2))))` |
| [`sub_44F300`](legacy/globals286.go#L290) | `a2 int32` | `*nox_window_data` | 292 `(*nox_window_data)(unsafe.Pointer(uintptr(uint32(a2))))` |
| [`nox_client_showQuestBriefing2_450980`](legacy/globals286.go#L520) | `a1 int32` | `*questBriefingMsg` | 521 `(*questBriefingMsg)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_client_showQuestBriefing_450A30`](legacy/globals286.go#L547) | `a1 int32` | `*questBriefingMsg` | 548 `(*questBriefingMsg)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_xxx_spellPutInBox_45DEB0`](legacy/globals286.go#L575) | `a1 *int32` | `*quickBar` | 585 `(*quickBar)(unsafe.Pointer(a1))` |
| [`sub_45F480`](legacy/globals286.go#L892) | `a1 int32` | `*nox_window` | 893 `(*nox_window)(intPtr(a1))` |
| [`sub_45F9B0`](legacy/globals286.go#L904) | `a1 *uint32` | `*nox_window` | 908 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_quickbarDraw_45FAC0`](legacy/globals286.go#L927) | `a1 *uint32` | `*nox_window` | 930 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_quickBarDrawFn_45FBD0`](legacy/globals286.go#L946) | `yTop int32` | `*nox_window` | 948 `(*nox_window)(unsafe.Pointer(v1))` |
| [`nox_xxx_quickBarWarriorDraw_45FDE0`](legacy/globals286.go#L1003) | `yTop int32` | `*nox_window` | 1005 `(*nox_window)(unsafe.Pointer(v1))` |

### `legacy/globals287.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_guiServerOptionsProcPre_4585D0`](legacy/globals287.go#L379) | `a3 int32` | `*nox_window` | 381 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a3))))` |
| [`sub_459880`](legacy/globals287.go#L679) | `a1 int32` | `*server.Settings2` | 681 `(*server.Settings2)(p)` |

### `legacy/globals288.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_client_gui_serverInfoBlockCheckExp_439370`](legacy/globals288.go#L1053) | `a2 int32` | `*Nox_gui_server_ent_t` | 1054 `(*Nox_gui_server_ent_t)(intPtr(a2))` |
| [`nox_client_gui_serverInfoBlock_4394D0`](legacy/globals288.go#L1069) | `a1 int32` | `*Nox_gui_server_ent_t` | 1070 `(*Nox_gui_server_ent_t)(intPtr(a1))` |
| [`nox_xxx_windowMultiplayerSub_439E70`](legacy/globals288.go#L1226) | `a3 *int32` | `*nox_window` | 1227 `(*nox_window)(unsafe.Pointer(a3))` |

### `legacy/globals289.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4617C0`](legacy/globals289.go#L58) | `a3 unsafe.Pointer` | `*server.ModifierInitData` | 76 `(*server.ModifierInitData)(a3)` |
| [`sub_4649B0`](legacy/globals289.go#L731) | `a1 int32` | `*client.Drawable` | 735 `AsDrawableP(intPtr(a1))` |

### `legacy/globals290.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_410390`](legacy/globals290.go#L11) | `a1 int32` | `*client.Drawable` | 21 `AsDrawableP(intPtr(a1))` |
| [`nox_xxx_cliPlayerRespawn_417680`](legacy/globals290.go#L274) | `a1 int32` | `*server.Player` | 275 `AsPlayerP(intPtr(a1))` |

### `legacy/globals291.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_545240`](legacy/globals291.go#L24) | `a2 *float32` | `*float2` | 26 `(*float2)(unsafe.Pointer(a2))` |
| [`sub_54A990`](legacy/globals291.go#L448) | `a3 int32` | `*server.Object` | 452 `AsObjectP(p3)` |
| [`nox_xxx_playerCursorScanFn_54AFB0`](legacy/globals291.go#L579) | `a2 *float32` | `*float2` | 608 `(*float2)(p2)` |
| [`nox_xxx_mobGeneratorSpawn_54F070`](legacy/globals291.go#L1170) | `a1 int32` | `*server.Object` | 1174 `AsObjectP(p1)` |
| [`nox_xxx_mobGeneratorSpawn_54F070`](legacy/globals291.go#L1170) | `a2 int32` | `*float2` | 1214 `(*float2)(p2)` |
| [`nox_xxx_mobGeneratorSpawn_54F070`](legacy/globals291.go#L1170) | `a3 int32` | `*server.Object` | 1184 `AsObjectP(p3)` |
| [`nox_xxx_unitCreatureCopyUC_54F2B0`](legacy/globals291.go#L1238) | `a1 int32` | `*server.Object` | 1241 `AsObjectP(p1)` |

### `legacy/globals292.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_guiKick_48D0A0`](legacy/globals292.go#L14) | `a3 *int32` | `*nox_window` | 18 `(*nox_window)(unsafe.Pointer(a3))` |
| [`sub_48D5A0`](legacy/globals292.go#L141) | `a1 int32` | `*sequenceMessage` | 142 `(*sequenceMessage)(intPtr(a1))` |
| [`nox_xxx_createTextBubble_48D880`](legacy/globals292.go#L214) | `a1p unsafe.Pointer` | `*textBubblePacket292` | 215 `(*textBubblePacket292)(a1p)` |
| [`sub_48DCF0`](legacy/globals292.go#L365) | `a1 *uint32` | `*noxrender.Viewport` | 369 `asViewportP(p3)` |
| [`sub_4948B0`](legacy/globals292.go#L671) | `a1 int32` | `*server.Team` | 694 `(*server.Team)(p1)` |
| [`nox_xxx_netCliProcUpdateStream_494A60`](legacy/globals292.go#L731) | `a3 *uint32` | `*image.Point` | 751 `(*image.Point)(unsafe.Pointer(a3))` |
| [`nox_xxx_netCliUpdateStream2_494C30`](legacy/globals292.go#L772) | `a3 *int32` | `*image.Point` | 783 `(*image.Point)(unsafe.Pointer(a3))` |
| [`sub_495210`](legacy/globals292.go#L816) | `a1 int32` | `*deathReport` | 818 `(*deathReport)(p1)` |

### `legacy/globals293.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_495500`](legacy/globals293.go#L41) | `a1 *int32` | `*deathFeedEntry293` | 42 `(*deathFeedEntry293)(unsafe.Pointer(a1))` |
| [`sub_495BF0`](legacy/globals293.go#L193) | `a1 int32` | `*client.Drawable` | 199 `AsDrawableP(p1)` |
| [`sub_495BF0`](legacy/globals293.go#L193) | `a2 int32` | `*spriteTrail` | 195 `(*spriteTrail)(intPtr(a2))` |
| [`sub_495D00`](legacy/globals293.go#L237) | `a1 *uint32` | `*client.Drawable` | 244 `AsDrawableP(p1)` |
| [`sub_495D00`](legacy/globals293.go#L237) | `a2 int32` | `*spriteTrail` | 239 `(*spriteTrail)(intPtr(a2))` |
| [`sub_495D00`](legacy/globals293.go#L237) | `a3 *uint32` | `*noxrender.Viewport` | 268 `asViewportP(p3)` |
| [`nox_xxx_fxDrawTurnUndead_499880`](legacy/globals293.go#L301) | `a1 *int16` | `*point16_293` | 307 `(*point16_293)(unsafe.Pointer(a1))` |
| [`sub_49B420`](legacy/globals293.go#L475) | `a3 *int32` | `*nox_window` | 477 `(*nox_window)(unsafe.Pointer(a3))` |
| [`nox_xxx_clientAddRayEffect_49C160`](legacy/globals293.go#L574) | `a1 int32` | `*rayEffectPacket293` | 602 `(*rayEffectPacket293)(p1)` |
| [`nox_xxx_wnd_49C760`](legacy/globals293.go#L666) | `a3 *int32` | `*nox_window` | 668 `(*nox_window)(unsafe.Pointer(a3))` |
| [`sub_49CA60`](legacy/globals293.go#L677) | `a3 *int32` | `*nox_window` | 679 `(*nox_window)(unsafe.Pointer(a3))` |

### `legacy/globals294.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_50D2A0`](legacy/globals294.go#L112) | `a1 int32` | `*server.Object` | 115 `AsObjectP(p1)` |
| [`sub_50D2A0`](legacy/globals294.go#L112) | `a2 int32` | `*u32Pair294` | 116 `(*u32Pair294)(p2)` |
| [`nox_xxx_creatureActuallyMove_50D3B0`](legacy/globals294.go#L163) | `a1 *float32` | `*server.Object` | 165 `AsObjectP(p1)` |
| [`sub_50DE80`](legacy/globals294.go#L470) | `a2 *float32` | `*float2` | 486 `(*float2)(unsafe.Pointer(a2))` |

### `legacy/globals295.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateSentryGlobe_510E60`](legacy/globals295.go#L15) | `a1 int32` | `*server.Object` | 17 `AsObjectP(p1)` |
| [`nox_xxx_monsterGoPatrol_515680`](legacy/globals295.go#L217) | `a2p unsafe.Pointer` | `*monsterPatrolArgs295` | 224 `(*monsterPatrolArgs295)(a2p)` |
| [`sub_518040`](legacy/globals295.go#L425) | `arg0 int32` | `*float2` | 429 `(*float2)(intPtr(arg0))` |
| [`sub_5180B0`](legacy/globals295.go#L439) | `a1 int32` | `*server.Object` | 447 `AsObjectP(p1)` |
| [`sub_5180B0`](legacy/globals295.go#L439) | `a2 int32` | `*radiusArgs` | 444 `(*radiusArgs)(intPtr(a2))` |
| [`nox_xxx_netSpriteUpdate_518AE0`](legacy/globals295.go#L512) | `a1 int32` | `*nox_object_t` | 553 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_spawnHecubahQuest_51A5A0`](legacy/globals295.go#L724) | `a1 *int32` | `*float2` | 765 `(*float2)(p1)` |
| [`nox_xxx_spawnNecroQuest_51A7A0`](legacy/globals295.go#L783) | `a1 *int32` | `*float2` | 819 `(*float2)(p1)` |

### `legacy/globals296.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4282F0`](legacy/globals296.go#L94) | `a1 int32` | `*gameReport` | 95 `(*gameReport)(intPtr(a1))` |
| [`sub_4282F0`](legacy/globals296.go#L94) | `a2 int32` | `*reportPlayer` | 118 `(*reportPlayer)(intPtr(a2))` |
| [`sub_4285C0`](legacy/globals296.go#L137) | `a1 *int16` | `*scoreReport` | 145 `(*scoreReport)(unsafe.Pointer(a1))` |

### `legacy/globals297.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_42ADA0`](legacy/globals297.go#L115) | `a1 int32` | `*gameReport` | 116 `(*gameReport)(intPtr(a1))` |
| [`sub_42B810`](legacy/globals297.go#L228) | `a1 *int16` | `*scoreReport` | 229 `(*scoreReport)(unsafe.Pointer(a1))` |
| [`sub_438EF0`](legacy/globals297.go#L436) | `a1 *uint32` | `*nox_window` | 438 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_439050`](legacy/globals297.go#L454) | `a1 int32` | `*nox_window` | 494 `(*nox_window)(intPtr(a1))` |
| [`sub_439050`](legacy/globals297.go#L454) | `a3 *int32` | `*nox_window` | 461 `(*nox_window)(unsafe.Pointer(a3))` |
| [`sub_439D00`](legacy/globals297.go#L505) | `a1 *int32` | `*nox_window` | 507 `(*nox_window)(unsafe.Pointer(a1))` |

### `legacy/globals298.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4BDC70`](legacy/globals298.go#L183) | `a1 *int32` | `*server.Settings2` | 196 `(*server.Settings2)(unsafe.Pointer(a1))` |
| [`nox_xxx_windowAdvancedServProc_4BDDB0`](legacy/globals298.go#L218) | `a3 *int32` | `*nox_window` | 222 `(*nox_window)(unsafe.Pointer(a3))` |
| [`sub_4BE120`](legacy/globals298.go#L279) | `a1 int32` | `*server.Settings` | 280 `(*server.Settings)(intPtr(a1))` |
| [`sub_4BE330`](legacy/globals298.go#L319) | `a3 *int32` | `*nox_window` | 332 `(*nox_window)(unsafe.Pointer(a3))` |
| [`sub_4BF7E0`](legacy/globals298.go#L550) | `a1 *uint32` | `*int2` | 551 `(*int2)(unsafe.Pointer(a1))` |
| [`sub_4BFCD0`](legacy/globals298.go#L637) | `a3 *int32` | `*nox_window` | 639 `(*nox_window)(unsafe.Pointer(a3))` |
| [`sub_4C01C0`](legacy/globals298.go#L695) | `a3 *int32` | `*nox_window` | 699 `(*nox_window)(unsafe.Pointer(a3))` |

### `legacy/globals299.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4C0C90`](legacy/globals299.go#L134) | `a3 *int32` | `*nox_window` | 136 `(*nox_window)(unsafe.Pointer(a3))` |
| [`sub_4C11E0`](legacy/globals299.go#L234) | `a1 *uint32` | `*int2` | 248 `(*int2)(unsafe.Pointer(a1))` |
| [`nox_xxx_tradeClientAddItem_4C1790`](legacy/globals299.go#L332) | `a1 int32` | `*tradeAddItemPkt299` | 336 `(*tradeAddItemPkt299)(intPtr(a1))` |
| [`sub_4C1B50`](legacy/globals299.go#L393) | `a1 int32` | `*tradeGoldPkt299` | 397 `(*tradeGoldPkt299)(intPtr(a1))` |
| [`nox_xxx_guiDrawSummonBox_4C1FE0`](legacy/globals299.go#L419) | `a1 *uint32` | `*nox_window` | 444 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_clientOrderCreature_4C2A60`](legacy/globals299.go#L605) | `a1 int32` | `*windowWidgetInt299` | 611 `(*windowWidgetInt299)(intPtr(a1))` |
| [`nox_xxx_wndSummonProc_4C2B10`](legacy/globals299.go#L622) | `a1 *uint32` | `*nox_window` | 632 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_4C2C60`](legacy/globals299.go#L654) | `a1 *uint32` | `*nox_window` | 656 `(*nox_window)(unsafe.Pointer(a1))` |

### `legacy/globals300.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_drawObject_4C4770_draw`](legacy/globals300.go#L28) | `img unsafe.Pointer` | `*nox_video_bag_image_t` | 271 `(*nox_video_bag_image_t)(img)` |
| [`nox_xxx_sprite_4CA540`](legacy/globals300.go#L377) | `a1 *uint32` | `*noxrender.Viewport` | 404 `asViewportP(p1)` |
| [`nox_gui_newProgressBar_4CAF10`](legacy/globals300.go#L412) | `a1 int32` | `*nox_window` | 417 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_gui_newProgressBar_4CAF10`](legacy/globals300.go#L412) | `a7 *uint32` | `*nox_window_data` | 413 `(*nox_window_data)(unsafe.Pointer(a7))` |
| [`sub_4CAFF0`](legacy/globals300.go#L428) | `a2 *uint32` | `*nox_window_data` | 430 `(*nox_window_data)(unsafe.Pointer(a2))` |
| [`sub_4CCD00`](legacy/globals300.go#L666) | `a2 int32` | `*client.Drawable` | 667 `AsDrawableP(intPtr(a2))` |
| [`nox_xxx_updDrawFist_4CCDB0`](legacy/globals300.go#L685) | `a2 int32` | `*client.Drawable` | 686 `AsDrawableP(intPtr(a2))` |
| [`sub_4CCE70`](legacy/globals300.go#L710) | `a2 *uint32` | `*client.Drawable` | 711 `AsDrawableP(unsafe.Pointer(a2))` |
| [`sub_4CD090`](legacy/globals300.go#L717) | `a2 *uint32` | `*client.Drawable` | 718 `AsDrawableP(unsafe.Pointer(a2))` |
| [`sub_4CD0C0`](legacy/globals300.go#L724) | `a2 *uint32` | `*client.Drawable` | 725 `AsDrawableP(unsafe.Pointer(a2))` |
| [`sub_4CD0F0`](legacy/globals300.go#L731) | `a2 *uint32` | `*client.Drawable` | 732 `AsDrawableP(unsafe.Pointer(a2))` |
| [`sub_4CD120`](legacy/globals300.go#L738) | `a2 *uint32` | `*client.Drawable` | 739 `AsDrawableP(unsafe.Pointer(a2))` |

### `legacy/globals301.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4626C0`](legacy/globals301.go#L191) | `a1 int32` | `*client.Drawable` | 195 `AsDrawableP(intPtr(a1))` |
| [`sub_462700`](legacy/globals301.go#L211) | `a1 int32` | `*client.Drawable` | 215 `AsDrawableP(intPtr(a1))` |
| [`sub_4633B0`](legacy/globals301.go#L231) | `a1 int32` | `*client.Drawable` | 232 `AsDrawableP(intPtr(a1))` |
| [`nox_xxx_inventoryDrawAllMB_463430`](legacy/globals301.go#L252) | `a1 int32` | `*nox_window` | 254 `(*nox_window)(p1)` |
| [`nox_xxx_clientTradeMB_4657E0`](legacy/globals301.go#L548) | `a1 *uint32` | `*int2` | 549 `(*int2)(unsafe.Pointer(a1))` |
| [`sub_465CD0`](legacy/globals301.go#L597) | `a1 *uint32` | `*int2` | 602 `(*int2)(unsafe.Pointer(a1))` |
| [`sub_466220`](legacy/globals301.go#L719) | `a3 *int32` | `*nox_window` | 725 `(*nox_window)(unsafe.Pointer(a3))` |

### `legacy/globals302.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_466BA0`](legacy/globals302.go#L93) | `a1 *uint32` | `*nox_window` | 97 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_466ED0`](legacy/globals302.go#L107) | `a1 int32` | `*nox_window` | 114 `(*nox_window)(intPtr(a1))` |
| [`sub_46A7E0`](legacy/globals302.go#L429) | `a1 *uint32` | `*nox_window` | 431 `(*nox_window)(unsafe.Pointer(a1))` |

### `legacy/globals303.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_471250`](legacy/globals303.go#L26) | `a1 *uint32` | `*nox_window` | 27 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_471450`](legacy/globals303.go#L119) | `a1 *uint32` | `*nox_window` | 122 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_guiBottleSlotDrawFn_471A80`](legacy/globals303.go#L133) | `a1 *uint32` | `*nox_window` | 134 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_472540`](legacy/globals303.go#L220) | `a1 int32` | `*client.Drawable` | 226 `AsDrawableP(p)` |
| [`nox_xxx_drawWalls_473C10`](legacy/globals303.go#L603) | `data unsafe.Pointer` | `*server.Wall` | 612 `asWallP(v3)` |

### `legacy/globals305.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_teamRenameMB_418CD0`](legacy/globals305.go#L75) | `a1 *uint16` | `*server.Team` | 81 `asTeamP(a1p)` |
| [`sub_418D80`](legacy/globals305.go#L92) | `a1 int32` | `*server.Team` | 100 `asTeamP(a1p)` |
| [`nox_xxx_netChangeTeamMb_419570`](legacy/globals305.go#L126) | `a1p unsafe.Pointer` | `*server.ObjectTeam` | 130 `(*server.ObjectTeam)(a1p)` |
| [`sub_4196D0`](legacy/globals305.go#L161) | `a1p unsafe.Pointer` | `*server.ObjectTeam` | 162 `(*server.ObjectTeam)(a1p)` |
| [`sub_4196D0`](legacy/globals305.go#L161) | `a2p unsafe.Pointer` | `*server.Team` | 169 `asTeamP(a2p)` |
| [`sub_41A590`](legacy/globals305.go#L315) | `a2p unsafe.Pointer` | `*savedPlayerInfo` | 320 `(*savedPlayerInfo)(v2)` |
| [`nox_xxx_guiFieldbook_41B420`](legacy/globals305.go#L769) | `a1p unsafe.Pointer` | `*server.Object` | 770 `AsObjectP(a1p)` |

### `legacy/globals307.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_425790`](legacy/globals307.go#L26) | `a1 *int32` | `*nox_list_item_t` | 29 `(*nox_list_item_t)(unsafe.Pointer(a1))` |
| [`sub_4257F0`](legacy/globals307.go#L46) | `a1 *int32` | `*nox_list_item_t` | 48 `(*nox_list_item_t)(unsafe.Pointer(a1))` |
| [`sub_425CA0`](legacy/globals307.go#L97) | `a1 int32` | `*server.Player` | 107 `AsPlayerP(intPtr(a1))` |
| [`sub_425CA0`](legacy/globals307.go#L97) | `a2 int32` | `*server.Player` | 107 `AsPlayerP(intPtr(a2))` |
| [`nox_xxx_comJournalEntryRemove_427630`](legacy/globals307.go#L255) | `a1 int32` | `*server.Object` | 256 `AsObjectP(intPtr(a1))` |
| [`sub_427DF0`](legacy/globals307.go#L273) | `a1 int32` | `*int2` | 275 `(*int2)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`sub_427DF0`](legacy/globals307.go#L273) | `a2 *int32` | `*int4` | 274 `(*int4)(unsafe.Pointer(a2))` |

### `legacy/globals308.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updDrawColorlight_4CE390`](legacy/globals308.go#L14) | `a1 *uint32` | `*noxrender.Viewport` | 17 `(*noxrender.Viewport)(unsafe.Pointer(a1))` |
| [`nox_xxx_colorLightAlterB0ArrayColor_4CE440`](legacy/globals308.go#L37) | `a1 int32` | `*client.Drawable` | 38 `AsDrawableP(intPtr(a1))` |
| [`nox_xxx_colorLightAlterIntensity_4CE610`](legacy/globals308.go#L86) | `a1 int32` | `*client.Drawable` | 87 `AsDrawableP(intPtr(a1))` |
| [`nox_xxx_colorLightAlterRadius_4CE760`](legacy/globals308.go#L125) | `a1 int32` | `*client.Drawable` | 126 `AsDrawableP(intPtr(a1))` |
| [`sub_4CE8C0`](legacy/globals308.go#L166) | `a1 int32` | `*client.Drawable` | 167 `AsDrawableP(intPtr(a1))` |
| [`sub_4CE960`](legacy/globals308.go#L186) | `a1 int32` | `*client.Drawable` | 187 `AsDrawableP(intPtr(a1))` |
| [`sub_4CEBA0`](legacy/globals308.go#L220) | `a1 int32` | `*nox_window` | 233 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`sub_4CF060`](legacy/globals308.go#L295) | `a3 *int32` | `*nox_window` | 298 `(*nox_window)(unsafe.Pointer(a3))` |

### `legacy/globals310.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_playerIncrementElimDeath_4D8D40`](legacy/globals310.go#L14) | `a1 int32` | `*server.Object` | 15 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_playerReportAnything_4D9900`](legacy/globals310.go#L80) | `a1 int32` | `*server.Object` | 81 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_effectRegeneration_4E01D0`](legacy/globals310.go#L485) | `a1 int32` | `*server.ModifierEff` | 503 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_effectRegeneration_4E01D0`](legacy/globals310.go#L485) | `a2 int32` | `*server.Object` | 489 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_stunEffect_4E04D0`](legacy/globals310.go#L516) | `a1 int32` | `*server.ModifierEff` | 525 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_stunEffect_4E04D0`](legacy/globals310.go#L516) | `a4 int32` | `*server.Object` | 517 `AsObjectP(intPtr(a4))` |
| [`nox_xxx_confuseEffect_4E0670`](legacy/globals310.go#L534) | `a1 int32` | `*server.ModifierEff` | 543 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_confuseEffect_4E0670`](legacy/globals310.go#L534) | `a4 int32` | `*server.Object` | 535 `AsObjectP(intPtr(a4))` |
| [`nox_xxx_lightngEffect_4E06F0`](legacy/globals310.go#L552) | `a1 int32` | `*server.ModifierEff` | 558 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_lightngEffect_4E06F0`](legacy/globals310.go#L552) | `a4 int32` | `*server.Object` | 556 `AsObjectP(intPtr(a4))` |
| [`nox_xxx_drainMEffect_4E0740`](legacy/globals310.go#L564) | `a1 int32` | `*server.ModifierEff` | 568 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_drainMEffect_4E0740`](legacy/globals310.go#L564) | `a3 int32` | `*nox_object_t` | 572 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a3))))` |
| [`nox_xxx_drainMEffect_4E0740`](legacy/globals310.go#L564) | `a4 int32` | `*server.Object` | 565 `AsObjectP(intPtr(a4))` |
| [`nox_xxx_vampirismEffect_4E07C0`](legacy/globals310.go#L583) | `a1 int32` | `*server.ModifierEff` | 595 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_vampirismEffect_4E07C0`](legacy/globals310.go#L583) | `a3 int32` | `*nox_object_t` | 599 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a3))))` |
| [`nox_xxx_vampirismEffect_4E07C0`](legacy/globals310.go#L583) | `a4 int32` | `*server.Object` | 587 `AsObjectP(intPtr(a4))` |
| [`nox_xxx_poisonEffect_4E0850`](legacy/globals310.go#L609) | `a1 int32` | `*server.ModifierEff` | 616 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_poisonEffect_4E0850`](legacy/globals310.go#L609) | `a3 int32` | `*server.Object` | 613 `AsObjectP(intPtr(a3))` |
| [`nox_xxx_poisonEffect_4E0850`](legacy/globals310.go#L609) | `a4 int32` | `*server.Object` | 610 `AsObjectP(intPtr(a4))` |
| [`nox_xxx_sympathyEffect_4E08E0`](legacy/globals310.go#L625) | `a1 int32` | `*server.ModifierEff` | 629 `(*server.ModifierEff)(intPtr(a1))` |
| [`nox_xxx_sympathyEffect_4E08E0`](legacy/globals310.go#L625) | `a3 int32` | `*nox_object_t` | 635 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a3))))` |
| [`nox_xxx_damageDefaultProc_4E0B30`](legacy/globals310.go#L638) | `a1 int32` | `*server.Object` | 642 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_damageDefaultProc_4E0B30`](legacy/globals310.go#L638) | `a2 int32` | `*server.Object` | 670 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_damageDefaultProc_4E0B30`](legacy/globals310.go#L638) | `a3 int32` | `*server.Object` | 672 `AsObjectP(intPtr(a3))` |
| [`nox_xxx_gameballOnPlayerDamage_4E1230`](legacy/globals310.go#L879) | `a1 int32` | `*server.Object` | 901 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_gameballOnPlayerDamage_4E1230`](legacy/globals310.go#L879) | `a2 int32` | `*server.Object` | 880 `AsObjectP(intPtr(a2))` |
| [`sub_4E14B0`](legacy/globals310.go#L917) | `a1 int32` | `*server.Object` | 918 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_damageArmor_4E1500`](legacy/globals310.go#L925) | `a1 int32` | `*server.Object` | 926 `AsObjectP(intPtr(a1))` |

### `legacy/globals311.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4A2560`](legacy/globals311.go#L12) | `a1 *uint32` | `*int2` | 13 `(*int2)(unsafe.Pointer(a1))` |
| [`sub_4A2560`](legacy/globals311.go#L12) | `a2 int32` | `*Nox_gui_server_ent_t` | 14 `(*Nox_gui_server_ent_t)(unsafe.Pointer(uintptr(uint32(a2))))` |
| [`sub_4A25C0`](legacy/globals311.go#L23) | `a2 *int32` | `*nox_list_item_t` | 25 `(*nox_list_item_t)(unsafe.Pointer(a2))` |
| [`sub_4A2610`](legacy/globals311.go#L33) | `a1 int32` | `*nox_window` | 44 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`sub_4A2610`](legacy/globals311.go#L33) | `a2 *uint32` | `*int2` | 48 `(*int2)(unsafe.Pointer(a2))` |
| [`sub_4A2610`](legacy/globals311.go#L33) | `a3 *int32` | `*nox_list_item_t` | 35 `(*nox_list_item_t)(unsafe.Pointer(a3))` |
| [`nox_xxx_wndListboxProcWithoutData10_4A28E0`](legacy/globals311.go#L91) | `a1 *uint32` | `*nox_window` | 93 `(*nox_window)(v4)` |
| [`nox_xxx_wndListBox_4A2D10`](legacy/globals311.go#L254) | `a1 int32` | `*gui.Window` | 255 `(*gui.Window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_xxx_wndListBox_4A3A70`](legacy/globals311.go#L721) | `a1 int32` | `*gui.Window` | 722 `(*gui.Window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_xxx_wndListBoxAddLine_4A3AC0`](legacy/globals311.go#L735) | `a3 *uint32` | `*nox_window` | 736 `(*nox_window)(unsafe.Pointer(a3))` |
| [`nox_xxx_wndListboxInit_4A3C00`](legacy/globals311.go#L778) | `a1 int32` | `*gui.Window` | 783 `(*gui.Window)(unsafe.Pointer(p1))` |
| [`nox_xxx_wndListboxInit_4A3C00`](legacy/globals311.go#L778) | `a2 int32` | `*listBoxState` | 788 `(*listBoxState)(unsafe.Pointer(uintptr(uint32(a2))))` |
| [`g311DrawListboxItems`](legacy/globals311.go#L795) | `a1 *uint32` | `*nox_window` | 799 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_wndListboxDrawNoImage_4A3C50`](legacy/globals311.go#L859) | `a1 *uint32` | `*nox_window` | 860 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_wndListboxDrawNoImage_4A3C50`](legacy/globals311.go#L859) | `a2 int32` | `*nox_window_data` | 862 `(*nox_window_data)(unsafe.Pointer(uintptr(uint32(a2))))` |
| [`nox_xxx_wndListboxDrawWithImage_4A3FC0`](legacy/globals311.go#L912) | `a1 *uint32` | `*nox_window` | 913 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_wndListboxDrawWithImage_4A3FC0`](legacy/globals311.go#L912) | `a2 int32` | `*nox_window_data` | 915 `(*nox_window_data)(unsafe.Pointer(uintptr(uint32(a2))))` |

### `legacy/globals312.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4A7270`](legacy/globals312.go#L177) | `a1 int32` | `*nox_window` | 184 `(*nox_window)(intPtr(a1))` |
| [`sub_4A7330`](legacy/globals312.go#L191) | `a3 *int32` | `*nox_window` | 200 `(*nox_window)(unsafe.Pointer(a3))` |
| [`nox_xxx_wndRadioButtonProc_4A84E0`](legacy/globals312.go#L267) | `a1 *uint32` | `*nox_window` | 268 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_wndRadioButtonProcPre_4A93C0`](legacy/globals312.go#L335) | `a1 int32` | `*nox_window` | 336 `(*nox_window)(intPtr(a1))` |
| [`sub_4AABE0`](legacy/globals312.go#L476) | `a3 *int32` | `*nox_window` | 482 `(*nox_window)(unsafe.Pointer(a3))` |
| [`sub_4AB390`](legacy/globals312.go#L654) | `a3 *int32` | `*nox_window` | 661 `(*nox_window)(unsafe.Pointer(a3))` |

### `legacy/globals313.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_windowServerOptionsGeneralProc_4AD5D0`](legacy/globals313.go#L103) | `a3 *int32` | `*nox_window` | 105 `(*nox_window)(unsafe.Pointer(a3))` |
| [`nox_xxx_windowOptionsProc_4ADF30`](legacy/globals313.go#L273) | `a3 *int32` | `*nox_window` | 279 `(*nox_window)(unsafe.Pointer(a3))` |
| [`sub_4B4860`](legacy/globals313.go#L416) | `a1 int32` | `*nox_window` | 417 `(*nox_window)(intPtr(a1))` |
| [`nox_xxx_wndScrollBoxDraw_4B4BA0`](legacy/globals313.go#L502) | `a1 int32` | `*nox_window` | 503 `(*nox_window)(intPtr(a1))` |
| [`nox_gui_newSlider_4B4EE0`](legacy/globals313.go#L588) | `a1 int32` | `*nox_window` | 594 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_gui_newSlider_4B4EE0`](legacy/globals313.go#L588) | `a7 *uint32` | `*nox_window_data` | 589 `(*nox_window_data)(unsafe.Pointer(a7))` |
| [`nox_gui_newSlider_4B4EE0`](legacy/globals313.go#L588) | `a8 *float32` | `*nox_slider_data` | 590 `(*nox_slider_data)(unsafe.Pointer(a8))` |
| [`sub_4B5010`](legacy/globals313.go#L630) | `a1 int32` | `*nox_window` | 631 `(*nox_window)(intPtr(a1))` |
| [`nox_xxx_wndScrollBoxProc_4B5320`](legacy/globals313.go#L695) | `a1 int32` | `*nox_window` | 696 `(*nox_window)(intPtr(a1))` |
| [`sub_4B6880`](legacy/globals313.go#L838) | `a1 *uint32` | `*nox_draw_viewport_t` | 841 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |
| [`sub_4B6B80`](legacy/globals313.go#L880) | `a1 *int32` | `*nox_draw_viewport_t` | 925 `(*nox_draw_viewport_t)(unsafe.Pointer(a1))` |

### `legacy/globals314.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_clientOnCursorHover_477050`](legacy/globals314.go#L76) | `a2 int32` | `*int2` | 115 `(*int2)(intPtr(a2))` |
| [`sub_478480`](legacy/globals314.go#L293) | `a3 *int32` | `*nox_window` | 303 `(*nox_window)(unsafe.Pointer(a3))` |
| [`nox_xxx_guiDialog_479B00`](legacy/globals314.go#L558) | `a3 *int32` | `*nox_window` | 562 `(*nox_window)(unsafe.Pointer(a3))` |
| [`sub_479C40`](legacy/globals314.go#L588) | `a1 *uint32` | `*nox_window` | 592 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_479C40`](legacy/globals314.go#L588) | `a2 int32` | `*nox_window_data` | 596 `(*nox_window_data)(unsafe.Pointer(uintptr(uint32(a2))))` |
| [`nox_xxx_edgeDraw_480EF0`](legacy/globals314.go#L599) | `a1 int32` | `*nox_video_bag_image_t` | 605 `(*nox_video_bag_image_t)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`tileStart`](legacy/globals314.go#L735) | `point *uint32` | `*int2` | 736 `(*int2)(unsafe.Pointer(point))` |
| [`nox_xxx_tileDraw_4815E0`](legacy/globals314.go#L742) | `a2 int32` | `*nox_video_bag_image_t` | 744 `(*nox_video_bag_image_t)(intPtr(a2))` |

### `legacy/globals315.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_drawTexEdgesProbably_481900`](legacy/globals315.go#L15) | `a2 *uint32` | `*tileEdgeRef` | 16 `(*tileEdgeRef)(unsafe.Pointer(a2))` |

### `legacy/globals316.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_484C00`](legacy/globals316.go#L14) | `a1 int32` | `*spriteLight` | 15 `(*spriteLight)(intPtr(a1))` |
| [`nox_xxx_spriteChangeLightSize_484C30`](legacy/globals316.go#L22) | `a1 int32` | `*spriteLight` | 23 `(*spriteLight)(intPtr(a1))` |
| [`sub_484CE0`](legacy/globals316.go#L29) | `a1 int32` | `*spriteLight` | 33 `(*spriteLight)(intPtr(a1))` |
| [`nox_xxx_spriteChangeIntensity_484D70_light_intensity`](legacy/globals316.go#L40) | `a1 int32` | `*spriteLight` | 44 `(*spriteLight)(intPtr(a1))` |
| [`sub_486B60`](legacy/globals316.go#L52) | `a1 int32` | `*audioBag` | 53 `(*audioBag)(intPtr(a1))` |
| [`sub_486FA0`](legacy/globals316.go#L132) | `a1 int32` | `*audioDriverDef` | 135 `(*audioDriverDef)(intPtr(a1))` |
| [`sub_487310`](legacy/globals316.go#L175) | `a1 *uint32` | `*nox_list_item_t` | 178 `(*nox_list_item_t)(unsafe.Pointer(a1))` |
| [`sub_4873C0`](legacy/globals316.go#L187) | `a3 int32` | `*nox_audio_channel_t` | 188 `(*nox_audio_channel_t)(intPtr(a3))` |
| [`sub_487750`](legacy/globals316.go#L250) | `a1 int32` | `*nox_audio_channel_t` | 251 `(*nox_audio_channel_t)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`sub_487C50`](legacy/globals316.go#L278) | `a1 int32` | `*audioQueue` | 279 `(*audioQueue)(intPtr(a1))` |
| [`g316WndEditKey`](legacy/globals316.go#L288) | `a1 *uint32` | `*nox_window` | 289 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_wndEditDrawNoImage_488160`](legacy/globals316.go#L393) | `a1 int32` | `*nox_window` | 394 `(*nox_window)(intPtr(a1))` |
| [`nox_xxx_wndEditDrawNoImage_488160`](legacy/globals316.go#L393) | `a2 int32` | `*nox_window_data` | 395 `(*nox_window_data)(intPtr(a2))` |
| [`nox_gui_newEntryField_488500`](legacy/globals316.go#L480) | `a7 int32` | `*gui.WindowData` | 481 `asWindowDataP(intPtr(a7))` |
| [`nox_xxx_wndEditProcPre_488710`](legacy/globals316.go#L527) | `a1 int32` | `*nox_window` | 528 `(*nox_window)(intPtr(a1))` |
| [`nox_xxx_wndEditDrawWithImage_488870`](legacy/globals316.go#L568) | `a1 int32` | `*nox_window` | 569 `(*nox_window)(intPtr(a1))` |
| [`nox_xxx_wndEditDrawWithImage_488870`](legacy/globals316.go#L568) | `a2 int32` | `*nox_window_data` | 570 `(*nox_window_data)(intPtr(a2))` |
| [`sub_489B80`](legacy/globals316.go#L769) | `a1 int32` | `*nox_window` | 780 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_xxx_windowMplayFilterProc_489E70`](legacy/globals316.go#L831) | `a3 *int32` | `*nox_window` | 838 `(*nox_window)(unsafe.Pointer(a3))` |

### `legacy/globals317.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F80C0`](legacy/globals317.go#L142) | `a1 int32` | `*server.Object` | 143 `AsObjectP(intPtr(a1))` |

### `legacy/globals318.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_playerAddGold_4FA590`](legacy/globals318.go#L85) | `a1 int32` | `*server.Object` | 86 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_playerSubGold_4FA5D0`](legacy/globals318.go#L91) | `a1 int32` | `*server.Object` | 92 `AsObjectP(intPtr(a1))` |
| [`sub_4FD030`](legacy/globals318.go#L492) | `a1 int32` | `*server.Object` | 493 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_collide_4FDF90`](legacy/globals318.go#L651) | `a1 int32` | `*server.Object` | 652 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_collide_4FDF90`](legacy/globals318.go#L651) | `a2 int32` | `*server.Object` | 653 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_spellByBookInsert_4FE340`](legacy/globals318.go#L676) | `a1 int32` | `*server.Object` | 677 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_summonStart_500DA0`](legacy/globals318.go#L866) | `a1 int32` | `*server.DurSpell` | 867 `(*server.DurSpell)(intPtr(a1))` |
| [`sub_500F40`](legacy/globals318.go#L934) | `a1 int32` | `*server.DurSpell` | 938 `(*server.DurSpell)(intPtr(a1))` |
| [`sub_500F40`](legacy/globals318.go#L934) | `a2 unsafe.Pointer` | `*types.Pointf` | 943 `(*types.Pointf)(a2)` |
| [`nox_xxx_charmCreature1_5011F0`](legacy/globals318.go#L981) | `a1 *int32` | `*server.DurSpell` | 982 `(*server.DurSpell)(unsafe.Pointer(a1))` |
| [`nox_xxx_charmCreatureFinish_5013E0`](legacy/globals318.go#L1056) | `a1 *int32` | `*server.DurSpell` | 1057 `(*server.DurSpell)(unsafe.Pointer(a1))` |
| [`nox_xxx_charmCreature2_501690`](legacy/globals318.go#L1147) | `a1 int32` | `*server.DurSpell` | 1148 `(*server.DurSpell)(intPtr(a1))` |
| [`nox_xxx_banishUnit_5017F0`](legacy/globals318.go#L1158) | `unit int32` | `*server.Object` | 1167 `AsObjectP(intPtr(unit))` |
| [`sub_501C00`](legacy/globals318.go#L1182) | `a1 *float32` | `*float2` | 1204 `(*float2)(unsafe.Pointer(a1))` |

### `legacy/globals319.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_506870`](legacy/globals319.go#L11) | `a2 int32` | `*server.Object` | 13 `AsObjectP(intPtr(a2))` |
| [`sub_5068E0`](legacy/globals319.go#L28) | `a2 int32` | `*server.Object` | 34 `AsObjectP(intPtr(a2))` |
| [`sub_509120`](legacy/globals319.go#L148) | `a1 *uint32` | `*server.Object` | 149 `AsObjectP(unsafe.Pointer(a1))` |

### `legacy/globals320.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_44E6F0`](legacy/globals320.go#L98) | `a1 *uint32` | `*nox_window` | 102 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_44E6F0`](legacy/globals320.go#L98) | `xLeft int32` | `*nox_window_data` | 116 `(*nox_window_data)(unsafe.Pointer(uintptr(uint32(xLeft))))` |
| [`sub_451850`](legacy/globals320.go#L276) | `a2 int32` | `*nox_audio_channel_t` | 295 `(*nox_audio_channel_t)(intPtr(a2))` |
| [`sub_451CA0`](legacy/globals320.go#L376) | `a1 *uint32` | `*soundInstance` | 377 `(*soundInstance)(unsafe.Pointer(a1))` |
| [`sub_451F30`](legacy/globals320.go#L389) | `a1 int32` | `*soundInstance` | 390 `(*soundInstance)(intPtr(a1))` |
| [`sub_452050`](legacy/globals320.go#L405) | `a1 *uint32` | `*soundInstance` | 406 `(*soundInstance)(unsafe.Pointer(a1))` |
| [`nox_xxx_draw_452300`](legacy/globals320.go#L429) | `a1 *uint32` | `*soundEvent` | 443 `(*soundEvent)(unsafe.Pointer(a1))` |
| [`sub_452BD0`](legacy/globals320.go#L528) | `a1 int32` | `*nox_memfile` | 529 `(*nox_memfile)(intPtr(a1))` |

### `legacy/globals321.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4533D0`](legacy/globals321.go#L12) | `a3 int32` | `*nox_window` | 26 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a3))))` |
| [`nox_xxx_guiServerAccessLoad_4541D0`](legacy/globals321.go#L101) | `a1 int32` | `*nox_window` | 113 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_xxx_windowAccessProc_454BA0`](legacy/globals321.go#L240) | `a3 *int32` | `*nox_window` | 251 `(*nox_window)(unsafe.Pointer(a3))` |

### `legacy/globals322.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_456BB0`](legacy/globals322.go#L16) | `a1 int32` | `*server.Team` | 43 `(*server.Team)(intPtr(a1))` |
| [`sub_457460`](legacy/globals322.go#L141) | `a1 int32` | `*server.Settings2` | 145 `(*server.Settings2)(unsafe.Pointer(p))` |
| [`nox_xxx_windowServerOptionsDrawProc_458500`](legacy/globals322.go#L248) | `a1 *uint32` | `*nox_window` | 251 `(*nox_window)(unsafe.Pointer(a1))` |
| [`sub_459AA0`](legacy/globals322.go#L446) | `a1p unsafe.Pointer` | `*server.Settings2` | 447 `(*server.Settings2)(a1p)` |
| [`nox_xxx_cliNextMinimapObj_459EC0`](legacy/globals322.go#L502) | `a1 int32` | `*client.Drawable` | 503 `AsDrawableP(intPtr(a1))` |

### `legacy/globals323.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g323SetAnim`](legacy/globals323.go#L188) | `animGlobal uint32` | `*ImageRef` | 189 `AsImageRefP(unsafe.Pointer(uintptr(animGlobal)))` |
| [`nox_xxx_bookListWndProc_45B5F0`](legacy/globals323.go#L351) | `a1 int32` | `*nox_window` | 372 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_xxx_bookWndFn_45CC10`](legacy/globals323.go#L577) | `a1 *uint32` | `*nox_window` | 591 `(*nox_window)(unsafe.Pointer(a1))` |

### `legacy/globals324.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_45D7D0`](legacy/globals324.go#L290) | `a1 *int32` | `*int2` | 294 `(*int2)(unsafe.Pointer(a1))` |
| [`sub_45D7D0`](legacy/globals324.go#L290) | `a2 *int32` | `*int2` | 295 `(*int2)(unsafe.Pointer(a2))` |
| [`nox_xxx_spellKeyPackSetSpell_45DC40`](legacy/globals324.go#L334) | `a1 int32` | `*quickBar` | 335 `(*quickBar)(intPtr(a1))` |

### `legacy/globals325.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_quickBarWnd_45EF50`](legacy/globals325.go#L11) | `a1 int32` | `*nox_window` | 12 `(*nox_window)(intPtr(a1))` |
| [`sub_45F520`](legacy/globals325.go#L168) | `a1 int32` | `*nox_window` | 169 `(*nox_window)(intPtr(a1))` |
| [`sub_45F5D0`](legacy/globals325.go#L196) | `a1 *uint32` | `*nox_window` | 197 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_quickbarTrapUpDownProc_45F630`](legacy/globals325.go#L208) | `a1 int32` | `*nox_window` | 209 `(*nox_window)(intPtr(a1))` |
| [`nox_xxx_quickbarTrapButtonProc_45F7A0`](legacy/globals325.go#L237) | `a1 *uint32` | `*nox_window` | 250 `(*nox_window)(unsafe.Pointer(a1))` |
| [`nox_xxx_quickbarTrapProc_45FB90`](legacy/globals325.go#L308) | `a1 int32` | `*nox_window` | 314 `(*nox_window)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_xxx_quickBarInitWindow_4601F0`](legacy/globals325.go#L339) | `a1 int32` | `*quickBar` | 340 `(*quickBar)(intPtr(a1))` |

### `legacy/globals327.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_onFrameLightning_52F8A0`](legacy/globals327.go#L12) | `pSrc unsafe.Pointer` | `*server.DurSpell` | 15 `asDurSpell(pSrc)` |
| [`nox_xxx_lightningSpellTrapEffect_530020`](legacy/globals327.go#L312) | `a2 int32` | `*nox_object_t` | 327 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a2))))` |
| [`nox_xxx_spellTagCreature_530160`](legacy/globals327.go#L344) | `a1 *uint32` | `*server.DurSpell` | 346 `asDurSpell(p)` |
| [`nox_xxx_spellBlink2_530310`](legacy/globals327.go#L382) | `a1 *uint32` | `*server.DurSpell` | 384 `asDurSpell(p)` |

### `legacy/globals328.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spellBlink1_530380`](legacy/globals328.go#L12) | `a1 *int32` | `*server.DurSpell` | 13 `(*server.DurSpell)(unsafe.Pointer(a1))` |
| [`nox_xxx_spellTeleportCreateWake_530560`](legacy/globals328.go#L76) | `a1 int32` | `*nox_object_t` | 89 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_spellTeleportCreateWake_530560`](legacy/globals328.go#L76) | `a2 *int32` | `*float2` | 88 `(*float2)(unsafe.Pointer(a2))` |
| [`nox_xxx_spellTeleportCreateWake_530560`](legacy/globals328.go#L76) | `a3 *uint32` | `*float2` | 87 `(*float2)(unsafe.Pointer(a3))` |
| [`sub_5305D0`](legacy/globals328.go#L96) | `a1 *uint32` | `*server.DurSpell` | 97 `(*server.DurSpell)(unsafe.Pointer(a1))` |
| [`sub_530650`](legacy/globals328.go#L115) | `a1 *int32` | `*server.DurSpell` | 116 `(*server.DurSpell)(unsafe.Pointer(a1))` |
| [`nox_xxx_castTele_530820`](legacy/globals328.go#L198) | `a1 int32` | `*server.DurSpell` | 199 `(*server.DurSpell)(intPtr(a1))` |
| [`sub_530880`](legacy/globals328.go#L210) | `a1 *int32` | `*server.DurSpell` | 211 `(*server.DurSpell)(unsafe.Pointer(a1))` |
| [`nox_xxx_castTTT_530B70`](legacy/globals328.go#L273) | `a1 *int32` | `*server.DurSpell` | 274 `(*server.DurSpell)(unsafe.Pointer(a1))` |
| [`sub_530CA0`](legacy/globals328.go#L322) | `a1 int32` | `*server.DurSpell` | 323 `(*server.DurSpell)(intPtr(a1))` |
| [`sub_530D30`](legacy/globals328.go#L355) | `a1 *int32` | `*server.DurSpell` | 356 `(*server.DurSpell)(unsafe.Pointer(a1))` |

### `legacy/globals329.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_manaBomb_530F90`](legacy/globals329.go#L12) | `a1 *uint32` | `*server.DurSpell` | 18 `asDurSpell(p)` |
| [`nox_xxx_manaBombBoom_5310C0`](legacy/globals329.go#L49) | `a1 *int32` | `*server.DurSpell` | 53 `asDurSpell(p)` |
| [`sub_531290`](legacy/globals329.go#L114) | `a1 int32` | `*server.DurSpell` | 116 `asDurSpell(p)` |
| [`nox_xxx_spellTurnUndeadCreate_531310`](legacy/globals329.go#L137) | `a1 *uint32` | `*server.DurSpell` | 140 `asDurSpell(p)` |
| [`sub_531490`](legacy/globals329.go#L174) | `a1 *uint32` | `*server.DurSpell` | 177 `asDurSpell(p)` |
| [`sub_5314F0`](legacy/globals329.go#L188) | `a1 int32` | `*server.DurSpell` | 190 `asDurSpell(p)` |
| [`sub_531560`](legacy/globals329.go#L207) | `a1 int32` | `*server.DurSpell` | 209 `asDurSpell(p)` |
| [`nox_xxx_plasmaSmth_531580`](legacy/globals329.go#L216) | `a1 int32` | `*server.DurSpell` | 222 `asDurSpell(p)` |
| [`nox_xxx_plasmaShot_531600`](legacy/globals329.go#L241) | `a1 int32` | `*server.DurSpell` | 248 `asDurSpell(p)` |
| [`nox_xxx_spellCreateMoonglow_531A00`](legacy/globals329.go#L395) | `a1 *uint32` | `*server.DurSpell` | 399 `asDurSpell(p)` |
| [`sub_531AF0`](legacy/globals329.go#L429) | `a1 int32` | `*server.DurSpell` | 431 `asDurSpell(p)` |

### `legacy/globals330.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g330PushAction`](legacy/globals330.go#L14) | `a1 int32` | `*nox_object_t` | 15 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_xxx_TODOsomeCallingMeleeAttack_531B40`](legacy/globals330.go#L18) | `a2 int32` | `*nox_object_t` | 28 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a2))))` |
| [`nox_xxx_monsterAction_531C60`](legacy/globals330.go#L43) | `a1 int32` | `*server.Object` | 46 `AsObjectP(p1)` |
| [`nox_xxx_monsterAction_531C60`](legacy/globals330.go#L43) | `a2 int32` | `*server.Object` | 78 `AsObjectP(p2)` |
| [`sub_532390`](legacy/globals330.go#L220) | `a1 int32` | `*server.Object` | 223 `AsObjectP(p1)` |
| [`sub_532390`](legacy/globals330.go#L220) | `a2 int32` | `*server.Object` | 229 `AsObjectP(p2)` |

### `legacy/globals331.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mobCalcDir_533CC0`](legacy/globals331.go#L137) | `a1 int32` | `*server.Object` | 145 `AsObjectP(p1)` |
| [`nox_xxx_mobCalcDir_533CC0`](legacy/globals331.go#L137) | `a2 *float32` | `*float2` | 142 `(*float2)(unsafe.Pointer(a2))` |
| [`nox_xxx_projectileTraceHit_537850`](legacy/globals331.go#L233) | `a1 int32` | `*server.Object` | 238 `AsObjectP(p1)` |
| [`nox_xxx_sMakeScorch_537AF0`](legacy/globals331.go#L338) | `a1 *float32` | `*float2` | 355 `(*float2)(unsafe.Pointer(a1))` |

### `legacy/globals332.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_playerTraceAttack_538330`](legacy/globals332.go#L20) | `a2 int32` | `*attackData` | 24 `(*attackData)(intPtr(a2))` |
| [`sub_538510`](legacy/globals332.go#L65) | `a2 int32` | `*attackData` | 70 `(*attackData)(intPtr(a2))` |
| [`sub_539FB0`](legacy/globals332.go#L332) | `a1 *uint32` | `*server.Object` | 334 `AsObjectP(p1)` |
| [`nox_xxx_playerTryReloadQuiver_539FF0`](legacy/globals332.go#L342) | `a1 *uint32` | `*server.Object` | 344 `AsObjectP(p1)` |

### `legacy/globals333.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_equipWeaponNPC_53A030`](legacy/globals333.go#L19) | `a1 int32` | `*server.Object` | 22 `AsObjectP(p1)` |
| [`sub_53A0F0`](legacy/globals333.go#L52) | `a1 int32` | `*server.Object` | 54 `AsObjectP(p1)` |
| [`nox_xxx_NPCEquipWeapon_53A2C0`](legacy/globals333.go#L124) | `a1 int32` | `*server.Object` | 127 `AsObjectP(p1)` |
| [`sub_53A3D0`](legacy/globals333.go#L169) | `a1 *uint32` | `*server.Object` | 174 `AsObjectP(p1)` |
| [`sub_53A680`](legacy/globals333.go#L273) | `a1 int32` | `*server.Object` | 275 `AsObjectP(p1)` |
| [`nox_xxx_dropWeapon_53AB10`](legacy/globals333.go#L395) | `a1 int32` | `*nox_object_t` | 396 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_xxx_dropWeapon_53AB10`](legacy/globals333.go#L395) | `a2 *uint32` | `*nox_object_t` | 396 `(*nox_object_t)(unsafe.Pointer(a2))` |
| [`nox_xxx_dropWeapon_53AB10`](legacy/globals333.go#L395) | `a3 *int32` | `*float2` | 396 `(*float2)(unsafe.Pointer(a3))` |

### `legacy/globals334.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateProjTrail_53AEC0`](legacy/globals334.go#L32) | `a1 int32` | `*server.Object` | 34 `AsObjectP(p1)` |
| [`nox_xxx_getRechargeRate_53C940`](legacy/globals334.go#L352) | `a1 *uint32` | `*server.Object` | 357 `AsObjectP(p1)` |

### `legacy/globals336.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_53E3A0`](legacy/globals336.go#L14) | `a1 int32` | `*server.Object` | 21 `AsObjectP(p1)` |
| [`nox_xxx_NPCEquipArmor_53E520`](legacy/globals336.go#L88) | `a1 int32` | `*server.Object` | 95 `AsObjectP(p1)` |
| [`sub_53E600`](legacy/globals336.go#L127) | `a1 *uint32` | `*server.Object` | 132 `AsObjectP(p1)` |
| [`g336HasAnyMod`](legacy/globals336.go#L191) | `mods unsafe.Pointer` | `*server.ModifierInitData` | 195 `(*server.ModifierInitData)(mods)` |
| [`nox_xxx_dropArmor_53EB70`](legacy/globals336.go#L301) | `a1 int32` | `*nox_object_t` | 302 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a1))))` |
| [`nox_xxx_dropArmor_53EB70`](legacy/globals336.go#L301) | `a2 *uint32` | `*nox_object_t` | 302 `(*nox_object_t)(unsafe.Pointer(a2))` |
| [`nox_xxx_dropArmor_53EB70`](legacy/globals336.go#L301) | `a3 *int32` | `*float2` | 302 `(*float2)(unsafe.Pointer(a3))` |

### `legacy/globals337.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_wandShot_53F480`](legacy/globals337.go#L110) | `a3 *int32` | `*float2` | 116 `(*float2)(unsafe.Pointer(a3))` |
| [`nox_xxx_useFireWand_53F670`](legacy/globals337.go#L185) | `a2 int32` | `*server.Object` | 197 `AsObjectP(p2)` |
| [`nox_xxx_respawnPlayerImpl_53FBC0`](legacy/globals337.go#L204) | `a1 *float32` | `*float2` | 208 `(*float2)(unsafe.Pointer(a1))` |
| [`nox_xxx_castPixies_540440`](legacy/globals337.go#L233) | `a3 int32` | `*nox_object_t` | 242 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a3))))` |
| [`nox_xxx_mobCast_541300`](legacy/globals337.go#L322) | `a3 int32` | `*server.SpellAcceptArg` | 329 `(*server.SpellAcceptArg)(p3)` |

### `legacy/globals338.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g338RenameCb`](legacy/globals338.go#L14) | `v4 unsafe.Pointer` | `*nox_object_t` | 15 `(*nox_object_t)(v4)` |
| [`nox_xxx_mobActionDead1_544D80`](legacy/globals338.go#L150) | `a1 *uint32` | `*server.Object` | 153 `AsObjectP(p1)` |
| [`nox_xxx_createReleasedSoul_544E60`](legacy/globals338.go#L184) | `a1 int32` | `*server.Object` | 193 `AsObjectP(p1)` |

### `legacy/globals339.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4E23C0`](legacy/globals339.go#L41) | `a2 int32` | `*server.Object` | 55 `AsObjectP(p2)` |
| [`sub_4E23C0`](legacy/globals339.go#L41) | `a3 int32` | `*server.Object` | 59 `AsObjectP(p3)` |
| [`nox_xxx_damageMonsterGen_4E27D0`](legacy/globals339.go#L100) | `a3 int32` | `*server.Object` | 112 `AsObjectP(p3)` |

### `legacy/globals340.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4E5F40`](legacy/globals340.go#L142) | `a1 int32` | `*nox_object_t` | 148 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_spawnSomeBarrel_4E7470`](legacy/globals340.go#L217) | `a1 int32` | `*nox_object_t` | 218 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_spawnSomeBarrel_4E7470`](legacy/globals340.go#L217) | `a2 int32` | `*float2` | 245 `(*float2)(intPtr(a2))` |
| [`nox_xxx_collideDoor_4E8AC0`](legacy/globals340.go#L333) | `a3 int32` | `*nox_object_t` | 352 `(*nox_object_t)(p3)` |

### `legacy/globals341.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideManadrain_4E9490`](legacy/globals341.go#L148) | `a2 int32` | `*server.Object` | 152 `AsObjectP(p2)` |
| [`nox_xxx_collideSulphurShot_4E9E50`](legacy/globals341.go#L395) | `a1 int32` | `*server.Object` | 397 `AsObjectP(intPtr(a1))` |

### `legacy/globals342.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideWebbing_4EA380`](legacy/globals342.go#L78) | `a1 int32` | `*nox_object_t` | 85 `(*nox_object_t)(p1)` |
| [`sub_4EA400`](legacy/globals342.go#L100) | `a2 int32` | `*server.Object` | 105 `AsObjectP(p2)` |
| [`sub_4EA7A0`](legacy/globals342.go#L219) | `a1 int32` | `*nox_object_t` | 220 `(*nox_object_t)(intPtr(a1))` |
| [`sub_4EA800`](legacy/globals342.go#L239) | `a2 int32` | `*server.Object` | 250 `AsObjectP(p2)` |
| [`nox_xxx_collideSpellPedestal_4EAD20`](legacy/globals342.go#L350) | `a1 int32` | `*server.Object` | 354 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_collideSpellPedestal_4EAD20`](legacy/globals342.go#L350) | `a2 int32` | `*nox_object_t` | 354 `(*nox_object_t)(intPtr(a2))` |

### `legacy/globals343.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideBearTrap_4EB890`](legacy/globals343.go#L105) | `a2 int32` | `*nox_object_t` | 111 `(*nox_object_t)(p2)` |
| [`nox_xxx_collidePoisonGasTrap_4EB910`](legacy/globals343.go#L126) | `a2 int32` | `*nox_object_t` | 132 `(*nox_object_t)(p2)` |
| [`sub_4EBB50`](legacy/globals343.go#L202) | `a2 int32` | `*server.Object` | 206 `AsObjectP(p2)` |

### `legacy/globals344.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4ED050`](legacy/globals344.go#L31) | `a1 int32` | `*server.Object` | 39 `AsObjectP(p1)` |
| [`nox_GlyphDrop_4ED500`](legacy/globals344.go#L184) | `a1 int32` | `*server.Object` | 196 `AsObjectP(p1)` |
| [`nox_xxx_dropTrap_4ED580`](legacy/globals344.go#L206) | `a2 int32` | `*nox_object_t` | 213 `(*nox_object_t)(p2)` |
| [`nox_xxx_dropCrown_4ED5E0`](legacy/globals344.go#L220) | `a3 *int32` | `*float2` | 242 `(*float2)(unsafe.Pointer(a3))` |
| [`nox_xxx_dropTreasure_4ED710`](legacy/globals344.go#L260) | `a2 int32` | `*nox_object_t` | 263 `(*nox_object_t)(p2)` |
| [`nox_xxx_dropTreasure_4ED710`](legacy/globals344.go#L260) | `a3 *int32` | `*float2` | 263 `(*float2)(unsafe.Pointer(a3))` |
| [`nox_xxx_drop_4ED810`](legacy/globals344.go#L293) | `a3 *float32` | `*float2` | 296 `(*float2)(unsafe.Pointer(a3))` |
| [`nox_xxx_invForceDropItem_4ED930`](legacy/globals344.go#L335) | `a2 *uint32` | `*nox_object_t` | 340 `(*nox_object_t)(unsafe.Pointer(a2))` |
| [`sub_4EDDE0`](legacy/globals344.go#L480) | `a1 int32` | `*nox_object_t` | 483 `(*nox_object_t)(p1)` |
| [`sub_4EDDE0`](legacy/globals344.go#L480) | `a2 *uint32` | `*nox_object_t` | 483 `(*nox_object_t)(p2)` |
| [`sub_4EDDE0`](legacy/globals344.go#L480) | `a3 *int32` | `*float2` | 483 `(*float2)(unsafe.Pointer(a3))` |
| [`nox_xxx_dropFood_4EDE50`](legacy/globals344.go#L493) | `a1 int32` | `*nox_object_t` | 499 `(*nox_object_t)(p1)` |
| [`nox_xxx_dropFood_4EDE50`](legacy/globals344.go#L493) | `a3 *int32` | `*float2` | 499 `(*float2)(unsafe.Pointer(a3))` |

### `legacy/globals345.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_chest_4EDF00`](legacy/globals345.go#L14) | `a2 int32` | `*server.Object` | 46 `AsObjectP(p2)` |
| [`nox_xxx_playerManaSub_4EEBF0`](legacy/globals345.go#L281) | `unit int32` | `*server.Object` | 284 `AsObjectP(p)` |
| [`nox_xxx_playerManaRefresh_4EECF0`](legacy/globals345.go#L306) | `unit int32` | `*server.Object` | 309 `AsObjectP(p)` |
| [`nox_xxx_abilGivePlayerAll_4EED40`](legacy/globals345.go#L320) | `a1 int32` | `*server.Object` | 325 `AsObjectP(p1)` |

### `legacy/globals346.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_server_rewardgen_activateMarker_4F0720`](legacy/globals346.go#L236) | `a1 int32` | `*server.Object` | 237 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_rewardSpellBook_4F09F0`](legacy/globals346.go#L312) | `a1 int32` | `*server.Object` | 313 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_rewardFieldGuide_4F0D20`](legacy/globals346.go#L445) | `a1 int32` | `*server.Object` | 446 `AsObjectP(intPtr(a1))` |

### `legacy/globals348.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F2C30`](legacy/globals348.go#L233) | `a1 int32` | `*server.Object` | 249 `AsObjectP(p1)` |
| [`nox_xxx_pickupTreasure_4F3580`](legacy/globals348.go#L308) | `a2 int32` | `*nox_object_t` | 311 `(*nox_object_t)(p2)` |
| [`nox_xxx_pickupAmmo_4F3B00`](legacy/globals348.go#L357) | `a1 int32` | `*server.Object` | 360 `AsObjectP(p1)` |

### `legacy/globals351.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_server_handler_PlayerDamage_4E17B0`](legacy/globals351.go#L11) | `a3 int32` | `*server.Object` | 118 `AsObjectP(intPtr(a3))` |

### `legacy/globals360.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_523150`](legacy/globals360.go#L35) | `p *float32` | `*float2` | 36 `(*float2)(unsafe.Pointer(p))` |
| [`nox_xxx_netSparkExplosionFx_5231B0`](legacy/globals360.go#L39) | `p *float32` | `*float2` | 40 `(*float2)(unsafe.Pointer(p))` |
| [`nox_xxx_sendGeneratorBreakFX_523200`](legacy/globals360.go#L43) | `p *float32` | `*float2` | 44 `(*float2)(unsafe.Pointer(p))` |
| [`nox_xxx_sendArrowTrapFX_5238A0`](legacy/globals360.go#L47) | `p *float32` | `*float2` | 48 `(*float2)(unsafe.Pointer(p))` |
| [`nox_xxx_netSendVampFx_523270`](legacy/globals360.go#L51) | `coords *int16` | `*int4` | 52 `(*int4)(unsafe.Pointer(coords))` |
| [`nox_xxx_netSendShieldFx_523670`](legacy/globals360.go#L65) | `unit int32` | `*server.Object` | 67 `AsObjectP(p)` |
| [`nox_xxx_netSendShieldFx_523670`](legacy/globals360.go#L65) | `source *float32` | `*float2` | 70 `(*float2)(unsafe.Pointer(source))` |

### `legacy/globals364.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sightDistanceSq`](legacy/globals364.go#L12) | `a unsafe.Pointer` | `*server.Object` | 13 `AsObjectP(a)` |
| [`sightDistanceSq`](legacy/globals364.go#L12) | `b unsafe.Pointer` | `*server.Object` | 13 `AsObjectP(b)` |
| [`nox_xxx_aiLostSight_528560`](legacy/globals364.go#L18) | `unit int32` | `*server.Object` | 20 `AsObjectP(p)` |
| [`nox_xxx_monsterVisionSeeEnemy_5287B0`](legacy/globals364.go#L82) | `candidate int32` | `*nox_object_t` | 104 `(*nox_object_t)(t)` |
| [`sub_528910`](legacy/globals364.go#L114) | `unit int32` | `*server.Object` | 115 `AsObjectP(intPtr(unit))` |
| [`sightMovementSq`](legacy/globals364.go#L208) | `p unsafe.Pointer` | `*server.Object` | 209 `AsObjectP(p)` |
| [`nox_xxx_monsterCmdSend_528BD0`](legacy/globals364.go#L214) | `source int32` | `*server.Object` | 230 `AsObjectP(intPtr(source))` |

### `legacy/globals367.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`spellSound367`](legacy/globals367.go#L14) | `target int32` | `*nox_object_t` | 15 `(*nox_object_t)(intPtr(target))` |
| [`nox_xxx_castPull_52BFA0`](legacy/globals367.go#L39) | `source int32` | `*server.Object` | 41 `AsObjectP(intPtr(source))` |
| [`nox_xxx_castPush_52C000`](legacy/globals367.go#L46) | `source int32` | `*server.Object` | 48 `AsObjectP(intPtr(source))` |
| [`nox_xxx_castFumble_52C060`](legacy/globals367.go#L53) | `source int32` | `*server.Object` | 83 `AsObjectP(intPtr(source))` |
| [`enchant367`](legacy/globals367.go#L89) | `target int32` | `*nox_object_t` | 91 `(*nox_object_t)(intPtr(target))` |
| [`nox_xxx_castConfuse_52C1E0`](legacy/globals367.go#L94) | `caster int32` | `*nox_object_t` | 99 `(*nox_object_t)(intPtr(caster))` |
| [`nox_xxx_castStun_52C2C0`](legacy/globals367.go#L103) | `caster int32` | `*nox_object_t` | 118 `(*nox_object_t)(intPtr(caster))` |
| [`nox_xxx_castBurn_52C3E0`](legacy/globals367.go#L129) | `args int32` | `*server.SpellAcceptArg` | 135 `(*server.SpellAcceptArg)(intPtr(args))` |
| [`nox_xxx_useShock_52C5A0`](legacy/globals367.go#L161) | `source int32` | `*server.Object` | 166 `AsObjectP(intPtr(source))` |
| [`nox_xxx_castPoison_52C720`](legacy/globals367.go#L175) | `caster int32` | `*nox_object_t` | 180 `(*nox_object_t)(intPtr(caster))` |
| [`nox_xxx_mapPushUnitsAround_52E040`](legacy/globals367.go#L232) | `pos unsafe.Pointer` | `*types.Pointf` | 233 `(*types.Pointf)(pos)` |
| [`nox_xxx_unitPushAroundFn_52E0E0`](legacy/globals367.go#L243) | `args **int32` | `*radialPush` | 244 `(*radialPush)(unsafe.Pointer(args))` |

### `legacy/globals368.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`placeTeleportMarker`](legacy/globals368.go#L52) | `source int32` | `*server.Object` | 59 `AsObjectP(intPtr(source))` |
| [`sub_52CCD0`](legacy/globals368.go#L98) | `caster int32` | `*nox_object_t` | 102 `(*nox_object_t)(intPtr(caster))` |
| [`sub_52CF90`](legacy/globals368.go#L144) | `unit int32` | `*server.Object` | 146 `AsObjectP(p)` |
| [`sub_52CF90`](legacy/globals368.go#L144) | `source int32` | `*nox_object_t` | 155 `(*nox_object_t)(intPtr(source))` |

### `legacy/globals369.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`spellDestination`](legacy/globals369.go#L34) | `args int32` | `*server.SpellAcceptArg` | 36 `(*server.SpellAcceptArg)(intPtr(args))` |
| [`spawnFallingSpell`](legacy/globals369.go#L49) | `owner int32` | `*nox_object_t` | 56 `(*nox_object_t)(intPtr(owner))` |
| [`nox_xxx_castFist_52D3C0`](legacy/globals369.go#L66) | `caster int32` | `*nox_object_t` | 74 `(*nox_object_t)(intPtr(caster))` |
| [`nox_xxx_castMeteor_52D9D0`](legacy/globals369.go#L163) | `caster int32` | `*nox_object_t` | 168 `(*nox_object_t)(intPtr(caster))` |
| [`nox_xxx_castMeteor_52D9D0`](legacy/globals369.go#L163) | `args int32` | `*server.SpellAcceptArg` | 178 `(*server.SpellAcceptArg)(intPtr(args))` |
| [`nox_xxx_castToxicCloud_52DB60`](legacy/globals369.go#L183) | `caster int32` | `*nox_object_t` | 192 `(*nox_object_t)(intPtr(caster))` |
| [`nox_xxx_spellArachna_52DC80`](legacy/globals369.go#L200) | `caster int32` | `*nox_object_t` | 207 `(*nox_object_t)(intPtr(caster))` |
| [`sub_52DD50`](legacy/globals369.go#L212) | `caster int32` | `*server.Object` | 223 `AsObjectP(intPtr(caster))` |
| [`nox_xxx_castEquake_52DE40`](legacy/globals369.go#L238) | `source int32` | `*server.Object` | 241 `AsObjectP(intPtr(source))` |
| [`nox_xxx_equakeDamage_52DEC0`](legacy/globals369.go#L252) | `source int32` | `*nox_object_t` | 253 `(*nox_object_t)(intPtr(source))` |

### `legacy/globals370.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spellDrainMana_52E210`](legacy/globals370.go#L10) | `p unsafe.Pointer` | `*server.DurSpell` | 11 `asDurSpell(p)` |
| [`sub_52E660`](legacy/globals370.go#L113) | `caster int32` | `*nox_object_t` | 118 `(*nox_object_t)(intPtr(caster))` |

### `legacy/globals371.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`boltFX`](legacy/globals371.go#L12) | `pos unsafe.Pointer` | `*float2` | 14 `(*float2)(pos)` |
| [`nox_xxx_spellEnergyBoltStop_52E820`](legacy/globals371.go#L17) | `id int32` | `*server.DurSpell` | 19 `asDurSpell(p)` |
| [`boltFacing`](legacy/globals371.go#L26) | `src unsafe.Pointer` | `*server.Object` | 27 `AsObjectP(src)` |
| [`boltFacing`](legacy/globals371.go#L26) | `dst unsafe.Pointer` | `*server.Object` | 27 `AsObjectP(dst)` |
| [`nox_xxx_spellEnergyBoltSetTarget_52EC60`](legacy/globals371.go#L30) | `source int32` | `*nox_object_t` | 37 `(*nox_object_t)(src)` |
| [`findBoltTarget`](legacy/globals371.go#L50) | `pos unsafe.Pointer` | `*float2` | 51 `AsPointf(pos)` |
| [`boltDamage`](legacy/globals371.go#L64) | `dst unsafe.Pointer` | `*server.Object` | 65 `AsObjectP(dst)` |
| [`nox_xxx_spellEnergyBoltTick_52E850`](legacy/globals371.go#L68) | `p unsafe.Pointer` | `*server.DurSpell` | 69 `asDurSpell(p)` |

### `legacy/globals372.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_firewalkTick_52ED40`](legacy/globals372.go#L12) | `raw *float32` | `*server.DurSpell` | 14 `asDurSpell(p)` |
| [`sub_52EF30`](legacy/globals372.go#L63) | `id int32` | `*server.DurSpell` | 69 `asDurSpell(p)` |
| [`deathBallOffset`](legacy/globals372.go#L86) | `src unsafe.Pointer` | `*server.Object` | 87 `AsObjectP(src)` |
| [`sub_52EFD0`](legacy/globals372.go#L100) | `id int32` | `*server.DurSpell` | 102 `asDurSpell(p)` |

### `legacy/globals373.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_52F220`](legacy/globals373.go#L13) | `raw *int32` | `*server.DurSpell` | 14 `(*server.DurSpell)(unsafe.Pointer(raw))` |
| [`sub_52F2E0`](legacy/globals373.go#L42) | `p unsafe.Pointer` | `*server.DurSpell` | 43 `asDurSpell(p)` |
| [`sub_52F460`](legacy/globals373.go#L76) | `p unsafe.Pointer` | `*server.DurSpell` | 77 `asDurSpell(p)` |
| [`nox_xxx_castShield1_52F5A0`](legacy/globals373.go#L107) | `raw *uint32` | `*server.DurSpell` | 108 `(*server.DurSpell)(unsafe.Pointer(raw))` |
| [`sub_52F670`](legacy/globals373.go#L122) | `id int32` | `*server.DurSpell` | 123 `asDurSpell(intPtr(id))` |
| [`nox_xxx_unitShield_52F690`](legacy/globals373.go#L129) | `id int32` | `*server.Object` | 130 `(*server.Object)(intPtr(id))` |
| [`nox_xxx_unitShieldReduceDamage_52F710`](legacy/globals373.go#L146) | `source int32` | `*server.Object` | 155 `AsObjectP(src)` |
| [`nox_xxx_onStartLightning_52F820`](legacy/globals373.go#L178) | `id int32` | `*server.DurSpell` | 184 `asDurSpell(p)` |

### `legacy/gui_main_menu.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4A18E0`](legacy/gui_main_menu.go#L34) | `a1 unsafe.Pointer` | `*gui.Window` | 34 `AsWindowP(a1)` |

### `legacy/gui_summon.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4C26F0`](legacy/gui_summon.go#L13) | `a1 unsafe.Pointer` | `*gui.Window` | 13 `AsWindowP(a1)` |

### `legacy/gui_window.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_wndSetWindowProc_46B300`](legacy/gui_window.go#L82) | `win int32` | `*nox_window` | 83 `(*nox_window)(unsafe.Pointer(uintptr(uint32(win))))` |
| [`nox_xxx_wndSetProc_46B2C0`](legacy/gui_window.go#L94) | `win int32` | `*nox_window` | 95 `(*nox_window)(unsafe.Pointer(uintptr(uint32(win))))` |
| [`nox_xxx_wndSetDrawFn_46B340`](legacy/gui_window.go#L106) | `win int32` | `*nox_window` | 107 `(*nox_window)(unsafe.Pointer(uintptr(uint32(win))))` |

### `legacy/lists.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`listNext`](legacy/lists.go#L34) | `p unsafe.Pointer` | `*nox_list_item_t` | 35 `(*nox_list_item_t)(p)` |
| [`channelVoices`](legacy/lists.go#L155) | `a1 int32` | `*nox_audio_channel_t` | 156 `(*nox_audio_channel_t)(intPtr(a1))` |
| [`sub_487C80`](legacy/lists.go#L201) | `a1 int32` | `*audio.SampleBufHeader` | 202 `(*audio.SampleBufHeader)(intPtr(a1))` |

### `legacy/mapgen.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mapGenMakeInfo_4D5DB0`](legacy/mapgen.go#L9) | `p unsafe.Pointer` | `*server.MapInfo` | 10 `(*server.MapInfo)(p)` |

### `legacy/mapgen_exports.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mapGenMkSmallRoom_4D4F40`](legacy/mapgen_exports.go#L47) | `a1 *uint32` | `*mapgen.Theme` | 48 `(*mapgen.Theme)(unsafe.Pointer(a1))` |
| [`sub_503EC0`](legacy/mapgen_exports.go#L111) | `a1 int32` | `*server.Object` | 112 `(*server.Object)(intPtr(a1))` |
| [`sub_503EC0`](legacy/mapgen_exports.go#L111) | `a2 *float32` | `*types.Pointf` | 112 `(*types.Pointf)(unsafe.Pointer(a2))` |
| [`sub_5049C0`](legacy/mapgen_exports.go#L117) | `a1 int32` | `*server.Object` | 118 `(*server.Object)(intPtr(a1))` |
| [`sub_504A10`](legacy/mapgen_exports.go#L121) | `a1 int32` | `*server.Object` | 122 `(*server.Object)(intPtr(a1))` |
| [`sub_51D120`](legacy/mapgen_exports.go#L131) | `a1 *float32` | `*types.Pointf` | 132 `(*types.Pointf)(unsafe.Pointer(a1))` |
| [`sub_51D2C0`](legacy/mapgen_exports.go#L139) | `a1 int32` | `*server.Waypoint` | 140 `(*server.Waypoint)(intPtr(a1))` |
| [`sub_51D2C0`](legacy/mapgen_exports.go#L139) | `a2 int32` | `*server.Waypoint` | 140 `(*server.Waypoint)(intPtr(a2))` |
| [`sub_51D5E0`](legacy/mapgen_exports.go#L147) | `a1 *float32` | `*types.Pointf` | 148 `(*types.Pointf)(unsafe.Pointer(a1))` |
| [`nox_xxx_mapGenReadTheme_51E260`](legacy/mapgen_exports.go#L163) | `a1 *int32` | `*mapgen.Theme` | 164 `(*mapgen.Theme)(unsafe.Pointer(a1))` |
| [`nox_xxx_genReadAlgData_51EBB0`](legacy/mapgen_exports.go#L191) | `a1 int32` | `*mapgen.Theme` | 192 `(*mapgen.Theme)(intPtr(a1))` |
| [`nox_xxx_genReadSpellSet_51EFB0`](legacy/mapgen_exports.go#L195) | `a1 int32` | `*mapgen.Theme` | 196 `(*mapgen.Theme)(intPtr(a1))` |
| [`nox_xxx_genReadWeaponSet_51F030`](legacy/mapgen_exports.go#L199) | `a1 int32` | `*mapgen.Theme` | 200 `(*mapgen.Theme)(intPtr(a1))` |
| [`nox_xxx_genReadArmorSet_51F640`](legacy/mapgen_exports.go#L211) | `a1 int32` | `*mapgen.Theme` | 212 `(*mapgen.Theme)(intPtr(a1))` |
| [`nox_xxx_genReadExit_51F800`](legacy/mapgen_exports.go#L215) | `a1 int32` | `*mapgen.Theme` | 216 `(*mapgen.Theme)(intPtr(a1))` |
| [`nox_xxx_genReadDecor_51F9F0`](legacy/mapgen_exports.go#L219) | `a1 *uint32` | `*mapgen.Theme` | 220 `(*mapgen.Theme)(unsafe.Pointer(a1))` |
| [`nox_xxx_genDecorReadCopy_520660`](legacy/mapgen_exports.go#L243) | `theme *uint32` | `*mapgen.Theme` | 244 `(*mapgen.Theme)(unsafe.Pointer(theme))` |
| [`nox_xxx_mapgenCheckSettings_520AD0`](legacy/mapgen_exports.go#L271) | `a1 *int32` | `*mapgen.DecorGroup` | 272 `(*mapgen.DecorGroup)(unsafe.Pointer(a1))` |
| [`nox_xxx_genReadPrefab_520BF0`](legacy/mapgen_exports.go#L275) | `theme int32` | `*mapgen.Theme` | 276 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_520CE0`](legacy/mapgen_exports.go#L279) | `theme int32` | `*mapgen.Theme` | 280 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_520D50`](legacy/mapgen_exports.go#L283) | `a1 *uint32` | `*mapgen.Theme` | 284 `(*mapgen.Theme)(unsafe.Pointer(a1))` |
| [`nox_xxx_mapGenRoundFloatToPtr_520DF0`](legacy/mapgen_exports.go#L288) | `a2 *uint32` | `*mapgen.Int2` | 289 `(*mapgen.Int2)(unsafe.Pointer(a2))` |
| [`sub_520EA0`](legacy/mapgen_exports.go#L296) | `a1 int32` | `*mapgen.Theme` | 297 `(*mapgen.Theme)(intPtr(a1))` |
| [`sub_5217A0`](legacy/mapgen_exports.go#L342) | `theme int32` | `*mapgen.Theme` | 343 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_521820`](legacy/mapgen_exports.go#L346) | `theme int32` | `*mapgen.Theme` | 347 `(*mapgen.Theme)(intPtr(theme))` |
| [`nox_xxx_mapGenPrepareRoom_521990`](legacy/mapgen_exports.go#L370) | `theme int32` | `*mapgen.Theme` | 371 `(*mapgen.Theme)(intPtr(theme))` |
| [`nox_xxx_mapgen_521C60`](legacy/mapgen_exports.go#L416) | `theme int32` | `*mapgen.Theme` | 417 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_521CB0`](legacy/mapgen_exports.go#L420) | `theme int32` | `*mapgen.Theme` | 421 `(*mapgen.Theme)(intPtr(theme))` |
| [`nox_xxx_mapgen_521FE0`](legacy/mapgen_exports.go#L432) | `theme int32` | `*mapgen.Theme` | 433 `(*mapgen.Theme)(intPtr(theme))` |
| [`nox_xxx_mapgen_521FE0`](legacy/mapgen_exports.go#L432) | `owner int32` | `*server.Object` | 433 `(*server.Object)(intPtr(owner))` |
| [`nox_xxx_mapGenMakeSpellbook_5220E0`](legacy/mapgen_exports.go#L436) | `theme int32` | `*mapgen.Theme` | 437 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_522300`](legacy/mapgen_exports.go#L444) | `a1 int32` | `*server.Object` | 445 `(*server.Object)(intPtr(a1))` |
| [`sub_522300`](legacy/mapgen_exports.go#L444) | `a2 *uint32` | `*server.Object` | 445 `(*server.Object)(unsafe.Pointer(a2))` |
| [`nox_xxx_mapgen_522340`](legacy/mapgen_exports.go#L448) | `theme int32` | `*mapgen.Theme` | 449 `(*mapgen.Theme)(intPtr(theme))` |
| [`nox_xxx_mapgen_522370`](legacy/mapgen_exports.go#L452) | `theme int32` | `*mapgen.Theme` | 453 `(*mapgen.Theme)(intPtr(theme))` |
| [`nox_xxx_mapgen_5224B0`](legacy/mapgen_exports.go#L456) | `theme int32` | `*mapgen.Theme` | 457 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_5226D0`](legacy/mapgen_exports.go#L460) | `out int32` | `*types.Pointf` | 461 `(*types.Pointf)(intPtr(out))` |
| [`sub_5227B0`](legacy/mapgen_exports.go#L464) | `p *float32` | `*types.Pointf` | 465 `(*types.Pointf)(unsafe.Pointer(p))` |
| [`nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate`](legacy/mapgen_exports.go#L472) | `a1 int32` | `*mapgen.Theme` | 473 `(*mapgen.Theme)(intPtr(a1))` |
| [`nox_xxx_mapGenMakeExit_522A40`](legacy/mapgen_exports.go#L476) | `a1 int32` | `*mapgen.Theme` | 477 `(*mapgen.Theme)(intPtr(a1))` |
| [`nox_xxx_mapgen_522AD0`](legacy/mapgen_exports.go#L480) | `a1 *float32` | `*mapgen.Room` | 481 `(*mapgen.Room)(unsafe.Pointer(a1))` |
| [`nox_xxx_mapgen_522AD0`](legacy/mapgen_exports.go#L480) | `a2 int32` | `*mapgen.ThemeExit` | 481 `(*mapgen.ThemeExit)(intPtr(a2))` |
| [`sub_522C80`](legacy/mapgen_exports.go#L484) | `pos *float32` | `*types.Pointf` | 485 `(*types.Pointf)(unsafe.Pointer(pos))` |
| [`sub_522CA0`](legacy/mapgen_exports.go#L488) | `p *float32` | `*types.Pointf` | 489 `(*types.Pointf)(unsafe.Pointer(p))` |
| [`sub_522D30`](legacy/mapgen_exports.go#L492) | `theme int32` | `*mapgen.Theme` | 493 `(*mapgen.Theme)(intPtr(theme))` |
| [`nox_xxx_mapGenTryNextRoom_522F40`](legacy/mapgen_exports.go#L497) | `theme *uint32` | `*mapgen.Theme` | 498 `(*mapgen.Theme)(unsafe.Pointer(theme))` |
| [`sub_523C30`](legacy/mapgen_exports.go#L524) | `a2 int32` | `*types.Pointf` | 525 `(*types.Pointf)(intPtr(a2))` |
| [`sub_523CB0`](legacy/mapgen_exports.go#L528) | `a2 int32` | `*types.Pointf` | 529 `(*types.Pointf)(intPtr(a2))` |
| [`sub_523D30`](legacy/mapgen_exports.go#L532) | `out *float32` | `*types.Pointf` | 533 `(*types.Pointf)(unsafe.Pointer(out))` |
| [`nox_xxx_mapGenMakeHall_523EC0`](legacy/mapgen_exports.go#L540) | `theme int32` | `*mapgen.Theme` | 541 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_524070`](legacy/mapgen_exports.go#L544) | `a1 int32` | `*mapgen.Theme` | 545 `(*mapgen.Theme)(intPtr(a1))` |
| [`sub_524090`](legacy/mapgen_exports.go#L548) | `a2 *int32` | `*mapgen.DecorGroup` | 549 `(*mapgen.DecorGroup)(unsafe.Pointer(a2))` |
| [`nox_xxx_mapGenDecorChkLimit_524220`](legacy/mapgen_exports.go#L560) | `a1 *int32` | `*mapgen.DecorGroup` | 561 `(*mapgen.DecorGroup)(unsafe.Pointer(a1))` |
| [`nox_xxx_mapGenMakeRooms_524310`](legacy/mapgen_exports.go#L564) | `theme int32` | `*mapgen.Theme` | 565 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_524550`](legacy/mapgen_exports.go#L576) | `origin *int32` | `*types.Pointf` | 577 `(*types.Pointf)(unsafe.Pointer(origin))` |
| [`sub_5245A0`](legacy/mapgen_exports.go#L580) | `origin *float32` | `*types.Pointf` | 581 `(*types.Pointf)(unsafe.Pointer(origin))` |
| [`sub_524610`](legacy/mapgen_exports.go#L584) | `origin *float32` | `*types.Pointf` | 585 `(*types.Pointf)(unsafe.Pointer(origin))` |
| [`nox_xxx_gen_524680`](legacy/mapgen_exports.go#L590) | `theme int32` | `*mapgen.Theme` | 591 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_524950`](legacy/mapgen_exports.go#L594) | `theme int32` | `*mapgen.Theme` | 595 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_524950`](legacy/mapgen_exports.go#L594) | `p *float32` | `*types.Pointf` | 595 `(*types.Pointf)(unsafe.Pointer(p))` |
| [`sub_524950`](legacy/mapgen_exports.go#L594) | `size *int32` | `*mapgen.Int2` | 595 `(*mapgen.Int2)(unsafe.Pointer(size))` |
| [`sub_5249C0`](legacy/mapgen_exports.go#L598) | `theme int32` | `*mapgen.Theme` | 599 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_5249C0`](legacy/mapgen_exports.go#L598) | `p *float32` | `*types.Pointf` | 599 `(*types.Pointf)(unsafe.Pointer(p))` |
| [`sub_5249C0`](legacy/mapgen_exports.go#L598) | `size *int32` | `*mapgen.Int2` | 599 `(*mapgen.Int2)(unsafe.Pointer(size))` |
| [`sub_524B50`](legacy/mapgen_exports.go#L602) | `theme int32` | `*mapgen.Theme` | 603 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_524B50`](legacy/mapgen_exports.go#L602) | `p *float32` | `*types.Pointf` | 603 `(*types.Pointf)(unsafe.Pointer(p))` |
| [`sub_524B50`](legacy/mapgen_exports.go#L602) | `size *int32` | `*mapgen.Int2` | 603 `(*mapgen.Int2)(unsafe.Pointer(size))` |
| [`nox_xxx_gen_524E00`](legacy/mapgen_exports.go#L606) | `theme int32` | `*mapgen.Theme` | 607 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_5253B0`](legacy/mapgen_exports.go#L622) | `p *float32` | `*types.Pointf` | 623 `(*types.Pointf)(unsafe.Pointer(p))` |
| [`nox_xxx_mapgen_525510`](legacy/mapgen_exports.go#L626) | `theme int32` | `*mapgen.Theme` | 627 `(*mapgen.Theme)(intPtr(theme))` |
| [`nox_xxx_mapgen_525570`](legacy/mapgen_exports.go#L630) | `theme int32` | `*mapgen.Theme` | 631 `(*mapgen.Theme)(intPtr(theme))` |
| [`nox_xxx_mapGen_InPrefab1_525D20`](legacy/mapgen_exports.go#L671) | `theme int32` | `*mapgen.Theme` | 672 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_525DF0`](legacy/mapgen_exports.go#L675) | `p unsafe.Pointer` | `*mapgen.Theme` | 676 `(*mapgen.Theme)(p)` |
| [`nox_xxx_mapGenPrefabMkRoom_526100`](legacy/mapgen_exports.go#L679) | `theme int32` | `*mapgen.Theme` | 680 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_526260`](legacy/mapgen_exports.go#L683) | `a2 *float32` | `*types.Pointf` | 684 `(*types.Pointf)(unsafe.Pointer(a2))` |
| [`sub_5262F0`](legacy/mapgen_exports.go#L687) | `theme int32` | `*mapgen.Theme` | 688 `(*mapgen.Theme)(intPtr(theme))` |
| [`nox_xxx_mapGen_InPrefab2_5266F0`](legacy/mapgen_exports.go#L695) | `theme int32` | `*mapgen.Theme` | 696 `(*mapgen.Theme)(intPtr(theme))` |
| [`nox_xxx_mapGenPlacePrefabs_526830`](legacy/mapgen_exports.go#L699) | `theme int32` | `*mapgen.Theme` | 700 `(*mapgen.Theme)(intPtr(theme))` |
| [`sub_526E60`](legacy/mapgen_exports.go#L737) | `pos *float32` | `*types.Pointf` | 738 `(*types.Pointf)(unsafe.Pointer(pos))` |
| [`sub_527380`](legacy/mapgen_exports.go#L745) | `p *float32` | `*types.Pointf` | 746 `(*types.Pointf)(unsafe.Pointer(p))` |
| [`sub_527450`](legacy/mapgen_exports.go#L749) | `point *uint32` | `*mapgen.Int2` | 750 `(*mapgen.Int2)(unsafe.Pointer(point))` |
| [`nox_xxx_mapGenMoveObject_527A10`](legacy/mapgen_exports.go#L764) | `raw *float32` | `*server.Object` | 765 `(*server.Object)(unsafe.Pointer(raw))` |
| [`nox_xxx_mapGenOrientObj_527C60`](legacy/mapgen_exports.go#L768) | `a1 int32` | `*server.Object` | 769 `(*server.Object)(intPtr(a1))` |
| [`sub_527D50`](legacy/mapgen_exports.go#L772) | `a1 int32` | `*server.Object` | 774 `(*server.Object)(intPtr(a1))` |
| [`nox_xxx_mapGenFinishSpellbook_527DB0`](legacy/mapgen_exports.go#L779) | `a1 int32` | `*server.Object` | 780 `(*server.Object)(intPtr(a1))` |
| [`sub_543680`](legacy/mapgen_exports.go#L788) | `a1 *float32` | `*types.Pointf` | 789 `(*types.Pointf)(unsafe.Pointer(a1))` |
| [`sub_5437E0`](legacy/mapgen_exports.go#L792) | `a1 *int32` | `*mapgen.Int2` | 793 `(*mapgen.Int2)(unsafe.Pointer(a1))` |
| [`sub_5437E0`](legacy/mapgen_exports.go#L792) | `a2 int32` | `*mapgen.TilePlacement` | 793 `(*mapgen.TilePlacement)(intPtr(a2))` |
| [`sub_54B2D0`](legacy/mapgen_exports.go#L796) | `a1 *int32` | `*mapgen.Prefab` | 797 `(*mapgen.Prefab)(unsafe.Pointer(a1))` |
| [`sub_54B2D0`](legacy/mapgen_exports.go#L796) | `a3 *uint32` | `*mapgen.Room` | 797 `(*mapgen.Room)(unsafe.Pointer(a3))` |
| [`sub_54B810`](legacy/mapgen_exports.go#L800) | `a1 int32` | `*mapgen.Room` | 801 `(*mapgen.Room)(intPtr(a1))` |
| [`sub_54B810`](legacy/mapgen_exports.go#L800) | `a2 int32` | `*mapgen.Room` | 801 `(*mapgen.Room)(intPtr(a2))` |
| [`sub_54B810`](legacy/mapgen_exports.go#L800) | `a3 *int32` | `*mapgen.Int2` | 801 `(*mapgen.Int2)(unsafe.Pointer(a3))` |
| [`sub_54BA60`](legacy/mapgen_exports.go#L804) | `a1 int32` | `*mapgen.Room` | 805 `(*mapgen.Room)(intPtr(a1))` |
| [`sub_54BA60`](legacy/mapgen_exports.go#L804) | `a2 int32` | `*mapgen.Room` | 805 `(*mapgen.Room)(intPtr(a2))` |
| [`sub_54BB20`](legacy/mapgen_exports.go#L808) | `a1 int32` | `*mapgen.Room` | 809 `(*mapgen.Room)(intPtr(a1))` |
| [`sub_54BB20`](legacy/mapgen_exports.go#L808) | `a2 int32` | `*mapgen.Room` | 809 `(*mapgen.Room)(intPtr(a2))` |
| [`sub_54BB20`](legacy/mapgen_exports.go#L808) | `a3 *int32` | `*mapgen.Int2` | 809 `(*mapgen.Int2)(unsafe.Pointer(a3))` |
| [`sub_54BB20`](legacy/mapgen_exports.go#L808) | `a4 *uint32` | `*mapgen.Int2` | 809 `(*mapgen.Int2)(unsafe.Pointer(a4))` |
| [`sub_54BD90`](legacy/mapgen_exports.go#L812) | `a1 int32` | `*mapgen.Room` | 813 `(*mapgen.Room)(intPtr(a1))` |
| [`sub_54BD90`](legacy/mapgen_exports.go#L812) | `a2 int32` | `*mapgen.Room` | 813 `(*mapgen.Room)(intPtr(a2))` |
| [`sub_54BD90`](legacy/mapgen_exports.go#L812) | `a3 *int32` | `*mapgen.Int2` | 813 `(*mapgen.Int2)(unsafe.Pointer(a3))` |
| [`sub_54BD90`](legacy/mapgen_exports.go#L812) | `a4 *int32` | `*mapgen.Int2` | 813 `(*mapgen.Int2)(unsafe.Pointer(a4))` |
| [`sub_54BF20`](legacy/mapgen_exports.go#L816) | `a1 int32` | `*mapgen.Room` | 817 `(*mapgen.Room)(intPtr(a1))` |
| [`sub_54BF20`](legacy/mapgen_exports.go#L816) | `a2 int32` | `*mapgen.Room` | 817 `(*mapgen.Room)(intPtr(a2))` |
| [`sub_54BF20`](legacy/mapgen_exports.go#L816) | `a3 *int32` | `*mapgen.Int2` | 817 `(*mapgen.Int2)(unsafe.Pointer(a3))` |
| [`sub_54BF20`](legacy/mapgen_exports.go#L816) | `a4 *int32` | `*mapgen.Int2` | 817 `(*mapgen.Int2)(unsafe.Pointer(a4))` |

### `legacy/mapgen_host.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`(legacyMapGenHost).PlaceLoadedObject`](legacy/mapgen_host.go#L289) | `flags int` | `*server.Object` | 290 `AsObjectP(intPtr(int32(flags)))` |

### `legacy/mapio_exports.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_polygon_420CD0`](legacy/mapio_exports.go#L22) | `a1 *uint32` | `*mapio.PolygonVertex` | 23 `(*mapio.PolygonVertex)(unsafe.Pointer(a1))` |
| [`sub_421040`](legacy/mapio_exports.go#L51) | `a1 int32` | `*mapio.MapPolygon` | 52 `(*mapio.MapPolygon)(intPtr(a1))` |
| [`sub_4210E0`](legacy/mapio_exports.go#L59) | `a1 int32` | `*mapio.MapPolygon` | 60 `(*mapio.MapPolygon)(intPtr(a1))` |
| [`sub_421160`](legacy/mapio_exports.go#L67) | `a1 int32` | `*mapio.MapPolygon` | 68 `(*mapio.MapPolygon)(intPtr(a1))` |
| [`sub_4211D0`](legacy/mapio_exports.go#L72) | `a1 int32` | `*mapio.MapPolygon` | 73 `(*mapio.MapPolygon)(intPtr(a1))` |
| [`nox_xxx_polygon_421660`](legacy/mapio_exports.go#L93) | `a1 *int32` | `*mapio.Int2` | 94 `(*mapio.Int2)(unsafe.Pointer(a1))` |
| [`nox_xxx_polygon_421660`](legacy/mapio_exports.go#L93) | `a2 int32` | `*mapio.MapPolygon` | 94 `(*mapio.MapPolygon)(intPtr(a2))` |
| [`sub_421880`](legacy/mapio_exports.go#L105) | `a1 int32` | `*mapio.Int2` | 106 `(*mapio.Int2)(intPtr(a1))` |
| [`sub_421880`](legacy/mapio_exports.go#L105) | `a2 int32` | `*mapio.MapPolygon` | 106 `(*mapio.MapPolygon)(intPtr(a2))` |
| [`sub_421F10`](legacy/mapio_exports.go#L129) | `a1 *int32` | `*mapio.Int2` | 130 `(*mapio.Int2)(unsafe.Pointer(a1))` |
| [`sub_422140`](legacy/mapio_exports.go#L137) | `a1 int32` | `*server.Player` | 139 `AsPlayerP(intPtr(a1))` |
| [`nox_xxx_tileFreeTileOne_4221E0`](legacy/mapio_exports.go#L148) | `a1 unsafe.Pointer` | `*mapio.Tile` | 149 `(*mapio.Tile)(a1)` |
| [`nox_xxx_tileFreeTile_422200`](legacy/mapio_exports.go#L152) | `a1 int32` | `*mapio.Tile` | 153 `(*mapio.Tile)(intPtr(a1))` |
| [`nox_server_mapRWFloorMap_422230`](legacy/mapio_exports.go#L156) | `a1 int32` | `*mapio.MapCorners` | 159 `(*mapio.MapCorners)(intPtr(a1))` |
| [`nox_xxx_tileReadOne_422A40`](legacy/mapio_exports.go#L164) | `a2 *uint8` | `*mapio.Tile` | 165 `(*mapio.Tile)(unsafe.Pointer(a2))` |
| [`nox_xxx_tile_422C10`](legacy/mapio_exports.go#L168) | `a2 int32` | `*mapio.MapCorners` | 171 `(*mapio.MapCorners)(intPtr(a2))` |
| [`sub_428170`](legacy/mapio_exports.go#L180) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 181 `(*mapio.MapCorners)(a1)` |
| [`nox_server_mapRWPolygons_428CD0`](legacy/mapio_exports.go#L196) | `a1 int32` | `*mapio.MapCorners` | 199 `(*mapio.MapCorners)(intPtr(a1))` |
| [`nox_server_mapRWWindowWalls_4292C0`](legacy/mapio_exports.go#L208) | `a1 *uint32` | `*mapio.MapCorners` | 209 `(*mapio.MapCorners)(unsafe.Pointer(a1))` |
| [`sub_429450`](legacy/mapio_exports.go#L212) | `a1 *uint8` | `*server.Wall` | 213 `asWallP(unsafe.Pointer(a1))` |
| [`sub_429450`](legacy/mapio_exports.go#L212) | `a2 *uint32` | `*mapio.MapCorners` | 213 `(*mapio.MapCorners)(unsafe.Pointer(a2))` |
| [`sub_4294B0`](legacy/mapio_exports.go#L216) | `a1 *uint8` | `*server.Wall` | 217 `asWallP(unsafe.Pointer(a1))` |
| [`sub_4294B0`](legacy/mapio_exports.go#L216) | `a2 *uint32` | `*mapio.MapCorners` | 217 `(*mapio.MapCorners)(unsafe.Pointer(a2))` |
| [`nox_server_mapRWDestructableWalls_429530`](legacy/mapio_exports.go#L224) | `a1 *uint32` | `*mapio.MapCorners` | 225 `(*mapio.MapCorners)(unsafe.Pointer(a1))` |
| [`nox_xxx_wall_4296E0`](legacy/mapio_exports.go#L228) | `a1 *uint8` | `*server.Wall` | 229 `asWallP(unsafe.Pointer(a1))` |
| [`nox_xxx_wall_4296E0`](legacy/mapio_exports.go#L228) | `a2 *uint32` | `*mapio.MapCorners` | 229 `(*mapio.MapCorners)(unsafe.Pointer(a2))` |
| [`sub_429740`](legacy/mapio_exports.go#L232) | `a1 *uint8` | `*server.Wall` | 233 `asWallP(unsafe.Pointer(a1))` |
| [`sub_429740`](legacy/mapio_exports.go#L232) | `a2 *uint32` | `*mapio.MapCorners` | 233 `(*mapio.MapCorners)(unsafe.Pointer(a2))` |
| [`nox_server_mapRWSecretWalls_4297C0`](legacy/mapio_exports.go#L240) | `a1 *uint32` | `*mapio.MapCorners` | 241 `(*mapio.MapCorners)(unsafe.Pointer(a1))` |
| [`sub_429A00`](legacy/mapio_exports.go#L244) | `a1 *uint8` | `*server.Wall` | 245 `asWallP(unsafe.Pointer(a1))` |
| [`sub_429A00`](legacy/mapio_exports.go#L244) | `a2 *uint32` | `*mapio.MapCorners` | 245 `(*mapio.MapCorners)(unsafe.Pointer(a2))` |
| [`sub_429A60`](legacy/mapio_exports.go#L248) | `a1 int32` | `*server.Wall` | 249 `asWallP(intPtr(a1))` |
| [`sub_429A60`](legacy/mapio_exports.go#L248) | `a2 *uint32` | `*mapio.MapCorners` | 249 `(*mapio.MapCorners)(unsafe.Pointer(a2))` |
| [`nox_server_mapRWWallMap_429B20`](legacy/mapio_exports.go#L252) | `a1 *uint32` | `*mapio.MapCorners` | 253 `(*mapio.MapCorners)(unsafe.Pointer(a1))` |
| [`sub_42A0F0`](legacy/mapio_exports.go#L256) | `a1 int32` | `*server.Wall` | 257 `asWallP(intPtr(a1))` |
| [`sub_42A150`](legacy/mapio_exports.go#L260) | `a2 *uint32` | `*mapio.MapCorners` | 261 `(*mapio.MapCorners)(unsafe.Pointer(a2))` |
| [`sub_42A650`](legacy/mapio_exports.go#L264) | `a1 *uint8` | `*server.Wall` | 265 `asWallP(unsafe.Pointer(a1))` |
| [`nox_xxx_unitAddToList_5048A0`](legacy/mapio_exports.go#L321) | `a1 int32` | `*server.Object` | 322 `AsObjectP(intPtr(a1))` |
| [`nox_server_mapRWWaypoints_506260`](legacy/mapio_exports.go#L337) | `a1 *uint32` | `*mapio.MapCorners` | 338 `(*mapio.MapCorners)(unsafe.Pointer(a1))` |
| [`nox_xxx_mapCountWallsMB_51DEA0`](legacy/mapio_exports.go#L341) | `a1 int32` | `*server.Wall` | 342 `asWallP(intPtr(a1))` |

### `legacy/maps.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Nox_server_mapRWWallMap_429B20`](legacy/maps.go#L68) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 69 `(*mapio.MapCorners)(a1)` |
| [`Nox_server_mapRWFloorMap_422230`](legacy/maps.go#L74) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 75 `(*mapio.MapCorners)(a1)` |
| [`Nox_server_mapRWSecretWalls_4297C0`](legacy/maps.go#L80) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 81 `(*mapio.MapCorners)(a1)` |
| [`Nox_server_mapRWDestructableWalls_429530`](legacy/maps.go#L86) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 87 `(*mapio.MapCorners)(a1)` |
| [`Nox_server_mapRWWaypoints_506260`](legacy/maps.go#L92) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 93 `(*mapio.MapCorners)(a1)` |
| [`Nox_server_mapRWWindowWalls_4292C0`](legacy/maps.go#L98) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 99 `(*mapio.MapCorners)(a1)` |
| [`Nox_server_mapRWPolygons_428CD0`](legacy/maps.go#L116) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 117 `(*mapio.MapCorners)(a1)` |
| [`Nox_xxx_servMapLoadPlaceObj_4F3F50`](legacy/maps.go#L135) | `a2 int` | `*server.Object` | 136 `AsObjectP(intPtr(int32(a2)))` |
| [`Nox_xxx_servMapLoadPlaceObj_4F3F50`](legacy/maps.go#L135) | `a3 unsafe.Pointer` | `*xfer.Int2` | 136 `(*xfer.Int2)(a3)` |
| [`Sub_428170`](legacy/maps.go#L187) | `a2 unsafe.Pointer` | `*int4` | 188 `(*int4)(a2)` |

### `legacy/music_imports.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_43D9E0`](legacy/music_imports.go#L46) | `a1p unsafe.Pointer` | `*music.MusicState` | 47 `(*music.MusicState)(a1p)` |
| [`sub_43DD10`](legacy/music_imports.go#L50) | `ret unsafe.Pointer` | `*music.MusicState` | 51 `(*music.MusicState)(ret)` |

### `legacy/native_views.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`monsterWaypoints`](legacy/native_views.go#L42) | `p unsafe.Pointer` | `*server.MonsterUpdateData` | 43 `asMonsterUpdate(p)` |
| [`monsterSpellFlags`](legacy/native_views.go#L45) | `p unsafe.Pointer` | `*server.MonsterUpdateData` | 46 `asMonsterUpdate(p)` |
| [`monsterGlyphs`](legacy/native_views.go#L48) | `p unsafe.Pointer` | `*server.MonsterUpdateData` | 49 `asMonsterUpdate(p)` |
| [`monsterCastTimers`](legacy/native_views.go#L57) | `p unsafe.Pointer` | `*server.MonsterUpdateData` | 58 `asMonsterUpdate(p)` |
| [`drawableEffectBytes`](legacy/native_views.go#L63) | `p unsafe.Pointer` | `*client.Drawable` | 64 `AsDrawableP(p)` |
| [`drawableEffectWords`](legacy/native_views.go#L66) | `p unsafe.Pointer` | `*client.Drawable` | 67 `AsDrawableP(p)` |

### `legacy/noxstring_va.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netSendLineMessage_4D9EB0`](legacy/noxstring_va.go#L62) | `a1 unsafe.Pointer` | `*server.Object` | 63 `AsObjectP(a1)` |

### `legacy/object.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_init_npc`](legacy/object.go#L150) | `npc unsafe.Pointer` | `*server.NPC` | 151 `(*server.NPC)(npc)` |
| [`nox_xxx_setNPCColor_4E4A90`](legacy/object.go#L209) | `p unsafe.Pointer` | `*server.Color3` | 210 `(*server.Color3)(p)` |

### `legacy/object_collide.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideDeathBall_4E9E90`](legacy/object_collide.go#L102) | `pos *float32` | `*types.Pointf` | 103 `(*types.Pointf)(unsafe.Pointer(pos))` |

### `legacy/object_update.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_objectApplyForce_52DF80`](legacy/object_update.go#L92) | `vec *float32` | `*float2` | 93 `AsPointf(unsafe.Pointer(vec))` |

### `legacy/player.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateSpellRelated_424830`](legacy/player.go#L70) | `p unsafe.Pointer` | `*server.PhonemeLeaf` | 71 `(*server.PhonemeLeaf)(p)` |
| [`Sub_425B30`](legacy/player.go#L212) | `a1 unsafe.Pointer` | `*nox_player_team_t` | 213 `(*nox_player_team_t)(a1)` |

### `legacy/quest.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Sub_4184D0`](legacy/quest.go#L77) | `a1 unsafe.Pointer` | `*nox_team_t` | 78 `(*nox_team_t)(a1)` |

### `legacy/script_noxscript.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_scriptCallByEventBlock_502490`](legacy/script_noxscript.go#L69) | `a1 unsafe.Pointer` | `*server.ScriptCallback` | 70 `(*server.ScriptCallback)(a1)` |
| [`nox_xxx_scriptCallByEventBlock_502490`](legacy/script_noxscript.go#L69) | `a2 unsafe.Pointer` | `*server.Object` | 70 `AsObjectP(a2)` |
| [`nox_xxx_scriptCallByEventBlock_502490`](legacy/script_noxscript.go#L69) | `a3 unsafe.Pointer` | `*server.Object` | 70 `AsObjectP(a3)` |
| [`nox_script_callByIndex_507310`](legacy/script_noxscript.go#L73) | `a2 unsafe.Pointer` | `*server.Object` | 74 `AsObjectP(a2)` |
| [`nox_script_callByIndex_507310`](legacy/script_noxscript.go#L73) | `a3 unsafe.Pointer` | `*server.Object` | 74 `AsObjectP(a3)` |

### `legacy/spell_lightning.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_lightningSpellDuration_52FFD0`](legacy/spell_lightning.go#L9) | `a1 unsafe.Pointer` | `*server.DurSpell` | 10 `(*server.DurSpell)(a1)` |

### `legacy/spells.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spellAccept_4FD400`](legacy/spells.go#L159) | `a5p unsafe.Pointer` | `*server.SpellAcceptArg` | 160 `(*server.SpellAcceptArg)(a5p)` |
| [`nox_xxx_spellWallCreate_4FFA90`](legacy/spells.go#L170) | `p unsafe.Pointer` | `*server.DurSpell` | 171 `(*server.DurSpell)(p)` |
| [`nox_xxx_spellWallUpdate_500070`](legacy/spells.go#L174) | `p unsafe.Pointer` | `*server.DurSpell` | 175 `(*server.DurSpell)(p)` |
| [`nox_xxx_spellWallDestroy_500080`](legacy/spells.go#L178) | `p unsafe.Pointer` | `*server.DurSpell` | 179 `(*server.DurSpell)(p)` |
| [`nox_xxx_spellCancelSpellDo_4FE9D0`](legacy/spells.go#L182) | `p unsafe.Pointer` | `*server.DurSpell` | 183 `(*server.DurSpell)(p)` |
| [`nox_xxx_netStopRaySpell_4FEF90`](legacy/spells.go#L186) | `p unsafe.Pointer` | `*server.DurSpell` | 187 `(*server.DurSpell)(p)` |

### `legacy/spells_dur.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spellCastedNext_4FE940`](legacy/spells_dur.go#L17) | `a1 unsafe.Pointer` | `*server.DurSpell` | 18 `(*server.DurSpell)(a1)` |
| [`sub_4FE980`](legacy/spells_dur.go#L29) | `a1 unsafe.Pointer` | `*server.DurSpell` | 29 `(*server.DurSpell)(a1)` |

### `legacy/thing_readers.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_loadVectorAnimated_44B8B0`](legacy/thing_readers.go#L152) | `a1 int32` | `*client.AnimationVector` | 153 `(*client.AnimationVector)(intPtr(a1))` |

### `legacy/tier2a.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_418800`](legacy/tier2a.go#L9) | `a1 *uint16` | `*nox_team_t` | 14 `(*nox_team_t)(unsafe.Pointer(a1))` |
| [`sub_451F90`](legacy/tier2a.go#L54) | `a1 int32` | `*soundInstance` | 55 `(*soundInstance)(intPtr(a1))` |
| [`sub_452190`](legacy/tier2a.go#L69) | `a1 int32` | `*soundEvent` | 70 `(*soundEvent)(intPtr(a1))` |
| [`nox_xxx_updateSpellIconDir_45DE10`](legacy/tier2a.go#L82) | `a2 int32` | `*quickBar` | 83 `(*quickBar)(intPtr(a2))` |
| [`sub_486AA0`](legacy/tier2a.go#L92) | `a3 *uint32` | `*AudioFormat` | 94 `(*AudioFormat)(unsafe.Pointer(a3))` |
| [`sub_4E7EC0`](legacy/tier2a.go#L175) | `a1 int32` | `*server.Object` | 179 `AsObjectP(intPtr(a1))` |
| [`sub_50A040`](legacy/tier2a.go#L210) | `a1 int32` | `*server.Object` | 213 `AsObjectP(intPtr(a1))` |
| [`sub_52E7C0`](legacy/tier2a.go#L222) | `a1 int32` | `*server.Object` | 224 `AsObjectP(p)` |

### `legacy/tier2b.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_531E90`](legacy/tier2b.go#L11) | `a1 int32` | `*server.Object` | 12 `AsObjectP(intPtr(a1))` |
| [`sub_545B60`](legacy/tier2b.go#L36) | `a1 int32` | `*server.MonsterUpdateData` | 40 `asMonsterUpdate(p)` |
| [`sub_547EE0`](legacy/tier2b.go#L57) | `a1 int32` | `*nox_waypoint_t` | 58 `(*nox_waypoint_t)(intPtr(a1))` |

### `legacy/unit_ai.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_generateRetreatPath_50CA00`](legacy/unit_ai.go#L122) | `ptr unsafe.Pointer` | `*types.Pointf` | 123 `(*types.Pointf)(ptr)` |
| [`Nox_xxx_polygonIsPlayerInPolygon_4217B0`](legacy/unit_ai.go#L174) | `a1 unsafe.Pointer` | `*int2` | 175 `(*int2)(a1)` |

### `legacy/vardefs.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Set_nox_screenParticles_head`](legacy/vardefs.go#L404) | `v unsafe.Pointer` | `*nox_screenParticle` | 405 `(*nox_screenParticle)(v)` |
| [`Set_dword_5d4594_806052`](legacy/vardefs.go#L407) | `v unsafe.Pointer` | `*nox_screenParticle` | 408 `(*nox_screenParticle)(v)` |

### `legacy/wall.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mapDamageToWalls_534FC0`](legacy/wall.go#L126) | `a2 unsafe.Pointer` | `*types.Pointf` | 128 `(*types.Pointf)(a2)` |
| [`nox_xxx_mapDamageToWalls_534FC0`](legacy/wall.go#L126) | `a6 unsafe.Pointer` | `*server.Object` | 128 `AsObjectP(a6)` |
| [`nox_xxx_wallBreackableListAdd_410840`](legacy/wall.go#L135) | `a1 unsafe.Pointer` | `*server.Wall` | 136 `asWallP(a1)` |

### `legacy/xfer_exports.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_servMapLoadPlaceObj_4F3F50`](legacy/xfer_exports.go#L14) | `a2 int32` | `*server.Object` | 19 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_servMapLoadPlaceObj_4F3F50`](legacy/xfer_exports.go#L14) | `a3p unsafe.Pointer` | `*xfer.Int2` | 17 `(*xfer.Int2)(a3p)` |
| [`nox_xxx_readObjectOldVer_4F4170`](legacy/xfer_exports.go#L22) | `a1 int32` | `*server.Object` | 23 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerSpellPagePedistal_4F4A20`](legacy/xfer_exports.go#L30) | `a1 int32` | `*server.Object` | 31 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerReadable_4F4AB0`](legacy/xfer_exports.go#L34) | `a1 int32` | `*server.Object` | 35 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerExit_4F4B90`](legacy/xfer_exports.go#L38) | `a1 int32` | `*server.Object` | 39 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerDoor_4F4CB0`](legacy/xfer_exports.go#L42) | `a1 int32` | `*server.Object` | 43 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_unitTriggerXfer_4F4E50`](legacy/xfer_exports.go#L46) | `p unsafe.Pointer` | `*server.Object` | 47 `AsObjectP(p)` |
| [`nox_xxx_XFerHole_4F51D0`](legacy/xfer_exports.go#L50) | `a1 int32` | `*server.Object` | 51 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerTransporter_4F5300`](legacy/xfer_exports.go#L54) | `a1 int32` | `*server.Object` | 55 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerElevator_4F53D0`](legacy/xfer_exports.go#L58) | `a1 int32` | `*server.Object` | 59 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerElevatorShaft_4F54A0`](legacy/xfer_exports.go#L62) | `a1 int32` | `*server.Object` | 63 `AsObjectP(intPtr(a1))` |
| [`sub_4F5540`](legacy/xfer_exports.go#L66) | `a1 int32` | `*server.ScriptCallback` | 67 `(*server.ScriptCallback)(intPtr(a1))` |
| [`nox_xxx_xferReadScriptHandler_4F5580`](legacy/xfer_exports.go#L70) | `a1 int32` | `*server.ScriptCallback` | 71 `(*server.ScriptCallback)(intPtr(a1))` |
| [`nox_xxx_XFerMover_4F5730`](legacy/xfer_exports.go#L74) | `a1 int32` | `*server.Object` | 75 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerGlyph_4F5890`](legacy/xfer_exports.go#L78) | `a1 int32` | `*server.Object` | 79 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerInvLight_4F5AA0`](legacy/xfer_exports.go#L82) | `a1 *int32` | `*server.Object` | 83 `AsObjectP(unsafe.Pointer(a1))` |
| [`nox_xxx_XFerSentry_4F5E50`](legacy/xfer_exports.go#L86) | `a1 int32` | `*server.Object` | 87 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerSpellReward_4F5F30`](legacy/xfer_exports.go#L90) | `a1 *int32` | `*server.Object` | 91 `AsObjectP(unsafe.Pointer(a1))` |
| [`nox_xxx_XFerAbilityReward_4F6240`](legacy/xfer_exports.go#L94) | `a1 *int32` | `*server.Object` | 95 `AsObjectP(unsafe.Pointer(a1))` |
| [`nox_xxx_XFerFieldGuide_4F6390`](legacy/xfer_exports.go#L98) | `a1 *int32` | `*server.Object` | 99 `AsObjectP(unsafe.Pointer(a1))` |
| [`nox_xxx_XFerWeapon_4F64A0`](legacy/xfer_exports.go#L102) | `a1 int32` | `*server.Object` | 103 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerArmor_4F6860`](legacy/xfer_exports.go#L106) | `a1 int32` | `*server.Object` | 107 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerAmmo_4F6B20`](legacy/xfer_exports.go#L110) | `a1 *int32` | `*server.Object` | 111 `AsObjectP(unsafe.Pointer(a1))` |
| [`nox_xxx_XFerTeam_4F6D20`](legacy/xfer_exports.go#L114) | `a1 *int32` | `*server.Object` | 115 `AsObjectP(unsafe.Pointer(a1))` |
| [`nox_xxx_XFerGold_4F6EC0`](legacy/xfer_exports.go#L118) | `a1 int32` | `*server.Object` | 119 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerObelisk_4F6F60`](legacy/xfer_exports.go#L122) | `a1 *int32` | `*server.Object` | 123 `AsObjectP(unsafe.Pointer(a1))` |
| [`nox_xxx_XFerToxicCloud_4F70A0`](legacy/xfer_exports.go#L126) | `a1 int32` | `*server.Object` | 127 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_XFerMonsterGen_4F7130`](legacy/xfer_exports.go#L130) | `a1 *int32` | `*server.Object` | 131 `AsObjectP(unsafe.Pointer(a1))` |
| [`nox_xxx_XFerRewardMarker_4F74D0`](legacy/xfer_exports.go#L134) | `a1 *int32` | `*server.Object` | 135 `AsObjectP(unsafe.Pointer(a1))` |
| [`nox_xxx_interesting_xfer_4D0010`](legacy/xfer_exports.go#L138) | `a1 *uint32` | `*xfer.Int2` | 139 `(*xfer.Int2)(unsafe.Pointer(a1))` |
| [`nox_xxx_xferDirectionToAngle_509E00`](legacy/xfer_exports.go#L142) | `a1 *uint32` | `*xfer.Int2` | 143 `(*xfer.Int2)(unsafe.Pointer(a1))` |
| [`nox_xxx_XFer_ReadMonsterBuffs_52AAB0`](legacy/xfer_exports.go#L151) | `ptr *uint32` | `*server.Object` | 152 `AsObjectP(unsafe.Pointer(ptr))` |
| [`sub_52A440`](legacy/xfer_exports.go#L155) | `a2 int32` | `*server.AIStackItem` | 156 `(*server.AIStackItem)(intPtr(a2))` |
| [`nox_xxx_XFer_ActionData_529CE0`](legacy/xfer_exports.go#L159) | `unit int32` | `*server.Object` | 160 `AsObjectP(intPtr(unit))` |

### `lists.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_common_list_getNext_425940`](lists.go#L86) | `list unsafe.Pointer` | `*listItem` | 87 `(*listItem)(list)` |
| [`nox_common_list_append_4258E0`](lists.go#L94) | `cur unsafe.Pointer` | `*listItem` | 95 `(*listItem)(cur)` |

### `maps.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4280E0`](maps.go#L450) | `a2p unsafe.Pointer` | `*image.Point` | 451 `(*image.Point)(a2p)` |

### `modifiers.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_fireRingEffect_4E05B0`](modifiers.go#L38) | `a1 unsafe.Pointer` | `*server.ModifierEff` | 44 `(*server.ModifierEff)(a1)` |
| [`nox_xxx_blueFREffect_4E05F0`](modifiers.go#L48) | `a1 unsafe.Pointer` | `*server.ModifierEff` | 54 `(*server.ModifierEff)(a1)` |

### `object.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`asObject`](object.go#L31) | `p unsafe.Pointer` | `*Object` | 32 `(*Object)(p)` |

### `save.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_saveMakePlayerLocation_4DB600`](save.go#L859) | `a1 unsafe.Pointer` | `*server.Object` | 875 `(*server.Object)(a1)` |

### `server.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`(*Server).sub_519660`](server.go#L599) | `it unsafe.Pointer` | `*server.SecretWallData` | 600 `(*server.SecretWallData)(it)` |
| [`nox_gameModeFromMapPtr`](server.go#L928) | `a1 unsafe.Pointer` | `*server.MapInfo` | 929 `(*server.MapInfo)(a1)` |
| [`nox_xxx_mapGetTypeMB_4CFFA0`](server.go#L983) | `a1 unsafe.Pointer` | `*server.MapInfo` | 984 `(*server.MapInfo)(a1)` |

### `server/modifiers.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`(*Server).Nox_xxx_fireEffect_4E0550`](server/modifiers.go#L608) | `a1 unsafe.Pointer` | `*ModifierEff` | 609 `(*ModifierEff)(a1)` |

### `server/object.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`asObjectP`](server/object.go#L54) | `p unsafe.Pointer` | `*Object` | 55 `(*Object)(p)` |

### `server/spells_abil.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`(*serverAbilities).GetCooldown`](server/spells_abil.go#L121) | `a1 unsafe.Pointer` | `*Object` | 122 `(*Object)(a1)` |
| [`(*serverAbilities).SetCooldown`](server/spells_abil.go#L133) | `a1 unsafe.Pointer` | `*Object` | 134 `(*Object)(a1)` |

### `server/xfer/monster.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`(*Codec).NewMonsterRecord`](server/xfer/monster.go#L306) | `ud unsafe.Pointer` | `*server.MonsterUpdateData` | 310 `(*server.MonsterUpdateData)(ud)` |

### `spells.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_castSpellByUser_4FDD20`](spells.go#L425) | `a3 unsafe.Pointer` | `*server.SpellAcceptArg` | 426 `(*server.SpellAcceptArg)(a3)` |

### `xfer.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_XFer_ReadShopItem_52A840`](xfer.go#L66) | `a1 unsafe.Pointer` | `*shopItemXfer` | 69 `(*shopItemXfer)(a1)` |
| [`nox_xxx_XFer_WriteShopItem_52A5F0`](xfer.go#L113) | `a1 unsafe.Pointer` | `*shopItemXfer` | 115 `(*shopItemXfer)(a1)` |

## Production with multiple views

Many rows use both legacy and native representations of one object. Others need individual review. For example, [the trap button](legacy/globals208.go#L42) is read as both a drawable and a window.

### `legacy/globals36.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4D82F0`](legacy/globals36.go#L38) | `a2 *uint32` | `*server.Object`<br>`*nox_object_t` | 43 `AsObjectP(p)`<br>46 `(*nox_object_t)(p)` |

### `legacy/globals48.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_52CE60`](legacy/globals48.go#L13) | `a1 int32` | `*server.Object`<br>`*objOwner48` | 16 `AsObjectP(p)`<br>19 `(*objOwner48)(p)` |

### `legacy/globals57.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_54E730`](legacy/globals57.go#L14) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 18 `AsObjectP(p2)`<br>38 `(*nox_object_t)(p2)` |

### `legacy/globals58.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_53E2D0`](legacy/globals58.go#L42) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 44 `AsObjectP(intPtr(a1))`<br>47 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals59.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4EA2C0`](legacy/globals59.go#L87) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 93 `AsObjectP(p)`<br>97 `(*nox_object_t)(p)` |
| [`sub_4EA2C0`](legacy/globals59.go#L87) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 89 `AsObjectP(intPtr(a2))`<br>97 `(*nox_object_t)(intPtr(a2))` |
| [`nox_xxx_playerAimsAtEnemy_4F9DC0`](legacy/globals59.go#L139) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 145 `AsObjectP(intPtr(a1))`<br>146 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals66.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateOneSecondDie_53CB60`](legacy/globals66.go#L32) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 33 `AsObjectP(intPtr(a1))`<br>34 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_updateSelfDestruct_53CC90`](legacy/globals66.go#L38) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 39 `AsObjectP(intPtr(a1))`<br>40 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_updateExpire_53DB00`](legacy/globals66.go#L44) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 45 `AsObjectP(intPtr(a1))`<br>46 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_initChest_4F0400`](legacy/globals66.go#L77) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 78 `AsObjectP(intPtr(a1))`<br>79 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_breakInit_4F0570`](legacy/globals66.go#L84) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 85 `AsObjectP(intPtr(a1))`<br>86 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals73.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateUndeadKiller_53E190`](legacy/globals73.go#L42) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 46 `AsObjectP(p)`<br>47 `(*nox_object_t)(p)` |

### `legacy/globals75.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4FB000`](legacy/globals75.go#L15) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 17 `AsObjectP(intPtr(a2))`<br>21 `(*nox_object_t)(intPtr(a2))` |

### `legacy/globals88.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`engageSound`](legacy/globals88.go#L14) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 16 `AsObjectP(p)`<br>17 `(*nox_object_t)(p)` |
| [`nox_xxx_dieImpEgg_54CAE0`](legacy/globals88.go#L35) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 38 `(*nox_object_t)(p)`<br>39 `AsObjectP(p)` |
| [`hitSound`](legacy/globals88.go#L46) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 48 `AsObjectP(p)`<br>50 `(*nox_object_t)(p)` |
| [`sub_4F3DD0`](legacy/globals88.go#L65) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 68 `AsObjectP(p)`<br>73 `(*nox_object_t)(p)` |

### `legacy/globals89.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`disengage`](legacy/globals89.go#L42) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 44 `AsObjectP(intPtr(a2))`<br>46 `(*nox_object_t)(intPtr(a2))` |
| [`sub_53EAE0`](legacy/globals89.go#L67) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 74 `AsObjectP(p)`<br>89 `(*nox_object_t)(p)` |

### `legacy/globals91.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`popIfPops`](legacy/globals91.go#L23) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 24 `AsObjectP(intPtr(a1))`<br>25 `(*nox_object_t)(intPtr(a1))` |
| [`sub_5453E0`](legacy/globals91.go#L38) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 42 `AsObjectP(p)`<br>46 `(*nox_object_t)(p)` |
| [`nox_xxx_monsterLookAtDamager_5466B0`](legacy/globals91.go#L90) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 93 `(*nox_object_t)(p)`<br>97 `AsObjectP(p)` |

### `legacy/globals92.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`deleteDead`](legacy/globals92.go#L18) | `p unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 19 `AsObjectP(p)`<br>24 `(*nox_object_t)(p)` |
| [`nox_xxx_collideDie_4E99B0`](legacy/globals92.go#L36) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 38 `(*nox_object_t)(intPtr(a2))`<br>41 `AsObjectP(intPtr(a2))` |
| [`nox_xxx_updateSpark_53ADC0`](legacy/globals92.go#L53) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 57 `AsObjectP(p)`<br>60 `(*nox_object_t)(p)` |
| [`nox_xxx_updateBreakAndRemove_53DC30`](legacy/globals92.go#L71) | `a1 *uint32` | `*nox_object_t`<br>`*server.Object` | 75 `(*nox_object_t)(p)`<br>76 `AsObjectP(p)` |

### `legacy/globals93.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`updateStatuses`](legacy/globals93.go#L17) | `a1 *uint32` | `*nox_object_t`<br>`*server.Object` | 19 `(*nox_object_t)(p)`<br>20 `AsObjectP(p)` |

### `legacy/globals94.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`markUpdates`](legacy/globals94.go#L16) | `p unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 17 `AsObjectP(p)`<br>18 `(*nox_object_t)(p)` |
| [`nox_xxx_servMarkObjAnimFrame_4E4880`](legacy/globals94.go#L26) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 29 `(*nox_object_t)(p)`<br>30 `AsObjectP(p)` |
| [`nox_xxx_unitSetOnOff_4E4670`](legacy/globals94.go#L34) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 37 `(*nox_object_t)(p)`<br>39 `AsObjectP(p)` |

### `legacy/globals97.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_monsterPopAttackActions_5471B0`](legacy/globals97.go#L14) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 17 `AsObjectP(p)`<br>21 `(*nox_object_t)(p)` |

### `legacy/globals100.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateTrapDoor_53DE80`](legacy/globals100.go#L12) | `a1 *uint32` | `*nox_object_t`<br>`*server.Object` | 18 `(*nox_object_t)(p)`<br>19 `AsObjectP(p)` |

### `legacy/globals101.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_npcSetItemEquipFlags_4E4B20`](legacy/globals101.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 15 `AsObjectP(p)`<br>16 `(*nox_object_t)(p)` |

### `legacy/globals102.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateToggle_53B060`](legacy/globals102.go#L13) | `a1 *uint32` | `*nox_object_t`<br>`*server.Object` | 20 `(*nox_object_t)(p)`<br>21 `AsObjectP(p)` |
| [`nox_xxx_elevatorAud_53B490`](legacy/globals102.go#L68) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 73 `AsObjectP(p)`<br>96 `(*nox_object_t)(p)` |

### `legacy/globals103.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateTrigger_53B1B0`](legacy/globals103.go#L15) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 23 `(*nox_object_t)(p)`<br>24 `AsObjectP(p)` |

### `legacy/globals113.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mobGenericDeath_544C40`](legacy/globals113.go#L14) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 19 `(*nox_object_t)(p)`<br>20 `AsObjectP(p)` |

### `legacy/globals114.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_unitBecomePet_4E7B00`](legacy/globals114.go#L27) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 35 `AsObjectP(intPtr(a1))`<br>38 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_unitBecomePet_4E7B00`](legacy/globals114.go#L27) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 34 `AsObjectP(p2)`<br>37 `(*nox_object_t)(p2)` |

### `legacy/globals120.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideMimic_4E83D0`](legacy/globals120.go#L12) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 19 `AsObjectP(q)`<br>19 `(*nox_object_t)(q)` |

### `legacy/globals123.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_attribContinualReplen_4E02C0`](legacy/globals123.go#L13) | `a2 *uint32` | `*server.Object`<br>`*nox_object_t` | 24 `AsObjectP(p)`<br>39 `(*nox_object_t)(p)` |

### `legacy/globals134.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_46AF00`](legacy/globals134.go#L95) | `a1 unsafe.Pointer` | `*gui.Window`<br>`*nox_window` | 101 `AsWindowP(a1)`<br>103 `(*nox_window)(a1)` |

### `legacy/globals150.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateBlackPowderBurn_53CCB0`](legacy/globals150.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 13 `AsObjectP(p)`<br>17 `(*nox_object_t)(p)` |
| [`nox_xxx_updateDeathBallFragment_53D220`](legacy/globals150.go#L23) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 27 `AsObjectP(p)`<br>29 `(*nox_object_t)(p)` |

### `legacy/globals151.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F28C0`](legacy/globals151.go#L57) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 63 `AsObjectP(p)`<br>70 `(*nox_object_t)(p)` |

### `legacy/globals167.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_53AB90`](legacy/globals167.go#L69) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 76 `AsObjectP(p)`<br>80 `(*nox_object_t)(p)` |

### `legacy/globals170.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_pickupUse_4F34D0`](legacy/globals170.go#L7) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 11 `AsObjectP(intPtr(a2))`<br>14 `(*nox_object_t)(intPtr(a2))` |
| [`nox_xxx_pickupTrap_4F3510`](legacy/globals170.go#L17) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 20 `(*nox_object_t)(intPtr(a1))`<br>21 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_pickupSpellbook_4F3C60`](legacy/globals170.go#L33) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 40 `AsObjectP(intPtr(a2))`<br>43 `(*nox_object_t)(intPtr(a2))` |
| [`nox_xxx_pickupAbilitybook_4F3CE0`](legacy/globals170.go#L54) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 60 `AsObjectP(intPtr(a2))`<br>63 `(*nox_object_t)(intPtr(a2))` |

### `legacy/globals173.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_useRead_53F7C0`](legacy/globals173.go#L67) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 72 `AsObjectP(p)`<br>77 `(*nox_object_t)(p)` |
| [`nox_xxx_useRead_53F7C0`](legacy/globals173.go#L67) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 75 `AsObjectP(item)`<br>77 `(*nox_object_t)(item)` |

### `legacy/globals176.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collidePickup_4E8DF0`](legacy/globals176.go#L14) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 23 `AsObjectP(intPtr(a1))`<br>25 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_collidePickup_4E8DF0`](legacy/globals176.go#L14) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 22 `AsObjectP(intPtr(a2))`<br>25 `(*nox_object_t)(intPtr(a2))` |
| [`poisonEnd`](legacy/globals176.go#L34) | `p unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 35 `AsObjectP(p)`<br>44 `(*nox_object_t)(p)` |
| [`nox_xxx_pickupFood_4F3350`](legacy/globals176.go#L84) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 93 `AsObjectP(p2)`<br>99 `(*nox_object_t)(p2)` |

### `legacy/globals177.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateSwitch_53B320`](legacy/globals177.go#L30) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 36 `AsObjectP(p)`<br>40 `(*nox_object_t)(p)` |
| [`nox_xxx_playerPreAttackEffects_538290`](legacy/globals177.go#L97) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 106 `AsObjectP(intPtr(a2))`<br>107 `(*nox_object_t)(intPtr(a2))` |
| [`sub_53F830`](legacy/globals177.go#L162) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 168 `AsObjectP(p)`<br>174 `(*nox_object_t)(p)` |
| [`sub_53F830`](legacy/globals177.go#L162) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 172 `AsObjectP(warp)`<br>174 `(*nox_object_t)(warp)` |

### `legacy/globals180.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideUndeadKiller_4EBD40`](legacy/globals180.go#L55) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 62 `(*nox_object_t)(intPtr(a1))`<br>70 `AsObjectP(intPtr(a1))` |
| [`nox_xxx_collideUndeadKiller_4EBD40`](legacy/globals180.go#L55) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 67 `AsObjectP(p2)`<br>71 `(*nox_object_t)(p2)` |
| [`nox_xxx_collideMonsterArrow_4EB800`](legacy/globals180.go#L88) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 93 `AsObjectP(intPtr(a1))`<br>103 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals183.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4BD940`](legacy/globals183.go#L71) | `a1 int32` | `*nox_audio_voice_t`<br>`*audio.Voice` | 75 `(*nox_audio_voice_t)(intPtr(a1))`<br>80 `(*audio.Voice)(unsafe.Pointer(v))` |

### `legacy/globals186.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`OnLibraryNotice_420`](legacy/globals186.go#L21) | `arg1 uint32` | `*nox_object_t`<br>`*server.Object` | 29 `(*nox_object_t)(u)`<br>45 `AsObjectP(u)` |
| [`OnLibraryNotice_420`](legacy/globals186.go#L21) | `arg2 uint32` | `*nox_object_t`<br>`*server.Object` | 29 `(*nox_object_t)(it)`<br>31 `AsObjectP(it)` |

### `legacy/globals189.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F27E0`](legacy/globals189.go#L32) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 39 `AsObjectP(p)`<br>45 `(*nox_object_t)(p)` |

### `legacy/globals194.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_moverGoTo_5124C0`](legacy/globals194.go#L16) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 21 `AsObjectP(p)`<br>22 `(*nox_object_t)(p)` |

### `legacy/globals195.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`monsterCastReady`](legacy/globals195.go#L12) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 14 `AsObjectP(p)`<br>14 `(*nox_object_t)(p)` |
| [`nox_xxx_monsterCastOffensive_540F20`](legacy/globals195.go#L36) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 39 `AsObjectP(intPtr(a1))`<br>49 `(*nox_object_t)(intPtr(a1))` |
| [`monsterCastOnSelf`](legacy/globals195.go#L56) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 57 `AsObjectP(intPtr(a1))`<br>72 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_mobCastRelated2_540D90`](legacy/globals195.go#L90) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 94 `AsObjectP(intPtr(a1))`<br>116 `(*nox_object_t)(intPtr(a1))` |

### `legacy/globals196.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F2960`](legacy/globals196.go#L18) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 27 `AsObjectP(p)`<br>40 `(*nox_object_t)(p)` |

### `legacy/globals205.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`drawServOptsList`](legacy/globals205.go#L61) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 63 `(*nox_window)(intPtr(a1))`<br>64 `AsWindowP(intPtr(a1))` |

### `legacy/globals208.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_quickbarTrapUpDownDraw_45F6F0`](legacy/globals208.go#L42) | `a1 *uint32` | `*client.Drawable`<br>`*gui.Window` | 49 `AsDrawableP(p)`<br>54 `AsWindowP(p)` |

### `legacy/globals210.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_wndRadioButtonSetAllFn_4A87E0`](legacy/globals210.go#L9) | `a1 int32` | `*gui.Window`<br>`*nox_window` | 14 `AsWindowP(win)`<br>17 `(*nox_window)(win)` |
| [`nox_xxx_wndScrollBoxSetAllFn_4B5500`](legacy/globals210.go#L20) | `a1 int32` | `*gui.Window`<br>`*nox_window` | 29 `AsWindowP(win)`<br>32 `(*nox_window)(win)` |
| [`nox_xxx_wndRadioButtonDrawNoImg_4A8820`](legacy/globals210.go#L35) | `a2 int32` | `*gui.WindowData`<br>`*nox_window_data` | 46 `asWindowDataP(d)`<br>74 `(*nox_window_data)(d)` |
| [`nox_xxx_wndRadioButtonDraw_4A8A20`](legacy/globals210.go#L95) | `a2 int32` | `*gui.WindowData`<br>`*nox_window_data` | 105 `asWindowDataP(d)`<br>131 `(*nox_window_data)(d)` |

### `legacy/globals217.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F2B60`](legacy/globals217.go#L37) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 48 `AsObjectP(p)`<br>48 `(*nox_object_t)(p)` |

### `legacy/globals221.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4B51A0`](legacy/globals221.go#L16) | `a1 int32` | `*gui.Window`<br>`*nox_window` | 25 `AsWindowP(win)`<br>28 `(*nox_window)(win)` |

### `legacy/globals230.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_wndEdit_488830`](legacy/globals230.go#L14) | `a1 int32` | `*gui.Window`<br>`*nox_window` | 23 `AsWindowP(win)`<br>26 `(*nox_window)(win)` |
| [`sub_4CAFB0`](legacy/globals230.go#L29) | `a1 int32` | `*gui.Window`<br>`*nox_window` | 38 `AsWindowP(win)`<br>41 `(*nox_window)(win)` |
| [`nox_xxx_wndScrollBoxButtonCreate_4B5640`](legacy/globals230.go#L44) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 91 `(*nox_window)(win)`<br>91 `AsWindowP(win)` |

### `legacy/globals233.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4CA720`](legacy/globals233.go#L50) | `a2 int32` | `*client.Drawable`<br>`*nox_drawable` | 58 `AsDrawableP(p)`<br>65 `(*nox_drawable)(p)` |
| [`sub_4CA650`](legacy/globals233.go#L91) | `a2 int32` | `*client.Drawable`<br>`*nox_drawable` | 96 `AsDrawableP(p)`<br>106 `(*nox_drawable)(p)` |

### `legacy/globals246.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4CEED0`](legacy/globals246.go#L62) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 73 `(*nox_window)(win)`<br>74 `AsWindowP(win)` |

### `legacy/globals248.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_monsterShieldBlockStart_532070`](legacy/globals248.go#L17) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 25 `AsObjectP(p)`<br>26 `(*nox_object_t)(p)` |

### `legacy/globals252.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_server_scriptMoveTo_5123C0`](legacy/globals252.go#L102) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 111 `AsObjectP(p)`<br>117 `(*nox_object_t)(p)` |

### `legacy/globals257.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_50E030`](legacy/globals257.go#L15) | `a2 *uint32` | `*server.Object`<br>`*nox_object_t` | 42 `AsObjectP(p)`<br>52 `(*nox_object_t)(p)` |
| [`sub_548360`](legacy/globals257.go#L78) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 99 `AsObjectP(p1)`<br>144 `(*nox_object_t)(p1)` |
| [`sub_548360`](legacy/globals257.go#L78) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 100 `AsObjectP(p3)`<br>144 `(*nox_object_t)(p3)` |

### `legacy/globals259.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateDoor_53AC50`](legacy/globals259.go#L69) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 81 `(*nox_object_t)(p)`<br>82 `AsObjectP(p)` |

### `legacy/globals260.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_itemDestroyed_4E1650`](legacy/globals260.go#L135) | `a2 *uint32` | `*server.Object`<br>`*nox_object_t` | 137 `AsObjectP(p)`<br>140 `(*nox_object_t)(p)` |

### `legacy/globals261.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_effectSpeedEngage_4DFC30`](legacy/globals261.go#L84) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 89 `AsObjectP(p2)`<br>97 `(*nox_object_t)(p2)` |
| [`nox_xxx_effectSpeedDisengage_4DFCA0`](legacy/globals261.go#L101) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 106 `AsObjectP(p2)`<br>116 `(*nox_object_t)(p2)` |

### `legacy/globals262.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4E2330`](legacy/globals262.go#L208) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 211 `AsObjectP(p1)`<br>229 `(*nox_object_t)(p1)` |
| [`nox_xxx_teleportToMB_4E7190`](legacy/globals262.go#L295) | `a1 *uint8` | `*nox_object_t`<br>`*server.Object` | 297 `(*nox_object_t)(p1)`<br>297 `AsObjectP(p1)` |
| [`nox_xxx_collideFist_4EADF0`](legacy/globals262.go#L355) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 357 `AsObjectP(p1)`<br>361 `(*nox_object_t)(p1)` |
| [`sub_4EB340`](legacy/globals262.go#L405) | `a1 *float32` | `*server.Object`<br>`*nox_object_t` | 407 `AsObjectP(p1)`<br>410 `(*nox_object_t)(p1)` |

### `legacy/globals263.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`checkModifProtect263`](legacy/globals263.go#L19) | `p1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 25 `AsObjectP(p1)`<br>47 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideProjectileGeneric_4E87B0`](legacy/globals263.go#L107) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 109 `AsObjectP(p1)`<br>127 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideProjectileSpark_4E8880`](legacy/globals263.go#L142) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 144 `AsObjectP(p1)`<br>149 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideSulphurShot2_4E9D80`](legacy/globals263.go#L164) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 166 `AsObjectP(p1)`<br>170 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideSulphurShot2_4E9D80`](legacy/globals263.go#L164) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 170 `(*nox_object_t)(p2)`<br>176 `AsObjectP(p2)` |
| [`nox_xxx_collideDeathBallFragment_4E9FE0`](legacy/globals263.go#L191) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 193 `AsObjectP(p1)`<br>196 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideWallReflectSpark_4EA200`](legacy/globals263.go#L211) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 213 `AsObjectP(p1)`<br>218 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideSpark_4EA300`](legacy/globals263.go#L243) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 249 `AsObjectP(p1)`<br>254 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideSpark_4EA300`](legacy/globals263.go#L243) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 256 `AsObjectP(p2)`<br>260 `(*nox_object_t)(p2)` |
| [`nox_xxx_collideTrapDoor_4EAB60`](legacy/globals263.go#L283) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 291 `AsObjectP(p2)`<br>315 `(*nox_object_t)(p2)` |
| [`sub_4EACA0`](legacy/globals263.go#L324) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 329 `AsObjectP(p2)`<br>331 `(*nox_object_t)(p2)` |
| [`nox_xxx_collideTeleportWake_4EAE30`](legacy/globals263.go#L340) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 345 `(*nox_object_t)(p2)`<br>348 `AsObjectP(p2)` |
| [`sub_4FC960`](legacy/globals263.go#L398) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 405 `AsObjectP(p1)`<br>406 `(*nox_object_t)(p1)` |

### `legacy/globals264.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_playerSetCustomWP_4F79A0`](legacy/globals264.go#L19) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 26 `AsObjectP(p1)`<br>38 `(*nox_object_t)(p1)` |
| [`nox_xxx_sentry_511020`](legacy/globals264.go#L266) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 268 `AsObjectP(p1)`<br>283 `(*nox_object_t)(p1)` |
| [`nox_xxx_netSendPhantomPlrMb_5187E0`](legacy/globals264.go#L319) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 321 `AsObjectP(p2)`<br>325 `(*nox_object_t)(p2)` |
| [`nox_xxx_netSendSimpleObj_5188A0`](legacy/globals264.go#L346) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 348 `AsObjectP(p2)`<br>369 `(*nox_object_t)(p2)` |

### `legacy/globals265.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netClientPredictLinear_523530`](legacy/globals265.go#L19) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 21 `AsObjectP(p1)`<br>24 `(*nox_object_t)(p1)` |
| [`sub_52BEB0`](legacy/globals265.go#L53) | `a4 int32` | `*server.Object`<br>`*nox_object_t` | 56 `AsObjectP(p4)`<br>58 `(*nox_object_t)(p4)` |
| [`sub_52E610`](legacy/globals265.go#L76) | `a1 *int32` | `*int2`<br>`*float2` | 78 `(*int2)(p1)`<br>84 `(*float2)(p1)` |
| [`sub_544B20`](legacy/globals265.go#L157) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 159 `AsObjectP(p1)`<br>162 `(*nox_object_t)(p1)` |
| [`sub_544B20`](legacy/globals265.go#L157) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 161 `AsObjectP(p2)`<br>163 `(*nox_object_t)(p2)` |

### `legacy/globals266.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_549E00`](legacy/globals266.go#L146) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 148 `AsObjectP(p1)`<br>149 `(*nox_object_t)(p1)` |

### `legacy/globals267.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_unitHPsetOnMax_4EE6F0`](legacy/globals267.go#L42) | `unit int32` | `*server.Object`<br>`*nox_object_t` | 45 `AsObjectP(p)`<br>47 `(*nox_object_t)(p)` |
| [`nox_xxx_monsterCanMelee_534220`](legacy/globals267.go#L120) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 122 `AsObjectP(p1)`<br>124 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobRaiseZombie_534AB0`](legacy/globals267.go#L160) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 166 `(*nox_object_t)(p1)`<br>171 `AsObjectP(p1)` |
| [`sub_5361B0`](legacy/globals267.go#L188) | `a2 int32` | `*staffUseData267`<br>`*mapWeaponUse` | 190 `(*staffUseData267)(p2)`<br>196 `(*mapWeaponUse)(p2)` |
| [`sub_536260`](legacy/globals267.go#L213) | `a2 int32` | `*staffUseData267`<br>`*mapWeaponUse` | 215 `(*staffUseData267)(p2)`<br>221 `(*mapWeaponUse)(p2)` |
| [`nox_xxx_updateElevatorShaft_53B380`](legacy/globals267.go#L268) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 270 `AsObjectP(p1)`<br>274 `(*nox_object_t)(p1)` |
| [`nox_xxx_fnElevatorShaft_53B410`](legacy/globals267.go#L297) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 299 `AsObjectP(p1)`<br>307 `(*nox_object_t)(p1)` |
| [`nox_xxx_updateElevator_53B5D0`](legacy/globals267.go#L314) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 316 `AsObjectP(p1)`<br>332 `(*nox_object_t)(p1)` |
| [`nox_xxx_elevatorFn_53B750`](legacy/globals267.go#L364) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 366 `AsObjectP(p1)`<br>379 `(*nox_object_t)(p1)` |
| [`nox_xxx_updatePhantomPlayer_53B860`](legacy/globals267.go#L398) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 404 `AsObjectP(p1)`<br>419 `(*nox_object_t)(p1)` |
| [`sub_53BD10`](legacy/globals267.go#L423) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 425 `AsObjectP(p1)`<br>429 `(*nox_object_t)(p1)` |
| [`sub_53BD10`](legacy/globals267.go#L423) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 427 `AsObjectP(p2)`<br>430 `(*nox_object_t)(p2)` |
| [`nox_xxx_updateMagicMissile_53BDA0`](legacy/globals267.go#L442) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 448 `AsObjectP(p1)`<br>461 `(*nox_object_t)(p1)` |
| [`nox_xxx_updateTeleportPentagram_53BEF0`](legacy/globals267.go#L499) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 501 `AsObjectP(p1)`<br>508 `(*nox_object_t)(p1)` |
| [`nox_xxx_fnPentagramTeleport_53C060`](legacy/globals267.go#L580) | `a1 *float32` | `*server.Object`<br>`*nox_object_t` | 582 `AsObjectP(p1)`<br>585 `(*nox_object_t)(p1)` |

### `legacy/globals268.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateWaterBarrel_53CB90`](legacy/globals268.go#L15) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 17 `AsObjectP(p1)`<br>28 `(*nox_object_t)(p1)` |
| [`nox_xxx_waterBarrel_53CC30`](legacy/globals268.go#L35) | `a1 *float32` | `*server.Object`<br>`*nox_object_t` | 37 `AsObjectP(p1)`<br>43 `(*nox_object_t)(p1)` |
| [`nox_xxx_updateMoonglow_53D270`](legacy/globals268.go#L49) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 51 `AsObjectP(p1)`<br>56 `(*nox_object_t)(p1)` |
| [`nox_xxx_updateTelekinesis_53D330`](legacy/globals268.go#L73) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 75 `AsObjectP(p1)`<br>81 `(*nox_object_t)(p1)` |
| [`nox_xxx_updateFist_53D400`](legacy/globals268.go#L96) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 98 `AsObjectP(p1)`<br>100 `(*nox_object_t)(p1)` |
| [`nox_xxx_updateFlameCleanse_53D510`](legacy/globals268.go#L126) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 128 `AsObjectP(p1)`<br>137 `(*nox_object_t)(p1)` |
| [`nox_xxx_updateToxicCloud_53D850`](legacy/globals268.go#L141) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 143 `AsObjectP(p1)`<br>153 `(*nox_object_t)(p1)` |
| [`sub_53D8C0`](legacy/globals268.go#L157) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 159 `AsObjectP(p1)`<br>173 `(*nox_object_t)(p1)` |
| [`sub_53D8C0`](legacy/globals268.go#L157) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 161 `AsObjectP(p2)`<br>170 `(*nox_object_t)(p2)` |
| [`nox_xxx_updateSmallToxicCloud_53D960`](legacy/globals268.go#L180) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 182 `AsObjectP(p1)`<br>192 `(*nox_object_t)(p1)` |
| [`nox_xxx_toxicCloudPoison_53D9D0`](legacy/globals268.go#L196) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 198 `AsObjectP(p1)`<br>211 `(*nox_object_t)(p1)` |
| [`nox_xxx_toxicCloudPoison_53D9D0`](legacy/globals268.go#L196) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 200 `AsObjectP(p2)`<br>208 `(*nox_object_t)(p2)` |
| [`nox_xxx_updateFlag_53DDF0`](legacy/globals268.go#L218) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 224 `AsObjectP(v1)`<br>232 `(*nox_object_t)(v1)` |
| [`nox_xxx_updateCrown_53E1D0`](legacy/globals268.go#L242) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 248 `AsObjectP(p1)`<br>258 `(*nox_object_t)(p1)` |
| [`sub_53F930`](legacy/globals268.go#L301) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 303 `AsObjectP(p1)`<br>312 `(*nox_object_t)(p1)` |
| [`sub_53F930`](legacy/globals268.go#L301) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 309 `AsObjectP(p2)`<br>320 `(*nox_object_t)(p2)` |
| [`nox_xxx_useSpellReward_53F9E0`](legacy/globals268.go#L324) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 326 `AsObjectP(p1)`<br>337 `(*nox_object_t)(p1)` |
| [`nox_xxx_useSpellReward_53F9E0`](legacy/globals268.go#L324) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 328 `AsObjectP(p2)`<br>351 `(*nox_object_t)(p2)` |
| [`nox_xxx_useAbilityReward_53FAE0`](legacy/globals268.go#L358) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 360 `AsObjectP(p1)`<br>370 `(*nox_object_t)(p1)` |
| [`nox_xxx_useAbilityReward_53FAE0`](legacy/globals268.go#L358) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 362 `AsObjectP(p2)`<br>379 `(*nox_object_t)(p2)` |
| [`nox_xxx_mobMayHealThis_5412A0`](legacy/globals268.go#L473) | `a1 *float32` | `*nox_object_t`<br>`*server.Object` | 476 `(*nox_object_t)(p1)`<br>477 `AsObjectP(p1)` |
| [`nox_xxx_mobActionMoveTo_5443F0`](legacy/globals268.go#L515) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 517 `AsObjectP(v1)`<br>519 `(*nox_object_t)(v1)` |
| [`nox_xxx_mobActionMoveToFar_5445C0`](legacy/globals268.go#L564) | `a1 *int32` | `*server.Object`<br>`*nox_object_t` | 566 `AsObjectP(p1)`<br>568 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobActionDodge_544640`](legacy/globals268.go#L587) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 589 `AsObjectP(v1)`<br>591 `(*nox_object_t)(v1)` |
| [`nox_xxx_mobSearchEdible2_544A40`](legacy/globals268.go#L627) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 629 `AsObjectP(p1)`<br>637 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobSearchEdible2_544A40`](legacy/globals268.go#L627) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 631 `AsObjectP(p2)`<br>637 `(*nox_object_t)(p2)` |
| [`nox_xxx_mobActionPickupObject_544B90`](legacy/globals268.go#L651) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 653 `AsObjectP(p1)`<br>663 `(*nox_object_t)(p1)` |
| [`nox_xxx_zombieBurnDelete_544CE0`](legacy/globals268.go#L684) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 686 `AsObjectP(p1)`<br>694 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobActionDead2_544EC0`](legacy/globals268.go#L701) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 703 `AsObjectP(p1)`<br>716 `(*nox_object_t)(p1)` |

### `legacy/globals269.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mobActionConfuse_545140`](legacy/globals269.go#L17) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 22 `AsObjectP(p1)`<br>25 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobActionRetreat_545440`](legacy/globals269.go#L45) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 47 `AsObjectP(p1)`<br>51 `(*nox_object_t)(p1)` |
| [`sub_5456D0`](legacy/globals269.go#L126) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 128 `AsObjectP(p1)`<br>136 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobActionEscort_546430`](legacy/globals269.go#L154) | `a1 *int32` | `*server.Object`<br>`*nox_object_t` | 156 `AsObjectP(p1)`<br>165 `(*nox_object_t)(p1)` |
| [`nox_xxx_monsterCheckDodgeables_547C50`](legacy/globals269.go#L289) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 291 `AsObjectP(p1)`<br>312 `(*nox_object_t)(p1)` |
| [`sub_549270`](legacy/globals269.go#L540) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 545 `AsObjectP(p1)`<br>568 `(*nox_object_t)(p1)` |
| [`nox_xxx_monsterAttackAreaDamage_549860`](legacy/globals269.go#L674) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 679 `AsObjectP(p1)`<br>683 `(*nox_object_t)(p1)` |
| [`nox_xxx_monsterAttackAreaDamage_549860`](legacy/globals269.go#L674) | `p2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 680 `AsObjectP(p2)`<br>683 `(*nox_object_t)(p2)` |
| [`nox_xxx_strikeGhost_549A60`](legacy/globals269.go#L733) | `p1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 735 `AsObjectP(p1)`<br>756 `(*nox_object_t)(p1)` |
| [`sub_549D80`](legacy/globals269.go#L809) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 815 `AsObjectP(p1)`<br>816 `(*nox_object_t)(p1)` |

### `legacy/globals270.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_545300`](legacy/globals270.go#L21) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 23 `AsObjectP(p1)`<br>28 `(*nox_object_t)(p1)` |
| [`sub_5488B0`](legacy/globals270.go#L103) | `a1 *int32` | `*server.Object`<br>`*nox_object_t` | 105 `AsObjectP(p1)`<br>156 `(*nox_object_t)(p1)` |
| [`sub_5488B0`](legacy/globals270.go#L103) | `a2 *float32` | `*server.Object`<br>`*nox_object_t` | 107 `AsObjectP(p2)`<br>147 `(*nox_object_t)(p2)` |
| [`sub_549E90`](legacy/globals270.go#L185) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 187 `AsObjectP(p1)`<br>188 `(*nox_object_t)(p1)` |
| [`sub_54AD50`](legacy/globals270.go#L298) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 300 `AsObjectP(p1)`<br>343 `(*nox_object_t)(p1)` |
| [`sub_54AD50`](legacy/globals270.go#L298) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 302 `AsObjectP(p2)`<br>341 `(*nox_object_t)(p2)` |
| [`nox_xxx_dieCreateObject_54E010`](legacy/globals270.go#L606) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 608 `AsObjectP(p1)`<br>620 `(*nox_object_t)(p1)` |
| [`nox_xxx_dieSpawnObject_54E070`](legacy/globals270.go#L625) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 627 `AsObjectP(p1)`<br>639 `(*nox_object_t)(p1)` |
| [`nox_xxx_dieMonsterGen_54E630`](legacy/globals270.go#L646) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 648 `AsObjectP(p1)`<br>657 `(*nox_object_t)(p1)` |
| [`nox_xxx_unitIsAttackReachable_54FC50`](legacy/globals270.go#L821) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 823 `AsObjectP(p1)`<br>826 `(*nox_object_t)(p1)` |
| [`nox_xxx_unitIsAttackReachable_54FC50`](legacy/globals270.go#L821) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 825 `AsObjectP(p2)`<br>826 `(*nox_object_t)(p2)` |
| [`sub_550380`](legacy/globals270.go#L949) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 951 `AsObjectP(p2)`<br>976 `(*nox_object_t)(p2)` |

### `legacy/globals271.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mobActionRoam_5457E0`](legacy/globals271.go#L14) | `a1 *int32` | `*server.Object`<br>`*nox_object_t` | 16 `AsObjectP(p1)`<br>18 `(*nox_object_t)(p1)` |
| [`nox_xxx_monsterRoamDeadEnd_545BB0`](legacy/globals271.go#L120) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 123 `AsObjectP(p1)`<br>141 `(*nox_object_t)(p1)` |
| [`sub_547F20`](legacy/globals271.go#L382) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 384 `AsObjectP(p1)`<br>386 `(*nox_object_t)(p1)` |
| [`sub_5494C0`](legacy/globals271.go#L420) | `a1 *float32` | `*server.Object`<br>`*nox_object_t` | 422 `AsObjectP(p1)`<br>427 `(*nox_object_t)(p1)` |
| [`sub_5494C0`](legacy/globals271.go#L420) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 424 `AsObjectP(p2)`<br>427 `(*nox_object_t)(p2)` |
| [`nox_xxx_playerHandleElimDeath_54D7A0`](legacy/globals271.go#L520) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 526 `AsObjectP(p1)`<br>539 `(*nox_object_t)(p1)` |
| [`nox_xxx_playerHandleElimDeath_54D7A0`](legacy/globals271.go#L520) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 523 `AsObjectP(p2)`<br>554 `(*nox_object_t)(p2)` |

### `legacy/globals272.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateMonsterGenerator_54E930`](legacy/globals272.go#L46) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 48 `AsObjectP(p1)`<br>74 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobGeneratorPick_54EBA0`](legacy/globals272.go#L132) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 134 `AsObjectP(p1)`<br>150 `(*nox_object_t)(p1)` |
| [`nox_xxx_unitUpdateMover_54F740`](legacy/globals272.go#L239) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 241 `AsObjectP(p1)`<br>242 `(*nox_object_t)(p1)` |
| [`nox_xxx_collisionCheckCircleCircle_550D00`](legacy/globals272.go#L480) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 482 `AsObjectP(p1)`<br>538 `(*nox_object_t)(p1)` |
| [`nox_xxx_collisionCheckCircleCircle_550D00`](legacy/globals272.go#L480) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 484 `AsObjectP(p2)`<br>545 `(*nox_object_t)(p2)` |
| [`sub_550F80`](legacy/globals272.go#L552) | `a1 *float32` | `*server.Object`<br>`*nox_object_t` | 554 `AsObjectP(p1)`<br>628 `(*nox_object_t)(p1)` |
| [`sub_550F80`](legacy/globals272.go#L552) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 556 `AsObjectP(p2)`<br>636 `(*nox_object_t)(p2)` |
| [`sub_551250`](legacy/globals272.go#L642) | `a1 uint32` | `*server.Object`<br>`*nox_object_t` | 645 `AsObjectP(p1)`<br>732 `(*nox_object_t)(p1)` |
| [`sub_551250`](legacy/globals272.go#L642) | `a2 *float32` | `*server.Object`<br>`*nox_object_t` | 647 `AsObjectP(p2)`<br>723 `(*nox_object_t)(p2)` |
| [`sub_551AE0`](legacy/globals272.go#L801) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 805 `AsObjectP(p2)`<br>826 `(*nox_object_t)(p2)` |
| [`sub_551C40`](legacy/globals272.go#L833) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 837 `AsObjectP(p2)`<br>872 `(*nox_object_t)(p2)` |

### `legacy/globals275.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_pickupGold_4F3A60_obj_pickup`](legacy/globals275.go#L178) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 180 `AsObjectP(p1)`<br>188 `(*nox_object_t)(p1)` |
| [`nox_xxx_pickupGold_4F3A60_obj_pickup`](legacy/globals275.go#L178) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 181 `AsObjectP(intPtr(a2))`<br>184 `(*nox_object_t)(intPtr(a2))` |

### `legacy/globals276.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4EF2E0_exp_level`](legacy/globals276.go#L418) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 420 `AsObjectP(p1)`<br>425 `(*nox_object_t)(p1)` |
| [`nox_xxx_itemGetName_4E77E0_obj_util`](legacy/globals276.go#L449) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 452 `AsObjectP(p1)`<br>463 `(*nox_object_t)(p1)` |
| [`nox_xxx_abilityRewardServ_4FB9C0_ability`](legacy/globals276.go#L512) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 514 `AsObjectP(p1)`<br>527 `(*nox_object_t)(p1)` |

### `legacy/globals277.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide`](legacy/globals277.go#L585) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 587 `AsObjectP(v3)`<br>605 `(*nox_object_t)(v3)` |

### `legacy/globals278.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_dieArmor_54E170_obj_die`](legacy/globals278.go#L779) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 783 `AsObjectP(p1)`<br>838 `(*nox_object_t)(p1)` |
| [`nox_xxx_dieWeapon_54E370_obj_die`](legacy/globals278.go#L841) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 843 `AsObjectP(p1)`<br>856 `(*nox_object_t)(p1)` |

### `legacy/globals279.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_452770`](legacy/globals279.go#L442) | `a1 *uint32` | `*nox_audio_voice_t`<br>`*audio.Voice` | 443 `(*nox_audio_voice_t)(unsafe.Pointer(a1))`<br>448 `(*audio.Voice)(unsafe.Pointer(voice))` |

### `legacy/globals290.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_417F50`](legacy/globals290.go#L402) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 454 `AsObjectP(intPtr(a1))`<br>459 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a1))))` |

### `legacy/globals291.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_545240`](legacy/globals291.go#L24) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 27 `AsObjectP(p1)`<br>46 `(*nox_object_t)(p1)` |
| [`sub_545340`](legacy/globals291.go#L51) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 53 `AsObjectP(p1)`<br>70 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobActionGuard_546010`](legacy/globals291.go#L75) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 78 `(*nox_object_t)(p1)`<br>80 `AsObjectP(p1)` |
| [`sub_549FA0`](legacy/globals291.go#L319) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 321 `(*nox_object_t)(p1)`<br>322 `AsObjectP(p1)` |
| [`nox_xxx_monsterDeadTroll_54A270`](legacy/globals291.go#L364) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 376 `(*nox_object_t)(p1)`<br>376 `AsObjectP(p1)` |
| [`sub_54A4C0`](legacy/globals291.go#L386) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 388 `(*nox_object_t)(p1)`<br>389 `AsObjectP(p1)` |
| [`nox_xxx_playerCursorScanFn_54AFB0`](legacy/globals291.go#L579) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 588 `AsObjectP(v2)`<br>589 `(*nox_object_t)(v2)` |
| [`nox_xxx_diePolyp_54CB10`](legacy/globals291.go#L677) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 689 `AsObjectP(p1)`<br>695 `(*nox_object_t)(p1)` |
| [`nox_xxx_diePlayer_54D2B0`](legacy/globals291.go#L699) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 703 `AsObjectP(p1)`<br>790 `(*nox_object_t)(p1)` |
| [`nox_xxx_playerUpdateScore_54D980`](legacy/globals291.go#L866) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 870 `AsObjectP(p4)`<br>897 `(*nox_object_t)(p4)` |
| [`nox_xxx_playerUpdateScore_54D980`](legacy/globals291.go#L866) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 877 `AsObjectP(p2)`<br>901 `(*nox_object_t)(p2)` |
| [`nox_xxx_playerUpdateScore_54D980`](legacy/globals291.go#L866) | `a3 int32` | `*server.Object`<br>`*nox_object_t` | 884 `AsObjectP(p3)`<br>960 `(*nox_object_t)(intPtr(a3))` |
| [`nox_xxx_playerHandleKotrDeath_54DC40`](legacy/globals291.go#L986) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 989 `AsObjectP(p1)`<br>1008 `(*nox_object_t)(p1)` |
| [`nox_xxx_playerHandleKotrDeath_54DC40`](legacy/globals291.go#L986) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 997 `AsObjectP(p2)`<br>1012 `(*nox_object_t)(p2)` |
| [`nox_xxx_dieBarrel_54DFA0`](legacy/globals291.go#L1095) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 1106 `AsObjectP(p1)`<br>1108 `(*nox_object_t)(p1)` |
| [`nox_xxx_dieMarker_54E460`](legacy/globals291.go#L1113) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 1115 `(*nox_object_t)(p1)`<br>1125 `AsObjectP(p1)` |
| [`nox_xxx_dieBoulder_54E4B0`](legacy/globals291.go#L1129) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 1131 `(*nox_object_t)(p1)`<br>1132 `AsObjectP(p1)` |
| [`nox_xxx_unitCreatureCopyUC_54F2B0`](legacy/globals291.go#L1238) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 1241 `AsObjectP(p2)`<br>1250 `(*nox_object_t)(p2)` |
| [`nox_xxx_createArrowTrapProjectile_54FA80`](legacy/globals291.go#L1268) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 1270 `AsObjectP(p1)`<br>1276 `(*nox_object_t)(p1)` |
| [`sub_550760`](legacy/globals291.go#L1310) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 1340 `AsObjectP(p1)`<br>1386 `(*nox_object_t)(p1)` |
| [`sub_550A10`](legacy/globals291.go#L1391) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 1422 `AsObjectP(p1)`<br>1468 `(*nox_object_t)(p1)` |

### `legacy/globals294.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_monsterCallDieFn_50A3D0`](legacy/globals294.go#L42) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 44 `AsObjectP(p1)`<br>53 `(*nox_object_t)(p1)` |
| [`sub_50D2E0`](legacy/globals294.go#L125) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 127 `AsObjectP(p1)`<br>145 `(*nox_object_t)(p1)` |
| [`nox_xxx_creatureSetMovePath_50D5A0`](legacy/globals294.go#L244) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 246 `AsObjectP(p1)`<br>284 `(*nox_object_t)(p1)` |

### `legacy/globals295.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netSendComplexObject_518960`](legacy/globals295.go#L468) | `a2 *uint32` | `*server.Object`<br>`*nox_object_t` | 472 `AsObjectP(p4)`<br>490 `(*nox_object_t)(p4)` |
| [`nox_xxx_netSpriteUpdate_518AE0`](legacy/globals295.go#L512) | `a3 *uint32` | `*nox_object_t`<br>`*server.Object` | 514 `(*nox_object_t)(p3)`<br>515 `AsObjectP(p3)` |

### `legacy/globals300.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_sprite_4CA540`](legacy/globals300.go#L377) | `a2 int32` | `*client.Drawable`<br>`*nox_drawable` | 379 `AsDrawableP(v2)`<br>402 `(*nox_drawable)(v2)` |
| [`sub_4CAFF0`](legacy/globals300.go#L428) | `a1 *uint32` | `*progressBarWin300`<br>`*nox_window` | 429 `(*progressBarWin300)(unsafe.Pointer(a1))`<br>436 `(*nox_window)(unsafe.Pointer(a1))` |

### `legacy/globals302.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_466950`](legacy/globals302.go#L54) | `a1 int32` | `*gui.Window`<br>`*nox_window` | 55 `(*gui.Window)(intPtr(a1))`<br>60 `(*nox_window)(intPtr(a1))` |

### `legacy/globals304_a.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`cdecodePartA`](legacy/globals304_a.go#L39) | `data *uint8` | `*pickupReport`<br>`*modifiablePickupReport` | 403 `(*pickupReport)(dp)`<br>419 `(*modifiablePickupReport)(dp)` |

### `legacy/globals305.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_41A590`](legacy/globals305.go#L315) | `a1p unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 324 `AsObjectP(a1p)`<br>441 `(*nox_object_t)(a1p)` |
| [`sub_41AA30`](legacy/globals305.go#L464) | `a1p unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 467 `(*nox_object_t)(v1)`<br>468 `AsObjectP(v1)` |
| [`sub_41AC30`](legacy/globals305.go#L530) | `a1p unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 533 `(*nox_object_t)(v1)`<br>534 `AsObjectP(v1)` |
| [`nox_xxx_guiSpellbook_41B660`](legacy/globals305.go#L841) | `a1p unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 842 `AsObjectP(a1p)`<br>899 `(*nox_object_t)(a1p)` |

### `legacy/globals306.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_guiEnchantment_41B9C0`](legacy/globals306.go#L14) | `a1p unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 15 `AsObjectP(a1p)`<br>57 `(*nox_object_t)(a1p)` |
| [`sub_41BEC0`](legacy/globals306.go#L164) | `a1p unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 165 `AsObjectP(a1p)`<br>202 `(*nox_object_t)(a1p)` |
| [`sub_41C080`](legacy/globals306.go#L220) | `a1p unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 221 `(*nox_object_t)(a1p)`<br>222 `AsObjectP(a1p)` |

### `legacy/globals307.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_425790`](legacy/globals307.go#L26) | `a2 *uint32` | `*rankedListItem`<br>`*nox_list_item_t` | 28 `(*rankedListItem)(unsafe.Pointer(a2))`<br>31 `(*nox_list_item_t)(unsafe.Pointer(a2))` |
| [`sub_4257F0`](legacy/globals307.go#L46) | `a2 *uint32` | `*rankedListItem`<br>`*nox_list_item_t` | 47 `(*rankedListItem)(unsafe.Pointer(a2))`<br>50 `(*nox_list_item_t)(unsafe.Pointer(a2))` |

### `legacy/globals308.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updDrawColorlight_4CE390`](legacy/globals308.go#L14) | `a2 int32` | `*client.Drawable`<br>`*nox_drawable` | 15 `AsDrawableP(intPtr(a2))`<br>33 `(*nox_drawable)(unsafe.Pointer(d))` |

### `legacy/globals310.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_sympathyEffect_4E08E0`](legacy/globals310.go#L625) | `a4 int32` | `*server.Object`<br>`*nox_object_t` | 626 `AsObjectP(intPtr(a4))`<br>631 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a4))))` |

### `legacy/globals311.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_wndListboxProcWithData10_4A2DE0`](legacy/globals311.go#L293) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 295 `(*nox_window)(unsafe.Pointer(p1))`<br>296 `(*gui.Window)(unsafe.Pointer(p1))` |

### `legacy/globals313.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4B6880`](legacy/globals313.go#L838) | `a2 int32` | `*client.Drawable`<br>`*nox_drawable` | 839 `AsDrawableP(intPtr(a2))`<br>863 `(*nox_drawable)(unsafe.Pointer(d))` |

### `legacy/globals314.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_clientOnCursorHover_477050`](legacy/globals314.go#L76) | `arg0 int32` | `*client.Drawable`<br>`*nox_drawable` | 82 `AsDrawableP(intPtr(arg0))`<br>87 `(*nox_drawable)(unsafe.Pointer(v2))` |

### `legacy/globals316.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_487C50`](legacy/globals316.go#L278) | `a2 *uint32` | `*audioQueueNode`<br>`*nox_list_item_t` | 280 `(*audioQueueNode)(unsafe.Pointer(a2))`<br>281 `(*nox_list_item_t)(unsafe.Pointer(a2))` |

### `legacy/globals318.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updatePlayerMonsterBot_4FAB20`](legacy/globals318.go#L250) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 251 `(*server.Object)(unsafe.Pointer(a1))`<br>254 `(*nox_object_t)(unsafe.Pointer(a1))` |
| [`nox_xxx_respawnPlayerBot_4FAC70`](legacy/globals318.go#L275) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 277 `(*nox_object_t)(unsafe.Pointer(p))`<br>278 `(*server.Object)(unsafe.Pointer(a1p))` |

### `legacy/globals327.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_lightningCanAttackCheck_52FF10`](legacy/globals327.go#L272) | `target int32` | `*server.Object`<br>`*nox_object_t` | 278 `AsObjectP(pt)`<br>283 `(*nox_object_t)(pt)` |
| [`nox_xxx_lightningCanAttackCheck_52FF10`](legacy/globals327.go#L272) | `source int32` | `*nox_object_t`<br>`*server.Object` | 300 `(*nox_object_t)(ps)`<br>301 `AsObjectP(ps)` |
| [`nox_xxx_lightningSpellTrapEffect_530020`](legacy/globals327.go#L312) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 317 `AsObjectP(p1)`<br>327 `(*nox_object_t)(p1)` |

### `legacy/globals329.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_531920`](legacy/globals329.go#L366) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 369 `AsObjectP(p1)`<br>379 `(*nox_object_t)(p1)` |
| [`sub_531920`](legacy/globals329.go#L366) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 379 `(*nox_object_t)(p2)`<br>382 `AsObjectP(p2)` |

### `legacy/globals330.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_TODOsomeCallingMeleeAttack_531B40`](legacy/globals330.go#L18) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 20 `AsObjectP(p1)`<br>21 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobActionFightStart_531E20`](legacy/globals330.go#L85) | `a1 uint32` | `*server.Object`<br>`*nox_object_t` | 87 `AsObjectP(p1)`<br>88 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobActionFight_531EC0`](legacy/globals330.go#L98) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 101 `AsObjectP(p1)`<br>106 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobActionMelee1_532130`](legacy/globals330.go#L151) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 154 `AsObjectP(p1)`<br>187 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobActionMeleeAtt_532440`](legacy/globals330.go#L245) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 247 `AsObjectP(p1)`<br>252 `(*nox_object_t)(p1)` |
| [`sub_532540`](legacy/globals330.go#L287) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 290 `AsObjectP(p1)`<br>296 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobActionMissileAtt_532610`](legacy/globals330.go#L313) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 315 `AsObjectP(p1)`<br>316 `(*nox_object_t)(p1)` |

### `legacy/globals331.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_enactUnitOrder_5339A0`](legacy/globals331.go#L38) | `source int32` | `*server.Object`<br>`*nox_object_t` | 61 `AsObjectP(ps)`<br>62 `(*nox_object_t)(ps)` |
| [`nox_xxx_enactUnitOrder_5339A0`](legacy/globals331.go#L38) | `unit int32` | `*server.Object`<br>`*nox_object_t` | 41 `AsObjectP(pu)`<br>62 `(*nox_object_t)(pu)` |
| [`sub_533EB0`](legacy/globals331.go#L150) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 155 `AsObjectP(p1)`<br>189 `(*nox_object_t)(p1)` |
| [`sub_533EB0`](legacy/globals331.go#L150) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 160 `AsObjectP(p2)`<br>189 `(*nox_object_t)(p2)` |

### `legacy/globals332.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_538510`](legacy/globals332.go#L65) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 76 `AsObjectP(p1)`<br>118 `(*nox_object_t)(p1)` |
| [`sub_5386A0`](legacy/globals332.go#L123) | `a3 int32` | `*server.Object`<br>`*nox_object_t` | 129 `AsObjectP(p3)`<br>136 `(*nox_object_t)(p3)` |
| [`sub_5386A0`](legacy/globals332.go#L123) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 136 `(*nox_object_t)(p2)`<br>151 `AsObjectP(p2)` |
| [`nox_xxx_warcryStunMonsters_539B90`](legacy/globals332.go#L186) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 192 `AsObjectP(p1)`<br>193 `(*nox_object_t)(p1)` |
| [`nox_xxx_shootBowCrossbow1_539BD0`](legacy/globals332.go#L199) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 207 `(*nox_object_t)(p1)`<br>221 `AsObjectP(p1)` |
| [`nox_xxx_shootBowCrossbow1_539BD0`](legacy/globals332.go#L199) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 202 `(*nox_object_t)(p2)`<br>203 `AsObjectP(p2)` |
| [`nox_xxx_shootBowCrossbow2_539D80`](legacy/globals332.go#L263) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 265 `AsObjectP(p1)`<br>299 `(*nox_object_t)(p1)` |
| [`nox_xxx_shootBowCrossbow2_539D80`](legacy/globals332.go#L263) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 268 `AsObjectP(unsafe.Pointer(uintptr(uint32(a2))))`<br>318 `(*nox_object_t)(unsafe.Pointer(uintptr(uint32(a2))))` |

### `legacy/globals333.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_equipWeaponNPC_53A030`](legacy/globals333.go#L19) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 23 `AsObjectP(p2)`<br>39 `(*nox_object_t)(p2)` |
| [`nox_xxx_playerDequipWeapon_53A140`](legacy/globals333.go#L62) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 66 `AsObjectP(p1)`<br>74 `(*nox_object_t)(p1)` |
| [`nox_xxx_playerEquipWeapon_53A420`](legacy/globals333.go#L182) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 189 `AsObjectP(p1)`<br>197 `(*nox_object_t)(p1)` |
| [`sub_53A720`](legacy/globals333.go#L283) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 287 `AsObjectP(p1)`<br>292 `(*nox_object_t)(p1)` |
| [`nox_xxx_sendMsgOblivionPickup_53A9C0`](legacy/globals333.go#L365) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 369 `AsObjectP(p1)`<br>369 `(*nox_object_t)(p1)` |

### `legacy/globals334.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spellFlyUpdate_53B940`](legacy/globals334.go#L59) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 62 `AsObjectP(p1)`<br>71 `(*nox_object_t)(p1)` |
| [`nox_xxx_updateAntiSpellProj_53BB00`](legacy/globals334.go#L111) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 115 `AsObjectP(p1)`<br>118 `(*nox_object_t)(p1)` |
| [`sub_53C240`](legacy/globals334.go#L162) | `a1 *float32` | `*server.Object`<br>`*nox_object_t` | 165 `AsObjectP(p1)`<br>221 `(*nox_object_t)(p1)` |
| [`sub_53C240`](legacy/globals334.go#L162) | `arg4 int32` | `*server.Object`<br>`*nox_object_t` | 168 `AsObjectP(p3)`<br>221 `(*nox_object_t)(p3)` |
| [`nox_xxx_updateObelisk_53C580`](legacy/globals334.go#L231) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 235 `AsObjectP(p1)`<br>250 `(*nox_object_t)(p1)` |

### `legacy/globals335.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateBlackPowderBarrel_53C9A0`](legacy/globals335.go#L29) | `a1 *float32` | `*server.Object`<br>`*nox_object_t` | 32 `AsObjectP(p1)`<br>43 `(*nox_object_t)(p1)` |
| [`nox_xxx_updateMeteorShower_53D5A0`](legacy/globals335.go#L70) | `a2 *float32` | `*server.Object`<br>`*nox_object_t` | 73 `AsObjectP(p2)`<br>74 `(*nox_object_t)(p2)` |
| [`nox_xxx_meteorExplode_53D6E0`](legacy/globals335.go#L108) | `a6 int32` | `*server.Object`<br>`*nox_object_t` | 110 `AsObjectP(p6)`<br>114 `(*nox_object_t)(p6)` |
| [`nox_xxx_updateArachnaphobia_53DA60`](legacy/globals335.go#L137) | `a1 *int32` | `*server.Object`<br>`*nox_object_t` | 141 `AsObjectP(p1)`<br>154 `(*nox_object_t)(p1)` |
| [`nox_xxx_updateChakramInMotion_53DCC0`](legacy/globals335.go#L158) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 161 `AsObjectP(p1)`<br>164 `(*nox_object_t)(p1)` |
| [`nox_xxx_updateGameBall_53DF40`](legacy/globals335.go#L207) | `a3 int32` | `*server.Object`<br>`*nox_object_t` | 210 `AsObjectP(p3)`<br>230 `(*nox_object_t)(p3)` |

### `legacy/globals336.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_53E430`](legacy/globals336.go#L40) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 50 `AsObjectP(p1)`<br>82 `(*nox_object_t)(p1)` |
| [`nox_xxx_NPCEquipArmor_53E520`](legacy/globals336.go#L88) | `a2 *uint32` | `*server.Object`<br>`*nox_object_t` | 91 `AsObjectP(p2)`<br>114 `(*nox_object_t)(p2)` |
| [`nox_xxx_playerEquipArmor_53E650`](legacy/globals336.go#L140) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 146 `AsObjectP(p1)`<br>159 `(*nox_object_t)(p1)` |
| [`nox_xxx_pickupArmor_53E7F0`](legacy/globals336.go#L203) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 216 `(*nox_object_t)(p1)`<br>217 `AsObjectP(p1)` |
| [`nox_xxx_pickupArmor_53E7F0`](legacy/globals336.go#L203) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 213 `(*nox_object_t)(p2)`<br>253 `AsObjectP(p2)` |

### `legacy/globals337.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_useLesserFireballStaff_53F290`](legacy/globals337.go#L49) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 62 `(*nox_object_t)(p1)`<br>69 `AsObjectP(p1)` |
| [`nox_xxx_useLesserFireballStaff_53F290`](legacy/globals337.go#L49) | `a2 *uint32` | `*server.Object`<br>`*nox_object_t` | 53 `AsObjectP(p2)`<br>103 `(*nox_object_t)(p2)` |
| [`nox_xxx_wandShot_53F480`](legacy/globals337.go#L110) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 118 `(*nox_object_t)(p1)`<br>124 `AsObjectP(p1)` |
| [`nox_xxx_useWandCastSpell_53F4F0`](legacy/globals337.go#L131) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 141 `(*nox_object_t)(p1)`<br>151 `AsObjectP(p1)` |
| [`nox_xxx_useWandCastSpell_53F4F0`](legacy/globals337.go#L131) | `a2 *uint32` | `*server.Object`<br>`*nox_object_t` | 135 `AsObjectP(p2)`<br>177 `(*nox_object_t)(p2)` |
| [`nox_xxx_useFireWand_53F670`](legacy/globals337.go#L185) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 189 `AsObjectP(p1)`<br>198 `(*nox_object_t)(p1)` |
| [`nox_xxx_castPixies_540440`](legacy/globals337.go#L233) | `a4 int32` | `*server.Object`<br>`*nox_object_t` | 236 `AsObjectP(p4)`<br>278 `(*nox_object_t)(p4)` |
| [`nox_xxx_mobCastInversion_5408D0`](legacy/globals337.go#L283) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 286 `AsObjectP(p1)`<br>290 `(*nox_object_t)(p1)` |
| [`nox_xxx_mobCast_541300`](legacy/globals337.go#L322) | `a2 *uint32` | `*server.Object`<br>`*nox_object_t` | 325 `AsObjectP(p2)`<br>330 `(*nox_object_t)(p2)` |

### `legacy/globals338.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mobActionFlee_544760`](legacy/globals338.go#L91) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 94 `AsObjectP(p1)`<br>97 `(*nox_object_t)(p1)` |

### `legacy/globals339.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4E22A0`](legacy/globals339.go#L16) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 19 `AsObjectP(p1)`<br>34 `(*nox_object_t)(p1)` |
| [`sub_4E23C0`](legacy/globals339.go#L41) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 44 `(*nox_object_t)(p1)`<br>62 `AsObjectP(p1)` |
| [`nox_xxx_damageMonsterGen_4E27D0`](legacy/globals339.go#L100) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 103 `AsObjectP(p1)`<br>121 `(*nox_object_t)(p1)` |
| [`nox_xxx_setUnitBuffFlags_4E48F0`](legacy/globals339.go#L405) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 407 `(*nox_object_t)(p1)`<br>408 `AsObjectP(p1)` |

### `legacy/globals340.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4E5FC0`](legacy/globals340.go#L162) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 164 `AsObjectP(p1)`<br>167 `(*nox_object_t)(p1)` |
| [`nox_xxx_collidePlayer_4E8460`](legacy/globals340.go#L252) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 256 `(*nox_object_t)(p1)`<br>264 `AsObjectP(p1)` |
| [`nox_xxx_collidePlayer_4E8460`](legacy/globals340.go#L252) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 261 `AsObjectP(p2)`<br>326 `(*nox_object_t)(p2)` |
| [`nox_xxx_collideDoor_4E8AC0`](legacy/globals340.go#L333) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 337 `AsObjectP(p2)`<br>350 `(*nox_object_t)(p2)` |

### `legacy/globals341.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideExit_4E9090`](legacy/globals341.go#L28) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 41 `AsObjectP(p1)`<br>126 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideExit_4E9090`](legacy/globals341.go#L28) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 37 `AsObjectP(p2)`<br>52 `(*nox_object_t)(p2)` |
| [`nox_xxx_collideManadrain_4E9490`](legacy/globals341.go#L148) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 153 `AsObjectP(p1)`<br>155 `(*nox_object_t)(p1)` |
| [`nox_xxx_spellFlyCollide_4E9500`](legacy/globals341.go#L161) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 164 `AsObjectP(p1)`<br>195 `(*nox_object_t)(p1)` |
| [`nox_xxx_spellFlyCollide_4E9500`](legacy/globals341.go#L161) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 171 `AsObjectP(p2)`<br>181 `(*nox_object_t)(p2)` |
| [`nox_xxx_collideBomb_4E96F0`](legacy/globals341.go#L239) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 242 `AsObjectP(p1)`<br>245 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideBomb_4E96F0`](legacy/globals341.go#L239) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 245 `AsObjectP(p2)`<br>245 `(*nox_object_t)(p2)` |
| [`nox_xxx_collideBoom_4E9770`](legacy/globals341.go#L254) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 267 `(*nox_object_t)(p1)`<br>273 `AsObjectP(p1)` |
| [`nox_xxx_collideBoom_4E9770`](legacy/globals341.go#L254) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 268 `AsObjectP(p2)`<br>268 `(*nox_object_t)(p2)` |
| [`nox_xxx_fireballCollide_4E9AC0`](legacy/globals341.go#L314) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 317 `AsObjectP(p1)`<br>322 `(*nox_object_t)(p1)` |
| [`nox_xxx_fireballCollide_4E9AC0`](legacy/globals341.go#L314) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 319 `(*nox_object_t)(p2)`<br>320 `AsObjectP(p2)` |
| [`nox_xxx_collideChest_4E9C40`](legacy/globals341.go#L357) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 363 `AsObjectP(p1)`<br>372 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideChest_4E9C40`](legacy/globals341.go#L357) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 360 `AsObjectP(p2)`<br>381 `(*nox_object_t)(p2)` |

### `legacy/globals342.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collidePixie_4EA080`](legacy/globals342.go#L24) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 27 `AsObjectP(p1)`<br>29 `(*nox_object_t)(p1)` |
| [`nox_xxx_collidePixie_4EA080`](legacy/globals342.go#L24) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 29 `(*nox_object_t)(p2)`<br>30 `AsObjectP(p2)` |
| [`nox_xxx_collideWebbing_4EA380`](legacy/globals342.go#L78) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 88 `AsObjectP(p2)`<br>90 `(*nox_object_t)(p2)` |
| [`nox_xxx_pickupFlagCtf_4EA490`](legacy/globals342.go#L126) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 131 `AsObjectP(p1)`<br>138 `(*nox_object_t)(p1)` |
| [`nox_xxx_pickupFlagCtf_4EA490`](legacy/globals342.go#L126) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 129 `AsObjectP(p2)`<br>155 `(*nox_object_t)(p2)` |
| [`sub_4EA800`](legacy/globals342.go#L239) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 274 `AsObjectP(p1)`<br>293 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideChakram_4EAF00`](legacy/globals342.go#L357) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 360 `AsObjectP(p1)`<br>364 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideChakram_4EAF00`](legacy/globals342.go#L357) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 368 `AsObjectP(p2)`<br>414 `(*nox_object_t)(p2)` |
| [`sub_4EB3E0`](legacy/globals342.go#L474) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 476 `AsObjectP(p1)`<br>496 `(*nox_object_t)(p1)` |

### `legacy/globals343.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideArrow_4EB490`](legacy/globals343.go#L22) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 25 `AsObjectP(p1)`<br>43 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideArrow_4EB490`](legacy/globals343.go#L22) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 54 `AsObjectP(p2)`<br>54 `(*nox_object_t)(p2)` |
| [`nox_xxx_collideBearTrap_4EB890`](legacy/globals343.go#L105) | `a1 *int32` | `*nox_object_t`<br>`*server.Object` | 111 `(*nox_object_t)(p1)`<br>118 `AsObjectP(p1)` |
| [`nox_xxx_collidePoisonGasTrap_4EB910`](legacy/globals343.go#L126) | `a1 *int32` | `*nox_object_t`<br>`*server.Object` | 132 `(*nox_object_t)(p1)`<br>141 `AsObjectP(p1)` |
| [`nox_xxx_collideBall_4EBA00`](legacy/globals343.go#L150) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 155 `AsObjectP(p1)`<br>165 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideBall_4EBA00`](legacy/globals343.go#L150) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 157 `AsObjectP(p2)`<br>161 `(*nox_object_t)(p2)` |
| [`nox_xxx_collideHomeBase_4EBB80`](legacy/globals343.go#L213) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 228 `AsObjectP(p1)`<br>248 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideHomeBase_4EBB80`](legacy/globals343.go#L213) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 224 `AsObjectP(p2)`<br>265 `(*nox_object_t)(p2)` |
| [`sub_4EBE40`](legacy/globals343.go#L284) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 288 `AsObjectP(p1)`<br>309 `(*nox_object_t)(p1)` |
| [`sub_4EBE40`](legacy/globals343.go#L284) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 289 `AsObjectP(p2)`<br>312 `(*nox_object_t)(p2)` |
| [`nox_xxx_collideAnkhQuest_4EBF40`](legacy/globals343.go#L320) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 330 `AsObjectP(p1)`<br>380 `(*nox_object_t)(p1)` |
| [`nox_xxx_collideAnkhQuest_4EBF40`](legacy/globals343.go#L320) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 326 `AsObjectP(p2)`<br>353 `(*nox_object_t)(p2)` |

### `legacy/globals344.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_GlyphDrop_4ED500`](legacy/globals344.go#L184) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 194 `AsObjectP(p2)`<br>202 `(*nox_object_t)(p2)` |
| [`nox_xxx_dropTrap_4ED580`](legacy/globals344.go#L206) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 210 `(*nox_object_t)(p1)`<br>210 `AsObjectP(p1)` |
| [`nox_xxx_dropCrown_4ED5E0`](legacy/globals344.go#L220) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 242 `(*nox_object_t)(p1)`<br>248 `AsObjectP(p1)` |
| [`nox_xxx_dropCrown_4ED5E0`](legacy/globals344.go#L220) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 226 `AsObjectP(p2)`<br>242 `(*nox_object_t)(p2)` |
| [`nox_xxx_dropTreasure_4ED710`](legacy/globals344.go#L260) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 263 `(*nox_object_t)(p1)`<br>266 `AsObjectP(p1)` |
| [`nox_xxx_drop_4ED810`](legacy/globals344.go#L293) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 299 `AsObjectP(p1)`<br>314 `(*nox_object_t)(p1)` |
| [`nox_xxx_drop_4ED810`](legacy/globals344.go#L293) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 314 `(*nox_object_t)(p2)`<br>323 `AsObjectP(p2)` |
| [`nox_xxx_invForceDropItem_4ED930`](legacy/globals344.go#L335) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 339 `AsObjectP(p1)`<br>340 `(*nox_object_t)(p1)` |
| [`nox_xxx_dropAllItems_4EDA40`](legacy/globals344.go#L367) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 371 `AsObjectP(p1)`<br>409 `(*nox_object_t)(p1)` |
| [`nox_xxx_dropFood_4EDE50`](legacy/globals344.go#L493) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 499 `(*nox_object_t)(p2)`<br>507 `AsObjectP(p2)` |

### `legacy/globals345.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_chest_4EDF00`](legacy/globals345.go#L14) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 32 `AsObjectP(p1)`<br>133 `(*nox_object_t)(p1)` |
| [`nox_xxx_activatePoison_4EE7E0`](legacy/globals345.go#L205) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 210 `(*nox_object_t)(p1)`<br>211 `AsObjectP(p1)` |
| [`sub_4EF140`](legacy/globals345.go#L422) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 425 `AsObjectP(p1)`<br>430 `(*nox_object_t)(p1)` |
| [`sub_4EF410`](legacy/globals345.go#L446) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 450 `AsObjectP(p1)`<br>464 `(*nox_object_t)(p1)` |

### `legacy/globals346.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_playerMakeDefItems_4EF7D0`](legacy/globals346.go#L13) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 15 `AsObjectP(p3)`<br>16 `(*nox_object_t)(p3)` |
| [`sub_4EFF10`](legacy/globals346.go#L202) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 204 `AsObjectP(p1)`<br>205 `(*nox_object_t)(p1)` |

### `legacy/globals348.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F3400`](legacy/globals348.go#L281) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 285 `AsObjectP(p1)`<br>288 `(*nox_object_t)(p1)` |
| [`sub_4F3400`](legacy/globals348.go#L281) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 284 `AsObjectP(p2)`<br>288 `(*nox_object_t)(p2)` |
| [`nox_xxx_pickupTreasure_4F3580`](legacy/globals348.go#L308) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 311 `(*nox_object_t)(p1)`<br>314 `AsObjectP(p1)` |

### `legacy/globals351.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_server_handler_PlayerDamage_4E17B0`](legacy/globals351.go#L11) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 13 `AsObjectP(v5)`<br>18 `(*nox_object_t)(v5)` |
| [`nox_server_handler_PlayerDamage_4E17B0`](legacy/globals351.go#L11) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 26 `(*nox_object_t)(intPtr(a2))`<br>133 `AsObjectP(intPtr(a2))` |

### `legacy/globals364.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_528610`](legacy/globals364.go#L39) | `unit int32` | `*server.Object`<br>`*nox_object_t` | 41 `AsObjectP(p)`<br>50 `(*nox_object_t)(p)` |
| [`nox_xxx_monsterUpdateSeenEnemies_5286D0`](legacy/globals364.go#L59) | `candidate int32` | `*server.Object`<br>`*nox_object_t` | 61 `AsObjectP(t)`<br>65 `(*nox_object_t)(t)` |
| [`nox_xxx_monsterUpdateSeenEnemies_5286D0`](legacy/globals364.go#L59) | `unit int32` | `*server.Object`<br>`*nox_object_t` | 64 `AsObjectP(p)`<br>65 `(*nox_object_t)(p)` |
| [`nox_xxx_monsterVisionSeeEnemy_5287B0`](legacy/globals364.go#L82) | `unit int32` | `*server.Object`<br>`*nox_object_t` | 84 `AsObjectP(p)`<br>103 `(*nox_object_t)(p)` |
| [`nox_xxx_monsterCmdSend_528BD0`](legacy/globals364.go#L214) | `unit int32` | `*nox_object_t`<br>`*server.Object` | 221 `(*nox_object_t)(p)`<br>222 `AsObjectP(p)` |

### `legacy/globals365.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_monsterOnSpawnSpellcaster_529BC0`](legacy/globals365.go#L10) | `unit int32` | `*server.Object`<br>`*nox_object_t` | 15 `AsObjectP(p)`<br>44 `(*nox_object_t)(p)` |

### `legacy/globals367.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_castBurn_52C3E0`](legacy/globals367.go#L129) | `source int32` | `*server.Object`<br>`*nox_object_t` | 136 `AsObjectP(p)`<br>153 `(*nox_object_t)(p)` |
| [`(radialPush).apply`](legacy/globals367.go#L247) | `unit int32` | `*nox_object_t`<br>`*server.Object` | 252 `(*nox_object_t)(p)`<br>271 `AsObjectP(p)` |

### `legacy/globals368.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_castFireball_52C790`](legacy/globals368.go#L13) | `source int32` | `*server.Object`<br>`*nox_object_t` | 20 `AsObjectP(p)`<br>24 `(*nox_object_t)(p)` |
| [`placeTeleportMarker`](legacy/globals368.go#L52) | `caster int32` | `*server.Object`<br>`*nox_object_t` | 55 `AsObjectP(p)`<br>91 `(*nox_object_t)(p)` |
| [`nox_xxx_castLock_52CE90`](legacy/globals368.go#L118) | `caster int32` | `*nox_object_t`<br>`*server.Object` | 119 `(*nox_object_t)(intPtr(caster))`<br>137 `AsObjectP(intPtr(caster))` |

### `legacy/globals369.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`spellDestination`](legacy/globals369.go#L34) | `source int32` | `*nox_object_t`<br>`*server.Object` | 41 `(*nox_object_t)(p)`<br>42 `AsObjectP(p)` |
| [`nox_xxx_equakeDamage_52DEC0`](legacy/globals369.go#L252) | `target int32` | `*server.Object`<br>`*nox_object_t` | 259 `AsObjectP(p)`<br>262 `(*nox_object_t)(p)` |

### `legacy/globals370.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_52E450`](legacy/globals370.go#L64) | `caster int32` | `*server.Object`<br>`*nox_object_t` | 66 `AsObjectP(src)`<br>109 `(*nox_object_t)(src)` |
| [`sub_52E450`](legacy/globals370.go#L64) | `target int32` | `*server.Object`<br>`*nox_object_t` | 71 `AsObjectP(dst)`<br>84 `(*nox_object_t)(dst)` |
| [`sub_52E660`](legacy/globals370.go#L113) | `candidate int32` | `*server.Object`<br>`*nox_object_t` | 115 `AsObjectP(p)`<br>118 `(*nox_object_t)(p)` |

### `legacy/globals371.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spellEnergyBoltSetTarget_52EC60`](legacy/globals371.go#L30) | `target int32` | `*server.Object`<br>`*nox_object_t` | 32 `AsObjectP(dst)`<br>37 `(*nox_object_t)(dst)` |

### `legacy/globals373.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_unitShieldReduceDamage_52F710`](legacy/globals373.go#L146) | `id int32` | `*nox_object_t`<br>`*server.Object` | 151 `(*nox_object_t)(dst)`<br>166 `AsObjectP(dst)` |

### `legacy/native_views.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`currentMonsterAction`](legacy/native_views.go#L33) | `p unsafe.Pointer` | `*server.MonsterUpdateData`<br>`*server.AIStackItem` | 34 `asMonsterUpdate(p)`<br>36 `(*server.AIStackItem)(p)` |

### `legacy/tier2b.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_monsterCanCast2_5455B0`](legacy/tier2b.go#L27) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 28 `AsObjectP(intPtr(a1))`<br>29 `(*nox_object_t)(intPtr(a1))` |
| [`nox_xxx_createFnObelisk_54CA10`](legacy/tier2b.go#L62) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 63 `AsObjectP(intPtr(a1))`<br>65 `(*nox_object_t)(intPtr(a1))` |

## Production with function-local types

At least one layout is declared inside the function. Reusing it in a signature requires moving the definition or finding an equivalent package type.

### `legacy/game1_1.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_418830`](legacy/game1_1.go#L12) | `a1 int32` | `*teamSlotRec` | 18 `(*teamSlotRec)(intPtr(a1))` |

### `legacy/game2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_450960`](legacy/game2.go#L14) | `a1 unsafe.Pointer` | `*sortKey12Game2` | 20 `(*sortKey12Game2)(a1)` |
| [`sub_450960`](legacy/game2.go#L14) | `a2 unsafe.Pointer` | `*sortKey12Game2` | 20 `(*sortKey12Game2)(a2)` |

### `legacy/game2_2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spriteChangeLightColor_484BE0`](legacy/game2_2.go#L54) | `a1 *uint32` | `*spriteLightColorGame22` | 60 `(*spriteLightColorGame22)(unsafe.Pointer(a1))` |

### `legacy/game3.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_413F60`](legacy/game3.go#L107) | `a1 unsafe.Pointer` | `*sortKey80Game3` | 113 `(*sortKey80Game3)(a1)` |
| [`sub_413F60`](legacy/game3.go#L107) | `a2 unsafe.Pointer` | `*sortKey80Game3` | 113 `(*sortKey80Game3)(a2)` |

### `legacy/game3_1.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4BC720`](legacy/game3_1.go#L8) | `a1 int32` | `*monsterGenRec` | 21 `(*monsterGenRec)(intPtr(a1))` |
| [`sub_4BDC00`](legacy/game3_1.go#L101) | `a1 int32` | `*voiceRangeRec` | 106 `(*voiceRangeRec)(intPtr(a1))` |
| [`sub_4C18E0`](legacy/game3_1.go#L150) | `a2 *uint32` | `*shopItemSlot` | 155 `(*shopItemSlot)(unsafe.Pointer(a2))` |
| [`sub_4C3210`](legacy/game3_1.go#L172) | `a1 int32` | `*slotClearRec` | 177 `(*slotClearRec)(intPtr(a1))` |
| [`sub_4CAF80`](legacy/game3_1.go#L181) | `a1 int32` | `*sliderRec` | 187 `(*sliderRec)(intPtr(a1))` |

### `legacy/game3_2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4CE340`](legacy/game3_2.go#L29) | `a2 int32` | `*accRec` | 36 `(*accRec)(intPtr(a2))` |
| [`nox_xxx_netNewPlayerMakePacket_4DDA90`](legacy/game3_2.go#L253) | `buf *uint8` | `*newPlayerPacket` | 268 `(*newPlayerPacket)(unsafe.Pointer(buf))` |

### `legacy/game4.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_5049E0`](legacy/game4.go#L161) | `a1 int32` | `*nextLink4Game4` | 169 `(*nextLink4Game4)(intPtr(a1))` |

### `legacy/game4_1.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_509FF0`](legacy/game4_1.go#L8) | `a1 int32` | `*objSlotGame41` | 12 `(*objSlotGame41)(intPtr(a1))` |

### `legacy/game5_2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_server_getNextMapGroup_57C090`](legacy/game5_2.go#L123) | `a1 int32` | `*mapGroupNextGame52` | 131 `(*mapGroupNextGame52)(intPtr(a1))` |

### `legacy/globals2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_437320`](legacy/globals2.go#L81) | `a1 int32` | `*wndColorEntry2` | 98 `(*wndColorEntry2)(intPtr(a1))` |

### `legacy/globals6.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4C5020`](legacy/globals6.go#L62) | `a1 int32` | `*pairPkt6` | 72 `(*pairPkt6)(intPtr(a1))` |
| [`sub_548830`](legacy/globals6.go#L173) | `a1 int32` | `*doorListNode6` | 180 `(*doorListNode6)(intPtr(a1))` |

### `legacy/globals7.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4C1BC0`](legacy/globals7.go#L14) | `a1 int32` | `*pkt4C1BC0` | 22 `(*pkt4C1BC0)(intPtr(a1))` |

### `legacy/globals10.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_47FCE0`](legacy/globals10.go#L170) | `a1 *uint32` | `*drawQuadSrc` | 184 `(*drawQuadSrc)(unsafe.Pointer(a1))` |

### `legacy/globals11.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4623E0`](legacy/globals11.go#L64) | `a1 *uint32` | `*client.Drawable`<br>`*drawableLinks11` | 69 `AsDrawableP(p)`<br>92 `(*drawableLinks11)(p)` |

### `legacy/globals14.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4289D0`](legacy/globals14.go#L62) | `a1 *unsafe.Pointer` | `*scoreReportBufs14` | 69 `(*scoreReportBufs14)(unsafe.Pointer(a1))` |

### `legacy/globals68.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_52F1D0`](legacy/globals68.go#L14) | `a1 int32` | `*trapSpell` | 31 `(*trapSpell)(intPtr(a1))` |

### `legacy/globals146.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_536580`](legacy/globals146.go#L38) | `a2 int32` | `*intTriple` | 43 `(*intTriple)(intPtr(a2))` |
| [`sub_536B40`](legacy/globals146.go#L82) | `a2 int32` | `*nameSound` | 89 `(*nameSound)(intPtr(a2))` |
| [`sub_5364E0`](legacy/globals146.go#L108) | `a2 int32` | `*wordData` | 116 `(*wordData)(intPtr(a2))` |

### `legacy/globals206.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_452410`](legacy/globals206.go#L14) | `a1 int32` | `*soundWithVoice` | 25 `(*soundWithVoice)(intPtr(a1))` |

### `legacy/globals226.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_452490`](legacy/globals226.go#L82) | `a1 *uint32` | `*soundWithVoice` | 97 `(*soundWithVoice)(unsafe.Pointer(a1))` |

### `legacy/globals230.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_wndScrollBoxButtonCreate_4B5640`](legacy/globals230.go#L44) | `a3 int32` | `*gui.WindowData`<br>`*winDataRaw230` | 54 `asWindowDataP(src)`<br>73 `(*winDataRaw230)(src)` |

### `legacy/globals232.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_536550`](legacy/globals232.go#L148) | `a2 *uint32` | `*pushUpdateData232` | 156 `(*pushUpdateData232)(unsafe.Pointer(a2))` |

### `legacy/globals237.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_drawHealthManaBar_471C00`](legacy/globals237.go#L13) | `a1 int32` | `*barWin237` | 24 `(*barWin237)(intPtr(a1))` |

### `legacy/globals245.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_44C7B0`](legacy/globals245.go#L50) | `a1 int32` | `*table245` | 65 `(*table245)(intPtr(a1))` |

### `legacy/globals246.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4CB1A0`](legacy/globals246.go#L30) | `a1 *uint32` | `*nox_window`<br>`*progressWin246` | 45 `(*nox_window)(p)`<br>47 `(*progressWin246)(p)` |

### `legacy/globals254.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_loadVectorAnimated_44BC50`](legacy/globals254.go#L231) | `a1 int32` | `*animVectorRaw254` | 241 `(*animVectorRaw254)(intPtr(a1))` |

### `legacy/globals255.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_460A10`](legacy/globals255.go#L12) | `a1 int32` | `*spellRow255` | 34 `(*spellRow255)(intPtr(a1))` |

### `legacy/globals258.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4B8E10`](legacy/globals258.go#L41) | `a1 *uint32` | `*equipRow258` | 47 `(*equipRow258)(unsafe.Pointer(a1))` |
| [`sub_466F50`](legacy/globals258.go#L88) | `a2 *int32` | `*identDrawData` | 113 `(*identDrawData)(unsafe.Pointer(a2))` |

### `legacy/globals264.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_server_scriptExecuteFnForEachGroupObj_502670`](legacy/globals264.go#L95) | `groupPtr *uint8` | `*scriptGroup` | 108 `(*scriptGroup)(unsafe.Pointer(groupPtr))` |

### `legacy/globals270.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_54E850`](legacy/globals270.go#L674) | `a2 int32` | `*rayTargetScan` | 683 `(*rayTargetScan)(intPtr(a2))` |

### `legacy/globals276.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4952E0`](legacy/globals276.go#L152) | `a1 *uint16` | `*deathMsgPkt276` | 170 `(*deathMsgPkt276)(unsafe.Pointer(a1))` |

### `legacy/globals277.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_49B4B0`](legacy/globals277.go#L838) | `a1 *uint16` | `*gameOverStats277` | 845 `(*gameOverStats277)(unsafe.Pointer(a1))` |

### `legacy/globals299.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netP2PStartTrade_4C1320`](legacy/globals299.go#L257) | `a1 int32` | `*tradeStartPacket` | 269 `(*tradeStartPacket)(intPtr(a1))` |

### `legacy/globals313.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netHandleSummonPacket_4B7C40`](legacy/globals313.go#L963) | `a2 *uint16` | `*summonPos313` | 967 `(*summonPos313)(unsafe.Pointer(a2))` |

### `legacy/tier2a.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_487C30`](legacy/tier2a.go#L114) | `a1 *uint32` | `*audioQueueInit` | 122 `(*audioQueueInit)(unsafe.Pointer(a1))` |
| [`sub_487D30`](legacy/tier2a.go#L130) | `a1 *uint32` | `*audioQueueNodeInit` | 138 `(*audioQueueNodeInit)(p)` |

## Conversion helpers

These functions explicitly provide conversions. Keep them separate from the count of straightforward wrapper changes.

### `legacy/draw.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`asViewportP`](legacy/draw.go#L24) | `p unsafe.Pointer` | `*noxrender.Viewport` | 25 `(*noxrender.Viewport)(p)` |

### `legacy/drawable.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`AsDrawableP`](legacy/drawable.go#L16) | `p unsafe.Pointer` | `*client.Drawable` | 17 `(*client.Drawable)(p)` |

### `legacy/gui.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`asWindowDataP`](legacy/gui.go#L27) | `data unsafe.Pointer` | `*gui.WindowData` | 28 `(*gui.WindowData)(data)` |

### `legacy/gui_window.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`AsWindowP`](legacy/gui_window.go#L14) | `win unsafe.Pointer` | `*gui.Window` | 15 `(*gui.Window)(win)` |

### `legacy/memfile.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`asMemfileP`](legacy/memfile.go#L15) | `p unsafe.Pointer` | `*binfile.MemFile` | 16 `(*binfile.MemFile)(p)` |

### `legacy/native_views.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`asPlayerUpdate`](legacy/native_views.go#L10) | `p unsafe.Pointer` | `*server.PlayerUpdateData` | 10 `(*server.PlayerUpdateData)(p)` |
| [`asMonsterUpdate`](legacy/native_views.go#L11) | `p unsafe.Pointer` | `*server.MonsterUpdateData` | 12 `(*server.MonsterUpdateData)(p)` |
| [`asWaypoint`](legacy/native_views.go#L14) | `p unsafe.Pointer` | `*server.Waypoint` | 14 `(*server.Waypoint)(p)` |
| [`asDurSpell`](legacy/native_views.go#L15) | `p unsafe.Pointer` | `*server.DurSpell` | 15 `(*server.DurSpell)(p)` |
| [`asMonsterDef`](legacy/native_views.go#L29) | `p unsafe.Pointer` | `*server.MonsterDef` | 29 `(*server.MonsterDef)(p)` |

### `legacy/object.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`AsObjectP`](legacy/object.go#L36) | `p unsafe.Pointer` | `*server.Object` | 37 `(*server.Object)(p)` |
| [`AsPointf`](legacy/object.go#L158) | `p unsafe.Pointer` | `*float2` | 159 `(*float2)(p)` |
| [`AsPoint`](legacy/object.go#L165) | `p unsafe.Pointer` | `*nox_point` | 166 `(*nox_point)(p)` |

### `legacy/player.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`AsPlayerP`](legacy/player.go#L28) | `p unsafe.Pointer` | `*server.Player` | 29 `(*server.Player)(p)` |

### `legacy/teams.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`asTeamP`](legacy/teams.go#L18) | `p unsafe.Pointer` | `*server.Team` | 22 `(*server.Team)(p)` |

### `legacy/video_bag.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`AsImageRefP`](legacy/video_bag.go#L41) | `p unsafe.Pointer` | `*ImageRef` | 42 `(*ImageRef)(p)` |

### `legacy/wall.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`asWallP`](legacy/wall.go#L25) | `p unsafe.Pointer` | `*server.Wall` | 26 `(*server.Wall)(p)` |

## Production forwarding

These parameters reach a typed use through another function.

### `legacy/audio_ail.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Sub_486640`](legacy/audio_ail.go#L233) | `a1 unsafe.Pointer` | `*interp.TimerGroup` | 234 `sub_486640 #1` |
| [`Sub_451850`](legacy/audio_ail.go#L263) | `a1 unsafe.Pointer` | `*nox_audio_channel_t` | 264 `sub_451850 #1` |
| [`Sub_486FA0`](legacy/audio_ail.go#L267) | `a1 int` | `*audioDriverDef` | 268 `sub_486FA0 #1` |
| [`Sub_487790`](legacy/audio_ail.go#L283) | `a1 unsafe.Pointer` | `*nox_audio_channel_t` | 284 `sub_487790 #1` |

### `legacy/client_draw.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Sub_476080`](legacy/client_draw.go#L85) | `a1 unsafe.Pointer` | `*server.Wall` | 86 `sub_476080 #1` |

### `legacy/cshims.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_go_window_call_94_277`](legacy/cshims.go#L78) | `w int32` | `*nox_window` | 79 `nox_window_call_field_94_int #1` |
| [`nox_go_window_call_94_278`](legacy/cshims.go#L81) | `w int32` | `*nox_window` | 82 `nox_window_call_field_94_int #1` |
| [`nox_go_window_call_94_279`](legacy/cshims.go#L84) | `w int32` | `*nox_window` | 85 `nox_window_call_field_94_int #1` |
| [`nox_go_window_call_94_280`](legacy/cshims.go#L87) | `w int32` | `*nox_window` | 88 `nox_window_call_field_94_int #1` |
| [`nox_go_window_call_94_281`](legacy/cshims.go#L90) | `w int32` | `*nox_window` | 91 `nox_window_call_field_94_int #1` |
| [`nox_go_window_call_94_282`](legacy/cshims.go#L93) | `w int32` | `*nox_window` | 94 `nox_window_call_field_94_int #1` |
| [`nox_go_window_call_94_283`](legacy/cshims.go#L96) | `w int32` | `*nox_window` | 97 `nox_window_call_field_94_int #1` |
| [`nox_go_window_call_94_284`](legacy/cshims.go#L99) | `w int32` | `*nox_window` | 100 `nox_window_call_field_94_int #1` |
| [`nox_go_window_call_94_285`](legacy/cshims.go#L102) | `w int32` | `*nox_window` | 103 `nox_window_call_field_94_int #1` |
| [`c297_call94`](legacy/cshims.go#L105) | `win uint32` | `*nox_window` | 106 `nox_window_call_field_94_int #1` |
| [`c298_call94`](legacy/cshims.go#L111) | `win unsafe.Pointer` | `*nox_window` | 112 `nox_window_call_field_94_ptr #1` |
| [`c299_call94`](legacy/cshims.go#L114) | `win unsafe.Pointer` | `*nox_window` | 115 `nox_window_call_field_94_ptr #1` |
| [`c300_call94`](legacy/cshims.go#L117) | `win unsafe.Pointer` | `*nox_window` | 118 `nox_window_call_field_94_ptr #1` |
| [`c301_call94`](legacy/cshims.go#L120) | `win unsafe.Pointer` | `*nox_window` | 121 `nox_window_call_field_94_ptr #1` |
| [`g302_wnd_call_94`](legacy/cshims.go#L123) | `win int32` | `*nox_window` | 124 `nox_window_call_field_94_int #1` |
| [`g308_wnd_call94`](legacy/cshims.go#L126) | `wnd int32` | `*nox_window` | 126 `nox_window_call_field_94_int #1` |
| [`g311_wnd_call94`](legacy/cshims.go#L127) | `wnd int32` | `*nox_window` | 127 `nox_window_call_field_94_int #1` |
| [`g312_wnd_call94`](legacy/cshims.go#L128) | `w int32` | `*nox_window` | 129 `nox_window_call_field_94_int #1` |
| [`g313_wnd_call94`](legacy/cshims.go#L131) | `w int32` | `*nox_window` | 132 `nox_window_call_field_94_int #1` |
| [`g314_wnd_call94`](legacy/cshims.go#L134) | `w int32` | `*nox_window` | 135 `nox_window_call_field_94_int #1` |
| [`g316_wnd_call94`](legacy/cshims.go#L137) | `w int32` | `*nox_window` | 138 `nox_window_call_field_94_int #1` |
| [`c299_call_draw_300`](legacy/cshims.go#L226) | `dr uint32` | `*nox_drawable` | 227 `nox_go_call_dr300_286 #2` |
| [`c301_call_draw_300`](legacy/cshims.go#L229) | `dr uint32` | `*nox_drawable` | 230 `nox_go_call_dr300_286 #2` |
| [`g314_draw_dr300`](legacy/cshims.go#L232) | `dr uint32` | `*nox_drawable` | 233 `nox_go_call_dr300_286 #2` |
| [`nox_go_qb_init_war_286`](legacy/cshims.go#L246) | `a1 int32` | `*quickBar` | 247 `nox_xxx_quickBarInitWindow_4601F0 #1` |
| [`nox_go_qb_init_fn_286`](legacy/cshims.go#L249) | `a1 int32` | `*quickBar` | 250 `nox_xxx_quickBarInitWindow_4601F0 #1` |
| [`g313_call_fn372`](legacy/cshims.go#L418) | `win uint32` | `*nox_window` | 418 `g312_call_fn372 #1` |
| [`g329_call_damage`](legacy/cshims.go#L489) | `target uint32` | `*nox_object_t` | 490 `g327_call_damage #1` |

### `legacy/ctrlevent.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Sub_4C01C0`](legacy/ctrlevent.go#L74) | `a3 unsafe.Pointer` | `*nox_window` | 75 `sub_4C01C0 #3` |

### `legacy/draw.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Sub_435120`](legacy/draw.go#L432) | `a1 unsafe.Pointer` | `*paletteRGBXGame12` | 433 `sub_435120 #1` |
| [`Sub_435120`](legacy/draw.go#L432) | `a2 unsafe.Pointer` | `*paletteRGBGame12` | 433 `sub_435120 #2` |
| [`Sub_435150`](legacy/draw.go#L438) | `a1 unsafe.Pointer` | `*paletteRGBGame12` | 439 `sub_435150 #1` |
| [`Sub_435150`](legacy/draw.go#L438) | `a2 unsafe.Pointer` | `*paletteRGBXGame12` | 439 `sub_435150 #2` |

### `legacy/drawable.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Sub_4523D0`](legacy/drawable.go#L175) | `p unsafe.Pointer` | `*soundInstance` | 176 `sub_4523D0 #1` |
| [`Nox_xxx_draw_44C650_free_kind`](legacy/drawable.go#L190) | `ptr unsafe.Pointer` | `*table245` | 191 `nox_xxx_draw_44C650_free_kind #1` |

### `legacy/game.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Sub_57A1E0`](legacy/game.go#L588) | `a3 unsafe.Pointer` | `*nox_list_item_t` | 589 `sub_57A1E0 #3` |
| [`Sub_57AAA0`](legacy/game.go#L591) | `a3 unsafe.Pointer` | `*nox_list_item_t` | 592 `sub_57AAA0 #3` |

### `legacy/game1_1.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`bitRead`](legacy/game1_1.go#L112) | `st unsafe.Pointer` | `*bitStream` | 113 `bitStreamNext #1` |
| [`bitWrite`](legacy/game1_1.go#L118) | `st unsafe.Pointer` | `*bitStream` | 119 `bitStreamNext #1` |
| [`sub_4254A0`](legacy/game1_1.go#L125) | `a1 int32` | `*bitStream` | 126 `bitReaderInit #1` |
| [`sub_425500`](legacy/game1_1.go#L133) | `a1 int32` | `*bitStream` | 134 `bitWriterInit #1` |
| [`sub_425520`](legacy/game1_1.go#L138) | `a1 int32` | `*bitStream` | 139 `bitWrite #1` |

### `legacy/game2_2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4794D0`](legacy/game2_2.go#L30) | `a1 int32` | `*shopGridSlot281` | 32 `sub_4C1710 #1` |

### `legacy/game3.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`getPlayerClassFromObjPtr`](legacy/game3.go#L79) | `a1 int32` | `*server.Object` | 80 `unitPlayerInfo #1` |

### `legacy/game3_2.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4D6130`](legacy/game3_2.go#L170) | `a1 int32` | `*server.Object` | 174 `playerStat #1` |
| [`sub_4D6170`](legacy/game3_2.go#L177) | `a1 int32` | `*server.Object` | 181 `playerStat #1` |
| [`sub_4D61B0`](legacy/game3_2.go#L184) | `a1 int32` | `*server.Object` | 186 `playerStat #1` |
| [`sub_4D61F0`](legacy/game3_2.go#L190) | `a1 int32` | `*server.Object` | 194 `playerStat #1` |

### `legacy/game4.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_playerGetGold_4FA6B0`](legacy/game4.go#L67) | `a1 int32` | `*server.Object` | 68 `unitPlayerInfo #1` |

### `legacy/game4_1.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mobActionGet_50A020`](legacy/game4_1.go#L23) | `a1 int32` | `*server.Object` | 24 `monsterAction #1` |
| [`sub_511CB0`](legacy/game4_1.go#L38) | `a1 *uint32` | `*legacyChain` | 40 `sub_4ECDE0 #1` |
| [`sub_511CB0`](legacy/game4_1.go#L38) | `a2 int32` | `*legacyLink` | 40 `sub_4ECDE0 #2` |
| [`sub_511CE0`](legacy/game4_1.go#L43) | `a1 *uint32` | `*legacyChain` | 45 `sub_4ECE10 #1` |
| [`sub_511CE0`](legacy/game4_1.go#L43) | `a2 int32` | `*legacyLink` | 45 `sub_4ECE10 #2` |

### `legacy/game4_3.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_534340`](legacy/game4_3.go#L71) | `a1 int32` | `*server.Object` | 72 `monsterAction #1` |
| [`sub_5408A0`](legacy/game4_3.go#L175) | `a1 int32` | `*server.Object` | 176 `monsterAction #1` |

### `legacy/gameex.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`PlayerInfoStructParser_0`](legacy/gameex.go#L15) | `a1 unsafe.Pointer` | `*playerInfoLookup280` | 16 `playerInfoStructParser_0 #1` |
| [`PlayerInfoStructParser_1`](legacy/gameex.go#L18) | `a1 unsafe.Pointer` | `*playerInfoLookup280` | 19 `playerInfoStructParser_1 #1` |

### `legacy/globals5.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4876A0`](legacy/globals5.go#L102) | `a1 **uint32` | `*listNode` | 106 `nox_common_list_remove_425920 #1` |

### `legacy/globals9.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_479BE0`](legacy/globals9.go#L104) | `a1 *uint32` | `*nox_window` | 107 `nox_xxx_wndPointInWnd_46AAB0 #1` |

### `legacy/globals20.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_ItemIsDroppable_53EBF0`](legacy/globals20.go#L54) | `a1 int32` | `*server.Object` | 58 `droppableItem #1` |
| [`sub_53EC80`](legacy/globals20.go#L61) | `a1 int32` | `*server.Object` | 65 `droppableItem #1` |

### `legacy/globals22.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`showModalOrHide`](legacy/globals22.go#L87) | `win uint32` | `*gui.Window`<br>`*nox_window` | 88 `nox_xxx_wndGetFlags_46ADA0 #1`<br>89 `winAt #1` |

### `legacy/globals27.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`addVote`](legacy/globals27.go#L135) | `unit int32` | `*server.Object` | 141 `sub_506A20 #2` |
| [`sub_506B00`](legacy/globals27.go#L157) | `a2 int32` | `*server.Object` | 163 `voterInfo #1` |
| [`sub_506D00`](legacy/globals27.go#L206) | `a1 int32` | `*server.Object` | 207 `unvotePlayer #2` |
| [`sub_506E50`](legacy/globals27.go#L210) | `a1 int32` | `*server.Object` | 211 `unvotePlayer #2` |
| [`sub_506B80`](legacy/globals27.go#L214) | `a2 int32` | `*server.Object` | 226 `voterInfo #1` |

### `legacy/globals28.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`unitPlayer`](legacy/globals28.go#L30) | `unit unsafe.Pointer` | `*server.Object` | 31 `unitPlayerInfo #1` |
| [`nox_xxx_netReportObjectPoison_4D7F40`](legacy/globals28.go#L70) | `a1 int32` | `*server.Object` | 72 `unitPlayer #1` |
| [`nox_xxx_netReportObjectPoison_4D7F40`](legacy/globals28.go#L70) | `a2 *uint32` | `*nox_object_t` | 71 `unitCode #1` |
| [`nox_xxx_netSendDMTeamWinner_4D8BF0`](legacy/globals28.go#L210) | `a1 int32` | `*server.Team` | 211 `teamOf #1` |
| [`nox_xxx_netFlagWinner_4D8C40_4D8C80`](legacy/globals28.go#L218) | `a1 int32` | `*server.Team` | 219 `teamOf #1` |

### `legacy/globals29.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netSendUnMonitorCrea_4D92A0`](legacy/globals29.go#L33) | `a2 *uint32` | `*nox_object_t` | 34 `unitCode #1` |
| [`nox_xxx_netReportStatsSpeed_4D9360`](legacy/globals29.go#L37) | `a2 *uint32` | `*nox_object_t` | 38 `unitCode #1` |
| [`nox_xxx_netSendSecondaryWeapon_4D9670`](legacy/globals29.go#L85) | `a2 *uint32` | `*nox_object_t` | 86 `unitCode #1` |
| [`nox_xxx_netMsgLastQuiver_4D96B0`](legacy/globals29.go#L89) | `a2 *uint32` | `*nox_object_t` | 90 `unitCode #1` |
| [`nox_xxx_netFriendAddRemove_4D97A0`](legacy/globals29.go#L97) | `a2 *uint32` | `*nox_object_t` | 102 `unitCode #1` |

### `legacy/globals30.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netSendRewardNotify_4FAD50`](legacy/globals30.go#L33) | `a1 int32` | `*server.Object` | 37 `unitPlayerOf #1` |
| [`sub_4FADD0`](legacy/globals30.go#L55) | `a1 int32` | `*server.Object` | 59 `unitPlayerOf #1` |
| [`nox_xxx_netObjectOutOfSight_528A60`](legacy/globals30.go#L78) | `a2 *uint32` | `*nox_object_t` | 79 `unitCode #1` |
| [`nox_xxx_netObjectInShadows_528A90`](legacy/globals30.go#L82) | `a2 *uint32` | `*nox_object_t` | 83 `unitCode #1` |
| [`nox_xxx_netAbilityReport_4D8060`](legacy/globals30.go#L98) | `a1 int32` | `*server.Object` | 99 `unitPlayerOf #1` |
| [`nox_xxx_netReportGuideAward_4D8000`](legacy/globals30.go#L107) | `a1 int32` | `*server.Object` | 108 `unitPlayerOf #1` |
| [`nox_xxx_netSendSpellAward_4D7F90`](legacy/globals30.go#L115) | `a1 int32` | `*server.Object` | 116 `unitPlayerOf #1` |

### `legacy/globals36.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netReportEquip_4D8540`](legacy/globals36.go#L62) | `a2 *uint32` | `*nox_object_t`<br>`*server.Object` | 63 `unitCode #1`<br>67 `sub_4D82F0 #2` |
| [`nox_xxx_netReportMana_4D8930`](legacy/globals36.go#L119) | `a2 int32` | `*server.Object` | 120 `manaMsg #2` |
| [`nox_xxx_netReportTotalMana_4D88C0`](legacy/globals36.go#L123) | `a2 int32` | `*server.Object` | 124 `manaMsg #2` |

### `legacy/globals39.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4EF6F0`](legacy/globals39.go#L34) | `a1 int32` | `*server.Object` | 38 `nox_xxx_inventoryGetFirst_4E7980 #1` |
| [`nox_xxx_unitIsCrown_4E7BE0`](legacy/globals39.go#L56) | `a1 int32` | `*server.Object` | 57 `hasChild #1` |
| [`nox_xxx_unitIsGameball_4E7C30`](legacy/globals39.go#L60) | `a1 int32` | `*server.Object` | 61 `hasChild #1` |

### `legacy/globals47.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_unitIsMimic_534840`](legacy/globals47.go#L17) | `a1 int32` | `*server.Object` | 18 `typeOf #1` |
| [`nox_xxx_unitIsPlant_534A10`](legacy/globals47.go#L21) | `a1 int32` | `*server.Object` | 22 `typeOf #1` |

### `legacy/globals57.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_54E6F0`](legacy/globals57.go#L44) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 45 `sub_54E730 #2` |
| [`sub_54E6F0`](legacy/globals57.go#L44) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 45 `sub_54E730 #1`<br>48 `sameTeam #2` |

### `legacy/globals58.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_550480`](legacy/globals58.go#L50) | `a1 int32` | `*server.Object` | 51 `typeOf #1` |

### `legacy/globals74.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_425E90`](legacy/globals74.go#L103) | `a1 unsafe.Pointer` | `*server.Player` | 104 `playerValue #1` |
| [`sub_425ED0`](legacy/globals74.go#L107) | `a1 int32` | `*server.Player` | 108 `playerValue #1` |

### `legacy/globals75.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`listFree`](legacy/globals75.go#L39) | `list unsafe.Pointer` | `*nox_list_item_t` | 40 `listNext #1` |
| [`sub_57ADF0`](legacy/globals75.go#L52) | `a1 *int32` | `*nox_list_item_t` | 53 `listFree #1` |

### `legacy/globals79.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_50E1E0`](legacy/globals79.go#L14) | `object int32` | `*server.Object` | 15 `nox_xxx_unitIsZombie_534A40 #1` |

### `legacy/globals88.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4DFB50`](legacy/globals88.go#L20) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 20 `engageSound #1` |
| [`sub_4DFD10`](legacy/globals88.go#L22) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 22 `engageSound #1` |
| [`nox_xxx_buff_4DFD80`](legacy/globals88.go#L24) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 24 `engageSound #1` |
| [`nox_xxx_checkPoisonProtectEnch_4DFDE0`](legacy/globals88.go#L26) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 26 `engageSound #1` |
| [`sub_4E0140`](legacy/globals88.go#L28) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 28 `engageSound #1` |
| [`sub_4EAAA0`](legacy/globals88.go#L54) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 55 `hitSound #1` |
| [`sub_53A6C0`](legacy/globals88.go#L90) | `a1 int32` | `*nox_object_t` | 92 `materialSound #1` |

### `legacy/globals89.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4DFB80`](legacy/globals89.go#L49) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 49 `disengage #1` |
| [`nox_xxx_modifFireProtection_4DFD40`](legacy/globals89.go#L51) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 53 `disengage #1` |
| [`sub_4DFDB0`](legacy/globals89.go#L57) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 57 `disengage #1` |
| [`sub_4DFE10`](legacy/globals89.go#L59) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 59 `disengage #1` |

### `legacy/globals91.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mobActionGetUp_534A90`](legacy/globals91.go#L30) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 30 `popIfPops #1` |
| [`nox_xxx_monsterShieldBlockStop_5320E0`](legacy/globals91.go#L32) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 32 `popIfPops #1` |
| [`sub_532110`](legacy/globals91.go#L34) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 34 `popIfPops #1` |
| [`sub_544D60`](legacy/globals91.go#L36) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 36 `popIfPops #1` |

### `legacy/globals93.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateBreak_53DB30`](legacy/globals93.go#L48) | `a1 *uint32` | `*nox_object_t`<br>`*server.Object` | 48 `updateStatuses #1` |
| [`nox_xxx_updateOpen_53DBB0`](legacy/globals93.go#L50) | `a1 *uint32` | `*nox_object_t`<br>`*server.Object` | 50 `updateStatuses #1` |

### `legacy/globals96.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_51D9C0`](legacy/globals96.go#L9) | `a5 int32` | `*tilePlacement` | 18 `sub_51DA70 #3` |

### `legacy/globals97.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_531C10`](legacy/globals97.go#L28) | `a1 int32` | `*nox_object_t` | 32 `pushAction #1` |

### `legacy/globals109.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collideMonsterEventProc_4E83B0`](legacy/globals109.go#L14) | `a2 int32` | `*server.Object` | 17 `nox_xxx_scriptCallByEventBlock_502490 #2` |

### `legacy/globals127.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_clientDequip_464B70`](legacy/globals127.go#L27) | `a1 int32` | `*client.Drawable` | 28 `nox_xxx_netGetUnitCodeCli_578B00 #1` |
| [`nox_xxx_clientEquip_4623B0`](legacy/globals127.go#L31) | `a1 int32` | `*client.Drawable` | 32 `nox_xxx_netGetUnitCodeCli_578B00 #1` |
| [`nox_xxx_clientReportSecondaryWeapon_4BF010`](legacy/globals127.go#L39) | `a1 int32` | `*client.Drawable` | 40 `nox_xxx_netGetUnitCodeCli_578B00 #1` |
| [`nox_xxx_clientTrade_0_4C08E0`](legacy/globals127.go#L75) | `a1 int32` | `*client.Drawable` | 76 `nox_xxx_netGetUnitCodeCli_578B00 #1` |

### `legacy/globals128.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_clientUse_465C70`](legacy/globals128.go#L19) | `a1 int32` | `*client.Drawable` | 21 `nox_xxx_netGetUnitCodeCli_578B00 #1` |

### `legacy/globals134.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_419900`](legacy/globals134.go#L34) | `a1 int32` | `*server.Team` | 35 `sendTeam #1` |
| [`sub_419900`](legacy/globals134.go#L34) | `a2 int32` | `*server.ObjectTeam` | 35 `sendTeam #2` |
| [`sub_419960`](legacy/globals134.go#L38) | `a1 int32` | `*server.Team` | 39 `sendTeam #1` |
| [`sub_419960`](legacy/globals134.go#L38) | `a2 int32` | `*server.ObjectTeam` | 39 `sendTeam #2` |

### `legacy/globals141.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_45F390`](legacy/globals141.go#L34) | `a1 int32` | `*quickRow` | 37 `swapSlots #3` |

### `legacy/globals154.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_54CD30`](legacy/globals154.go#L18) | `a1 int32` | `*server.Object` | 21 `nox_xxx_inventoryGetFirst_4E7980 #1` |

### `legacy/globals164.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_46DC60`](legacy/globals164.go#L15) | `a1 int32` | `*nox_window` | 18 `sub_46DC00 #1` |

### `legacy/globals173.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_itemApplyAttackEffect_538840`](legacy/globals173.go#L32) | `a1 int32` | `*server.Object` | 35 `applyModEffects #1` |
| [`nox_xxx_itemApplyPreDamageEffect_4E13B0`](legacy/globals173.go#L39) | `a3 int32` | `*server.Object` | 42 `applyModEffects #1` |

### `legacy/globals195.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`monsterCastReady`](legacy/globals195.go#L12) | `ud unsafe.Pointer` | `*server.MonsterUpdateData` | 15 `monsterCastTimers #1` |
| [`monsterCastSpells`](legacy/globals195.go#L20) | `ud unsafe.Pointer` | `*server.MonsterUpdateData` | 23 `monsterSpellFlags #1` |
| [`monsterCastDelay`](legacy/globals195.go#L31) | `ud unsafe.Pointer` | `*server.MonsterUpdateData` | 32 `monsterCastTimers #1` |
| [`nox_xxx_monsterBuffSelf_540B90`](legacy/globals195.go#L78) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 81 `monsterCastOnSelf #1` |
| [`nox_xxx_mobCastRelated_541050`](legacy/globals195.go#L84) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 87 `monsterCastOnSelf #1` |

### `legacy/globals196.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_playerRespawnItem_4EF750`](legacy/globals196.go#L241) | `a3 *int32` | `*server.ModifierInitData` | 255 `nox_xxx_modifSetItemAttrs_4E4990 #2` |

### `legacy/globals200.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4AB420`](legacy/globals200.go#L62) | `a1 *int32` | `*gui.Window` | 63 `drawWinImage #1` |
| [`sub_4C3410`](legacy/globals200.go#L67) | `a1 *int32` | `*gui.Window` | 68 `drawWinImage #1` |

### `legacy/globals201.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_guiChatMode_4456E0`](legacy/globals201.go#L66) | `a1 *int32` | `*gui.Window` | 67 `drawWinImage #1` |

### `legacy/globals205.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_453350`](legacy/globals205.go#L76) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 78 `drawServOptsList #1` |
| [`sub_453350`](legacy/globals205.go#L76) | `a2 int32` | `*gui.WindowData` | 78 `drawServOptsList #2` |
| [`sub_453B80`](legacy/globals205.go#L81) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 83 `drawServOptsList #1` |
| [`sub_453B80`](legacy/globals205.go#L81) | `a2 int32` | `*gui.WindowData` | 83 `drawServOptsList #2` |

### `legacy/globals212.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_487910`](legacy/globals212.go#L76) | `a1 int32` | `*nox_audio_channel_t` | 80 `sub_4877D0 #1` |
| [`sub_487970`](legacy/globals212.go#L97) | `a1 int32` | `*nox_audio_channel_t` | 102 `sub_4877D0 #1` |

### `legacy/globals214.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_thing_arrow_tail_link_draw`](legacy/globals214.go#L38) | `a1 *uint32` | `*noxrender.Viewport` | 39 `drawArrowTail #1` |
| [`nox_thing_weak_arrow_tail_link_draw`](legacy/globals214.go#L43) | `a1 *uint32` | `*noxrender.Viewport` | 44 `drawArrowTail #1` |

### `legacy/globals217.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4F27A0`](legacy/globals217.go#L14) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 17 `sub_4F27E0 #1` |
| [`sub_4F2B20`](legacy/globals217.go#L26) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 28 `sub_4F27E0 #1` |

### `legacy/globals222.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updDrawAddRndSpark_4CDFA0`](legacy/globals222.go#L14) | `a1 int32` | `*client.Drawable` | 20 `updDrawAddRndSparks #1` |
| [`upOrbEnds`](legacy/globals222.go#L115) | `dr unsafe.Pointer` | `*client.Drawable` | 116 `drawableEffectBytes #1` |
| [`sub_4CD450`](legacy/globals222.go#L178) | `a1 *uint32` | `*noxrender.Viewport` | 186 `spawnUpOrb #1` |
| [`sub_4CD450`](legacy/globals222.go#L178) | `a2 int32` | `*client.Drawable` | 186 `spawnUpOrb #2` |
| [`sub_4CD690`](legacy/globals222.go#L192) | `a1 *uint32` | `*noxrender.Viewport` | 200 `spawnUpOrb #1` |
| [`sub_4CD690`](legacy/globals222.go#L192) | `a2 int32` | `*client.Drawable` | 200 `spawnUpOrb #2` |
| [`sub_4CD150`](legacy/globals222.go#L206) | `a2 *uint32` | `*noxrender.Viewport` | 220 `spawnUpOrb #1` |
| [`sub_4CD150`](legacy/globals222.go#L206) | `a3 int32` | `*client.Drawable` | 220 `spawnUpOrb #2` |

### `legacy/globals234.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_bookDrawIconFn_45CB30`](legacy/globals234.go#L88) | `a1 *uint32` | `*nox_window` | 115 `winPos #1` |

### `legacy/globals238.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updDrawDBall_4CDF80`](legacy/globals238.go#L8) | `a2 int32` | `*client.Drawable` | 11 `updDrawAddRndSparks #1` |
| [`sub_4CE0A0`](legacy/globals238.go#L15) | `a2 int32` | `*client.Drawable` | 18 `updDrawAddRndSparks #1` |
| [`nox_xxx_updDrawCloud_4CE1D0`](legacy/globals238.go#L22) | `a2 int32` | `*client.Drawable` | 25 `sub_4CE200 #2` |
| [`sub_4CE360`](legacy/globals238.go#L30) | `a2 int32` | `*client.Drawable` | 33 `sub_4CE200 #2` |
| [`sub_4CD400`](legacy/globals238.go#L38) | `a1 *uint32` | `*noxrender.Viewport` | 47 `sub_4CD150 #2` |
| [`sub_4CD400`](legacy/globals238.go#L38) | `a2 int32` | `*client.Drawable` | 47 `sub_4CD150 #3` |

### `legacy/globals242.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_454A90`](legacy/globals242.go#L14) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 20 `drawServOptsList #1` |
| [`sub_454A90`](legacy/globals242.go#L14) | `a2 int32` | `*gui.WindowData` | 20 `drawServOptsList #2` |
| [`sub_456640`](legacy/globals242.go#L49) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 58 `drawServOptsList #1` |
| [`sub_456640`](legacy/globals242.go#L49) | `a2 int32` | `*gui.WindowData` | 58 `drawServOptsList #2` |

### `legacy/globals258.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_466F50`](legacy/globals258.go#L88) | `a1 *uint32` | `*nox_window` | 112 `winPos #1` |
| [`sub_4A6DC0`](legacy/globals258.go#L118) | `a1 *uint32` | `*nox_window` | 133 `winPos #1` |

### `legacy/globals263.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_checkFireProtect_4DFE40`](legacy/globals263.go#L59) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 60 `checkModifProtect263 #1` |
| [`nox_xxx_checkElectrProtect_4DFF40`](legacy/globals263.go#L63) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 64 `checkModifProtect263 #1` |
| [`nox_xxx_getPoisonDmg_4E0040`](legacy/globals263.go#L67) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 68 `checkModifProtect263 #1` |
| [`nox_xxx_collideSulphurShot2_4E9D80`](legacy/globals263.go#L164) | `a3 *float32` | `*types.Pointf` | 181 `nox_xxx_collideReflect_57B810 #1` |
| [`nox_xxx_collideDeathBallFragment_4E9FE0`](legacy/globals263.go#L191) | `a3 *float32` | `*types.Pointf` | 199 `nox_xxx_collideReflect_57B810 #1` |
| [`nox_xxx_collideSpark_4EA300`](legacy/globals263.go#L243) | `a3 *float32` | `*types.Pointf` | 264 `nox_xxx_collideSulphurShot2_4E9D80 #3` |
| [`sub_4FB050`](legacy/globals263.go#L388) | `a1 int32` | `*server.Object` | 389 `sub_4FB000 #1` |
| [`sub_4FB050`](legacy/globals263.go#L388) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 389 `sub_4FB000 #2` |

### `legacy/globals266.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_strikeStoneGolem_5497E0`](legacy/globals266.go#L123) | `p1 unsafe.Pointer` | `*server.Object` | 125 `nox_xxx_sendEquakeAfterGolem_549800 #1` |
| [`nox_xxx_strikeMechGolem_549960`](legacy/globals266.go#L141) | `p1 unsafe.Pointer` | `*server.Object` | 143 `nox_xxx_sendEquakeAfterGolem_549800 #1` |
| [`nox_xxx_dieGameBall_54E620`](legacy/globals266.go#L184) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 185 `sub_417F50 #1` |

### `legacy/globals267.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_fnPentagramTeleport_53C060`](legacy/globals267.go#L580) | `a2 int32` | `*float2` | 586 `nox_xxx_teleportToMB_4E7190 #2` |
| [`sub_53C140`](legacy/globals267.go#L612) | `a2 int32` | `*float2` | 615 `nox_xxx_teleportToMB_4E7190 #2` |

### `legacy/globals268.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_544950`](legacy/globals268.go#L615) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 616 `nox_xxx_mobActionMoveTo_5443F0 #1` |

### `legacy/globals269.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_545580`](legacy/globals269.go#L79) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 80 `nox_xxx_monsterCanResumeAttack_545520 #1`<br>80 `nox_xxx_monsterCanCast2_5455B0 #1` |
| [`sub_549690`](legacy/globals269.go#L630) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 637 `nox_xxx_activatePoison_4EE7E0 #1` |
| [`nox_xxx_strikeSpittingSpider_549CA0`](legacy/globals269.go#L805) | `p1 unsafe.Pointer` | `*server.Object` | 806 `nox_xxx_strikeSpider_549BC0 #1` |
| [`sub_54A850`](legacy/globals269.go#L824) | `a1 int32` | `*server.Object` | 826 `sub_54A390 #1` |
| [`sub_54A900`](legacy/globals269.go#L831) | `a1 int32` | `*server.Object` | 833 `sub_54A390 #1` |
| [`sub_54A950`](legacy/globals269.go#L838) | `a1 int32` | `*server.Object` | 840 `sub_54A390 #1` |

### `legacy/globals270.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_54A310`](legacy/globals270.go#L213) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 215 `sub_54A4C0 #1` |
| [`sub_54A750`](legacy/globals270.go#L261) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 263 `sub_54A4C0 #1` |
| [`sub_54A7D0`](legacy/globals270.go#L274) | `a1 int32` | `*server.Object` | 278 `sub_54A390 #1` |
| [`sub_54A890`](legacy/globals270.go#L286) | `a1 int32` | `*server.Object` | 290 `sub_54A390 #1` |
| [`sub_54D080`](legacy/globals270.go#L523) | `a1 int32` | `*server.Object` | 531 `nox_xxx_inventoryGetFirst_4E7980 #1` |

### `legacy/globals272.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_mobGeneratorPick_54EBA0`](legacy/globals272.go#L132) | `a4 int32` | `*server.Object` | 151 `nox_xxx_mgenSetCreaturePos_54ED50 #4` |

### `legacy/globals274.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_57A1E0`](legacy/globals274.go#L142) | `a3 *int32` | `*nox_list_item_t` | 169 `sub_57A3F0 #3` |
| [`sub_57A3F0`](legacy/globals274.go#L188) | `a2 int32` | `*server.Settings2` | 219 `sub_57A4D0 #2` |
| [`sub_57A3F0`](legacy/globals274.go#L188) | `a3 int32` | `*nox_list_item_t` | 219 `sub_57A4D0 #3` |
| [`sub_57A4D0`](legacy/globals274.go#L230) | `a2 int32` | `*server.Settings2` | 275 `sub_57A620 #3` |

### `legacy/globals275.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_thing_base_draw`](legacy/globals275.go#L12) | `a1 *int32` | `*nox_draw_viewport_t` | 13 `nox_thing_weapon_draw #1` |
| [`nox_thing_armor_draw`](legacy/globals275.go#L17) | `a1 *int32` | `*nox_draw_viewport_t` | 19 `nox_thing_static_draw #1` |
| [`nox_thing_armor_animate_draw`](legacy/globals275.go#L22) | `a1 *int32` | `*nox_draw_viewport_t` | 24 `nox_thing_animate_draw #1` |
| [`nox_thing_levelup_draw`](legacy/globals275.go#L82) | `a1 int32` | `*noxrender.Viewport` | 89 `nox_thing_falling_sparks_draw_4B7740 #2` |
| [`nox_thing_oblivion_up_draw`](legacy/globals275.go#L93) | `a1 int32` | `*noxrender.Viewport` | 100 `nox_thing_falling_sparks_draw_4B7740 #2` |
| [`nox_go_netSendLineMessage_275_int`](legacy/globals275.go#L280) | `a1 int32` | `*server.Object` | 281 `nox_xxx_netSendLineMessage_4D9EB0 #1` |

### `legacy/globals276.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_thing_weapon_draw`](legacy/globals276.go#L13) | `a1 *int32` | `*nox_draw_viewport_t` | 15 `nox_thing_static_draw #1` |
| [`nox_thing_weapon_animate_draw`](legacy/globals276.go#L18) | `a1 *int32` | `*nox_draw_viewport_t` | 20 `nox_thing_animate_draw #1` |
| [`nox_thing_spherical_shield_draw`](legacy/globals276.go#L23) | `a1 *int32` | `*nox_draw_viewport_t` | 36 `nox_thing_animate_draw #1` |
| [`nox_thing_glyph_draw`](legacy/globals276.go#L42) | `a1 *int32` | `*nox_draw_viewport_t` | 66 `nox_thing_animate_draw #1` |
| [`arrowDrawCommon`](legacy/globals276.go#L273) | `a1 *int32` | `*nox_draw_viewport_t` | 295 `nox_thing_slave_draw #1` |
| [`nox_thing_arrow_draw`](legacy/globals276.go#L298) | `a1 *int32` | `*nox_draw_viewport_t` | 299 `arrowDrawCommon #1` |
| [`nox_thing_weak_arrow_draw`](legacy/globals276.go#L302) | `a1 *int32` | `*nox_draw_viewport_t` | 303 `arrowDrawCommon #1` |
| [`nox_go_netSendLineMessage_276_0`](legacy/globals276.go#L557) | `a1 int32` | `*server.Object` | 558 `nox_xxx_netSendLineMessage_4D9EB0 #1` |
| [`nox_go_netSendLineMessage_276_u`](legacy/globals276.go#L561) | `a1 int32` | `*server.Object` | 562 `nox_xxx_netSendLineMessage_4D9EB0 #1` |

### `legacy/globals277.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_thing_harpoon_draw`](legacy/globals277.go#L332) | `a1 *int32` | `*nox_draw_viewport_t` | 333 `nox_thing_slave_draw #1` |
| [`nox_thing_summon_effect_draw`](legacy/globals277.go#L708) | `a1 *int32` | `*nox_draw_viewport_t` | 725 `nox_thing_animate_draw #1` |
| [`nox_go_netSendLineMessage_277_0`](legacy/globals277.go#L926) | `a1 int32` | `*server.Object` | 927 `nox_xxx_netSendLineMessage_4D9EB0 #1` |
| [`nox_go_netSendLineMessage_277_u`](legacy/globals277.go#L930) | `a1 int32` | `*server.Object` | 931 `nox_xxx_netSendLineMessage_4D9EB0 #1` |

### `legacy/globals278.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_go_netSendLineMessage_278_p`](legacy/globals278.go#L1010) | `a1 int32` | `*server.Object` | 1011 `nox_xxx_netSendLineMessage_4D9EB0 #1` |

### `legacy/globals279.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_go_netSendLineMessage_279`](legacy/globals279.go#L879) | `a1 int32` | `*server.Object` | 880 `nox_xxx_netSendLineMessage_4D9EB0 #1` |

### `legacy/globals281.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_draw_44C650_free_kind`](legacy/globals281.go#L108) | `lpMem unsafe.Pointer` | `*table245` | 129 `sub_44C7B0 #1` |

### `legacy/globals282.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_thing_magic_sparkle_draw`](legacy/globals282.go#L701) | `a1 *int32` | `*noxrender.Viewport` | 703 `sub_4B6770 #1` |
| [`nox_thing_pixie_dust_draw`](legacy/globals282.go#L744) | `a1 *int32` | `*noxrender.Viewport` | 746 `sub_4B6770 #1` |
| [`nox_thing_blue_rain_spark_draw`](legacy/globals282.go#L751) | `a1 *uint32` | `*nox_draw_viewport_t` | 753 `sub_4B6970 #1` |
| [`nox_thing_red_spark_draw`](legacy/globals282.go#L853) | `a1 *uint32` | `*nox_draw_viewport_t` | 854 `sub_4B6970 #1` |
| [`nox_thing_blue_spark_draw`](legacy/globals282.go#L857) | `a1 *uint32` | `*nox_draw_viewport_t` | 858 `sub_4B6970 #1` |
| [`nox_thing_cyan_spark_draw`](legacy/globals282.go#L861) | `a1 *uint32` | `*nox_draw_viewport_t` | 862 `sub_4B6970 #1` |
| [`nox_thing_green_spark_draw`](legacy/globals282.go#L865) | `a1 *uint32` | `*nox_draw_viewport_t` | 866 `sub_4B6970 #1` |
| [`nox_thing_yellow_spark_draw`](legacy/globals282.go#L869) | `a1 *uint32` | `*nox_draw_viewport_t` | 870 `sub_4B6970 #1` |
| [`nox_thing_violet_spark_draw`](legacy/globals282.go#L873) | `a1 *uint32` | `*nox_draw_viewport_t` | 874 `sub_4B6970 #1` |
| [`nox_thing_death_ball_spark_draw`](legacy/globals282.go#L877) | `a1 *uint32` | `*nox_draw_viewport_t` | 878 `sub_4B6970 #1` |
| [`nox_thing_white_spark_draw`](legacy/globals282.go#L881) | `a1 *uint32` | `*nox_draw_viewport_t` | 882 `sub_4B6970 #1` |
| [`nox_thing_glow_orb_draw`](legacy/globals282.go#L885) | `a1 *int32` | `*nox_draw_viewport_t` | 886 `sub_4B6B80 #1` |
| [`nox_thing_glow_orb_move_draw`](legacy/globals282.go#L889) | `a1 *int32` | `*nox_draw_viewport_t` | 890 `sub_4B6B80 #1` |

### `legacy/globals283.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`selColorRGB283`](legacy/globals283.go#L80) | `wnd uint32` | `*nox_window` | 81 `wnd283 #1` |
| [`nox_client_handlePacketInform_4C9BF0`](legacy/globals283.go#L222) | `a1 int32` | `*deathReport` | 365 `sub_495210 #1` |
| [`nox_xxx_guiHealthManaTubeDraw_471D10`](legacy/globals283.go#L623) | `xLeftArg int32` | `*nox_window` | 624 `wnd283 #1` |

### `legacy/globals284.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_thing_lightning_draw`](legacy/globals284.go#L1296) | `a1 *int32` | `*noxrender.Viewport` | 1297 `lightningEndpoints284 #1` |
| [`nox_thing_energy_bolt_draw`](legacy/globals284.go#L1351) | `a1 *int32` | `*noxrender.Viewport` | 1353 `lightningEndpoints284 #1` |
| [`nox_thing_green_bolt_draw`](legacy/globals284.go#L1367) | `a1 *int32` | `*noxrender.Viewport` | 1380 `lightningEndpoints284 #1` |

### `legacy/globals285.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_go_sub_46DC30_0_285`](legacy/globals285.go#L1235) | `a1 int32` | `*nox_window` | 1236 `sub_46DC30 #1` |
| [`nox_go_sub_46DC30_1_285`](legacy/globals285.go#L1239) | `a1 int32` | `*nox_window` | 1240 `sub_46DC30 #1` |

### `legacy/globals289.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spritePickup_461660`](legacy/globals289.go#L14) | `a3 unsafe.Pointer` | `*server.ModifierInitData` | 29 `sub_4617C0 #3` |

### `legacy/globals291.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_BuildWaypointPath_547F70`](legacy/globals291.go#L238) | `a2 int32` | `*nox_waypoint_t` | 240 `sub_547EE0 #1` |

### `legacy/globals296.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_428810`](legacy/globals296.go#L190) | `a1 int32` | `*gameReport` | 191 `sub_42ADA0 #1` |
| [`sub_428890`](legacy/globals296.go#L203) | `a1 *int16` | `*scoreReport` | 204 `sub_42B810 #1` |

### `legacy/globals298.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_loadAdvancedWnd_4BDC10`](legacy/globals298.go#L172) | `a1 *int32` | `*server.Settings2` | 180 `sub_4BDC70 #1` |
| [`sub_4BFDD0`](legacy/globals298.go#L654) | `a1 *uint32` | `*nox_window` | 657 `nox_xxx_wndPointInWnd_46AAB0 #1` |

### `legacy/globals299.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4C2C20`](legacy/globals299.go#L645) | `a1 *uint32` | `*nox_window` | 649 `sub_4C2C60 #1` |
| [`sub_4C3A60`](legacy/globals299.go#L756) | `a1 *uint32` | `*nox_window` | 758 `nox_xxx_wndListboxProcWithoutData10_4A28E0 #1` |

### `legacy/globals300.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4CC140`](legacy/globals300.go#L543) | `a1 *uint32` | `*nox_window` | 545 `nox_xxx_wndListboxProcWithoutData10_4A28E0 #1` |

### `legacy/globals302.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_466BF0`](legacy/globals302.go#L100) | `a1 int32` | `*nox_window` | 104 `nox_xxx_wndScrollBoxDraw_4B4BA0 #1` |
| [`sub_46A5D0`](legacy/globals302.go#L381) | `a1 *uint32` | `*nox_window` | 403 `sub_46AB20 #1` |
| [`sub_46A5D0`](legacy/globals302.go#L381) | `a2 int32` | `*nox_window_data` | 404 `nox_xxx_wndEditDrawNoImage_488160 #2` |
| [`g302_sub_46DC30_ptr`](legacy/globals302.go#L1007) | `a1 int32` | `*nox_window` | 1008 `sub_46DC30 #1` |
| [`g302_sub_46DC30_int`](legacy/globals302.go#L1011) | `a1 int32` | `*nox_window` | 1012 `sub_46DC30 #1` |

### `legacy/globals303.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_drawMinimap4Sprite_4725C0`](legacy/globals303.go#L242) | `a1 int32` | `*client.Drawable` | 245 `sub_472540 #1` |

### `legacy/globals304_b.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`cdecodePartB`](legacy/globals304_b.go#L42) | `data *uint8` | `*pairPkt6`<br>`*rayEffectPacket293` | 231 `sub_4C5020 #1`<br>331 `nox_xxx_clientAddRayEffect_49C160 #1` |

### `legacy/globals304_c.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_netOnPacketRecvCli_48EA70_switch`](legacy/globals304_c.go#L43) | `data *uint8` | `*pickupReport`<br>`*modifiablePickupReport`<br>`*pkt4C1BC0`<br>`*tradeAddItemPkt299`<br>`*tradeRequest`<br>`*tradeGoldPkt299`<br>`*tradeStartPacket`<br>`*sequenceMessage`<br>`*gameOverStats277`<br>`*questBriefingMsg` | 44 `cdecodePartA #3`<br>75 `sub_4C1BC0 #1`<br>80 `nox_xxx_tradeClientAddItem_4C1790 #1`<br>85 `sub_4C15D0 #1`<br>90 `sub_4C1B50 #1`<br>111 `nox_xxx_netP2PStartTrade_4C1320 #1`<br>159 `sub_48D5A0 #1`<br>542 `sub_49B4B0 #1`<br>570 `nox_client_showQuestBriefing2_450980 #1` |

### `legacy/globals310.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_stunEffect_4E04D0`](legacy/globals310.go#L516) | `a3 int32` | `*nox_object_t` | 526 `nox_xxx_castStun_52C2C0 #3` |
| [`nox_xxx_confuseEffect_4E0670`](legacy/globals310.go#L534) | `a3 int32` | `*nox_object_t` | 544 `nox_xxx_castConfuse_52C1E0 #3` |
| [`sub_4E14B0`](legacy/globals310.go#L917) | `a2 int32` | `*server.Object` | 920 `nox_xxx_damageDefaultProc_4E0B30 #2` |
| [`sub_4E14B0`](legacy/globals310.go#L917) | `a3 int32` | `*server.Object` | 920 `nox_xxx_damageDefaultProc_4E0B30 #3` |
| [`nox_xxx_damageArmor_4E1500`](legacy/globals310.go#L925) | `a2 int32` | `*server.Object` | 933 `nox_xxx_damageDefaultProc_4E0B30 #2` |
| [`nox_xxx_damageArmor_4E1500`](legacy/globals310.go#L925) | `a3 int32` | `*server.Object` | 933 `nox_xxx_damageDefaultProc_4E0B30 #3` |

### `legacy/globals311.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4A25C0`](legacy/globals311.go#L23) | `a1 *uint32` | `*int2` | 26 `sub_4A2560 #1` |

### `legacy/globals313.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4B6970`](legacy/globals313.go#L867) | `a1 *uint32` | `*nox_draw_viewport_t` | 877 `sub_4B6880 #1` |

### `legacy/globals314.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_tileDraw_4815E0`](legacy/globals314.go#L742) | `a1 *uint32` | `*int2` | 750 `tileStart #1` |
| [`sub_481770`](legacy/globals314.go#L773) | `a1 *uint32` | `*int2` | 785 `tileStart #1` |

### `legacy/globals315.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_drawTexEdgesProbably_481900`](legacy/globals315.go#L15) | `a1 *uint32` | `*int2` | 35 `tileStart #1` |

### `legacy/globals316.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_487790`](legacy/globals316.go#L263) | `a1 int32` | `*nox_audio_channel_t` | 265 `sub_487750 #1` |

### `legacy/globals332.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_shootBowCrossbow2_539D80`](legacy/globals332.go#L263) | `a3 int32` | `*server.Object` | 303 `nox_xxx_shootApplyEffects_539F40 #2` |

### `legacy/globals339.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4E24B0`](legacy/globals339.go#L73) | `a1 int32` | `*server.Object` | 74 `nox_xxx_damageDefaultProc_4E0B30 #1` |
| [`sub_4E24B0`](legacy/globals339.go#L73) | `a2 int32` | `*server.Object` | 74 `nox_xxx_damageDefaultProc_4E0B30 #2` |
| [`sub_4E24B0`](legacy/globals339.go#L73) | `a3 int32` | `*server.Object` | 74 `nox_xxx_damageDefaultProc_4E0B30 #3` |
| [`sub_4E24E0`](legacy/globals339.go#L77) | `a1 int32` | `*server.Object` | 82 `nox_xxx_damageDefaultProc_4E0B30 #1` |
| [`sub_4E24E0`](legacy/globals339.go#L77) | `a2 int32` | `*server.Object` | 82 `nox_xxx_damageDefaultProc_4E0B30 #2` |
| [`sub_4E24E0`](legacy/globals339.go#L77) | `a3 int32` | `*server.Object` | 82 `nox_xxx_damageDefaultProc_4E0B30 #3` |
| [`nox_xxx_damageFlammable_4E2520`](legacy/globals339.go#L85) | `a1 int32` | `*server.Object` | 90 `nox_xxx_damageDefaultProc_4E0B30 #1` |
| [`nox_xxx_damageFlammable_4E2520`](legacy/globals339.go#L85) | `a2 int32` | `*server.Object` | 90 `nox_xxx_damageDefaultProc_4E0B30 #2` |
| [`nox_xxx_damageFlammable_4E2520`](legacy/globals339.go#L85) | `a3 int32` | `*server.Object` | 90 `nox_xxx_damageDefaultProc_4E0B30 #3` |
| [`nox_xxx_damageBlackPowder_4E2560`](legacy/globals339.go#L93) | `a1 int32` | `*server.Object` | 97 `nox_xxx_damageDefaultProc_4E0B30 #1` |
| [`nox_xxx_damageBlackPowder_4E2560`](legacy/globals339.go#L93) | `a2 int32` | `*server.Object` | 97 `nox_xxx_damageDefaultProc_4E0B30 #2` |
| [`nox_xxx_damageBlackPowder_4E2560`](legacy/globals339.go#L93) | `a3 int32` | `*server.Object` | 97 `nox_xxx_damageDefaultProc_4E0B30 #3` |
| [`nox_xxx_damageMonsterGen_4E27D0`](legacy/globals339.go#L100) | `a2 int32` | `*server.Object` | 124 `nox_xxx_damageDefaultProc_4E0B30 #2` |

### `legacy/globals341.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_spellFlyCollide_4E9500`](legacy/globals341.go#L161) | `a3 *float32` | `*types.Pointf` | 167 `nox_xxx_collideReflect_57B810 #1` |
| [`nox_xxx_collideBoom_4E9770`](legacy/globals341.go#L254) | `a3 *float32` | `*types.Pointf` | 293 `nox_xxx_collideReflect_57B810 #1` |
| [`nox_xxx_collideSulphurShot_4E9E50`](legacy/globals341.go#L395) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 399 `nox_xxx_collideSulphurShot2_4E9D80 #2` |
| [`nox_xxx_collideSulphurShot_4E9E50`](legacy/globals341.go#L395) | `a3 int32` | `*types.Pointf` | 399 `nox_xxx_collideSulphurShot2_4E9D80 #3` |

### `legacy/globals342.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_collidePixie_4EA080`](legacy/globals342.go#L24) | `a3 *float32` | `*types.Pointf` | 62 `nox_xxx_collideReflect_57B810 #1` |
| [`sub_4EA400`](legacy/globals342.go#L100) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 110 `nox_xxx_pickupFlagCtf_4EA490 #1` |
| [`nox_xxx_collideChakram_4EAF00`](legacy/globals342.go#L357) | `a3 *float32` | `*types.Pointf` | 376 `nox_xxx_collideReflect_57B810 #1` |

### `legacy/globals343.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4EBB50`](legacy/globals343.go#L202) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 207 `sub_4F3400 #2` |

### `legacy/globals367.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_castPull_52BFA0`](legacy/globals367.go#L39) | `caster int32` | `*nox_object_t` | 42 `spellSound367 #3` |
| [`nox_xxx_castPush_52C000`](legacy/globals367.go#L46) | `caster int32` | `*nox_object_t` | 49 `spellSound367 #3` |

### `legacy/globals368.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_52CA80`](legacy/globals368.go#L41) | `caster int32` | `*server.Object`<br>`*nox_object_t` | 42 `placeTeleportMarker #2` |
| [`sub_52CA80`](legacy/globals368.go#L41) | `source int32` | `*server.Object` | 42 `placeTeleportMarker #3` |
| [`sub_52CBD0`](legacy/globals368.go#L45) | `caster int32` | `*server.Object`<br>`*nox_object_t` | 49 `placeTeleportMarker #2` |
| [`sub_52CBD0`](legacy/globals368.go#L45) | `source int32` | `*server.Object` | 49 `placeTeleportMarker #3` |
| [`nox_xxx_castLock_52CE90`](legacy/globals368.go#L118) | `source int32` | `*nox_object_t` | 125 `sub_52CF90 #2` |

### `legacy/globals369.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_castFist_52D3C0`](legacy/globals369.go#L66) | `source int32` | `*nox_object_t`<br>`*server.Object` | 79 `spellDestination #1` |
| [`nox_xxx_castFist_52D3C0`](legacy/globals369.go#L66) | `args int32` | `*server.SpellAcceptArg` | 79 `spellDestination #2` |
| [`nox_xxx_castMeteorShower_52D8A0`](legacy/globals369.go#L151) | `caster int32` | `*nox_object_t` | 157 `spawnFallingSpell #2` |
| [`nox_xxx_castMeteorShower_52D8A0`](legacy/globals369.go#L151) | `source int32` | `*nox_object_t`<br>`*server.Object` | 153 `spellDestination #1` |
| [`nox_xxx_castMeteorShower_52D8A0`](legacy/globals369.go#L151) | `args int32` | `*server.SpellAcceptArg` | 153 `spellDestination #2` |
| [`nox_xxx_castMeteor_52D9D0`](legacy/globals369.go#L163) | `source int32` | `*nox_object_t`<br>`*server.Object` | 173 `spellDestination #1` |
| [`nox_xxx_castToxicCloud_52DB60`](legacy/globals369.go#L183) | `source int32` | `*nox_object_t`<br>`*server.Object` | 185 `spellDestination #1` |
| [`nox_xxx_castToxicCloud_52DB60`](legacy/globals369.go#L183) | `args int32` | `*server.SpellAcceptArg` | 185 `spellDestination #2` |
| [`nox_xxx_spellArachna_52DC80`](legacy/globals369.go#L200) | `source int32` | `*nox_object_t`<br>`*server.Object` | 202 `spellDestination #1` |
| [`nox_xxx_spellArachna_52DC80`](legacy/globals369.go#L200) | `args int32` | `*server.SpellAcceptArg` | 202 `spellDestination #2` |

### `legacy/globals371.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`findBoltTarget`](legacy/globals371.go#L50) | `caster int32` | `*nox_object_t` | 58 `nox_xxx_spellEnergyBoltSetTarget_52EC60 #2` |

### `legacy/lists.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_4877D0`](legacy/lists.go#L159) | `a1 int32` | `*nox_audio_channel_t` | 160 `channelVoices #1` |
| [`sub_487810`](legacy/lists.go#L165) | `a1 int32` | `*nox_audio_channel_t` | 173 `channelVoices #1` |

### `legacy/mapio_host.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`(legacyMapIOHost).WallBreakableListAdd`](legacy/mapio_host.go#L175) | `p unsafe.Pointer` | `*server.Wall` | 176 `nox_xxx_wallBreackableListAdd_410840 #1` |
| [`(legacyMapIOHost).MapListEntryFlags`](legacy/mapio_host.go#L457) | `ptr unsafe.Pointer` | `*mapListItem52` | 458 `sub_4CFFC0 #1` |

### `legacy/maps.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Sub_428170`](legacy/maps.go#L187) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 188 `sub_428170 #1` |
| [`Nox_xxx_tileFreeTileOne_4221E0`](legacy/maps.go#L202) | `p unsafe.Pointer` | `*mapio.Tile` | 203 `nox_xxx_tileFreeTileOne_4221E0 #1` |

### `legacy/network.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Sub_4196D0`](legacy/network.go#L221) | `a1 unsafe.Pointer` | `*server.ObjectTeam` | 222 `sub_4196D0 #1` |
| [`Sub_4196D0`](legacy/network.go#L221) | `a2 unsafe.Pointer` | `*server.Team` | 222 `sub_4196D0 #2` |
| [`Nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch`](legacy/network.go#L224) | `a6 unsafe.Pointer` | `*server.PlayerUpdateData` | 225 `nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch #6` |

### `legacy/noxstring_va.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_46DC30`](legacy/noxstring_va.go#L84) | `a1 int32` | `*nox_window` | 87 `sub_46DC00 #1` |

### `legacy/quest.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Nox_xxx_playerRespawnItem_4EF750`](legacy/quest.go#L71) | `a3 unsafe.Pointer` | `*server.ModifierInitData` | 72 `nox_xxx_playerRespawnItem_4EF750 #3` |
| [`Nox_xxx_modifSetItemAttrs_4E4990`](legacy/quest.go#L74) | `a2 unsafe.Pointer` | `*server.ModifierInitData` | 75 `nox_xxx_modifSetItemAttrs_4E4990 #2` |

### `legacy/server.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`Sub_519710`](legacy/server.go#L145) | `a1 unsafe.Pointer` | `*server.PlayerUpdateData` | 146 `sub_519710 #1` |
| [`Sub_4DF120`](legacy/server.go#L250) | `a1 unsafe.Pointer` | `*server.Wall` | 251 `sub_4DF120 #1` |
| [`Sub_4DF180`](legacy/server.go#L253) | `a1 unsafe.Pointer` | `*server.Wall` | 254 `sub_4DF180 #1` |

### `legacy/tier2a.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_xxx_updateSpellIcons_45DDF0`](legacy/tier2a.go#L74) | `a1 int32` | `*quickBar` | 77 `nox_xxx_updateSpellIconDir_45DE10 #2` |
| [`sub_487090`](legacy/tier2a.go#L110) | `a1 **uint32` | `*listNode` | 111 `nox_common_list_remove_425920 #1` |

### `legacy/tier2b.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`sub_544740`](legacy/tier2b.go#L17) | `a1 int32` | `*server.Object` | 17 `sub_534750 #1` |
| [`sub_544750`](legacy/tier2b.go#L19) | `a1 int32` | `*server.Object` | 19 `sub_534780 #1` |
| [`nox_xxx_mobActionReturnToHome_544920`](legacy/tier2b.go#L21) | `a1 int32` | `*server.Object` | 21 `sub_534750 #1` |
| [`sub_544930`](legacy/tier2b.go#L23) | `a1 int32` | `*server.Object` | 23 `sub_534780 #1` |
| [`sub_544940`](legacy/tier2b.go#L25) | `a1 int32` | `*server.Object` | 25 `sub_534780 #1` |
| [`sub_5456B0`](legacy/tier2b.go#L32) | `a1 int32` | `*server.Object` | 32 `sub_534750 #1` |
| [`sub_5456C0`](legacy/tier2b.go#L34) | `a1 int32` | `*server.Object` | 34 `sub_534780 #1` |
| [`sub_546410`](legacy/tier2b.go#L53) | `a1 int32` | `*server.Object` | 53 `sub_534780 #1` |
| [`sub_546420`](legacy/tier2b.go#L55) | `a1 int32` | `*server.Object` | 55 `sub_534780 #1` |

### `legacy/xfer_host.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`(legacyXFerHost).SetNPCColor`](legacy/xfer_host.go#L372) | `rgb unsafe.Pointer` | `*server.Color3` | 373 `nox_xxx_setNPCColor_4E4A90 #3` |

### `lists.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_common_list_getNextSafe_4258A0`](lists.go#L79) | `list unsafe.Pointer` | `*listItem` | 83 `nox_common_list_getNext_425940 #1` |

### `maps.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`nox_server_mapRWObjectData_504CF0_Write`](maps.go#L417) | `a2 unsafe.Pointer` | `*image.Point` | 421 `sub_4280E0 #2` |
| [`nox_server_mapRWObjectData_504CF0`](maps.go#L473) | `ptr unsafe.Pointer` | `*image.Point` | 486 `nox_server_mapRWObjectData_504CF0_Write #2` |

## Test forwarding

These test parameters reach a typed use through another function, often the production function under test.

### `legacy/ctest_defend_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_itemApplyDefendEffect2_4E1320`](legacy/ctest_defend_test.go#L9) | `a1 int32` | `*server.Object` | 10 `nox_xxx_itemApplyDefendEffect2_4E1320 #1` |

### `legacy/ctest_game1_1_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_418830`](legacy/ctest_game1_1_test.go#L9) | `a1 int32` | `*teamSlotRec` | 10 `sub_418830 #1` |
| [`ctest_nox_xxx_teamCheckSmth_418C60`](legacy/ctest_game1_1_test.go#L13) | `a1 int32` | `*server.Team` | 14 `nox_xxx_teamCheckSmth_418C60 #1` |
| [`ctest_nox_xxx_servObjectHasTeam_419130`](legacy/ctest_game1_1_test.go#L21) | `a1 int32` | `*server.ObjectTeam` | 22 `nox_xxx_servObjectHasTeam_419130 #1` |
| [`ctest_nox_xxx_servCompareTeams_419150`](legacy/ctest_game1_1_test.go#L25) | `a1 int32` | `*server.ObjectTeam` | 26 `nox_xxx_servCompareTeams_419150 #1` |
| [`ctest_nox_xxx_servCompareTeams_419150`](legacy/ctest_game1_1_test.go#L25) | `a2 int32` | `*server.ObjectTeam` | 26 `nox_xxx_servCompareTeams_419150 #2` |
| [`ctest_sub_422140`](legacy/ctest_game1_1_test.go#L29) | `a1 int32` | `*server.Player` | 30 `sub_422140 #1` |
| [`ctest_nox_xxx_setNPCVoiceSet_424320`](legacy/ctest_game1_1_test.go#L37) | `a1 int32` | `*server.Object` | 38 `nox_xxx_setNPCVoiceSet_424320 #1` |
| [`ctest_sub_4254A0`](legacy/ctest_game1_1_test.go#L41) | `a1 int32` | `*bitStream` | 42 `sub_4254A0 #1` |
| [`ctest_sub_425500`](legacy/ctest_game1_1_test.go#L49) | `a1 int32` | `*bitStream` | 50 `sub_425500 #1` |
| [`ctest_sub_425520`](legacy/ctest_game1_1_test.go#L53) | `a1 int32` | `*bitStream` | 54 `sub_425520 #1` |
| [`ctest_sub_425770`](legacy/ctest_game1_1_test.go#L61) | `a1 unsafe.Pointer` | `*listNode` | 62 `sub_425770 #1` |
| [`ctest_sub_4258C0`](legacy/ctest_game1_1_test.go#L65) | `a1 unsafe.Pointer` | `*listNode` | 66 `sub_4258C0 #1` |
| [`ctest_sub_425900`](legacy/ctest_game1_1_test.go#L69) | `a1 unsafe.Pointer` | `*listNode` | 70 `sub_425900 #1` |
| [`ctest_sub_425900`](legacy/ctest_game1_1_test.go#L69) | `a2 unsafe.Pointer` | `*listNode` | 70 `sub_425900 #2` |
| [`ctest_nox_common_list_remove_425920`](legacy/ctest_game1_1_test.go#L73) | `a1 unsafe.Pointer` | `*listNode` | 74 `nox_common_list_remove_425920 #1` |
| [`ctest_sub_425960`](legacy/ctest_game1_1_test.go#L77) | `a1 int32` | `*listNode` | 78 `sub_425960 #1` |

### `legacy/ctest_game1_2_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_428170`](legacy/ctest_game1_2_test.go#L9) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 10 `sub_428170 #1` |
| [`ctest_sub_435120`](legacy/ctest_game1_2_test.go#L21) | `a1 unsafe.Pointer` | `*paletteRGBXGame12` | 22 `sub_435120 #1` |
| [`ctest_sub_435120`](legacy/ctest_game1_2_test.go#L21) | `a2 unsafe.Pointer` | `*paletteRGBGame12` | 22 `sub_435120 #2` |
| [`ctest_sub_435150`](legacy/ctest_game1_2_test.go#L25) | `a1 unsafe.Pointer` | `*paletteRGBGame12` | 26 `sub_435150 #1` |
| [`ctest_sub_435150`](legacy/ctest_game1_2_test.go#L25) | `a2 unsafe.Pointer` | `*paletteRGBXGame12` | 26 `sub_435150 #2` |
| [`ctest_nox_xxx_wnd_46AD60`](legacy/ctest_game1_2_test.go#L41) | `a1 int32` | `*gui.Window` | 42 `nox_xxx_wnd_46AD60 #1` |
| [`ctest_nox_xxx_wndClearFlag_46AD80`](legacy/ctest_game1_2_test.go#L45) | `a1 int32` | `*gui.Window` | 46 `nox_xxx_wndClearFlag_46AD80 #1` |
| [`ctest_nox_xxx_wndGetFlags_46ADA0`](legacy/ctest_game1_2_test.go#L49) | `a1 int32` | `*gui.Window` | 50 `nox_xxx_wndGetFlags_46ADA0 #1` |
| [`ctest_nox_xxx_wnd_46B280`](legacy/ctest_game1_2_test.go#L53) | `a1 int32` | `*gui.Window` | 54 `nox_xxx_wnd_46B280 #1` |

### `legacy/ctest_game2_1_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4622E0`](legacy/ctest_game2_1_test.go#L9) | `a1 int32` | `*client.Drawable` | 10 `sub_4622E0 #1` |
| [`ctest_sub_46AE10`](legacy/ctest_game2_1_test.go#L37) | `a1 int32` | `*gui.Window` | 38 `sub_46AE10 #1` |
| [`ctest_nox_xxx_wndSetOffsetMB_46AE40`](legacy/ctest_game2_1_test.go#L41) | `a1 int32` | `*gui.Window` | 42 `nox_xxx_wndSetOffsetMB_46AE40 #1` |
| [`ctest_nox_xxx_wndSetIcon_46AE60`](legacy/ctest_game2_1_test.go#L45) | `a1 int32` | `*gui.Window` | 46 `nox_xxx_wndSetIcon_46AE60 #1` |
| [`ctest_nox_xxx_wndSetIconLit_46AEA0`](legacy/ctest_game2_1_test.go#L49) | `a1 int32` | `*gui.Window` | 50 `nox_xxx_wndSetIconLit_46AEA0 #1` |
| [`ctest_sub_46AEC0`](legacy/ctest_game2_1_test.go#L53) | `a1 int32` | `*gui.Window` | 54 `sub_46AEC0 #1` |
| [`ctest_sub_46AF40`](legacy/ctest_game2_1_test.go#L57) | `a1 unsafe.Pointer` | `*gui.Window` | 58 `sub_46AF40 #1` |

### `legacy/ctest_game2_2_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4794D0`](legacy/ctest_game2_2_test.go#L9) | `a1 int32` | `*shopGridSlot281` | 10 `sub_4794D0 #1` |
| [`ctest_nox_xxx_spriteChangeLightColor_484BE0`](legacy/ctest_game2_2_test.go#L25) | `a1 unsafe.Pointer` | `*spriteLightColorGame22` | 26 `nox_xxx_spriteChangeLightColor_484BE0 #1` |
| [`ctest_sub_486640`](legacy/ctest_game2_2_test.go#L29) | `a1 unsafe.Pointer` | `*interp.TimerGroup` | 30 `sub_486640 #1` |
| [`ctest_sub_487D00`](legacy/ctest_game2_2_test.go#L41) | `a1 unsafe.Pointer` | `*AudioFormat` | 42 `sub_487D00 #1` |
| [`ctest_sub_487D60`](legacy/ctest_game2_2_test.go#L45) | `a1 int32` | `*AudioFormat` | 46 `sub_487D60 #1` |

### `legacy/ctest_game2_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_450960`](legacy/ctest_game2_test.go#L17) | `a1 unsafe.Pointer` | `*sortKey12Game2` | 18 `sub_450960 #1` |
| [`ctest_sub_450960`](legacy/ctest_game2_test.go#L17) | `a2 unsafe.Pointer` | `*sortKey12Game2` | 18 `sub_450960 #2` |
| [`ctest_sub_4526D0`](legacy/ctest_game2_test.go#L21) | `a1 int32` | `*nox_audio_voice_t` | 22 `sub_4526D0 #1` |
| [`ctest_sub_452E90`](legacy/ctest_game2_test.go#L25) | `a2 int32` | `*soundInstance` | 26 `sub_452E90 #2` |
| [`ctest_sub_452F10`](legacy/ctest_game2_test.go#L33) | `a1 int32` | `*soundInstance` | 34 `sub_452F10 #1` |
| [`ctest_nox_xxx_spriteSetActiveMB_45A990_drawable`](legacy/ctest_game2_test.go#L69) | `a1 int32` | `*client.Drawable` | 70 `nox_xxx_spriteSetActiveMB_45A990_drawable #1` |
| [`ctest_nox_xxx_spriteSetFrameMB_45AB80`](legacy/ctest_game2_test.go#L73) | `a1 int32` | `*client.Drawable` | 74 `nox_xxx_spriteSetFrameMB_45AB80 #1` |
| [`ctest_sub_45F500`](legacy/ctest_game2_test.go#L89) | `a2 int32` | `*quickBar` | 90 `sub_45F500 #2` |

### `legacy/ctest_game3_1_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4BC720`](legacy/ctest_game3_1_test.go#L9) | `a1 int32` | `*monsterGenRec` | 10 `sub_4BC720 #1` |
| [`ctest_sub_4BD650`](legacy/ctest_game3_1_test.go#L29) | `a1 int32` | `*refCountRec` | 30 `sub_4BD650 #1` |
| [`ctest_sub_4BD660`](legacy/ctest_game3_1_test.go#L33) | `a1 int32` | `*refCountRec` | 34 `sub_4BD660 #1` |
| [`ctest_sub_4BD680`](legacy/ctest_game3_1_test.go#L37) | `a1 int32` | `*refCountRec` | 38 `sub_4BD680 #1` |
| [`ctest_sub_4BDB20`](legacy/ctest_game3_1_test.go#L45) | `a1 int32` | `*nox_audio_voice_t` | 46 `sub_4BDB20 #1` |
| [`ctest_sub_4BDB30`](legacy/ctest_game3_1_test.go#L49) | `a1 int32` | `*nox_audio_voice_t` | 50 `sub_4BDB30 #1` |
| [`ctest_sub_4BDC00`](legacy/ctest_game3_1_test.go#L53) | `a1 int32` | `*voiceRangeRec` | 54 `sub_4BDC00 #1` |
| [`ctest_sub_4C1710`](legacy/ctest_game3_1_test.go#L65) | `a1 int32` | `*shopGridSlot281` | 66 `sub_4C1710 #1` |
| [`ctest_sub_4C1760`](legacy/ctest_game3_1_test.go#L69) | `a1 int32` | `*shopGridSlot281` | 70 `sub_4C1760 #1` |
| [`ctest_sub_4C18E0`](legacy/ctest_game3_1_test.go#L73) | `a2 unsafe.Pointer` | `*shopItemSlot` | 74 `sub_4C18E0 #2` |
| [`ctest_sub_4C3210`](legacy/ctest_game3_1_test.go#L89) | `a1 int32` | `*slotClearRec` | 90 `sub_4C3210 #1` |
| [`ctest_sub_4CAF80`](legacy/ctest_game3_1_test.go#L93) | `a1 int32` | `*sliderRec` | 94 `sub_4CAF80 #1` |

### `legacy/ctest_game3_2_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4CE340`](legacy/ctest_game3_2_test.go#L9) | `a2 int32` | `*accRec` | 10 `sub_4CE340 #2` |
| [`ctest_sub_4D3C80`](legacy/ctest_game3_2_test.go#L17) | `a1 unsafe.Pointer` | `*mapCorners` | 18 `sub_4D3C80 #1` |
| [`ctest_sub_4D60E0`](legacy/ctest_game3_2_test.go#L25) | `a1 int32` | `*server.Object` | 26 `sub_4D60E0 #1` |
| [`ctest_sub_4D6130`](legacy/ctest_game3_2_test.go#L29) | `a1 int32` | `*server.Object` | 30 `sub_4D6130 #1` |
| [`ctest_sub_4D6170`](legacy/ctest_game3_2_test.go#L33) | `a1 int32` | `*server.Object` | 34 `sub_4D6170 #1` |
| [`ctest_sub_4D61B0`](legacy/ctest_game3_2_test.go#L37) | `a1 int32` | `*server.Object` | 38 `sub_4D61B0 #1` |
| [`ctest_sub_4D61F0`](legacy/ctest_game3_2_test.go#L41) | `a1 int32` | `*server.Object` | 42 `sub_4D61F0 #1` |
| [`ctest_nox_xxx_changeScore_4D8E90`](legacy/ctest_game3_2_test.go#L45) | `a1 int32` | `*server.Object` | 46 `nox_xxx_changeScore_4D8E90 #1` |
| [`ctest_nox_xxx_playerSubLessons_4D8EC0`](legacy/ctest_game3_2_test.go#L49) | `a1 int32` | `*server.Object` | 50 `nox_xxx_playerSubLessons_4D8EC0 #1` |
| [`ctest_sub_4DA5C0`](legacy/ctest_game3_2_test.go#L53) | `a1 int32` | `*server.Object` | 54 `sub_4DA5C0 #1` |
| [`ctest_sub_4DA660`](legacy/ctest_game3_2_test.go#L57) | `a1 int32` | `*server.Object` | 58 `sub_4DA660 #1` |
| [`ctest_nox_xxx_netNewPlayerMakePacket_4DDA90`](legacy/ctest_game3_2_test.go#L61) | `a1 unsafe.Pointer` | `*newPlayerPacket` | 62 `nox_xxx_netNewPlayerMakePacket_4DDA90 #1` |
| [`ctest_nox_xxx_inversionEffect_4E03D0`](legacy/ctest_game3_2_test.go#L65) | `a1 int32` | `*spellEffectArg` | 66 `nox_xxx_inversionEffect_4E03D0 #1` |
| [`ctest_nox_xxx_gripEffect_4E0480`](legacy/ctest_game3_2_test.go#L69) | `a1 int32` | `*spellEffectArg` | 70 `nox_xxx_gripEffect_4E0480 #1` |
| [`ctest_sub_4E1400`](legacy/ctest_game3_2_test.go#L73) | `a1 int32` | `*server.Object` | 74 `sub_4E1400 #1` |
| [`ctest_sub_4E1400`](legacy/ctest_game3_2_test.go#L73) | `a2 unsafe.Pointer` | `*server.Object` | 74 `sub_4E1400 #2` |
| [`ctest_sub_4E1470`](legacy/ctest_game3_2_test.go#L77) | `a1 int32` | `*server.Object` | 78 `sub_4E1470 #1` |

### `legacy/ctest_game3_3_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4E7700`](legacy/ctest_game3_3_test.go#L33) | `a1 int32` | `*server.Object` | 34 `sub_4E7700 #1` |
| [`ctest_nox_xxx_inventoryGetFirst_4E7980`](legacy/ctest_game3_3_test.go#L37) | `a1 int32` | `*server.Object` | 38 `nox_xxx_inventoryGetFirst_4E7980 #1` |
| [`ctest_nox_xxx_inventoryGetNext_4E7990`](legacy/ctest_game3_3_test.go#L41) | `a1 int32` | `*server.Object` | 42 `nox_xxx_inventoryGetNext_4E7990 #1` |
| [`ctest_sub_4E7BC0`](legacy/ctest_game3_3_test.go#L45) | `a1 int32` | `*server.Object` | 46 `sub_4E7BC0 #1` |
| [`ctest_nox_xxx_unitCountSlaves_4E7CF0`](legacy/ctest_game3_3_test.go#L49) | `a1 int32` | `*server.Object` | 50 `nox_xxx_unitCountSlaves_4E7CF0 #1` |
| [`ctest_nox_xxx_inventoryCountObjects_4E7D30`](legacy/ctest_game3_3_test.go#L53) | `a1 int32` | `*server.Object` | 54 `nox_xxx_inventoryCountObjects_4E7D30 #1` |
| [`ctest_sub_4E7DE0`](legacy/ctest_game3_3_test.go#L57) | `a1 int32` | `*server.Object` | 58 `sub_4E7DE0 #1` |
| [`ctest_nox_xxx_collidePentagram_4EAB20`](legacy/ctest_game3_3_test.go#L61) | `a1 int32` | `*server.Object` | 62 `nox_xxx_collidePentagram_4EAB20 #1` |
| [`ctest_nox_xxx_collideSign_4EAB40`](legacy/ctest_game3_3_test.go#L65) | `a1 int32` | `*server.Object` | 66 `nox_xxx_collideSign_4EAB40 #1` |
| [`ctest_nox_xxx_collideSign_4EAB40`](legacy/ctest_game3_3_test.go#L65) | `a2 int32` | `*server.Object` | 66 `nox_xxx_collideSign_4EAB40 #2` |
| [`ctest_nox_xxx_playerObserverFindGoodSlave2_4EC3E0`](legacy/ctest_game3_3_test.go#L69) | `a1 int32` | `*server.Object` | 70 `nox_xxx_playerObserverFindGoodSlave2_4EC3E0 #1` |
| [`ctest_nox_xxx_playerObserverFindGoodSlave_4EC420`](legacy/ctest_game3_3_test.go#L73) | `a1 int32` | `*server.Object` | 74 `nox_xxx_playerObserverFindGoodSlave_4EC420 #1` |
| [`ctest_sub_4ECDE0`](legacy/ctest_game3_3_test.go#L81) | `a1 unsafe.Pointer` | `*legacyChain` | 82 `sub_4ECDE0 #1` |
| [`ctest_sub_4ECDE0`](legacy/ctest_game3_3_test.go#L81) | `a2 int32` | `*legacyLink` | 82 `sub_4ECDE0 #2` |
| [`ctest_sub_4ECE10`](legacy/ctest_game3_3_test.go#L85) | `a1 unsafe.Pointer` | `*legacyChain` | 86 `sub_4ECE10 #1` |
| [`ctest_sub_4ECE10`](legacy/ctest_game3_3_test.go#L85) | `a2 int32` | `*legacyLink` | 86 `sub_4ECE10 #2` |
| [`ctest_nox_xxx_unitDropCheckSome_4EDCD0`](legacy/ctest_game3_3_test.go#L89) | `a1 int32` | `*server.Object` | 90 `nox_xxx_unitDropCheckSome_4EDCD0 #1` |
| [`ctest_nox_xxx_unitDropCheckSome_4EDCD0`](legacy/ctest_game3_3_test.go#L89) | `a2 int32` | `*server.Object` | 90 `nox_xxx_unitDropCheckSome_4EDCD0 #2` |
| [`ctest_nox_xxx_playerHP_4EE730`](legacy/ctest_game3_3_test.go#L93) | `a1 int32` | `*server.Object` | 94 `nox_xxx_playerHP_4EE730 #1` |
| [`ctest_nox_xxx_unitGetMaxHP_4EE7A0`](legacy/ctest_game3_3_test.go#L101) | `a1 int32` | `*server.Object` | 102 `nox_xxx_unitGetMaxHP_4EE7A0 #1` |
| [`ctest_nox_xxx_unitSetMaxHP_4EE7C0`](legacy/ctest_game3_3_test.go#L105) | `a1 int32` | `*server.Object` | 106 `nox_xxx_unitSetMaxHP_4EE7C0 #1` |
| [`ctest_nox_xxx_unitGetOldMana_4EEC80`](legacy/ctest_game3_3_test.go#L109) | `a1 int32` | `*server.Object` | 110 `nox_xxx_unitGetOldMana_4EEC80 #1` |
| [`ctest_nox_xxx_playerGetMaxMana_4EECB0`](legacy/ctest_game3_3_test.go#L113) | `a1 int32` | `*server.Object` | 114 `nox_xxx_playerGetMaxMana_4EECB0 #1` |
| [`ctest_nox_xxx_playerSetMaxMana_4EECD0`](legacy/ctest_game3_3_test.go#L117) | `a1 int32` | `*server.Object` | 118 `nox_xxx_playerSetMaxMana_4EECD0 #1` |
| [`ctest_nox_xxx_unitSparkInit_4F0390`](legacy/ctest_game3_3_test.go#L121) | `a1 int32` | `*server.Object` | 122 `nox_xxx_unitSparkInit_4F0390 #1` |
| [`ctest_nox_xxx_unitBoulderInit_4F0420`](legacy/ctest_game3_3_test.go#L125) | `a1 unsafe.Pointer` | `*server.Object` | 126 `nox_xxx_unitBoulderInit_4F0420 #1` |

### `legacy/ctest_game3_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4A4800`](legacy/ctest_game3_test.go#L13) | `a1 int32` | `*gui.ScrollListBoxData` | 14 `sub_4A4800 #1` |
| [`ctest_getPlayerClassFromObjPtr`](legacy/ctest_game3_test.go#L25) | `a1 int32` | `*server.Object` | 26 `getPlayerClassFromObjPtr #1` |
| [`ctest_sub_413F60`](legacy/ctest_game3_test.go#L33) | `a1 unsafe.Pointer` | `*sortKey80Game3` | 34 `sub_413F60 #1` |
| [`ctest_sub_413F60`](legacy/ctest_game3_test.go#L33) | `a2 unsafe.Pointer` | `*sortKey80Game3` | 34 `sub_413F60 #2` |

### `legacy/ctest_game4_1_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_509FF0`](legacy/ctest_game4_1_test.go#L9) | `a1 int32` | `*objSlotGame41` | 10 `sub_509FF0 #1` |
| [`ctest_nox_xxx_mobActionGet_50A020`](legacy/ctest_game4_1_test.go#L17) | `a1 int32` | `*server.Object` | 18 `nox_xxx_mobActionGet_50A020 #1` |
| [`ctest_nox_xxx_monsterIsActionScheduled_50A090`](legacy/ctest_game4_1_test.go#L21) | `a1 int32` | `*server.Object` | 22 `nox_xxx_monsterIsActionScheduled_50A090 #1` |
| [`ctest_sub_511CB0`](legacy/ctest_game4_1_test.go#L25) | `a1 unsafe.Pointer` | `*legacyChain` | 26 `sub_511CB0 #1` |
| [`ctest_sub_511CB0`](legacy/ctest_game4_1_test.go#L25) | `a2 int32` | `*legacyLink` | 26 `sub_511CB0 #2` |
| [`ctest_sub_511CE0`](legacy/ctest_game4_1_test.go#L29) | `a1 unsafe.Pointer` | `*legacyChain` | 30 `sub_511CE0 #1` |
| [`ctest_sub_511CE0`](legacy/ctest_game4_1_test.go#L29) | `a2 int32` | `*legacyLink` | 30 `sub_511CE0 #2` |
| [`ctest_sub_515C80`](legacy/ctest_game4_1_test.go#L33) | `a1 int32` | `*server.Object` | 34 `sub_515C80 #1` |
| [`ctest_sub_51D300`](legacy/ctest_game4_1_test.go#L37) | `a1 int32` | `*server.Waypoint` | 38 `sub_51D300 #1` |
| [`ctest_sub_51D300`](legacy/ctest_game4_1_test.go#L37) | `a2 int32` | `*server.Waypoint` | 38 `sub_51D300 #2` |
| [`ctest_sub_545790`](legacy/ctest_game4_1_test.go#L41) | `a1 int32` | `*server.Object` | 42 `sub_545790 #1` |
| [`ctest_sub_5457C0`](legacy/ctest_game4_1_test.go#L45) | `a1 int32` | `*server.Object` | 46 `sub_5457C0 #1` |
| [`ctest_sub_545B00`](legacy/ctest_game4_1_test.go#L49) | `a1 int32` | `*server.MonsterUpdateData` | 50 `sub_545B00 #1` |
| [`ctest_sub_5485B0`](legacy/ctest_game4_1_test.go#L53) | `a1 int32` | `*server.Object` | 54 `sub_5485B0 #1` |
| [`ctest_sub_5485B0`](legacy/ctest_game4_1_test.go#L53) | `a2 int32` | `*server.Object` | 54 `sub_5485B0 #2` |
| [`ctest_nox_xxx_createTrigger_54CA60`](legacy/ctest_game4_1_test.go#L61) | `a1 int32` | `*server.Object` | 62 `nox_xxx_createTrigger_54CA60 #1` |
| [`ctest_nox_xxx_createMonsterGen_54CA90`](legacy/ctest_game4_1_test.go#L65) | `a1 int32` | `*server.Object` | 66 `nox_xxx_createMonsterGen_54CA90 #1` |
| [`ctest_nox_xxx_createRewardMarker_54CAC0`](legacy/ctest_game4_1_test.go#L69) | `a1 int32` | `*server.Object` | 70 `nox_xxx_createRewardMarker_54CAC0 #1` |

### `legacy/ctest_game4_2_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_522300`](legacy/ctest_game4_2_test.go#L17) | `a1 int32` | `*server.Object` | 18 `sub_522300 #1` |
| [`ctest_sub_522300`](legacy/ctest_game4_2_test.go#L17) | `a2 unsafe.Pointer` | `*server.Object` | 18 `sub_522300 #2` |
| [`ctest_sub_528950`](legacy/ctest_game4_2_test.go#L45) | `a1 int32` | `*server.Object` | 46 `sub_528950 #1` |
| [`ctest_sub_52BA70`](legacy/ctest_game4_2_test.go#L53) | `a1 int32` | `*server.Object` | 54 `sub_52BA70 #1` |
| [`ctest_nox_xxx_isObjectMovable_52E020`](legacy/ctest_game4_2_test.go#L57) | `a1 int32` | `*server.Object` | 58 `nox_xxx_isObjectMovable_52E020 #1` |
| [`ctest_sub_52F650`](legacy/ctest_game4_2_test.go#L61) | `a1 int32` | `*server.DurSpell` | 62 `sub_52F650 #1` |

### `legacy/ctest_game4_3_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_530250`](legacy/ctest_game4_3_test.go#L9) | `a1 int32` | `*server.DurSpell` | 10 `sub_530250 #1` |
| [`ctest_sub_5319E0`](legacy/ctest_game4_3_test.go#L17) | `a1 int32` | `*server.DurSpell` | 18 `sub_5319E0 #1` |
| [`ctest_sub_534020`](legacy/ctest_game4_3_test.go#L21) | `a1 int32` | `*server.Object` | 22 `sub_534020 #1` |
| [`ctest_nox_xxx_monsterCanShoot_534280`](legacy/ctest_game4_3_test.go#L25) | `a1 int32` | `*server.Object` | 26 `nox_xxx_monsterCanShoot_534280 #1` |
| [`ctest_nox_xxx_monsterHasShield_5342C0`](legacy/ctest_game4_3_test.go#L29) | `a1 int32` | `*server.Object` | 30 `nox_xxx_monsterHasShield_5342C0 #1` |
| [`ctest_sub_534340`](legacy/ctest_game4_3_test.go#L37) | `a1 int32` | `*server.Object` | 38 `sub_534340 #1` |
| [`ctest_sub_534710`](legacy/ctest_game4_3_test.go#L41) | `a1 int32` | `*server.Object` | 42 `sub_534710 #1` |
| [`ctest_sub_534750`](legacy/ctest_game4_3_test.go#L45) | `a1 int32` | `*server.Object` | 46 `sub_534750 #1` |
| [`ctest_sub_534780`](legacy/ctest_game4_3_test.go#L49) | `a1 int32` | `*server.Object` | 50 `sub_534780 #1` |
| [`ctest_sub_5347C0`](legacy/ctest_game4_3_test.go#L57) | `a1 int32` | `*server.Object` | 58 `sub_5347C0 #1` |
| [`ctest_nox_xxx_isNotPoisoned_5347F0`](legacy/ctest_game4_3_test.go#L61) | `a1 int32` | `*server.Object` | 62 `nox_xxx_isNotPoisoned_5347F0 #1` |
| [`ctest_sub_537580`](legacy/ctest_game4_3_test.go#L65) | `a1 int32` | `*server.Object` | 66 `sub_537580 #1` |
| [`ctest_sub_537750`](legacy/ctest_game4_3_test.go#L69) | `a1 int32` | `*server.Object` | 70 `sub_537750 #1` |
| [`ctest_sub_53B300`](legacy/ctest_game4_3_test.go#L73) | `a1 int32` | `*server.Object` | 74 `sub_53B300 #1` |
| [`ctest_nox_xxx_rechargeItem_53C520`](legacy/ctest_game4_3_test.go#L77) | `a1 int32` | `*server.Object` | 78 `nox_xxx_rechargeItem_53C520 #1` |
| [`ctest_nox_xxx_armorHaveSameSubclass_53E7B0`](legacy/ctest_game4_3_test.go#L81) | `a1 int32` | `*server.Object` | 82 `nox_xxx_armorHaveSameSubclass_53E7B0 #1` |
| [`ctest_nox_xxx_armorHaveSameSubclass_53E7B0`](legacy/ctest_game4_3_test.go#L81) | `a2 int32` | `*server.Object` | 82 `nox_xxx_armorHaveSameSubclass_53E7B0 #2` |
| [`ctest_sub_5408A0`](legacy/ctest_game4_3_test.go#L85) | `a1 int32` | `*server.Object` | 86 `sub_5408A0 #1` |
| [`ctest_sub_544F70`](legacy/ctest_game4_3_test.go#L93) | `a1 int32` | `*server.Object` | 94 `sub_544F70 #1` |

### `legacy/ctest_game4_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_equipedItemByCode_4F7920`](legacy/ctest_game4_test.go#L9) | `a1 int32` | `*server.Object` | 10 `nox_xxx_equipedItemByCode_4F7920 #1` |
| [`ctest_nox_xxx_unitGetStrength_4F9FD0`](legacy/ctest_game4_test.go#L21) | `a1 int32` | `*server.Object` | 22 `nox_xxx_unitGetStrength_4F9FD0 #1` |
| [`ctest_nox_xxx_playerGetGold_4FA6B0`](legacy/ctest_game4_test.go#L25) | `a1 int32` | `*server.Object` | 26 `nox_xxx_playerGetGold_4FA6B0 #1` |
| [`ctest_nox_xxx_mobMorphFromPlayer_4FAAC0`](legacy/ctest_game4_test.go#L33) | `a1 unsafe.Pointer` | `*server.Object` | 34 `nox_xxx_mobMorphFromPlayer_4FAAC0 #1` |
| [`ctest_nox_xxx_mobMorphToPlayer_4FAAF0`](legacy/ctest_game4_test.go#L37) | `a1 unsafe.Pointer` | `*server.Object` | 38 `nox_xxx_mobMorphToPlayer_4FAAF0 #1` |
| [`ctest_nox_xxx_monsterActionToPlrState_4FABC0`](legacy/ctest_game4_test.go#L41) | `a1 int32` | `*server.Object` | 42 `nox_xxx_monsterActionToPlrState_4FABC0 #1` |
| [`ctest_sub_5049C0`](legacy/ctest_game4_test.go#L57) | `a1 int32` | `*server.Object` | 58 `sub_5049C0 #1` |
| [`ctest_sub_5049E0`](legacy/ctest_game4_test.go#L61) | `a1 int32` | `*nextLink4Game4` | 62 `sub_5049E0 #1` |

### `legacy/ctest_game5_2_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_netGetUnitCodeCli_578B00`](legacy/ctest_game5_2_test.go#L17) | `a1 int32` | `*client.Drawable` | 18 `nox_xxx_netGetUnitCodeCli_578B00 #1` |
| [`ctest_nox_xxx_waypointNext_579870`](legacy/ctest_game5_2_test.go#L29) | `a1 int32` | `*server.Waypoint` | 30 `nox_xxx_waypointNext_579870 #1` |
| [`ctest_sub_5798A0`](legacy/ctest_game5_2_test.go#L33) | `a1 int32` | `*server.Waypoint` | 34 `sub_5798A0 #1` |
| [`ctest_nox_xxx_cliGenerateAlias_57B9A0`](legacy/ctest_game5_2_test.go#L45) | `a1 int32` | `*aliasEntGame52` | 46 `nox_xxx_cliGenerateAlias_57B9A0 #1` |
| [`ctest_sub_57BA10`](legacy/ctest_game5_2_test.go#L49) | `a1 int32` | `*aliasEntGame52` | 50 `sub_57BA10 #1` |
| [`ctest_nox_server_getNextMapGroup_57C090`](legacy/ctest_game5_2_test.go#L53) | `a1 int32` | `*mapGroupNextGame52` | 54 `nox_server_getNextMapGroup_57C090 #1` |

### `legacy/ctest_globals1_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_tileFreeTileOne_4221E0`](legacy/ctest_globals1_test.go#L165) | `a1 unsafe.Pointer` | `*mapio.Tile` | 166 `nox_xxx_tileFreeTileOne_4221E0 #1` |
| [`ctest_nox_xxx_polygon_420CD0`](legacy/ctest_globals1_test.go#L193) | `a1 unsafe.Pointer` | `*mapio.PolygonVertex` | 194 `nox_xxx_polygon_420CD0 #1` |
| [`ctest_sub_4210E0`](legacy/ctest_globals1_test.go#L205) | `a1 int32` | `*mapio.MapPolygon` | 206 `sub_4210E0 #1` |
| [`ctest_sub_424CB0`](legacy/ctest_globals1_test.go#L221) | `a1 int32` | `*nox_object_t` | 222 `sub_424CB0 #1` |
| [`ctest_sub_421040`](legacy/ctest_globals1_test.go#L225) | `a1 int32` | `*mapio.MapPolygon` | 226 `sub_421040 #1` |

### `legacy/ctest_globals2_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_42A0F0`](legacy/ctest_globals2_test.go#L177) | `a1 int32` | `*server.Wall` | 178 `sub_42A0F0 #1` |
| [`ctest_sub_437320`](legacy/ctest_globals2_test.go#L189) | `a1 int32` | `*wndColorEntry2` | 190 `sub_437320 #1` |

### `legacy/ctest_globals3_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_451FE0`](legacy/ctest_globals3_test.go#L89) | `a1 int32` | `*soundInstance` | 90 `sub_451FE0 #1` |
| [`ctest_sub_4522A0`](legacy/ctest_globals3_test.go#L109) | `a1 int32` | `*soundEvent` | 110 `sub_4522A0 #1` |

### `legacy/ctest_globals5_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4876A0`](legacy/ctest_globals5_test.go#L137) | `a1 unsafe.Pointer` | `*listNode` | 138 `sub_4876A0 #1` |

### `legacy/ctest_globals6_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_548830`](legacy/ctest_globals6_test.go#L245) | `a1 int32` | `*doorListNode6` | 246 `sub_548830 #1` |
| [`ctest_nox_xxx_spriteScanForShield_4B81E0`](legacy/ctest_globals6_test.go#L281) | `a1 int32` | `*client.Drawable` | 282 `nox_xxx_spriteScanForShield_4B81E0 #1` |
| [`ctest_sub_4C5020`](legacy/ctest_globals6_test.go#L289) | `a1 int32` | `*pairPkt6` | 290 `sub_4C5020 #1` |

### `legacy/ctest_globals7_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4C1BC0`](legacy/ctest_globals7_test.go#L177) | `a1 int32` | `*pkt4C1BC0` | 178 `sub_4C1BC0 #1` |
| [`ctest_nox_xxx_sentryUpdateList_510FD0`](legacy/ctest_globals7_test.go#L185) | `a1 unsafe.Pointer` | `*server.Object` | 186 `nox_xxx_sentryUpdateList_510FD0 #1` |

### `legacy/ctest_globals8_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_tileFreeTile_422200`](legacy/ctest_globals8_test.go#L141) | `a1 int32` | `*mapio.Tile` | 142 `nox_xxx_tileFreeTile_422200 #1` |

### `legacy/ctest_globals9_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_spellBoxPointToWnd_45DE60`](legacy/ctest_globals9_test.go#L29) | `a1 int32` | `*quickBar` | 30 `nox_xxx_spellBoxPointToWnd_45DE60 #1` |
| [`ctest_sub_463370`](legacy/ctest_globals9_test.go#L33) | `a1 unsafe.Pointer` | `*nox_window` | 34 `sub_463370 #1` |
| [`ctest_sub_479BE0`](legacy/ctest_globals9_test.go#L37) | `a1 unsafe.Pointer` | `*nox_window` | 38 `sub_479BE0 #1` |
| [`ctest_nox_xxx_wndScrollBoxDraw_4B5620`](legacy/ctest_globals9_test.go#L45) | `a1 unsafe.Pointer` | `*nox_window` | 46 `nox_xxx_wndScrollBoxDraw_4B5620 #1` |
| [`ctest_sub_548860`](legacy/ctest_globals9_test.go#L53) | `a1 int32` | `*server.Object` | 54 `sub_548860 #1` |
| [`ctest_nox_xxx_wndPointInWnd_46AAB0`](legacy/ctest_globals9_test.go#L57) | `a1 unsafe.Pointer` | `*nox_window` | 58 `nox_xxx_wndPointInWnd_46AAB0 #1` |
| [`ctest_sub_5375A0`](legacy/ctest_globals9_test.go#L81) | `a1 int32` | `*server.Object` | 82 `sub_5375A0 #1` |

### `legacy/ctest_globals10_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4798A0`](legacy/ctest_globals10_test.go#L61) | `a1 unsafe.Pointer` | `*int2` | 62 `sub_4798A0 #1` |
| [`ctest_sub_47FCE0`](legacy/ctest_globals10_test.go#L65) | `a1 unsafe.Pointer` | `*drawQuadSrc` | 66 `sub_47FCE0 #1` |

### `legacy/ctest_globals11_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4623E0`](legacy/ctest_globals11_test.go#L25) | `a1 unsafe.Pointer` | `*client.Drawable`<br>`*drawableLinks11` | 26 `sub_4623E0 #1` |

### `legacy/ctest_globals12_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_500790`](legacy/ctest_globals12_test.go#L73) | `a1 unsafe.Pointer` | `*nox_journalQuest_t` | 74 `sub_500790 #1` |
| [`ctest_nox_xxx_unitAddToList_5048A0`](legacy/ctest_globals12_test.go#L81) | `a1 int32` | `*server.Object` | 82 `nox_xxx_unitAddToList_5048A0 #1` |

### `legacy/ctest_globals14_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_520EA0`](legacy/ctest_globals14_test.go#L65) | `a1 int32` | `*mapgen.Theme` | 66 `sub_520EA0 #1` |
| [`ctest_sub_4289D0`](legacy/ctest_globals14_test.go#L69) | `a1 unsafe.Pointer` | `*scoreReportBufs14` | 70 `sub_4289D0 #1` |

### `legacy/ctest_globals16_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_431700`](legacy/ctest_globals16_test.go#L49) | `a1 unsafe.Pointer` | `*nox_screenParticle` | 50 `sub_431700 #1` |
| [`ctest_sub_50E140`](legacy/ctest_globals16_test.go#L97) | `a1 int32` | `*server.Object` | 98 `sub_50E140 #1` |

### `legacy/ctest_globals19_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_543E60`](legacy/ctest_globals19_test.go#L21) | `a1 int32` | `*subtileNode` | 22 `sub_543E60 #1` |
| [`ctest_nox_xxx_tile_543C50`](legacy/ctest_globals19_test.go#L25) | `a1 unsafe.Pointer` | `*subtileNode` | 26 `nox_xxx_tile_543C50 #1` |
| [`ctest_sub_51DA70`](legacy/ctest_globals19_test.go#L29) | `a3 int32` | `*tilePlacement` | 30 `sub_51DA70 #3` |
| [`ctest_sub_543BC0`](legacy/ctest_globals19_test.go#L33) | `a5 int32` | `*tilePlacement` | 34 `sub_543BC0 #5` |

### `legacy/ctest_globals20_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_ItemIsDroppable_53EBF0`](legacy/ctest_globals20_test.go#L29) | `a1 int32` | `*server.Object` | 30 `nox_xxx_ItemIsDroppable_53EBF0 #1` |
| [`ctest_sub_53EC80`](legacy/ctest_globals20_test.go#L33) | `a1 int32` | `*server.Object` | 34 `sub_53EC80 #1` |
| [`ctest_sub_4C2DD0`](legacy/ctest_globals20_test.go#L45) | `a1 int32` | `*summonSlotRec` | 46 `sub_4C2DD0 #1` |
| [`ctest_sub_4C2D90`](legacy/ctest_globals20_test.go#L57) | `a1 int32` | `*summonSlotRec` | 58 `sub_4C2D90 #1` |

### `legacy/ctest_globals21_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_504A10`](legacy/ctest_globals21_test.go#L33) | `a1 int32` | `*server.Object` | 34 `sub_504A10 #1` |

### `legacy/ctest_globals24_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_46AD20`](legacy/ctest_globals24_test.go#L117) | `a1 unsafe.Pointer` | `*nox_window` | 118 `sub_46AD20 #1` |
| [`ctest_sub_4A61E0`](legacy/ctest_globals24_test.go#L125) | `a1 unsafe.Pointer` | `*windowWidgetInt24` | 126 `sub_4A61E0 #1` |

### `legacy/ctest_globals27_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_506A20`](legacy/ctest_globals27_test.go#L21) | `a2 int32` | `*server.Object` | 22 `sub_506A20 #2` |
| [`ctest_sub_506DE0`](legacy/ctest_globals27_test.go#L29) | `a1 int32` | `*server.Object` | 30 `sub_506DE0 #1` |
| [`ctest_sub_506B00`](legacy/ctest_globals27_test.go#L33) | `a2 int32` | `*server.Object` | 34 `sub_506B00 #2` |
| [`ctest_sub_506D00`](legacy/ctest_globals27_test.go#L37) | `a1 int32` | `*server.Object` | 38 `sub_506D00 #1` |
| [`ctest_sub_506E50`](legacy/ctest_globals27_test.go#L41) | `a1 int32` | `*server.Object` | 42 `sub_506E50 #1` |
| [`ctest_sub_506B80`](legacy/ctest_globals27_test.go#L45) | `a2 int32` | `*server.Object` | 46 `sub_506B80 #2` |

### `legacy/ctest_globals28_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4D6A20`](legacy/ctest_globals28_test.go#L9) | `a2 int32` | `*server.Object` | 10 `sub_4D6A20 #2` |
| [`ctest_nox_xxx_netReportObjectPoison_4D7F40`](legacy/ctest_globals28_test.go#L29) | `a1 int32` | `*server.Object` | 30 `nox_xxx_netReportObjectPoison_4D7F40 #1` |
| [`ctest_nox_xxx_netReportObjectPoison_4D7F40`](legacy/ctest_globals28_test.go#L29) | `a2 unsafe.Pointer` | `*nox_object_t` | 30 `nox_xxx_netReportObjectPoison_4D7F40 #2` |
| [`ctest_nox_xxx_netReportAnimFrame_4D81F0`](legacy/ctest_globals28_test.go#L33) | `a2 unsafe.Pointer` | `*server.Object` | 34 `nox_xxx_netReportAnimFrame_4D81F0 #2` |
| [`ctest_nox_xxx_netReportXStatus_4D8230`](legacy/ctest_globals28_test.go#L37) | `a2 unsafe.Pointer` | `*server.Object` | 38 `nox_xxx_netReportXStatus_4D8230 #2` |
| [`ctest_nox_xxx_netReportPlrStatus_4D8270`](legacy/ctest_globals28_test.go#L41) | `a1 int32` | `*server.Object` | 42 `nox_xxx_netReportPlrStatus_4D8270 #1` |
| [`ctest_nox_xxx_netReportTotalHealth_4D85C0`](legacy/ctest_globals28_test.go#L53) | `a2 unsafe.Pointer` | `*server.Object` | 54 `nox_xxx_netReportTotalHealth_4D85C0 #2` |
| [`ctest_nox_xxx_netReportUnitCurrentHP_4D8620`](legacy/ctest_globals28_test.go#L57) | `a2 unsafe.Pointer` | `*server.Object` | 58 `nox_xxx_netReportUnitCurrentHP_4D8620 #2` |
| [`ctest_nox_xxx_netSendTeam_4D8670`](legacy/ctest_globals28_test.go#L61) | `a2 unsafe.Pointer` | `*server.Object` | 62 `nox_xxx_netSendTeam_4D8670 #2` |
| [`ctest_nox_xxx_netReportStamina_4D8800`](legacy/ctest_globals28_test.go#L73) | `a2 int32` | `*server.Object` | 74 `nox_xxx_netReportStamina_4D8800 #2` |
| [`ctest_sub_4D8840`](legacy/ctest_globals28_test.go#L77) | `a2 int32` | `*server.Object` | 78 `sub_4D8840 #2` |
| [`ctest_sub_4D8870`](legacy/ctest_globals28_test.go#L81) | `a2 int32` | `*server.Object` | 82 `sub_4D8870 #2` |
| [`ctest_nox_xxx_servSendStats_4D8990`](legacy/ctest_globals28_test.go#L85) | `a2 int32` | `*server.Object` | 86 `nox_xxx_servSendStats_4D8990 #2` |
| [`ctest_nox_xxx_netSendDMWinner_4D8B90`](legacy/ctest_globals28_test.go#L97) | `a1 int32` | `*server.Object` | 98 `nox_xxx_netSendDMWinner_4D8B90 #1` |
| [`ctest_nox_xxx_netSendDMTeamWinner_4D8BF0`](legacy/ctest_globals28_test.go#L101) | `a1 int32` | `*server.Team` | 102 `nox_xxx_netSendDMTeamWinner_4D8BF0 #1` |
| [`ctest_nox_xxx_netFlagballWinner_4D8C40`](legacy/ctest_globals28_test.go#L105) | `a1 int32` | `*server.Team` | 106 `nox_xxx_netFlagballWinner_4D8C40 #1` |
| [`ctest_nox_xxx_netFlagWinner_4D8C40_4D8C80`](legacy/ctest_globals28_test.go#L109) | `a1 int32` | `*server.Team` | 110 `nox_xxx_netFlagWinner_4D8C40_4D8C80 #1` |
| [`ctest_nox_xxx_scavengerHuntReport_4D8CD0`](legacy/ctest_globals28_test.go#L113) | `a1 int32` | `*server.Object` | 114 `nox_xxx_scavengerHuntReport_4D8CD0 #1` |

### `legacy/ctest_globals29_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_netReportEnchant_4D8F90`](legacy/ctest_globals29_test.go#L9) | `a2 unsafe.Pointer` | `*server.Object` | 10 `nox_xxx_netReportEnchant_4D8F90 #2` |
| [`ctest_nox_xxx_netReportObjHidden_4D8FD0`](legacy/ctest_globals29_test.go#L13) | `a2 unsafe.Pointer` | `*server.Object` | 14 `nox_xxx_netReportObjHidden_4D8FD0 #2` |
| [`ctest_nox_xxx_netFxShield_0_4D9200`](legacy/ctest_globals29_test.go#L17) | `a2 int32` | `*server.Object` | 18 `nox_xxx_netFxShield_0_4D9200 #2` |
| [`ctest_nox_xxx_netSendUnMonitorCrea_4D92A0`](legacy/ctest_globals29_test.go#L21) | `a2 unsafe.Pointer` | `*nox_object_t` | 22 `nox_xxx_netSendUnMonitorCrea_4D92A0 #2` |
| [`ctest_nox_xxx_netReportStatsSpeed_4D9360`](legacy/ctest_globals29_test.go#L25) | `a2 unsafe.Pointer` | `*nox_object_t` | 26 `nox_xxx_netReportStatsSpeed_4D9360 #2` |
| [`ctest_nox_xxx_netSendJournalUpdate_4D9500`](legacy/ctest_globals29_test.go#L37) | `a2 int32` | `*nox_playerInfo_journal` | 38 `nox_xxx_netSendJournalUpdate_4D9500 #2` |
| [`ctest_nox_xxx_netSendSecondaryWeapon_4D9670`](legacy/ctest_globals29_test.go#L57) | `a2 unsafe.Pointer` | `*nox_object_t` | 58 `nox_xxx_netSendSecondaryWeapon_4D9670 #2` |
| [`ctest_nox_xxx_netMsgLastQuiver_4D96B0`](legacy/ctest_globals29_test.go#L61) | `a2 unsafe.Pointer` | `*nox_object_t` | 62 `nox_xxx_netMsgLastQuiver_4D96B0 #2` |
| [`ctest_nox_xxx_netFriendAddRemove_4D97A0`](legacy/ctest_globals29_test.go#L69) | `a2 unsafe.Pointer` | `*nox_object_t` | 70 `nox_xxx_netFriendAddRemove_4D97A0 #2` |
| [`ctest_sub_4D9D60`](legacy/ctest_globals29_test.go#L89) | `a2 int32` | `*server.Object` | 90 `sub_4D9D60 #2` |
| [`ctest_sub_4D9DF0`](legacy/ctest_globals29_test.go#L93) | `a2 int32` | `*server.Object` | 94 `sub_4D9DF0 #2` |
| [`ctest_sub_4D9E30`](legacy/ctest_globals29_test.go#L97) | `a2 int32` | `*server.Object` | 98 `sub_4D9E30 #2` |

### `legacy/ctest_globals30_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_netChangeTeamID_419090`](legacy/ctest_globals30_test.go#L13) | `a1 int32` | `*server.Team` | 14 `nox_xxx_netChangeTeamID_419090 #1` |
| [`ctest_nox_xxx_netSendRewardNotify_4FAD50`](legacy/ctest_globals30_test.go#L17) | `a1 int32` | `*server.Object` | 18 `nox_xxx_netSendRewardNotify_4FAD50 #1` |
| [`ctest_nox_xxx_netSendRewardNotify_4FAD50`](legacy/ctest_globals30_test.go#L17) | `a3 int32` | `*server.Object` | 18 `nox_xxx_netSendRewardNotify_4FAD50 #3` |
| [`ctest_sub_4FADD0`](legacy/ctest_globals30_test.go#L21) | `a1 int32` | `*server.Object` | 22 `sub_4FADD0 #1` |
| [`ctest_nox_xxx_netObjectOutOfSight_528A60`](legacy/ctest_globals30_test.go#L29) | `a2 unsafe.Pointer` | `*nox_object_t` | 30 `nox_xxx_netObjectOutOfSight_528A60 #2` |
| [`ctest_nox_xxx_netObjectInShadows_528A90`](legacy/ctest_globals30_test.go#L33) | `a2 unsafe.Pointer` | `*nox_object_t` | 34 `nox_xxx_netObjectInShadows_528A90 #2` |
| [`ctest_nox_xxx_netNotifyPlayerDied_54DF00`](legacy/ctest_globals30_test.go#L37) | `a1 int32` | `*server.Object` | 38 `nox_xxx_netNotifyPlayerDied_54DF00 #1` |
| [`ctest_nox_xxx_netAbilityReport_4D8060`](legacy/ctest_globals30_test.go#L41) | `a1 int32` | `*server.Object` | 42 `nox_xxx_netAbilityReport_4D8060 #1` |
| [`ctest_nox_xxx_netReportGuideAward_4D8000`](legacy/ctest_globals30_test.go#L45) | `a1 int32` | `*server.Object` | 46 `nox_xxx_netReportGuideAward_4D8000 #1` |
| [`ctest_nox_xxx_netSendSpellAward_4D7F90`](legacy/ctest_globals30_test.go#L49) | `a1 int32` | `*server.Object` | 50 `nox_xxx_netSendSpellAward_4D7F90 #1` |

### `legacy/ctest_globals35_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_netSendInterestingId_4D7BE0`](legacy/ctest_globals35_test.go#L9) | `a1 int32` | `*server.Object` | 10 `nox_xxx_netSendInterestingId_4D7BE0 #1` |

### `legacy/ctest_globals36_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4D82F0`](legacy/ctest_globals36_test.go#L13) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 14 `sub_4D82F0 #2` |
| [`ctest_nox_xxx_netReportEquip_4D8540`](legacy/ctest_globals36_test.go#L17) | `a2 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 18 `nox_xxx_netReportEquip_4D8540 #2` |
| [`ctest_nox_xxx_netMonitorCreature_4D9250`](legacy/ctest_globals36_test.go#L29) | `a2 int32` | `*server.Object` | 30 `nox_xxx_netMonitorCreature_4D9250 #2` |
| [`ctest_nox_xxx_netReportMana_4D8930`](legacy/ctest_globals36_test.go#L33) | `a2 int32` | `*server.Object` | 34 `nox_xxx_netReportMana_4D8930 #2` |
| [`ctest_nox_xxx_netReportTotalMana_4D88C0`](legacy/ctest_globals36_test.go#L37) | `a2 int32` | `*server.Object` | 38 `nox_xxx_netReportTotalMana_4D88C0 #2` |

### `legacy/ctest_globals37_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_netReportTeamBase_4D92D0`](legacy/ctest_globals37_test.go#L9) | `a2 int32` | `*server.Object` | 10 `nox_xxx_netReportTeamBase_4D92D0 #2` |
| [`ctest_nox_xxx_wallSendDestroyed_4DF0A0`](legacy/ctest_globals37_test.go#L13) | `a1 int32` | `*server.Wall` | 14 `nox_xxx_wallSendDestroyed_4DF0A0 #1` |
| [`ctest_nox_xxx_sendAllPlayerIDs_4DE270`](legacy/ctest_globals37_test.go#L17) | `a1 int32` | `*server.Player` | 18 `nox_xxx_sendAllPlayerIDs_4DE270 #1` |
| [`ctest_sub_4DF120`](legacy/ctest_globals37_test.go#L21) | `a1 unsafe.Pointer` | `*server.Wall` | 22 `sub_4DF120 #1` |
| [`ctest_sub_4DF180`](legacy/ctest_globals37_test.go#L25) | `a1 unsafe.Pointer` | `*server.Wall` | 26 `sub_4DF180 #1` |

### `legacy/ctest_globals38_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4E8390`](legacy/ctest_globals38_test.go#L9) | `a1 int32` | `*server.Object` | 10 `sub_4E8390 #1` |

### `legacy/ctest_globals39_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4EF6F0`](legacy/ctest_globals39_test.go#L17) | `a1 int32` | `*server.Object` | 18 `sub_4EF6F0 #1` |
| [`ctest_nox_xxx_unitIsCrown_4E7BE0`](legacy/ctest_globals39_test.go#L21) | `a1 int32` | `*server.Object` | 22 `nox_xxx_unitIsCrown_4E7BE0 #1` |
| [`ctest_nox_xxx_unitIsGameball_4E7C30`](legacy/ctest_globals39_test.go#L25) | `a1 int32` | `*server.Object` | 26 `nox_xxx_unitIsGameball_4E7C30 #1` |

### `legacy/ctest_globals40_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4EB9B0`](legacy/ctest_globals40_test.go#L21) | `a1 int32` | `*server.Object` | 22 `sub_4EB9B0 #1` |
| [`ctest_sub_4EB9B0`](legacy/ctest_globals40_test.go#L21) | `a2 int32` | `*nox_object_t` | 22 `sub_4EB9B0 #2` |
| [`ctest_sub_4ECBD0`](legacy/ctest_globals40_test.go#L37) | `a1 int32` | `*server.Object` | 38 `sub_4ECBD0 #1` |

### `legacy/ctest_globals41_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4F7DB0`](legacy/ctest_globals41_test.go#L17) | `a1 int32` | `*server.Object` | 18 `sub_4F7DB0 #1` |
| [`ctest_sub_500CA0`](legacy/ctest_globals41_test.go#L21) | `a2 int32` | `*server.Object` | 22 `sub_500CA0 #2` |

### `legacy/ctest_globals42_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_506C90`](legacy/ctest_globals42_test.go#L9) | `a2 int32` | `*server.Object` | 10 `sub_506C90 #2` |

### `legacy/ctest_globals43_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_509D80`](legacy/ctest_globals43_test.go#L37) | `a1 int32` | `*server.Player` | 38 `sub_509D80 #1` |

### `legacy/ctest_globals44_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_sendAllClientStatus_4175C0`](legacy/ctest_globals44_test.go#L21) | `a1 int32` | `*server.Player` | 22 `nox_xxx_sendAllClientStatus_4175C0 #1` |
| [`ctest_nox_xxx_comJournalEntryUpdate_427720`](legacy/ctest_globals44_test.go#L29) | `a1 int32` | `*server.Object` | 30 `nox_xxx_comJournalEntryUpdate_427720 #1` |

### `legacy/ctest_globals47_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_unitIsMimic_534840`](legacy/ctest_globals47_test.go#L9) | `a1 int32` | `*server.Object` | 10 `nox_xxx_unitIsMimic_534840 #1` |
| [`ctest_nox_xxx_unitIsPlant_534A10`](legacy/ctest_globals47_test.go#L13) | `a1 int32` | `*server.Object` | 14 `nox_xxx_unitIsPlant_534A10 #1` |
| [`ctest_nox_xxx_unitIsZombie_534A40`](legacy/ctest_globals47_test.go#L17) | `a1 int32` | `*server.Object` | 18 `nox_xxx_unitIsZombie_534A40 #1` |
| [`ctest_nox_xxx_unitIsMagicMissile_540B60`](legacy/ctest_globals47_test.go#L21) | `a1 int32` | `*server.Object` | 22 `nox_xxx_unitIsMagicMissile_540B60 #1` |
| [`ctest_sub_532880`](legacy/ctest_globals47_test.go#L29) | `a1 int32` | `*server.Object` | 30 `sub_532880 #1` |

### `legacy/ctest_globals48_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_52CE60`](legacy/ctest_globals48_test.go#L9) | `a1 int32` | `*server.Object`<br>`*objOwner48` | 10 `sub_52CE60 #1` |
| [`ctest_nox_xxx_mapCountWallsMB_51DEA0`](legacy/ctest_globals48_test.go#L21) | `a1 int32` | `*server.Wall` | 22 `nox_xxx_mapCountWallsMB_51DEA0 #1` |

### `legacy/ctest_globals51_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_457120`](legacy/ctest_globals51_test.go#L37) | `a1 int32` | `*server.Team` | 38 `sub_457120 #1` |
| [`ctest_sub_479880`](legacy/ctest_globals51_test.go#L93) | `a1 unsafe.Pointer` | `*int2` | 94 `sub_479880 #1` |

### `legacy/ctest_globals52_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_mapGetTypeMB_4CFFA0`](legacy/ctest_globals52_test.go#L13) | `a1 unsafe.Pointer` | `*mapHeader52` | 14 `nox_xxx_mapGetTypeMB_4CFFA0 #1` |
| [`ctest_sub_4CFFC0`](legacy/ctest_globals52_test.go#L17) | `a1 int32` | `*mapListItem52` | 18 `sub_4CFFC0 #1` |
| [`ctest_sub_4E6BD0`](legacy/ctest_globals52_test.go#L113) | `a1 int32` | `*server.Object` | 114 `sub_4E6BD0 #1` |

### `legacy/ctest_globals53_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_xferDirectionToAngle_509E00`](legacy/ctest_globals53_test.go#L13) | `a1 unsafe.Pointer` | `*xfer.Int2` | 14 `nox_xxx_xferDirectionToAngle_509E00 #1` |
| [`ctest_sub_51D2C0`](legacy/ctest_globals53_test.go#L25) | `a1 int32` | `*server.Waypoint` | 26 `sub_51D2C0 #1` |
| [`ctest_sub_51D2C0`](legacy/ctest_globals53_test.go#L25) | `a2 int32` | `*server.Waypoint` | 26 `sub_51D2C0 #2` |

### `legacy/ctest_globals55_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4F0490`](legacy/ctest_globals55_test.go#L13) | `a1 int32` | `*server.Object` | 14 `sub_4F0490 #1` |
| [`ctest_sub_435690`](legacy/ctest_globals55_test.go#L53) | `a1 unsafe.Pointer` | `*pair55` | 54 `sub_435690 #1` |

### `legacy/ctest_globals56_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_469B90`](legacy/ctest_globals56_test.go#L29) | `a1 unsafe.Pointer` | `*rgb56` | 30 `sub_469B90 #1` |

### `legacy/ctest_globals57_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_54E730`](legacy/ctest_globals57_test.go#L9) | `a1 int32` | `*server.Object` | 10 `sub_54E730 #1` |
| [`ctest_sub_54E730`](legacy/ctest_globals57_test.go#L9) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 10 `sub_54E730 #2` |
| [`ctest_sub_54E6F0`](legacy/ctest_globals57_test.go#L13) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 14 `sub_54E6F0 #1` |
| [`ctest_sub_54E6F0`](legacy/ctest_globals57_test.go#L13) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 14 `sub_54E6F0 #2` |
| [`ctest_sub_519710`](legacy/ctest_globals57_test.go#L17) | `a1 unsafe.Pointer` | `*server.PlayerUpdateData` | 18 `sub_519710 #1` |

### `legacy/ctest_globals58_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_53E2D0`](legacy/ctest_globals58_test.go#L17) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 18 `sub_53E2D0 #1` |
| [`ctest_sub_550480`](legacy/ctest_globals58_test.go#L21) | `a1 int32` | `*server.Object` | 22 `sub_550480 #1` |
| [`ctest_nox_xxx_playerCanTalkMB_57A160`](legacy/ctest_globals58_test.go#L25) | `a1 int32` | `*server.Player` | 26 `nox_xxx_playerCanTalkMB_57A160 #1` |

### `legacy/ctest_globals59_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_532040`](legacy/ctest_globals59_test.go#L33) | `a1 int32` | `*server.Object` | 34 `sub_532040 #1` |
| [`ctest_sub_532040`](legacy/ctest_globals59_test.go#L33) | `a2 int32` | `*server.MonsterUpdateData` | 34 `sub_532040 #2` |
| [`ctest_sub_4EA2C0`](legacy/ctest_globals59_test.go#L37) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 38 `sub_4EA2C0 #1` |
| [`ctest_sub_4EA2C0`](legacy/ctest_globals59_test.go#L37) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 38 `sub_4EA2C0 #2` |
| [`ctest_nox_xxx_playerAimsAtEnemy_4F9DC0`](legacy/ctest_globals59_test.go#L53) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 54 `nox_xxx_playerAimsAtEnemy_4F9DC0 #1` |

### `legacy/ctest_globals65_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_mapWall_426A80`](legacy/ctest_globals65_test.go#L25) | `a1 unsafe.Pointer` | `*mapPoint` | 26 `nox_xxx_mapWall_426A80 #1` |

### `legacy/ctest_globals66_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4F7CE0`](legacy/ctest_globals66_test.go#L9) | `a1 int32` | `*server.Object` | 10 `sub_4F7CE0 #1` |
| [`ctest_nox_xxx_updateOneSecondDie_53CB60`](legacy/ctest_globals66_test.go#L17) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_updateOneSecondDie_53CB60 #1` |
| [`ctest_nox_xxx_updateSelfDestruct_53CC90`](legacy/ctest_globals66_test.go#L21) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 22 `nox_xxx_updateSelfDestruct_53CC90 #1` |
| [`ctest_nox_xxx_updateExpire_53DB00`](legacy/ctest_globals66_test.go#L25) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 26 `nox_xxx_updateExpire_53DB00 #1` |
| [`ctest_nox_xxx_initChest_4F0400`](legacy/ctest_globals66_test.go#L45) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 46 `nox_xxx_initChest_4F0400 #1` |
| [`ctest_nox_xxx_breakInit_4F0570`](legacy/ctest_globals66_test.go#L49) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 50 `nox_xxx_breakInit_4F0570 #1` |

### `legacy/ctest_globals67_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_teamCompare2_419180`](legacy/ctest_globals67_test.go#L9) | `a1 unsafe.Pointer` | `*server.ObjectTeam` | 10 `nox_xxx_teamCompare2_419180 #1` |
| [`ctest_sub_4F0450`](legacy/ctest_globals67_test.go#L29) | `a1 int32` | `*server.Object` | 30 `sub_4F0450 #1` |

### `legacy/ctest_globals68_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_52F1D0`](legacy/ctest_globals68_test.go#L9) | `a1 int32` | `*trapSpell` | 10 `sub_52F1D0 #1` |

### `legacy/ctest_globals69_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_495FC0`](legacy/ctest_globals69_test.go#L17) | `a1 unsafe.Pointer` | `*client.DrawableFX` | 18 `sub_495FC0 #1` |
| [`ctest_sub_51A500`](legacy/ctest_globals69_test.go#L57) | `a1 int32` | `*server.Object` | 58 `sub_51A500 #1` |

### `legacy/ctest_globals70_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_530270`](legacy/ctest_globals70_test.go#L33) | `a1 int32` | `*server.DurSpell` | 34 `sub_530270 #1` |

### `legacy/ctest_globals73_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updateUndeadKiller_53E190`](legacy/ctest_globals73_test.go#L25) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 26 `nox_xxx_updateUndeadKiller_53E190 #1` |

### `legacy/ctest_globals74_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_421160`](legacy/ctest_globals74_test.go#L9) | `a1 int32` | `*mapio.MapPolygon` | 10 `sub_421160 #1` |
| [`ctest_sub_4211D0`](legacy/ctest_globals74_test.go#L13) | `a1 int32` | `*mapio.MapPolygon` | 14 `sub_4211D0 #1` |
| [`ctest_sub_425E90`](legacy/ctest_globals74_test.go#L49) | `a1 unsafe.Pointer` | `*server.Player` | 50 `sub_425E90 #1` |
| [`ctest_sub_425ED0`](legacy/ctest_globals74_test.go#L53) | `a1 int32` | `*server.Player` | 54 `sub_425ED0 #1` |

### `legacy/ctest_globals75_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4FB000`](legacy/ctest_globals75_test.go#L9) | `a1 int32` | `*server.Object` | 10 `sub_4FB000 #1` |
| [`ctest_sub_4FB000`](legacy/ctest_globals75_test.go#L9) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 10 `sub_4FB000 #2` |
| [`ctest_sub_41B3E0`](legacy/ctest_globals75_test.go#L13) | `a1 int32` | `*server.Object` | 14 `sub_41B3E0 #1` |
| [`ctest_sub_57ADF0`](legacy/ctest_globals75_test.go#L21) | `a1 unsafe.Pointer` | `*nox_list_item_t` | 22 `sub_57ADF0 #1` |
| [`ctest_nox_xxx_initFrog_4F03B0`](legacy/ctest_globals75_test.go#L33) | `a1 int32` | `*server.Object` | 34 `nox_xxx_initFrog_4F03B0 #1` |

### `legacy/ctest_globals76_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_createFnAnim_54CA50`](legacy/ctest_globals76_test.go#L17) | `a1 int32` | `*nox_object_t` | 18 `nox_xxx_createFnAnim_54CA50 #1` |

### `legacy/ctest_globals79_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_50E1E0`](legacy/ctest_globals79_test.go#L13) | `a1 int32` | `*server.Object` | 14 `sub_50E1E0 #1` |
| [`ctest_sub_50CAC0`](legacy/ctest_globals79_test.go#L17) | `a1 int32` | `*nox_object_t` | 18 `sub_50CAC0 #1` |
| [`ctest_sub_50CAC0`](legacy/ctest_globals79_test.go#L17) | `a2 int32` | `*nox_object_t` | 18 `sub_50CAC0 #2` |

### `legacy/ctest_globals83_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4C4EC0`](legacy/ctest_globals83_test.go#L17) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 18 `sub_4C4EC0 #1` |
| [`ctest_sub_4C4EC0`](legacy/ctest_globals83_test.go#L17) | `a2 int32` | `*client.Drawable` | 18 `sub_4C4EC0 #2` |

### `legacy/ctest_globals84_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4C2FD0`](legacy/ctest_globals84_test.go#L17) | `a1 int32` | `*summonSlotRec` | 18 `sub_4C2FD0 #1` |
| [`ctest_sub_4197C0`](legacy/ctest_globals84_test.go#L29) | `a1 unsafe.Pointer` | `*server.Team` | 30 `sub_4197C0 #1` |

### `legacy/ctest_globals86_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_54CE00`](legacy/ctest_globals86_test.go#L9) | `a1 int32` | `*server.Object` | 10 `sub_54CE00 #1` |
| [`ctest_sub_54CEE0`](legacy/ctest_globals86_test.go#L13) | `a1 int32` | `*server.Object` | 14 `sub_54CEE0 #1` |

### `legacy/ctest_globals87_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4A3090`](legacy/ctest_globals87_test.go#L9) | `a1 unsafe.Pointer` | `*listBoxState` | 10 `sub_4A3090 #1` |

### `legacy/ctest_globals88_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4DFB50`](legacy/ctest_globals88_test.go#L9) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 10 `sub_4DFB50 #2` |
| [`ctest_sub_4DFD10`](legacy/ctest_globals88_test.go#L13) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 14 `sub_4DFD10 #2` |
| [`ctest_nox_xxx_buff_4DFD80`](legacy/ctest_globals88_test.go#L17) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_buff_4DFD80 #2` |
| [`ctest_nox_xxx_checkPoisonProtectEnch_4DFDE0`](legacy/ctest_globals88_test.go#L21) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 22 `nox_xxx_checkPoisonProtectEnch_4DFDE0 #2` |
| [`ctest_sub_4E0140`](legacy/ctest_globals88_test.go#L25) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 26 `sub_4E0140 #2` |
| [`ctest_nox_xxx_diePotion_54CBB0`](legacy/ctest_globals88_test.go#L29) | `a1 int32` | `*nox_object_t` | 30 `nox_xxx_diePotion_54CBB0 #1` |
| [`ctest_nox_xxx_dieImpEgg_54CAE0`](legacy/ctest_globals88_test.go#L33) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 34 `nox_xxx_dieImpEgg_54CAE0 #1` |
| [`ctest_sub_4EAAA0`](legacy/ctest_globals88_test.go#L37) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 38 `sub_4EAAA0 #1` |
| [`ctest_sub_4EAAD0`](legacy/ctest_globals88_test.go#L41) | `a1 int32` | `*server.Object` | 42 `sub_4EAAD0 #1` |
| [`ctest_sub_4EAAD0`](legacy/ctest_globals88_test.go#L41) | `a2 int32` | `*server.Object` | 42 `sub_4EAAD0 #2` |
| [`ctest_sub_4F3DD0`](legacy/ctest_globals88_test.go#L45) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 46 `sub_4F3DD0 #1` |
| [`ctest_sub_4F3DD0`](legacy/ctest_globals88_test.go#L45) | `a2 int32` | `*nox_object_t` | 46 `sub_4F3DD0 #2` |
| [`ctest_sub_53A6C0`](legacy/ctest_globals88_test.go#L49) | `a1 int32` | `*nox_object_t` | 50 `sub_53A6C0 #1` |
| [`ctest_sub_53AAB0`](legacy/ctest_globals88_test.go#L53) | `a1 int32` | `*nox_object_t` | 54 `sub_53AAB0 #1` |

### `legacy/ctest_globals89_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_enchantItemTestInventory_4DFBB0`](legacy/ctest_globals89_test.go#L9) | `a1 int32` | `*server.Object` | 10 `nox_xxx_enchantItemTestInventory_4DFBB0 #1` |
| [`ctest_sub_4DFB80`](legacy/ctest_globals89_test.go#L13) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 14 `sub_4DFB80 #2` |
| [`ctest_nox_xxx_modifFireProtection_4DFD40`](legacy/ctest_globals89_test.go#L17) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_modifFireProtection_4DFD40 #2` |
| [`ctest_sub_4DFDB0`](legacy/ctest_globals89_test.go#L21) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 22 `sub_4DFDB0 #2` |
| [`ctest_sub_4DFE10`](legacy/ctest_globals89_test.go#L25) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 26 `sub_4DFE10 #2` |
| [`ctest_sub_4E0170`](legacy/ctest_globals89_test.go#L29) | `a2 int32` | `*server.Object` | 30 `sub_4E0170 #2` |
| [`ctest_sub_53EAE0`](legacy/ctest_globals89_test.go#L33) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 34 `sub_53EAE0 #1` |

### `legacy/ctest_globals90_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_summonCancel_5011C0`](legacy/ctest_globals90_test.go#L13) | `a1 int32` | `*summonCancel90` | 14 `nox_xxx_summonCancel_5011C0 #1` |

### `legacy/ctest_globals91_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_mobActionGetUp_534A90`](legacy/ctest_globals91_test.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_mobActionGetUp_534A90 #1` |
| [`ctest_nox_xxx_monsterShieldBlockStop_5320E0`](legacy/ctest_globals91_test.go#L13) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 14 `nox_xxx_monsterShieldBlockStop_5320E0 #1` |
| [`ctest_sub_532110`](legacy/ctest_globals91_test.go#L17) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 18 `sub_532110 #1` |
| [`ctest_sub_544D60`](legacy/ctest_globals91_test.go#L21) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 22 `sub_544D60 #1` |
| [`ctest_sub_5453E0`](legacy/ctest_globals91_test.go#L25) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 26 `sub_5453E0 #1` |
| [`ctest_nox_xxx_monsterAction_50A360`](legacy/ctest_globals91_test.go#L29) | `a1 int32` | `*server.Object` | 30 `nox_xxx_monsterAction_50A360 #1` |
| [`ctest_nox_xxx_mobActionHunt_5449D0`](legacy/ctest_globals91_test.go#L33) | `a1 int32` | `*server.Object` | 34 `nox_xxx_mobActionHunt_5449D0 #1` |
| [`ctest_nox_xxx_monsterLookAtDamager_5466B0`](legacy/ctest_globals91_test.go#L45) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 46 `nox_xxx_monsterLookAtDamager_5466B0 #1` |

### `legacy/ctest_globals92_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updateLifetime_53B8F0`](legacy/ctest_globals92_test.go#L13) | `a1 int32` | `*server.Object` | 14 `nox_xxx_updateLifetime_53B8F0 #1` |
| [`ctest_nox_xxx_collideDie_4E99B0`](legacy/ctest_globals92_test.go#L17) | `a1 int32` | `*nox_object_t` | 18 `nox_xxx_collideDie_4E99B0 #1` |
| [`ctest_nox_xxx_collideDie_4E99B0`](legacy/ctest_globals92_test.go#L17) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 18 `nox_xxx_collideDie_4E99B0 #2` |
| [`ctest_nox_xxx_updateSpark_53ADC0`](legacy/ctest_globals92_test.go#L21) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 22 `nox_xxx_updateSpark_53ADC0 #1` |
| [`ctest_nox_xxx_updateBreakAndRemove_53DC30`](legacy/ctest_globals92_test.go#L25) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 26 `nox_xxx_updateBreakAndRemove_53DC30 #1` |

### `legacy/ctest_globals93_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updateOpen_53DBB0`](legacy/ctest_globals93_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 10 `nox_xxx_updateOpen_53DBB0 #1` |
| [`ctest_nox_xxx_updateBreak_53DB30`](legacy/ctest_globals93_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 14 `nox_xxx_updateBreak_53DB30 #1` |
| [`ctest_sub_540CE0`](legacy/ctest_globals93_test.go#L17) | `a1 int32` | `*nox_object_t` | 18 `sub_540CE0 #1` |

### `legacy/ctest_globals94_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_servMarkObjAnimFrame_4E4880`](legacy/ctest_globals94_test.go#L9) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 10 `nox_xxx_servMarkObjAnimFrame_4E4880 #1` |
| [`ctest_nox_xxx_unitSetOnOff_4E4670`](legacy/ctest_globals94_test.go#L13) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 14 `nox_xxx_unitSetOnOff_4E4670 #1` |

### `legacy/ctest_globals96_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_51D9C0`](legacy/ctest_globals96_test.go#L13) | `a5 int32` | `*tilePlacement` | 14 `sub_51D9C0 #5` |
| [`ctest_nox_xxx_useByNetCode_53F8E0`](legacy/ctest_globals96_test.go#L17) | `a1 int32` | `*nox_object_t` | 18 `nox_xxx_useByNetCode_53F8E0 #1` |
| [`ctest_nox_xxx_useByNetCode_53F8E0`](legacy/ctest_globals96_test.go#L17) | `a2 int32` | `*server.Object` | 18 `nox_xxx_useByNetCode_53F8E0 #2` |

### `legacy/ctest_globals97_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_monsterPopAttackActions_5471B0`](legacy/ctest_globals97_test.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_monsterPopAttackActions_5471B0 #1` |
| [`ctest_sub_531C10`](legacy/ctest_globals97_test.go#L13) | `a1 int32` | `*nox_object_t` | 14 `sub_531C10 #1` |
| [`ctest_sub_531C10`](legacy/ctest_globals97_test.go#L13) | `a2 int32` | `*server.Object` | 14 `sub_531C10 #2` |
| [`ctest_sub_545DA0`](legacy/ctest_globals97_test.go#L17) | `a1 int32` | `*server.Object` | 18 `sub_545DA0 #1` |

### `legacy/ctest_globals98_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_server_scriptFleeFrom_515F70`](legacy/ctest_globals98_test.go#L13) | `a2 unsafe.Pointer` | `*fleeArgs98` | 14 `nox_server_scriptFleeFrom_515F70 #2` |

### `legacy/ctest_globals100_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updateTrapDoor_53DE80`](legacy/ctest_globals100_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 10 `nox_xxx_updateTrapDoor_53DE80 #1` |

### `legacy/ctest_globals101_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_npcSetItemEquipFlags_4E4B20`](legacy/ctest_globals101_test.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_npcSetItemEquipFlags_4E4B20 #1` |

### `legacy/ctest_globals102_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updateToggle_53B060`](legacy/ctest_globals102_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 10 `nox_xxx_updateToggle_53B060 #1` |
| [`ctest_nox_xxx_elevatorAud_53B490`](legacy/ctest_globals102_test.go#L13) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 14 `nox_xxx_elevatorAud_53B490 #1` |

### `legacy/ctest_globals103_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updateTrigger_53B1B0`](legacy/ctest_globals103_test.go#L9) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 10 `nox_xxx_updateTrigger_53B1B0 #1` |
| [`ctest_sub_531D50`](legacy/ctest_globals103_test.go#L13) | `a1 int32` | `*server.Object` | 14 `sub_531D50 #1` |
| [`ctest_sub_531D50`](legacy/ctest_globals103_test.go#L13) | `a2 int32` | `*server.Object` | 14 `sub_531D50 #2` |

### `legacy/ctest_globals104_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_modifSetItemAttrs_4E4990`](legacy/ctest_globals104_test.go#L9) | `a2 unsafe.Pointer` | `*server.ModifierInitData` | 10 `nox_xxx_modifSetItemAttrs_4E4990 #2` |

### `legacy/ctest_globals108_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_spellCheckSmth_4FCEF0`](legacy/ctest_globals108_test.go#L9) | `a1 int32` | `*server.Object` | 10 `nox_xxx_spellCheckSmth_4FCEF0 #1` |

### `legacy/ctest_globals109_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_collideMonsterEventProc_4E83B0`](legacy/ctest_globals109_test.go#L9) | `a1 int32` | `*server.Object` | 10 `nox_xxx_collideMonsterEventProc_4E83B0 #1` |
| [`ctest_nox_xxx_collideMonsterEventProc_4E83B0`](legacy/ctest_globals109_test.go#L9) | `a2 int32` | `*server.Object` | 10 `nox_xxx_collideMonsterEventProc_4E83B0 #2` |
| [`ctest_nox_xxx_collideMonsterGen_4EBE10`](legacy/ctest_globals109_test.go#L13) | `a1 int32` | `*server.Object` | 14 `nox_xxx_collideMonsterGen_4EBE10 #1` |
| [`ctest_nox_xxx_collideMonsterGen_4EBE10`](legacy/ctest_globals109_test.go#L13) | `a2 int32` | `*server.Object` | 14 `nox_xxx_collideMonsterGen_4EBE10 #2` |
| [`ctest_nox_xxx_netSendPlayerRespawn_4EFC30`](legacy/ctest_globals109_test.go#L17) | `a1 int32` | `*server.Object` | 18 `nox_xxx_netSendPlayerRespawn_4EFC30 #1` |

### `legacy/ctest_globals112_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4FEB60`](legacy/ctest_globals112_test.go#L17) | `a1 int32` | `*nox_object_t` | 18 `sub_4FEB60 #1` |
| [`ctest_sub_4FEB60`](legacy/ctest_globals112_test.go#L17) | `a2 int32` | `*server.Object` | 18 `sub_4FEB60 #2` |

### `legacy/ctest_globals113_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_mobGenericDeath_544C40`](legacy/ctest_globals113_test.go#L13) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 14 `nox_xxx_mobGenericDeath_544C40 #1` |

### `legacy/ctest_globals114_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_netMarkMinimapForAll_4174B0`](legacy/ctest_globals114_test.go#L9) | `a1 int32` | `*nox_object_t` | 10 `nox_xxx_netMarkMinimapForAll_4174B0 #1` |
| [`ctest_nox_xxx_netUnmarkMinimapSpec_417470`](legacy/ctest_globals114_test.go#L13) | `a1 int32` | `*nox_object_t` | 14 `nox_xxx_netUnmarkMinimapSpec_417470 #1` |
| [`ctest_nox_xxx_unitBecomePet_4E7B00`](legacy/ctest_globals114_test.go#L17) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_unitBecomePet_4E7B00 #1` |
| [`ctest_nox_xxx_unitBecomePet_4E7B00`](legacy/ctest_globals114_test.go#L17) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_unitBecomePet_4E7B00 #2` |

### `legacy/ctest_globals120_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_collideMimic_4E83D0`](legacy/ctest_globals120_test.go#L9) | `a1 int32` | `*nox_object_t` | 10 `nox_xxx_collideMimic_4E83D0 #1` |
| [`ctest_nox_xxx_collideMimic_4E83D0`](legacy/ctest_globals120_test.go#L9) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_collideMimic_4E83D0 #2` |

### `legacy/ctest_globals123_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_attribContinualReplen_4E02C0`](legacy/ctest_globals123_test.go#L13) | `a1 int32` | `*server.ModifierEff` | 14 `nox_xxx_attribContinualReplen_4E02C0 #1` |
| [`ctest_nox_xxx_attribContinualReplen_4E02C0`](legacy/ctest_globals123_test.go#L13) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 14 `nox_xxx_attribContinualReplen_4E02C0 #2` |

### `legacy/ctest_globals124_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_530100`](legacy/ctest_globals124_test.go#L9) | `a1 unsafe.Pointer` | `*server.DurSpell` | 10 `sub_530100 #1` |

### `legacy/ctest_globals127_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_clientDequip_464B70`](legacy/ctest_globals127_test.go#L9) | `a1 int32` | `*client.Drawable` | 10 `nox_xxx_clientDequip_464B70 #1` |
| [`ctest_nox_xxx_clientEquip_4623B0`](legacy/ctest_globals127_test.go#L13) | `a1 int32` | `*client.Drawable` | 14 `nox_xxx_clientEquip_4623B0 #1` |
| [`ctest_nox_xxx_clientReportSecondaryWeapon_4BF010`](legacy/ctest_globals127_test.go#L21) | `a1 int32` | `*client.Drawable` | 22 `nox_xxx_clientReportSecondaryWeapon_4BF010 #1` |
| [`ctest_nox_xxx_clientTrade_0_4C08E0`](legacy/ctest_globals127_test.go#L57) | `a1 int32` | `*client.Drawable` | 58 `nox_xxx_clientTrade_0_4C08E0 #1` |

### `legacy/ctest_globals128_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_clientUse_465C70`](legacy/ctest_globals128_test.go#L13) | `a1 int32` | `*client.Drawable` | 14 `nox_xxx_clientUse_465C70 #1` |
| [`ctest_nox_xxx_netSendReportNPC_4D93A0`](legacy/ctest_globals128_test.go#L29) | `a2 int32` | `*server.Object` | 30 `nox_xxx_netSendReportNPC_4D93A0 #2` |

### `legacy/ctest_globals129_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_netStartDurationRaySpell_4FF130`](legacy/ctest_globals129_test.go#L37) | `a1 int32` | `*server.DurSpell` | 38 `nox_xxx_netStartDurationRaySpell_4FF130 #1` |

### `legacy/ctest_globals130_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_452F50`](legacy/ctest_globals130_test.go#L17) | `a1 int32` | `*soundInstance` | 18 `sub_452F50 #1` |
| [`ctest_sub_452F80`](legacy/ctest_globals130_test.go#L21) | `a1 int32` | `*soundInstance` | 22 `sub_452F80 #1` |
| [`ctest_sub_452FE0`](legacy/ctest_globals130_test.go#L25) | `a1 int32` | `*soundInstance` | 26 `sub_452FE0 #1` |
| [`ctest_sub_452EE0`](legacy/ctest_globals130_test.go#L29) | `a1 int32` | `*soundInstance` | 30 `sub_452EE0 #1` |
| [`ctest_sub_46ACE0`](legacy/ctest_globals130_test.go#L33) | `a1 unsafe.Pointer` | `*nox_window` | 34 `sub_46ACE0 #1` |

### `legacy/ctest_globals131_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_46AEE0`](legacy/ctest_globals131_test.go#L25) | `a1 int32` | `*nox_window` | 26 `sub_46AEE0 #1` |
| [`ctest_sub_46DC00`](legacy/ctest_globals131_test.go#L29) | `a1 int32` | `*nox_window` | 30 `sub_46DC00 #1` |

### `legacy/ctest_globals134_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_419900`](legacy/ctest_globals134_test.go#L17) | `a1 int32` | `*server.Team` | 18 `sub_419900 #1` |
| [`ctest_sub_419900`](legacy/ctest_globals134_test.go#L17) | `a2 int32` | `*server.ObjectTeam` | 18 `sub_419900 #2` |
| [`ctest_sub_419960`](legacy/ctest_globals134_test.go#L21) | `a1 int32` | `*server.Team` | 22 `sub_419960 #1` |
| [`ctest_sub_419960`](legacy/ctest_globals134_test.go#L21) | `a2 int32` | `*server.ObjectTeam` | 22 `sub_419960 #2` |
| [`ctest_sub_451920`](legacy/ctest_globals134_test.go#L33) | `a1 unsafe.Pointer` | `*soundEvent` | 34 `sub_451920 #1` |
| [`ctest_sub_46AF00`](legacy/ctest_globals134_test.go#L37) | `a1 unsafe.Pointer` | `*gui.Window`<br>`*nox_window` | 38 `sub_46AF00 #1` |
| [`ctest_nox_xxx_clientSetAltWeapon_461550`](legacy/ctest_globals134_test.go#L49) | `a1 int32` | `*shopGridSlot281` | 50 `nox_xxx_clientSetAltWeapon_461550 #1` |

### `legacy/ctest_globals135_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_452690`](legacy/ctest_globals135_test.go#L25) | `a1 int32` | `*soundInstance` | 26 `sub_452690 #1` |

### `legacy/ctest_globals139_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4526F0`](legacy/ctest_globals139_test.go#L29) | `a1 int32` | `*soundHolder139` | 30 `sub_4526F0 #1` |

### `legacy/ctest_globals141_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_clientSwapQuickbarKeys_45F300`](legacy/ctest_globals141_test.go#L9) | `a1 int32` | `*quickBar` | 10 `nox_xxx_clientSwapQuickbarKeys_45F300 #1` |
| [`ctest_sub_45F390`](legacy/ctest_globals141_test.go#L13) | `a1 int32` | `*quickRow` | 14 `sub_45F390 #1` |
| [`ctest_sub_45F390`](legacy/ctest_globals141_test.go#L13) | `a2 int32` | `*quickRow` | 14 `sub_45F390 #2` |

### `legacy/ctest_globals142_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_486A10`](legacy/ctest_globals142_test.go#L17) | `a1 int32` | `*sortedNameTable142` | 18 `sub_486A10 #1` |

### `legacy/ctest_globals145_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_5365B0`](legacy/ctest_globals145_test.go#L21) | `a2 int32` | `*server.TriggerUpdateData` | 22 `sub_5365B0 #2` |
| [`ctest_nox_xxx_collideDamageLoad_536E10`](legacy/ctest_globals145_test.go#L25) | `a2 int32` | `*collideDamage145` | 26 `nox_xxx_collideDamageLoad_536E10 #2` |

### `legacy/ctest_globals146_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_536580`](legacy/ctest_globals146_test.go#L9) | `a2 int32` | `*intTriple` | 10 `sub_536580 #2` |
| [`ctest_sub_536B40`](legacy/ctest_globals146_test.go#L25) | `a2 int32` | `*nameSound` | 26 `sub_536B40 #2` |
| [`ctest_sub_5364E0`](legacy/ctest_globals146_test.go#L33) | `a2 int32` | `*wordData` | 34 `sub_5364E0 #2` |

### `legacy/ctest_globals150_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updateBlackPowderBurn_53CCB0`](legacy/ctest_globals150_test.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_updateBlackPowderBurn_53CCB0 #1` |
| [`ctest_nox_xxx_updateDeathBallFragment_53D220`](legacy/ctest_globals150_test.go#L13) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 14 `nox_xxx_updateDeathBallFragment_53D220 #1` |

### `legacy/ctest_globals151_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_ai_action_pop_532100`](legacy/ctest_globals151_test.go#L9) | `a1 int32` | `*nox_object_t` | 10 `nox_ai_action_pop_532100 #1` |
| [`ctest_sub_4F28C0`](legacy/ctest_globals151_test.go#L17) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 18 `sub_4F28C0 #1` |

### `legacy/ctest_globals154_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_54CD30`](legacy/ctest_globals154_test.go#L9) | `a1 int32` | `*server.Object` | 10 `sub_54CD30 #1` |
| [`ctest_sub_54CFB0`](legacy/ctest_globals154_test.go#L13) | `a1 int32` | `*server.Object` | 14 `sub_54CFB0 #1` |

### `legacy/ctest_globals155_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_528030`](legacy/ctest_globals155_test.go#L9) | `a1 int32` | `*server.Object` | 10 `sub_528030 #1` |

### `legacy/ctest_globals158_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_guiBottleSlotProc_471B90`](legacy/ctest_globals158_test.go#L9) | `a1 int32` | `*bottleSlotWin158` | 10 `nox_xxx_guiBottleSlotProc_471B90 #1` |
| [`ctest_sub_4AB340`](legacy/ctest_globals158_test.go#L13) | `a1 int32` | `*nox_window` | 14 `sub_4AB340 #1` |
| [`ctest_sub_46AB20`](legacy/ctest_globals158_test.go#L17) | `a1 unsafe.Pointer` | `*nox_window` | 18 `sub_46AB20 #1` |

### `legacy/ctest_globals159_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4B69F0`](legacy/ctest_globals159_test.go#L13) | `a1 int32` | `*client.Drawable` | 14 `sub_4B69F0 #1` |

### `legacy/ctest_globals163_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_476080`](legacy/ctest_globals163_test.go#L9) | `a1 unsafe.Pointer` | `*server.Wall` | 10 `sub_476080 #1` |

### `legacy/ctest_globals164_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_46DC60`](legacy/ctest_globals164_test.go#L13) | `a1 int32` | `*nox_window` | 14 `sub_46DC60 #1` |

### `legacy/ctest_globals166_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_itemCheckReadinessEffect_4E0960`](legacy/ctest_globals166_test.go#L13) | `a1 int32` | `*server.Object` | 14 `nox_xxx_itemCheckReadinessEffect_4E0960 #1` |
| [`ctest_nox_xxx_mapGenFinishSpellbook_527DB0`](legacy/ctest_globals166_test.go#L17) | `a1 int32` | `*server.Object` | 18 `nox_xxx_mapGenFinishSpellbook_527DB0 #1` |
| [`ctest_sub_527D50`](legacy/ctest_globals166_test.go#L21) | `a1 int32` | `*server.Object` | 22 `sub_527D50 #1` |

### `legacy/ctest_globals167_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_53AB90`](legacy/ctest_globals167_test.go#L17) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 18 `sub_53AB90 #1` |
| [`ctest_sub_53AB90`](legacy/ctest_globals167_test.go#L17) | `a2 int32` | `*nox_object_t` | 18 `sub_53AB90 #2` |

### `legacy/ctest_globals169_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_495B50`](legacy/ctest_globals169_test.go#L21) | `a1 unsafe.Pointer` | `*effectNode169` | 22 `sub_495B50 #1` |

### `legacy/ctest_globals170_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_pickupUse_4F34D0`](legacy/ctest_globals170_test.go#L9) | `a1 int32` | `*nox_object_t` | 10 `nox_xxx_pickupUse_4F34D0 #1` |
| [`ctest_nox_xxx_pickupUse_4F34D0`](legacy/ctest_globals170_test.go#L9) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_pickupUse_4F34D0 #2` |
| [`ctest_nox_xxx_pickupTrap_4F3510`](legacy/ctest_globals170_test.go#L13) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 14 `nox_xxx_pickupTrap_4F3510 #1` |
| [`ctest_nox_xxx_pickupTrap_4F3510`](legacy/ctest_globals170_test.go#L13) | `a2 int32` | `*nox_object_t` | 14 `nox_xxx_pickupTrap_4F3510 #2` |
| [`ctest_nox_xxx_pickupSpellbook_4F3C60`](legacy/ctest_globals170_test.go#L17) | `a1 int32` | `*nox_object_t` | 18 `nox_xxx_pickupSpellbook_4F3C60 #1` |
| [`ctest_nox_xxx_pickupSpellbook_4F3C60`](legacy/ctest_globals170_test.go#L17) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_pickupSpellbook_4F3C60 #2` |
| [`ctest_nox_xxx_pickupAbilitybook_4F3CE0`](legacy/ctest_globals170_test.go#L21) | `a1 int32` | `*nox_object_t` | 22 `nox_xxx_pickupAbilitybook_4F3CE0 #1` |
| [`ctest_nox_xxx_pickupAbilitybook_4F3CE0`](legacy/ctest_globals170_test.go#L21) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 22 `nox_xxx_pickupAbilitybook_4F3CE0 #2` |

### `legacy/ctest_globals173_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_itemApplyAttackEffect_538840`](legacy/ctest_globals173_test.go#L25) | `a1 int32` | `*server.Object` | 26 `nox_xxx_itemApplyAttackEffect_538840 #1` |
| [`ctest_nox_xxx_itemApplyPreDamageEffect_4E13B0`](legacy/ctest_globals173_test.go#L29) | `a3 int32` | `*server.Object` | 30 `nox_xxx_itemApplyPreDamageEffect_4E13B0 #3` |
| [`ctest_nox_xxx_shootApplyEffects_539F40`](legacy/ctest_globals173_test.go#L33) | `a2 int32` | `*server.Object` | 34 `nox_xxx_shootApplyEffects_539F40 #2` |
| [`ctest_nox_xxx_shootApplyEffects_539F40`](legacy/ctest_globals173_test.go#L33) | `a3 int32` | `*server.Object` | 34 `nox_xxx_shootApplyEffects_539F40 #3` |
| [`ctest_nox_xxx_useRead_53F7C0`](legacy/ctest_globals173_test.go#L37) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 38 `nox_xxx_useRead_53F7C0 #1` |
| [`ctest_nox_xxx_useRead_53F7C0`](legacy/ctest_globals173_test.go#L37) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 38 `nox_xxx_useRead_53F7C0 #2` |

### `legacy/ctest_globals176_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_collidePickup_4E8DF0`](legacy/ctest_globals176_test.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_collidePickup_4E8DF0 #1` |
| [`ctest_nox_xxx_collidePickup_4E8DF0`](legacy/ctest_globals176_test.go#L9) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_collidePickup_4E8DF0 #2` |
| [`ctest_nox_xxx_pickupFood_4F3350`](legacy/ctest_globals176_test.go#L21) | `a1 int32` | `*nox_object_t` | 22 `nox_xxx_pickupFood_4F3350 #1` |
| [`ctest_nox_xxx_pickupFood_4F3350`](legacy/ctest_globals176_test.go#L21) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 22 `nox_xxx_pickupFood_4F3350 #2` |

### `legacy/ctest_globals177_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updateSwitch_53B320`](legacy/ctest_globals177_test.go#L9) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_updateSwitch_53B320 #1` |
| [`ctest_nox_xxx_monsterMoveAudio_534030`](legacy/ctest_globals177_test.go#L13) | `a1 int32` | `*server.Object` | 14 `nox_xxx_monsterMoveAudio_534030 #1` |
| [`ctest_nox_xxx_playerPreAttackEffects_538290`](legacy/ctest_globals177_test.go#L17) | `a1 int32` | `*nox_object_t` | 18 `nox_xxx_playerPreAttackEffects_538290 #1` |
| [`ctest_nox_xxx_playerPreAttackEffects_538290`](legacy/ctest_globals177_test.go#L17) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_playerPreAttackEffects_538290 #2` |
| [`ctest_nox_xxx_playerPreAttackEffects_538290`](legacy/ctest_globals177_test.go#L17) | `a3 int32` | `*server.Object` | 18 `nox_xxx_playerPreAttackEffects_538290 #3` |
| [`ctest_nox_xxx_summonFinish_5010D0`](legacy/ctest_globals177_test.go#L21) | `a1 int32` | `*summonSpellData` | 22 `nox_xxx_summonFinish_5010D0 #1` |
| [`ctest_sub_53F830`](legacy/ctest_globals177_test.go#L25) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 26 `sub_53F830 #1` |
| [`ctest_sub_53F830`](legacy/ctest_globals177_test.go#L25) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 26 `sub_53F830 #2` |

### `legacy/ctest_globals179_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_428540`](legacy/ctest_globals179_test.go#L9) | `a1 int32` | `*textBufRec179` | 10 `sub_428540 #1` |

### `legacy/ctest_globals180_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_collideDamage_4E9430`](legacy/ctest_globals180_test.go#L39) | `a1 int32` | `*server.Object` | 40 `nox_xxx_collideDamage_4E9430 #1` |
| [`ctest_nox_xxx_collideDamage_4E9430`](legacy/ctest_globals180_test.go#L39) | `a2 int32` | `*server.Object` | 40 `nox_xxx_collideDamage_4E9430 #2` |
| [`ctest_nox_xxx_collideUndeadKiller_4EBD40`](legacy/ctest_globals180_test.go#L43) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 44 `nox_xxx_collideUndeadKiller_4EBD40 #1` |
| [`ctest_nox_xxx_collideUndeadKiller_4EBD40`](legacy/ctest_globals180_test.go#L43) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 44 `nox_xxx_collideUndeadKiller_4EBD40 #2` |
| [`ctest_nox_xxx_collideMonsterArrow_4EB800`](legacy/ctest_globals180_test.go#L47) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 48 `nox_xxx_collideMonsterArrow_4EB800 #1` |
| [`ctest_nox_xxx_collideMonsterArrow_4EB800`](legacy/ctest_globals180_test.go#L47) | `a2 int32` | `*server.Object` | 48 `nox_xxx_collideMonsterArrow_4EB800 #2` |

### `legacy/ctest_globals181_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4F2700`](legacy/ctest_globals181_test.go#L21) | `a1 int32` | `*server.Object` | 22 `sub_4F2700 #1` |

### `legacy/ctest_globals183_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4BD8C0`](legacy/ctest_globals183_test.go#L65) | `a1 int32` | `*nox_audio_voice_t` | 66 `sub_4BD8C0 #1` |
| [`ctest_sub_4BD940`](legacy/ctest_globals183_test.go#L69) | `a1 int32` | `*nox_audio_voice_t`<br>`*audio.Voice` | 70 `sub_4BD940 #1` |
| [`ctest_sub_4BDA80`](legacy/ctest_globals183_test.go#L77) | `a1 int32` | `*nox_audio_voice_t` | 78 `sub_4BDA80 #1` |

### `legacy/ctest_globals186_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_51B860`](legacy/ctest_globals186_test.go#L17) | `a1 int32` | `*nox_object_t` | 18 `sub_51B860 #1` |
| [`ctest_OnLibraryNotice_420`](legacy/ctest_globals186_test.go#L21) | `a1 uint32` | `*nox_object_t`<br>`*server.Object` | 22 `OnLibraryNotice_420 #1` |
| [`ctest_OnLibraryNotice_420`](legacy/ctest_globals186_test.go#L21) | `a2 uint32` | `*nox_object_t`<br>`*server.Object` | 22 `OnLibraryNotice_420 #2` |
| [`ctest_nox_xxx_unusedCheckGripEffect_4E03F0`](legacy/ctest_globals186_test.go#L25) | `a3 int32` | `*server.Object` | 26 `nox_xxx_unusedCheckGripEffect_4E03F0 #3` |
| [`ctest_nox_xxx_checkInversionEffect_4FA4F0`](legacy/ctest_globals186_test.go#L29) | `a1 int32` | `*server.Object` | 30 `nox_xxx_checkInversionEffect_4FA4F0 #1` |
| [`ctest_nox_xxx_checkInversionEffect_4FA4F0`](legacy/ctest_globals186_test.go#L29) | `a2 int32` | `*nox_object_t` | 30 `nox_xxx_checkInversionEffect_4FA4F0 #2` |
| [`ctest_sub_54CC40`](legacy/ctest_globals186_test.go#L33) | `a1 int32` | `*server.Object` | 34 `sub_54CC40 #1` |

### `legacy/ctest_globals189_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4F27E0`](legacy/ctest_globals189_test.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 10 `sub_4F27E0 #1` |
| [`ctest_nox_xxx_mobActionToAnimation_533790`](legacy/ctest_globals189_test.go#L21) | `a1 int32` | `*server.Object` | 22 `nox_xxx_mobActionToAnimation_533790 #1` |

### `legacy/ctest_globals190_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_52BAF0`](legacy/ctest_globals190_test.go#L13) | `a1 int32` | `*server.Object` | 14 `sub_52BAF0 #1` |

### `legacy/ctest_globals194_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_moverGoTo_5124C0`](legacy/ctest_globals194_test.go#L9) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_moverGoTo_5124C0 #1` |
| [`ctest_sub_4198A0`](legacy/ctest_globals194_test.go#L17) | `a1 int32` | `*server.ObjectTeam` | 18 `sub_4198A0 #1` |
| [`ctest_nox_xxx_monsterGetObjEscortName_546600`](legacy/ctest_globals194_test.go#L21) | `a1 int32` | `*server.Object` | 22 `nox_xxx_monsterGetObjEscortName_546600 #1` |

### `legacy/ctest_globals195_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_monsterCastOffensive_540F20`](legacy/ctest_globals195_test.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_monsterCastOffensive_540F20 #1` |
| [`ctest_nox_xxx_monsterCastOffensive_540F20`](legacy/ctest_globals195_test.go#L9) | `a2 int32` | `*nox_object_t` | 10 `nox_xxx_monsterCastOffensive_540F20 #2` |
| [`ctest_nox_xxx_monsterBuffSelf_540B90`](legacy/ctest_globals195_test.go#L13) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 14 `nox_xxx_monsterBuffSelf_540B90 #1` |
| [`ctest_nox_xxx_mobCastRelated_541050`](legacy/ctest_globals195_test.go#L17) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_mobCastRelated_541050 #1` |
| [`ctest_nox_xxx_mobCastRelated2_540D90`](legacy/ctest_globals195_test.go#L21) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 22 `nox_xxx_mobCastRelated2_540D90 #1` |
| [`ctest_nox_xxx_mobCastRelated2_540D90`](legacy/ctest_globals195_test.go#L21) | `a2 int32` | `*nox_object_t` | 22 `nox_xxx_mobCastRelated2_540D90 #2` |

### `legacy/ctest_globals196_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4F2960`](legacy/ctest_globals196_test.go#L13) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 14 `sub_4F2960 #1` |
| [`ctest_nox_xxx_setSomePoisonData_4EEA90`](legacy/ctest_globals196_test.go#L17) | `a1 int32` | `*server.Object` | 18 `nox_xxx_setSomePoisonData_4EEA90 #1` |
| [`ctest_nox_xxx_rewardAbilityBook_4F0C70`](legacy/ctest_globals196_test.go#L25) | `a1 int32` | `*server.Object` | 26 `nox_xxx_rewardAbilityBook_4F0C70 #1` |
| [`ctest_nox_xxx_playerRespawnItem_4EF750`](legacy/ctest_globals196_test.go#L29) | `a3 unsafe.Pointer` | `*server.ModifierInitData` | 30 `nox_xxx_playerRespawnItem_4EF750 #3` |

### `legacy/ctest_globals199_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_451E80`](legacy/ctest_globals199_test.go#L9) | `a1 int32` | `*soundInstance` | 10 `sub_451E80 #1` |

### `legacy/ctest_globals200_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4560D0`](legacy/ctest_globals200_test.go#L9) | `a1 int32` | `*gui.Window` | 10 `sub_4560D0 #1` |
| [`ctest_sub_4560D0`](legacy/ctest_globals200_test.go#L9) | `a2 int32` | `*gui.WindowData` | 10 `sub_4560D0 #2` |
| [`ctest_sub_4A49D0`](legacy/ctest_globals200_test.go#L13) | `a1 int32` | `*gui.Window` | 14 `sub_4A49D0 #1` |
| [`ctest_sub_4AB420`](legacy/ctest_globals200_test.go#L17) | `a1 unsafe.Pointer` | `*gui.Window` | 18 `sub_4AB420 #1` |
| [`ctest_sub_4ADEF0`](legacy/ctest_globals200_test.go#L21) | `a1 unsafe.Pointer` | `*gui.Window` | 22 `sub_4ADEF0 #1` |
| [`ctest_sub_4C3410`](legacy/ctest_globals200_test.go#L25) | `a1 unsafe.Pointer` | `*gui.Window` | 26 `sub_4C3410 #1` |
| [`ctest_sub_479CB0`](legacy/ctest_globals200_test.go#L29) | `a2 int32` | `*gui.WindowData` | 30 `sub_479CB0 #2` |

### `legacy/ctest_globals201_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_guiChatMode_4456E0`](legacy/ctest_globals201_test.go#L33) | `a1 unsafe.Pointer` | `*gui.Window` | 34 `nox_xxx_guiChatMode_4456E0 #1` |

### `legacy/ctest_globals205_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_453350`](legacy/ctest_globals205_test.go#L25) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 26 `sub_453350 #1` |
| [`ctest_sub_453350`](legacy/ctest_globals205_test.go#L25) | `a2 int32` | `*gui.WindowData` | 26 `sub_453350 #2` |
| [`ctest_sub_453B80`](legacy/ctest_globals205_test.go#L29) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 30 `sub_453B80 #1` |
| [`ctest_sub_453B80`](legacy/ctest_globals205_test.go#L29) | `a2 int32` | `*gui.WindowData` | 30 `sub_453B80 #2` |

### `legacy/ctest_globals206_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_452410`](legacy/ctest_globals206_test.go#L17) | `a1 int32` | `*soundWithVoice` | 18 `sub_452410 #1` |
| [`ctest_sub_4BDA60`](legacy/ctest_globals206_test.go#L25) | `a1 unsafe.Pointer` | `*nox_audio_voice_t` | 26 `sub_4BDA60 #1` |
| [`ctest_sub_4BDB40`](legacy/ctest_globals206_test.go#L33) | `a1 int32` | `*nox_audio_voice_t` | 34 `sub_4BDB40 #1` |

### `legacy/ctest_globals207_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4733B0`](legacy/ctest_globals207_test.go#L9) | `a1 unsafe.Pointer` | `*int2` | 10 `sub_4733B0 #1` |
| [`ctest_sub_473420`](legacy/ctest_globals207_test.go#L13) | `a1 unsafe.Pointer` | `*int2` | 14 `sub_473420 #1` |

### `legacy/ctest_globals208_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_quickbarTrapUpDownDraw_45F6F0`](legacy/ctest_globals208_test.go#L29) | `a1 unsafe.Pointer` | `*client.Drawable`<br>`*gui.Window` | 30 `nox_xxx_quickbarTrapUpDownDraw_45F6F0 #1` |
| [`ctest_sub_465D50_draw`](legacy/ctest_globals208_test.go#L33) | `a1 int32` | `*gui.Window` | 34 `sub_465D50_draw #1` |

### `legacy/ctest_globals210_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_wndRadioButtonSetAllFn_4A87E0`](legacy/ctest_globals210_test.go#L9) | `a1 int32` | `*gui.Window`<br>`*nox_window` | 10 `nox_xxx_wndRadioButtonSetAllFn_4A87E0 #1` |
| [`ctest_nox_xxx_wndRadioButtonDrawNoImg_4A8820`](legacy/ctest_globals210_test.go#L13) | `a1 int32` | `*gui.Window` | 14 `nox_xxx_wndRadioButtonDrawNoImg_4A8820 #1` |
| [`ctest_nox_xxx_wndRadioButtonDrawNoImg_4A8820`](legacy/ctest_globals210_test.go#L13) | `a2 int32` | `*gui.WindowData`<br>`*nox_window_data` | 14 `nox_xxx_wndRadioButtonDrawNoImg_4A8820 #2` |
| [`ctest_nox_xxx_wndRadioButtonDraw_4A8A20`](legacy/ctest_globals210_test.go#L17) | `a1 int32` | `*gui.Window` | 18 `nox_xxx_wndRadioButtonDraw_4A8A20 #1` |
| [`ctest_nox_xxx_wndRadioButtonDraw_4A8A20`](legacy/ctest_globals210_test.go#L17) | `a2 int32` | `*gui.WindowData`<br>`*nox_window_data` | 18 `nox_xxx_wndRadioButtonDraw_4A8A20 #2` |
| [`ctest_nox_xxx_wndScrollBoxSetAllFn_4B5500`](legacy/ctest_globals210_test.go#L21) | `a1 int32` | `*gui.Window`<br>`*nox_window` | 22 `nox_xxx_wndScrollBoxSetAllFn_4B5500 #1` |
| [`ctest_nox_xxx_wndScrollBoxDraw_4B5540`](legacy/ctest_globals210_test.go#L25) | `a1 int32` | `*gui.Window` | 26 `nox_xxx_wndScrollBoxDraw_4B5540 #1` |
| [`ctest_nox_xxx_wndScrollBoxDraw_4B5540`](legacy/ctest_globals210_test.go#L25) | `a2 int32` | `*gui.WindowData` | 26 `nox_xxx_wndScrollBoxDraw_4B5540 #2` |

### `legacy/ctest_globals211_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updDrawTeleportWake_4CD8D0`](legacy/ctest_globals211_test.go#L17) | `a2 int32` | `*client.Drawable` | 18 `nox_xxx_updDrawTeleportWake_4CD8D0 #2` |
| [`ctest_nox_xxx_updDrawSparkleTrail_4CDBF0`](legacy/ctest_globals211_test.go#L21) | `a2 unsafe.Pointer` | `*client.Drawable` | 22 `nox_xxx_updDrawSparkleTrail_4CDBF0 #2` |
| [`ctest_nox_xxx_updDrawMagic_4CDD80`](legacy/ctest_globals211_test.go#L25) | `a2 unsafe.Pointer` | `*client.Drawable` | 26 `nox_xxx_updDrawMagic_4CDD80 #2` |
| [`ctest_nox_xxx_updDrawMagicMissile_4CD9E0`](legacy/ctest_globals211_test.go#L29) | `a2 unsafe.Pointer` | `*client.Drawable` | 30 `nox_xxx_updDrawMagicMissile_4CD9E0 #2` |
| [`ctest_nox_xxx_updDrawVortexSource_4CC950`](legacy/ctest_globals211_test.go#L33) | `a2 int32` | `*client.Drawable` | 34 `nox_xxx_updDrawVortexSource_4CC950 #2` |

### `legacy/ctest_globals212_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_486E00`](legacy/ctest_globals212_test.go#L13) | `a1 int32` | `*audioStream212` | 14 `sub_486E00 #1` |
| [`ctest_sub_486DB0`](legacy/ctest_globals212_test.go#L17) | `a1 int32` | `*audioStream212` | 18 `sub_486DB0 #1` |
| [`ctest_sub_487910`](legacy/ctest_globals212_test.go#L21) | `a1 int32` | `*nox_audio_channel_t` | 22 `sub_487910 #1` |
| [`ctest_sub_487970`](legacy/ctest_globals212_test.go#L25) | `a1 int32` | `*nox_audio_channel_t` | 26 `sub_487970 #1` |

### `legacy/ctest_globals214_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_thing_arrow_tail_link_draw`](legacy/ctest_globals214_test.go#L9) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 10 `nox_thing_arrow_tail_link_draw #1` |
| [`ctest_nox_thing_weak_arrow_tail_link_draw`](legacy/ctest_globals214_test.go#L13) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 14 `nox_thing_weak_arrow_tail_link_draw #1` |
| [`ctest_nox_thing_player_waypoint_draw`](legacy/ctest_globals214_test.go#L17) | `a1 int32` | `*noxrender.Viewport` | 18 `nox_thing_player_waypoint_draw #1` |
| [`ctest_nox_thing_black_powder_draw`](legacy/ctest_globals214_test.go#L21) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 22 `nox_thing_black_powder_draw #1` |

### `legacy/ctest_globals215_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_thing_spider_spit_draw`](legacy/ctest_globals215_test.go#L9) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 10 `nox_thing_spider_spit_draw #1` |

### `legacy/ctest_globals217_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4F27A0`](legacy/ctest_globals217_test.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 10 `sub_4F27A0 #1` |
| [`ctest_sub_4F2B20`](legacy/ctest_globals217_test.go#L13) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 14 `sub_4F2B20 #1` |
| [`ctest_sub_4F2B60`](legacy/ctest_globals217_test.go#L17) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 18 `sub_4F2B60 #1` |
| [`ctest_sub_4F2590`](legacy/ctest_globals217_test.go#L21) | `a1 int32` | `*server.Object` | 22 `sub_4F2590 #1` |

### `legacy/ctest_globals218_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4523D0`](legacy/ctest_globals218_test.go#L21) | `a1 unsafe.Pointer` | `*soundInstance` | 22 `sub_4523D0 #1` |
| [`ctest_sub_452120`](legacy/ctest_globals218_test.go#L29) | `a1 int32` | `*soundInstance` | 30 `sub_452120 #1` |
| [`ctest_sub_451BE0`](legacy/ctest_globals218_test.go#L33) | `a1 int32` | `*soundInstance` | 34 `sub_451BE0 #1` |
| [`ctest_sub_452510`](legacy/ctest_globals218_test.go#L37) | `a1 int32` | `*soundInstance` | 38 `sub_452510 #1` |

### `legacy/ctest_globals220_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_455CD0`](legacy/ctest_globals220_test.go#L9) | `a1 unsafe.Pointer` | `*gui.Window` | 10 `sub_455CD0 #1` |
| [`ctest_sub_455CD0`](legacy/ctest_globals220_test.go#L9) | `a2 unsafe.Pointer` | `*gui.WindowData` | 10 `sub_455CD0 #2` |
| [`ctest_sub_4A6D20`](legacy/ctest_globals220_test.go#L17) | `a1 int32` | `*gui.Window` | 18 `sub_4A6D20 #1` |

### `legacy/ctest_globals221_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4B51A0`](legacy/ctest_globals221_test.go#L9) | `a1 int32` | `*gui.Window`<br>`*nox_window` | 10 `sub_4B51A0 #1` |
| [`ctest_sub_4B51E0`](legacy/ctest_globals221_test.go#L13) | `a1 int32` | `*gui.Window` | 14 `sub_4B51E0 #1` |
| [`ctest_sub_4B51E0`](legacy/ctest_globals221_test.go#L13) | `a2 int32` | `*gui.WindowData` | 14 `sub_4B51E0 #2` |
| [`ctest_sub_4B52C0`](legacy/ctest_globals221_test.go#L17) | `a1 int32` | `*gui.Window` | 18 `sub_4B52C0 #1` |
| [`ctest_sub_4B52C0`](legacy/ctest_globals221_test.go#L17) | `a2 int32` | `*gui.WindowData` | 18 `sub_4B52C0 #2` |
| [`ctest_sub_4C0030`](legacy/ctest_globals221_test.go#L21) | `a1 int32` | `*nox_window` | 22 `sub_4C0030 #1` |

### `legacy/ctest_globals222_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updDrawAddRndSpark_4CDFA0`](legacy/ctest_globals222_test.go#L13) | `a1 int32` | `*client.Drawable` | 14 `nox_xxx_updDrawAddRndSpark_4CDFA0 #1` |
| [`ctest_sub_4CE200`](legacy/ctest_globals222_test.go#L17) | `a2 int32` | `*client.Drawable` | 18 `sub_4CE200 #2` |
| [`ctest_sub_4CD450`](legacy/ctest_globals222_test.go#L21) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 22 `sub_4CD450 #1` |
| [`ctest_sub_4CD450`](legacy/ctest_globals222_test.go#L21) | `a2 int32` | `*client.Drawable` | 22 `sub_4CD450 #2` |
| [`ctest_sub_4CD690`](legacy/ctest_globals222_test.go#L25) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 26 `sub_4CD690 #1` |
| [`ctest_sub_4CD690`](legacy/ctest_globals222_test.go#L25) | `a2 int32` | `*client.Drawable` | 26 `sub_4CD690 #2` |
| [`ctest_sub_4CD150`](legacy/ctest_globals222_test.go#L29) | `a2 unsafe.Pointer` | `*noxrender.Viewport` | 30 `sub_4CD150 #2` |
| [`ctest_sub_4CD150`](legacy/ctest_globals222_test.go#L29) | `a3 int32` | `*client.Drawable` | 30 `sub_4CD150 #3` |
| [`ctest_nox_xxx_updDrawDBall_4CDF80`](legacy/ctest_globals222_test.go#L33) | `a2 int32` | `*client.Drawable` | 34 `nox_xxx_updDrawDBall_4CDF80 #2` |
| [`ctest_sub_4CE0A0`](legacy/ctest_globals222_test.go#L37) | `a2 int32` | `*client.Drawable` | 38 `sub_4CE0A0 #2` |

### `legacy/ctest_globals223_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_client_57B400`](legacy/ctest_globals223_test.go#L25) | `a1 int32` | `*client.Drawable` | 26 `nox_xxx_client_57B400 #1` |

### `legacy/ctest_globals225_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_46E080`](legacy/ctest_globals225_test.go#L13) | `a1 int32` | `*server.Player` | 14 `sub_46E080 #1` |
| [`ctest_sub_42A650`](legacy/ctest_globals225_test.go#L21) | `a1 unsafe.Pointer` | `*server.Wall` | 22 `sub_42A650 #1` |

### `legacy/ctest_globals226_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_487070`](legacy/ctest_globals226_test.go#L60) | `a1 unsafe.Pointer` | `*nox_audio_driver_t` | 61 `sub_487070 #1` |
| [`ctest_sub_486FE0`](legacy/ctest_globals226_test.go#L64) | `a1 int32` | `*audioDriverVtable` | 65 `sub_486FE0 #1` |
| [`ctest_sub_452490`](legacy/ctest_globals226_test.go#L76) | `a1 unsafe.Pointer` | `*soundWithVoice` | 77 `sub_452490 #1` |

### `legacy/ctest_globals230_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_wndEdit_488830`](legacy/ctest_globals230_test.go#L9) | `a1 int32` | `*gui.Window`<br>`*nox_window` | 10 `nox_xxx_wndEdit_488830 #1` |
| [`ctest_sub_4CAFB0`](legacy/ctest_globals230_test.go#L13) | `a1 int32` | `*gui.Window`<br>`*nox_window` | 14 `sub_4CAFB0 #1` |
| [`ctest_nox_xxx_wndScrollBoxButtonCreate_4B5640`](legacy/ctest_globals230_test.go#L17) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 18 `nox_xxx_wndScrollBoxButtonCreate_4B5640 #1` |
| [`ctest_nox_xxx_wndScrollBoxButtonCreate_4B5640`](legacy/ctest_globals230_test.go#L17) | `a3 int32` | `*gui.WindowData`<br>`*winDataRaw230` | 18 `nox_xxx_wndScrollBoxButtonCreate_4B5640 #3` |

### `legacy/ctest_globals231_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_draw_44C780`](legacy/ctest_globals231_test.go#L17) | `a1 int32` | `*drawImageTable` | 18 `nox_xxx_draw_44C780 #1` |

### `legacy/ctest_globals232_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_536550`](legacy/ctest_globals232_test.go#L17) | `a2 unsafe.Pointer` | `*pushUpdateData232` | 18 `sub_536550 #2` |

### `legacy/ctest_globals233_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4CA720`](legacy/ctest_globals233_test.go#L13) | `a2 int32` | `*client.Drawable`<br>`*nox_drawable` | 14 `sub_4CA720 #2` |
| [`ctest_sub_4CA650`](legacy/ctest_globals233_test.go#L17) | `a2 int32` | `*client.Drawable`<br>`*nox_drawable` | 18 `sub_4CA650 #2` |

### `legacy/ctest_globals234_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_438E30`](legacy/ctest_globals234_test.go#L21) | `a1 unsafe.Pointer` | `*nox_window` | 22 `sub_438E30 #1` |
| [`ctest_sub_4625D0`](legacy/ctest_globals234_test.go#L25) | `a1 unsafe.Pointer` | `*nox_window` | 26 `sub_4625D0 #1` |
| [`ctest_sub_48C9F0`](legacy/ctest_globals234_test.go#L29) | `a1 unsafe.Pointer` | `*nox_window` | 30 `sub_48C9F0 #1` |
| [`ctest_nox_xxx_bookDrawIconFn_45CB30`](legacy/ctest_globals234_test.go#L33) | `a1 unsafe.Pointer` | `*nox_window` | 34 `nox_xxx_bookDrawIconFn_45CB30 #1` |

### `legacy/ctest_globals237_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_drawHealthManaBar_471C00`](legacy/ctest_globals237_test.go#L13) | `a1 int32` | `*barWin237` | 14 `nox_xxx_drawHealthManaBar_471C00 #1` |

### `legacy/ctest_globals238_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updDrawCloud_4CE1D0`](legacy/ctest_globals238_test.go#L13) | `a2 int32` | `*client.Drawable` | 14 `nox_xxx_updDrawCloud_4CE1D0 #2` |
| [`ctest_sub_4CE360`](legacy/ctest_globals238_test.go#L17) | `a2 int32` | `*client.Drawable` | 18 `sub_4CE360 #2` |
| [`ctest_sub_4CD400`](legacy/ctest_globals238_test.go#L21) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 22 `sub_4CD400 #1` |
| [`ctest_sub_4CD400`](legacy/ctest_globals238_test.go#L21) | `a2 int32` | `*client.Drawable` | 22 `sub_4CD400 #2` |

### `legacy/ctest_globals239_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_499490`](legacy/ctest_globals239_test.go#L17) | `a2 unsafe.Pointer` | `*orbEndpoints` | 18 `sub_499490 #2` |
| [`ctest_sub_499520`](legacy/ctest_globals239_test.go#L21) | `a2 unsafe.Pointer` | `*orbEndpoints` | 22 `sub_499520 #2` |
| [`ctest_nox_xxx_updDrawDBallCharge_4CE0C0`](legacy/ctest_globals239_test.go#L33) | `a2 int32` | `*client.Drawable` | 34 `nox_xxx_updDrawDBallCharge_4CE0C0 #2` |
| [`ctest_nox_xxx_updDrawManabombCharge_4CCAC0`](legacy/ctest_globals239_test.go#L37) | `a2 unsafe.Pointer` | `*client.Drawable` | 38 `nox_xxx_updDrawManabombCharge_4CCAC0 #2` |

### `legacy/ctest_globals240_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_487680`](legacy/ctest_globals240_test.go#L13) | `a1 unsafe.Pointer` | `*nox_audio_channel_t` | 14 `sub_487680 #1` |

### `legacy/ctest_globals241_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_418BC0`](legacy/ctest_globals241_test.go#L9) | `a1 int32` | `*server.Team` | 10 `sub_418BC0 #1` |

### `legacy/ctest_globals242_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_478BC0`](legacy/ctest_globals242_test.go#L45) | `a1 unsafe.Pointer` | `*nox_point` | 46 `sub_478BC0 #1` |
| [`ctest_nox_xxx_inventoryDrawProc_466580`](legacy/ctest_globals242_test.go#L49) | `a1 unsafe.Pointer` | `*nox_window` | 50 `nox_xxx_inventoryDrawProc_466580 #1` |
| [`ctest_sub_456640`](legacy/ctest_globals242_test.go#L53) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 54 `sub_456640 #1` |
| [`ctest_sub_456640`](legacy/ctest_globals242_test.go#L53) | `a2 int32` | `*gui.WindowData` | 54 `sub_456640 #2` |
| [`ctest_sub_454A90`](legacy/ctest_globals242_test.go#L57) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 58 `sub_454A90 #1` |
| [`ctest_sub_454A90`](legacy/ctest_globals242_test.go#L57) | `a2 int32` | `*gui.WindowData` | 58 `sub_454A90 #2` |

### `legacy/ctest_globals243_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_readNPCVoiceSet_52AD10`](legacy/ctest_globals243_test.go#L17) | `a1 int32` | `*nox_object_t` | 18 `nox_xxx_readNPCVoiceSet_52AD10 #1` |

### `legacy/ctest_globals245_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_44C7B0`](legacy/ctest_globals245_test.go#L21) | `a1 int32` | `*table245` | 22 `sub_44C7B0 #1` |

### `legacy/ctest_globals246_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4CB1A0`](legacy/ctest_globals246_test.go#L53) | `a1 unsafe.Pointer` | `*nox_window`<br>`*progressWin246` | 54 `sub_4CB1A0 #1` |
| [`ctest_sub_4CB1A0`](legacy/ctest_globals246_test.go#L53) | `a2 int32` | `*gui.WindowData` | 54 `sub_4CB1A0 #2` |
| [`ctest_sub_4CEED0`](legacy/ctest_globals246_test.go#L57) | `a1 int32` | `*nox_window`<br>`*gui.Window` | 58 `sub_4CEED0 #1` |
| [`ctest_sub_4CEED0`](legacy/ctest_globals246_test.go#L57) | `a2 int32` | `*gui.WindowData` | 58 `sub_4CEED0 #2` |

### `legacy/ctest_globals247_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_thing_blue_rain_draw`](legacy/ctest_globals247_test.go#L29) | `a1 int32` | `*noxrender.Viewport` | 30 `nox_thing_blue_rain_draw #1` |

### `legacy/ctest_globals248_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_monsterShieldBlockStart_532070`](legacy/ctest_globals248_test.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_monsterShieldBlockStart_532070 #1` |

### `legacy/ctest_globals251_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_44BE90`](legacy/ctest_globals251_test.go#L21) | `a1 int32` | `*client.AnimationVector` | 22 `sub_44BE90 #1` |

### `legacy/ctest_globals252_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_418E40`](legacy/ctest_globals252_test.go#L25) | `a1 unsafe.Pointer` | `*server.Team` | 26 `sub_418E40 #1` |
| [`ctest_sub_418E40`](legacy/ctest_globals252_test.go#L25) | `a2 unsafe.Pointer` | `*server.ObjectTeam` | 26 `sub_418E40 #2` |
| [`ctest_nox_server_scriptMoveTo_5123C0`](legacy/ctest_globals252_test.go#L33) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 34 `nox_server_scriptMoveTo_5123C0 #1` |
| [`ctest_nox_server_scriptMoveTo_5123C0`](legacy/ctest_globals252_test.go#L33) | `a2 int32` | `*server.Waypoint` | 34 `nox_server_scriptMoveTo_5123C0 #2` |

### `legacy/ctest_globals253_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4BA8B0`](legacy/ctest_globals253_test.go#L45) | `a1 unsafe.Pointer` | `*int2` | 46 `sub_4BA8B0 #1` |
| [`ctest_sub_4BA8B0`](legacy/ctest_globals253_test.go#L45) | `a2 unsafe.Pointer` | `*int2` | 46 `sub_4BA8B0 #2` |

### `legacy/ctest_globals254_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_loadVectorAnimated_44BC50`](legacy/ctest_globals254_test.go#L29) | `a1 int32` | `*animVectorRaw254` | 30 `nox_xxx_loadVectorAnimated_44BC50 #1` |

### `legacy/ctest_globals255_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_xferReadScriptHandler_4F5580`](legacy/ctest_globals255_test.go#L9) | `a1 int32` | `*server.ScriptCallback` | 10 `nox_xxx_xferReadScriptHandler_4F5580 #1` |
| [`ctest_sub_460A10`](legacy/ctest_globals255_test.go#L13) | `a1 int32` | `*spellRow255` | 14 `sub_460A10 #1` |
| [`ctest_sub_52A440`](legacy/ctest_globals255_test.go#L17) | `a2 int32` | `*server.AIStackItem` | 18 `sub_52A440 #2` |
| [`ctest_nox_xxx_tileReadOne_422A40`](legacy/ctest_globals255_test.go#L21) | `a2 unsafe.Pointer` | `*mapio.Tile` | 22 `nox_xxx_tileReadOne_422A40 #2` |

### `legacy/ctest_globals256_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_466C40`](legacy/ctest_globals256_test.go#L109) | `a1 int32` | `*nox_window` | 110 `sub_466C40 #1` |

### `legacy/ctest_globals257_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_mapGenOrientObj_527C60`](legacy/ctest_globals257_test.go#L17) | `a1 int32` | `*server.Object` | 18 `nox_xxx_mapGenOrientObj_527C60 #1` |
| [`ctest_sub_524090`](legacy/ctest_globals257_test.go#L21) | `a2 unsafe.Pointer` | `*mapgen.DecorGroup` | 22 `sub_524090 #2` |
| [`ctest_sub_520D50`](legacy/ctest_globals257_test.go#L25) | `a1 unsafe.Pointer` | `*mapgen.Theme` | 26 `sub_520D50 #1` |
| [`ctest_sub_50E030`](legacy/ctest_globals257_test.go#L29) | `a1 int32` | `*server.Object` | 30 `sub_50E030 #1` |
| [`ctest_sub_50E030`](legacy/ctest_globals257_test.go#L29) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 30 `sub_50E030 #2` |
| [`ctest_sub_548360`](legacy/ctest_globals257_test.go#L33) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 34 `sub_548360 #1` |
| [`ctest_sub_548360`](legacy/ctest_globals257_test.go#L33) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 34 `sub_548360 #2` |

### `legacy/ctest_globals258_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4B8E10`](legacy/ctest_globals258_test.go#L85) | `a1 unsafe.Pointer` | `*equipRow258` | 86 `sub_4B8E10 #1` |
| [`ctest_sub_466F50`](legacy/ctest_globals258_test.go#L93) | `a1 unsafe.Pointer` | `*nox_window` | 94 `sub_466F50 #1` |
| [`ctest_sub_466F50`](legacy/ctest_globals258_test.go#L93) | `a2 unsafe.Pointer` | `*identDrawData` | 94 `sub_466F50 #2` |
| [`ctest_sub_4A6DC0`](legacy/ctest_globals258_test.go#L97) | `a1 unsafe.Pointer` | `*nox_window` | 98 `sub_4A6DC0 #1` |

### `legacy/ctest_globals259_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_unitNPCActionToAnim_533D00`](legacy/ctest_globals259_test.go#L9) | `a1 int32` | `*server.Object` | 10 `nox_xxx_unitNPCActionToAnim_533D00 #1` |
| [`ctest_nox_xxx_updateDoor_53AC50`](legacy/ctest_globals259_test.go#L13) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 14 `nox_xxx_updateDoor_53AC50 #1` |
| [`ctest_sub_545C60`](legacy/ctest_globals259_test.go#L25) | `a1 int32` | `*server.MonsterUpdateData` | 26 `sub_545C60 #1` |
| [`ctest_sub_545C60`](legacy/ctest_globals259_test.go#L25) | `a2 int32` | `*server.Waypoint` | 26 `sub_545C60 #2` |

### `legacy/ctest_globals260_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_objectGetMass_4E4A70`](legacy/ctest_globals260_test.go#L73) | `a1 int32` | `*server.Object` | 74 `nox_xxx_objectGetMass_4E4A70 #1` |
| [`ctest_nox_xxx_itemDestroyed_4E1650`](legacy/ctest_globals260_test.go#L81) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 82 `nox_xxx_itemDestroyed_4E1650 #2` |
| [`ctest_nox_xxx_collideReflect_57B810`](legacy/ctest_globals260_test.go#L85) | `a1 unsafe.Pointer` | `*types.Pointf` | 86 `nox_xxx_collideReflect_57B810 #1` |
| [`ctest_nox_xxx_collideReflect_57B810`](legacy/ctest_globals260_test.go#L85) | `a2 int32` | `*types.Pointf` | 86 `nox_xxx_collideReflect_57B810 #2` |
| [`ctest_nox_xxx_map_57B850`](legacy/ctest_globals260_test.go#L89) | `a2 unsafe.Pointer` | `*server.Shape` | 90 `nox_xxx_map_57B850 #2` |

### `legacy/ctest_globals261_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4D81A0`](legacy/ctest_globals261_test.go#L21) | `a1 int32` | `*server.Object` | 22 `sub_4D81A0 #1` |
| [`ctest_nox_xxx_earthquakeSend_4D9110`](legacy/ctest_globals261_test.go#L25) | `a1 unsafe.Pointer` | `*types.Pointf` | 26 `nox_xxx_earthquakeSend_4D9110 #1` |
| [`ctest_nox_xxx_effectSpeedEngage_4DFC30`](legacy/ctest_globals261_test.go#L33) | `a1 int32` | `*server.ModifierEff` | 34 `nox_xxx_effectSpeedEngage_4DFC30 #1` |
| [`ctest_nox_xxx_effectSpeedEngage_4DFC30`](legacy/ctest_globals261_test.go#L33) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 34 `nox_xxx_effectSpeedEngage_4DFC30 #2` |
| [`ctest_nox_xxx_effectSpeedDisengage_4DFCA0`](legacy/ctest_globals261_test.go#L37) | `a1 int32` | `*server.ModifierEff` | 38 `nox_xxx_effectSpeedDisengage_4DFCA0 #1` |
| [`ctest_nox_xxx_effectSpeedDisengage_4DFCA0`](legacy/ctest_globals261_test.go#L37) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 38 `nox_xxx_effectSpeedDisengage_4DFCA0 #2` |
| [`ctest_sub_4E0370`](legacy/ctest_globals261_test.go#L41) | `a1 int32` | `*server.ModifierEff` | 42 `sub_4E0370 #1` |
| [`ctest_sub_4E0380`](legacy/ctest_globals261_test.go#L45) | `a1 int32` | `*server.ModifierEff` | 46 `sub_4E0380 #1` |
| [`ctest_nox_xxx_effectDamageMultiplier_4E04C0`](legacy/ctest_globals261_test.go#L49) | `a1 int32` | `*server.ModifierEff` | 50 `nox_xxx_effectDamageMultiplier_4E04C0 #1` |
| [`ctest_nox_xxx_recoilEffect_4E0640`](legacy/ctest_globals261_test.go#L53) | `a1 int32` | `*server.ModifierEff` | 54 `nox_xxx_recoilEffect_4E0640 #1` |
| [`ctest_nox_xxx_recoilEffect_4E0640`](legacy/ctest_globals261_test.go#L53) | `a2 int32` | `*server.Object` | 54 `nox_xxx_recoilEffect_4E0640 #2` |
| [`ctest_nox_xxx_recoilEffect_4E0640`](legacy/ctest_globals261_test.go#L53) | `a4 int32` | `*nox_object_t` | 54 `nox_xxx_recoilEffect_4E0640 #4` |
| [`ctest_nox_xxx_effectProjectileSpeed_4E09B0`](legacy/ctest_globals261_test.go#L57) | `a1 int32` | `*server.ModifierEff` | 58 `nox_xxx_effectProjectileSpeed_4E09B0 #1` |
| [`ctest_nox_xxx_effectProjectileSpeed_4E09B0`](legacy/ctest_globals261_test.go#L57) | `a5 int32` | `*server.Object` | 58 `nox_xxx_effectProjectileSpeed_4E09B0 #5` |
| [`ctest_nox_xxx_projectileReflect_4E0A70`](legacy/ctest_globals261_test.go#L61) | `a1 int32` | `*server.Object` | 62 `nox_xxx_projectileReflect_4E0A70 #1` |
| [`ctest_nox_xxx_projectileReflect_4E0A70`](legacy/ctest_globals261_test.go#L61) | `a2 int32` | `*server.Object` | 62 `nox_xxx_projectileReflect_4E0A70 #2` |
| [`ctest_nox_xxx_playerDamageWeapon_4E1560`](legacy/ctest_globals261_test.go#L65) | `a1 int32` | `*server.Object` | 66 `nox_xxx_playerDamageWeapon_4E1560 #1` |
| [`ctest_nox_xxx_playerDamageWeapon_4E1560`](legacy/ctest_globals261_test.go#L65) | `a2 int32` | `*server.Object` | 66 `nox_xxx_playerDamageWeapon_4E1560 #2` |
| [`ctest_nox_xxx_equipDamage_4E16D0`](legacy/ctest_globals261_test.go#L69) | `a1 int32` | `*server.Object` | 70 `nox_xxx_equipDamage_4E16D0 #1` |
| [`ctest_nox_xxx_equipDamage_4E16D0`](legacy/ctest_globals261_test.go#L69) | `a2 int32` | `*server.Object` | 70 `nox_xxx_equipDamage_4E16D0 #2` |
| [`ctest_nox_xxx_playerDecrementHPMana_4E20F0`](legacy/ctest_globals261_test.go#L73) | `a1 int32` | `*server.Object` | 74 `nox_xxx_playerDecrementHPMana_4E20F0 #1` |
| [`ctest_sub_4EE2A0`](legacy/ctest_globals261_test.go#L85) | `a1 int32` | `*server.Object` | 86 `sub_4EE2A0 #1` |
| [`ctest_nox_xxx_calcBoltDamage_4EF1E0`](legacy/ctest_globals261_test.go#L89) | `a2 int32` | `*server.Modifier` | 90 `nox_xxx_calcBoltDamage_4EF1E0 #2` |

### `legacy/ctest_globals262_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_415BD0`](legacy/ctest_globals262_test.go#L41) | `a1 int32` | `*server.Object` | 42 `sub_415BD0 #1` |
| [`ctest_nox_xxx_itemApplyDefendEffect_415C00`](legacy/ctest_globals262_test.go#L45) | `a1 int32` | `*server.Object` | 46 `nox_xxx_itemApplyDefendEffect_415C00 #1` |
| [`ctest_nox_xxx_playerDamageItems_4E2180`](legacy/ctest_globals262_test.go#L49) | `a1 int32` | `*server.Object` | 50 `nox_xxx_playerDamageItems_4E2180 #1` |
| [`ctest_sub_4E2220`](legacy/ctest_globals262_test.go#L53) | `a1 int32` | `*server.Object` | 54 `sub_4E2220 #1` |
| [`ctest_sub_4E2330`](legacy/ctest_globals262_test.go#L57) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 58 `sub_4E2330 #1` |
| [`ctest_nox_xxx_teleportToMB_4E7190`](legacy/ctest_globals262_test.go#L69) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 70 `nox_xxx_teleportToMB_4E7190 #1` |
| [`ctest_nox_xxx_teleportToMB_4E7190`](legacy/ctest_globals262_test.go#L69) | `a2 unsafe.Pointer` | `*float2` | 70 `nox_xxx_teleportToMB_4E7190 #2` |
| [`ctest_nox_xxx_fnFindCloseDoors_4E8340`](legacy/ctest_globals262_test.go#L73) | `a1 unsafe.Pointer` | `*server.Object` | 74 `nox_xxx_fnFindCloseDoors_4E8340 #1` |
| [`ctest_nox_xxx_fnFindCloseDoors_4E8340`](legacy/ctest_globals262_test.go#L73) | `a2 int32` | `*ntype.Point32` | 74 `nox_xxx_fnFindCloseDoors_4E8340 #2` |
| [`ctest_sub_4E86E0`](legacy/ctest_globals262_test.go#L77) | `a1 int32` | `*server.Object` | 78 `sub_4E86E0 #1` |
| [`ctest_sub_4E86E0`](legacy/ctest_globals262_test.go#L77) | `a2 unsafe.Pointer` | `*server.Object` | 78 `sub_4E86E0 #2` |
| [`ctest_nox_xxx_collideFist_4EADF0`](legacy/ctest_globals262_test.go#L81) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 82 `nox_xxx_collideFist_4EADF0 #1` |
| [`ctest_nox_xxx_collideFist_4EADF0`](legacy/ctest_globals262_test.go#L81) | `a2 int32` | `*server.Object` | 82 `nox_xxx_collideFist_4EADF0 #2` |
| [`ctest_sub_4EB250`](legacy/ctest_globals262_test.go#L85) | `a1 int32` | `*server.Object` | 86 `sub_4EB250 #1` |
| [`ctest_sub_4EB340`](legacy/ctest_globals262_test.go#L89) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 90 `sub_4EB340 #1` |
| [`ctest_sub_4EB340`](legacy/ctest_globals262_test.go#L89) | `a2 int32` | `*types.Pointf` | 90 `sub_4EB340 #2` |
| [`ctest_nox_xxx_unitInitGenerator_4F0590`](legacy/ctest_globals262_test.go#L93) | `a1 int32` | `*server.Object` | 94 `nox_xxx_unitInitGenerator_4F0590 #1` |

### `legacy/ctest_globals263_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_checkFireProtect_4DFE40`](legacy/ctest_globals263_test.go#L50) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 51 `nox_xxx_checkFireProtect_4DFE40 #1` |
| [`ctest_nox_xxx_checkElectrProtect_4DFF40`](legacy/ctest_globals263_test.go#L54) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 55 `nox_xxx_checkElectrProtect_4DFF40 #1` |
| [`ctest_nox_xxx_getPoisonDmg_4E0040`](legacy/ctest_globals263_test.go#L58) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 59 `nox_xxx_getPoisonDmg_4E0040 #1` |
| [`ctest_nox_xxx_collideProjectileGeneric_4E87B0`](legacy/ctest_globals263_test.go#L70) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 71 `nox_xxx_collideProjectileGeneric_4E87B0 #1` |
| [`ctest_nox_xxx_collideProjectileGeneric_4E87B0`](legacy/ctest_globals263_test.go#L70) | `a2 int32` | `*server.Object` | 71 `nox_xxx_collideProjectileGeneric_4E87B0 #2` |
| [`ctest_nox_xxx_collideProjectileSpark_4E8880`](legacy/ctest_globals263_test.go#L74) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 75 `nox_xxx_collideProjectileSpark_4E8880 #1` |
| [`ctest_nox_xxx_collideProjectileSpark_4E8880`](legacy/ctest_globals263_test.go#L74) | `a2 int32` | `*server.Object` | 75 `nox_xxx_collideProjectileSpark_4E8880 #2` |
| [`ctest_nox_xxx_collideSulphurShot2_4E9D80`](legacy/ctest_globals263_test.go#L78) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 79 `nox_xxx_collideSulphurShot2_4E9D80 #1` |
| [`ctest_nox_xxx_collideSulphurShot2_4E9D80`](legacy/ctest_globals263_test.go#L78) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 79 `nox_xxx_collideSulphurShot2_4E9D80 #2` |
| [`ctest_nox_xxx_collideSulphurShot2_4E9D80`](legacy/ctest_globals263_test.go#L78) | `a3 unsafe.Pointer` | `*types.Pointf` | 79 `nox_xxx_collideSulphurShot2_4E9D80 #3` |
| [`ctest_nox_xxx_collideTrapDoor_4EAB60`](legacy/ctest_globals263_test.go#L82) | `a1 int32` | `*server.Object` | 83 `nox_xxx_collideTrapDoor_4EAB60 #1` |
| [`ctest_nox_xxx_collideTrapDoor_4EAB60`](legacy/ctest_globals263_test.go#L82) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 83 `nox_xxx_collideTrapDoor_4EAB60 #2` |
| [`ctest_nox_xxx_collideDeathBallFragment_4E9FE0`](legacy/ctest_globals263_test.go#L86) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 87 `nox_xxx_collideDeathBallFragment_4E9FE0 #1` |
| [`ctest_nox_xxx_collideDeathBallFragment_4E9FE0`](legacy/ctest_globals263_test.go#L86) | `a2 int32` | `*server.Object` | 87 `nox_xxx_collideDeathBallFragment_4E9FE0 #2` |
| [`ctest_nox_xxx_collideDeathBallFragment_4E9FE0`](legacy/ctest_globals263_test.go#L86) | `a3 unsafe.Pointer` | `*types.Pointf` | 87 `nox_xxx_collideDeathBallFragment_4E9FE0 #3` |
| [`ctest_nox_xxx_collideWallReflectSpark_4EA200`](legacy/ctest_globals263_test.go#L90) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 91 `nox_xxx_collideWallReflectSpark_4EA200 #1` |
| [`ctest_nox_xxx_collideWallReflectSpark_4EA200`](legacy/ctest_globals263_test.go#L90) | `a2 int32` | `*server.Object` | 91 `nox_xxx_collideWallReflectSpark_4EA200 #2` |
| [`ctest_nox_xxx_collideSpark_4EA300`](legacy/ctest_globals263_test.go#L94) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 95 `nox_xxx_collideSpark_4EA300 #1` |
| [`ctest_nox_xxx_collideSpark_4EA300`](legacy/ctest_globals263_test.go#L94) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 95 `nox_xxx_collideSpark_4EA300 #2` |
| [`ctest_nox_xxx_collideSpark_4EA300`](legacy/ctest_globals263_test.go#L94) | `a3 unsafe.Pointer` | `*types.Pointf` | 95 `nox_xxx_collideSpark_4EA300 #3` |
| [`ctest_sub_4EACA0`](legacy/ctest_globals263_test.go#L98) | `a1 int32` | `*server.Object` | 99 `sub_4EACA0 #1` |
| [`ctest_sub_4EACA0`](legacy/ctest_globals263_test.go#L98) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 99 `sub_4EACA0 #2` |
| [`ctest_nox_xxx_collideTeleportWake_4EAE30`](legacy/ctest_globals263_test.go#L102) | `a1 int32` | `*server.Object` | 103 `nox_xxx_collideTeleportWake_4EAE30 #1` |
| [`ctest_nox_xxx_collideTeleportWake_4EAE30`](legacy/ctest_globals263_test.go#L102) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 103 `nox_xxx_collideTeleportWake_4EAE30 #2` |
| [`ctest_nox_xxx_unitInitGold_4F04B0`](legacy/ctest_globals263_test.go#L106) | `a1 int32` | `*server.Object` | 107 `nox_xxx_unitInitGold_4F04B0 #1` |
| [`ctest_sub_4FB050`](legacy/ctest_globals263_test.go#L110) | `a1 int32` | `*server.Object` | 111 `sub_4FB050 #1` |
| [`ctest_sub_4FB050`](legacy/ctest_globals263_test.go#L110) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 111 `sub_4FB050 #2` |
| [`ctest_sub_4FC960`](legacy/ctest_globals263_test.go#L114) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 115 `sub_4FC960 #1` |
| [`ctest_sub_4FEA70`](legacy/ctest_globals263_test.go#L118) | `a1 int32` | `*server.Object` | 119 `sub_4FEA70 #1` |

### `legacy/ctest_globals264_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_playerSetCustomWP_4F79A0`](legacy/ctest_globals264_test.go#L38) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 39 `nox_xxx_playerSetCustomWP_4F79A0 #1` |
| [`ctest_nox_server_scriptExecuteFnForEachGroupObj_502670`](legacy/ctest_globals264_test.go#L50) | `a1 unsafe.Pointer` | `*scriptGroup` | 51 `nox_server_scriptExecuteFnForEachGroupObj_502670 #1` |
| [`ctest_sub_503EC0`](legacy/ctest_globals264_test.go#L62) | `a1 int32` | `*server.Object` | 63 `sub_503EC0 #1` |
| [`ctest_sub_503EC0`](legacy/ctest_globals264_test.go#L62) | `a2 unsafe.Pointer` | `*types.Pointf` | 63 `sub_503EC0 #2` |
| [`ctest_sub_50DFB0`](legacy/ctest_globals264_test.go#L82) | `a1 unsafe.Pointer` | `*server.Object` | 83 `sub_50DFB0 #1` |
| [`ctest_sub_50DFB0`](legacy/ctest_globals264_test.go#L82) | `a2 int32` | `*server.Object` | 83 `sub_50DFB0 #2` |
| [`ctest_nox_xxx_sentry_511020`](legacy/ctest_globals264_test.go#L86) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 87 `nox_xxx_sentry_511020 #1` |
| [`ctest_nox_xxx_sentry_511020`](legacy/ctest_globals264_test.go#L86) | `a2 int32` | `*sentryArgs` | 87 `nox_xxx_sentry_511020 #2` |
| [`ctest_sub_511250`](legacy/ctest_globals264_test.go#L90) | `a2 unsafe.Pointer` | `*server.Object` | 91 `sub_511250 #2` |
| [`ctest_nox_xxx_netSendPhantomPlrMb_5187E0`](legacy/ctest_globals264_test.go#L98) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 99 `nox_xxx_netSendPhantomPlrMb_5187E0 #2` |
| [`ctest_nox_xxx_netSendSimpleObj_5188A0`](legacy/ctest_globals264_test.go#L102) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 103 `nox_xxx_netSendSimpleObj_5188A0 #2` |
| [`ctest_nox_xxx_mapGenRoundFloatToPtr_520DF0`](legacy/ctest_globals264_test.go#L110) | `a2 unsafe.Pointer` | `*mapgen.Int2` | 111 `nox_xxx_mapGenRoundFloatToPtr_520DF0 #2` |

### `legacy/ctest_globals265_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_netClientPredictLinear_523530`](legacy/ctest_globals265_test.go#L31) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 32 `nox_xxx_netClientPredictLinear_523530 #1` |
| [`ctest_nox_xxx_sendSummonStartFX_5236F0`](legacy/ctest_globals265_test.go#L35) | `a2 unsafe.Pointer` | `*types.Pointf` | 36 `nox_xxx_sendSummonStartFX_5236F0 #2` |
| [`ctest_sub_523C30`](legacy/ctest_globals265_test.go#L39) | `a2 int32` | `*types.Pointf` | 40 `sub_523C30 #2` |
| [`ctest_sub_523CB0`](legacy/ctest_globals265_test.go#L43) | `a2 int32` | `*types.Pointf` | 44 `sub_523CB0 #2` |
| [`ctest_sub_524070`](legacy/ctest_globals265_test.go#L47) | `a1 int32` | `*mapgen.Theme` | 48 `sub_524070 #1` |
| [`ctest_sub_526260`](legacy/ctest_globals265_test.go#L51) | `a2 unsafe.Pointer` | `*types.Pointf` | 52 `sub_526260 #2` |
| [`ctest_sub_52BEB0`](legacy/ctest_globals265_test.go#L59) | `a3 int32` | `*nox_object_t` | 60 `sub_52BEB0 #3` |
| [`ctest_sub_52BEB0`](legacy/ctest_globals265_test.go#L59) | `a4 int32` | `*server.Object`<br>`*nox_object_t` | 60 `sub_52BEB0 #4` |
| [`ctest_sub_52D060`](legacy/ctest_globals265_test.go#L63) | `a1 int32` | `*server.Object` | 64 `sub_52D060 #1` |
| [`ctest_sub_52E610`](legacy/ctest_globals265_test.go#L67) | `a1 unsafe.Pointer` | `*int2`<br>`*float2` | 68 `sub_52E610 #1` |
| [`ctest_nox_xxx_projAddVelocitySmth_533080`](legacy/ctest_globals265_test.go#L71) | `a1 int32` | `*server.Object` | 72 `nox_xxx_projAddVelocitySmth_533080 #1` |
| [`ctest_nox_xxx_projAddVelocitySmth_533080`](legacy/ctest_globals265_test.go#L71) | `a2 int32` | `*server.Object` | 72 `nox_xxx_projAddVelocitySmth_533080 #2` |
| [`ctest_nox_xxx_projAddVelocitySmth_533080`](legacy/ctest_globals265_test.go#L71) | `a4 int32` | `*types.Pointf` | 72 `nox_xxx_projAddVelocitySmth_533080 #4` |
| [`ctest_sub_534120`](legacy/ctest_globals265_test.go#L75) | `a1 int32` | `*server.Object` | 76 `sub_534120 #1` |
| [`ctest_nox_xxx_monsterIsMoveing_534320`](legacy/ctest_globals265_test.go#L79) | `a1 int32` | `*server.Object` | 80 `nox_xxx_monsterIsMoveing_534320 #1` |
| [`ctest_sub_5343C0`](legacy/ctest_globals265_test.go#L87) | `a1 int32` | `*server.Object` | 88 `sub_5343C0 #1` |
| [`ctest_sub_534400`](legacy/ctest_globals265_test.go#L91) | `a1 int32` | `*server.Object` | 92 `sub_534400 #1` |
| [`ctest_nox_xxx_mobCastRandomRecoil_541490`](legacy/ctest_globals265_test.go#L95) | `a1 int32` | `*server.Object` | 96 `nox_xxx_mobCastRandomRecoil_541490 #1` |
| [`ctest_nox_xxx_mobCastRandomRecoil_541490`](legacy/ctest_globals265_test.go#L95) | `a2 unsafe.Pointer` | `*server.Object` | 96 `nox_xxx_mobCastRandomRecoil_541490 #2` |
| [`ctest_sub_544AE0`](legacy/ctest_globals265_test.go#L99) | `a1 int32` | `*server.Object` | 100 `sub_544AE0 #1` |
| [`ctest_sub_544B20`](legacy/ctest_globals265_test.go#L103) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 104 `sub_544B20 #1` |
| [`ctest_sub_544B20`](legacy/ctest_globals265_test.go#L103) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 104 `sub_544B20 #2` |

### `legacy/ctest_globals266_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_534440`](legacy/ctest_globals266_test.go#L13) | `a1 int32` | `*server.Object` | 14 `sub_534440 #1` |
| [`ctest_sub_534470`](legacy/ctest_globals266_test.go#L17) | `a1 int32` | `*server.Object` | 18 `sub_534470 #1` |
| [`ctest_nox_xxx_mobActionRandomWalk_545020`](legacy/ctest_globals266_test.go#L21) | `a1 int32` | `*server.Object` | 22 `nox_xxx_mobActionRandomWalk_545020 #1` |
| [`ctest_sub_545090`](legacy/ctest_globals266_test.go#L25) | `a1 int32` | `*server.Object` | 26 `sub_545090 #1` |
| [`ctest_nox_xxx_monsterCanResumeAttack_545520`](legacy/ctest_globals266_test.go#L29) | `a1 int32` | `*server.Object` | 30 `nox_xxx_monsterCanResumeAttack_545520 #1` |
| [`ctest_nox_xxx_strikeOgre_549220`](legacy/ctest_globals266_test.go#L33) | `a1 unsafe.Pointer` | `*server.Object` | 34 `nox_xxx_strikeOgre_549220 #1` |
| [`ctest_nox_xxx_monsterPickMeleeTarget_549440`](legacy/ctest_globals266_test.go#L37) | `a3 int32` | `*server.Object` | 38 `nox_xxx_monsterPickMeleeTarget_549440 #1` |
| [`ctest_nox_xxx_strikeStoneGolem_5497E0`](legacy/ctest_globals266_test.go#L41) | `a1 unsafe.Pointer` | `*server.Object` | 42 `nox_xxx_strikeStoneGolem_5497E0 #1` |
| [`ctest_nox_xxx_sendEquakeAfterGolem_549800`](legacy/ctest_globals266_test.go#L45) | `a1 unsafe.Pointer` | `*server.Object` | 46 `nox_xxx_sendEquakeAfterGolem_549800 #1` |
| [`ctest_nox_xxx_strikeMechGolem_549960`](legacy/ctest_globals266_test.go#L49) | `a1 unsafe.Pointer` | `*server.Object` | 50 `nox_xxx_strikeMechGolem_549960 #1` |
| [`ctest_sub_549E00`](legacy/ctest_globals266_test.go#L53) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 54 `sub_549E00 #1` |
| [`ctest_sub_549E70`](legacy/ctest_globals266_test.go#L57) | `a1 int32` | `*server.Object` | 58 `sub_549E70 #1` |
| [`ctest_sub_54A250`](legacy/ctest_globals266_test.go#L61) | `a1 int32` | `*server.Object` | 62 `sub_54A250 #1` |
| [`ctest_nox_xxx_dieGameBall_54E620`](legacy/ctest_globals266_test.go#L69) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 70 `nox_xxx_dieGameBall_54E620 #1` |
| [`ctest_sub_54EF00`](legacy/ctest_globals266_test.go#L77) | `a3 unsafe.Pointer` | `*float2` | 78 `sub_54EF00 #1` |
| [`ctest_sub_54FBF0`](legacy/ctest_globals266_test.go#L81) | `a3 int32` | `*server.Object` | 82 `sub_54FBF0 #1` |
| [`ctest_sub_550280`](legacy/ctest_globals266_test.go#L85) | `a1 int32` | `*float2` | 86 `sub_550280 #1` |
| [`ctest_sub_550280`](legacy/ctest_globals266_test.go#L85) | `a6 int32` | `*float2` | 86 `sub_550280 #6` |
| [`ctest_sub_550280`](legacy/ctest_globals266_test.go#L85) | `a7 int32` | `*float2` | 86 `sub_550280 #7` |

### `legacy/ctest_globals267_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_dropAnkhTradable_4EE370`](legacy/ctest_globals267_test.go#L11) | `a1 int32` | `*nox_object_t` | 12 `nox_xxx_dropAnkhTradable_4EE370 #1` |
| [`ctest_nox_xxx_dropAnkhTradable_4EE370`](legacy/ctest_globals267_test.go#L11) | `a2 int32` | `*nox_object_t` | 12 `nox_xxx_dropAnkhTradable_4EE370 #2` |
| [`ctest_nox_xxx_dropAnkhTradable_4EE370`](legacy/ctest_globals267_test.go#L11) | `a3 unsafe.Pointer` | `*float2` | 12 `nox_xxx_dropAnkhTradable_4EE370 #3` |
| [`ctest_nox_xxx_unitHPsetOnMax_4EE6F0`](legacy/ctest_globals267_test.go#L19) | `unit int32` | `*server.Object`<br>`*nox_object_t` | 20 `nox_xxx_unitHPsetOnMax_4EE6F0 #1` |
| [`ctest_sub_5341D0`](legacy/ctest_globals267_test.go#L31) | `a1 int32` | `*nox_object_t` | 32 `sub_5341D0 #1` |
| [`ctest_nox_xxx_monsterCanMelee_534220`](legacy/ctest_globals267_test.go#L35) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 36 `nox_xxx_monsterCanMelee_534220 #1` |
| [`ctest_nox_xxx_mobRaiseZombie_534AB0`](legacy/ctest_globals267_test.go#L43) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 44 `nox_xxx_mobRaiseZombie_534AB0 #1` |
| [`ctest_sub_5361B0`](legacy/ctest_globals267_test.go#L47) | `a2 int32` | `*staffUseData267`<br>`*mapWeaponUse` | 48 `sub_5361B0 #2` |
| [`ctest_sub_536260`](legacy/ctest_globals267_test.go#L51) | `a2 int32` | `*staffUseData267`<br>`*mapWeaponUse` | 52 `sub_536260 #2` |
| [`ctest_nox_xxx_updatePush_53B030`](legacy/ctest_globals267_test.go#L59) | `a1 int32` | `*server.Object` | 60 `nox_xxx_updatePush_53B030 #1` |
| [`ctest_nox_xxx_updateElevatorShaft_53B380`](legacy/ctest_globals267_test.go#L63) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 64 `nox_xxx_updateElevatorShaft_53B380 #1` |
| [`ctest_nox_xxx_fnElevatorShaft_53B410`](legacy/ctest_globals267_test.go#L67) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 68 `nox_xxx_fnElevatorShaft_53B410 #1` |
| [`ctest_nox_xxx_fnElevatorShaft_53B410`](legacy/ctest_globals267_test.go#L67) | `a2 int32` | `*server.Object` | 68 `nox_xxx_fnElevatorShaft_53B410 #2` |
| [`ctest_nox_xxx_updateElevator_53B5D0`](legacy/ctest_globals267_test.go#L71) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 72 `nox_xxx_updateElevator_53B5D0 #1` |
| [`ctest_nox_xxx_elevatorFn_53B750`](legacy/ctest_globals267_test.go#L75) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 76 `nox_xxx_elevatorFn_53B750 #1` |
| [`ctest_nox_xxx_elevatorFn_53B750`](legacy/ctest_globals267_test.go#L75) | `a2 int32` | `*server.Object` | 76 `nox_xxx_elevatorFn_53B750 #2` |
| [`ctest_nox_xxx_updatePhantomPlayer_53B860`](legacy/ctest_globals267_test.go#L79) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 80 `nox_xxx_updatePhantomPlayer_53B860 #1` |
| [`ctest_sub_53BD10`](legacy/ctest_globals267_test.go#L83) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 84 `sub_53BD10 #1` |
| [`ctest_sub_53BD10`](legacy/ctest_globals267_test.go#L83) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 84 `sub_53BD10 #2` |
| [`ctest_nox_xxx_updateMagicMissile_53BDA0`](legacy/ctest_globals267_test.go#L87) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 88 `nox_xxx_updateMagicMissile_53BDA0 #1` |
| [`ctest_nox_xxx_updateTeleportPentagram_53BEF0`](legacy/ctest_globals267_test.go#L91) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 92 `nox_xxx_updateTeleportPentagram_53BEF0 #1` |
| [`ctest_nox_xxx_fnPentagramTeleport_53C060`](legacy/ctest_globals267_test.go#L95) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 96 `nox_xxx_fnPentagramTeleport_53C060 #1` |
| [`ctest_nox_xxx_fnPentagramTeleport_53C060`](legacy/ctest_globals267_test.go#L95) | `a2 int32` | `*float2` | 96 `nox_xxx_fnPentagramTeleport_53C060 #2` |
| [`ctest_nox_xxx_updateInvisiblePentagram_53C0C0`](legacy/ctest_globals267_test.go#L99) | `a1 int32` | `*server.Object` | 100 `nox_xxx_updateInvisiblePentagram_53C0C0 #1` |
| [`ctest_sub_53C140`](legacy/ctest_globals267_test.go#L103) | `a1 unsafe.Pointer` | `*server.Object` | 104 `sub_53C140 #1` |
| [`ctest_sub_53C140`](legacy/ctest_globals267_test.go#L103) | `a2 int32` | `*float2` | 104 `sub_53C140 #2` |
| [`ctest_nox_xxx_updateBlow_53C160`](legacy/ctest_globals267_test.go#L107) | `a3 int32` | `*server.Object` | 108 `nox_xxx_updateBlow_53C160 #1` |

### `legacy/ctest_globals268_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updateWaterBarrel_53CB90`](legacy/ctest_globals268_test.go#L15) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 16 `nox_xxx_updateWaterBarrel_53CB90 #1` |
| [`ctest_nox_xxx_waterBarrel_53CC30`](legacy/ctest_globals268_test.go#L19) | `a1 *float32` | `*server.Object`<br>`*nox_object_t` | 20 `nox_xxx_waterBarrel_53CC30 #1` |
| [`ctest_nox_xxx_waterBarrel_53CC30`](legacy/ctest_globals268_test.go#L19) | `a2 int32` | `*types.Pointf` | 20 `nox_xxx_waterBarrel_53CC30 #2` |
| [`ctest_nox_xxx_updateMoonglow_53D270`](legacy/ctest_globals268_test.go#L23) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 24 `nox_xxx_updateMoonglow_53D270 #1` |
| [`ctest_nox_xxx_updateTelekinesis_53D330`](legacy/ctest_globals268_test.go#L27) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 28 `nox_xxx_updateTelekinesis_53D330 #1` |
| [`ctest_nox_xxx_updateFist_53D400`](legacy/ctest_globals268_test.go#L31) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 32 `nox_xxx_updateFist_53D400 #1` |
| [`ctest_nox_xxx_updateFlameCleanse_53D510`](legacy/ctest_globals268_test.go#L35) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 36 `nox_xxx_updateFlameCleanse_53D510 #1` |
| [`ctest_nox_xxx_updateToxicCloud_53D850`](legacy/ctest_globals268_test.go#L39) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 40 `nox_xxx_updateToxicCloud_53D850 #1` |
| [`ctest_sub_53D8C0`](legacy/ctest_globals268_test.go#L43) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 44 `sub_53D8C0 #1` |
| [`ctest_sub_53D8C0`](legacy/ctest_globals268_test.go#L43) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 44 `sub_53D8C0 #2` |
| [`ctest_nox_xxx_updateSmallToxicCloud_53D960`](legacy/ctest_globals268_test.go#L47) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 48 `nox_xxx_updateSmallToxicCloud_53D960 #1` |
| [`ctest_nox_xxx_toxicCloudPoison_53D9D0`](legacy/ctest_globals268_test.go#L51) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 52 `nox_xxx_toxicCloudPoison_53D9D0 #1` |
| [`ctest_nox_xxx_toxicCloudPoison_53D9D0`](legacy/ctest_globals268_test.go#L51) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 52 `nox_xxx_toxicCloudPoison_53D9D0 #2` |
| [`ctest_nox_xxx_updateFlag_53DDF0`](legacy/ctest_globals268_test.go#L55) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 56 `nox_xxx_updateFlag_53DDF0 #1` |
| [`ctest_nox_xxx_updateCrown_53E1D0`](legacy/ctest_globals268_test.go#L59) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 60 `nox_xxx_updateCrown_53E1D0 #1` |
| [`ctest_nox_xxx_recalculateArmorVal_53E300`](legacy/ctest_globals268_test.go#L63) | `a1 *uint32` | `*server.Object` | 64 `nox_xxx_recalculateArmorVal_53E300 #1` |
| [`ctest_sub_53F930`](legacy/ctest_globals268_test.go#L67) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 68 `sub_53F930 #1` |
| [`ctest_sub_53F930`](legacy/ctest_globals268_test.go#L67) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 68 `sub_53F930 #2` |
| [`ctest_nox_xxx_useSpellReward_53F9E0`](legacy/ctest_globals268_test.go#L71) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 72 `nox_xxx_useSpellReward_53F9E0 #1` |
| [`ctest_nox_xxx_useSpellReward_53F9E0`](legacy/ctest_globals268_test.go#L71) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 72 `nox_xxx_useSpellReward_53F9E0 #2` |
| [`ctest_nox_xxx_useAbilityReward_53FAE0`](legacy/ctest_globals268_test.go#L75) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 76 `nox_xxx_useAbilityReward_53FAE0 #1` |
| [`ctest_nox_xxx_useAbilityReward_53FAE0`](legacy/ctest_globals268_test.go#L75) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 76 `nox_xxx_useAbilityReward_53FAE0 #2` |
| [`ctest_nox_xxx_mobMayHealThis_5412A0`](legacy/ctest_globals268_test.go#L87) | `a1 *float32` | `*nox_object_t`<br>`*server.Object` | 88 `nox_xxx_mobMayHealThis_5412A0 #1` |
| [`ctest_nox_xxx_mobMayHealThis_5412A0`](legacy/ctest_globals268_test.go#L87) | `a2 int32` | `*nox_object_t` | 88 `nox_xxx_mobMayHealThis_5412A0 #2` |
| [`ctest_nox_xxx_mobActionMoveTo_5443F0`](legacy/ctest_globals268_test.go#L95) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 96 `nox_xxx_mobActionMoveTo_5443F0 #1` |
| [`ctest_nox_xxx_mobActionMoveToFar_5445C0`](legacy/ctest_globals268_test.go#L99) | `a1 *int32` | `*server.Object`<br>`*nox_object_t` | 100 `nox_xxx_mobActionMoveToFar_5445C0 #1` |
| [`ctest_nox_xxx_mobActionDodge_544640`](legacy/ctest_globals268_test.go#L103) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 104 `nox_xxx_mobActionDodge_544640 #1` |
| [`ctest_sub_544950`](legacy/ctest_globals268_test.go#L107) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 108 `sub_544950 #1` |
| [`ctest_nox_xxx_mobSearchEdible2_544A40`](legacy/ctest_globals268_test.go#L115) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 116 `nox_xxx_mobSearchEdible2_544A40 #1` |
| [`ctest_nox_xxx_mobSearchEdible2_544A40`](legacy/ctest_globals268_test.go#L115) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 116 `nox_xxx_mobSearchEdible2_544A40 #2` |
| [`ctest_nox_xxx_mobActionPickupObject_544B90`](legacy/ctest_globals268_test.go#L119) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 120 `nox_xxx_mobActionPickupObject_544B90 #1` |
| [`ctest_nox_xxx_zombieBurnDeleteCheck_544CA0`](legacy/ctest_globals268_test.go#L123) | `a1 *uint32` | `*server.Object` | 124 `nox_xxx_zombieBurnDeleteCheck_544CA0 #1` |
| [`ctest_nox_xxx_zombieBurnDelete_544CE0`](legacy/ctest_globals268_test.go#L127) | `a1 *uint32` | `*server.Object`<br>`*nox_object_t` | 128 `nox_xxx_zombieBurnDelete_544CE0 #1` |
| [`ctest_nox_xxx_mobActionDead2_544EC0`](legacy/ctest_globals268_test.go#L131) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 132 `nox_xxx_mobActionDead2_544EC0 #1` |

### `legacy/ctest_globals269_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_mobActionConfuse_545140`](legacy/ctest_globals269_test.go#L7) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 8 `nox_xxx_mobActionConfuse_545140 #1` |
| [`ctest_nox_xxx_mobActionRetreat_545440`](legacy/ctest_globals269_test.go#L11) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 12 `nox_xxx_mobActionRetreat_545440 #1` |
| [`ctest_sub_545580`](legacy/ctest_globals269_test.go#L15) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 16 `sub_545580 #1` |
| [`ctest_nox_xxx_mobRetreatCheckEdibles_5455E0`](legacy/ctest_globals269_test.go#L19) | `a1 int32` | `*nox_object_t` | 20 `nox_xxx_mobRetreatCheckEdibles_5455E0 #1` |
| [`ctest_sub_5456D0`](legacy/ctest_globals269_test.go#L23) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 24 `sub_5456D0 #1` |
| [`ctest_nox_xxx_mobActionEscort_546430`](legacy/ctest_globals269_test.go#L27) | `a1 *int32` | `*server.Object`<br>`*nox_object_t` | 28 `nox_xxx_mobActionEscort_546430 #1` |
| [`ctest_nox_xxx_monsterCheckDodgeables_547C50`](legacy/ctest_globals269_test.go#L39) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 40 `nox_xxx_monsterCheckDodgeables_547C50 #1` |
| [`ctest_sub_547DB0`](legacy/ctest_globals269_test.go#L43) | `a1 int32` | `*server.Object` | 44 `sub_547DB0 #1` |
| [`ctest_nox_xxx_collSysAddCollision_548630`](legacy/ctest_globals269_test.go#L47) | `a1 int32` | `*server.Object` | 48 `nox_xxx_collSysAddCollision_548630 #1` |
| [`ctest_nox_xxx_collSysAddCollision_548630`](legacy/ctest_globals269_test.go#L47) | `a2 uint32` | `*server.Object` | 48 `nox_xxx_collSysAddCollision_548630 #2` |
| [`ctest_sub_549270`](legacy/ctest_globals269_test.go#L71) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 72 `sub_549270 #1` |
| [`ctest_sub_549270`](legacy/ctest_globals269_test.go#L71) | `a2 int32` | `*server.Object` | 72 `sub_549270 #2` |
| [`ctest_nox_xxx_strikeMonsterDefault_549380`](legacy/ctest_globals269_test.go#L75) | `a1 unsafe.Pointer` | `*server.Object` | 76 `nox_xxx_strikeMonsterDefault_549380 #1` |
| [`ctest_sub_54A950`](legacy/ctest_globals269_test.go#L79) | `a1 int32` | `*server.Object` | 80 `sub_54A950 #1` |
| [`ctest_nox_xxx_strikeScorpion_5495B0`](legacy/ctest_globals269_test.go#L83) | `a1 unsafe.Pointer` | `*server.Object` | 84 `nox_xxx_strikeScorpion_5495B0 #1` |
| [`ctest_sub_549690`](legacy/ctest_globals269_test.go#L87) | `a1 int32` | `*server.Object` | 88 `sub_549690 #1` |
| [`ctest_sub_549690`](legacy/ctest_globals269_test.go#L87) | `a2 int32` | `*nox_object_t`<br>`*server.Object` | 88 `sub_549690 #2` |
| [`ctest_nox_xxx_strikeVileZombie_549700`](legacy/ctest_globals269_test.go#L91) | `a1 unsafe.Pointer` | `*server.Object` | 92 `nox_xxx_strikeVileZombie_549700 #1` |
| [`ctest_nox_xxx_monsterAttackAreaDamage_549860`](legacy/ctest_globals269_test.go#L95) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 96 `nox_xxx_monsterAttackAreaDamage_549860 #1` |
| [`ctest_nox_xxx_monsterAttackAreaDamage_549860`](legacy/ctest_globals269_test.go#L95) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 96 `nox_xxx_monsterAttackAreaDamage_549860 #2` |
| [`ctest_nox_xxx_strikeWasp_549980`](legacy/ctest_globals269_test.go#L99) | `a1 unsafe.Pointer` | `*server.Object` | 100 `nox_xxx_strikeWasp_549980 #1` |
| [`ctest_nox_xxx_strikeGhost_549A60`](legacy/ctest_globals269_test.go#L103) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 104 `nox_xxx_strikeGhost_549A60 #1` |
| [`ctest_nox_xxx_strikeSpider_549BC0`](legacy/ctest_globals269_test.go#L107) | `a1 unsafe.Pointer` | `*server.Object` | 108 `nox_xxx_strikeSpider_549BC0 #1` |
| [`ctest_nox_xxx_strikeSpittingSpider_549CA0`](legacy/ctest_globals269_test.go#L111) | `a1 unsafe.Pointer` | `*server.Object` | 112 `nox_xxx_strikeSpittingSpider_549CA0 #1` |
| [`ctest_sub_549D80`](legacy/ctest_globals269_test.go#L115) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 116 `sub_549D80 #1` |
| [`ctest_sub_54A850`](legacy/ctest_globals269_test.go#L119) | `a1 int32` | `*server.Object` | 120 `sub_54A850 #1` |
| [`ctest_sub_54A900`](legacy/ctest_globals269_test.go#L123) | `a1 int32` | `*server.Object` | 124 `sub_54A900 #1` |

### `legacy/ctest_globals270_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_545210`](legacy/ctest_globals270_test.go#L21) | `a1 int32` | `*server.Object` | 22 `sub_545210 #1` |
| [`ctest_sub_545300`](legacy/ctest_globals270_test.go#L25) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 26 `sub_545300 #1` |
| [`ctest_sub_5504B0`](legacy/ctest_globals270_test.go#L29) | `a2 int32` | `*server.Object` | 30 `sub_5504B0 #1` |
| [`ctest_sub_5481C0`](legacy/ctest_globals270_test.go#L33) | `a1 int32` | `*server.Object` | 34 `sub_5481C0 #1` |
| [`ctest_sub_548220`](legacy/ctest_globals270_test.go#L37) | `a1 unsafe.Pointer` | `*server.Object` | 38 `sub_548220 #1` |
| [`ctest_sub_548220`](legacy/ctest_globals270_test.go#L37) | `a2 unsafe.Pointer` | `*server.Object` | 38 `sub_548220 #2` |
| [`ctest_sub_5488B0`](legacy/ctest_globals270_test.go#L41) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 42 `sub_5488B0 #1` |
| [`ctest_sub_5488B0`](legacy/ctest_globals270_test.go#L41) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 42 `sub_5488B0 #2` |
| [`ctest_sub_549E90`](legacy/ctest_globals270_test.go#L45) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 46 `sub_549E90 #1` |
| [`ctest_sub_54A310`](legacy/ctest_globals270_test.go#L49) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 50 `sub_54A310 #1` |
| [`ctest_sub_54A390`](legacy/ctest_globals270_test.go#L53) | `a1 int32` | `*server.Object` | 54 `sub_54A390 #1` |
| [`ctest_sub_54A750`](legacy/ctest_globals270_test.go#L57) | `a1 int32` | `*nox_object_t`<br>`*server.Object` | 58 `sub_54A750 #1` |
| [`ctest_sub_54A7D0`](legacy/ctest_globals270_test.go#L61) | `a1 int32` | `*server.Object` | 62 `sub_54A7D0 #1` |
| [`ctest_sub_54A890`](legacy/ctest_globals270_test.go#L65) | `a1 int32` | `*server.Object` | 66 `sub_54A890 #1` |
| [`ctest_sub_54AD50`](legacy/ctest_globals270_test.go#L69) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 70 `sub_54AD50 #1` |
| [`ctest_sub_54AD50`](legacy/ctest_globals270_test.go#L69) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 70 `sub_54AD50 #2` |
| [`ctest_sub_54CBD0`](legacy/ctest_globals270_test.go#L77) | `a1 int32` | `*server.Object` | 78 `sub_54CBD0 #1` |
| [`ctest_sub_54D080`](legacy/ctest_globals270_test.go#L81) | `a1 int32` | `*server.Object` | 82 `sub_54D080 #1` |
| [`ctest_sub_54C950`](legacy/ctest_globals270_test.go#L85) | `a1 int32` | `*server.Object` | 86 `sub_54C950 #1` |
| [`ctest_nox_xxx_dieCreateObject_54E010`](legacy/ctest_globals270_test.go#L89) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 90 `nox_xxx_dieCreateObject_54E010 #1` |
| [`ctest_nox_xxx_dieSpawnObject_54E070`](legacy/ctest_globals270_test.go#L93) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 94 `nox_xxx_dieSpawnObject_54E070 #1` |
| [`ctest_nox_xxx_updateShootingTrap_54F9A0`](legacy/ctest_globals270_test.go#L97) | `a1 int32` | `*server.Object` | 98 `nox_xxx_updateShootingTrap_54F9A0 #1` |
| [`ctest_nox_xxx_dieMonsterGen_54E630`](legacy/ctest_globals270_test.go#L101) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 102 `nox_xxx_dieMonsterGen_54E630 #1` |
| [`ctest_sub_54E850`](legacy/ctest_globals270_test.go#L105) | `a1 int32` | `*server.Object` | 106 `sub_54E850 #1` |
| [`ctest_sub_54E850`](legacy/ctest_globals270_test.go#L105) | `a2 int32` | `*rayTargetScan` | 106 `sub_54E850 #2` |
| [`ctest_sub_54EF60`](legacy/ctest_globals270_test.go#L109) | `a1 unsafe.Pointer` | `*server.Object` | 110 `sub_54EF60 #1` |
| [`ctest_sub_54EF60`](legacy/ctest_globals270_test.go#L109) | `a2 int32` | `*float2` | 110 `sub_54EF60 #2` |
| [`ctest_sub_54EF90`](legacy/ctest_globals270_test.go#L113) | `a2 int32` | `*types.Pointf` | 114 `sub_54EF90 #2` |
| [`ctest_sub_54EF90`](legacy/ctest_globals270_test.go#L113) | `a3 int32` | `*types.Pointf` | 114 `sub_54EF90 #3` |
| [`ctest_sub_54EF90`](legacy/ctest_globals270_test.go#L113) | `a4 int32` | `*server.Object` | 114 `sub_54EF90 #4` |
| [`ctest_sub_54FBB0`](legacy/ctest_globals270_test.go#L117) | `a1 int32` | `*server.Object` | 118 `sub_54FBB0 #1` |
| [`ctest_nox_xxx_unitIsAttackReachable_54FC50`](legacy/ctest_globals270_test.go#L121) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 122 `nox_xxx_unitIsAttackReachable_54FC50 #1` |
| [`ctest_nox_xxx_unitIsAttackReachable_54FC50`](legacy/ctest_globals270_test.go#L121) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 122 `nox_xxx_unitIsAttackReachable_54FC50 #2` |
| [`ctest_nox_xxx_collideTrigger_54FCD0`](legacy/ctest_globals270_test.go#L125) | `a1 int32` | `*server.Object` | 126 `nox_xxx_collideTrigger_54FCD0 #1` |
| [`ctest_nox_xxx_collideTrigger_54FCD0`](legacy/ctest_globals270_test.go#L125) | `a2 int32` | `*server.Object` | 126 `nox_xxx_collideTrigger_54FCD0 #2` |
| [`ctest_nox_xxx_createSpark_54FD80`](legacy/ctest_globals270_test.go#L129) | `a8 int32` | `*nox_object_t` | 130 `nox_xxx_createSpark_54FD80 #8` |
| [`ctest_sub_54FEF0`](legacy/ctest_globals270_test.go#L133) | `a2 int32` | `*server.Object` | 134 `sub_54FEF0 #1` |
| [`ctest_sub_550380`](legacy/ctest_globals270_test.go#L137) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 138 `sub_550380 #2` |

### `legacy/ctest_globals271_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_mobActionRoam_5457E0`](legacy/ctest_globals271_test.go#L13) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 14 `nox_xxx_mobActionRoam_5457E0 #1` |
| [`ctest_nox_xxx_monsterRoamDeadEnd_545BB0`](legacy/ctest_globals271_test.go#L17) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_monsterRoamDeadEnd_545BB0 #1` |
| [`ctest_nox_xxx_monsterRoamDeadEnd_545BB0`](legacy/ctest_globals271_test.go#L17) | `a2 int32` | `*server.Waypoint` | 18 `nox_xxx_monsterRoamDeadEnd_545BB0 #2` |
| [`ctest_sub_547F20`](legacy/ctest_globals271_test.go#L25) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 26 `sub_547F20 #1` |
| [`ctest_sub_547F20`](legacy/ctest_globals271_test.go#L25) | `a2 unsafe.Pointer` | `*float2` | 26 `sub_547F20 #2` |
| [`ctest_sub_548100`](legacy/ctest_globals271_test.go#L29) | `a2 int32` | `*server.Object` | 30 `sub_548100 #2` |
| [`ctest_sub_5494C0`](legacy/ctest_globals271_test.go#L33) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 34 `sub_5494C0 #1` |
| [`ctest_sub_5494C0`](legacy/ctest_globals271_test.go#L33) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 34 `sub_5494C0 #2` |
| [`ctest_sub_54B2D0`](legacy/ctest_globals271_test.go#L37) | `a1 unsafe.Pointer` | `*mapgen.Prefab` | 38 `sub_54B2D0 #1` |
| [`ctest_sub_54B2D0`](legacy/ctest_globals271_test.go#L37) | `a3 unsafe.Pointer` | `*mapgen.Room` | 38 `sub_54B2D0 #3` |
| [`ctest_sub_54B810`](legacy/ctest_globals271_test.go#L41) | `a1 int32` | `*mapgen.Room` | 42 `sub_54B810 #1` |
| [`ctest_sub_54B810`](legacy/ctest_globals271_test.go#L41) | `a2 int32` | `*mapgen.Room` | 42 `sub_54B810 #2` |
| [`ctest_sub_54B810`](legacy/ctest_globals271_test.go#L41) | `a3 unsafe.Pointer` | `*mapgen.Int2` | 42 `sub_54B810 #3` |
| [`ctest_sub_54BB20`](legacy/ctest_globals271_test.go#L45) | `a1 int32` | `*mapgen.Room` | 46 `sub_54BB20 #1` |
| [`ctest_sub_54BB20`](legacy/ctest_globals271_test.go#L45) | `a2 int32` | `*mapgen.Room` | 46 `sub_54BB20 #2` |
| [`ctest_sub_54BB20`](legacy/ctest_globals271_test.go#L45) | `a3 unsafe.Pointer` | `*mapgen.Int2` | 46 `sub_54BB20 #3` |
| [`ctest_sub_54BB20`](legacy/ctest_globals271_test.go#L45) | `a4 unsafe.Pointer` | `*mapgen.Int2` | 46 `sub_54BB20 #4` |
| [`ctest_sub_54BD90`](legacy/ctest_globals271_test.go#L49) | `a1 int32` | `*mapgen.Room` | 50 `sub_54BD90 #1` |
| [`ctest_sub_54BD90`](legacy/ctest_globals271_test.go#L49) | `a2 int32` | `*mapgen.Room` | 50 `sub_54BD90 #2` |
| [`ctest_sub_54BD90`](legacy/ctest_globals271_test.go#L49) | `a3 unsafe.Pointer` | `*mapgen.Int2` | 50 `sub_54BD90 #3` |
| [`ctest_sub_54BD90`](legacy/ctest_globals271_test.go#L49) | `a4 unsafe.Pointer` | `*mapgen.Int2` | 50 `sub_54BD90 #4` |
| [`ctest_sub_54BF20`](legacy/ctest_globals271_test.go#L53) | `a1 int32` | `*mapgen.Room` | 54 `sub_54BF20 #1` |
| [`ctest_sub_54BF20`](legacy/ctest_globals271_test.go#L53) | `a2 int32` | `*mapgen.Room` | 54 `sub_54BF20 #2` |
| [`ctest_sub_54BF20`](legacy/ctest_globals271_test.go#L53) | `a3 unsafe.Pointer` | `*mapgen.Int2` | 54 `sub_54BF20 #3` |
| [`ctest_sub_54BF20`](legacy/ctest_globals271_test.go#L53) | `a4 unsafe.Pointer` | `*mapgen.Int2` | 54 `sub_54BF20 #4` |
| [`ctest_nox_xxx_createWeapon_54C710`](legacy/ctest_globals271_test.go#L57) | `a1 int32` | `*server.Object` | 58 `nox_xxx_createWeapon_54C710 #1` |
| [`ctest_nox_xxx_playerHandleElimDeath_54D7A0`](legacy/ctest_globals271_test.go#L61) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 62 `nox_xxx_playerHandleElimDeath_54D7A0 #1` |
| [`ctest_nox_xxx_playerHandleElimDeath_54D7A0`](legacy/ctest_globals271_test.go#L61) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 62 `nox_xxx_playerHandleElimDeath_54D7A0 #2` |

### `legacy/ctest_globals272_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updateMonsterGenerator_54E930`](legacy/ctest_globals272_test.go#L9) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 10 `nox_xxx_updateMonsterGenerator_54E930 #1` |
| [`ctest_nox_xxx_mobGeneratorPick_54EBA0`](legacy/ctest_globals272_test.go#L13) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 14 `nox_xxx_mobGeneratorPick_54EBA0 #1` |
| [`ctest_nox_xxx_mobGeneratorPick_54EBA0`](legacy/ctest_globals272_test.go#L13) | `a4 int32` | `*server.Object` | 14 `nox_xxx_mobGeneratorPick_54EBA0 #3` |
| [`ctest_nox_xxx_mgenSetCreaturePos_54ED50`](legacy/ctest_globals272_test.go#L17) | `a1 int32` | `*server.Object` | 18 `nox_xxx_mgenSetCreaturePos_54ED50 #1` |
| [`ctest_nox_xxx_mgenSetCreaturePos_54ED50`](legacy/ctest_globals272_test.go#L17) | `a3 int32` | `*server.Object` | 18 `nox_xxx_mgenSetCreaturePos_54ED50 #3` |
| [`ctest_nox_xxx_mgenSetCreaturePos_54ED50`](legacy/ctest_globals272_test.go#L17) | `a4 int32` | `*server.Object` | 18 `nox_xxx_mgenSetCreaturePos_54ED50 #4` |
| [`ctest_nox_xxx_unitUpdateMover_54F740`](legacy/ctest_globals272_test.go#L21) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 22 `nox_xxx_unitUpdateMover_54F740 #1` |
| [`ctest_sub_54FFC0`](legacy/ctest_globals272_test.go#L25) | `a2 int32` | `*server.Object` | 26 `sub_54FFC0 #2` |
| [`ctest_sub_550580`](legacy/ctest_globals272_test.go#L29) | `a2 unsafe.Pointer` | `*server.Object` | 30 `sub_550580 #2` |
| [`ctest_nox_xxx_collisionCheckCircleCircle_550D00`](legacy/ctest_globals272_test.go#L33) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 34 `nox_xxx_collisionCheckCircleCircle_550D00 #1` |
| [`ctest_nox_xxx_collisionCheckCircleCircle_550D00`](legacy/ctest_globals272_test.go#L33) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 34 `nox_xxx_collisionCheckCircleCircle_550D00 #2` |
| [`ctest_sub_550F80`](legacy/ctest_globals272_test.go#L37) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 38 `sub_550F80 #1` |
| [`ctest_sub_550F80`](legacy/ctest_globals272_test.go#L37) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 38 `sub_550F80 #2` |
| [`ctest_sub_551250`](legacy/ctest_globals272_test.go#L41) | `a1 uint32` | `*server.Object`<br>`*nox_object_t` | 42 `sub_551250 #1` |
| [`ctest_sub_551250`](legacy/ctest_globals272_test.go#L41) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 42 `sub_551250 #2` |
| [`ctest_sub_551AE0`](legacy/ctest_globals272_test.go#L49) | `a1 int32` | `*server.Object` | 50 `sub_551AE0 #1` |
| [`ctest_sub_551AE0`](legacy/ctest_globals272_test.go#L49) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 50 `sub_551AE0 #2` |
| [`ctest_sub_551C40`](legacy/ctest_globals272_test.go#L53) | `a1 int32` | `*server.Object` | 54 `sub_551C40 #1` |
| [`ctest_sub_551C40`](legacy/ctest_globals272_test.go#L53) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 54 `sub_551C40 #2` |

### `legacy/ctest_globals274_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_57ADF0_ptr`](legacy/ctest_globals274_test.go#L34) | `a1 unsafe.Pointer` | `*nox_list_item_t` | 35 `sub_57ADF0 #1` |
| [`ctest_sub_57A1E0`](legacy/ctest_globals274_test.go#L62) | `a1 unsafe.Pointer` | `*server.Settings2` | 63 `sub_57A1E0 #1` |
| [`ctest_sub_57A1E0`](legacy/ctest_globals274_test.go#L62) | `a3 unsafe.Pointer` | `*nox_list_item_t` | 63 `sub_57A1E0 #3` |
| [`ctest_sub_57A3F0`](legacy/ctest_globals274_test.go#L66) | `a2 int32` | `*server.Settings2` | 67 `sub_57A3F0 #2` |
| [`ctest_sub_57A3F0`](legacy/ctest_globals274_test.go#L66) | `a3 int32` | `*nox_list_item_t` | 67 `sub_57A3F0 #3` |
| [`ctest_sub_57A4D0`](legacy/ctest_globals274_test.go#L70) | `a2 int32` | `*server.Settings2` | 71 `sub_57A4D0 #2` |
| [`ctest_sub_57A4D0`](legacy/ctest_globals274_test.go#L70) | `a3 int32` | `*nox_list_item_t` | 71 `sub_57A4D0 #3` |
| [`ctest_sub_57A620`](legacy/ctest_globals274_test.go#L74) | `a3 int32` | `*server.Settings2` | 75 `sub_57A620 #3` |
| [`ctest_sub_57AAA0`](legacy/ctest_globals274_test.go#L82) | `a2 unsafe.Pointer` | `*server.Settings2` | 83 `sub_57AAA0 #2` |
| [`ctest_sub_57AAA0`](legacy/ctest_globals274_test.go#L82) | `a3 unsafe.Pointer` | `*nox_list_item_t` | 83 `sub_57AAA0 #3` |
| [`ctest_sub_57CDB0`](legacy/ctest_globals274_test.go#L86) | `a2 unsafe.Pointer` | `*float2` | 87 `sub_57CDB0 #2` |

### `legacy/ctest_globals275_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_thing_base_draw`](legacy/ctest_globals275_test.go#L5) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 6 `nox_thing_base_draw #1` |
| [`ctest_nox_thing_armor_draw`](legacy/ctest_globals275_test.go#L9) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 10 `nox_thing_armor_draw #1` |
| [`ctest_nox_thing_armor_animate_draw`](legacy/ctest_globals275_test.go#L13) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 14 `nox_thing_armor_animate_draw #1` |
| [`ctest_nox_thing_slave_draw`](legacy/ctest_globals275_test.go#L17) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 18 `nox_thing_slave_draw #1` |
| [`ctest_nox_thing_static_draw`](legacy/ctest_globals275_test.go#L25) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 26 `nox_thing_static_draw #1` |
| [`ctest_nox_thing_static_random_draw`](legacy/ctest_globals275_test.go#L29) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 30 `nox_thing_static_random_draw #1` |
| [`ctest_nox_thing_falling_sparks_draw_4B7740`](legacy/ctest_globals275_test.go#L37) | `a2 int32` | `*noxrender.Viewport` | 38 `nox_thing_falling_sparks_draw_4B7740 #2` |
| [`ctest_nox_thing_levelup_draw`](legacy/ctest_globals275_test.go#L41) | `a1 int32` | `*noxrender.Viewport` | 42 `nox_thing_levelup_draw #1` |
| [`ctest_nox_thing_oblivion_up_draw`](legacy/ctest_globals275_test.go#L45) | `a1 int32` | `*noxrender.Viewport` | 46 `nox_thing_oblivion_up_draw #1` |
| [`ctest_nox_thing_flag_draw`](legacy/ctest_globals275_test.go#L49) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 50 `nox_thing_flag_draw #1` |
| [`ctest_nox_thing_trigger_draw`](legacy/ctest_globals275_test.go#L53) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 54 `nox_thing_trigger_draw #1` |
| [`ctest_nox_xxx_pickupGold_4F3A60_obj_pickup`](legacy/ctest_globals275_test.go#L61) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 62 `nox_xxx_pickupGold_4F3A60_obj_pickup #1` |
| [`ctest_nox_xxx_pickupGold_4F3A60_obj_pickup`](legacy/ctest_globals275_test.go#L61) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 62 `nox_xxx_pickupGold_4F3A60_obj_pickup #2` |

### `legacy/ctest_globals276_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_thing_weapon_draw`](legacy/ctest_globals276_test.go#L17) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 18 `nox_thing_weapon_draw #1` |
| [`ctest_nox_thing_weapon_animate_draw`](legacy/ctest_globals276_test.go#L21) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 22 `nox_thing_weapon_animate_draw #1` |
| [`ctest_nox_thing_spherical_shield_draw`](legacy/ctest_globals276_test.go#L25) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 26 `nox_thing_spherical_shield_draw #1` |
| [`ctest_nox_thing_glyph_draw`](legacy/ctest_globals276_test.go#L29) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 30 `nox_thing_glyph_draw #1` |
| [`ctest_nox_thing_cond_animate_draw`](legacy/ctest_globals276_test.go#L33) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 34 `nox_thing_cond_animate_draw #1` |
| [`ctest_sub_4952E0`](legacy/ctest_globals276_test.go#L45) | `a1 unsafe.Pointer` | `*deathMsgPkt276` | 46 `sub_4952E0 #1` |
| [`ctest_nox_thing_maiden_draw`](legacy/ctest_globals276_test.go#L49) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 50 `nox_thing_maiden_draw #1` |
| [`ctest_nox_thing_boulder_draw`](legacy/ctest_globals276_test.go#L53) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 54 `nox_thing_boulder_draw #1` |
| [`ctest_nox_thing_arrow_draw`](legacy/ctest_globals276_test.go#L57) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 58 `nox_thing_arrow_draw #1` |
| [`ctest_nox_thing_weak_arrow_draw`](legacy/ctest_globals276_test.go#L61) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 62 `nox_thing_weak_arrow_draw #1` |
| [`ctest_nox_client_screenParticleDraw_489700`](legacy/ctest_globals276_test.go#L65) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 66 `nox_client_screenParticleDraw_489700 #1` |
| [`ctest_sub_4EF2E0_exp_level`](legacy/ctest_globals276_test.go#L77) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 78 `sub_4EF2E0_exp_level #1` |
| [`ctest_nox_xxx_plyrGiveExp_4EF3A0_exp_level`](legacy/ctest_globals276_test.go#L81) | `a1 int32` | `*server.Object` | 82 `nox_xxx_plyrGiveExp_4EF3A0_exp_level #1` |
| [`ctest_nox_xxx_itemGetName_4E77E0_obj_util`](legacy/ctest_globals276_test.go#L85) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 86 `nox_xxx_itemGetName_4E77E0_obj_util #1` |
| [`ctest_nox_xxx_abilityRewardServ_4FB9C0_ability`](legacy/ctest_globals276_test.go#L93) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 94 `nox_xxx_abilityRewardServ_4FB9C0_ability #1` |

### `legacy/ctest_globals277_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_530A30_spell_execdur`](legacy/ctest_globals277_test.go#L17) | `a1 uintptr` | `*server.DurSpell` | 18 `sub_530A30_spell_execdur #1` |
| [`ctest_nox_thing_undead_killer_draw`](legacy/ctest_globals277_test.go#L21) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 22 `nox_thing_undead_killer_draw #1` |
| [`ctest_sub_4CCEA0`](legacy/ctest_globals277_test.go#L29) | `a1 unsafe.Pointer` | `*client.Drawable` | 30 `sub_4CCEA0 #1` |
| [`ctest_nox_thing_pressure_plate_draw`](legacy/ctest_globals277_test.go#L33) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 34 `nox_thing_pressure_plate_draw #1` |
| [`ctest_nox_thing_harpoon_draw`](legacy/ctest_globals277_test.go#L41) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 42 `nox_thing_harpoon_draw #1` |
| [`ctest_nox_thing_harpoon_rope_draw`](legacy/ctest_globals277_test.go#L45) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 46 `nox_thing_harpoon_rope_draw #1` |
| [`ctest_nox_xxx_guiObjlistLoad_4530C0`](legacy/ctest_globals277_test.go#L49) | `a1 int32` | `*nox_window` | 50 `nox_xxx_guiObjlistLoad_4530C0 #1` |
| [`ctest_nox_xxx_unitGiveXP_4EF270`](legacy/ctest_globals277_test.go#L53) | `a1 uintptr` | `*server.Object` | 54 `nox_xxx_unitGiveXP_4EF270 #1` |
| [`ctest_nox_xxx_soloMonsterKillReward_4EE500_obj_health`](legacy/ctest_globals277_test.go#L57) | `a1 uintptr` | `*server.Object` | 58 `nox_xxx_soloMonsterKillReward_4EE500_obj_health #1` |
| [`ctest_nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide`](legacy/ctest_globals277_test.go#L65) | `a1 uintptr` | `*server.Object`<br>`*nox_object_t` | 66 `nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide #1` |
| [`ctest_nox_thing_vortex_draw`](legacy/ctest_globals277_test.go#L69) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 70 `nox_thing_vortex_draw #1` |
| [`ctest_nox_thing_summon_effect_draw`](legacy/ctest_globals277_test.go#L73) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 74 `nox_thing_summon_effect_draw #1` |
| [`ctest_sub_49B4B0`](legacy/ctest_globals277_test.go#L85) | `a1 unsafe.Pointer` | `*gameOverStats277` | 86 `sub_49B4B0 #1` |

### `legacy/ctest_globals278_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_thing_door_draw`](legacy/ctest_globals278_test.go#L5) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 6 `nox_thing_door_draw #1` |
| [`ctest_nox_thing_monster_gen_draw`](legacy/ctest_globals278_test.go#L9) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 10 `nox_thing_monster_gen_draw #1` |
| [`ctest_nox_thing_bubble_draw`](legacy/ctest_globals278_test.go#L13) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 14 `nox_thing_bubble_draw #1` |
| [`ctest_sub_4CBF60`](legacy/ctest_globals278_test.go#L33) | `a1 uintptr` | `*nox_window` | 34 `sub_4CBF60 #1` |
| [`ctest_sub_4CBF60`](legacy/ctest_globals278_test.go#L33) | `a3 int32` | `*nox_window` | 34 `sub_4CBF60 #3` |
| [`ctest_sub_4A22A0`](legacy/ctest_globals278_test.go#L37) | `a1 uintptr` | `*nox_window` | 38 `sub_4A22A0 #1` |
| [`ctest_sub_4A22A0`](legacy/ctest_globals278_test.go#L37) | `a2 unsafe.Pointer` | `*nox_window_data` | 38 `sub_4A22A0 #2` |
| [`ctest_nox_xxx_gui_4AD320`](legacy/ctest_globals278_test.go#L49) | `a1 int32` | `*nox_window` | 50 `nox_xxx_gui_4AD320 #1` |
| [`ctest_sub_4A4A20`](legacy/ctest_globals278_test.go#L57) | `a3 unsafe.Pointer` | `*nox_window` | 58 `sub_4A4A20 #3` |
| [`ctest_nox_xxx_dieArmor_54E170_obj_die`](legacy/ctest_globals278_test.go#L65) | `a1 uintptr` | `*server.Object`<br>`*nox_object_t` | 66 `nox_xxx_dieArmor_54E170_obj_die #1` |
| [`ctest_nox_xxx_dieWeapon_54E370_obj_die`](legacy/ctest_globals278_test.go#L69) | `a1 uintptr` | `*server.Object`<br>`*nox_object_t` | 70 `nox_xxx_dieWeapon_54E370_obj_die #1` |
| [`ctest_nox_thing_animate_draw`](legacy/ctest_globals278_test.go#L73) | `a1 unsafe.Pointer` | `*nox_draw_viewport_t` | 74 `nox_thing_animate_draw #1` |

### `legacy/ctest_globals279_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_451CF0`](legacy/ctest_globals279_test.go#L33) | `a1 unsafe.Pointer` | `*soundInstance` | 34 `sub_451CF0 #1` |
| [`ctest_sub_451DC0`](legacy/ctest_globals279_test.go#L37) | `a1 uintptr` | `*soundInstance` | 38 `sub_451DC0 #1` |
| [`ctest_sub_452580`](legacy/ctest_globals279_test.go#L41) | `a1 unsafe.Pointer` | `*soundInstance` | 42 `sub_452580 #1` |
| [`ctest_sub_452770`](legacy/ctest_globals279_test.go#L45) | `a1 unsafe.Pointer` | `*nox_audio_voice_t`<br>`*audio.Voice` | 46 `sub_452770 #1` |
| [`ctest_nox_xxx_createAtImpl_4191D0`](legacy/ctest_globals279_test.go#L53) | `a2 unsafe.Pointer` | `*server.ObjectTeam` | 54 `nox_xxx_createAtImpl_4191D0 #2` |
| [`ctest_nox_gui_newScrollListBox_4A4310`](legacy/ctest_globals279_test.go#L57) | `a7 uintptr` | `*nox_window_data` | 58 `nox_gui_newScrollListBox_4A4310 #7` |
| [`ctest_nox_xxx_mapgen_522AD0`](legacy/ctest_globals279_test.go#L61) | `a1 unsafe.Pointer` | `*mapgen.Room` | 62 `nox_xxx_mapgen_522AD0 #1` |
| [`ctest_nox_xxx_mapgen_522AD0`](legacy/ctest_globals279_test.go#L61) | `a2 uintptr` | `*mapgen.ThemeExit` | 62 `nox_xxx_mapgen_522AD0 #2` |
| [`ctest_nox_xxx_mapGenMakeExit_522A40`](legacy/ctest_globals279_test.go#L65) | `a1 uintptr` | `*mapgen.Theme` | 66 `nox_xxx_mapGenMakeExit_522A40 #1` |
| [`ctest_nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate`](legacy/ctest_globals279_test.go#L73) | `a1 uintptr` | `*mapgen.Theme` | 74 `nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate #1` |

### `legacy/ctest_globals280_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_playerInfoStructParser_0`](legacy/ctest_globals280_test.go#L9) | `a1 unsafe.Pointer` | `*playerInfoLookup280` | 10 `playerInfoStructParser_0 #1` |
| [`ctest_playerInfoStructParser_1`](legacy/ctest_globals280_test.go#L13) | `a1 unsafe.Pointer` | `*playerInfoLookup280` | 14 `playerInfoStructParser_1 #1` |
| [`ctest_playerDropATrap`](legacy/ctest_globals280_test.go#L21) | `p int32` | `*server.Object` | 22 `playerDropATrap #1` |
| [`ctest_nox_thing_magic_draw`](legacy/ctest_globals280_test.go#L25) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 26 `nox_thing_magic_draw #1` |
| [`ctest_nox_thing_magic_missle_draw`](legacy/ctest_globals280_test.go#L29) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 30 `nox_thing_magic_missle_draw #1` |
| [`ctest_nox_thing_magic_missle_tail_link_draw`](legacy/ctest_globals280_test.go#L33) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 34 `nox_thing_magic_missle_tail_link_draw #1` |
| [`ctest_nox_thing_magic_tail_link_draw`](legacy/ctest_globals280_test.go#L37) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 38 `nox_thing_magic_tail_link_draw #1` |
| [`ctest_sub_4C15D0`](legacy/ctest_globals280_test.go#L65) | `a1 int32` | `*tradeRequest` | 66 `sub_4C15D0 #1` |
| [`ctest_sub_4C3CD0`](legacy/ctest_globals280_test.go#L77) | `a1 int32` | `*nox_window` | 78 `sub_4C3CD0 #1` |
| [`ctest_sub_4C3CD0`](legacy/ctest_globals280_test.go#L77) | `a3 int32` | `*nox_window` | 78 `sub_4C3CD0 #3` |
| [`ctest_sub_453C00`](legacy/ctest_globals280_test.go#L81) | `a3 unsafe.Pointer` | `*nox_window` | 82 `sub_453C00 #3` |

### `legacy/ctest_globals281_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_draw_44C650_free_kind`](legacy/ctest_globals281_test.go#L27) | `p unsafe.Pointer` | `*table245` | 28 `nox_xxx_draw_44C650_free_kind #1` |
| [`ctest_sub_4C27F0`](legacy/ctest_globals281_test.go#L67) | `a1 unsafe.Pointer` | `*nox_window` | 68 `sub_4C27F0 #1` |
| [`ctest_nox_thing_plasma_draw`](legacy/ctest_globals281_test.go#L79) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 80 `nox_thing_plasma_draw #1` |

### `legacy/ctest_globals282_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_menuGameOnButton_445840`](legacy/ctest_globals282_test.go#L5) | `a1 unsafe.Pointer` | `*nox_window` | 6 `nox_xxx_menuGameOnButton_445840 #1` |
| [`ctest_nox_xxx_menuGameOnButton_445840`](legacy/ctest_globals282_test.go#L5) | `a3 unsafe.Pointer` | `*nox_window` | 6 `nox_xxx_menuGameOnButton_445840 #3` |
| [`ctest_nox_xxx_guiServerPlayersLoad_456270`](legacy/ctest_globals282_test.go#L10) | `a1 int32` | `*nox_window` | 11 `nox_xxx_guiServerPlayersLoad_456270 #1` |
| [`ctest_sub_4567C0`](legacy/ctest_globals282_test.go#L13) | `a3 unsafe.Pointer` | `*nox_window` | 14 `sub_4567C0 #3` |
| [`ctest_sub_457010`](legacy/ctest_globals282_test.go#L16) | `a1 int32` | `*server.Team` | 17 `sub_457010 #1` |
| [`ctest_sub_4B6770`](legacy/ctest_globals282_test.go#L27) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 28 `sub_4B6770 #1` |
| [`ctest_nox_thing_magic_sparkle_draw`](legacy/ctest_globals282_test.go#L30) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 31 `nox_thing_magic_sparkle_draw #1` |
| [`ctest_nox_thing_pixie_draw`](legacy/ctest_globals282_test.go#L33) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 34 `nox_thing_pixie_draw #1` |
| [`ctest_nox_thing_pixie_dust_draw`](legacy/ctest_globals282_test.go#L36) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 37 `nox_thing_pixie_dust_draw #1` |
| [`ctest_nox_thing_blue_rain_spark_draw`](legacy/ctest_globals282_test.go#L39) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | 40 `nox_thing_blue_rain_spark_draw #1` |
| [`ctest_nox_thing_rain_orb_draw`](legacy/ctest_globals282_test.go#L42) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 43 `nox_thing_rain_orb_draw #1` |
| [`ctest_nox_thing_red_spark_draw`](legacy/ctest_globals282_test.go#L45) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | 46 `nox_thing_red_spark_draw #1` |
| [`ctest_nox_thing_blue_spark_draw`](legacy/ctest_globals282_test.go#L48) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | 49 `nox_thing_blue_spark_draw #1` |
| [`ctest_nox_thing_cyan_spark_draw`](legacy/ctest_globals282_test.go#L51) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | 52 `nox_thing_cyan_spark_draw #1` |
| [`ctest_nox_thing_green_spark_draw`](legacy/ctest_globals282_test.go#L54) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | 55 `nox_thing_green_spark_draw #1` |
| [`ctest_nox_thing_yellow_spark_draw`](legacy/ctest_globals282_test.go#L57) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | 58 `nox_thing_yellow_spark_draw #1` |
| [`ctest_nox_thing_violet_spark_draw`](legacy/ctest_globals282_test.go#L60) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | 61 `nox_thing_violet_spark_draw #1` |
| [`ctest_nox_thing_death_ball_spark_draw`](legacy/ctest_globals282_test.go#L63) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | 64 `nox_thing_death_ball_spark_draw #1` |
| [`ctest_nox_thing_white_spark_draw`](legacy/ctest_globals282_test.go#L66) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | 67 `nox_thing_white_spark_draw #1` |
| [`ctest_nox_thing_glow_orb_draw`](legacy/ctest_globals282_test.go#L69) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | 70 `nox_thing_glow_orb_draw #1` |
| [`ctest_nox_thing_glow_orb_move_draw`](legacy/ctest_globals282_test.go#L72) | `vp unsafe.Pointer` | `*nox_draw_viewport_t` | 73 `nox_thing_glow_orb_move_draw #1` |

### `legacy/ctest_globals283_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_client_handlePacketInform_4C9BF0`](legacy/ctest_globals283_test.go#L9) | `a1 int32` | `*deathReport` | 10 `nox_client_handlePacketInform_4C9BF0 #1` |
| [`ctest_sub_471160`](legacy/ctest_globals283_test.go#L14) | `a1 int32` | `*nox_window` | 15 `sub_471160 #1` |
| [`ctest_nox_xxx_guiHealthManaTubeDraw_471D10`](legacy/ctest_globals283_test.go#L18) | `x int32` | `*nox_window` | 19 `nox_xxx_guiHealthManaTubeDraw_471D10 #1` |

### `legacy/ctest_globals284_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_43EE00`](legacy/ctest_globals284_test.go#L59) | `a1 unsafe.Pointer` | `*AudioSample` | 60 `sub_43EE00 #1` |
| [`ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch`](legacy/ctest_globals284_test.go#L85) | `v10p unsafe.Pointer` | `*server.PlayerUpdateData` | 86 `nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch #6` |
| [`ctest_nox_xxx_bookDrawList_45BD40`](legacy/ctest_globals284_test.go#L95) | `a1 int32` | `*nox_window` | 96 `nox_xxx_bookDrawList_45BD40 #1` |
| [`ctest_nox_xxx_bookDrawFn_45C7D0`](legacy/ctest_globals284_test.go#L101) | `a1 unsafe.Pointer` | `*nox_window` | 102 `nox_xxx_bookDrawFn_45C7D0 #1` |
| [`ctest_nox_xxx_lightningProc2_4BAE60`](legacy/ctest_globals284_test.go#L112) | `a4 unsafe.Pointer` | `*int2` | 113 `nox_xxx_lightningProc2_4BAE60 #4` |
| [`ctest_nox_thing_lightning_draw`](legacy/ctest_globals284_test.go#L115) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 116 `nox_thing_lightning_draw #1` |
| [`ctest_nox_thing_chain_lightning_bolt_draw`](legacy/ctest_globals284_test.go#L118) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 119 `nox_thing_chain_lightning_bolt_draw #1` |
| [`ctest_nox_thing_energy_bolt_draw`](legacy/ctest_globals284_test.go#L121) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 122 `nox_thing_energy_bolt_draw #1` |
| [`ctest_nox_thing_green_bolt_draw`](legacy/ctest_globals284_test.go#L124) | `a1 unsafe.Pointer` | `*noxrender.Viewport` | 125 `nox_thing_green_bolt_draw #1` |

### `legacy/ctest_globals285_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_46F080`](legacy/ctest_globals285_test.go#L24) | `a1 int32` | `*nox_window` | 25 `sub_46F080 #1` |
| [`ctest_sub_46F080`](legacy/ctest_globals285_test.go#L24) | `a2 int32` | `*nox_window_data` | 25 `sub_46F080 #2` |

### `legacy/ctest_globals286_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_44E8E0`](legacy/ctest_globals286_test.go#L29) | `a2 int32` | `*nox_window_data` | 30 `sub_44E8E0 #2` |
| [`ctest_sub_44F0F0`](legacy/ctest_globals286_test.go#L32) | `a2 int32` | `*nox_window_data` | 33 `sub_44F0F0 #2` |
| [`ctest_sub_44F300`](legacy/ctest_globals286_test.go#L35) | `a2 int32` | `*nox_window_data` | 36 `sub_44F300 #2` |
| [`ctest_nox_client_showQuestBriefing2_450980`](legacy/ctest_globals286_test.go#L41) | `a1 int32` | `*questBriefingMsg` | 42 `nox_client_showQuestBriefing2_450980 #1` |
| [`ctest_nox_client_showQuestBriefing_450A30`](legacy/ctest_globals286_test.go#L44) | `a1 int32` | `*questBriefingMsg` | 45 `nox_client_showQuestBriefing_450A30 #1` |
| [`ctest_nox_xxx_spellPutInBox_45DEB0`](legacy/ctest_globals286_test.go#L49) | `a1 unsafe.Pointer` | `*quickBar` | 50 `nox_xxx_spellPutInBox_45DEB0 #1` |
| [`ctest_sub_45F480`](legacy/ctest_globals286_test.go#L61) | `a1 int32` | `*nox_window` | 62 `sub_45F480 #1` |
| [`ctest_sub_45F9B0`](legacy/ctest_globals286_test.go#L64) | `a1 unsafe.Pointer` | `*nox_window` | 65 `sub_45F9B0 #1` |
| [`ctest_nox_xxx_quickbarDraw_45FAC0`](legacy/ctest_globals286_test.go#L67) | `a1 unsafe.Pointer` | `*nox_window` | 68 `nox_xxx_quickbarDraw_45FAC0 #1` |
| [`ctest_nox_xxx_quickBarDrawFn_45FBD0`](legacy/ctest_globals286_test.go#L70) | `yTop int32` | `*nox_window` | 71 `nox_xxx_quickBarDrawFn_45FBD0 #1` |
| [`ctest_nox_xxx_quickBarWarriorDraw_45FDE0`](legacy/ctest_globals286_test.go#L73) | `yTop int32` | `*nox_window` | 74 `nox_xxx_quickBarWarriorDraw_45FDE0 #1` |

### `legacy/ctest_globals287_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest287ProcPre`](legacy/ctest_globals287_test.go#L33) | `a3 int` | `*nox_window` | 34 `nox_xxx_guiServerOptionsProcPre_4585D0 #3` |

### `legacy/ctest_globals288_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest288ServerInfoBlock`](legacy/ctest_globals288_test.go#L91) | `a1 int` | `*Nox_gui_server_ent_t` | 92 `nox_client_gui_serverInfoBlock_4394D0 #1` |
| [`ctest288WindowMultiplayerSub`](legacy/ctest_globals288_test.go#L94) | `a3 unsafe.Pointer` | `*nox_window` | 95 `nox_xxx_windowMultiplayerSub_439E70 #3` |

### `legacy/ctest_globals289_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest289SpritePickup`](legacy/ctest_globals289_test.go#L5) | `a3 unsafe.Pointer` | `*server.ModifierInitData` | 6 `nox_xxx_spritePickup_461660 #3` |
| [`ctest289Sub4649B0`](legacy/ctest_globals289_test.go#L17) | `a1 int` | `*client.Drawable` | 18 `sub_4649B0 #1` |

### `legacy/ctest_globals290_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest290CliPlayerRespawn`](legacy/ctest_globals290_test.go#L24) | `a1 int` | `*server.Player` | 25 `nox_xxx_cliPlayerRespawn_417680 #1` |
| [`ctest290Sub417F50`](legacy/ctest_globals290_test.go#L30) | `a1 int` | `*server.Object`<br>`*nox_object_t` | 30 `sub_417F50 #1` |

### `legacy/ctest_globals291_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_545240`](legacy/ctest_globals291_test.go#L5) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 6 `sub_545240 #1` |
| [`ctest_sub_545240`](legacy/ctest_globals291_test.go#L5) | `a2 *float32` | `*float2` | 6 `sub_545240 #2` |
| [`ctest_sub_545340`](legacy/ctest_globals291_test.go#L9) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 10 `sub_545340 #1` |
| [`ctest_nox_xxx_BuildWaypointPath_547F70`](legacy/ctest_globals291_test.go#L13) | `a2 int32` | `*nox_waypoint_t` | 14 `nox_xxx_BuildWaypointPath_547F70 #2` |
| [`ctest_sub_54A990`](legacy/ctest_globals291_test.go#L17) | `a3 int32` | `*server.Object` | 18 `sub_54A990 #3` |
| [`ctest_nox_xxx_playerCursorScanFn_54AFB0`](legacy/ctest_globals291_test.go#L21) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 22 `nox_xxx_playerCursorScanFn_54AFB0 #1` |
| [`ctest_nox_xxx_playerCursorScanFn_54AFB0`](legacy/ctest_globals291_test.go#L21) | `a2 *float32` | `*float2` | 22 `nox_xxx_playerCursorScanFn_54AFB0 #2` |
| [`ctest_nox_xxx_unitCreatureCopyUC_54F2B0`](legacy/ctest_globals291_test.go#L25) | `a1 int32` | `*server.Object` | 26 `nox_xxx_unitCreatureCopyUC_54F2B0 #1` |
| [`ctest_nox_xxx_unitCreatureCopyUC_54F2B0`](legacy/ctest_globals291_test.go#L25) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 26 `nox_xxx_unitCreatureCopyUC_54F2B0 #2` |
| [`ctest_sub_550760`](legacy/ctest_globals291_test.go#L29) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 30 `sub_550760 #1` |
| [`ctest_sub_550A10`](legacy/ctest_globals291_test.go#L33) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 34 `sub_550A10 #1` |
| [`ctest_nox_xxx_diePlayer_54D2B0`](legacy/ctest_globals291_test.go#L45) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 46 `nox_xxx_diePlayer_54D2B0 #1` |
| [`ctest_nox_xxx_playerUpdateScore_54D980`](legacy/ctest_globals291_test.go#L49) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 50 `nox_xxx_playerUpdateScore_54D980 #1` |
| [`ctest_nox_xxx_playerUpdateScore_54D980`](legacy/ctest_globals291_test.go#L49) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 50 `nox_xxx_playerUpdateScore_54D980 #2` |
| [`ctest_nox_xxx_playerUpdateScore_54D980`](legacy/ctest_globals291_test.go#L49) | `a3 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 50 `nox_xxx_playerUpdateScore_54D980 #3` |
| [`ctest_nox_xxx_playerHandleKotrDeath_54DC40`](legacy/ctest_globals291_test.go#L53) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 54 `nox_xxx_playerHandleKotrDeath_54DC40 #1` |
| [`ctest_nox_xxx_playerHandleKotrDeath_54DC40`](legacy/ctest_globals291_test.go#L53) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 54 `nox_xxx_playerHandleKotrDeath_54DC40 #2` |

### `legacy/ctest_globals292_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_guiKick_48D0A0`](legacy/ctest_globals292_test.go#L5) | `a3 *int32` | `*nox_window` | 6 `nox_xxx_guiKick_48D0A0 #3` |
| [`ctest_sub_48D5A0`](legacy/ctest_globals292_test.go#L9) | `a1 int32` | `*sequenceMessage` | 10 `sub_48D5A0 #1` |
| [`ctest_nox_xxx_netCliProcUpdateStream_494A60`](legacy/ctest_globals292_test.go#L29) | `a3 *uint32` | `*image.Point` | 30 `nox_xxx_netCliProcUpdateStream_494A60 #3` |
| [`ctest_nox_xxx_netCliUpdateStream2_494C30`](legacy/ctest_globals292_test.go#L33) | `a3 *int32` | `*image.Point` | 34 `nox_xxx_netCliUpdateStream2_494C30 #3` |
| [`ctest_sub_495210`](legacy/ctest_globals292_test.go#L37) | `a1 int32` | `*deathReport` | 38 `sub_495210 #1` |
| [`ctest_nox_xxx_createTextBubble_48D880`](legacy/ctest_globals292_test.go#L72) | `pkt unsafe.Pointer` | `*textBubblePacket292` | 73 `nox_xxx_createTextBubble_48D880 #1` |
| [`ctest_sub_48DCF0`](legacy/ctest_globals292_test.go#L75) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 76 `sub_48DCF0 #1` |

### `legacy/ctest_globals293_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_495500`](legacy/ctest_globals293_test.go#L12) | `a1 unsafe.Pointer` | `*deathFeedEntry293` | 13 `sub_495500 #1` |
| [`ctest_nox_xxx_fxDrawTurnUndead_499880`](legacy/ctest_globals293_test.go#L15) | `a1 unsafe.Pointer` | `*point16_293` | 16 `nox_xxx_fxDrawTurnUndead_499880 #1` |
| [`ctest_sub_495D00`](legacy/ctest_globals293_test.go#L19) | `a1 *uint32` | `*client.Drawable` | 20 `sub_495D00 #1` |
| [`ctest_sub_495D00`](legacy/ctest_globals293_test.go#L19) | `a2 int32` | `*spriteTrail` | 20 `sub_495D00 #2` |
| [`ctest_sub_495D00`](legacy/ctest_globals293_test.go#L19) | `a3 *uint32` | `*noxrender.Viewport` | 20 `sub_495D00 #3` |
| [`ctest_sub_49B420`](legacy/ctest_globals293_test.go#L27) | `a3 *int32` | `*nox_window` | 28 `sub_49B420 #3` |
| [`ctest_nox_xxx_wnd_49C760`](legacy/ctest_globals293_test.go#L31) | `a3 *int32` | `*nox_window` | 32 `nox_xxx_wnd_49C760 #3` |

### `legacy/ctest_globals294_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_creatureActuallyMove_50D3B0`](legacy/ctest_globals294_test.go#L17) | `a1 *float32` | `*server.Object` | 18 `nox_xxx_creatureActuallyMove_50D3B0 #1` |
| [`ctest_sub_50D2A0`](legacy/ctest_globals294_test.go#L21) | `a1 int32` | `*server.Object` | 22 `sub_50D2A0 #1` |
| [`ctest_sub_50D2A0`](legacy/ctest_globals294_test.go#L21) | `a2 int32` | `*u32Pair294` | 22 `sub_50D2A0 #2` |
| [`ctest_sub_50D2E0`](legacy/ctest_globals294_test.go#L25) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 26 `sub_50D2E0 #1` |
| [`ctest_nox_xxx_creatureSetMovePath_50D5A0`](legacy/ctest_globals294_test.go#L37) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 38 `nox_xxx_creatureSetMovePath_50D5A0 #1` |
| [`ctest_sub_50DE80`](legacy/ctest_globals294_test.go#L41) | `a2 *float32` | `*float2` | 42 `sub_50DE80 #2` |

### `legacy/ctest_globals295_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updateSentryGlobe_510E60`](legacy/ctest_globals295_test.go#L19) | `a1 int32` | `*server.Object` | 20 `nox_xxx_updateSentryGlobe_510E60 #1` |
| [`ctest_nox_xxx_monsterGoPatrol_515680`](legacy/ctest_globals295_test.go#L27) | `pt unsafe.Pointer` | `*monsterPatrolArgs295` | 28 `nox_xxx_monsterGoPatrol_515680 #2` |
| [`ctest_sub_5180B0`](legacy/ctest_globals295_test.go#L35) | `a1 int32` | `*server.Object` | 36 `sub_5180B0 #1` |
| [`ctest_sub_5180B0`](legacy/ctest_globals295_test.go#L35) | `a2 int32` | `*radiusArgs` | 36 `sub_5180B0 #2` |
| [`ctest_nox_xxx_netSpriteUpdate_518AE0`](legacy/ctest_globals295_test.go#L39) | `a1 int32` | `*nox_object_t` | 40 `nox_xxx_netSpriteUpdate_518AE0 #1` |
| [`ctest_nox_xxx_netSpriteUpdate_518AE0`](legacy/ctest_globals295_test.go#L39) | `a3 *uint32` | `*nox_object_t`<br>`*server.Object` | 40 `nox_xxx_netSpriteUpdate_518AE0 #3` |
| [`ctest_nox_xxx_spawnHecubahQuest_51A5A0`](legacy/ctest_globals295_test.go#L47) | `pos unsafe.Pointer` | `*float2` | 48 `nox_xxx_spawnHecubahQuest_51A5A0 #1` |
| [`ctest_nox_xxx_spawnNecroQuest_51A7A0`](legacy/ctest_globals295_test.go#L51) | `pos unsafe.Pointer` | `*float2` | 52 `nox_xxx_spawnNecroQuest_51A7A0 #1` |
| [`ctest_sub_51D5E0`](legacy/ctest_globals295_test.go#L63) | `a1 *float32` | `*types.Pointf` | 64 `sub_51D5E0 #1` |

### `legacy/ctest_globals296_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4282F0`](legacy/ctest_globals296_test.go#L14) | `a1 int32` | `*gameReport` | 15 `sub_4282F0 #1` |
| [`ctest_sub_4282F0`](legacy/ctest_globals296_test.go#L14) | `a2 int32` | `*reportPlayer` | 15 `sub_4282F0 #2` |
| [`ctest_nox_server_mapRWPolygons_428CD0`](legacy/ctest_globals296_test.go#L17) | `a1 int32` | `*mapio.MapCorners` | 18 `nox_server_mapRWPolygons_428CD0 #1` |
| [`ctest_sub_429450`](legacy/ctest_globals296_test.go#L20) | `a1 unsafe.Pointer` | `*server.Wall` | 21 `sub_429450 #1` |
| [`ctest_sub_429450`](legacy/ctest_globals296_test.go#L20) | `a2 unsafe.Pointer` | `*mapio.MapCorners` | 21 `sub_429450 #2` |
| [`ctest_nox_xxx_wall_4296E0`](legacy/ctest_globals296_test.go#L23) | `a1 unsafe.Pointer` | `*server.Wall` | 24 `nox_xxx_wall_4296E0 #1` |
| [`ctest_nox_xxx_wall_4296E0`](legacy/ctest_globals296_test.go#L23) | `a2 unsafe.Pointer` | `*mapio.MapCorners` | 24 `nox_xxx_wall_4296E0 #2` |
| [`ctest_sub_429A00`](legacy/ctest_globals296_test.go#L26) | `a1 unsafe.Pointer` | `*server.Wall` | 27 `sub_429A00 #1` |
| [`ctest_sub_429A00`](legacy/ctest_globals296_test.go#L26) | `a2 unsafe.Pointer` | `*mapio.MapCorners` | 27 `sub_429A00 #2` |
| [`ctest_nox_server_mapRWWindowWalls_4292C0`](legacy/ctest_globals296_test.go#L39) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 40 `nox_server_mapRWWindowWalls_4292C0 #1` |
| [`ctest_nox_server_mapRWDestructableWalls_429530`](legacy/ctest_globals296_test.go#L42) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 43 `nox_server_mapRWDestructableWalls_429530 #1` |
| [`ctest_nox_server_mapRWSecretWalls_4297C0`](legacy/ctest_globals296_test.go#L45) | `a1 unsafe.Pointer` | `*mapio.MapCorners` | 46 `nox_server_mapRWSecretWalls_4297C0 #1` |

### `legacy/ctest_globals297_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_42ADA0`](legacy/ctest_globals297_test.go#L20) | `a1 int32` | `*gameReport` | 21 `sub_42ADA0 #1` |
| [`ctest_sub_42B810`](legacy/ctest_globals297_test.go#L23) | `a1 unsafe.Pointer` | `*scoreReport` | 24 `sub_42B810 #1` |
| [`ctest_sub_439050`](legacy/ctest_globals297_test.go#L38) | `a1 int32` | `*nox_window` | 39 `sub_439050 #1` |
| [`ctest_sub_439050`](legacy/ctest_globals297_test.go#L38) | `a3 unsafe.Pointer` | `*nox_window` | 39 `sub_439050 #3` |
| [`ctest_sub_439D00`](legacy/ctest_globals297_test.go#L41) | `a1 unsafe.Pointer` | `*nox_window` | 42 `sub_439D00 #1` |
| [`ctest_sub_438EF0`](legacy/ctest_globals297_test.go#L50) | `a1 unsafe.Pointer` | `*nox_window` | 51 `sub_438EF0 #1` |

### `legacy/ctest_globals298_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_windowAdvancedServProc_4BDDB0`](legacy/ctest_globals298_test.go#L65) | `a3 unsafe.Pointer` | `*nox_window` | 66 `nox_xxx_windowAdvancedServProc_4BDDB0 #3` |
| [`ctest_sub_4BE330`](legacy/ctest_globals298_test.go#L68) | `a3 unsafe.Pointer` | `*nox_window` | 69 `sub_4BE330 #3` |
| [`ctest_sub_4BFCD0`](legacy/ctest_globals298_test.go#L74) | `a3 unsafe.Pointer` | `*nox_window` | 75 `sub_4BFCD0 #3` |
| [`ctest_sub_4BFDD0`](legacy/ctest_globals298_test.go#L77) | `a1 unsafe.Pointer` | `*nox_window` | 78 `sub_4BFDD0 #1` |
| [`ctest_sub_4C01C0`](legacy/ctest_globals298_test.go#L83) | `a3 unsafe.Pointer` | `*nox_window` | 84 `sub_4C01C0 #3` |
| [`ctest_sub_4BE120`](legacy/ctest_globals298_test.go#L105) | `a1 unsafe.Pointer` | `*server.Settings` | 106 `sub_4BE120 #1` |
| [`ctest_sub_4BF7E0`](legacy/ctest_globals298_test.go#L108) | `a1 unsafe.Pointer` | `*int2` | 109 `sub_4BF7E0 #1` |

### `legacy/ctest_globals299_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4C0C90`](legacy/ctest_globals299_test.go#L8) | `a3 unsafe.Pointer` | `*nox_window` | 9 `sub_4C0C90 #3` |
| [`ctest_nox_xxx_netP2PStartTrade_4C1320`](legacy/ctest_globals299_test.go#L11) | `a1 int32` | `*tradeStartPacket` | 12 `nox_xxx_netP2PStartTrade_4C1320 #1` |
| [`ctest_nox_xxx_tradeClientAddItem_4C1790`](legacy/ctest_globals299_test.go#L17) | `a1 int32` | `*tradeAddItemPkt299` | 18 `nox_xxx_tradeClientAddItem_4C1790 #1` |
| [`ctest_sub_4C1B50`](legacy/ctest_globals299_test.go#L20) | `a1 int32` | `*tradeGoldPkt299` | 21 `sub_4C1B50 #1` |
| [`ctest_nox_xxx_clientOrderCreature_4C2A60`](legacy/ctest_globals299_test.go#L35) | `a1 int32` | `*windowWidgetInt299` | 36 `nox_xxx_clientOrderCreature_4C2A60 #1` |
| [`ctest_nox_xxx_wndSummonProc_4C2B10`](legacy/ctest_globals299_test.go#L38) | `a1 unsafe.Pointer` | `*nox_window` | 39 `nox_xxx_wndSummonProc_4C2B10 #1` |
| [`ctest_sub_4C3A60`](legacy/ctest_globals299_test.go#L41) | `a1 unsafe.Pointer` | `*nox_window` | 42 `sub_4C3A60 #1` |

### `legacy/ctest_globals300_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_gui_newProgressBar_4CAF10`](legacy/ctest_globals300_test.go#L8) | `a1 int32` | `*nox_window` | 9 `nox_gui_newProgressBar_4CAF10 #1` |
| [`ctest_nox_gui_newProgressBar_4CAF10`](legacy/ctest_globals300_test.go#L8) | `a7 unsafe.Pointer` | `*nox_window_data` | 9 `nox_gui_newProgressBar_4CAF10 #7` |
| [`ctest_sub_4CC140`](legacy/ctest_globals300_test.go#L13) | `a1 unsafe.Pointer` | `*nox_window` | 14 `sub_4CC140 #1` |
| [`ctest_sub_4CCD00`](legacy/ctest_globals300_test.go#L25) | `a2 int32` | `*client.Drawable` | 26 `sub_4CCD00 #2` |
| [`ctest_nox_xxx_updDrawFist_4CCDB0`](legacy/ctest_globals300_test.go#L28) | `a2 int32` | `*client.Drawable` | 29 `nox_xxx_updDrawFist_4CCDB0 #2` |
| [`ctest_sub_4CCE70`](legacy/ctest_globals300_test.go#L31) | `a2 unsafe.Pointer` | `*client.Drawable` | 32 `sub_4CCE70 #2` |
| [`ctest_sub_4CD090`](legacy/ctest_globals300_test.go#L34) | `a2 unsafe.Pointer` | `*client.Drawable` | 35 `sub_4CD090 #2` |
| [`ctest_sub_4CD0C0`](legacy/ctest_globals300_test.go#L37) | `a2 unsafe.Pointer` | `*client.Drawable` | 38 `sub_4CD0C0 #2` |
| [`ctest_sub_4CD0F0`](legacy/ctest_globals300_test.go#L40) | `a2 unsafe.Pointer` | `*client.Drawable` | 41 `sub_4CD0F0 #2` |
| [`ctest_sub_4CD120`](legacy/ctest_globals300_test.go#L43) | `a2 unsafe.Pointer` | `*client.Drawable` | 44 `sub_4CD120 #2` |
| [`ctest_nox_xxx_sprite_4CA540`](legacy/ctest_globals300_test.go#L53) | `vp unsafe.Pointer` | `*noxrender.Viewport` | 54 `nox_xxx_sprite_4CA540 #1` |
| [`ctest_nox_xxx_sprite_4CA540`](legacy/ctest_globals300_test.go#L53) | `dr unsafe.Pointer` | `*client.Drawable`<br>`*nox_drawable` | 54 `nox_xxx_sprite_4CA540 #2` |

### `legacy/ctest_globals301_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4626C0`](legacy/ctest_globals301_test.go#L17) | `a1 int32` | `*client.Drawable` | 18 `sub_4626C0 #1` |
| [`ctest_sub_462700`](legacy/ctest_globals301_test.go#L20) | `a1 int32` | `*client.Drawable` | 21 `sub_462700 #1` |
| [`ctest_sub_4633B0`](legacy/ctest_globals301_test.go#L23) | `a1 int32` | `*client.Drawable` | 24 `sub_4633B0 #1` |
| [`ctest_nox_xxx_clientTradeMB_4657E0`](legacy/ctest_globals301_test.go#L29) | `a1 unsafe.Pointer` | `*int2` | 30 `nox_xxx_clientTradeMB_4657E0 #1` |
| [`ctest_sub_465CD0`](legacy/ctest_globals301_test.go#L35) | `a1 unsafe.Pointer` | `*int2` | 36 `sub_465CD0 #1` |
| [`ctest_sub_466220`](legacy/ctest_globals301_test.go#L38) | `a3 unsafe.Pointer` | `*nox_window` | 39 `sub_466220 #3` |

### `legacy/ctest_globals302_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_46A7E0`](legacy/ctest_globals302_test.go#L17) | `a1 unsafe.Pointer` | `*nox_window` | 18 `sub_46A7E0 #1` |

### `legacy/ctest_globals303_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_471250`](legacy/ctest_globals303_test.go#L8) | `a1 unsafe.Pointer` | `*nox_window` | 9 `sub_471250 #1` |
| [`ctest_sub_471450`](legacy/ctest_globals303_test.go#L11) | `a1 unsafe.Pointer` | `*nox_window` | 12 `sub_471450 #1` |
| [`ctest_nox_xxx_guiBottleSlotDrawFn_471A80`](legacy/ctest_globals303_test.go#L14) | `a1 unsafe.Pointer` | `*nox_window` | 15 `nox_xxx_guiBottleSlotDrawFn_471A80 #1` |
| [`ctest_sub_472540`](legacy/ctest_globals303_test.go#L20) | `a1 int32` | `*client.Drawable` | 21 `sub_472540 #1` |
| [`ctest_nox_xxx_drawWalls_473C10`](legacy/ctest_globals303_test.go#L26) | `data unsafe.Pointer` | `*server.Wall` | 27 `nox_xxx_drawWalls_473C10 #2` |

### `legacy/ctest_globals304_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_netOnPacketRecvCli_48EA70_switch`](legacy/ctest_globals304_test.go#L5) | `data unsafe.Pointer` | `*pickupReport`<br>`*modifiablePickupReport`<br>`*pkt4C1BC0`<br>`*tradeAddItemPkt299`<br>`*tradeRequest`<br>`*tradeGoldPkt299`<br>`*tradeStartPacket`<br>`*sequenceMessage`<br>`*gameOverStats277`<br>`*questBriefingMsg` | 6 `nox_xxx_netOnPacketRecvCli_48EA70_switch #3` |

### `legacy/ctest_globals305_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_teamRenameMB_418CD0`](legacy/ctest_globals305_test.go#L8) | `a1 unsafe.Pointer` | `*server.Team` | 9 `nox_xxx_teamRenameMB_418CD0 #1` |
| [`ctest_sub_418D80`](legacy/ctest_globals305_test.go#L11) | `a1 int32` | `*server.Team` | 12 `sub_418D80 #1` |
| [`ctest_nox_xxx_netChangeTeamMb_419570`](legacy/ctest_globals305_test.go#L17) | `a1 unsafe.Pointer` | `*server.ObjectTeam` | 18 `nox_xxx_netChangeTeamMb_419570 #1` |
| [`ctest_sub_4196D0`](legacy/ctest_globals305_test.go#L20) | `a1 unsafe.Pointer` | `*server.ObjectTeam` | 21 `sub_4196D0 #1` |
| [`ctest_sub_4196D0`](legacy/ctest_globals305_test.go#L20) | `a2 unsafe.Pointer` | `*server.Team` | 21 `sub_4196D0 #2` |
| [`ctest_sub_41A590`](legacy/ctest_globals305_test.go#L29) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 30 `sub_41A590 #1` |
| [`ctest_sub_41A590`](legacy/ctest_globals305_test.go#L29) | `a2 unsafe.Pointer` | `*savedPlayerInfo` | 30 `sub_41A590 #2` |
| [`ctest_sub_41AA30`](legacy/ctest_globals305_test.go#L32) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 33 `sub_41AA30 #1` |
| [`ctest_nox_xxx_guiFieldbook_41B420`](legacy/ctest_globals305_test.go#L35) | `a1 unsafe.Pointer` | `*server.Object` | 36 `nox_xxx_guiFieldbook_41B420 #1` |
| [`ctest_nox_xxx_guiSpellbook_41B660`](legacy/ctest_globals305_test.go#L38) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 39 `nox_xxx_guiSpellbook_41B660 #1` |

### `legacy/ctest_globals306_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_polygon_421660`](legacy/ctest_globals306_test.go#L60) | `a1 *int32` | `*mapio.Int2` | 61 `nox_xxx_polygon_421660 #1` |
| [`ctest_nox_xxx_polygon_421660`](legacy/ctest_globals306_test.go#L60) | `a2 uintptr` | `*mapio.MapPolygon` | 61 `nox_xxx_polygon_421660 #2` |
| [`ctest_sub_421880`](legacy/ctest_globals306_test.go#L72) | `a1 uintptr` | `*mapio.Int2` | 73 `sub_421880 #1` |
| [`ctest_sub_421880`](legacy/ctest_globals306_test.go#L72) | `a2 uintptr` | `*mapio.MapPolygon` | 73 `sub_421880 #2` |
| [`ctest_sub_421F10`](legacy/ctest_globals306_test.go#L88) | `a1 *int32` | `*mapio.Int2` | 89 `sub_421F10 #1` |

### `legacy/ctest_globals307_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_tile_422C10`](legacy/ctest_globals307_test.go#L5) | `a2 int32` | `*mapio.MapCorners` | 6 `nox_xxx_tile_422C10 #2` |
| [`ctest_sub_425790`](legacy/ctest_globals307_test.go#L17) | `a1 unsafe.Pointer` | `*nox_list_item_t` | 18 `sub_425790 #1` |
| [`ctest_sub_425790`](legacy/ctest_globals307_test.go#L17) | `a2 unsafe.Pointer` | `*rankedListItem`<br>`*nox_list_item_t` | 18 `sub_425790 #2` |
| [`ctest_sub_4257F0`](legacy/ctest_globals307_test.go#L21) | `a1 unsafe.Pointer` | `*nox_list_item_t` | 22 `sub_4257F0 #1` |
| [`ctest_sub_4257F0`](legacy/ctest_globals307_test.go#L21) | `a2 unsafe.Pointer` | `*rankedListItem`<br>`*nox_list_item_t` | 22 `sub_4257F0 #2` |
| [`ctest_sub_425CA0`](legacy/ctest_globals307_test.go#L37) | `a1 int32` | `*server.Player` | 38 `sub_425CA0 #1` |
| [`ctest_sub_425CA0`](legacy/ctest_globals307_test.go#L37) | `a2 int32` | `*server.Player` | 38 `sub_425CA0 #2` |
| [`ctest_sub_427DF0`](legacy/ctest_globals307_test.go#L53) | `pt unsafe.Pointer` | `*int2` | 54 `sub_427DF0 #1` |
| [`ctest_sub_427DF0`](legacy/ctest_globals307_test.go#L53) | `seg *int32` | `*int4` | 54 `sub_427DF0 #2` |

### `legacy/ctest_globals308_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_updDrawColorlight_4CE390`](legacy/ctest_globals308_test.go#L24) | `a1 *uint32` | `*noxrender.Viewport` | 25 `nox_xxx_updDrawColorlight_4CE390 #1` |
| [`ctest_nox_xxx_updDrawColorlight_4CE390`](legacy/ctest_globals308_test.go#L24) | `a2 uintptr` | `*client.Drawable`<br>`*nox_drawable` | 25 `nox_xxx_updDrawColorlight_4CE390 #2` |
| [`ctest_nox_xxx_colorLightAlterB0ArrayColor_4CE440`](legacy/ctest_globals308_test.go#L28) | `a1 uintptr` | `*client.Drawable` | 29 `nox_xxx_colorLightAlterB0ArrayColor_4CE440 #1` |
| [`ctest_nox_xxx_colorLightAlterIntensity_4CE610`](legacy/ctest_globals308_test.go#L32) | `a1 uintptr` | `*client.Drawable` | 33 `nox_xxx_colorLightAlterIntensity_4CE610 #1` |
| [`ctest_nox_xxx_colorLightAlterRadius_4CE760`](legacy/ctest_globals308_test.go#L36) | `a1 uintptr` | `*client.Drawable` | 37 `nox_xxx_colorLightAlterRadius_4CE760 #1` |
| [`ctest_sub_4CE8C0`](legacy/ctest_globals308_test.go#L40) | `a1 uintptr` | `*client.Drawable` | 41 `sub_4CE8C0 #1` |
| [`ctest_sub_4CE960`](legacy/ctest_globals308_test.go#L44) | `a1 uintptr` | `*client.Drawable` | 45 `sub_4CE960 #1` |
| [`ctest_sub_4CF060`](legacy/ctest_globals308_test.go#L48) | `a3 *int32` | `*nox_window` | 49 `sub_4CF060 #3` |
| [`ctest_nox_xxx_interesting_xfer_4D0010`](legacy/ctest_globals308_test.go#L52) | `a1 *uint32` | `*xfer.Int2` | 53 `nox_xxx_interesting_xfer_4D0010 #1` |

### `legacy/ctest_globals310_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_playerIncrementElimDeath_4D8D40`](legacy/ctest_globals310_test.go#L5) | `a1 uintptr` | `*server.Object` | 6 `nox_xxx_playerIncrementElimDeath_4D8D40 #1` |
| [`ctest_nox_xxx_playerReportAnything_4D9900`](legacy/ctest_globals310_test.go#L9) | `a1 uintptr` | `*server.Object` | 10 `nox_xxx_playerReportAnything_4D9900 #1` |
| [`ctest_nox_xxx_effectRegeneration_4E01D0`](legacy/ctest_globals310_test.go#L21) | `a1 uintptr` | `*server.ModifierEff` | 22 `nox_xxx_effectRegeneration_4E01D0 #1` |
| [`ctest_nox_xxx_effectRegeneration_4E01D0`](legacy/ctest_globals310_test.go#L21) | `a2 uintptr` | `*server.Object` | 22 `nox_xxx_effectRegeneration_4E01D0 #2` |
| [`ctest_nox_xxx_stunEffect_4E04D0`](legacy/ctest_globals310_test.go#L25) | `a1 uintptr` | `*server.ModifierEff` | 26 `nox_xxx_stunEffect_4E04D0 #1` |
| [`ctest_nox_xxx_stunEffect_4E04D0`](legacy/ctest_globals310_test.go#L25) | `a3 uintptr` | `*nox_object_t` | 26 `nox_xxx_stunEffect_4E04D0 #3` |
| [`ctest_nox_xxx_stunEffect_4E04D0`](legacy/ctest_globals310_test.go#L25) | `a4 uintptr` | `*server.Object` | 26 `nox_xxx_stunEffect_4E04D0 #4` |
| [`ctest_nox_xxx_confuseEffect_4E0670`](legacy/ctest_globals310_test.go#L29) | `a1 uintptr` | `*server.ModifierEff` | 30 `nox_xxx_confuseEffect_4E0670 #1` |
| [`ctest_nox_xxx_confuseEffect_4E0670`](legacy/ctest_globals310_test.go#L29) | `a3 uintptr` | `*nox_object_t` | 30 `nox_xxx_confuseEffect_4E0670 #3` |
| [`ctest_nox_xxx_confuseEffect_4E0670`](legacy/ctest_globals310_test.go#L29) | `a4 uintptr` | `*server.Object` | 30 `nox_xxx_confuseEffect_4E0670 #4` |
| [`ctest_nox_xxx_lightngEffect_4E06F0`](legacy/ctest_globals310_test.go#L33) | `a1 uintptr` | `*server.ModifierEff` | 34 `nox_xxx_lightngEffect_4E06F0 #1` |
| [`ctest_nox_xxx_lightngEffect_4E06F0`](legacy/ctest_globals310_test.go#L33) | `a4 uintptr` | `*server.Object` | 34 `nox_xxx_lightngEffect_4E06F0 #4` |
| [`ctest_nox_xxx_drainMEffect_4E0740`](legacy/ctest_globals310_test.go#L37) | `a1 uintptr` | `*server.ModifierEff` | 38 `nox_xxx_drainMEffect_4E0740 #1` |
| [`ctest_nox_xxx_drainMEffect_4E0740`](legacy/ctest_globals310_test.go#L37) | `a3 uintptr` | `*nox_object_t` | 38 `nox_xxx_drainMEffect_4E0740 #3` |
| [`ctest_nox_xxx_drainMEffect_4E0740`](legacy/ctest_globals310_test.go#L37) | `a4 uintptr` | `*server.Object` | 38 `nox_xxx_drainMEffect_4E0740 #4` |
| [`ctest_nox_xxx_vampirismEffect_4E07C0`](legacy/ctest_globals310_test.go#L41) | `a1 uintptr` | `*server.ModifierEff` | 42 `nox_xxx_vampirismEffect_4E07C0 #1` |
| [`ctest_nox_xxx_vampirismEffect_4E07C0`](legacy/ctest_globals310_test.go#L41) | `a3 uintptr` | `*nox_object_t` | 42 `nox_xxx_vampirismEffect_4E07C0 #3` |
| [`ctest_nox_xxx_vampirismEffect_4E07C0`](legacy/ctest_globals310_test.go#L41) | `a4 uintptr` | `*server.Object` | 42 `nox_xxx_vampirismEffect_4E07C0 #4` |
| [`ctest_nox_xxx_poisonEffect_4E0850`](legacy/ctest_globals310_test.go#L45) | `a1 uintptr` | `*server.ModifierEff` | 46 `nox_xxx_poisonEffect_4E0850 #1` |
| [`ctest_nox_xxx_poisonEffect_4E0850`](legacy/ctest_globals310_test.go#L45) | `a3 uintptr` | `*server.Object` | 46 `nox_xxx_poisonEffect_4E0850 #3` |
| [`ctest_nox_xxx_poisonEffect_4E0850`](legacy/ctest_globals310_test.go#L45) | `a4 uintptr` | `*server.Object` | 46 `nox_xxx_poisonEffect_4E0850 #4` |
| [`ctest_nox_xxx_sympathyEffect_4E08E0`](legacy/ctest_globals310_test.go#L49) | `a1 uintptr` | `*server.ModifierEff` | 50 `nox_xxx_sympathyEffect_4E08E0 #1` |
| [`ctest_nox_xxx_sympathyEffect_4E08E0`](legacy/ctest_globals310_test.go#L49) | `a3 uintptr` | `*nox_object_t` | 50 `nox_xxx_sympathyEffect_4E08E0 #3` |
| [`ctest_nox_xxx_sympathyEffect_4E08E0`](legacy/ctest_globals310_test.go#L49) | `a4 uintptr` | `*server.Object`<br>`*nox_object_t` | 50 `nox_xxx_sympathyEffect_4E08E0 #4` |
| [`ctest_nox_xxx_damageDefaultProc_4E0B30`](legacy/ctest_globals310_test.go#L53) | `a1 uintptr` | `*server.Object` | 54 `nox_xxx_damageDefaultProc_4E0B30 #1` |
| [`ctest_nox_xxx_damageDefaultProc_4E0B30`](legacy/ctest_globals310_test.go#L53) | `a2 uintptr` | `*server.Object` | 54 `nox_xxx_damageDefaultProc_4E0B30 #2` |
| [`ctest_nox_xxx_damageDefaultProc_4E0B30`](legacy/ctest_globals310_test.go#L53) | `a3 uintptr` | `*server.Object` | 54 `nox_xxx_damageDefaultProc_4E0B30 #3` |
| [`ctest_nox_xxx_gameballOnPlayerDamage_4E1230`](legacy/ctest_globals310_test.go#L57) | `a1 uintptr` | `*server.Object` | 58 `nox_xxx_gameballOnPlayerDamage_4E1230 #1` |
| [`ctest_nox_xxx_gameballOnPlayerDamage_4E1230`](legacy/ctest_globals310_test.go#L57) | `a2 uintptr` | `*server.Object` | 58 `nox_xxx_gameballOnPlayerDamage_4E1230 #2` |
| [`ctest_sub_4E14B0`](legacy/ctest_globals310_test.go#L61) | `a1 uintptr` | `*server.Object` | 62 `sub_4E14B0 #1` |
| [`ctest_sub_4E14B0`](legacy/ctest_globals310_test.go#L61) | `a2 uintptr` | `*server.Object` | 62 `sub_4E14B0 #2` |
| [`ctest_sub_4E14B0`](legacy/ctest_globals310_test.go#L61) | `a3 uintptr` | `*server.Object` | 62 `sub_4E14B0 #3` |
| [`ctest_nox_xxx_damageArmor_4E1500`](legacy/ctest_globals310_test.go#L65) | `a1 uintptr` | `*server.Object` | 66 `nox_xxx_damageArmor_4E1500 #1` |
| [`ctest_nox_xxx_damageArmor_4E1500`](legacy/ctest_globals310_test.go#L65) | `a2 uintptr` | `*server.Object` | 66 `nox_xxx_damageArmor_4E1500 #2` |
| [`ctest_nox_xxx_damageArmor_4E1500`](legacy/ctest_globals310_test.go#L65) | `a3 uintptr` | `*server.Object` | 66 `nox_xxx_damageArmor_4E1500 #3` |

### `legacy/ctest_globals311_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4A2560`](legacy/ctest_globals311_test.go#L18) | `a1 *uint32` | `*int2` | 19 `sub_4A2560 #1` |
| [`ctest_sub_4A2560`](legacy/ctest_globals311_test.go#L18) | `a2 uintptr` | `*Nox_gui_server_ent_t` | 19 `sub_4A2560 #2` |
| [`ctest_sub_4A25C0`](legacy/ctest_globals311_test.go#L22) | `a1 *uint32` | `*int2` | 23 `sub_4A25C0 #1` |
| [`ctest_sub_4A25C0`](legacy/ctest_globals311_test.go#L22) | `a2 unsafe.Pointer` | `*nox_list_item_t` | 23 `sub_4A25C0 #2` |
| [`ctest_sub_4A2610`](legacy/ctest_globals311_test.go#L26) | `a1 uintptr` | `*nox_window` | 27 `sub_4A2610 #1` |
| [`ctest_sub_4A2610`](legacy/ctest_globals311_test.go#L26) | `a2 *uint32` | `*int2` | 27 `sub_4A2610 #2` |
| [`ctest_sub_4A2610`](legacy/ctest_globals311_test.go#L26) | `a3 unsafe.Pointer` | `*nox_list_item_t` | 27 `sub_4A2610 #3` |
| [`ctest_nox_xxx_wndListboxProcWithoutData10_4A28E0`](legacy/ctest_globals311_test.go#L30) | `a1 unsafe.Pointer` | `*nox_window` | 31 `nox_xxx_wndListboxProcWithoutData10_4A28E0 #1` |
| [`ctest_nox_xxx_wndListBox_4A2D10`](legacy/ctest_globals311_test.go#L34) | `a1 uintptr` | `*gui.Window` | 35 `nox_xxx_wndListBox_4A2D10 #1` |
| [`ctest_nox_xxx_wndListboxProcWithData10_4A2DE0`](legacy/ctest_globals311_test.go#L38) | `a1 uintptr` | `*nox_window`<br>`*gui.Window` | 39 `nox_xxx_wndListboxProcWithData10_4A2DE0 #1` |
| [`ctest_nox_xxx_wndListBox_4A3A70`](legacy/ctest_globals311_test.go#L46) | `a1 uintptr` | `*gui.Window` | 47 `nox_xxx_wndListBox_4A3A70 #1` |
| [`ctest_nox_xxx_wndListboxInit_4A3C00`](legacy/ctest_globals311_test.go#L50) | `a1 uintptr` | `*gui.Window` | 51 `nox_xxx_wndListboxInit_4A3C00 #1` |
| [`ctest_nox_xxx_wndListboxInit_4A3C00`](legacy/ctest_globals311_test.go#L50) | `a2 uintptr` | `*listBoxState` | 51 `nox_xxx_wndListboxInit_4A3C00 #2` |

### `legacy/ctest_globals312_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_4A7270`](legacy/ctest_globals312_test.go#L13) | `a1 int32` | `*nox_window` | 14 `sub_4A7270 #1` |
| [`ctest_4A7330`](legacy/ctest_globals312_test.go#L17) | `a3 *int32` | `*nox_window` | 18 `sub_4A7330 #3` |
| [`ctest_4A84E0`](legacy/ctest_globals312_test.go#L21) | `a1 *uint32` | `*nox_window` | 22 `nox_xxx_wndRadioButtonProc_4A84E0 #1` |
| [`ctest_4A93C0`](legacy/ctest_globals312_test.go#L25) | `a1 int32` | `*nox_window` | 26 `nox_xxx_wndRadioButtonProcPre_4A93C0 #1` |
| [`ctest_4AABE0`](legacy/ctest_globals312_test.go#L29) | `a3 *int32` | `*nox_window` | 30 `sub_4AABE0 #3` |
| [`ctest_4AB390`](legacy/ctest_globals312_test.go#L33) | `a3 *int32` | `*nox_window` | 34 `sub_4AB390 #3` |

### `legacy/ctest_globals313_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_4AD5D0`](legacy/ctest_globals313_test.go#L3) | `a3 *int32` | `*nox_window` | 4 `nox_xxx_windowServerOptionsGeneralProc_4AD5D0 #3` |
| [`ctest_4ADF30`](legacy/ctest_globals313_test.go#L7) | `a3 *int32` | `*nox_window` | 8 `nox_xxx_windowOptionsProc_4ADF30 #3` |
| [`ctest_4B4860`](legacy/ctest_globals313_test.go#L15) | `a1 int32` | `*nox_window` | 16 `sub_4B4860 #1` |
| [`ctest_4B4BA0`](legacy/ctest_globals313_test.go#L19) | `a1 int32` | `*nox_window` | 20 `nox_xxx_wndScrollBoxDraw_4B4BA0 #1` |
| [`ctest_4B5010`](legacy/ctest_globals313_test.go#L23) | `a1 int32` | `*nox_window` | 24 `sub_4B5010 #1` |
| [`ctest_4B5320`](legacy/ctest_globals313_test.go#L27) | `a1 int32` | `*nox_window` | 28 `nox_xxx_wndScrollBoxProc_4B5320 #1` |

### `legacy/ctest_globals314_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_478480`](legacy/ctest_globals314_test.go#L9) | `a3 *int32` | `*nox_window` | 10 `sub_478480 #3` |
| [`ctest_479B00`](legacy/ctest_globals314_test.go#L29) | `a3 *int32` | `*nox_window` | 30 `nox_xxx_guiDialog_479B00 #3` |
| [`ctest_480EF0`](legacy/ctest_globals314_test.go#L33) | `a1 int32` | `*nox_video_bag_image_t` | 34 `nox_xxx_edgeDraw_480EF0 #1` |
| [`ctest_480EF0_full`](legacy/ctest_globals314_test.go#L36) | `img unsafe.Pointer` | `*nox_video_bag_image_t` | 37 `nox_xxx_edgeDraw_480EF0 #1` |
| [`ctest_tileStart_314`](legacy/ctest_globals314_test.go#L42) | `pt unsafe.Pointer` | `*int2` | 43 `tileStart #1` |

### `legacy/ctest_globals316_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_484C00`](legacy/ctest_globals316_test.go#L19) | `a1 int32` | `*spriteLight` | 20 `sub_484C00 #1` |
| [`ctest_484C30`](legacy/ctest_globals316_test.go#L23) | `a1 int32` | `*spriteLight` | 24 `nox_xxx_spriteChangeLightSize_484C30 #1` |
| [`ctest_484CE0`](legacy/ctest_globals316_test.go#L27) | `a1 int32` | `*spriteLight` | 28 `sub_484CE0 #1` |
| [`ctest_484D70`](legacy/ctest_globals316_test.go#L31) | `a1 int32` | `*spriteLight` | 32 `nox_xxx_spriteChangeIntensity_484D70_light_intensity #1` |
| [`ctest_4873C0`](legacy/ctest_globals316_test.go#L35) | `a3 int32` | `*nox_audio_channel_t` | 36 `sub_4873C0 #1` |
| [`ctest_487750`](legacy/ctest_globals316_test.go#L39) | `a1 int32` | `*nox_audio_channel_t` | 40 `sub_487750 #1` |
| [`ctest_487790`](legacy/ctest_globals316_test.go#L43) | `a1 int32` | `*nox_audio_channel_t` | 44 `sub_487790 #1` |
| [`ctest_487C50`](legacy/ctest_globals316_test.go#L47) | `a1 int32` | `*audioQueue` | 48 `sub_487C50 #1` |
| [`ctest_487C50`](legacy/ctest_globals316_test.go#L47) | `a2 *uint32` | `*audioQueueNode`<br>`*nox_list_item_t` | 48 `sub_487C50 #2` |
| [`ctest_488710`](legacy/ctest_globals316_test.go#L55) | `a1 int32` | `*nox_window` | 56 `nox_xxx_wndEditProcPre_488710 #1` |
| [`ctest_489E70`](legacy/ctest_globals316_test.go#L67) | `a3 *int32` | `*nox_window` | 68 `nox_xxx_windowMplayFilterProc_489E70 #3` |

### `legacy/ctest_globals317_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_4F80C0`](legacy/ctest_globals317_test.go#L11) | `a1 int32` | `*server.Object` | 12 `sub_4F80C0 #1` |

### `legacy/ctest_globals318_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_4FD030`](legacy/ctest_globals318_test.go#L33) | `a1 int32` | `*server.Object` | 34 `sub_4FD030 #1` |
| [`ctest_4FE340`](legacy/ctest_globals318_test.go#L37) | `a1 int32` | `*server.Object` | 38 `nox_xxx_spellByBookInsert_4FE340 #1` |
| [`ctest_500DA0`](legacy/ctest_globals318_test.go#L49) | `a1 int32` | `*server.DurSpell` | 50 `nox_xxx_summonStart_500DA0 #1` |
| [`ctest_500F40`](legacy/ctest_globals318_test.go#L53) | `a1 int32` | `*server.DurSpell` | 54 `sub_500F40 #1` |
| [`ctest_500F40`](legacy/ctest_globals318_test.go#L53) | `a2 unsafe.Pointer` | `*types.Pointf` | 54 `sub_500F40 #2` |
| [`ctest_501690`](legacy/ctest_globals318_test.go#L57) | `a1 int32` | `*server.DurSpell` | 58 `nox_xxx_charmCreature2_501690 #1` |
| [`ctest_5017F0`](legacy/ctest_globals318_test.go#L61) | `unit int32` | `*server.Object` | 62 `nox_xxx_banishUnit_5017F0 #1` |
| [`ctest_501C00`](legacy/ctest_globals318_test.go#L65) | `a1 *float32` | `*float2` | 66 `sub_501C00 #1` |

### `legacy/ctest_globals319_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g319Sub506870`](legacy/ctest_globals319_test.go#L47) | `a2 int32` | `*server.Object` | 48 `sub_506870 #2` |
| [`g319Sub5068E0`](legacy/ctest_globals319_test.go#L51) | `a2 int32` | `*server.Object` | 52 `sub_5068E0 #2` |
| [`g319Sub509120`](legacy/ctest_globals319_test.go#L55) | `a1 unsafe.Pointer` | `*server.Object` | 56 `sub_509120 #1` |

### `legacy/ctest_globals320_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g320Sub451850`](legacy/ctest_globals320_test.go#L17) | `a2 int32` | `*nox_audio_channel_t` | 18 `sub_451850 #1` |
| [`g320Sub451CA0`](legacy/ctest_globals320_test.go#L25) | `a1 unsafe.Pointer` | `*soundInstance` | 26 `sub_451CA0 #1` |
| [`g320Sub452050`](legacy/ctest_globals320_test.go#L29) | `a1 unsafe.Pointer` | `*soundInstance` | 30 `sub_452050 #1` |
| [`g320Draw452300`](legacy/ctest_globals320_test.go#L33) | `a1 unsafe.Pointer` | `*soundEvent` | 34 `nox_xxx_draw_452300 #1` |
| [`g320Sub452BD0`](legacy/ctest_globals320_test.go#L41) | `mf unsafe.Pointer` | `*nox_memfile` | 42 `sub_452BD0 #1` |

### `legacy/ctest_globals321_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g321Sub4533D0`](legacy/ctest_globals321_test.go#L56) | `a3 int32` | `*nox_window` | 57 `sub_4533D0 #3` |
| [`g321GuiServerAccessLoad`](legacy/ctest_globals321_test.go#L60) | `a1 int32` | `*nox_window` | 61 `nox_xxx_guiServerAccessLoad_4541D0 #1` |
| [`g321WindowAccessProc`](legacy/ctest_globals321_test.go#L64) | `a3 unsafe.Pointer` | `*nox_window` | 65 `nox_xxx_windowAccessProc_454BA0 #3` |

### `legacy/ctest_globals322_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g322Sub457460`](legacy/ctest_globals322_test.go#L29) | `a1 unsafe.Pointer` | `*server.Settings2` | 30 `sub_457460 #1` |
| [`g322Sub459AA0`](legacy/ctest_globals322_test.go#L45) | `a1 unsafe.Pointer` | `*server.Settings2` | 46 `sub_459AA0 #1` |
| [`g322NextMinimapObj`](legacy/ctest_globals322_test.go#L53) | `a1 unsafe.Pointer` | `*client.Drawable` | 54 `nox_xxx_cliNextMinimapObj_459EC0 #1` |

### `legacy/ctest_globals323_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g323BookListWndProc`](legacy/ctest_globals323_test.go#L33) | `a1 int32` | `*nox_window` | 34 `nox_xxx_bookListWndProc_45B5F0 #1` |
| [`g323BookWndFn`](legacy/ctest_globals323_test.go#L41) | `a1 unsafe.Pointer` | `*nox_window` | 42 `nox_xxx_bookWndFn_45CC10 #1` |

### `legacy/ctest_globals324_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g324Sub45D7D0`](legacy/ctest_globals324_test.go#L21) | `a1 unsafe.Pointer` | `*int2` | 22 `sub_45D7D0 #1` |
| [`g324Sub45D7D0`](legacy/ctest_globals324_test.go#L21) | `a2 unsafe.Pointer` | `*int2` | 22 `sub_45D7D0 #2` |

### `legacy/ctest_globals325_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g325QuickBarWnd`](legacy/ctest_globals325_test.go#L5) | `a1 int32` | `*nox_window` | 6 `nox_xxx_quickBarWnd_45EF50 #1` |
| [`g325Sub45F520`](legacy/ctest_globals325_test.go#L13) | `a1 int32` | `*nox_window` | 14 `sub_45F520 #1` |
| [`g325TrapUpDownProc`](legacy/ctest_globals325_test.go#L17) | `a1 int32` | `*nox_window` | 18 `nox_xxx_quickbarTrapUpDownProc_45F630 #1` |
| [`g325TrapButtonProc`](legacy/ctest_globals325_test.go#L21) | `a1 unsafe.Pointer` | `*nox_window` | 22 `nox_xxx_quickbarTrapButtonProc_45F7A0 #1` |
| [`g325TrapProc`](legacy/ctest_globals325_test.go#L29) | `a1 int32` | `*nox_window` | 30 `nox_xxx_quickbarTrapProc_45FB90 #1` |

### `legacy/ctest_globals327_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g327OnFrameLightning`](legacy/ctest_globals327_test.go#L23) | `src unsafe.Pointer` | `*server.DurSpell` | 24 `nox_xxx_onFrameLightning_52F8A0 #1` |
| [`g327LightningCanAttackCheck`](legacy/ctest_globals327_test.go#L27) | `target unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 28 `nox_xxx_lightningCanAttackCheck_52FF10 #1` |
| [`g327LightningCanAttackCheck`](legacy/ctest_globals327_test.go#L27) | `source unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 28 `nox_xxx_lightningCanAttackCheck_52FF10 #2` |
| [`g327LightningSpellTrapEffect`](legacy/ctest_globals327_test.go#L31) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 32 `nox_xxx_lightningSpellTrapEffect_530020 #1` |
| [`g327LightningSpellTrapEffect`](legacy/ctest_globals327_test.go#L31) | `a2 unsafe.Pointer` | `*nox_object_t` | 32 `nox_xxx_lightningSpellTrapEffect_530020 #2` |
| [`g327SpellTagCreature`](legacy/ctest_globals327_test.go#L35) | `a1 unsafe.Pointer` | `*server.DurSpell` | 36 `nox_xxx_spellTagCreature_530160 #1` |
| [`g327SpellBlink2`](legacy/ctest_globals327_test.go#L39) | `a1 unsafe.Pointer` | `*server.DurSpell` | 40 `nox_xxx_spellBlink2_530310 #1` |

### `legacy/ctest_globals328_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g328SpellBlink1`](legacy/ctest_globals328_test.go#L5) | `a1 unsafe.Pointer` | `*server.DurSpell` | 6 `nox_xxx_spellBlink1_530380 #1` |
| [`g328TeleportCreateWake`](legacy/ctest_globals328_test.go#L9) | `a1 unsafe.Pointer` | `*nox_object_t` | 10 `nox_xxx_spellTeleportCreateWake_530560 #1` |
| [`g328TeleportCreateWake`](legacy/ctest_globals328_test.go#L9) | `a2 unsafe.Pointer` | `*float2` | 10 `nox_xxx_spellTeleportCreateWake_530560 #2` |
| [`g328TeleportCreateWake`](legacy/ctest_globals328_test.go#L9) | `a3 unsafe.Pointer` | `*float2` | 10 `nox_xxx_spellTeleportCreateWake_530560 #3` |
| [`g328Sub5305D0`](legacy/ctest_globals328_test.go#L13) | `a1 unsafe.Pointer` | `*server.DurSpell` | 14 `sub_5305D0 #1` |
| [`g328Sub530650`](legacy/ctest_globals328_test.go#L17) | `a1 unsafe.Pointer` | `*server.DurSpell` | 18 `sub_530650 #1` |
| [`g328CastTele`](legacy/ctest_globals328_test.go#L21) | `a1 unsafe.Pointer` | `*server.DurSpell` | 22 `nox_xxx_castTele_530820 #1` |
| [`g328Sub530880`](legacy/ctest_globals328_test.go#L25) | `a1 unsafe.Pointer` | `*server.DurSpell` | 26 `sub_530880 #1` |
| [`g328CastTTT`](legacy/ctest_globals328_test.go#L29) | `a1 unsafe.Pointer` | `*server.DurSpell` | 30 `nox_xxx_castTTT_530B70 #1` |
| [`g328Sub530CA0`](legacy/ctest_globals328_test.go#L33) | `a1 unsafe.Pointer` | `*server.DurSpell` | 34 `sub_530CA0 #1` |
| [`g328Sub530D30`](legacy/ctest_globals328_test.go#L37) | `a1 unsafe.Pointer` | `*server.DurSpell` | 38 `sub_530D30 #1` |

### `legacy/ctest_globals329_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g329ManaBomb`](legacy/ctest_globals329_test.go#L22) | `a1 unsafe.Pointer` | `*server.DurSpell` | 22 `nox_xxx_manaBomb_530F90 #1` |
| [`g329ManaBombBoom`](legacy/ctest_globals329_test.go#L23) | `a1 unsafe.Pointer` | `*server.DurSpell` | 24 `nox_xxx_manaBombBoom_5310C0 #1` |
| [`g329Sub531290`](legacy/ctest_globals329_test.go#L26) | `a1 unsafe.Pointer` | `*server.DurSpell` | 26 `sub_531290 #1` |
| [`g329TurnUndeadCreate`](legacy/ctest_globals329_test.go#L27) | `a1 unsafe.Pointer` | `*server.DurSpell` | 28 `nox_xxx_spellTurnUndeadCreate_531310 #1` |
| [`g329Sub531490`](legacy/ctest_globals329_test.go#L30) | `a1 unsafe.Pointer` | `*server.DurSpell` | 30 `sub_531490 #1` |
| [`g329Sub5314F0`](legacy/ctest_globals329_test.go#L31) | `a1 unsafe.Pointer` | `*server.DurSpell` | 31 `sub_5314F0 #1` |
| [`g329Sub531560`](legacy/ctest_globals329_test.go#L32) | `a1 unsafe.Pointer` | `*server.DurSpell` | 32 `sub_531560 #1` |
| [`g329PlasmaSmth`](legacy/ctest_globals329_test.go#L33) | `a1 unsafe.Pointer` | `*server.DurSpell` | 34 `nox_xxx_plasmaSmth_531580 #1` |
| [`g329PlasmaShot`](legacy/ctest_globals329_test.go#L36) | `a1 unsafe.Pointer` | `*server.DurSpell` | 37 `nox_xxx_plasmaShot_531600 #1` |
| [`g329Sub531920`](legacy/ctest_globals329_test.go#L39) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 40 `sub_531920 #1` |
| [`g329Sub531920`](legacy/ctest_globals329_test.go#L39) | `a2 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 40 `sub_531920 #2` |
| [`g329CreateMoonglow`](legacy/ctest_globals329_test.go#L42) | `a1 unsafe.Pointer` | `*server.DurSpell` | 43 `nox_xxx_spellCreateMoonglow_531A00 #1` |
| [`g329Sub531AF0`](legacy/ctest_globals329_test.go#L45) | `a1 unsafe.Pointer` | `*server.DurSpell` | 45 `sub_531AF0 #1` |

### `legacy/ctest_globals330_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g330CallingMeleeAttack`](legacy/ctest_globals330_test.go#L20) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 21 `nox_xxx_TODOsomeCallingMeleeAttack_531B40 #1` |
| [`g330CallingMeleeAttack`](legacy/ctest_globals330_test.go#L20) | `a2 unsafe.Pointer` | `*nox_object_t` | 21 `nox_xxx_TODOsomeCallingMeleeAttack_531B40 #2` |
| [`g330MonsterAction`](legacy/ctest_globals330_test.go#L23) | `a1 unsafe.Pointer` | `*server.Object` | 24 `nox_xxx_monsterAction_531C60 #1` |
| [`g330MonsterAction`](legacy/ctest_globals330_test.go#L23) | `a2 unsafe.Pointer` | `*server.Object` | 24 `nox_xxx_monsterAction_531C60 #2` |
| [`g330MobActionFightStart`](legacy/ctest_globals330_test.go#L26) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 27 `nox_xxx_mobActionFightStart_531E20 #1` |
| [`g330MobActionFight`](legacy/ctest_globals330_test.go#L29) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 30 `nox_xxx_mobActionFight_531EC0 #1` |
| [`g330MobActionMelee1`](legacy/ctest_globals330_test.go#L32) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 33 `nox_xxx_mobActionMelee1_532130 #1` |
| [`g330Sub532390`](legacy/ctest_globals330_test.go#L35) | `a1 unsafe.Pointer` | `*server.Object` | 36 `sub_532390 #1` |
| [`g330Sub532390`](legacy/ctest_globals330_test.go#L35) | `a2 unsafe.Pointer` | `*server.Object` | 36 `sub_532390 #2` |
| [`g330MobActionMeleeAtt`](legacy/ctest_globals330_test.go#L38) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 39 `nox_xxx_mobActionMeleeAtt_532440 #1` |
| [`g330Sub532540`](legacy/ctest_globals330_test.go#L41) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 42 `sub_532540 #1` |
| [`g330MobActionMissileAtt`](legacy/ctest_globals330_test.go#L44) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 45 `nox_xxx_mobActionMissileAtt_532610 #1` |

### `legacy/ctest_globals331_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g331EnactUnitOrder`](legacy/ctest_globals331_test.go#L19) | `src unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 20 `nox_xxx_enactUnitOrder_5339A0 #1` |
| [`g331EnactUnitOrder`](legacy/ctest_globals331_test.go#L19) | `unit unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 20 `nox_xxx_enactUnitOrder_5339A0 #2` |
| [`g331MobCalcDir`](legacy/ctest_globals331_test.go#L22) | `a1 unsafe.Pointer` | `*server.Object` | 23 `nox_xxx_mobCalcDir_533CC0 #1` |
| [`g331MobCalcDir`](legacy/ctest_globals331_test.go#L22) | `a2 unsafe.Pointer` | `*float2` | 23 `nox_xxx_mobCalcDir_533CC0 #2` |
| [`g331Sub533EB0`](legacy/ctest_globals331_test.go#L25) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 26 `sub_533EB0 #1` |
| [`g331Sub533EB0`](legacy/ctest_globals331_test.go#L25) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 26 `sub_533EB0 #2` |
| [`g331ProjectileTraceHit`](legacy/ctest_globals331_test.go#L31) | `a1 unsafe.Pointer` | `*server.Object` | 32 `nox_xxx_projectileTraceHit_537850 #1` |
| [`g331SMakeScorch`](legacy/ctest_globals331_test.go#L34) | `a1 unsafe.Pointer` | `*float2` | 35 `nox_xxx_sMakeScorch_537AF0 #1` |

### `legacy/ctest_globals332_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g332PlayerTraceAttack`](legacy/ctest_globals332_test.go#L20) | `a2 unsafe.Pointer` | `*attackData` | 21 `nox_xxx_playerTraceAttack_538330 #2` |
| [`g332Sub538510`](legacy/ctest_globals332_test.go#L23) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 24 `sub_538510 #1` |
| [`g332Sub538510`](legacy/ctest_globals332_test.go#L23) | `a2 unsafe.Pointer` | `*attackData` | 24 `sub_538510 #2` |
| [`g332Sub5386A0`](legacy/ctest_globals332_test.go#L26) | `a3 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 27 `sub_5386A0 #1` |
| [`g332Sub5386A0`](legacy/ctest_globals332_test.go#L26) | `a2 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 27 `sub_5386A0 #2` |
| [`g332WarcryStun`](legacy/ctest_globals332_test.go#L29) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 30 `nox_xxx_warcryStunMonsters_539B90 #1` |
| [`g332ShootBow1`](legacy/ctest_globals332_test.go#L32) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 33 `nox_xxx_shootBowCrossbow1_539BD0 #1` |
| [`g332ShootBow1`](legacy/ctest_globals332_test.go#L32) | `a2 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 33 `nox_xxx_shootBowCrossbow1_539BD0 #2` |
| [`g332ShootBow2`](legacy/ctest_globals332_test.go#L35) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 36 `nox_xxx_shootBowCrossbow2_539D80 #1` |
| [`g332ShootBow2`](legacy/ctest_globals332_test.go#L35) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 36 `nox_xxx_shootBowCrossbow2_539D80 #2` |
| [`g332ShootBow2`](legacy/ctest_globals332_test.go#L35) | `a3 unsafe.Pointer` | `*server.Object` | 36 `nox_xxx_shootBowCrossbow2_539D80 #3` |
| [`g332Sub539FB0`](legacy/ctest_globals332_test.go#L38) | `a1 unsafe.Pointer` | `*server.Object` | 39 `sub_539FB0 #1` |
| [`g332TryReloadQuiver`](legacy/ctest_globals332_test.go#L41) | `a1 unsafe.Pointer` | `*server.Object` | 42 `nox_xxx_playerTryReloadQuiver_539FF0 #1` |

### `legacy/ctest_globals333_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g333EquipWeaponNPC`](legacy/ctest_globals333_test.go#L5) | `a1 unsafe.Pointer` | `*server.Object` | 6 `nox_xxx_equipWeaponNPC_53A030 #1` |
| [`g333EquipWeaponNPC`](legacy/ctest_globals333_test.go#L5) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 6 `nox_xxx_equipWeaponNPC_53A030 #2` |
| [`g333Sub53A0F0`](legacy/ctest_globals333_test.go#L8) | `a1 unsafe.Pointer` | `*server.Object` | 9 `sub_53A0F0 #1` |
| [`g333PlayerDequipWeapon`](legacy/ctest_globals333_test.go#L11) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 12 `nox_xxx_playerDequipWeapon_53A140 #1` |
| [`g333NPCEquipWeapon`](legacy/ctest_globals333_test.go#L14) | `a1 unsafe.Pointer` | `*server.Object` | 15 `nox_xxx_NPCEquipWeapon_53A2C0 #1` |
| [`g333Sub53A3D0`](legacy/ctest_globals333_test.go#L17) | `a1 unsafe.Pointer` | `*server.Object` | 18 `sub_53A3D0 #1` |
| [`g333PlayerEquipWeapon`](legacy/ctest_globals333_test.go#L20) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 21 `nox_xxx_playerEquipWeapon_53A420 #1` |
| [`g333Sub53A680`](legacy/ctest_globals333_test.go#L23) | `a1 unsafe.Pointer` | `*server.Object` | 24 `sub_53A680 #1` |
| [`g333Sub53A720`](legacy/ctest_globals333_test.go#L26) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 27 `sub_53A720 #1` |
| [`g333OblivionPickup`](legacy/ctest_globals333_test.go#L29) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 30 `nox_xxx_sendMsgOblivionPickup_53A9C0 #1` |
| [`g333DropWeapon`](legacy/ctest_globals333_test.go#L32) | `a1 unsafe.Pointer` | `*nox_object_t` | 33 `nox_xxx_dropWeapon_53AB10 #1` |
| [`g333DropWeapon`](legacy/ctest_globals333_test.go#L32) | `a2 unsafe.Pointer` | `*nox_object_t` | 33 `nox_xxx_dropWeapon_53AB10 #2` |
| [`g333DropWeapon`](legacy/ctest_globals333_test.go#L32) | `a3 unsafe.Pointer` | `*float2` | 33 `nox_xxx_dropWeapon_53AB10 #3` |

### `legacy/ctest_globals334_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g334UpdateProjTrail`](legacy/ctest_globals334_test.go#L5) | `a1 unsafe.Pointer` | `*server.Object` | 6 `nox_xxx_updateProjTrail_53AEC0 #1` |
| [`g334SpellFlyUpdate`](legacy/ctest_globals334_test.go#L8) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 9 `nox_xxx_spellFlyUpdate_53B940 #1` |
| [`g334UpdateAntiSpellProj`](legacy/ctest_globals334_test.go#L11) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 12 `nox_xxx_updateAntiSpellProj_53BB00 #1` |
| [`g334Sub53C240`](legacy/ctest_globals334_test.go#L14) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 15 `sub_53C240 #1` |
| [`g334Sub53C240`](legacy/ctest_globals334_test.go#L14) | `arg4 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 15 `sub_53C240 #2` |
| [`g334UpdateObelisk`](legacy/ctest_globals334_test.go#L17) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_updateObelisk_53C580 #1` |
| [`g334GetRechargeRate`](legacy/ctest_globals334_test.go#L20) | `a1 unsafe.Pointer` | `*server.Object` | 21 `nox_xxx_getRechargeRate_53C940 #1` |

### `legacy/ctest_globals335_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g335UpdateBlackPowderBarrel`](legacy/ctest_globals335_test.go#L5) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 6 `nox_xxx_updateBlackPowderBarrel_53C9A0 #1` |
| [`g335UpdateMeteorShower`](legacy/ctest_globals335_test.go#L8) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 9 `nox_xxx_updateMeteorShower_53D5A0 #1` |
| [`g335MeteorExplode`](legacy/ctest_globals335_test.go#L11) | `a6 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 12 `nox_xxx_meteorExplode_53D6E0 #1` |
| [`g335UpdateArachnaphobia`](legacy/ctest_globals335_test.go#L14) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 15 `nox_xxx_updateArachnaphobia_53DA60 #1` |
| [`g335UpdateChakramInMotion`](legacy/ctest_globals335_test.go#L17) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_updateChakramInMotion_53DCC0 #1` |
| [`g335UpdateGameBall`](legacy/ctest_globals335_test.go#L20) | `a3 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 21 `nox_xxx_updateGameBall_53DF40 #1` |

### `legacy/ctest_globals336_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g336Sub53E3A0`](legacy/ctest_globals336_test.go#L5) | `a1 unsafe.Pointer` | `*server.Object` | 6 `sub_53E3A0 #1` |
| [`g336Sub53E430`](legacy/ctest_globals336_test.go#L8) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 9 `sub_53E430 #1` |
| [`g336NPCEquipArmor`](legacy/ctest_globals336_test.go#L11) | `a1 unsafe.Pointer` | `*server.Object` | 12 `nox_xxx_NPCEquipArmor_53E520 #1` |
| [`g336NPCEquipArmor`](legacy/ctest_globals336_test.go#L11) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 12 `nox_xxx_NPCEquipArmor_53E520 #2` |
| [`g336Sub53E600`](legacy/ctest_globals336_test.go#L14) | `a1 unsafe.Pointer` | `*server.Object` | 15 `sub_53E600 #1` |
| [`g336PlayerEquipArmor`](legacy/ctest_globals336_test.go#L17) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 18 `nox_xxx_playerEquipArmor_53E650 #1` |
| [`g336PickupArmor`](legacy/ctest_globals336_test.go#L20) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 21 `nox_xxx_pickupArmor_53E7F0 #1` |
| [`g336PickupArmor`](legacy/ctest_globals336_test.go#L20) | `a2 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 21 `nox_xxx_pickupArmor_53E7F0 #2` |
| [`g336DropArmor`](legacy/ctest_globals336_test.go#L23) | `a1 unsafe.Pointer` | `*nox_object_t` | 24 `nox_xxx_dropArmor_53EB70 #1` |
| [`g336DropArmor`](legacy/ctest_globals336_test.go#L23) | `a2 unsafe.Pointer` | `*nox_object_t` | 24 `nox_xxx_dropArmor_53EB70 #2` |
| [`g336DropArmor`](legacy/ctest_globals336_test.go#L23) | `a3 unsafe.Pointer` | `*float2` | 24 `nox_xxx_dropArmor_53EB70 #3` |

### `legacy/ctest_globals337_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g337UseLesserFireballStaff`](legacy/ctest_globals337_test.go#L5) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 6 `nox_xxx_useLesserFireballStaff_53F290 #1` |
| [`g337UseLesserFireballStaff`](legacy/ctest_globals337_test.go#L5) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 6 `nox_xxx_useLesserFireballStaff_53F290 #2` |
| [`g337WandShot`](legacy/ctest_globals337_test.go#L8) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 9 `nox_xxx_wandShot_53F480 #1` |
| [`g337WandShot`](legacy/ctest_globals337_test.go#L8) | `a3 unsafe.Pointer` | `*float2` | 9 `nox_xxx_wandShot_53F480 #3` |
| [`g337UseWandCastSpell`](legacy/ctest_globals337_test.go#L11) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 12 `nox_xxx_useWandCastSpell_53F4F0 #1` |
| [`g337UseWandCastSpell`](legacy/ctest_globals337_test.go#L11) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 12 `nox_xxx_useWandCastSpell_53F4F0 #2` |
| [`g337UseFireWand`](legacy/ctest_globals337_test.go#L14) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 15 `nox_xxx_useFireWand_53F670 #1` |
| [`g337UseFireWand`](legacy/ctest_globals337_test.go#L14) | `a2 unsafe.Pointer` | `*server.Object` | 15 `nox_xxx_useFireWand_53F670 #2` |
| [`g337RespawnPlayerImpl`](legacy/ctest_globals337_test.go#L17) | `a1 unsafe.Pointer` | `*float2` | 18 `nox_xxx_respawnPlayerImpl_53FBC0 #1` |
| [`g337CastPixies`](legacy/ctest_globals337_test.go#L20) | `a3 unsafe.Pointer` | `*nox_object_t` | 21 `nox_xxx_castPixies_540440 #3` |
| [`g337CastPixies`](legacy/ctest_globals337_test.go#L20) | `a4 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 21 `nox_xxx_castPixies_540440 #4` |
| [`g337MobCastInversion`](legacy/ctest_globals337_test.go#L23) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 24 `nox_xxx_mobCastInversion_5408D0 #1` |
| [`g337MobCast`](legacy/ctest_globals337_test.go#L26) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 27 `nox_xxx_mobCast_541300 #2` |
| [`g337MobCast`](legacy/ctest_globals337_test.go#L26) | `a3 unsafe.Pointer` | `*server.SpellAcceptArg` | 27 `nox_xxx_mobCast_541300 #3` |

### `legacy/ctest_globals338_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g338Sub543680`](legacy/ctest_globals338_test.go#L26) | `a1 unsafe.Pointer` | `*types.Pointf` | 27 `sub_543680 #1` |
| [`g338Sub5437E0`](legacy/ctest_globals338_test.go#L29) | `a1 unsafe.Pointer` | `*mapgen.Int2` | 30 `sub_5437E0 #1` |
| [`g338Sub5437E0`](legacy/ctest_globals338_test.go#L29) | `a2 unsafe.Pointer` | `*mapgen.TilePlacement` | 30 `sub_5437E0 #2` |
| [`g338MobActionFlee`](legacy/ctest_globals338_test.go#L32) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 33 `nox_xxx_mobActionFlee_544760 #1` |
| [`g338MobActionDead1`](legacy/ctest_globals338_test.go#L35) | `a1 unsafe.Pointer` | `*server.Object` | 36 `nox_xxx_mobActionDead1_544D80 #1` |
| [`g338CreateReleasedSoul`](legacy/ctest_globals338_test.go#L38) | `a1 unsafe.Pointer` | `*server.Object` | 39 `nox_xxx_createReleasedSoul_544E60 #1` |

### `legacy/ctest_globals339_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g339Sub4E22A0`](legacy/ctest_globals339_test.go#L5) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 6 `sub_4E22A0 #1` |
| [`g339Sub4E23C0`](legacy/ctest_globals339_test.go#L8) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 9 `sub_4E23C0 #1` |
| [`g339Sub4E23C0`](legacy/ctest_globals339_test.go#L8) | `a2 unsafe.Pointer` | `*server.Object` | 9 `sub_4E23C0 #2` |
| [`g339Sub4E23C0`](legacy/ctest_globals339_test.go#L8) | `a3 unsafe.Pointer` | `*server.Object` | 9 `sub_4E23C0 #3` |
| [`g339Sub4E24B0`](legacy/ctest_globals339_test.go#L11) | `a1 unsafe.Pointer` | `*server.Object` | 12 `sub_4E24B0 #1` |
| [`g339Sub4E24B0`](legacy/ctest_globals339_test.go#L11) | `a2 unsafe.Pointer` | `*server.Object` | 12 `sub_4E24B0 #2` |
| [`g339Sub4E24B0`](legacy/ctest_globals339_test.go#L11) | `a3 unsafe.Pointer` | `*server.Object` | 12 `sub_4E24B0 #3` |
| [`g339Sub4E24E0`](legacy/ctest_globals339_test.go#L14) | `a1 unsafe.Pointer` | `*server.Object` | 15 `sub_4E24E0 #1` |
| [`g339Sub4E24E0`](legacy/ctest_globals339_test.go#L14) | `a2 unsafe.Pointer` | `*server.Object` | 15 `sub_4E24E0 #2` |
| [`g339Sub4E24E0`](legacy/ctest_globals339_test.go#L14) | `a3 unsafe.Pointer` | `*server.Object` | 15 `sub_4E24E0 #3` |
| [`g339DamageFlammable`](legacy/ctest_globals339_test.go#L17) | `a1 unsafe.Pointer` | `*server.Object` | 18 `nox_xxx_damageFlammable_4E2520 #1` |
| [`g339DamageFlammable`](legacy/ctest_globals339_test.go#L17) | `a2 unsafe.Pointer` | `*server.Object` | 18 `nox_xxx_damageFlammable_4E2520 #2` |
| [`g339DamageFlammable`](legacy/ctest_globals339_test.go#L17) | `a3 unsafe.Pointer` | `*server.Object` | 18 `nox_xxx_damageFlammable_4E2520 #3` |
| [`g339DamageBlackPowder`](legacy/ctest_globals339_test.go#L20) | `a1 unsafe.Pointer` | `*server.Object` | 21 `nox_xxx_damageBlackPowder_4E2560 #1` |
| [`g339DamageBlackPowder`](legacy/ctest_globals339_test.go#L20) | `a2 unsafe.Pointer` | `*server.Object` | 21 `nox_xxx_damageBlackPowder_4E2560 #2` |
| [`g339DamageBlackPowder`](legacy/ctest_globals339_test.go#L20) | `a3 unsafe.Pointer` | `*server.Object` | 21 `nox_xxx_damageBlackPowder_4E2560 #3` |
| [`g339DamageMonsterGen`](legacy/ctest_globals339_test.go#L23) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 24 `nox_xxx_damageMonsterGen_4E27D0 #1` |
| [`g339DamageMonsterGen`](legacy/ctest_globals339_test.go#L23) | `a2 unsafe.Pointer` | `*server.Object` | 24 `nox_xxx_damageMonsterGen_4E27D0 #2` |
| [`g339DamageMonsterGen`](legacy/ctest_globals339_test.go#L23) | `a3 unsafe.Pointer` | `*server.Object` | 24 `nox_xxx_damageMonsterGen_4E27D0 #3` |
| [`g339SetUnitBuffFlags`](legacy/ctest_globals339_test.go#L38) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 39 `nox_xxx_setUnitBuffFlags_4E48F0 #1` |

### `legacy/ctest_globals340_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g340Sub4E5F40`](legacy/ctest_globals340_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t` | 18 `sub_4E5F40 #1` |
| [`g340Sub4E5FC0`](legacy/ctest_globals340_test.go#L20) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 21 `sub_4E5FC0 #1` |
| [`g340SpawnSomeBarrel`](legacy/ctest_globals340_test.go#L26) | `a1 unsafe.Pointer` | `*nox_object_t` | 27 `nox_xxx_spawnSomeBarrel_4E7470 #1` |
| [`g340SpawnSomeBarrel`](legacy/ctest_globals340_test.go#L26) | `a2 unsafe.Pointer` | `*float2` | 27 `nox_xxx_spawnSomeBarrel_4E7470 #2` |
| [`g340CollidePlayer`](legacy/ctest_globals340_test.go#L29) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 30 `nox_xxx_collidePlayer_4E8460 #1` |
| [`g340CollidePlayer`](legacy/ctest_globals340_test.go#L29) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 30 `nox_xxx_collidePlayer_4E8460 #2` |
| [`g340CollideDoor`](legacy/ctest_globals340_test.go#L32) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 33 `nox_xxx_collideDoor_4E8AC0 #1` |
| [`g340CollideDoor`](legacy/ctest_globals340_test.go#L32) | `a3 unsafe.Pointer` | `*nox_object_t` | 33 `nox_xxx_collideDoor_4E8AC0 #2` |

### `legacy/ctest_globals341_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g341CollideExit`](legacy/ctest_globals341_test.go#L35) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 36 `nox_xxx_collideExit_4E9090 #1` |
| [`g341CollideExit`](legacy/ctest_globals341_test.go#L35) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 36 `nox_xxx_collideExit_4E9090 #2` |
| [`g341CollideManadrain`](legacy/ctest_globals341_test.go#L38) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 39 `nox_xxx_collideManadrain_4E9490 #1` |
| [`g341CollideManadrain`](legacy/ctest_globals341_test.go#L38) | `a2 unsafe.Pointer` | `*server.Object` | 39 `nox_xxx_collideManadrain_4E9490 #2` |
| [`g341SpellFlyCollide`](legacy/ctest_globals341_test.go#L41) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 42 `nox_xxx_spellFlyCollide_4E9500 #1` |
| [`g341SpellFlyCollide`](legacy/ctest_globals341_test.go#L41) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 42 `nox_xxx_spellFlyCollide_4E9500 #2` |
| [`g341SpellFlyCollide`](legacy/ctest_globals341_test.go#L41) | `a3 unsafe.Pointer` | `*types.Pointf` | 42 `nox_xxx_spellFlyCollide_4E9500 #3` |
| [`g341CollideBomb`](legacy/ctest_globals341_test.go#L44) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 45 `nox_xxx_collideBomb_4E96F0 #1` |
| [`g341CollideBomb`](legacy/ctest_globals341_test.go#L44) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 45 `nox_xxx_collideBomb_4E96F0 #2` |
| [`g341CollideBoom`](legacy/ctest_globals341_test.go#L47) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 48 `nox_xxx_collideBoom_4E9770 #1` |
| [`g341CollideBoom`](legacy/ctest_globals341_test.go#L47) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 48 `nox_xxx_collideBoom_4E9770 #2` |
| [`g341CollideBoom`](legacy/ctest_globals341_test.go#L47) | `a3 unsafe.Pointer` | `*types.Pointf` | 48 `nox_xxx_collideBoom_4E9770 #3` |
| [`g341FireballCollide`](legacy/ctest_globals341_test.go#L50) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 51 `nox_xxx_fireballCollide_4E9AC0 #1` |
| [`g341FireballCollide`](legacy/ctest_globals341_test.go#L50) | `a2 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 51 `nox_xxx_fireballCollide_4E9AC0 #2` |
| [`g341CollideChest`](legacy/ctest_globals341_test.go#L53) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 54 `nox_xxx_collideChest_4E9C40 #1` |
| [`g341CollideChest`](legacy/ctest_globals341_test.go#L53) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 54 `nox_xxx_collideChest_4E9C40 #2` |
| [`g341CollideSulphurShot`](legacy/ctest_globals341_test.go#L56) | `a1 unsafe.Pointer` | `*server.Object` | 57 `nox_xxx_collideSulphurShot_4E9E50 #1` |
| [`g341CollideSulphurShot`](legacy/ctest_globals341_test.go#L56) | `a2 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 57 `nox_xxx_collideSulphurShot_4E9E50 #2` |
| [`g341CollideSulphurShot`](legacy/ctest_globals341_test.go#L56) | `a3 unsafe.Pointer` | `*types.Pointf` | 57 `nox_xxx_collideSulphurShot_4E9E50 #3` |

### `legacy/ctest_globals342_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g342CollidePixie`](legacy/ctest_globals342_test.go#L27) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 28 `nox_xxx_collidePixie_4EA080 #1` |
| [`g342CollidePixie`](legacy/ctest_globals342_test.go#L27) | `a2 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 28 `nox_xxx_collidePixie_4EA080 #2` |
| [`g342CollidePixie`](legacy/ctest_globals342_test.go#L27) | `a3 unsafe.Pointer` | `*types.Pointf` | 28 `nox_xxx_collidePixie_4EA080 #3` |
| [`g342CollideWebbing`](legacy/ctest_globals342_test.go#L30) | `a1 unsafe.Pointer` | `*nox_object_t` | 31 `nox_xxx_collideWebbing_4EA380 #1` |
| [`g342CollideWebbing`](legacy/ctest_globals342_test.go#L30) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 31 `nox_xxx_collideWebbing_4EA380 #2` |
| [`g342Sub4EA400`](legacy/ctest_globals342_test.go#L33) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 34 `sub_4EA400 #1` |
| [`g342Sub4EA400`](legacy/ctest_globals342_test.go#L33) | `a2 unsafe.Pointer` | `*server.Object` | 34 `sub_4EA400 #2` |
| [`g342PickupFlagCtf`](legacy/ctest_globals342_test.go#L36) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 37 `nox_xxx_pickupFlagCtf_4EA490 #1` |
| [`g342PickupFlagCtf`](legacy/ctest_globals342_test.go#L36) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 37 `nox_xxx_pickupFlagCtf_4EA490 #2` |
| [`g342Sub4EA7A0`](legacy/ctest_globals342_test.go#L39) | `a1 unsafe.Pointer` | `*nox_object_t` | 40 `sub_4EA7A0 #1` |
| [`g342Sub4EA800`](legacy/ctest_globals342_test.go#L42) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 43 `sub_4EA800 #1` |
| [`g342Sub4EA800`](legacy/ctest_globals342_test.go#L42) | `a2 unsafe.Pointer` | `*server.Object` | 43 `sub_4EA800 #2` |
| [`g342CollideSpellPedestal`](legacy/ctest_globals342_test.go#L45) | `a1 unsafe.Pointer` | `*server.Object` | 46 `nox_xxx_collideSpellPedestal_4EAD20 #1` |
| [`g342CollideSpellPedestal`](legacy/ctest_globals342_test.go#L45) | `a2 unsafe.Pointer` | `*nox_object_t` | 46 `nox_xxx_collideSpellPedestal_4EAD20 #2` |
| [`g342CollideChakram`](legacy/ctest_globals342_test.go#L48) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 49 `nox_xxx_collideChakram_4EAF00 #1` |
| [`g342CollideChakram`](legacy/ctest_globals342_test.go#L48) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 49 `nox_xxx_collideChakram_4EAF00 #2` |
| [`g342CollideChakram`](legacy/ctest_globals342_test.go#L48) | `a3 unsafe.Pointer` | `*types.Pointf` | 49 `nox_xxx_collideChakram_4EAF00 #3` |
| [`g342Sub4EB3E0`](legacy/ctest_globals342_test.go#L51) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 52 `sub_4EB3E0 #1` |

### `legacy/ctest_globals343_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g343CollideArrow`](legacy/ctest_globals343_test.go#L5) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 6 `nox_xxx_collideArrow_4EB490 #1` |
| [`g343CollideArrow`](legacy/ctest_globals343_test.go#L5) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 6 `nox_xxx_collideArrow_4EB490 #2` |
| [`g343CollideBearTrap`](legacy/ctest_globals343_test.go#L8) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 9 `nox_xxx_collideBearTrap_4EB890 #1` |
| [`g343CollideBearTrap`](legacy/ctest_globals343_test.go#L8) | `a2 unsafe.Pointer` | `*nox_object_t` | 9 `nox_xxx_collideBearTrap_4EB890 #2` |
| [`g343CollidePoisonGasTrap`](legacy/ctest_globals343_test.go#L11) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 12 `nox_xxx_collidePoisonGasTrap_4EB910 #1` |
| [`g343CollidePoisonGasTrap`](legacy/ctest_globals343_test.go#L11) | `a2 unsafe.Pointer` | `*nox_object_t` | 12 `nox_xxx_collidePoisonGasTrap_4EB910 #2` |
| [`g343CollideBall`](legacy/ctest_globals343_test.go#L14) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 15 `nox_xxx_collideBall_4EBA00 #1` |
| [`g343CollideBall`](legacy/ctest_globals343_test.go#L14) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 15 `nox_xxx_collideBall_4EBA00 #2` |
| [`g343Sub4EBB50`](legacy/ctest_globals343_test.go#L17) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 18 `sub_4EBB50 #1` |
| [`g343Sub4EBB50`](legacy/ctest_globals343_test.go#L17) | `a2 unsafe.Pointer` | `*server.Object` | 18 `sub_4EBB50 #2` |
| [`g343CollideHomeBase`](legacy/ctest_globals343_test.go#L20) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 21 `nox_xxx_collideHomeBase_4EBB80 #1` |
| [`g343CollideHomeBase`](legacy/ctest_globals343_test.go#L20) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 21 `nox_xxx_collideHomeBase_4EBB80 #2` |
| [`g343Sub4EBE40`](legacy/ctest_globals343_test.go#L23) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 24 `sub_4EBE40 #1` |
| [`g343Sub4EBE40`](legacy/ctest_globals343_test.go#L23) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 24 `sub_4EBE40 #2` |
| [`g343CollideAnkhQuest`](legacy/ctest_globals343_test.go#L26) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 27 `nox_xxx_collideAnkhQuest_4EBF40 #1` |
| [`g343CollideAnkhQuest`](legacy/ctest_globals343_test.go#L26) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 27 `nox_xxx_collideAnkhQuest_4EBF40 #2` |

### `legacy/ctest_globals344_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g344Sub4ED050`](legacy/ctest_globals344_test.go#L5) | `a1 unsafe.Pointer` | `*server.Object` | 6 `sub_4ED050 #1` |
| [`g344GlyphDrop`](legacy/ctest_globals344_test.go#L14) | `a1 unsafe.Pointer` | `*server.Object` | 15 `nox_GlyphDrop_4ED500 #1` |
| [`g344GlyphDrop`](legacy/ctest_globals344_test.go#L14) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 15 `nox_GlyphDrop_4ED500 #2` |
| [`g344DropTrap`](legacy/ctest_globals344_test.go#L17) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 18 `nox_xxx_dropTrap_4ED580 #1` |
| [`g344DropTrap`](legacy/ctest_globals344_test.go#L17) | `a2 unsafe.Pointer` | `*nox_object_t` | 18 `nox_xxx_dropTrap_4ED580 #2` |
| [`g344DropCrown`](legacy/ctest_globals344_test.go#L20) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 21 `nox_xxx_dropCrown_4ED5E0 #1` |
| [`g344DropCrown`](legacy/ctest_globals344_test.go#L20) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 21 `nox_xxx_dropCrown_4ED5E0 #2` |
| [`g344DropCrown`](legacy/ctest_globals344_test.go#L20) | `a3 unsafe.Pointer` | `*float2` | 21 `nox_xxx_dropCrown_4ED5E0 #3` |
| [`g344DropTreasure`](legacy/ctest_globals344_test.go#L23) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 24 `nox_xxx_dropTreasure_4ED710 #1` |
| [`g344DropTreasure`](legacy/ctest_globals344_test.go#L23) | `a2 unsafe.Pointer` | `*nox_object_t` | 24 `nox_xxx_dropTreasure_4ED710 #2` |
| [`g344DropTreasure`](legacy/ctest_globals344_test.go#L23) | `a3 unsafe.Pointer` | `*float2` | 24 `nox_xxx_dropTreasure_4ED710 #3` |
| [`g344Drop4ED810`](legacy/ctest_globals344_test.go#L29) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 30 `nox_xxx_drop_4ED810 #1` |
| [`g344Drop4ED810`](legacy/ctest_globals344_test.go#L29) | `a2 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 30 `nox_xxx_drop_4ED810 #2` |
| [`g344Drop4ED810`](legacy/ctest_globals344_test.go#L29) | `a3 unsafe.Pointer` | `*float2` | 30 `nox_xxx_drop_4ED810 #3` |
| [`g344InvForceDropItem`](legacy/ctest_globals344_test.go#L32) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 33 `nox_xxx_invForceDropItem_4ED930 #1` |
| [`g344InvForceDropItem`](legacy/ctest_globals344_test.go#L32) | `a2 unsafe.Pointer` | `*nox_object_t` | 33 `nox_xxx_invForceDropItem_4ED930 #2` |
| [`g344DropAllItems`](legacy/ctest_globals344_test.go#L38) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 39 `nox_xxx_dropAllItems_4EDA40 #1` |
| [`g344Sub4EDDE0`](legacy/ctest_globals344_test.go#L41) | `a1 unsafe.Pointer` | `*nox_object_t` | 42 `sub_4EDDE0 #1` |
| [`g344Sub4EDDE0`](legacy/ctest_globals344_test.go#L41) | `a2 unsafe.Pointer` | `*nox_object_t` | 42 `sub_4EDDE0 #2` |
| [`g344Sub4EDDE0`](legacy/ctest_globals344_test.go#L41) | `a3 unsafe.Pointer` | `*float2` | 42 `sub_4EDDE0 #3` |
| [`g344DropFood`](legacy/ctest_globals344_test.go#L44) | `a1 unsafe.Pointer` | `*nox_object_t` | 45 `nox_xxx_dropFood_4EDE50 #1` |
| [`g344DropFood`](legacy/ctest_globals344_test.go#L44) | `a2 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 45 `nox_xxx_dropFood_4EDE50 #2` |
| [`g344DropFood`](legacy/ctest_globals344_test.go#L44) | `a3 unsafe.Pointer` | `*float2` | 45 `nox_xxx_dropFood_4EDE50 #3` |

### `legacy/ctest_globals345_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g345Chest`](legacy/ctest_globals345_test.go#L5) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 6 `nox_xxx_chest_4EDF00 #1` |
| [`g345Chest`](legacy/ctest_globals345_test.go#L5) | `a2 unsafe.Pointer` | `*server.Object` | 6 `nox_xxx_chest_4EDF00 #2` |
| [`g345ActivatePoison`](legacy/ctest_globals345_test.go#L13) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 14 `nox_xxx_activatePoison_4EE7E0 #1` |
| [`g345PlayerManaSub`](legacy/ctest_globals345_test.go#L21) | `unit unsafe.Pointer` | `*server.Object` | 22 `nox_xxx_playerManaSub_4EEBF0 #1` |
| [`g345PlayerManaRefresh`](legacy/ctest_globals345_test.go#L25) | `unit unsafe.Pointer` | `*server.Object` | 26 `nox_xxx_playerManaRefresh_4EECF0 #1` |
| [`g345AbilGivePlayerAll`](legacy/ctest_globals345_test.go#L29) | `a1 unsafe.Pointer` | `*server.Object` | 30 `nox_xxx_abilGivePlayerAll_4EED40 #1` |
| [`g345Sub4EF140`](legacy/ctest_globals345_test.go#L37) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 38 `sub_4EF140 #1` |
| [`g345Sub4EF410`](legacy/ctest_globals345_test.go#L41) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 42 `sub_4EF410 #1` |

### `legacy/ctest_globals346_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g346PlayerMakeDefItems`](legacy/ctest_globals346_test.go#L5) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 6 `nox_xxx_playerMakeDefItems_4EF7D0 #1` |
| [`g346Sub4EFF10`](legacy/ctest_globals346_test.go#L13) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 14 `sub_4EFF10 #1` |
| [`g346ActivateMarker`](legacy/ctest_globals346_test.go#L17) | `a1 unsafe.Pointer` | `*server.Object` | 18 `nox_server_rewardgen_activateMarker_4F0720 #1` |
| [`g346RewardSpellBook`](legacy/ctest_globals346_test.go#L21) | `a1 unsafe.Pointer` | `*server.Object` | 22 `nox_xxx_rewardSpellBook_4F09F0 #1` |
| [`g346RewardFieldGuide`](legacy/ctest_globals346_test.go#L29) | `a1 unsafe.Pointer` | `*server.Object` | 30 `nox_xxx_rewardFieldGuide_4F0D20 #1` |

### `legacy/ctest_globals348_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g348Sub4F2C30`](legacy/ctest_globals348_test.go#L25) | `a1 unsafe.Pointer` | `*server.Object` | 26 `sub_4F2C30 #1` |
| [`g348Sub4F3400`](legacy/ctest_globals348_test.go#L37) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 38 `sub_4F3400 #1` |
| [`g348Sub4F3400`](legacy/ctest_globals348_test.go#L37) | `a2 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 38 `sub_4F3400 #2` |
| [`g348PickupTreasure`](legacy/ctest_globals348_test.go#L41) | `a1 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 42 `nox_xxx_pickupTreasure_4F3580 #1` |
| [`g348PickupTreasure`](legacy/ctest_globals348_test.go#L41) | `a2 unsafe.Pointer` | `*nox_object_t` | 42 `nox_xxx_pickupTreasure_4F3580 #2` |
| [`g348PickupAmmo`](legacy/ctest_globals348_test.go#L45) | `a1 unsafe.Pointer` | `*server.Object` | 46 `nox_xxx_pickupAmmo_4F3B00 #1` |

### `legacy/ctest_globals349_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g349ServMapLoadPlaceObj`](legacy/ctest_globals349_test.go#L9) | `a2 int32` | `*server.Object` | 10 `nox_xxx_servMapLoadPlaceObj_4F3F50 #2` |
| [`g349ServMapLoadPlaceObj`](legacy/ctest_globals349_test.go#L9) | `a3 unsafe.Pointer` | `*xfer.Int2` | 10 `nox_xxx_servMapLoadPlaceObj_4F3F50 #3` |
| [`g349ReadObjectOldVer`](legacy/ctest_globals349_test.go#L13) | `a1 unsafe.Pointer` | `*server.Object` | 14 `nox_xxx_readObjectOldVer_4F4170 #1` |

### `legacy/ctest_globals350_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g350XFerSpellPagePedistal`](legacy/ctest_globals350_test.go#L5) | `a1 unsafe.Pointer` | `*server.Object` | 6 `nox_xxx_XFerSpellPagePedistal_4F4A20 #1` |
| [`g350XFerReadable`](legacy/ctest_globals350_test.go#L9) | `a1 unsafe.Pointer` | `*server.Object` | 10 `nox_xxx_XFerReadable_4F4AB0 #1` |
| [`g350XFerExit`](legacy/ctest_globals350_test.go#L13) | `a1 unsafe.Pointer` | `*server.Object` | 14 `nox_xxx_XFerExit_4F4B90 #1` |
| [`g350XFerDoor`](legacy/ctest_globals350_test.go#L17) | `a1 unsafe.Pointer` | `*server.Object` | 18 `nox_xxx_XFerDoor_4F4CB0 #1` |
| [`g350UnitTriggerXfer`](legacy/ctest_globals350_test.go#L21) | `a1 unsafe.Pointer` | `*server.Object` | 22 `nox_xxx_unitTriggerXfer_4F4E50 #1` |
| [`g350XFerHole`](legacy/ctest_globals350_test.go#L25) | `a1 unsafe.Pointer` | `*server.Object` | 26 `nox_xxx_XFerHole_4F51D0 #1` |
| [`g350XFerTransporter`](legacy/ctest_globals350_test.go#L29) | `a1 unsafe.Pointer` | `*server.Object` | 30 `nox_xxx_XFerTransporter_4F5300 #1` |
| [`g350XFerElevator`](legacy/ctest_globals350_test.go#L33) | `a1 unsafe.Pointer` | `*server.Object` | 34 `nox_xxx_XFerElevator_4F53D0 #1` |
| [`g350XFerElevatorShaft`](legacy/ctest_globals350_test.go#L37) | `a1 unsafe.Pointer` | `*server.Object` | 38 `nox_xxx_XFerElevatorShaft_4F54A0 #1` |
| [`g350Sub4F5540`](legacy/ctest_globals350_test.go#L41) | `a1 unsafe.Pointer` | `*server.ScriptCallback` | 42 `sub_4F5540 #1` |
| [`g350XFerMover`](legacy/ctest_globals350_test.go#L45) | `a1 unsafe.Pointer` | `*server.Object` | 46 `nox_xxx_XFerMover_4F5730 #1` |
| [`g350XFerGlyph`](legacy/ctest_globals350_test.go#L49) | `a1 unsafe.Pointer` | `*server.Object` | 50 `nox_xxx_XFerGlyph_4F5890 #1` |
| [`g350XFerInvLight`](legacy/ctest_globals350_test.go#L53) | `a1 unsafe.Pointer` | `*server.Object` | 54 `nox_xxx_XFerInvLight_4F5AA0 #1` |
| [`g350XFerSentry`](legacy/ctest_globals350_test.go#L57) | `a1 unsafe.Pointer` | `*server.Object` | 58 `nox_xxx_XFerSentry_4F5E50 #1` |

### `legacy/ctest_globals351_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g351PlayerDamage`](legacy/ctest_globals351_test.go#L5) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 6 `nox_server_handler_PlayerDamage_4E17B0 #1` |
| [`g351PlayerDamage`](legacy/ctest_globals351_test.go#L5) | `a2 unsafe.Pointer` | `*nox_object_t`<br>`*server.Object` | 6 `nox_server_handler_PlayerDamage_4E17B0 #2` |
| [`g351PlayerDamage`](legacy/ctest_globals351_test.go#L5) | `a3 unsafe.Pointer` | `*server.Object` | 6 `nox_server_handler_PlayerDamage_4E17B0 #3` |

### `legacy/ctest_globals352_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g352MapGenReadTheme`](legacy/ctest_globals352_test.go#L29) | `dst unsafe.Pointer` | `*mapgen.Theme` | 32 `nox_xxx_mapGenReadTheme_51E260 #1` |
| [`g352GenReadAlgData`](legacy/ctest_globals352_test.go#L59) | `dst unsafe.Pointer` | `*mapgen.Theme` | 60 `nox_xxx_genReadAlgData_51EBB0 #1` |

### `legacy/ctest_globals353_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g353GenReadSpellSet`](legacy/ctest_globals353_test.go#L5) | `dst unsafe.Pointer` | `*mapgen.Theme` | 6 `nox_xxx_genReadSpellSet_51EFB0 #1` |
| [`g353GenReadWeaponSet`](legacy/ctest_globals353_test.go#L9) | `dst unsafe.Pointer` | `*mapgen.Theme` | 10 `nox_xxx_genReadWeaponSet_51F030 #1` |
| [`g353GenReadArmorSet`](legacy/ctest_globals353_test.go#L17) | `dst unsafe.Pointer` | `*mapgen.Theme` | 18 `nox_xxx_genReadArmorSet_51F640 #1` |
| [`g353GenReadExit`](legacy/ctest_globals353_test.go#L21) | `dst unsafe.Pointer` | `*mapgen.Theme` | 22 `nox_xxx_genReadExit_51F800 #1` |
| [`g353GenReadDecor`](legacy/ctest_globals353_test.go#L25) | `dst unsafe.Pointer` | `*mapgen.Theme` | 26 `nox_xxx_genReadDecor_51F9F0 #1` |

### `legacy/ctest_globals354_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g354Copy`](legacy/ctest_globals354_test.go#L17) | `a1 unsafe.Pointer` | `*mapgen.Theme` | 18 `nox_xxx_genDecorReadCopy_520660 #1` |
| [`g354Prefab`](legacy/ctest_globals354_test.go#L45) | `a1 unsafe.Pointer` | `*mapgen.Theme` | 46 `nox_xxx_genReadPrefab_520BF0 #1` |
| [`g354AreaMap`](legacy/ctest_globals354_test.go#L49) | `a1 unsafe.Pointer` | `*mapgen.Theme` | 50 `sub_520CE0 #1` |
| [`g354InBounds`](legacy/ctest_globals354_test.go#L77) | `a1 unsafe.Pointer` | `*mapgen.Theme` | 78 `sub_5217A0 #1` |
| [`g354Available`](legacy/ctest_globals354_test.go#L81) | `a1 unsafe.Pointer` | `*mapgen.Theme` | 82 `sub_521820 #1` |
| [`g354Prepare`](legacy/ctest_globals354_test.go#L89) | `a1 unsafe.Pointer` | `*mapgen.Theme` | 90 `nox_xxx_mapGenPrepareRoom_521990 #1` |
| [`g354Sample`](legacy/ctest_globals354_test.go#L101) | `a3 unsafe.Pointer` | `*types.Pointf` | 102 `sub_5226D0 #3` |
| [`g354Inside`](legacy/ctest_globals354_test.go#L105) | `a2 unsafe.Pointer` | `*types.Pointf` | 106 `sub_5227B0 #2` |
| [`g354Populate`](legacy/ctest_globals354_test.go#L109) | `theme unsafe.Pointer` | `*mapgen.Theme` | 110 `nox_xxx_mapgen_522340 #1` |
| [`g354Place`](legacy/ctest_globals354_test.go#L112) | `theme unsafe.Pointer` | `*mapgen.Theme` | 113 `nox_xxx_mapgen_5224B0 #1` |

### `legacy/ctest_globals356_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g356Place`](legacy/ctest_globals356_test.go#L6) | `theme unsafe.Pointer` | `*mapgen.Theme` | 7 `sub_521CB0 #1` |
| [`g356Each`](legacy/ctest_globals356_test.go#L9) | `theme unsafe.Pointer` | `*mapgen.Theme` | 10 `nox_xxx_mapgen_521C60 #1` |

### `legacy/ctest_globals357_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g357Book`](legacy/ctest_globals357_test.go#L5) | `theme unsafe.Pointer` | `*mapgen.Theme` | 6 `nox_xxx_mapGenMakeSpellbook_5220E0 #1` |
| [`g357Hall`](legacy/ctest_globals357_test.go#L8) | `theme unsafe.Pointer` | `*mapgen.Theme` | 9 `nox_xxx_mapGenMakeHall_523EC0 #1` |
| [`g357Point`](legacy/ctest_globals357_test.go#L11) | `pt unsafe.Pointer` | `*types.Pointf` | 12 `sub_522CA0 #2` |

### `legacy/ctest_globals358_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g358Point`](legacy/ctest_globals358_test.go#L12) | `p unsafe.Pointer` | `*types.Pointf` | 13 `sub_523D30 #2` |
| [`g358Paths`](legacy/ctest_globals358_test.go#L22) | `theme unsafe.Pointer` | `*mapgen.Theme` | 23 `sub_522D30 #1` |
| [`g358Next`](legacy/ctest_globals358_test.go#L25) | `theme unsafe.Pointer` | `*mapgen.Theme` | 26 `nox_xxx_mapGenTryNextRoom_522F40 #1` |
| [`g358Floor`](legacy/ctest_globals358_test.go#L28) | `pt unsafe.Pointer` | `*types.Pointf` | 29 `sub_5245A0 #2` |
| [`g358Column`](legacy/ctest_globals358_test.go#L31) | `pt unsafe.Pointer` | `*types.Pointf` | 32 `sub_524610 #2` |

### `legacy/ctest_globals359_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g359Wall`](legacy/ctest_globals359_test.go#L7) | `p unsafe.Pointer` | `*types.Pointf` | 7 `sub_526E60 #1` |
| [`g359Move`](legacy/ctest_globals359_test.go#L29) | `obj unsafe.Pointer` | `*server.Object` | 30 `nox_xxx_mapGenMoveObject_527A10 #1` |

### `legacy/ctest_globals360_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g360Pair`](legacy/ctest_globals360_test.go#L6) | `p unsafe.Pointer` | `*float2` | 6 `sub_523150 #3` |
| [`g360Spark`](legacy/ctest_globals360_test.go#L7) | `p unsafe.Pointer` | `*float2` | 8 `nox_xxx_netSparkExplosionFx_5231B0 #1` |
| [`g360Break`](legacy/ctest_globals360_test.go#L10) | `p unsafe.Pointer` | `*float2` | 10 `nox_xxx_sendGeneratorBreakFX_523200 #1` |
| [`g360Trap`](legacy/ctest_globals360_test.go#L11) | `p unsafe.Pointer` | `*float2` | 11 `nox_xxx_sendArrowTrapFX_5238A0 #1` |
| [`g360Vamp`](legacy/ctest_globals360_test.go#L12) | `p unsafe.Pointer` | `*int4` | 13 `nox_xxx_netSendVampFx_523270 #2` |
| [`g360Shield`](legacy/ctest_globals360_test.go#L16) | `obj unsafe.Pointer` | `*server.Object` | 17 `nox_xxx_netSendShieldFx_523670 #1` |
| [`g360Shield`](legacy/ctest_globals360_test.go#L16) | `p unsafe.Pointer` | `*float2` | 17 `nox_xxx_netSendShieldFx_523670 #2` |

### `legacy/ctest_globals361_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g361Assign`](legacy/ctest_globals361_test.go#L5) | `theme unsafe.Pointer` | `*mapgen.Theme` | 6 `nox_xxx_mapGenMakeRooms_524310 #1` |
| [`g361Corner`](legacy/ctest_globals361_test.go#L15) | `pt unsafe.Pointer` | `*types.Pointf` | 15 `sub_5253B0 #1` |

### `legacy/ctest_globals362_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g362World`](legacy/ctest_globals362_test.go#L9) | `p unsafe.Pointer` | `*types.Pointf` | 9 `sub_527380 #1` |

### `legacy/ctest_globals363_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g363Start`](legacy/ctest_globals363_test.go#L8) | `p unsafe.Pointer` | `*mapgen.Theme` | 9 `nox_xxx_mapGen_InPrefab1_525D20 #1` |
| [`g363Finish`](legacy/ctest_globals363_test.go#L11) | `p unsafe.Pointer` | `*mapgen.Theme` | 12 `nox_xxx_mapGen_InPrefab2_5266F0 #1` |
| [`g363Place`](legacy/ctest_globals363_test.go#L14) | `p unsafe.Pointer` | `*mapgen.Theme` | 15 `nox_xxx_mapGenPlacePrefabs_526830 #1` |
| [`g363Read`](legacy/ctest_globals363_test.go#L17) | `p unsafe.Pointer` | `*mapgen.Theme` | 18 `sub_5262F0 #1` |

### `legacy/ctest_globals364_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g364See`](legacy/ctest_globals364_test.go#L7) | `a int32` | `*server.Object`<br>`*nox_object_t` | 7 `nox_xxx_monsterVisionSeeEnemy_5287B0 #1` |
| [`g364See`](legacy/ctest_globals364_test.go#L7) | `b int32` | `*nox_object_t` | 7 `nox_xxx_monsterVisionSeeEnemy_5287B0 #2` |
| [`g364Scan`](legacy/ctest_globals364_test.go#L8) | `a int32` | `*server.Object`<br>`*nox_object_t` | 8 `nox_xxx_monsterUpdateSeenEnemies_5286D0 #2` |
| [`g364Scan`](legacy/ctest_globals364_test.go#L8) | `b int32` | `*server.Object`<br>`*nox_object_t` | 8 `nox_xxx_monsterUpdateSeenEnemies_5286D0 #1` |
| [`g364Select`](legacy/ctest_globals364_test.go#L9) | `a int32` | `*server.Object`<br>`*nox_object_t` | 9 `sub_528610 #1` |
| [`g364Remove`](legacy/ctest_globals364_test.go#L10) | `a int32` | `*server.Object` | 10 `sub_528910 #1` |
| [`g364Command`](legacy/ctest_globals364_test.go#L12) | `unit int32` | `*nox_object_t`<br>`*server.Object` | 13 `nox_xxx_monsterCmdSend_528BD0 #1` |
| [`g364Command`](legacy/ctest_globals364_test.go#L12) | `source int32` | `*server.Object` | 13 `nox_xxx_monsterCmdSend_528BD0 #2` |

### `legacy/ctest_globals365_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`g365Actions`](legacy/ctest_globals365_test.go#L3) | `a int32` | `*server.Object` | 3 `nox_xxx_XFer_ActionData_529CE0 #1` |
| [`g365Buffs`](legacy/ctest_globals365_test.go#L4) | `a int32` | `*server.Object` | 5 `nox_xxx_XFer_ReadMonsterBuffs_52AAB0 #1` |
| [`g365Spawn`](legacy/ctest_globals365_test.go#L7) | `a int32` | `*server.Object`<br>`*nox_object_t` | 7 `nox_xxx_monsterOnSpawnSpellcaster_529BC0 #1` |

### `legacy/ctest_globals367_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`push367`](legacy/ctest_globals367_test.go#L26) | `args unsafe.Pointer` | `*radialPush` | 27 `nox_xxx_unitPushAroundFn_52E0E0 #2` |
| [`cast367`](legacy/ctest_globals367_test.go#L29) | `src int32` | `*server.Object`<br>`*nox_object_t` | 37 `nox_xxx_castPull_52BFA0 #4`<br>43 `nox_xxx_castConfuse_52C1E0 #3` |
| [`cast367`](legacy/ctest_globals367_test.go#L29) | `args unsafe.Pointer` | `*server.SpellAcceptArg` | 47 `nox_xxx_castBurn_52C3E0 #5` |

### `legacy/ctest_globals368_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`lock368`](legacy/ctest_globals368_test.go#L6) | `p int32` | `*nox_object_t`<br>`*server.Object` | 6 `nox_xxx_castLock_52CE90 #3` |
| [`fireball368`](legacy/ctest_globals368_test.go#L7) | `p int32` | `*server.Object`<br>`*nox_object_t` | 8 `nox_xxx_castFireball_52C790 #4` |
| [`mark368`](legacy/ctest_globals368_test.go#L10) | `p int32` | `*server.Object`<br>`*nox_object_t` | 12 `sub_52CA80 #3` |
| [`mark368`](legacy/ctest_globals368_test.go#L10) | `source int32` | `*server.Object` | 12 `sub_52CA80 #4` |
| [`detonate368`](legacy/ctest_globals368_test.go#L16) | `p int32` | `*nox_object_t` | 16 `sub_52CCD0 #3` |

### `legacy/ctest_globals369_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`damage369`](legacy/ctest_globals369_test.go#L23) | `target int32` | `*server.Object`<br>`*nox_object_t` | 24 `nox_xxx_equakeDamage_52DEC0 #1` |
| [`damage369`](legacy/ctest_globals369_test.go#L23) | `src int32` | `*nox_object_t` | 24 `nox_xxx_equakeDamage_52DEC0 #2` |
| [`cast369`](legacy/ctest_globals369_test.go#L26) | `args unsafe.Pointer` | `*server.SpellAcceptArg` | 32 `nox_xxx_castMeteor_52D9D0 #5` |

### `legacy/ctest_globals370_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`drain370`](legacy/ctest_globals370_test.go#L3) | `p int32` | `*server.DurSpell` | 4 `nox_xxx_spellDrainMana_52E210 #1` |
| [`transfer370`](legacy/ctest_globals370_test.go#L6) | `a int32` | `*server.Object`<br>`*nox_object_t` | 7 `sub_52E450 #1` |
| [`transfer370`](legacy/ctest_globals370_test.go#L6) | `b int32` | `*server.Object`<br>`*nox_object_t` | 7 `sub_52E450 #2` |
| [`select370`](legacy/ctest_globals370_test.go#L9) | `a int32` | `*server.Object`<br>`*nox_object_t` | 9 `sub_52E660 #1` |
| [`select370`](legacy/ctest_globals370_test.go#L9) | `b int32` | `*nox_object_t` | 9 `sub_52E660 #2` |

### `legacy/ctest_globals371_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`bolt371`](legacy/ctest_globals371_test.go#L3) | `p int32` | `*server.DurSpell` | 4 `nox_xxx_spellEnergyBoltTick_52E850 #1` |
| [`stop371`](legacy/ctest_globals371_test.go#L6) | `p int32` | `*server.DurSpell` | 6 `nox_xxx_spellEnergyBoltStop_52E820 #1` |

### `legacy/ctest_globals372_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`fire372`](legacy/ctest_globals372_test.go#L5) | `p unsafe.Pointer` | `*server.DurSpell` | 5 `nox_xxx_firewalkTick_52ED40 #1` |
| [`charge372`](legacy/ctest_globals372_test.go#L6) | `p int32` | `*server.DurSpell` | 6 `sub_52EF30 #1` |
| [`launch372`](legacy/ctest_globals372_test.go#L7) | `p int32` | `*server.DurSpell` | 7 `sub_52EFD0 #1` |

### `legacy/ctest_globals373_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`healStart373`](legacy/ctest_globals373_test.go#L5) | `p unsafe.Pointer` | `*server.DurSpell` | 5 `sub_52F220 #1` |
| [`heal373`](legacy/ctest_globals373_test.go#L6) | `p int32` | `*server.DurSpell` | 6 `sub_52F2E0 #1` |
| [`channel373`](legacy/ctest_globals373_test.go#L7) | `p int32` | `*server.DurSpell` | 7 `sub_52F460 #1` |
| [`shield373`](legacy/ctest_globals373_test.go#L8) | `p unsafe.Pointer` | `*server.DurSpell` | 8 `nox_xxx_castShield1_52F5A0 #1` |
| [`end373`](legacy/ctest_globals373_test.go#L9) | `p int32` | `*server.DurSpell` | 9 `sub_52F670 #1` |
| [`hit373`](legacy/ctest_globals373_test.go#L10) | `p int32` | `*server.Object` | 10 `nox_xxx_unitShield_52F690 #1` |
| [`reduce373`](legacy/ctest_globals373_test.go#L11) | `p int32` | `*nox_object_t`<br>`*server.Object` | 13 `nox_xxx_unitShieldReduceDamage_52F710 #1` |
| [`reduce373`](legacy/ctest_globals373_test.go#L11) | `src int32` | `*server.Object` | 13 `nox_xxx_unitShieldReduceDamage_52F710 #4` |
| [`lightning373`](legacy/ctest_globals373_test.go#L16) | `p int32` | `*server.DurSpell` | 16 `nox_xxx_onStartLightning_52F820 #1` |

### `legacy/ctest_globals376_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest376SendLine`](legacy/ctest_globals376_test.go#L6) | `unit unsafe.Pointer` | `*server.Object` | 7 `nox_xxx_netSendLineMessage_4D9EB0 #1` |
| [`ctest376Sub46DC30`](legacy/ctest_globals376_test.go#L16) | `win unsafe.Pointer` | `*nox_window` | 17 `sub_46DC30 #1` |

### `legacy/ctest_lists_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_4877D0`](legacy/ctest_lists_test.go#L65) | `a1 int32` | `*nox_audio_channel_t` | 66 `sub_4877D0 #1` |
| [`ctest_sub_487810`](legacy/ctest_lists_test.go#L73) | `a1 int32` | `*nox_audio_channel_t` | 74 `sub_487810 #1` |
| [`ctest_sub_487C80`](legacy/ctest_lists_test.go#L77) | `a1 int32` | `*audio.SampleBufHeader` | 78 `sub_487C80 #1` |

### `legacy/ctest_things_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_nox_xxx_loadVectorAnimated_44B8B0`](legacy/ctest_things_test.go#L29) | `a1 int32` | `*client.AnimationVector` | 30 `nox_xxx_loadVectorAnimated_44B8B0 #1` |

### `legacy/ctest_tier2a_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_418800`](legacy/ctest_tier2a_test.go#L9) | `a1 unsafe.Pointer` | `*nox_team_t` | 10 `sub_418800 #1` |
| [`ctest_sub_451F90`](legacy/ctest_tier2a_test.go#L21) | `a1 int32` | `*soundInstance` | 22 `sub_451F90 #1` |
| [`ctest_sub_452190`](legacy/ctest_tier2a_test.go#L25) | `a1 int32` | `*soundEvent` | 26 `sub_452190 #1` |
| [`ctest_nox_xxx_updateSpellIcons_45DDF0`](legacy/ctest_tier2a_test.go#L29) | `a1 int32` | `*quickBar` | 30 `nox_xxx_updateSpellIcons_45DDF0 #1` |
| [`ctest_nox_xxx_updateSpellIconDir_45DE10`](legacy/ctest_tier2a_test.go#L33) | `a2 int32` | `*quickBar` | 34 `nox_xxx_updateSpellIconDir_45DE10 #2` |
| [`ctest_sub_486AA0`](legacy/ctest_tier2a_test.go#L37) | `a3 unsafe.Pointer` | `*AudioFormat` | 38 `sub_486AA0 #3` |
| [`ctest_sub_487090`](legacy/ctest_tier2a_test.go#L41) | `a1 unsafe.Pointer` | `*listNode` | 42 `sub_487090 #1` |
| [`ctest_sub_487C30`](legacy/ctest_tier2a_test.go#L45) | `a1 unsafe.Pointer` | `*audioQueueInit` | 46 `sub_487C30 #1` |
| [`ctest_sub_487D30`](legacy/ctest_tier2a_test.go#L49) | `a1 unsafe.Pointer` | `*audioQueueNodeInit` | 50 `sub_487D30 #1` |
| [`ctest_sub_4E7EC0`](legacy/ctest_tier2a_test.go#L61) | `a1 int32` | `*server.Object` | 62 `sub_4E7EC0 #1` |
| [`ctest_sub_50A040`](legacy/ctest_tier2a_test.go#L73) | `a1 int32` | `*server.Object` | 74 `sub_50A040 #1` |
| [`ctest_sub_52E7C0`](legacy/ctest_tier2a_test.go#L77) | `a1 int32` | `*server.Object` | 78 `sub_52E7C0 #1` |

### `legacy/ctest_tier2b_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_sub_531E90`](legacy/ctest_tier2b_test.go#L9) | `a1 int32` | `*server.Object` | 10 `sub_531E90 #1` |
| [`ctest_sub_544740`](legacy/ctest_tier2b_test.go#L13) | `a1 int32` | `*server.Object` | 14 `sub_544740 #1` |
| [`ctest_sub_544750`](legacy/ctest_tier2b_test.go#L17) | `a1 int32` | `*server.Object` | 18 `sub_544750 #1` |
| [`ctest_nox_xxx_mobActionReturnToHome_544920`](legacy/ctest_tier2b_test.go#L21) | `a1 int32` | `*server.Object` | 22 `nox_xxx_mobActionReturnToHome_544920 #1` |
| [`ctest_sub_544930`](legacy/ctest_tier2b_test.go#L25) | `a1 int32` | `*server.Object` | 26 `sub_544930 #1` |
| [`ctest_sub_544940`](legacy/ctest_tier2b_test.go#L29) | `a1 int32` | `*server.Object` | 30 `sub_544940 #1` |
| [`ctest_nox_xxx_monsterCanCast2_5455B0`](legacy/ctest_tier2b_test.go#L33) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 34 `nox_xxx_monsterCanCast2_5455B0 #1` |
| [`ctest_sub_5456B0`](legacy/ctest_tier2b_test.go#L37) | `a1 int32` | `*server.Object` | 38 `sub_5456B0 #1` |
| [`ctest_sub_5456C0`](legacy/ctest_tier2b_test.go#L41) | `a1 int32` | `*server.Object` | 42 `sub_5456C0 #1` |
| [`ctest_sub_545B60`](legacy/ctest_tier2b_test.go#L45) | `a1 int32` | `*server.MonsterUpdateData` | 46 `sub_545B60 #1` |
| [`ctest_sub_546410`](legacy/ctest_tier2b_test.go#L49) | `a1 int32` | `*server.Object` | 50 `sub_546410 #1` |
| [`ctest_sub_546420`](legacy/ctest_tier2b_test.go#L53) | `a1 int32` | `*server.Object` | 54 `sub_546420 #1` |
| [`ctest_sub_547EE0`](legacy/ctest_tier2b_test.go#L57) | `a1 int32` | `*nox_waypoint_t` | 58 `sub_547EE0 #1` |
| [`ctest_nox_xxx_createFnObelisk_54CA10`](legacy/ctest_tier2b_test.go#L61) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 62 `nox_xxx_createFnObelisk_54CA10 #1` |

### `legacy/ctest_wave6_test.go`

| Function | Parameter | Pointer type | Evidence |
|---|---|---|---|
| [`ctest_w6_nox_xxx_guiDrawSummonBox_4C1FE0`](legacy/ctest_wave6_test.go#L120) | `w unsafe.Pointer` | `*nox_window` | 121 `nox_xxx_guiDrawSummonBox_4C1FE0 #1` |
| [`ctest_w6_nox_xxx_collideChakram_4EAF00`](legacy/ctest_wave6_test.go#L126) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 127 `nox_xxx_collideChakram_4EAF00 #1` |
| [`ctest_w6_nox_xxx_collideChakram_4EAF00`](legacy/ctest_wave6_test.go#L126) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 127 `nox_xxx_collideChakram_4EAF00 #2` |
| [`ctest_w6_nox_xxx_collideChakram_4EAF00`](legacy/ctest_wave6_test.go#L126) | `a3 unsafe.Pointer` | `*types.Pointf` | 127 `nox_xxx_collideChakram_4EAF00 #3` |
| [`ctest_w6_nox_xxx_pickupFlagCtf_4EA490`](legacy/ctest_wave6_test.go#L129) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 130 `nox_xxx_pickupFlagCtf_4EA490 #1` |
| [`ctest_w6_nox_xxx_pickupFlagCtf_4EA490`](legacy/ctest_wave6_test.go#L129) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 130 `nox_xxx_pickupFlagCtf_4EA490 #2` |
| [`ctest_w6_nox_xxx_collideExit_4E9090`](legacy/ctest_wave6_test.go#L132) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 133 `nox_xxx_collideExit_4E9090 #1` |
| [`ctest_w6_nox_xxx_collideExit_4E9090`](legacy/ctest_wave6_test.go#L132) | `a2 int32` | `*server.Object`<br>`*nox_object_t` | 133 `nox_xxx_collideExit_4E9090 #2` |
| [`ctest_w6_sub_53A720`](legacy/ctest_wave6_test.go#L135) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 136 `sub_53A720 #1` |
| [`ctest_w6_nox_xxx_sendMsgOblivionPickup_53A9C0`](legacy/ctest_wave6_test.go#L138) | `a1 int32` | `*server.Object`<br>`*nox_object_t` | 139 `nox_xxx_sendMsgOblivionPickup_53A9C0 #1` |
| [`ctest_w6_nox_xxx_dropAllItems_4EDA40`](legacy/ctest_wave6_test.go#L141) | `a1 unsafe.Pointer` | `*server.Object`<br>`*nox_object_t` | 142 `nox_xxx_dropAllItems_4EDA40 #1` |
