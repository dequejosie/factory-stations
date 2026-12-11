// Command stations checks a factory's config, draws it, and moves tickets on a board.
// It only reads arguments and connects the packages in internal/, so every rule can be tested alone.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/config"
	"github.com/dequejosie/factory-stations/internal/engine"
	"github.com/dequejosie/factory-stations/internal/eventlog"
	"github.com/dequejosie/factory-stations/internal/githubboard"
	"github.com/dequejosie/factory-stations/internal/graph"
	"github.com/dequejosie/factory-stations/internal/historyfile"
	"github.com/dequejosie/factory-stations/internal/lockfile"
	"github.com/dequejosie/factory-stations/internal/shellrunner"
	"github.com/dequejosie/factory-stations/internal/snapshot"
	"github.com/dequejosie/factory-stations/internal/workdir"
)

const (
	exitOK            = 0
	exitInvalid       = 1
	exitUsageError    = 2
	exitLockHeld      = 3
	exitConfigChanged = 4
	configChangedNote = "config changed since the last run"
	// configChangedWarning is for commands that only read, so it says what a real dispatch would do.
	configChangedWarning = configChangedNote + "; a real dispatch would refuse without --accept-config"
	usage                = `usage: stations validate <config-file>
       stations graph <config-file>
       stations dispatch [--dry-run] [--accept-config] <config-file> <board-file | github:<owner>/<project-number>>
       stations status [--json] <config-file> <board-file | github:<owner>/<project-number>>
       stations init [--dry-run] <config-file> github:<owner>/<project-number>`
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	return runWith(args, stdout, stderr, githubboard.GH{})
}

func runWith(args []string, stdout, stderr io.Writer, github githubboard.Client) int {
	if len(args) == 2 && args[0] == "validate" {
		return validate(args[1], stdout, stderr)
	}
	if len(args) == 2 && args[0] == "graph" {
		return drawGraph(args[1], stdout, stderr)
	}
	if len(args) > 0 && (args[0] == "dispatch" || args[0] == "init" || args[0] == "status") {
		command, dryRun, acceptConfig, asJSON, operands := args[0], false, false, false, args[1:]
		for len(operands) > 0 {
			if operands[0] == "--dry-run" && command != "status" {
				dryRun = true
			} else if operands[0] == "--accept-config" && command == "dispatch" {
				acceptConfig = true
			} else if operands[0] == "--json" && command == "status" {
				asJSON = true
			} else {
				break
			}
			operands = operands[1:]
		}
		if len(operands) == 2 {
			if command == "status" && asJSON {
				return statusJSON(operands[0], operands[1], stdout, stderr, github)
			}
			if command == "status" {
				return status(operands[0], operands[1], stdout, stderr, github)
			}
			if command == "init" {
				return initBoard(operands[0], operands[1], dryRun, stdout, stderr, github)
			}
			if dryRun {
				return dryRunDispatch(operands[0], operands[1], stdout, stderr, github)
			}
			return dispatch(operands[0], operands[1], acceptConfig, stdout, stderr, github)
		}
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
	loaded, err := config.Load(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	fmt.Fprint(stdout, graph.Mermaid(loaded.Stages))
	return exitOK
}

// readOnlyView is what the commands that only read need. Reading it takes no lock and writes nothing.
type readOnlyView struct {
	loaded  config.Config
	source  boardSource
	tickets []board.Ticket
	saved   historyfile.Saved
}

func readFactory(configPath, boardArg string, github githubboard.Client) (readOnlyView, error) {
	loaded, err := config.Load(configPath)
	if err != nil {
		return readOnlyView{}, err
	}
	source, err := resolveBoard(boardArg, loaded.Factory, github)
	if err != nil {
		return readOnlyView{}, err
	}
	tickets, err := listTickets(source)
	if err != nil {
		return readOnlyView{}, err
	}
	saved, err := historyfile.Load(historyPathFor(source.statePath))
	if err != nil {
		return readOnlyView{}, err
	}
	return readOnlyView{loaded: loaded, source: source, tickets: tickets, saved: saved}, nil
}

func (v readOnlyView) configChanged() bool {
	return v.saved.ConfigChanged(config.Fingerprint(v.loaded))
}

func dryRunDispatch(configPath, boardArg string, stdout, stderr io.Writer, github githubboard.Client) int {
	view, err := readFactory(configPath, boardArg, github)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	if view.configChanged() {
		fmt.Fprintln(stdout, configChangedWarning)
	}
	fmt.Fprint(stdout, engine.Plan(view.loaded.Stages, scopeOf(view.loaded), view.tickets, view.saved.Counts))
	return exitOK
}

func (v readOnlyView) liveLockOwner() (pid int, busy bool) {
	return lockfile.LiveOwner(lockPathFor(v.source.statePath))
}

func (v readOnlyView) statuses() []engine.TicketStatus {
	return engine.Status(v.loaded.Stages, scopeOf(v.loaded), v.tickets, v.saved.Counts)
}

func status(configPath, boardArg string, stdout, stderr io.Writer, github githubboard.Client) int {
	view, err := readFactory(configPath, boardArg, github)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	if pid, busy := view.liveLockOwner(); busy {
		fmt.Fprintf(stdout, "factory is busy: a dispatch is running (process %d)\n", pid)
	} else {
		fmt.Fprintln(stdout, "factory is idle")
	}
	if view.configChanged() {
		fmt.Fprintln(stdout, configChangedWarning)
	}
	for _, ticket := range view.statuses() {
		fmt.Fprintln(stdout, ticket)
	}
	return exitOK
}

func statusJSON(configPath, boardArg string, stdout, stderr io.Writer, github githubboard.Client) int {
	view, err := readFactory(configPath, boardArg, github)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	statuses := view.statuses()
	folderOf, err := existingTicketFolders(view.loaded, view.tickets, statuses)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	_, busy := view.liveLockOwner()
	factory := snapshot.Factory{Busy: busy, ConfigChanged: view.configChanged()}
	if err := snapshot.Write(stdout, time.Now(), factory, statuses, folderOf); err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	return exitOK
}

// existingTicketFolders leaves out a folder no stage has made yet, so an adapter never points at a missing one.
// PathOf refuses a name two tickets share, so neither of them gets a folder.
func existingTicketFolders(loaded config.Config, tickets []board.Ticket, statuses []engine.TicketStatus) (map[string]string, error) {
	folderOf := map[string]string{}
	if len(loaded.Repos) == 0 {
		return folderOf, nil
	}
	folders, err := ticketFolders(loaded, tickets)
	if err != nil {
		return nil, err
	}
	for _, status := range statuses {
		path, err := folders.PathOf(status.TicketID)
		if err != nil {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			folderOf[status.TicketID] = path
		}
	}
	return folderOf, nil
}

func listTickets(source boardSource) ([]board.Ticket, error) {
	opened, err := source.open()
	if err != nil {
		return nil, err
	}
	return opened.Tickets()
}

func dispatch(configPath, boardArg string, acceptConfig bool, stdout, stderr io.Writer, github githubboard.Client) int {
	loaded, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	stages := loaded.Stages
	source, err := resolveBoard(boardArg, loaded.Factory, github)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	if err := os.MkdirAll(filepath.Dir(source.statePath), 0o755); err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	lock, err := lockfile.Acquire(lockPathFor(source.statePath))
	if err != nil {
		var held *lockfile.HeldError
		if errors.As(err, &held) {
			fmt.Fprintf(stderr, "another dispatch is running (process %d)\n", held.PID)
			return exitLockHeld
		}
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	defer lock.Release()

	openedBoard, err := source.open()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	historyPath := historyPathFor(source.statePath)
	saved, err := historyfile.Load(historyPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	fingerprint := config.Fingerprint(loaded)
	if saved.ConfigChanged(fingerprint) && !acceptConfig {
		fmt.Fprintln(stderr, configChangedNote+"; nothing was run. Check the change, then run again with --accept-config")
		return exitConfigChanged
	}

	configDir, err := filepath.Abs(filepath.Dir(configPath))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	runner := routeByKind(map[config.Kind]engine.Runner{
		config.KindScript: shellrunner.Runner{ConfigDir: configDir},
		config.KindAgent:  shellrunner.AgentRunner{Command: loaded.AgentCommand, ConfigDir: configDir},
	})
	var folders *workdir.Folders
	if len(loaded.Repos) > 0 {
		tickets, err := openedBoard.Tickets()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return exitInvalid
		}
		if folders, err = ticketFolders(loaded, tickets); err != nil {
			fmt.Fprintln(stderr, err)
			return exitInvalid
		}
		runner = inTicketFolder(folders, runner)
	}
	e := engine.New(stages, openedBoard, runner)
	e.WorkIn(scopeOf(loaded))
	if folders != nil {
		e.CleanUpWith(folders)
	}
	e.Restore(saved.Counts)
	decisions, err := e.Dispatch()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	for _, decision := range decisions {
		fmt.Fprintln(stdout, decision)
	}
	if len(decisions) == 0 {
		fmt.Fprintln(stdout, "nothing to do")
	}

	if err := (historyfile.Saved{ConfigFingerprint: fingerprint, Counts: e.History()}).Save(historyPath); err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	if err := eventlog.Append(eventsPathFor(source.statePath), time.Now(), decisions); err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	return exitOK
}

func scopeOf(loaded config.Config) engine.Scope {
	return engine.Scope{Factory: loaded.Factory, IntakeColumn: loaded.IntakeColumn}
}

// routeByKind picks the runner for a stage by its kind. A kind with no runner is an error, which the engine sends to onError.
func routeByKind(runners map[config.Kind]engine.Runner) engine.Runner {
	return engine.RunnerFunc(func(request engine.RunRequest) (engine.Result, error) {
		runner, found := runners[request.Stage.Kind]
		if !found {
			return engine.Result{}, fmt.Errorf("no runner for kind %q", request.Stage.Kind)
		}
		return runner.Run(request)
	})
}

// ticketFolders is given every ticket of this factory, so two tickets that would share a folder are refused.
// Another factory's tickets are left out, because this factory never makes a folder for them.
func ticketFolders(loaded config.Config, tickets []board.Ticket) (*workdir.Folders, error) {
	var ticketIDs []string
	for _, ticket := range tickets {
		if scopeOf(loaded).Owns(ticket) {
			ticketIDs = append(ticketIDs, ticket.ID)
		}
	}
	return workdir.New(workdir.Layout{Repos: loaded.Repos, ReposDir: loaded.ReposDir, WorkRoot: loaded.WorkRoot}, ticketIDs)
}

// inTicketFolder makes or reuses the ticket's folder before each stage runs. A folder that cannot be
// made is an error, which the engine sends to onError.
func inTicketFolder(folders *workdir.Folders, next engine.Runner) engine.Runner {
	return engine.RunnerFunc(func(request engine.RunRequest) (engine.Result, error) {
		folder, err := folders.Prepare(request.TicketID)
		if err != nil {
			return engine.Result{}, err
		}
		request.WorkDir, request.RepoPaths = folder.Path, folder.RepoPaths
		return next.Run(request)
	})
}

func initBoard(configPath, boardArg string, dryRun bool, stdout, stderr io.Writer, github githubboard.Client) int {
	loaded, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	if !strings.HasPrefix(boardArg, githubPrefix) {
		fmt.Fprintf(stderr, "init only works on a GitHub project: write it as %s\n", githubForm)
		return exitInvalid
	}
	ref, err := parseGitHubRef(boardArg)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	added, err := githubboard.Init(github, ref, boardNeeds(loaded), dryRun)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitInvalid
	}
	verb := "added"
	if dryRun {
		verb = "would add"
	}
	for _, what := range added {
		fmt.Fprintf(stdout, "%s %s\n", verb, what)
	}
	if len(added) == 0 {
		fmt.Fprintln(stdout, "nothing to add")
	}
	return exitOK
}

func boardNeeds(loaded config.Config) githubboard.Needs {
	needs := githubboard.Needs{Factory: loaded.Factory}
	if loaded.IntakeColumn != "" {
		needs.Columns = append(needs.Columns, loaded.IntakeColumn)
	}
	usesStageField := loaded.UsesStageField()
	for _, stage := range loaded.Stages {
		needs.Columns = append(needs.Columns, stage.Column)
		if usesStageField {
			needs.Stages = append(needs.Stages, stage.Name)
		}
	}
	return needs
}

func historyPathFor(statePath string) string {
	return statePath + ".history.json"
}

func eventsPathFor(statePath string) string {
	return statePath + ".events.jsonl"
}

func lockPathFor(statePath string) string {
	return statePath + ".lock"
}
