package githubboard

import (
	"fmt"

	"github.com/dequejosie/factory-stations/internal/board"
)

// Board is a ticket board kept on a GitHub project. A ticket is an issue or pull request on the project,
// its column is the project's Status field, and a person's outcome is the project's Outcome field.
// Its stage and factory are the Stage and Factory fields, which a project that one factory uses may leave out.
type Board struct {
	client  Client
	ref     Ref
	project *project
}

func Open(client Client, ref Ref) *Board {
	return &Board{client: client, ref: ref}
}

func (b *Board) Tickets() ([]board.Ticket, error) {
	if err := b.load(); err != nil {
		return nil, err
	}
	return append([]board.Ticket(nil), b.project.tickets...), nil
}

const (
	moveMutation = `
mutation($project: ID!, $item: ID!, $statusField: ID!, $option: String!, $outcomeField: ID!) {
  move: updateProjectV2ItemFieldValue(input: {projectId: $project, itemId: $item, fieldId: $statusField, value: {singleSelectOptionId: $option}}) { clientMutationId }
  clear: clearProjectV2ItemFieldValue(input: {projectId: $project, itemId: $item, fieldId: $outcomeField}) { clientMutationId }
}`
	moveToStageMutation = `
mutation($project: ID!, $item: ID!, $statusField: ID!, $option: String!, $outcomeField: ID!, $stageField: ID!, $stageOption: String!) {
  move: updateProjectV2ItemFieldValue(input: {projectId: $project, itemId: $item, fieldId: $statusField, value: {singleSelectOptionId: $option}}) { clientMutationId }
  stage: updateProjectV2ItemFieldValue(input: {projectId: $project, itemId: $item, fieldId: $stageField, value: {singleSelectOptionId: $stageOption}}) { clientMutationId }
  clear: clearProjectV2ItemFieldValue(input: {projectId: $project, itemId: $item, fieldId: $outcomeField}) { clientMutationId }
}`
)

// Move sets Status, sets Stage when the project has that field, and clears Outcome, in one request.
// GitHub does not make the changes atomic, so a failure comes back as an error and the next run reads the real state again.
func (b *Board) Move(ticketID, stage, column string) error {
	if err := b.load(); err != nil {
		return err
	}
	itemID, found := b.project.itemIDs[ticketID]
	if !found {
		return fmt.Errorf("ticket %q is not on GitHub project %s", ticketID, b.ref)
	}
	optionID, found := b.project.status.optionID(column)
	if !found {
		return fmt.Errorf("GitHub project %s has no Status option %q (run stations init)", b.ref, column)
	}
	mutation, variables := moveMutation, map[string]any{
		"project":      b.project.id,
		"item":         itemID,
		"statusField":  b.project.status.id,
		"option":       optionID,
		"outcomeField": b.project.outcomeFieldID,
	}
	if b.project.stage.id != "" {
		stageOptionID, found := b.project.stage.optionID(stage)
		if !found {
			return fmt.Errorf("GitHub project %s has no %s option %q (run stations init)", b.ref, StageField, stage)
		}
		mutation = moveToStageMutation
		variables["stageField"], variables["stageOption"] = b.project.stage.id, stageOptionID
	}
	_, err := b.client.Query(mutation, variables)
	return err
}

func (b *Board) load() error {
	if b.project != nil {
		return nil
	}
	loaded, err := loadProject(b.client, b.ref)
	if err != nil {
		return err
	}
	if err := loaded.requireStationsFields(b.ref); err != nil {
		return err
	}
	b.project = loaded
	return nil
}

func (p *project) requireStationsFields(ref Ref) error {
	if p.status.id == "" || p.outcomeFieldID == "" {
		return fmt.Errorf("GitHub project %s needs a %s and an %s field (run stations init)", ref, StatusField, OutcomeField)
	}
	return nil
}
