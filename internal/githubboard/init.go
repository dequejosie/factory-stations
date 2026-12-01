package githubboard

import "fmt"

const (
	addOptionsMutation = `
mutation($field: ID!, $options: [ProjectV2SingleSelectFieldOptionInput!]!) {
  updateProjectV2Field(input: {fieldId: $field, singleSelectOptions: $options}) { clientMutationId }
}`
	createOutcomeMutation = `
mutation($project: ID!, $name: String!) {
  createProjectV2Field(input: {projectId: $project, dataType: TEXT, name: $name}) { clientMutationId }
}`
	newOptionColor = "GRAY"
)

// Init adds what a project needs for these columns: a Status option for each missing column, and the Outcome field.
// It never removes or renames anything. It returns what it added, or with dryRun what it would add.
func Init(client Client, ref Ref, columns []string, dryRun bool) ([]string, error) {
	loaded, err := loadProject(client, ref)
	if err != nil {
		return nil, err
	}
	if loaded.statusFieldID == "" {
		return nil, fmt.Errorf("GitHub project %s has no %s field", ref, StatusField)
	}

	missingColumns := loaded.missingColumns(columns)
	var added []string
	for _, column := range missingColumns {
		added = append(added, fmt.Sprintf("%s option %q", StatusField, column))
	}
	if loaded.outcomeFieldID == "" {
		added = append(added, OutcomeField+" field")
	}
	if dryRun {
		return added, nil
	}

	if len(missingColumns) > 0 {
		if _, err := client.Query(addOptionsMutation, map[string]any{
			"field":   loaded.statusFieldID,
			"options": loaded.optionsWith(missingColumns),
		}); err != nil {
			return nil, err
		}
	}
	if loaded.outcomeFieldID == "" {
		if _, err := client.Query(createOutcomeMutation, map[string]any{"project": loaded.id, "name": OutcomeField}); err != nil {
			return nil, err
		}
	}
	return added, nil
}

func (p *project) missingColumns(columns []string) []string {
	var missing []string
	for _, column := range columns {
		if _, found := p.optionID(column); !found {
			missing = append(missing, column)
		}
	}
	return missing
}

// optionsWith lists the existing options with their ids, so GitHub keeps them, then the new ones.
func (p *project) optionsWith(newColumns []string) []map[string]any {
	options := make([]map[string]any, 0, len(p.statusOptions)+len(newColumns))
	for _, option := range p.statusOptions {
		options = append(options, map[string]any{
			"id": option.ID, "name": option.Name, "color": option.Color, "description": option.Description,
		})
	}
	for _, column := range newColumns {
		options = append(options, map[string]any{"name": column, "color": newOptionColor, "description": ""})
	}
	return options
}
