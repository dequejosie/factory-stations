package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
	"github.com/dequejosie/factory-stations/internal/graph"
	"github.com/dequejosie/factory-stations/internal/lockfile"
	"github.com/dequejosie/factory-stations/internal/shellrunner"
)

const (
	exitOK         = 0
	exitInvalid    = 1
	exitUsageError = 2
	usage          = `usage: stations validate <config-file>
       stations graph <config-file>
       stations dispatch [--dry-run] <config-file> <board-file>`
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
	if len(args) == 3 && args[0] == "dispatch" {
		return dispatch(args[1], args[2], stdout, stderr)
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
	history, err := engine.LoadHistory(historyPathFor(boardPath))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	fmt.Fprint(stdout, engine.Plan(stages, tickets, history))
	return exitOK
}

func dispatch(configPath, boardPath string, stdout, stderr io.Writer) int {
	stages, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	lock, err := lockfile.Acquire(lockPathFor(boardPath))
	if err != nil {
		var held *lockfile.HeldError
		if errors.As(err, &held) {
			fmt.Fprintf(stderr, "another dispatch is running (process %d)\n", held.PID)
		} else {
			fmt.Fprintln(stderr, err)
		}
		return exitInvalid
	}
	defer lock.Release()

	fileBoard, err := board.OpenFile(boardPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	historyPath := historyPathFor(boardPath)
	history, err := engine.LoadHistory(historyPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}

	e := engine.New(stages, fileBoard, shellrunner.Runner{})
	e.Restore(history)
	decisions := e.Dispatch()
	for _, decision := range decisions {
		fmt.Fprintln(stdout, decision)
	}
	if len(decisions) == 0 {
		fmt.Fprintln(stdout, "nothing to do")
	}

	if err := e.History().Save(historyPath); err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	return exitOK
}

func historyPathFor(boardPath string) string {
	return savedStatePathFor(boardPath) + ".history.json"
}

func lockPathFor(boardPath string) string {
	return savedStatePathFor(boardPath) + ".lock"
}

func savedStatePathFor(boardPath string) string {
	return strings.TrimSuffix(boardPath, ".json")
}
