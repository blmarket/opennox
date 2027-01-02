//go:build linux && 386

package golden

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"
)

// Scenario is one entry of the versioned coverage manifest. The manifest
// names what must be compared; observed coverage comes only from running
// the tests. No generated state is stored.
type Scenario struct {
	ID          string   // area.name
	Priority    string   // P0, P1, P2
	Area        string   // Movement, Inventory, ...
	Transitions []string // transitions the scenario must reach
	Modes       []string // supported modes, e.g. campaign, quest, warrior
	Scope       string   // expected comparison scope, see the Scope constants
	Source      string   // scripted, recording, recorded-e2e, or generated-e2e
	Required    bool     // part of the current milestone
	Blocked     string   // first missing dependency, if not yet comparable
}

// Comparison scopes, from strongest to weakest evidence. Overlapping scopes
// are tracked separately and never summed to compute a percentage.
const (
	ScopeWorldTick = "original-world-tick" // Game.exe independently schedules updates, owns world state, consumes same external inputs
	ScopeSequence  = "original-sequence"   // Game.exe carries its own state across steps (independent subsystem sequence)
	ScopeRoutine   = "original-routine"    // pre-call state or a dependency supplied by the fixture or OpenNox
	ScopeProjected = "projected-packets"   // projected replay stream against the x86 replay driver
	ScopeDigest    = "recorded-digest"     // OpenNox against its own recording; no original coverage
)

// Evidence sources, tracked separately so scripted and generated sessions
// never earn recorded E2E credit.
const (
	SourceRecordedE2E  = "recorded-e2e"  // trusted user recording replayed end-to-end
	SourceGeneratedE2E = "generated-e2e" // deterministic generated session replayed end-to-end
	SourceRecording    = "recording"     // extracted from a recording, run outside full E2E
	SourceScripted     = "scripted"      // scripted fixture
)

// ScopeOrder orders scopes from strongest to weakest for reporting.
var ScopeOrder = []string{
	ScopeWorldTick,
	ScopeSequence,
	ScopeRoutine,
	ScopeProjected,
	ScopeDigest,
}

//go:embed testdata/scenarios/*.json
var scenarioFS embed.FS

// ManifestVersion changes whenever the manifest format changes.
const ManifestVersion = 1

// Scenarios loads the manifest from every testdata/scenarios/*.json file.
func Scenarios() ([]Scenario, error) {
	var out []Scenario
	err := fs.WalkDir(scenarioFS, "testdata/scenarios", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := scenarioFS.ReadFile(path)
		if err != nil {
			return err
		}
		var f struct {
			Version   int
			Scenarios []Scenario
		}
		if err := json.Unmarshal(data, &f); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if f.Version != ManifestVersion {
			return fmt.Errorf("%s: manifest version %d, want %d", path, f.Version, ManifestVersion)
		}
		out = append(out, f.Scenarios...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, s := range out {
		if seen[s.ID] {
			return nil, fmt.Errorf("duplicate scenario %s", s.ID)
		}
		seen[s.ID] = true
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Observation is what one executed comparison established, with full
// provenance down to fixture, map generation, frame, batch, event, packet,
// slot, phase, entity, substep and call ordinal.
type Observation struct {
	Scenario     string
	Test         string
	Fixture      string   // recording filename or scripted fixture name
	Scope        string   // actual comparison scope exercised
	Source       string   // actual source (recorded-e2e, generated-e2e, recording, scripted)
	MapGen       int      // map/load generation
	Checkpoint   int      // checkpoint ordinal
	Frame        uint32   // original simulation frame (repeated paused batches share a frame)
	Batch        int      // input batch ordinal
	EventIndex   int      // timeline entry index
	PacketIndex  int      // packet index within OpMsg (-1 if not applicable)
	Slot         int      // player slot (-1 if not applicable)
	Phase        string   // execution phase (dispatch, control, collide, commit, checkpoint, end, eof)
	Entity       string   // logical entity identity (e.g. mapGen:netCode:lifeGen)
	Substep      int      // integration substep (-1 if not applicable)
	CallOrdinal  int      // call ordinal within phase/step (-1 if not applicable)
	Transitions  []string // transitions asserted (precondition + outcome on both sides)
	Rejections   []string // rejected transitions observed separately
	Dependencies []string // harness/OpenNox-supplied dependencies; non-empty caps scope at ScopeRoutine
	Cases        int      // unique cases, not repeated ticks
	Result       Result
}

var observed struct {
	sync.Mutex
	list    []Observation
	opcodes []SessionOpcodeReport
}

// Observe records an executed comparison for the coverage summary.
func Observe(o Observation) {
	observed.Lock()
	defer observed.Unlock()
	observed.list = append(observed.list, o)
}

// Observations returns every comparison recorded in this process.
func Observations() []Observation {
	observed.Lock()
	defer observed.Unlock()
	return append([]Observation(nil), observed.list...)
}

// ObserveOpcodes records a per-fixture opcode accounting report.
func ObserveOpcodes(r SessionOpcodeReport) {
	observed.Lock()
	defer observed.Unlock()
	observed.opcodes = append(observed.opcodes, r)
}

// OpcodeReports returns all recorded per-fixture opcode reports in this process.
func OpcodeReports() []SessionOpcodeReport {
	observed.Lock()
	defer observed.Unlock()
	return append([]SessionOpcodeReport(nil), observed.opcodes...)
}

// Coverage aggregates observations against the manifest.
type Coverage struct {
	Scenario          Scenario
	Planned           int
	Reached           map[string]bool
	TransitionScopes  map[string]map[string]int
	TransitionSources map[string]map[string]int
	Rejections        map[string]int
	ByScope           map[string]int
	BySource          map[string]int
	Fixtures          map[string]bool
	Dependencies      map[string]int
	Compared          int // comparisons with at least one call or read
	Matched           int // comparisons without any difference
	Known             int // comparisons fully explained by known divergences
	MissingFixtures   int // explicit missing-fixture reports
	MissingDetail     string
	Failed            int
	Cases             int
	Statuses          map[string]int
	Tests             []string
	FirstIssue        string
}

// Missing lists required transitions that no comparison reached.
func (c Coverage) Missing() []string {
	var out []string
	for _, tr := range c.Scenario.Transitions {
		if !c.Reached[tr] {
			out = append(out, tr)
		}
	}
	return out
}

// Summarize joins the manifest with observations.
func Summarize(scen []Scenario, obs []Observation) ([]Coverage, error) {
	byID := map[string]*Coverage{}
	var out []*Coverage
	for _, s := range scen {
		c := &Coverage{
			Scenario:          s,
			Planned:           len(s.Transitions),
			Reached:           map[string]bool{},
			TransitionScopes:  map[string]map[string]int{},
			TransitionSources: map[string]map[string]int{},
			Rejections:        map[string]int{},
			ByScope:           map[string]int{},
			BySource:          map[string]int{},
			Fixtures:          map[string]bool{},
			Dependencies:      map[string]int{},
			Statuses:          map[string]int{},
		}
		byID[s.ID] = c
		out = append(out, c)
	}
	for _, o := range obs {
		c := byID[o.Scenario]
		if c == nil {
			return nil, fmt.Errorf("test %s observed unknown scenario %q", o.Test, o.Scenario)
		}
		scope := o.Scope
		if scope == "" {
			scope = c.Scenario.Scope
		}
		source := o.Source
		if source == "" {
			source = c.Scenario.Source
		}
		// Honest scope attribution: if OpenNox or the harness supplied a
		// gameplay decision or refreshed pre-state, the observation cannot
		// claim independent sequence or world-tick scope.
		if len(o.Dependencies) > 0 && (scope == ScopeSequence || scope == ScopeWorldTick) {
			return nil, fmt.Errorf("test %s claimed %s for %s while recording supplied dependencies %v", o.Test, scope, o.Scenario, o.Dependencies)
		}
		c.Statuses[o.Result.Status]++
		c.Tests = append(c.Tests, o.Test)
		if o.Fixture != "" {
			c.Fixtures[o.Fixture] = true
		}
		for _, dep := range o.Dependencies {
			c.Dependencies[dep]++
		}
		for _, rej := range o.Rejections {
			c.Rejections[rej]++
		}
		if o.Result.Status == "missing" {
			c.MissingFixtures++
			if c.MissingDetail == "" {
				c.MissingDetail = o.Result.Detail
			}
			continue
		}
		c.Cases += o.Cases
		if o.Result.Calls+o.Result.Reads > 0 {
			c.Compared++
			c.ByScope[scope]++
			c.BySource[source]++
		}
		switch o.Result.Status {
		case "match":
			c.Matched++
		case "known":
			c.Known++
		default:
			c.Failed++
			if c.FirstIssue == "" {
				c.FirstIssue = o.Result.Status + ": " + o.Result.Detail
			}
		}
		if (o.Result.Status == "match" || o.Result.Status == "known") && o.Result.Calls+o.Result.Reads > 0 {
			for _, tr := range o.Transitions {
				if !contains(c.Scenario.Transitions, tr) {
					return nil, fmt.Errorf("test %s reached undeclared transition %q of %s", o.Test, tr, o.Scenario)
				}
				c.Reached[tr] = true
				if c.TransitionScopes[tr] == nil {
					c.TransitionScopes[tr] = map[string]int{}
				}
				c.TransitionScopes[tr][scope]++
				if c.TransitionSources[tr] == nil {
					c.TransitionSources[tr] = map[string]int{}
				}
				c.TransitionSources[tr][source]++
			}
		}
	}
	res := make([]Coverage, len(out))
	for i, c := range out {
		res[i] = *c
	}
	return res, nil
}

// ValidateRequired checks every required, unblocked scenario for failures,
// zero comparisons, and unreached transitions. Even when observations are
// completely empty, required supported scenarios produce errors.
func ValidateRequired(cov []Coverage, hasRecordings bool) []string {
	var errs []string
	for _, c := range cov {
		if c.Failed > 0 {
			errs = append(errs, fmt.Sprintf("%s: %s", c.Scenario.ID, c.FirstIssue))
		}
		if !c.Scenario.Required || c.Scenario.Blocked != "" {
			continue
		}
		if !hasRecordings && (c.Scenario.Source == SourceRecording || c.Scenario.Source == SourceRecordedE2E) {
			continue
		}
		if c.Compared == 0 {
			errs = append(errs, fmt.Sprintf("required scenario %s (%s/%s): zero comparisons", c.Scenario.ID, c.Scenario.Scope, c.Scenario.Source))
		} else if m := c.Missing(); len(m) > 0 {
			errs = append(errs, fmt.Sprintf("required scenario %s (%s/%s): transitions not reached: %v", c.Scenario.ID, c.Scenario.Scope, c.Scenario.Source, m))
		}
	}
	return errs
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// FormatCoverage renders a compact table per area, keeping scopes, sources,
// rejections, dependencies and missing fixtures explicit.
func FormatCoverage(cov []Coverage) string {
	var b strings.Builder
	area := ""
	for _, c := range cov {
		if c.Scenario.Area != area {
			area = c.Scenario.Area
			fmt.Fprintf(&b, "%s:\n", area)
		}
		state := "not run"
		switch {
		case c.Scenario.Blocked != "" && c.Compared == 0:
			state = "blocked: " + c.Scenario.Blocked
		case c.Failed > 0:
			state = "FAILING: " + c.FirstIssue
		case c.Compared == 0 && c.MissingFixtures > 0:
			state = "missing fixture: " + c.MissingDetail
		case c.Compared > 0 && c.Known > 0:
			state = "compared, known divergence"
		case c.Compared > 0:
			state = "matched"
		}
		var extras []string
		if m := c.Missing(); len(m) > 0 && c.Compared > 0 {
			extras = append(extras, "missing="+strings.Join(m, ","))
		}
		if len(c.Rejections) > 0 {
			extras = append(extras, "rejections="+formatCountMap(c.Rejections))
		}
		if len(c.Dependencies) > 0 {
			extras = append(extras, "deps="+formatCountMap(c.Dependencies))
		}
		if len(c.ByScope) > 1 {
			extras = append(extras, "scopes="+formatCountMap(c.ByScope))
		}
		if len(c.BySource) > 1 {
			extras = append(extras, "sources="+formatCountMap(c.BySource))
		}
		extra := ""
		if len(extras) > 0 {
			extra = " " + strings.Join(extras, " ")
		}
		fmt.Fprintf(&b, "  %-3s %-28s %-19s %-13s transitions %d/%d, comparisons %d (match %d, known %d, fail %d), cases %d%s; %s\n",
			c.Scenario.Priority, c.Scenario.ID, c.Scenario.Scope, c.Scenario.Source, len(c.Reached), c.Planned, c.Compared, c.Matched, c.Known, c.Failed, c.Cases, extra, state)
	}
	return b.String()
}

func formatCountMap(m map[string]int) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s:%d", k, m[k]))
	}
	return strings.Join(parts, ",")
}

// OpcodeScopeStats counts distinct packet occurrences evaluated at a single
// comparison scope. Multiple assertions on the same packet within one scope
// are deduplicated.
type OpcodeScopeStats struct {
	Compared    int
	Matched     int
	Failed      int
	Unsupported int
}

// OpcodeRow summarizes all recorded, decoded, dispatched and per-scope
// comparison counts for one opcode in a fixture.
type OpcodeRow struct {
	Opcode         string
	Protocol       bool // true for protocol/ack events kept outside gameplay totals
	Recorded       int
	Decoded        int
	Dispatched     int
	UniquePayloads int
	ByScope        map[string]OpcodeScopeStats
}

// SessionOpcodeReport is a finalized per-fixture opcode and control accounting
// report. Overlapping scopes are never summed.
type SessionOpcodeReport struct {
	Fixture          string
	Source           string
	Gameplay         []OpcodeRow
	Protocol         []OpcodeRow
	UnparsedBytes    int
	UnparsedMessages int
	UnknownOpcodes   int
	BadInputs        int
	Controls         map[string]ControlAccounting
}

// ControlAccounting tracks decoded, dispatched and compared counts for one
// MSG_PLAYER_INPUT control code.
type ControlAccounting struct {
	Decoded    int
	Dispatched int
	ByScope    map[string]OpcodeScopeStats
}

// OpcodeTracker accumulates deduplicated per-opcode and per-control accounting
// for one fixture.
type OpcodeTracker struct {
	fixture          string
	source           string
	rows             map[string]*opcodeAcc
	controls         map[string]*controlAcc
	unparsedBytes    int
	unparsedMessages int
	unknownOpcodes   int
	badInputs        int
}

type opcodeAcc struct {
	opcode   string
	protocol bool
	recorded int
	decoded  int
	dispatch int
	payloads map[string]struct{}
	perScope map[string]map[string]string // scope -> packetKey -> status ("match", "fail", "unsupported")
}

type controlAcc struct {
	decoded  int
	dispatch int
	perScope map[string]map[string]string // scope -> ctrlKey -> status
}

// NewOpcodeTracker initializes per-fixture opcode accounting.
func NewOpcodeTracker(fixture, source string) *OpcodeTracker {
	return &OpcodeTracker{
		fixture:  fixture,
		source:   source,
		rows:     map[string]*opcodeAcc{},
		controls: map[string]*controlAcc{},
	}
}

func (tr *OpcodeTracker) row(opcode string, protocol bool) *opcodeAcc {
	r := tr.rows[opcode]
	if r == nil {
		r = &opcodeAcc{
			opcode:   opcode,
			protocol: protocol,
			payloads: map[string]struct{}{},
			perScope: map[string]map[string]string{},
		}
		tr.rows[opcode] = r
	}
	return r
}

// AddRecordedDecoded records one decoded packet occurrence and its raw payload.
func (tr *OpcodeTracker) AddRecordedDecoded(opcode string, protocol bool, payload []byte) {
	r := tr.row(opcode, protocol)
	r.recorded++
	r.decoded++
	r.payloads[string(payload)] = struct{}{}
}

// AddDispatched records one packet occurrence dispatched by the real worker.
func (tr *OpcodeTracker) AddDispatched(opcode string, protocol bool) {
	r := tr.row(opcode, protocol)
	r.dispatch++
}

// MarkPacketScope records an assertion outcome for a specific packet key at
// one scope. Multiple assertions on the same packet within one scope count
// once, escalating status: fail > unsupported > match.
func (tr *OpcodeTracker) MarkPacketScope(opcode string, protocol bool, scope, packetKey, status string) {
	r := tr.row(opcode, protocol)
	if r.perScope[scope] == nil {
		r.perScope[scope] = map[string]string{}
	}
	r.perScope[scope][packetKey] = mergeStatus(r.perScope[scope][packetKey], status)
}

// AddControlDecoded records one decoded MSG_PLAYER_INPUT control event.
func (tr *OpcodeTracker) AddControlDecoded(name string) {
	c := tr.ctrl(name)
	c.decoded++
}

// AddControlDispatched records one dispatched MSG_PLAYER_INPUT control event.
func (tr *OpcodeTracker) AddControlDispatched(name string) {
	c := tr.ctrl(name)
	c.dispatch++
}

// MarkControlScope records a deduplicated assertion outcome for a control key at one scope.
func (tr *OpcodeTracker) MarkControlScope(name, scope, ctrlKey, status string) {
	c := tr.ctrl(name)
	if c.perScope[scope] == nil {
		c.perScope[scope] = map[string]string{}
	}
	c.perScope[scope][ctrlKey] = mergeStatus(c.perScope[scope][ctrlKey], status)
}

func (tr *OpcodeTracker) ctrl(name string) *controlAcc {
	c := tr.controls[name]
	if c == nil {
		c = &controlAcc{perScope: map[string]map[string]string{}}
		tr.controls[name] = c
	}
	return c
}

// AddUnparsed records undecodable trailing bytes in a message.
func (tr *OpcodeTracker) AddUnparsed(bytes int) {
	if bytes > 0 {
		tr.unparsedBytes += bytes
		tr.unparsedMessages++
	}
}

// AddUnknownOpcode records an unknown opcode encountered during decode or dispatch.
func (tr *OpcodeTracker) AddUnknownOpcode() { tr.unknownOpcodes++ }

// AddBadInput records a malformed MSG_PLAYER_INPUT packet.
func (tr *OpcodeTracker) AddBadInput() { tr.badInputs++ }

func mergeStatus(prev, next string) string {
	rank := func(s string) int {
		switch s {
		case "fail":
			return 3
		case "unsupported":
			return 2
		case "match":
			return 1
		default:
			return 0
		}
	}
	if rank(next) >= rank(prev) {
		return next
	}
	return prev
}

func summarizeScopeMap(perScope map[string]map[string]string) map[string]OpcodeScopeStats {
	out := make(map[string]OpcodeScopeStats, len(perScope))
	for sc, keys := range perScope {
		var st OpcodeScopeStats
		for _, v := range keys {
			switch v {
			case "match":
				st.Compared++
				st.Matched++
			case "fail":
				st.Compared++
				st.Failed++
			case "unsupported":
				st.Unsupported++
			}
		}
		out[sc] = st
	}
	return out
}

// Report finalizes the tracker into a deterministic, sorted report.
func (tr *OpcodeTracker) Report() SessionOpcodeReport {
	rep := SessionOpcodeReport{
		Fixture:          tr.fixture,
		Source:           tr.source,
		UnparsedBytes:    tr.unparsedBytes,
		UnparsedMessages: tr.unparsedMessages,
		UnknownOpcodes:   tr.unknownOpcodes,
		BadInputs:        tr.badInputs,
		Controls:         make(map[string]ControlAccounting, len(tr.controls)),
	}
	for _, r := range tr.rows {
		row := OpcodeRow{
			Opcode:         r.opcode,
			Protocol:       r.protocol,
			Recorded:       r.recorded,
			Decoded:        r.decoded,
			Dispatched:     r.dispatch,
			UniquePayloads: len(r.payloads),
			ByScope:        summarizeScopeMap(r.perScope),
		}
		if r.protocol {
			rep.Protocol = append(rep.Protocol, row)
		} else {
			rep.Gameplay = append(rep.Gameplay, row)
		}
	}
	sort.Slice(rep.Gameplay, func(i, j int) bool { return rep.Gameplay[i].Opcode < rep.Gameplay[j].Opcode })
	sort.Slice(rep.Protocol, func(i, j int) bool { return rep.Protocol[i].Opcode < rep.Protocol[j].Opcode })
	for name, c := range tr.controls {
		rep.Controls[name] = ControlAccounting{
			Decoded:    c.decoded,
			Dispatched: c.dispatch,
			ByScope:    summarizeScopeMap(c.perScope),
		}
	}
	return rep
}

// FormatOpcodeReport renders per-opcode accounting without adding overlapping scopes.
func FormatOpcodeReport(reports []SessionOpcodeReport) string {
	var b strings.Builder
	for _, rep := range reports {
		fmt.Fprintf(&b, "Opcode accounting [%s] (%s): unparsed=%dB/%dmsg unknown=%d badInputs=%d\n",
			rep.Fixture, rep.Source, rep.UnparsedBytes, rep.UnparsedMessages, rep.UnknownOpcodes, rep.BadInputs)
		writeRows := func(label string, rows []OpcodeRow) {
			if len(rows) == 0 {
				return
			}
			fmt.Fprintf(&b, "  %s:\n", label)
			var totRec, totDec, totDisp int
			for _, r := range rows {
				totRec += r.Recorded
				totDec += r.Decoded
				totDisp += r.Dispatched
				fmt.Fprintf(&b, "    %-28s rec=%-5d dec=%-5d disp=%-5d uniq=%-5d%s\n",
					r.Opcode, r.Recorded, r.Decoded, r.Dispatched, r.UniquePayloads, formatScopeBreakdown(r.ByScope))
			}
			fmt.Fprintf(&b, "    %-28s rec=%-5d dec=%-5d disp=%-5d\n", "TOTAL", totRec, totDec, totDisp)
		}
		writeRows("Gameplay packets", rep.Gameplay)
		writeRows("Protocol events (excluded from gameplay totals)", rep.Protocol)
		if len(rep.Controls) > 0 {
			fmt.Fprintf(&b, "  Controls:\n")
			names := make([]string, 0, len(rep.Controls))
			for k := range rep.Controls {
				names = append(names, k)
			}
			sort.Strings(names)
			for _, name := range names {
				c := rep.Controls[name]
				fmt.Fprintf(&b, "    %-28s dec=%-5d disp=%-5d%s\n", name, c.Decoded, c.Dispatched, formatScopeBreakdown(c.ByScope))
			}
		}
	}
	return b.String()
}

func formatScopeBreakdown(byScope map[string]OpcodeScopeStats) string {
	if len(byScope) == 0 {
		return ""
	}
	var parts []string
	for _, sc := range ScopeOrder {
		st, ok := byScope[sc]
		if !ok {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s[cmp=%d,ok=%d,fail=%d,unsup=%d]", sc, st.Compared, st.Matched, st.Failed, st.Unsupported))
	}
	if len(parts) == 0 {
		return ""
	}
	return " " + strings.Join(parts, " ")
}
