// Package config reads and checks a factory's config file. It is the one home for what the config means,
// such as what each kind of stage needs, so the engine, the validator and the diagram cannot disagree.
package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/dequejosie/factory-stations/internal/expr"
)

type Kind string

const (
	KindAgent  Kind = "agent"
	KindScript Kind = "script"
	KindHuman  Kind = "human"
	KindDone   Kind = "done"
)

const EntryManual = "manual"

type Transition struct {
	When string `json:"when"`
	To   string `json:"to"`
}

// The two outcomes the engine and the validator give a meaning to. Any other outcome is a word the config picks.
const (
	OutcomeSucceeded = "succeeded"
	OutcomeFailed    = "failed"
)

// The variables a transition's `when` may use. The engine fills them in when it evaluates a condition.
const (
	VarOutcome        = "outcome"
	VarAttempts       = "attempts"
	VarFailuresInARow = "failuresInARow"
)

var conditionVariables = expr.Schema{
	VarOutcome:        expr.TextType,
	VarAttempts:       expr.NumberType,
	VarFailuresInARow: expr.NumberType,
}

// ConditionEnv is the one place that fills the variables a `when` may use, so the engine and the validator cannot disagree.
func ConditionEnv(outcome string, attempts, failuresInARow int) expr.Env {
	return expr.Env{
		VarOutcome:        expr.Text(outcome),
		VarAttempts:       expr.Number(attempts),
		VarFailuresInARow: expr.Number(failuresInARow),
	}
}

func (t Transition) Condition() (expr.Expr, error) {
	return expr.Parse(t.When, conditionVariables)
}

type Stage struct {
	ID          string                     `json:"id"`
	Name        string                     `json:"name"`
	Kind        Kind                       `json:"kind"`
	Column      string                     `json:"column"`
	Skills      []string                   `json:"skills"`
	Run         string                     `json:"run"`
	Lane        string                     `json:"lane"`
	Entry       string                     `json:"entry"`
	Transitions []Transition               `json:"transitions"`
	OnError     string                     `json:"onError"`
	OnTimeout   string                     `json:"onTimeout"`
	Trigger     string                     `json:"trigger"`
	Settings    map[string]json.RawMessage `json:"settings"`
	// MaxAttempts is a pointer so that an explicit 0 can be rejected.
	MaxAttempts *int `json:"maxAttempts,omitempty"`
	// Timeout is a duration such as "10m". Empty means no limit.
	Timeout string `json:"timeout,omitempty"`
}

// TimeoutLimit parses Timeout. No timeout gives 0, which means no limit.
func (s Stage) TimeoutLimit() (time.Duration, error) {
	if s.Timeout == "" {
		return 0, nil
	}
	return time.ParseDuration(s.Timeout)
}

const DefaultMaxAttempts = 3

// AttemptLimit is how many times the engine runs this stage for one ticket before a person has to step in.
func (s Stage) AttemptLimit() int {
	if s.MaxAttempts == nil {
		return DefaultMaxAttempts
	}
	return *s.MaxAttempts
}

type Exit struct {
	Label      string
	To         string
	IsFallback bool
}

// Exits lists every stage a ticket can go to from here: transitions in order, then onError, then onTimeout.
func (s Stage) Exits() []Exit {
	exits := make([]Exit, 0, len(s.Transitions)+2)
	for _, transition := range s.Transitions {
		exits = append(exits, Exit{Label: transition.When, To: transition.To})
	}
	if s.OnError != "" {
		exits = append(exits, Exit{Label: "error", To: s.OnError, IsFallback: true})
	}
	if s.OnTimeout != "" {
		exits = append(exits, Exit{Label: "timeout", To: s.OnTimeout, IsFallback: true})
	}
	return exits
}

// Config is the whole stations.json file.
type Config struct {
	// AgentCommand is the shell command an agent stage runs. It reads its prompt from STATIONS_PROMPT.
	AgentCommand string `json:"agentCommand,omitempty"`
	// Repos name clones in ReposDir. Each ticket gets a folder in WorkRoot with one checkout of each.
	Repos    []string `json:"repos,omitempty"`
	ReposDir string   `json:"reposDir,omitempty"`
	WorkRoot string   `json:"workRoot,omitempty"`
	// Factory marks this factory's tickets on a board that several factories share.
	// It goes into the names of the saved state files, so validate limits its characters.
	Factory string `json:"factory,omitempty"`
	// IntakeColumn is where a person puts a ticket for this factory. Empty means the first stage's column.
	IntakeColumn string  `json:"intakeColumn,omitempty"`
	Stages       []Stage `json:"stages"`
}

// UsesStageField says whether a ticket's column alone can no longer tell its stage,
// so the board must also keep the stage.
func (c Config) UsesStageField() bool {
	if c.Factory != "" {
		return true
	}
	columns := map[string]bool{}
	for _, stage := range c.Stages {
		if columns[stage.Column] {
			return true
		}
		columns[stage.Column] = true
	}
	return false
}

const repoPathVariablePrefix = "STATIONS_REPO_PATH_"

// RepoPathVariable is the environment variable that gives a stage command the checkout of one repo.
func RepoPathVariable(repo string) string {
	return repoPathVariablePrefix + strings.ToUpper(strings.ReplaceAll(repo, "-", "_"))
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var file Config
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		return Config{}, err
	}
	if err := Validate(file); err != nil {
		return Config{}, err
	}
	return file, nil
}

// Fingerprint hashes the whole config, so a changed config can be noticed.
// Setting values are compacted by the encoder, so spacing in a settings value does not change the hash.
// History files keep this hash between versions, so a new optional Stage field needs omitempty.
// A config with no agentCommand hashes only its stages, as the first history files did.
// The same goes for a config with none of the other top-level fields.
func Fingerprint(config Config) string {
	encoded, err := json.Marshal(config.Stages)
	if err != nil {
		panic(fmt.Sprintf("a parsed stage list always encodes: %v", err))
	}
	if config.AgentCommand != "" {
		encoded = append(encoded, config.AgentCommand...)
	}
	if config.hasNamesOrPaths() {
		namesAndPaths, err := json.Marshal(Config{Repos: config.Repos, ReposDir: config.ReposDir, WorkRoot: config.WorkRoot,
			Factory: config.Factory, IntakeColumn: config.IntakeColumn})
		if err != nil {
			panic(fmt.Sprintf("top-level names and paths always encode: %v", err))
		}
		encoded = append(encoded, namesAndPaths...)
	}
	return fmt.Sprintf("%x", sha256.Sum256(encoded))
}

func (c Config) hasNamesOrPaths() bool {
	return len(c.Repos) > 0 || c.ReposDir != "" || c.WorkRoot != "" || c.Factory != "" || c.IntakeColumn != ""
}
