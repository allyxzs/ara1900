package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const version = "1.0.0"

func printResult(res MatchResult) {
	fmt.Printf("basket %d items · cost %.2f · %d cookable now · best %s\n",
		res.BasketItems, res.BasketCost, res.Cookable, res.Best)
	for i, r := range res.Recipes {
		miss := "nothing missing"
		if len(r.Missing) > 0 {
			parts := []string{}
			for _, m := range r.Missing {
				parts = append(parts, fmt.Sprintf("%s %.0f/%.0f %s", m.Item, m.Have, m.Need, m.Unit))
			}
			miss = "missing " + strings.Join(parts, ", ")
		}
		fmt.Printf("%d. %-34s coverage %5.1f%% · score %5.1f · %d min · %d servings · ingredients %.2f · %s\n",
			i+1, r.Name, r.CoveragePct, r.Score, r.Minutes, r.Servings, r.UsedCost, miss)
	}
}


func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1900 " + version)
	case "demo":
		fmt.Println("ARA 1900 — Receituário Vivo · Feiras e Mercados (demo, 2026-12-18)")
		res, err := Match(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "match":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1900 match exemplo/feira.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req MatchRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(1)
		}
		res, err := Match(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "grafico":
		res, _ := Match(DemoRequest())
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
		fmt.Fprintln(os.Stderr, "usage: ara1900 [demo|match <file>|grafico [path]|serve|--version]")
		os.Exit(2)
	}
}
