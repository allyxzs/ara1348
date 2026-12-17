package main

import (
	"strings"
	"testing"
)

func TestHubScore(t *testing.T) {
	if got := hubScore(0, 1); got != 8 {
		t.Fatalf("hubScore(0,1)=%v want 8", got)
	}
	if got := hubScore(10, 10); got != 100 {
		t.Fatalf("hubScore cap=%v want 100", got)
	}
}

func TestExploreGraph(t *testing.T) {
	r, err := Explore([]Credit{
		{Person: "Ana", Production: "P1", Role: "Lead", Year: 2015},
		{Person: "Bruno", Production: "P1", Role: "Support", Year: 2015},
		{Person: "Bruno", Production: "P2", Role: "Lead", Year: 2018},
		{Person: "Caio", Production: "P2", Role: "Support", Year: 2018},
		{Person: "Solo", Production: "P3", Role: "Narrator", Year: 2020},
	}, "Ana", "Caio")
	if err != nil {
		t.Fatal(err)
	}
	if r.Summary.Count != 4 || r.Summary.Productions != 3 {
		t.Fatalf("count/productions: %+v", r.Summary)
	}
	if r.Summary.Connections != 2 || r.Summary.Isolated != 1 {
		t.Fatalf("connections/isolated: %+v", r.Summary)
	}
	if !r.Summary.PathFound || strings.Join(r.Summary.Path, ",") != "Ana,Bruno,Caio" {
		t.Fatalf("path: %v", r.Summary.Path)
	}
	if r.Items[0].Title != "Bruno" || r.Items[0].Label != "hub" {
		t.Fatalf("hub: %+v", r.Items[0])
	}
}

func TestNoPathIsHonest(t *testing.T) {
	r := Demo()
	if r.Summary.PathFound {
		t.Fatalf("Fabio Reis is isolated in the demo, path must not be found: %v", r.Summary.Path)
	}
	if r.Summary.PathRequestedFrom != "Fabio Reis" {
		t.Fatalf("path request not recorded: %+v", r.Summary)
	}
}

func TestValidation(t *testing.T) {
	if _, err := Explore(nil, "", ""); err == nil {
		t.Fatal("empty credits must fail")
	}
	dup := Credit{Person: "Ana", Production: "P1", Role: "Lead", Year: 2015}
	if _, err := Explore([]Credit{dup, dup}, "", ""); err == nil {
		t.Fatal("duplicate credit must fail")
	}
	if _, err := Explore([]Credit{{Person: "Ana", Production: "P1", Role: "Lead", Year: 1400}}, "", ""); err == nil {
		t.Fatal("year out of range must fail")
	}
	if _, err := Explore([]Credit{{Person: "", Production: "P1", Role: "Lead", Year: 2015}}, "", ""); err == nil {
		t.Fatal("missing person must fail")
	}
}

func TestDemoDeterministic(t *testing.T) {
	a, b := Demo(), Demo()
	if a.Summary.TopTitle != b.Summary.TopTitle || a.Summary.MeanScore != b.Summary.MeanScore ||
		len(a.Items) != len(b.Items) || a.Items[0] != b.Items[0] {
		t.Fatal("demo not deterministic")
	}
	if a.Summary.Count != 6 || a.ReferenceDate != "2026-12-17" {
		t.Fatalf("demo summary: %+v", a.Summary)
	}
	if len(a.Partnerships) == 0 || a.Summary.StrongestShared < 2 {
		t.Fatalf("expected a repeated partnership: %+v", a.Partnerships)
	}
}

func TestChartDeterministic(t *testing.T) {
	svg := ChartSVG()
	if svg != ChartSVG() || !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "Theatre Explorer") {
		t.Fatal("chart must be deterministic SVG")
	}
}

func TestParseExploreShapes(t *testing.T) {
	wrapped, err := parseExplore([]byte(`{"from":"Ana","to":"Bruno","credits":[
		{"person":"Ana","production":"P1","role":"Lead","year":2015},
		{"person":"Bruno","production":"P1","role":"Support","year":2015}]}`))
	if err != nil || !wrapped.Summary.PathFound {
		t.Fatalf("wrapped: %v %+v", err, wrapped.Summary)
	}
	bare, err := parseExplore([]byte(`[{"person":"Ana","production":"P1","role":"Lead","year":2015}]`))
	if err != nil || bare.Summary.Count != 1 {
		t.Fatalf("bare: %v %+v", err, bare.Summary)
	}
	if _, err := parseExplore([]byte(`{nope`)); err == nil {
		t.Fatal("invalid JSON must fail")
	}
}
