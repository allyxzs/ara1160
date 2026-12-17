package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func langOf(args []string) string {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--lang" {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1160 1.0.0")
	case "demo":
		fmt.Print(demoText(langOf(args)))
	case "routine":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1160 routine exemplo/rotina.json")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Routine
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := summarize(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(summaryJSON(s))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(chartSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(chartSVG())
		}
	case "serve":
		fmt.Println("ARA 1160 at http://127.0.0.1:11600")
		if err := http.ListenAndServe("127.0.0.1:11600", handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1160 [demo|routine <file>|grafico [path]|serve|--version] [--lang en|pt|es]")
		os.Exit(2)
	}
}
