# Plan: use the team's board columns

Goal: the factory works on a board the team already uses: "Sax Team - Scrum board" (https://github.com/orgs/dequelabs/projects/64). A stage's `column` is one of that board's Status options.

This is a plan only. Nothing here is built. Slice 6d in `docs/tasks.md` (shared columns, a Stage field, a Factory field, `factory` and `intakeColumn`) is built but not yet checked by hand. The approval steps also need slices 12e to 12g, which are not built.

## Columns for every ticket

The columns mean the same for bugs, features and every other ticket type. Only the stage names differ per use case.

| Column | Meaning | Who acts |
|---|---|---|
| Product Backlog | New tickets. The skill triages them. | Skill, then a person approves |
| On Deck | The skill writes plans and specs. | Skill, then a person approves |
| Active Sprint | Implement, self-review and run QA, so the work is ready for team review. | Skill |
| Has PR | A teammate reviews. The author addresses comments. A watcher keeps the PR in shape. | Person and skill |
| QA | GitHub is assumed to move the ticket here when the PR merges. QA reviews everything and approves. | Person |
| Done | QA approved. | |

"In progress" stays unused. There is no "Needs you" column. A saved board view filtered on the Stage field shows what waits for a person.

## Stages for a bug fix

| Column | Stages | Who acts |
|---|---|---|
| Product Backlog | Triage | Skill, then a person approves |
| On Deck | Reproduce, Check reproduction, then Confirm | Skill, script, then a person |
| Active Sprint | Implement, self-review, QA (not built yet) | Skill |
| Has PR | QA-readiness check, Human review, Address review, Watch PR (undecided, see "Has PR" below) | Skill, teammate, author, skill |
| QA | QA review | Person |
| Done | A done stage (see "Not decided") | |

- Reproduce does the prepare and VoiceOver work inside one session. Check reproduction stays a script stage after it, so a person only sees a reproduction that a script has run. See `plan-fewer-stages.md`.
- Triage is the first stage. Product Backlog is its column and the intake column. A ticket enters Triage only when a person sets its Factory field, because the engine skips tickets with none.
- The QA-readiness check makes sure the PR has an accurate QA note and the ticket is ready for QA. It is a required PR check, so a merge is blocked until the note is accurate.
- Address review is done by the author. The skill drafts replies and fixes, and the author approves them.

## How a person's approval moves a ticket

- A person approves by answering a helper session. The helper session runs `stations decide`, which sets the Outcome field. The engine then moves the ticket.
- The helper session only passes on the person's answer. It never decides for them.
- A card dragged by hand keeps its old Stage, and the engine trusts the Stage. So nobody should drag cards to approve.

## Has PR

- The engine cannot wait for a teammate's review. It also cannot watch a PR.
- One agent can check a ticket that has a PR and set related fields. The engine then moves the ticket.
- An agent stage cannot go straight to a `done` stage. A script stage that checks the work or a human stage must sit between them.
- We assume GitHub moves the ticket on merge, so the factory does not need to notice the merge.
- Whether `pr-upkeep` is reused, or a thin stage wraps it for one ticket's PR, is not decided.

## Reuse

- `factory-triage` and `factory-spec` were written for another project. They need adapting.
- `pr-upkeep`, `address-pr-comments`, `request-rereview` and `fix-pr-conflicts` are generic.
- `mdegen:capture` records evidence for a PR's QA notes.
- `validate-changes-match-specs` can check that a change matches its specs.

## Not decided

- Who sets or clears the Stage after GitHub moves a merged ticket. The engine trusts the Stage, so it could run Watch PR again.
- Which of the board's QA options GitHub moves a merged ticket to. The factory should use that one.
- Whether a ticket really goes from Has PR to QA, or the team also uses the other QA options by hand.
- Whether Has PR gets a new engine feature, or stays out of `stations.json` for now.
- Which skill runs the self-review and QA stages in Active Sprint.
- The first `stations init` adds a Stage, a Factory and an Outcome field to the board. Run it on a throwaway project first, not on project 64.
