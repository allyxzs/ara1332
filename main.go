package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1332 — Literature Archive (demo, 2026-12-17)",
		"pt": "ARA 1332 — Arquivo de Literatura (demo, 2026-12-17)",
		"es": "ARA 1332 — Archivo de Literatura (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, c := range s.Cards {
		dup := ""
		if c.DuplicateOf != "" {
			dup = " dup-of=" + c.DuplicateOf
		}
		fmt.Printf("- %-12s %-34s %-16s %4d  %-10s %3d%%  #%s%s\n",
			c.CallNumber, c.Title, c.Author, c.Year, c.Status, c.Completeness, c.Checksum, dup)
	}
	fmt.Printf("%d records · %d unique · %d duplicates · %d complete · %d review · %d incomplete · avg completeness %.1f%% · %d pages\n",
		s.Count, s.Unique, s.DuplicateCount, s.Complete, s.Review, s.Incomplete, s.AvgCompleteness, s.TotalPages)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1332 1.0.0")
	case "demo":
		s, err := Catalog(DemoRecords())
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "catalog", "catalogar", "archive", "arquivar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1332 catalog exemplo/registros.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var req catalogRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fail(err)
		}
		s, err := Catalog(req.Records)
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, err := Catalog(DemoRecords())
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | catalog <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
