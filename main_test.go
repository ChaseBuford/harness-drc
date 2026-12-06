package main

import "testing"

func TestGoodHarnessPasses(t *testing.T) {
	h := Harness{Name: "good", Wires: []Wire{
		{ID: "W1", Gauge: 20, Length: 36, From: "J1", To: "J2"},
	}}
	if v := checkHarness(h); len(v) != 0 {
		t.Errorf("expected no violations, got %v", v)
	}
}

func TestBadGaugeFails(t *testing.T) {
	h := Harness{Name: "bad", Wires: []Wire{
		{ID: "W1", Gauge: 13, Length: 36, From: "J1", To: "J2"},
	}}
	v := checkHarness(h)
	if len(v) != 1 || v[0].Rule != "GAUGE" {
		t.Errorf("expected one GAUGE violation, got %v", v)
	}
}

func TestDuplicateIDFails(t *testing.T) {
	h := Harness{Name: "dup", Wires: []Wire{
		{ID: "W1", Gauge: 20, Length: 36, From: "J1", To: "J2"},
		{ID: "W1", Gauge: 20, Length: 12, From: "J2", To: "J3"},
	}}
	v := checkHarness(h)
	if len(v) != 1 || v[0].Rule != "UNIQUE_ID" {
		t.Errorf("expected one UNIQUE_ID violation, got %v", v)
	}
}
