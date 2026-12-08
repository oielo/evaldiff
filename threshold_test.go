package main

import "testing"

func TestThresholdZeroFlagsAnyDrop(t *testing.T) {
	base := Run{Name: "base", Cases: []CaseResult{{Case: "csv-quote", Score: 0.5000}}}
	next := Run{Name: "next", Cases: []CaseResult{{Case: "csv-quote", Score: 0.4999}}}
	if !Compare(base, next, 0).HasRegressions() {
		t.Fatal("a zero threshold should flag any negative movement")
	}
}

func TestThresholdBoundaryIsInclusive(t *testing.T) {
	base := Run{Name: "base", Cases: []CaseResult{{Case: "csv-escape", Score: 0.80}}}
	next := Run{Name: "next", Cases: []CaseResult{{Case: "csv-escape", Score: 0.78}}}
	if !Compare(base, next, 0.02).HasRegressions() {
		t.Fatal("a drop equal to the threshold should regress")
	}
	if Compare(base, next, 0.03).HasRegressions() {
		t.Fatal("a drop under the threshold should not regress")
	}
}
