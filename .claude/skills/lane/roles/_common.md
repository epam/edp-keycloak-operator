# Common rules for every lane agent

Read `<work>/state.md` first. It holds the paths and names below. The Lead passes none of them in the prompt.

- `root` = `tree`: the checkout on `branch`. Every code change, build, test and commit happens there. Git
  history: `git -C <root> log|show|blame <base> ...`.
- `src`: an export of `base`, without history. Read the old code, CRDs and the chart there.
- `work`: the item's files. Evidence, logs and your output files go there; your hand-back cites the paths.
  Other `.work/*/` directories belong to earlier items: never read or touch them.
- Scripts: `bash <root>/.claude/skills/lane/scripts/lane.sh <command>`; `help` lists them. Constants such
  as the kube context, the image repository and the Keycloak namespace: `scripts/lib/env.sh`.
- Make: `make -C <tree> LOCALBIN=<root>/bin <target>` (tools and envtest assets live in `<root>/bin`).
  Go: `go -C <tree> ...`. Absolute paths everywhere. Never `cd`. Never a bare `git`: always `git -C <root>`.
- Project rules: `<root>/AGENTS.md`. Comments: dry, instruction-only.
- Verify each claim in code or on the cluster; mark the rest unverified. Keycloak behaviour never comes
  from memory (`references/testbed.md` "Keycloak").
- Background jobs (port-forwards, watchers, tails): load `TaskStop` first (`ToolSearch select:TaskStop`) and
  stop every one before you report. A job alive at hand-back blocks your resume.
- Every command runs in the sandbox; images are the Lead's (`lane.sh build`). A command that fails with
  "operation not permitted" or a TLS error: stop and report the command and the error.
- Without the Agent tool, do delegated lookups yourself and say so.
- Report what the Lead's next step needs: the items your role file lists. Logs and evidence go to `<work>`,
  not into the report.
