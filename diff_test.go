package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRun(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestCompareClassifiesMovements(t *testing.T) {
	base := Run{Name: "base", Cases: []CaseResult{
		{Case: "csv-quote", Score: 0.91},
		{Case: "csv-escape", Score: 0.80},
		{Case: "csv-bom", Score: 0.70},
	}}
	next := Run{Name: "next", Cases: []CaseResult{
		{Case: "csv-quote", Score: 0.88},
		{Case: "csv-escape", Score: 0.86},
		{Case: "csv-bom", Score: 0.69},
		{Case: "csv-crlf", Score: 0.75},
	}}
	rep := Compare(base, next, 0.02)
	if len(rep.Regressions) != 1 || rep.Regressions[0].Case != "csv-quote" {
		t.Fatalf("regressions = %+v", rep.Regressions)
	}
	if len(rep.Improvements) != 1 || rep.Improvements[0].Case != "csv-escape" {
		t.Fatalf("improvements = %+v", rep.Improvements)
	}
	if rep.Unchanged != 1 || len(rep.Added) != 1 {
		t.Fatalf("unchanged = %d, added = %+v", rep.Unchanged, rep.Added)
	}
}

func TestCompareReportsRemovedCases(t *testing.T) {
	base := Run{Name: "base", Cases: []CaseResult{{Case: "csv-bom", Score: 0.70}}}
	next := Run{Name: "next", Cases: []CaseResult{{Case: "csv-quote", Score: 0.70}}}
	rep := Compare(base, next, 0.02)
	if len(rep.Removed) != 1 || rep.Removed[0].Case != "csv-bom" {
		t.Fatalf("removed = %+v", rep.Removed)
	}
	if rep.HasRegressions() {
		t.Fatal("added and removed cases must not count as regressions")
	}
}

func TestLoadRunRejectsDuplicateCases(t *testing.T) {
	dir := t.TempDir()
	path := writeRun(t, dir, "dup.json", `{"name":"dup","cases":[{"case":"a","score":1},{"case":"a","score":2}]}`)
	if _, err := LoadRun(path); err == nil {
		t.Fatal("expected duplicate case error")
	}
}

func TestRunExitsOnRegression(t *testing.T) {
	dir := t.TempDir()
	base := writeRun(t, dir, "base.json", `{"name":"base","cases":[{"case":"csv-quote","score":0.9}]}`)
	next := writeRun(t, dir, "next.json", `{"name":"next","cases":[{"case":"csv-quote","score":0.5}]}`)
	var out, errOut bytes.Buffer
	if code := run([]string{base, next}, &out, &errOut); code != 1 {
		t.Fatalf("exit = %d, stderr = %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "regressed (1)") {
		t.Fatalf("output = %s", out.String())
	}
}

func TestParseArgsRejectsSingleFile(t *testing.T) {
	if _, err := parseArgs([]string{"base.json"}); err == nil {
		t.Fatal("expected an argument error")
	}
}
