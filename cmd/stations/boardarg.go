package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/dequejosie/factory-stations/internal/board"
	"github.com/dequejosie/factory-stations/internal/githubboard"
)

const (
	githubPrefix     = "github:"
	githubForm       = "github:<owner>/<project-number>"
	dataFolderEnvVar = "STATIONS_HOME"
)

var githubOwnerPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*$`)

// boardSource is where a board argument points. statePath is the base name of the files saved next to the board.
type boardSource struct {
	statePath string
	open      func() (board.Board, error)
}

// resolveBoard is the only place that reads a board argument: a board file, or a GitHub project.
func resolveBoard(arg string, client githubboard.Client) (boardSource, error) {
	if !strings.HasPrefix(arg, githubPrefix) {
		return boardSource{
			statePath: strings.TrimSuffix(arg, ".json"),
			open:      func() (board.Board, error) { return board.OpenFile(arg) },
		}, nil
	}
	ref, err := parseGitHubRef(arg)
	if err != nil {
		return boardSource{}, err
	}
	folder, err := dataFolder()
	if err != nil {
		return boardSource{}, err
	}
	return boardSource{
		statePath: filepath.Join(folder, fmt.Sprintf("github-%s-%d", ref.Owner, ref.Number)),
		open:      func() (board.Board, error) { return githubboard.Open(client, ref), nil },
	}, nil
}

func parseGitHubRef(arg string) (githubboard.Ref, error) {
	owner, number, found := strings.Cut(strings.TrimPrefix(arg, githubPrefix), "/")
	projectNumber, numberErr := strconv.Atoi(number)
	if !found || !githubOwnerPattern.MatchString(owner) || numberErr != nil || projectNumber < 1 {
		return githubboard.Ref{}, fmt.Errorf("%q is not a GitHub project: write it as %s", arg, githubForm)
	}
	return githubboard.Ref{Owner: owner, Number: projectNumber}, nil
}

func dataFolder() (string, error) {
	if folder := os.Getenv(dataFolderEnvVar); folder != "" {
		return folder, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".stations"), nil
}
