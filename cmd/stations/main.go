package main

import (
	"fmt"
	"io"
	"os"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
	"github.com/dequejosie/factory-stations/internal/graph"
)

const (
	exitOK         = 0
	exitInvalid    = 1
	exitUsageError = 2
	usage          = `usage: stations validate <config-file>
       stations graph <config-file>
       stations dispatch --dry-run <config-file> <board-file>`
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 2 && args[0] == "validate" {
		return validate(args[1], stdout, stderr)
	}
	if len(args) == 2 && args[0] == "graph" {
		return drawGraph(args[1], stdout, stderr)
	}
	if len(args) == 4 && args[0] == "dispatch" && args[1] == "--dry-run" {
		return dryRunDispatch(args[2], args[3], stdout, stderr)
	}
	fmt.Fprintln(stderr, usage)
	return exitUsageError
}

func validate(path string, stdout, stderr io.Writer) int {
	if _, err := config.Load(path); err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	fmt.Fprintln(stdout, "ok")
	return exitOK
}

func drawGraph(path string, stdout, stderr io.Writer) int {
	stages, err := config.Load(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	fmt.Fprint(stdout, graph.Mermaid(stages))
	return exitOK
}

func dryRunDispatch(configPath, boardPath string, stdout, stderr io.Writer) int {
	stages, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	tickets, err := board.LoadTickets(boardPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	fmt.Fprint(stdout, engine.Plan(stages, tickets))
	return exitOK
}
