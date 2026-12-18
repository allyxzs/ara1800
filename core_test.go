package main

import (
	"math"
	"testing"
)

func TestDemoBestIsDirect101(t *testing.T) {
	res, err := Plan(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	best := res.Alternatives[0]
	if best.Lines[0] != "101" || best.Transfers != 0 {
		t.Fatalf("best = %+v", best)
	}
	// walk 4 + wait 5 + ride 18 = 27
	if math.Abs(best.TotalMin-27) > 0.001 {
		t.Fatalf("total = %v", best.TotalMin)
	}
}

func TestAlternativesRankedAndIncludeTransfer(t *testing.T) {
	res, _ := Plan(DemoRequest())
	for i := 1; i < len(res.Alternatives); i++ {
		if res.Alternatives[i].TotalMin < res.Alternatives[i-1].TotalMin {
			t.Fatal("not ranked")
		}
	}
	found := false
	for _, alt := range res.Alternatives {
		if alt.Transfers == 1 && alt.Via == "Bairro Alto" {
			found = true
			if math.Abs(alt.Fare-9.0) > 0.001 {
				t.Fatalf("transfer fare = %v", alt.Fare)
			}
		}
	}
	if !found {
		t.Fatal("one-transfer alternative via Bairro Alto missing")
	}
}

func TestReverseDirection(t *testing.T) {
	req := DemoRequest()
	req.Origin, req.Destination = req.Destination, req.Origin
	res, err := Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Alternatives[0].Path[0] != "Universidade" {
		t.Fatalf("path = %v", res.Alternatives[0].Path)
	}
}

func TestErrors(t *testing.T) {
	if _, err := Plan(PlanRequest{Origin: "A", Destination: "A"}); err == nil {
		t.Fatal("same endpoints should fail")
	}
	req := DemoRequest()
	req.Destination = "Nowhere"
	if _, err := Plan(req); err == nil {
		t.Fatal("unreachable destination should fail")
	}
	req = DemoRequest()
	req.Routes[0].HeadwayMin = 0
	if _, err := Plan(req); err == nil {
		t.Fatal("zero headway should fail")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	res, _ := Plan(DemoRequest())
	if GraficoSVG(res) != GraficoSVG(res) {
		t.Fatal("grafico not deterministic")
	}
}
