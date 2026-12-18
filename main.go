package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const version = "1.0.0"

func printResult(res PlanResult) {
	fmt.Printf("%s -> %s · %d alternatives\n", res.Origin, res.Destination, len(res.Alternatives))
	for i, alt := range res.Alternatives {
		kind := "direct"
		if alt.Transfers > 0 {
			kind = "via " + alt.Via
		}
		fmt.Printf("%d. %-12s %-18s total %5.1f min (walk %.1f + wait %.1f + ride %.1f) · %d stops · fare %.2f\n",
			i+1, strings.Join(alt.Lines, " + "), kind, alt.TotalMin, alt.WalkMin, alt.WaitMin, alt.RideMin, alt.Stops, alt.Fare)
	}
	fmt.Printf("best %.1f min · cheapest fare %.2f\n", res.BestTotalMin, res.CheapestFare)
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1800 " + version)
	case "demo":
		fmt.Println("ARA 1800 — Urban Bus Route Planner (demo, 2026-12-18)")
		res, err := Plan(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1800 plan exemplo/rotas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req PlanRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(1)
		}
		res, err := Plan(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "grafico":
		res, _ := Plan(DemoRequest())
		svg := GraficoSVG(res)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("grafico written to " + args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1800 [demo|plan <file>|grafico [path]|serve|--version]")
		os.Exit(2)
	}
}
