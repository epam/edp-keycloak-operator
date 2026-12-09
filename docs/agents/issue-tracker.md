# Issue tracker: GitHub

Issues and specs live as GitHub issues on `epam/edp-keycloak-operator`. Use the `gh` CLI (2.94+) and pass `--repo epam/edp-keycloak-operator` on every `gh issue` and `gh pr` call.

## Who runs `gh`

The sandbox has no `gh` token: hand every `gh` command and the push to the user, one line per call, `! gh ...`; its output lands in the conversation. A lane script that tries a read prints the command to hand over when it fails. A body goes into a file first (Write tool), passed as `--body-file <path>`.

## Public repo

Issues, comments and PRs are public.

- No internal ticket keys, internal hostnames, cluster or testbed names, customer names, credentials or tokens.
- Write for an outside reader: name the CRD kind, field and Keycloak version, not internal project context.

## Conventions

- **Body**: Markdown. A bug carries the sections of `.github/ISSUE_TEMPLATE/bug_report.md`, including the operator version; a feature carries the sections of `.github/ISSUE_TEMPLATE/feature_request.md`.
- **Spec**: one issue.
- **Ticket**: a sub-issue of its spec: `gh issue create --parent <spec> ...`, or `gh issue edit <spec> --add-sub-issue <ticket>` afterwards.
- **Create**: `gh issue create --title "..." --body-file <path>`.
- **Read**: `gh issue view <n> --json number,title,body,labels,comments,state`.
- **List**: `gh issue list --state open --json number,title,labels,assignees` with `--label <triage label>`. Read a body with `gh issue view` for the picked issue only.
- **Blocking**: native issue dependencies. `gh issue create --blocked-by <n>,<n> ...` or `gh issue edit <child> --add-blocked-by <blocker>`. A ticket is startable when every blocker is closed.
- **Count open blockers**: `gh issue view <n> --json blockedBy --jq '[.blockedBy.nodes[] | select(.state == "OPEN")] | length'`; 0 means startable.
- **Comment**: `gh issue comment <n> --body-file <path>`.
- **Labels update**: `gh issue edit <n> --add-label "..."` / `--remove-label "..."`.
- **Close** (not done through a PR: `wontfix`, duplicate, obsolete): `gh issue comment <n>` with the reason, then `gh issue close <n> --reason "not planned"`, or `--duplicate-of <n>` for a duplicate. On a closed issue, `gh issue close --comment` drops the comment and still exits 0.
- **Commit titles**: `<type>(<scope>): <subject>`; type one of feat, fix, docs, style, refactor, perf, test, chore, build, ci, revert; `!` after the type or scope marks a breaking change. Scope and the rest of the format: `CONTRIBUTING.md` Git Commit Messages. `.github/workflows/pr.yaml` checks every commit on the PR.
- **Issue references**: `#<n>`. GitHub shares one number space across issues and PRs: resolve with `gh issue view <n>`, fall back to `gh pr view <n>`.

## Pull requests

Code review happens in GitHub pull requests on `epam/edp-keycloak-operator`.

- **Title**: commit-title format.
- **Body**: the sections of `pull_request_template.md`, as `CONTRIBUTING.md` requires. Its `Fixes #(issue)` line names the ticket, or the spec for a PR that covers a whole spec. Use `Refs #<n>` when the PR does not complete the issue; `Fixes` closes it on merge. Pass it as a file: `gh pr create --body-file <path>`.
- **Draft PR**: allowed for a spec built on one integration branch.
- **PRs as a request surface: no.** _(Set to `yes` if this repo treats external PRs as feature requests; `/triage` reads this flag.)_

When set to `yes`, PRs run through the same labels and states as issues, using the `gh pr` equivalents:

- **Read a PR**: `gh pr view <n>`, then `gh pr view <n> --comments` (off a TTY, `--comments` prints only the comments, not the body), and `gh pr diff <n>` for the diff.
- **List external PRs for triage**: `gh api --paginate 'repos/epam/edp-keycloak-operator/pulls?state=open' --jq '.[] | select(.author_association | IN("OWNER","MEMBER","COLLABORATOR") | not) | {number, title, author: .user.login, author_association, labels: [.labels[].name]}'`.
- **Comment / label / close**: `gh pr comment`, `gh pr edit --add-label`/`--remove-label`, `gh pr close`.

## When a skill says "publish to the issue tracker"

Create a GitHub issue as above.

## When a skill says "fetch the relevant ticket"

Read it as under **Read** above.

## Wayfinding operations

Used by `/wayfinder`. The map is one issue; tickets are its sub-issues.

- **Map**: an issue labelled `wayfinder:map`; its body holds Destination / Notes / Decisions-so-far / Not yet specified / Out of scope.
- **Child ticket**: a sub-issue of the map, labelled `wayfinder:<type>` (`research`/`prototype`/`grilling`/`task`).
- **Blocking**: as under Conventions.
- **Frontier query**: the map's open sub-issues (`gh issue view <map> --json subIssues`) in map order; drop those with an open blocker or an assignee; first wins.
- **Claim**: `gh issue edit <n> --add-assignee @me`, the session's first write.
- **Resolve**: `gh issue comment <n>` with the answer, `gh issue close <n>`, then append a pointer (gist + `#<n>`) to the map's Decisions-so-far.
