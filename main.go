package main

// CLI of ARA 1348 Theatre Explorer (Explorador de Teatro).
//   bin/ara1348 demo [--json] [--lang en|pt|es]
//   bin/ara1348 explore exemplo/elenco.json [--json] [--lang en|pt|es]
//   bin/ara1348 grafico [file.svg]
//   bin/ara1348 serve
//   bin/ara1348 --version

import (
	"encoding/json"
	"fmt"
	"os"
)

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func printResult(r Result, args []string) {
	if hasFlag(args, "--json") {
		raw, _ := json.MarshalIndent(r, "", "  ")
		fmt.Println(string(raw))
		return
	}
	fmt.Print(Report(r, langArg(args)))
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1348 1.0.0")
	case "demo":
		printResult(Demo(), args)
	case "explore", "explorar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1348 explore exemplo/elenco.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		r, err := parseExplore(raw)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		printResult(r, args)
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(ChartSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			fmt.Println("wrote", args[1])
		} else {
			fmt.Print(ChartSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | explore <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
