package main

import (
	"fmt"
	"math"
	"sort"
)

type Stop struct {
	Name        string  `json:"name"`
	MinFromPrev float64 `json:"min_from_prev"`
}

type Route struct {
	Line       string  `json:"line"`
	Name       string  `json:"name"`
	HeadwayMin float64 `json:"headway_min"`
	Fare       float64 `json:"fare"`
	Stops      []Stop  `json:"stops"`
}

type PlanRequest struct {
	Origin      string  `json:"origin"`
	Destination string  `json:"destination"`
	WalkMin     float64 `json:"walk_min"`
	Routes      []Route `json:"routes"`
}

type Alternative struct {
	Lines     []string `json:"lines"`
	Via       string   `json:"via,omitempty"`
	Path      []string `json:"path"`
	Stops     int      `json:"stops"`
	Transfers int      `json:"transfers"`
	RideMin   float64  `json:"ride_min"`
	WaitMin   float64  `json:"wait_min"`
	WalkMin   float64  `json:"walk_min"`
	TotalMin  float64  `json:"total_min"`
	Fare      float64  `json:"fare"`
}

type PlanResult struct {
	Origin       string        `json:"origin"`
	Destination  string        `json:"destination"`
	Alternatives []Alternative `json:"alternatives"`
	BestTotalMin float64       `json:"best_total_min"`
	CheapestFare float64       `json:"cheapest_fare"`
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// leg returns ride minutes, stop count and path names riding route r from
// stop index i to j (either direction), or ok=false if not possible.
func leg(r Route, from, to string) (ride float64, path []string, ok bool) {
	i, j := -1, -1
	for k, s := range r.Stops {
		if s.Name == from {
			i = k
		}
		if s.Name == to {
			j = k
		}
	}
	if i < 0 || j < 0 || i == j {
		return 0, nil, false
	}
	lo, hi := i, j
	if lo > hi {
		lo, hi = hi, lo
	}
	for k := lo + 1; k <= hi; k++ {
		ride += r.Stops[k].MinFromPrev
	}
	for k := i; ; {
		path = append(path, r.Stops[k].Name)
		if k == j {
			break
		}
		if j > i {
			k++
		} else {
			k--
		}
	}
	return ride, path, true
}

// Plan finds direct and one-transfer bus alternatives ranked by total time.
// Waiting is estimated as half the headway per boarding.
func Plan(req PlanRequest) (PlanResult, error) {
	if req.Origin == "" || req.Destination == "" || req.Origin == req.Destination {
		return PlanResult{}, fmt.Errorf("origin and destination must differ")
	}
	if len(req.Routes) == 0 {
		return PlanResult{}, fmt.Errorf("no routes provided")
	}
	var alts []Alternative
	for _, r := range req.Routes {
		if r.HeadwayMin <= 0 {
			return PlanResult{}, fmt.Errorf("route %s: headway_min must be positive", r.Line)
		}
		if ride, path, ok := leg(r, req.Origin, req.Destination); ok {
			wait := r.HeadwayMin / 2
			alts = append(alts, Alternative{
				Lines: []string{r.Line}, Path: path, Stops: len(path) - 1,
				RideMin: round1(ride), WaitMin: round1(wait), WalkMin: round1(req.WalkMin),
				TotalMin: round1(req.WalkMin + wait + ride), Fare: round1(r.Fare),
			})
		}
	}
	// one transfer: r1 origin->via, r2 via->destination, via != endpoints
	for _, r1 := range req.Routes {
		for _, s := range r1.Stops {
			via := s.Name
			if via == req.Origin || via == req.Destination {
				continue
			}
			ride1, path1, ok1 := leg(r1, req.Origin, via)
			if !ok1 {
				continue
			}
			for _, r2 := range req.Routes {
				if r2.Line == r1.Line {
					continue
				}
				ride2, path2, ok2 := leg(r2, via, req.Destination)
				if !ok2 {
					continue
				}
				wait := r1.HeadwayMin/2 + r2.HeadwayMin/2
				alts = append(alts, Alternative{
					Lines: []string{r1.Line, r2.Line}, Via: via,
					Path:      append(append([]string{}, path1...), path2[1:]...),
					Stops:     len(path1) + len(path2) - 2,
					Transfers: 1,
					RideMin:   round1(ride1 + ride2), WaitMin: round1(wait),
					WalkMin:  round1(req.WalkMin),
					TotalMin: round1(req.WalkMin + wait + ride1 + ride2),
					Fare:     round1(r1.Fare + r2.Fare),
				})
			}
		}
	}
	if len(alts) == 0 {
		return PlanResult{}, fmt.Errorf("no direct or one-transfer alternative from %s to %s", req.Origin, req.Destination)
	}
	// dedupe same lines+via, keep fastest
	seen := map[string]bool{}
	var uniq []Alternative
	sort.Slice(alts, func(i, j int) bool {
		if alts[i].TotalMin != alts[j].TotalMin {
			return alts[i].TotalMin < alts[j].TotalMin
		}
		return alts[i].Fare < alts[j].Fare
	})
	for _, alt := range alts {
		key := fmt.Sprintf("%v|%s", alt.Lines, alt.Via)
		if !seen[key] {
			seen[key] = true
			uniq = append(uniq, alt)
		}
	}
	cheapest := uniq[0].Fare
	for _, alt := range uniq {
		if alt.Fare < cheapest {
			cheapest = alt.Fare
		}
	}
	return PlanResult{Origin: req.Origin, Destination: req.Destination,
		Alternatives: uniq, BestTotalMin: uniq[0].TotalMin, CheapestFare: cheapest}, nil
}

func DemoRequest() PlanRequest {
	mk := func(line, name string, headway, fare float64, stops ...Stop) Route {
		return Route{Line: line, Name: name, HeadwayMin: headway, Fare: fare, Stops: stops}
	}
	st := func(name string, m float64) Stop { return Stop{Name: name, MinFromPrev: m} }
	return PlanRequest{Origin: "Praça Central", Destination: "Universidade", WalkMin: 4, Routes: []Route{
		mk("101", "Circular Centro", 10, 4.5, st("Praça Central", 0), st("Mercado", 4), st("Biblioteca", 3), st("Hospital", 5), st("Universidade", 6)),
		mk("204", "Expresso Norte", 15, 4.5, st("Praça Central", 0), st("Terminal Norte", 7), st("Parque", 4), st("Universidade", 5)),
		mk("310", "Perimetral", 8, 5.0, st("Praça Central", 0), st("Rodoviária", 6), st("Estádio", 6), st("Shopping", 4), st("Universidade", 7)),
		mk("412", "Alimentadora", 12, 4.5, st("Praça Central", 0), st("Mercado", 4), st("Bairro Alto", 5)),
		mk("518", "Campus", 20, 4.5, st("Bairro Alto", 0), st("Jardim", 4), st("Universidade", 5)),
	}}
}
