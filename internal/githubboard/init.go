package githubboard

import (
	"fmt"
	"slices"
)

const (
	addOptionsMutation = `
mutation($field: ID!, $options: [ProjectV2SingleSelectFieldOptionInput!]!) {
  updateProjectV2Field(input: {fieldId: $field, singleSelectOptions: $options}) { clientMutationId }
}`
	createOutcomeMutation = `
mutation($project: ID!, $name: String!) {
  createProjectV2Field(input: {projectId: $project, dataType: TEXT, name: $name}) { clientMutationId }
}`
	createSelectFieldMutation = `
mutation($project: ID!, $name: String!, $options: [ProjectV2SingleSelectFieldOptionInput!]!) {
  createProjectV2Field(input: {projectId: $project, dataType: SINGLE_SELECT, name: $name, singleSelectOptions: $options}) { clientMutationId }
}`
	newOptionColor = "GRAY"
)

// Needs is what a factory needs on a project. Empty Stages or Factory means the factory does not use that field.
type Needs struct {
	Columns []string
	Stages  []string
	Factory string
}

// Init adds what a project needs: a Status option for each missing column, the Outcome field, and, when needed,
// the Stage and Factory fields with their options. It never removes or renames anything.
// It returns what it added, or with dryRun what it would add.
func Init(client Client, ref Ref, needs Needs, dryRun bool) ([]string, error) {
	loaded, err := loadProject(client, ref)
	if err != nil {
		return nil, err
	}
	if loaded.status.id == "" {
		return nil, fmt.Errorf("GitHub project %s has no %s field", ref, StatusField)
	}

	changes := loaded.changesFor(needs)
	var added []string
	for _, change := range changes {
		added = append(added, change.added...)
	}
	if dryRun {
		return added, nil
	}
	for _, change := range changes {
		if _, err := client.Query(change.mutation, change.variables); err != nil {
			return nil, err
		}
	}
	return added, nil
}

type projectChange struct {
	added     []string
	mutation  string
	variables map[string]any
}

func (p *project) changesFor(needs Needs) []projectChange {
	var changes []projectChange
	add := func(change projectChange, needed bool) {
		if needed {
			changes = append(changes, change)
		}
	}
	add(p.selectFieldChange(StatusField, p.status, needs.Columns))
	add(projectChange{
		added:     []string{OutcomeField + " field"},
		mutation:  createOutcomeMutation,
		variables: map[string]any{"project": p.id, "name": OutcomeField},
	}, p.outcomeFieldID == "")
	add(p.selectFieldChange(StageField, p.stage, needs.Stages))
	if needs.Factory != "" {
		add(p.selectFieldChange(FactoryField, p.factory, []string{needs.Factory}))
	}
	return changes
}

// selectFieldChange adds the missing options to a field, or creates the field with them when the project lacks it.
func (p *project) selectFieldChange(name string, field selectField, optionNames []string) (projectChange, bool) {
	missing := field.missingOptions(optionNames)
	if len(missing) == 0 {
		return projectChange{}, false
	}
	var added []string
	if field.id == "" {
		added = append(added, name+" field")
	}
	for _, option := range missing {
		added = append(added, fmt.Sprintf("%s option %q", name, option))
	}
	if field.id == "" {
		return projectChange{added: added, mutation: createSelectFieldMutation,
			variables: map[string]any{"project": p.id, "name": name, "options": field.optionsWith(missing)}}, true
	}
	return projectChange{added: added, mutation: addOptionsMutation,
		variables: map[string]any{"field": field.id, "options": field.optionsWith(missing)}}, true
}

// missingOptions lists each missing name once, because stages may share a column.
func (f selectField) missingOptions(names []string) []string {
	var missing []string
	for _, name := range names {
		if _, found := f.optionID(name); !found && !slices.Contains(missing, name) {
			missing = append(missing, name)
		}
	}
	return missing
}

// optionsWith lists the existing options with their ids, so GitHub keeps them, then the new ones.
func (f selectField) optionsWith(newNames []string) []map[string]any {
	options := make([]map[string]any, 0, len(f.options)+len(newNames))
	for _, option := range f.options {
		options = append(options, map[string]any{
			"id": option.ID, "name": option.Name, "color": option.Color, "description": option.Description,
		})
	}
	for _, name := range newNames {
		options = append(options, map[string]any{"name": name, "color": newOptionColor, "description": ""})
	}
	return options
}
