# cost: the item's ledger totals, then token use and list-price cost per agent and for the Lead, from the
# Claude Code transcripts of the sessions that launched the item's agents (lib/cost.py).

cost_help() {
  cat <<EOF
lane.sh cost <work>
  agent-timings.md sums (state totals), then per session: the Lead and every subagent, by billing class
  (input, 5m and 1h cache writes, cache reads, output) and USD at list price. The agents value of state.md
  names the sessions. Transcripts: \${CLAUDE_CONFIG_DIR:-~/.claude}/projects.
EOF
}

cmd_cost() {
  case "${1:-}" in -h|--help) cost_help; return 0;; esac
  work_dir "${1:-}" --any-branch
  local agents ids projects=${CLAUDE_CONFIG_DIR:-$HOME/.claude}/projects
  agents=$(state_get agents)
  [ "$agents" != - ] || stop state "no agents in $WORK/state.md"
  ids=$(printf '%s\n' "$agents" | tr ',' '\n' | sed -E 's/^ *[^=]*=//; s/ *$//' | grep -E '^[A-Za-z0-9]+$' || true)
  [ -n "$ids" ] || stop state "no agent ids in the agents value of $WORK/state.md"
  . "$HERE/cmd/state.sh"
  [ ! -f "$WORK/agent-timings.md" ] || state_totals
  # shellcheck disable=SC2086
  python3 -I "$HERE/lib/cost.py" "$projects" $ids
}
