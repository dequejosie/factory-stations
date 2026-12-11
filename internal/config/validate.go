package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Validate reports every problem it finds, one per line, so a person can fix them in one pass.
func Validate(config Config) error {
	stages := config.Stages
	if len(stages) == 0 {
		return errors.New("no stages")
	}

	v := validator{agentCommand: config.AgentCommand, stages: stages, byID: map[string]Stage{}, nameOwner: map[string]string{}}
	for i, stage := range stages {
		v.checkIdentity(i, stage)
	}
	for _, stage := range stages {
		v.checkStage(stage)
	}
	v.checkReachability()
	v.checkRepos(config)
	v.checkFactory(config.Factory)
	return errors.Join(v.errs...)
}

var factoryNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func (v *validator) checkFactory(name string) {
	if name != "" && !factoryNamePattern.MatchString(name) {
		v.addf("factory %q: a factory name may use only letters, digits, - and _", name)
	}
}

func (v *validator) checkRepos(config Config) {
	if len(config.Repos) == 0 {
		return
	}
	if config.ReposDir == "" {
		v.addf("repos needs reposDir, the folder that holds the clones")
	}
	if config.WorkRoot == "" {
		v.addf("repos needs workRoot, the folder that holds the ticket folders")
	}
	repoByVariable := map[string]string{}
	for _, repo := range config.Repos {
		if !isSingleFolderName(repo) {
			v.addf("repo %q: a repo name must be a single folder name", repo)
			continue
		}
		variable := RepoPathVariable(repo)
		other, taken := repoByVariable[variable]
		switch {
		case taken && other == repo:
			v.addf("repo %q is listed twice", repo)
		case taken:
			v.addf("repos %q and %q both give the variable %s", other, repo, variable)
		default:
			repoByVariable[variable] = repo
		}
	}
}

// A repo name is used as a folder inside each ticket folder, so it must not reach outside it.
func isSingleFolderName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, `/\`)
}

type validator struct {
	agentCommand string
	stages       []Stage
	byID         map[string]Stage
	nameOwner    map[string]string
	errs         []error
}

func (v *validator) addf(format string, args ...any) {
	v.errs = append(v.errs, fmt.Errorf(format, args...))
}

func (v *validator) checkIdentity(index int, stage Stage) {
	if stage.ID == "" {
		v.addf("stage %d: id is required", index+1)
		return
	}
	if _, taken := v.byID[stage.ID]; taken {
		v.addf("stage %q: duplicate id", stage.ID)
		return
	}
	v.byID[stage.ID] = stage

	// The board's Stage field shows names, so a name must point at one stage.
	if stage.Name == "" {
		v.addf("stage %q: name is required", stage.ID)
		return
	}
	if owner, taken := v.nameOwner[stage.Name]; taken {
		v.addf("stage %q: name %q is already used by stage %q", stage.ID, stage.Name, owner)
		return
	}
	v.nameOwner[stage.Name] = stage.ID
}

func (v *validator) checkStage(stage Stage) {
	info, known := stage.Kind.Info()
	if !known {
		v.addf("stage %q: unknown kind %q", stage.ID, stage.Kind)
	}
	if info.NeedsSkills && len(stage.Skills) == 0 {
		v.addf("stage %q: kind %s needs skills", stage.ID, stage.Kind)
	}
	if info.NeedsRun && stage.Run == "" {
		v.addf("stage %q: kind %s needs run", stage.ID, stage.Kind)
	}

	if info.NeedsAgentCommand && v.agentCommand == "" {
		v.addf("stage %q: kind %s needs agentCommand", stage.ID, stage.Kind)
	}
	if info.NeedsTimeout && stage.Timeout == "" {
		v.addf("stage %q: kind %s needs a timeout", stage.ID, stage.Kind)
	}

	v.checkMaxAttempts(stage)
	v.checkTimeout(stage)

	for i, transition := range stage.Transitions {
		if _, err := transition.Condition(); err != nil {
			v.addf("stage %q, transition %d: invalid condition: %v", stage.ID, i+1, err)
		}
		if _, known := v.byID[transition.To]; !known {
			v.addf("stage %q, transition %d: unknown target %q", stage.ID, i+1, transition.To)
			continue
		}
		v.checkManualEntry(stage, fmt.Sprintf("transition %d", i+1), transition.To)
		if info.NeedsCheckBeforeDone {
			v.checkSuccessIsChecked(stage, transition)
		}
	}
	v.checkFallback(stage, "onError", stage.OnError)
	v.checkFallback(stage, "onTimeout", stage.OnTimeout)
}

func (v *validator) checkSuccessIsChecked(stage Stage, transition Transition) {
	if role, _ := v.byID[transition.To].Role(); role != Finishes {
		return
	}
	condition, err := transition.Condition()
	if err != nil {
		return
	}
	if condition.Eval(ConditionEnv(OutcomeSucceeded, 1, 0)) {
		v.addf("stage %q: an agent's success cannot go straight to done stage %q; a script or human stage must check the work first", stage.ID, transition.To)
	}
}

func (v *validator) checkMaxAttempts(stage Stage) {
	if stage.MaxAttempts == nil {
		return
	}
	if *stage.MaxAttempts < 1 {
		v.addf("stage %q: maxAttempts must be 1 or more", stage.ID)
	}
	if role, _ := stage.Role(); role != RunsByItself {
		v.addf("stage %q: maxAttempts does nothing on a %s stage, because a person is the limit there", stage.ID, stage.Kind)
	}
}

func (v *validator) checkTimeout(stage Stage) {
	if stage.Timeout == "" {
		if stage.OnTimeout != "" {
			v.addf("stage %q: onTimeout needs a timeout, or it can never run", stage.ID)
		}
		return
	}
	limit, err := stage.TimeoutLimit()
	if err != nil {
		v.addf("stage %q: timeout %q is not a duration such as \"10m\"", stage.ID, stage.Timeout)
		return
	}
	if limit <= 0 {
		v.addf("stage %q: timeout must be above zero", stage.ID)
	}
}

func (v *validator) checkFallback(stage Stage, field, target string) {
	if target == "" {
		return
	}
	if _, known := v.byID[target]; !known {
		v.addf("stage %q: unknown %s target %q", stage.ID, field, target)
		return
	}
	v.checkManualEntry(stage, field, target)
}

func (v *validator) checkManualEntry(from Stage, where, targetID string) {
	role, _ := from.Role()
	if role == RunsByItself && v.byID[targetID].Entry == EntryManual {
		v.addf("stage %q, %s: %q is manual-entry, so only a person can move a ticket there", from.ID, where, targetID)
	}
}

func (v *validator) checkReachability() {
	reachable := v.reachableFrom(v.stages[0].ID)
	for _, stage := range v.stages {
		if stage.ID != "" && !reachable[stage.ID] {
			v.addf("stage %q: cannot be reached from the first stage", stage.ID)
		}
	}

	leadsToHuman := v.stagesLeadingToHuman()
	for _, stage := range v.stages {
		if role, _ := stage.Role(); stage.ID != "" && role != Finishes && !leadsToHuman[stage.ID] {
			v.addf("stage %q: no path to a human stage", stage.ID)
		}
	}
}

func (v *validator) reachableFrom(start string) map[string]bool {
	seen := map[string]bool{}
	pending := []string{start}
	for len(pending) > 0 {
		id := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if seen[id] {
			continue
		}
		seen[id] = true
		pending = append(pending, v.targets(id)...)
	}
	return seen
}

func (v *validator) stagesLeadingToHuman() map[string]bool {
	leads := map[string]bool{}
	for _, stage := range v.stages {
		if role, _ := stage.Role(); role == WaitsForPerson {
			leads[stage.ID] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for _, stage := range v.stages {
			if leads[stage.ID] {
				continue
			}
			if slices.ContainsFunc(v.targets(stage.ID), func(id string) bool { return leads[id] }) {
				leads[stage.ID] = true
				changed = true
			}
		}
	}
	return leads
}

func (v *validator) targets(stageID string) []string {
	var ids []string
	for _, exit := range v.byID[stageID].Exits() {
		if _, known := v.byID[exit.To]; known {
			ids = append(ids, exit.To)
		}
	}
	return ids
}
