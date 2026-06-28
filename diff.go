package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
)

// CaseResult is one scored case from an evaluation run.
type CaseResult struct {
	Case  string  `json:"case"`
	Score float64 `json:"score"`
}

// Run is a named set of scored cases, normally one exported eval pass.
type Run struct {
	Name  string       `json:"name"`
	Cases []CaseResult `json:"cases"`
}

// LoadRun reads a run from a JSON file and validates its case names.
func LoadRun(path string) (Run, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Run{}, fmt.Errorf("read %s: %w", path, err)
	}
	var run Run
	if err := json.Unmarshal(data, &run); err != nil {
		return Run{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(run.Cases) == 0 {
		return Run{}, fmt.Errorf("%s: no cases", path)
	}
	seen := make(map[string]struct{}, len(run.Cases))
	for i, c := range run.Cases {
		if c.Case == "" {
			return Run{}, fmt.Errorf("%s: case %d has no name", path, i)
		}
		if _, dup := seen[c.Case]; dup {
			return Run{}, fmt.Errorf("%s: duplicate case %q", path, c.Case)
		}
		seen[c.Case] = struct{}{}
	}
	if run.Name == "" {
		run.Name = path
	}
	return run, nil
}

// Delta is the score movement of a single case between two runs.
type Delta struct {
	Case   string  `json:"case"`
	Base   float64 `json:"base"`
	Next   float64 `json:"next"`
	Change float64 `json:"change"`
}

// Report is the full comparison of a base run against a newer run.
type Report struct {
	Base         string  `json:"base"`
	Next         string  `json:"next"`
	Threshold    float64 `json:"threshold"`
	Regressions  []Delta `json:"regressions"`
	Improvements []Delta `json:"improvements"`
	Added        []Delta `json:"added"`
	Removed      []Delta `json:"removed"`
	Unchanged    int     `json:"unchanged"`
}

// HasRegressions reports whether any case dropped past the threshold.
func (r Report) HasRegressions() bool { return len(r.Regressions) > 0 }

// Compare pairs cases by name and classifies each score movement.
func Compare(base, next Run, threshold float64) Report {
	if threshold < 0 {
		threshold = 0
	}
	rep := Report{Base: base.Name, Next: next.Name, Threshold: threshold}
	before := make(map[string]float64, len(base.Cases))
	for _, c := range base.Cases {
		before[c.Case] = c.Score
	}
	after := make(map[string]struct{}, len(next.Cases))
	for _, c := range next.Cases {
		after[c.Case] = struct{}{}
		old, ok := before[c.Case]
		if !ok {
			rep.Added = append(rep.Added, Delta{Case: c.Case, Next: c.Score})
			continue
		}
		d := Delta{Case: c.Case, Base: old, Next: c.Score, Change: round(c.Score - old)}
		switch {
		case d.Change < 0 && -d.Change >= threshold:
			rep.Regressions = append(rep.Regressions, d)
		case d.Change > 0 && d.Change >= threshold:
			rep.Improvements = append(rep.Improvements, d)
		default:
			rep.Unchanged++
		}
	}
	for _, c := range base.Cases {
		if _, ok := after[c.Case]; !ok {
			rep.Removed = append(rep.Removed, Delta{Case: c.Case, Base: c.Score})
		}
	}
	sortDeltas(rep.Regressions)
	sortDeltas(rep.Improvements)
	sortDeltas(rep.Added)
	sortDeltas(rep.Removed)
	return rep
}

func sortDeltas(deltas []Delta) {
	sort.Slice(deltas, func(i, j int) bool { return deltas[i].Case < deltas[j].Case })
}

func round(v float64) float64 { return math.Round(v*10000) / 10000 }
