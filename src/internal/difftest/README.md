# Differential migration tests

For repository-wide comparisons and coverage gaps, see [difftrace](../../../scripts/difftrace/README.md).

Run from the repository root with the normal 386 Go environment.

```sh
cd src
go test -count=1 ./internal/difftest ./legacy ./server -run 'TestCompare|TestDifferential'
```

These tests also run during `go test ./...`. They require no game assets.

## Compare with the first commit

The oldest reference is `aaac6948a07105b274b2e3570d7f1ffa3719fcff` from
2019-08-17. The original C functions have address labels that survived many
renames. From the repository root, inspect a function or compare its source
with a current Go definition.

```sh
python3 scripts/oldest.py --show 50FD60
python3 scripts/oldest.py --diff 50FD60 CanAddOffer
python3 scripts/oldest.py --diff 4ED790 src/server/object.go:CallDrop
```

The source tool searches GAME1.c through GAME5.c and recognizes ordinary
gofmt function declarations with a single-line signature. Specify a file
when multiple Go types have methods of the same name.

For a behavioral comparison, run the original functions directly. This
requires Python 3, the initial commit in local Git history and a C compiler
with 32-bit headers and runtime support (`$CC -m32`, default `cc`).

```sh
cd src
NOX_DIFF_ORIGINAL=live go test -count=1 ./legacy -run '^TestDifferentialOriginal$' -v
```

The [driver](../../../scripts/oldest_driver.c) supplies types, fixtures and
transport stubs. The script replaces each six-digit include with the original
function body from Git, compiles in a temporary directory and executes one
batch. The test checks both Go and the [recording](../../legacy/testdata/original.txt)
against that run. Without the environment variable, ordinary Go tests use
the recording alone, including on shallow checkouts.

Each line gives the operation and four unsigned inputs, then the expected
result. A dash in the table denotes an unused zero input.

| Operation | Inputs | Result in order |
| --- | --- | --- |
| team | first ID, second ID, –, – (256 means nil) | has team, same team |
| code | class, net code, extent, – | server code, client code, cleared high bit |
| height | flags, net code, Z float bits, class | player, queue, packet hex, return value |
| drop | callback succeeds, holder decoy, missing item, – | callback trace and return value |
| trade | offer length, candidate ID, class, lookup code | allowed, totals for both players, matching cost |

To extend coverage, add address includes and an operation to the driver,
then add matching input keys and observations in
[TestDifferentialOriginal](../../legacy/original_differential_test.go).
Keep the old recording for comparison. Move it aside and run the live command
with `NOX_DIFF_ORIGINAL=record` to write a new one exclusively from C output.
This mode refuses to overwrite an existing file. Review the recording diff
and rerun live mode. Document intentional departures from the initial game
behavior before changing expectations.

## When both implementations are available

Use `difftest.Compare` as in [TestDifferentialDrop](../../legacy/drop_differential_test.go).
Supply a factory and two operations. The factory runs twice, once per serial
subtest. Build a new object graph each time. Reset the frame, seed and global
state that affect the operation. Restore globals with the factory's
`t.Cleanup` so cleanup finishes before the next operation starts.
Run the entire case without filtering out either implementation.

Return a snapshot of results and side effects. Copy any slices backed by
mutable game storage and use stable IDs for objects. Include ordered events
so an extra call, a wrong receiver or swapped arguments change the result.
Keep independent gameplay assertions as both implementations can share a bug.

The drop case covers callback dispatch. The legacy wrapper additionally
handles default drops and mode-specific flags. The test disables those flags
and uses an explicit item callback or a nil item.

## When removing a reference

Record deterministic observations from the old revision before removing it.
Encode exported fields using `json.MarshalIndent(results, "", "  ")` followed
by a newline. Commit the recorder, revision and fixture with the test.
`difftest.Golden` reads the fixture and compares the candidate's serialized
observations byte for byte. Review any intentional behavior changes separately.

To verify the [trade baseline](../../server/testdata/trade.json), run from
the repository root. This runs the old `sub_50FD60` in an isolated source tree
and leaves the committed fixture untouched.

```sh
set -e
tmp=$(mktemp -d)
git archive c3e4d389b61c3f908fcb0281d73fedc5e5846ce9 src | tar -xf - -C "$tmp"
cp src/server/testdata/trade_reference_test.go "$tmp/src/legacy/"
(cd "$tmp/src" && go test -count=1 ./legacy -run '^TestRecordTrade$')
diff -u src/server/testdata/trade.json "$tmp/src/legacy/trade.json"
```

## Golden comparisons with Nox 1.2b

The golden tests run automatically with `go test` on Linux/386 when
`NOX_DATA` is set. They skip when it is unset or empty. Use an absolute
path because Go runs each package from its own directory. The directory
must contain the game assets and the pinned Nox 1.2b executable, named
`Game.exe` or `GAME.exe`. Running the comparisons requires i386 execution
support, GNU binutils and the normal OpenNox 32-bit client build dependencies.

```sh
cd src
NOX_DATA=/path/to/Nox GOARCH=386 CGO_ENABLED=1 go test ./...
```

[TestGoldenStaticMemory](../../common/memmap/nox/blobdata/golden_test.go)
compares both embedded blobs before pointer relocation. It logs the known
window color depth difference at `0x5B1350` (8 in OpenNox, 16 in the pinned
executable) and fails on any other difference.

The suite also includes two related checks.

1. The [comparison harness](golden/batch.go) verifies the executable SHA-256
   and runs reviewed x86 routines in a temporary Linux process. A second
   process runs the Go code. The driver compares return values and the entire
   fixture after each call, converting process-local pointers to offsets.
   The reference is a modified Nox 1.2b build. The full Windows
   game does not run in this step.
2. [TestE2EPureGoDedicatedServer](../../cgo_migration_e2e_test.go) starts a
   fresh OpenNox server for each map using a temporary copy of the installation.
   It checks the switch from So_Beach to Estate, CapFlag and FlagBall through
   the server API and UDP discovery. The first step reads those same maps'
   flags and compares game mode conversion against GAME.exe.

### Replay checkpoints

[TestGoldenReplay](../../golden_replay_test.go) builds one binary recording with
the replay codec and gives the same bytes to two isolated processes. The Go
worker calls the server replay reader and packet handler. The
[reference driver](golden/testdata/replay.S) runs the pinned x86 routines for
player options, replay dispatch, map selection, player lookup and packet
processing. It supplies an in-memory file reader and records exit requests
instead of opening the game menu. Only use trusted fixtures with the reviewed
opcodes. Other game subsystems are absent from the driver.

The two-player fixture covers frames 0 through 6, including an idle frame,
multiple mouse packets in one frame, packet 0x25 and the end marker. After
each network phase, the test hashes a little-endian snapshot of the frame,
logic RNG index, screen size, exit flag, map path and each player's cursor
and last packet frame in slot order. A mismatch prints the first divergent
frame and both decoded states. The final digest covers the ordered trace.
The fixture checks replay-driven state changes. It does not load the world,
simulate movement or combat, or run console commands.

To run just this comparison from `src`:

```sh
NOX_DATA=/path/to/Nox GOARCH=386 CGO_ENABLED=1 go test -count=1 -v -run '^TestGoldenReplay$' .
```

### Scenario selection

Use inputs that can arise in actual play with the original rules. Describe
the action, use real assets or the normal serializer when possible, and avoid
invented memory states or OpenNox-only cheat settings. For example, start a
quest at zero, complete stages one at a time and check warp gates through
the stock cutoff at 20. A negative stage has no demonstrated stock path.
Player-facing cases also cover UI hit testing, inventory, monster actions,
audio, map tiles, chat, score reports and network sequence wraparound.
These are focused comparisons of scenario inputs. Only the dedicated server
step exercises the whole OpenNox process.

Use one named subtest per batch. For a reported crash use one isolated
fixture with the same game state on both sides. Only matching termination
signals on an isolated case count as equal. Panics, different signals,
timeouts, build errors, missing data and ambiguous batch failures fail the
test. A fault in a standalone routine needs confirmation in the game
before changing production behavior. With `NOX_DATA` unset, the suite does not require Game.exe.

### Automatic recordings

`TestGoldenRecordings` discovers regular `*.rep` files in
`$NOX_DATA/recordings`. Only put trusted recordings here. A session can contain
console commands that run during playback. The test ignores files still being
written and skips when there are no completed recordings.

* The `Game.exe` subtest extracts the recorded RNG counter, player options,
  initial map, mouse messages, keepalives and exit. It normalizes the version
  to the legacy protocol, uses player slot zero and assigns a comparison
  frame to each supported event in order. Both drivers consume that stream.
  The frame number in this comparison is the event index. Multiplayer
  recordings support this comparison only. A client joining a remote server
  captures its own outgoing input.
* For solo games, the `playback` subtest runs OpenNox in a new process with
  a virtual screen and the recorded starting save. Before each simulation
  frame advances it compares a SHA-256 hash of the frame, logic RNG index,
  cursor, player position, current and maximum health and mana, and map.
  Each input batch records whether the simulation was paused. Manual campaign
  saves are recorded so their simulation side effects replay on the same frame.
  Loading a campaign save embeds the selected player and maps before the next
  checkpoint. The reference here
  is the recording made by OpenNox. The original executable driver does
  not simulate the world.

From `src`, run all recordings or select one by its filename prefix.
For a large collection, increase the Go test timeout as needed.

```sh
GOARCH=386 CGO_ENABLED=1 go test -count=1 -v -run '^TestGoldenRecordings$' .
GOARCH=386 CGO_ENABLED=1 go test -count=1 -v -run '^TestGoldenRecordings$/^20270101-013822' .
```

### Whole-image gameplay comparisons (`golden.Machine`)

To verify multi-step gameplay state against the pinned Nox 1.2b `Game.exe`
beyond single-routine batches, [machine.go](golden/machine.go),
[machine_compare.go](golden/machine_compare.go) and
[machine.S](golden/testdata/machine.S) map the entire pinned PE image at
`0x400000` in a fresh Linux/386 process alongside a shared fixture arena at
`0x40000000`. The same deterministic program of writes, calls, return-register
captures (`SaveRet`/`RegArg`/`ReadReg`) and reads runs against both `Game.exe`
and an isolated OpenNox worker process.

Only two runtime services are patched in the `Game.exe` driver (never gameplay
logic):
* The MSVC CRT heap allocators (`0x403560` `malloc`, `0x4041D0` `calloc`,
  `0x40425D` `free`), replaced by a zeroing bump allocator in a 64 MiB `.heap`
  section.
* The Win32 monotonic clock (`0x416BB0` `platformTicks`), replaced with a
  deterministic constant so `nox_alloc_class` pool allocations succeed without
  WinMM/QPC imports.
Every other PE import traps cleanly and reports the exact DLL!Function name and
caller EIP as `unsupported`.

#### Lossless replay timeline decoder

[timeline.go](../replay/timeline/timeline.go) decodes `.rep` recordings without
executing console commands or requiring game assets. It preserves original
frame numbers, player slots, packet order, input batch boundaries, repeated
paused batches, map generations, checkpoints, saves/loads and end markers, and
reports any unknown opcodes or unparsed tail bytes explicitly.

```sh
export NOX_DATA=/abs/path/to/Nox GOARCH=386 CGO_ENABLED=1
go test -count=1 -v ./internal/replay/...
```

#### Coverage manifest and commands

The versioned scenario manifest lives under
[golden/testdata/scenarios](golden/testdata/scenarios) (`ManifestVersion = 1`).
No generated state or `.state` expectations are stored; all expectations are
computed live from `Game.exe` during test execution.
[TestGoldenZCoverage](../../golden_zz_coverage_test.go) joins executed
observations with the manifest, separates comparison scopes
(`original-world-tick`, `original-sequence`, `original-routine`,
`projected-packets`, `recorded-digest`) and sources (`recorded-e2e`,
`generated-e2e`, `recording`, `scripted`), prints per-opcode and per-control
accounting (keeping protocol acknowledgements such as `MSG_IMPORTANT_ACK`
outside gameplay totals and never summing overlapping scopes), reports missing
fixtures explicitly, and fails when the full golden suite runs with zero
comparisons or missing transitions for any required supported scenario—even if
the observation list is empty.

Run end-to-end replay verification (3 fresh runs to confirm deterministic
coverage and outcomes):

```sh
export NOX_DATA=/abs/path/to/Nox GOARCH=386 CGO_ENABLED=1
for run in 1 2 3; do
  go test -count=1 -v -run '^TestGolden(ReplayE2E|GeneratedE2E)$' . || exit 1
done
```

#### Minimal manual recording recipes for corpus gaps

Automated E2E generation (`TestGoldenGeneratedE2E`) creates an isolated solo
warrior session covering walk, run, turn, stop, weapon swap (`MSG_TRY_DEQUIP`,
`MSG_TRY_EQUIP`, `MSG_REPORT_SECONDARY_WEAPON`), melee `Action`, ability
activation + cooldown retry (`MSG_TRY_ABILITY`), `OpSaveGame`, real
`OpLoadSave`, and post-load movement in a temporary installation. To expand
trusted user recordings (`$NOX_DATA/recordings/*.rep`) across combinations
that automation cannot seed without class-specific saves:

1. **Wizard campaign (fresh start + spells + map transition)**: Start New Game
   -> Wizard (`wiz01a.map`), cast Fireball / Magic Missile (valid cast + low-mana
   rejection), pick up and equip a staff/robe, walk through the exit portal to
   trigger a real map transition, then quit cleanly.
2. **Conjurer campaign (summons + traps + bow)**: Start New Game -> Conjurer
   (`con01a.map`), cast Summon Urchin / Charm, place a trap, equip bow + quiver,
   save and reload once, then quit cleanly.
3. **Quest mode (multi-stage + shop/obelisk + shutdown)**: Start Quest solo as
   Warrior/Wizard/Conjurer, clear stage 1 monsters, interact with a shop/chest,
   advance to stage 2, then exit via quest shutdown (`OpQuestShutdown`).
4. **Authoritative multiplayer (2+ slots)**: Host a CTF or Arena match with 2
   connected players, exchange simultaneous same-frame movement/attacks, pick up
   and drop/capture a flag, disconnect and rejoin one client, then end cleanly.

Run the focused P0 suite (and verify repeatability across fresh processes):

```sh
export NOX_DATA=/abs/path/to/Nox GOARCH=386 CGO_ENABLED=1
for i in 1 2 3; do
  go test -count=1 -v -run '^TestGolden(Movement|Inventory|Lifetime|ReplayTiming|ReplayShift|ReplayTruncate|ZCoverage)' .
done
```

Run the full golden suite (including P1/P2/combined sequence and recordings):

```sh
export NOX_DATA=/abs/path/to/Nox GOARCH=386 CGO_ENABLED=1
go test -count=1 -v -run '^TestGolden' . ./legacy ./server ./internal/difftest/golden ./common/memmap/nox/blobdata
go test -count=1 ./...
```

#### Adding fixtures and negative controls

* Place deterministic fixtures in the shared arena (`golden.ArenaBase`) or
  allocate from the real object pool (`0x4E3360`/`0x4E3470`/`0x4E38A0`) using
  `SaveRet`/`RegArg`/`ReadReg` to compare logical identity (`NetCode`, flags,
  list order) across distinct process heap addresses.
* Register any OpenNox Go globals that replaced memmap blobs in
  [golden_vars.go](../../legacy/golden_vars.go).
* Assert on the `Game.exe` trace that every intended transition or rejection
  occurred, and call `goldenObserve` with the manifest scenario ID and reached
  transitions.
* Record negative controls (`*Negative` tests) that inject a deliberate
  single-side perturbation (e.g. facing without moving, swapped identical items,
  altered gold/charges, omitted deletion, reused NetCode, reversed callbacks,
  shifted paused batch, truncated trace) and assert the exact diagnostic field.

#### Supported boundaries, resolved divergences and limitations

* **x87 FPU mode and resolved gameplay divergences** (all golden gameplay tests
  now pass with 0 differing words and no `Known` allowances):
  * `Game.exe` runs with x87 FPU control word `0x0e7f` (53-bit precision,
    round toward zero / `_RC_CHOP`, exceptions masked), set in `WinMain`
    (`0x4014bf`) and `mainloop_43E290` (`0x43e2cb`) on top of CRT
    `_setdefaultprecision` (`0x4031fc`). [machine.S](golden/testdata/machine.S)
    loads `0x0e7f` so `nox_float2int` (`0x419A70`) truncates as in the real
    executable, matching OpenNox bit-for-bit on all facing vectors.
  * Portable 53-bit round-toward-zero helpers in [common/fpu](../../common/fpu)
    align the following routines bit-for-bit with `Game.exe` under `0x0e7f`:
    1. `geom.RoundCoord` (`0x5175E0`): truncates `v * float32(1/85) + 2^23`
       toward zero instead of rounding to nearest-even.
    2. `(*Object).applyForce` (`0x52DF80`): keeps `10*force/mass` and force
       increments in 53-bit chop precision before a single chopped `float32`
       store into `ForceVec`.
    3. `nox_xxx_updateObjectsVelocity_5118A0` (`0x5118A0`): matches x87 53-bit
       chop integration for `VelVec` and trace endpoints.
    4. `nox_xxx_collisionCheckCircleCircle_550D00` (`0x550D00`) and `Sub548600`
       (`0x548600`): match x87 53-bit chop repulsion forces.
    5. `nox_xxx_updateFallLogic_51B870` (`0x51B870`): matches x87 53-bit chop
       gravity and bounce elasticity (`float32(0.1)` at `0x583b54`).
    6. `nox_xxx_playerDamageWeapon_4E1560` (`0x4E1560`) and
       `nox_xxx_equipDamage_4E16D0` (`0x4E16D0`): match x87 53-bit chop
       fractional durability wear accumulation.
    7. `nox_server_handler_PlayerDamage_4E17B0` (`0x4E17B0`) and
       `nox_xxx_playerDecrementHPMana_4E20F0` (`0x4E20F0`): match x87 53-bit
       chop armor damage reduction and fractional HP remainder (preventing a
       1-HP over-damage divergence at armor ratings such as 15%, 20%, and 30%).
    8. `(*Object).UpdateCollider` (`0x4E7290`, `nox_xxx_objectUnkUpdateCoords_4E7290`):
       matches x87 53-bit chop precision when computing `CollideP1`/`CollideP2`
       for circle and box shapes (discovered by `TestGoldenReplayE2E` on
       `war05b.map` frames 540, 2142, 2349, and 2433).
    9. **Wall, box, and door collision geometry** (`sub_550280`, `sub_5502F0`,
       `sub_54FEF0`, `sub_550380`, `sub_5504B0`, `sub_54A990`, `sub_54AD50`,
       `sub_550F80`, `sub_5488B0`, `sub_57C790`, `sub_550580`, `sub_550760`,
       `sub_550A10`): match x87 53-bit chop precision and exact `.rdata` float32
       constants (`0x3d321643`, `0x3f350481`, `0x3f3504f3`, `0x41b80000`,
       `0x3c23d70a`), fixing up to 17-ULP circle-box and 2-ULP box-wall/circle-wall
       divergences.
    10. **Player movement force & speed update** (`unitUpdatePlayerImplA`
        `0x4F8460`, `updateUnitsCCC` `0x51B48C`): match x87 53-bit chop
        `Cursor - PosVec` 100px walk/run threshold, `ForceVec += Dir2.Vec() * SpeedCur`,
        and `(SpeedBonus + SpeedBase) * (5.0 - Field541) * float32(0.2)` (previously
        1 ULP off on ~half of all non-cardinal movement ticks).
    11. **Armor rating, item wear, shock multiplier, weapon damage & melee geometry**
        (`nox_xxx_recalculateArmorVal_53E300`, `nox_xxx_playerDamageItems_4E2180`,
        `sub_4E2220`, `nox_xxx_calcBoltDamage_4EF1E0`, `sub_5386A0`, `sub_4E6CE0`):
        match x87 53-bit chop and exact `.rdata` slope constants (fixing 2-ULP
        armor rating divergence on multi-piece armor that caused 1-HP damage error).
    12. **Ability cooldown persistence** (`(*serverAbilities).SetCooldown`,
        `0x4FBEA0`): allocates the per-unit ability record via `GetFor` instead of
        silently dropping cooldowns written before the unit's first ability cast
        (discovered by `TestGoldenGeneratedE2E/ability-consequences`).
* **End-to-end replay verification (`TestGoldenReplayE2E`, `TestGoldenGeneratedE2E`)**:
  * Runs each trusted completed recording (and an isolated deterministic generated
    session in `TestGoldenGeneratedE2E`) once through the headless OpenNox
    client/server with passive trace hooks (`replay_trace.go`, inactive during
    normal play), verifying unchanged checkpoint digests, music output, and
    exact dispatch order/slot/byte-range/pause-boundary equivalence against
    `timeline.Decode`.
  * Projects every timeline `MSG_MOUSE` and `MSG_CODE37` packet using
    validated packet boundaries (preserving mouse updates following
    `MSG_TRY_ABILITY` and `MSG_TRY_DEQUIP`, with asset-free regression tests in
    `TestGoldenProjectionPreservesMouseAfterCommands` and
    `TestGoldenReplayDispatchNegative`).
  * Verifies all distinct `MSG_PLAYER_INPUT` payloads against `0x51AAA0`, all
    real decision-point `(cursor - playerPos)` facing vectors against `0x509ED0`,
    real recorded inventory/equipment packets (`MSG_TRY_EQUIP`, `MSG_TRY_DEQUIP`,
    `MSG_REPORT_SECONDARY_WEAPON`, `MSG_TRY_GET`, `MSG_TRY_DROP`) against
    `0x53A420`/`0x53A140`/`0x53E650`/`0x53E430`/`0x53AB90`/`0x4F3070`/`0x4ED0C0`
    with real weapon/armor tables (`0x58F128`/`0x58F820`) and modifier definitions,
    and real `MSG_TRY_ABILITY` requests against `0x4FBB70` in bounded chunks.
  * Executes continuous carried-state movement intervals against `Game.exe`
    (`0x51AAA0`, `0x4FA020`, `0x5486D0`, 5× `0x5118A0(0.2)`, 5× `0x548B60`,
    `0x509ED0`) with real solid map walls (`Wall.Dir0`/`Flags4` written via
    `cmdWriteReg`) and cross-checks every tick bit-for-bit against the live E2E
    playback trace.
  * **Note on historical OpenNox recordings**: recordings created by OpenNox
    before the x87 physics fixes above contain checkpoint digests computed under
    the old unchopped float32 formulas and will diverge at the first fixed
    diagonal-movement or wall-collision tick; re-recording on the fixed engine
    produces matching checkpoints bit-for-bit aligned with `Game.exe`.
  * **Harness-supplied phases (explicitly documented)**: `unitUpdatePlayerImplA`
    movement force (`SinCosDir(dir2) * speed` and walk/run 100px check),
    `unitUpdatePlayerImplB` control-to-state/direction dispatch, and
    `updateUnitsCCC` pending-position commit (`PrevPos=PosVec`, `PosVec=NewPos`,
    `ForceVec=0`, `Direction1=Direction2`, `SpeedCur` reset). Intervals close
    cleanly on combat, abilities, buffs, vertical motion, entity collisions,
    script/cutscene `FlagNoUpdate` locks, or non-movement packets, with every
    break reason counted in the summary.
* **Justified normalizations**:
  * Process-local function/descriptor pointers in `server.Object` (`+688..+764`
    via `callbackMask`) and heap-allocated pool pointers (`SaveRet`/`RegArg`
    comparing logical fields like `NetCode`, `ID`, flags, and list order).
  * Unused `AIStackItem.Args[1..3]` on pushed AI stack slots: `Game.exe`
    `0x50a30f` sets `Action` and `Field5 = 0` without zeroing unused `Args`,
    whereas OpenNox zeroes unused `Args` on push; all active stack fields
    (`AIStackInd`, `Action`, active `Args`, `Field5`) are compared bit-for-bit.
  * `MSG_DIALOG` (`0x548DE0`): `Game.exe` constructs the 135-byte packet on an
    uninitialized stack buffer (`sub $0x8c, %esp`) and uses `strcpy`, leaving
    uninitialized stack bytes past the NUL terminators of `Text` and `Portrait`;
    the speaker UTF-16 slot (`+34..+96`) also reflects unloaded `strman`
    fallbacks (`"**MISSING**"` vs `"MISSING: ..."`). All active header,
    opcode, text+NUL, sound, portrait+NUL, and flag bytes are compared bit-for-bit.
* **Current limitations**:
  * Full-world tick simulation of an entire `.map` inside `Game.exe` is not
    executed because Win32 file I/O (`CreateFileA`/`ReadFile`), `thing.bin`
    loading, DirectSound/DirectDraw, and networking imports remain unemulated.
    Recording-driven world checkpoints (`TestGoldenRecordings/*/playback`) are
    labeled `recorded-digest` and earn no original gameplay coverage; original
    coverage comes from `original-sequence` and `original-routine` executions
    against `Game.exe`.
  * All P0, P1, and P2 manifest scenarios are now `Required: true` with
    populated `Modes` metadata and verified pairwise across warrior, wizard,
    conjurer, campaign, quest, new/restored, and short/long fixtures. Recording-
    driven observations depend on whichever completed `*.rep` files exist in
    `$NOX_DATA/recordings` and are reported separately from scripted fixtures.
