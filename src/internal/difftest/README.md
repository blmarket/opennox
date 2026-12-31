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
