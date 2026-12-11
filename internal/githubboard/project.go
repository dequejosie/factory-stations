package githubboard

import (
	"encoding/json"
	"fmt"

	"github.com/dequejosie/factory-stations/internal/board"
)

const (
	StatusField  = "Status"
	OutcomeField = "Outcome"
	StageField   = "Stage"
	FactoryField = "Factory"
)

// Ref points at one GitHub project: the user or organization that owns it, and its number.
type Ref struct {
	Owner  string
	Number int
}

func (r Ref) String() string {
	return fmt.Sprintf("%s/%d", r.Owner, r.Number)
}

type fieldOption struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	Description string `json:"description"`
}

// selectField is a single-select field of a project. An empty id means the project does not have it.
type selectField struct {
	id      string
	options []fieldOption
}

func (f selectField) optionID(name string) (string, bool) {
	for _, option := range f.options {
		if option.Name == name {
			return option.ID, true
		}
	}
	return "", false
}

// project is what one full read of a GitHub project gives. An empty field id means the field is missing.
type project struct {
	id             string
	status         selectField
	outcomeFieldID string
	stage          selectField
	factory        selectField
	tickets        []board.Ticket
	itemIDs        map[string]string
}

const projectQuery = `
query($owner: String!, $number: Int!, $after: String) {
  repositoryOwner(login: $owner) {
    ... on ProjectV2Owner {
      projectV2(number: $number) {
        id
        fields(first: 50) {
          nodes {
            ... on ProjectV2FieldCommon { id name }
            ... on ProjectV2SingleSelectField { options { id name color description } }
          }
        }
        items(first: 100, after: $after) {
          pageInfo { hasNextPage endCursor }
          nodes {
            id
            content {
              __typename
              ... on Issue { number repository { nameWithOwner } }
              ... on PullRequest { number repository { nameWithOwner } }
            }
            status: fieldValueByName(name: "Status") {
              ... on ProjectV2ItemFieldSingleSelectValue { name }
            }
            outcome: fieldValueByName(name: "Outcome") {
              ... on ProjectV2ItemFieldTextValue { text }
              ... on ProjectV2ItemFieldSingleSelectValue { name }
            }
            stage: fieldValueByName(name: "Stage") {
              ... on ProjectV2ItemFieldSingleSelectValue { name }
            }
            factory: fieldValueByName(name: "Factory") {
              ... on ProjectV2ItemFieldSingleSelectValue { name }
            }
          }
        }
      }
    }
  }
}`

type projectPage struct {
	RepositoryOwner struct {
		ProjectV2 *struct {
			ID     string `json:"id"`
			Fields struct {
				Nodes []struct {
					ID      string        `json:"id"`
					Name    string        `json:"name"`
					Options []fieldOption `json:"options"`
				} `json:"nodes"`
			} `json:"fields"`
			Items struct {
				PageInfo struct {
					HasNextPage bool   `json:"hasNextPage"`
					EndCursor   string `json:"endCursor"`
				} `json:"pageInfo"`
				Nodes []pageItem `json:"nodes"`
			} `json:"items"`
		} `json:"projectV2"`
	} `json:"repositoryOwner"`
}

type pageItem struct {
	ID      string `json:"id"`
	Content *struct {
		Typename   string `json:"__typename"`
		Number     int    `json:"number"`
		Repository struct {
			NameWithOwner string `json:"nameWithOwner"`
		} `json:"repository"`
	} `json:"content"`
	Status  *struct{ Name string }       `json:"status"`
	Outcome *struct{ Text, Name string } `json:"outcome"`
	Stage   *struct{ Name string }       `json:"stage"`
	Factory *struct{ Name string }       `json:"factory"`
}

// ticket returns false for items that are not issues or pull requests, such as draft issues.
func (i pageItem) ticket() (board.Ticket, bool) {
	if i.Content == nil || (i.Content.Typename != "Issue" && i.Content.Typename != "PullRequest") {
		return board.Ticket{}, false
	}
	ticket := board.Ticket{ID: fmt.Sprintf("%s#%d", i.Content.Repository.NameWithOwner, i.Content.Number)}
	if i.Status != nil {
		ticket.Column = i.Status.Name
	}
	if i.Outcome != nil {
		ticket.Outcome = i.Outcome.Text + i.Outcome.Name
	}
	if i.Stage != nil {
		ticket.Stage = i.Stage.Name
	}
	if i.Factory != nil {
		ticket.Factory = i.Factory.Name
	}
	return ticket, true
}

func loadProject(client Client, ref Ref) (*project, error) {
	loaded := &project{itemIDs: map[string]string{}}
	var after any
	for firstPage := true; ; firstPage = false {
		data, err := client.Query(projectQuery, map[string]any{"owner": ref.Owner, "number": ref.Number, "after": after})
		if err != nil {
			return nil, err
		}
		var page projectPage
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, fmt.Errorf("could not read GitHub's answer: %w", err)
		}
		raw := page.RepositoryOwner.ProjectV2
		if raw == nil {
			return nil, fmt.Errorf("GitHub project %s was not found, or you cannot see it", ref)
		}
		if firstPage {
			loaded.id = raw.ID
			for _, field := range raw.Fields.Nodes {
				switch field.Name {
				case StatusField:
					loaded.status = selectField{id: field.ID, options: field.Options}
				case OutcomeField:
					loaded.outcomeFieldID = field.ID
				case StageField:
					loaded.stage = selectField{id: field.ID, options: field.Options}
				case FactoryField:
					loaded.factory = selectField{id: field.ID, options: field.Options}
				}
			}
		}
		for _, item := range raw.Items.Nodes {
			if ticket, ok := item.ticket(); ok {
				loaded.tickets = append(loaded.tickets, ticket)
				loaded.itemIDs[ticket.ID] = item.ID
			}
		}
		if !raw.Items.PageInfo.HasNextPage {
			return loaded, nil
		}
		after = raw.Items.PageInfo.EndCursor
	}
}
