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
