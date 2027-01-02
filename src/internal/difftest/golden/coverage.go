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
	Source      string   // scripted or recording
	Required    bool     // part of the current milestone
	Blocked     string   // first missing dependency, if not yet comparable
}

// Comparison scopes, from strongest to weakest evidence.
const (
	ScopeSequence  = "original-sequence" // Game.exe carries its own state across steps
	ScopeRoutine   = "original-routine"  // pre-call state supplied by the fixture
	ScopeProjected = "projected-packets" // projected replay stream against the replay driver
	ScopeDigest    = "recorded-digest"   // OpenNox against its own recording; no original coverage
)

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

// Observation is what one executed comparison established.
type Observation struct {
	Scenario    string
	Test        string
	Scope       string
	Source      string
	Transitions []string // transitions asserted to have occurred
	Cases       int      // unique cases, not repeated ticks
	Result      Result
}

var observed struct {
	sync.Mutex
	list []Observation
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

// Coverage aggregates observations against the manifest.
type Coverage struct {
	Scenario   Scenario
	Planned    int
	Reached    map[string]bool
	Compared   int // comparisons with at least one call or read
	Matched    int // comparisons without any difference
	Known      int // comparisons fully explained by known divergences
	Failed     int
	Cases      int
	Statuses   map[string]int
	Tests      []string
	FirstIssue string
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
		c := &Coverage{Scenario: s, Planned: len(s.Transitions), Reached: map[string]bool{}, Statuses: map[string]int{}}
		byID[s.ID] = c
		out = append(out, c)
	}
	for _, o := range obs {
		c := byID[o.Scenario]
		if c == nil {
			return nil, fmt.Errorf("test %s observed unknown scenario %q", o.Test, o.Scenario)
		}
		c.Statuses[o.Result.Status]++
		c.Tests = append(c.Tests, o.Test)
		c.Cases += o.Cases
		if o.Result.Calls+o.Result.Reads > 0 {
			c.Compared++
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
		if o.Result.Status == "match" || o.Result.Status == "known" {
			for _, tr := range o.Transitions {
				if !contains(c.Scenario.Transitions, tr) {
					return nil, fmt.Errorf("test %s reached undeclared transition %q of %s", o.Test, tr, o.Scenario)
				}
				c.Reached[tr] = true
			}
		}
	}
	res := make([]Coverage, len(out))
	for i, c := range out {
		res[i] = *c
	}
	return res, nil
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// FormatCoverage renders a compact table per area.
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
		case c.Compared > 0 && c.Known > 0:
			state = "compared, known divergence"
		case c.Compared > 0:
			state = "matched"
		}
		miss := ""
		if m := c.Missing(); len(m) > 0 && c.Compared > 0 {
			miss = " missing=" + strings.Join(m, ",")
		}
		fmt.Fprintf(&b, "  %-3s %-28s %-17s %-9s transitions %d/%d, comparisons %d (match %d, known %d, fail %d), cases %d%s; %s\n",
			c.Scenario.Priority, c.Scenario.ID, c.Scenario.Scope, c.Scenario.Source, len(c.Reached), c.Planned, c.Compared, c.Matched, c.Known, c.Failed, c.Cases, miss, state)
	}
	return b.String()
}
