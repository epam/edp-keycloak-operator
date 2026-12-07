# rebase: fetch origin; when the upstream ref moved, rebase <tree> onto it and export <src> at the new base.

rebase_help() {
  cat <<EOF
lane.sh rebase <work> [--check]
  git fetch origin. When the upstream ref of state.md (default origin/master) moved: rebase <tree> onto it,
  export <src> at the new commit, update base in state.md. A conflict aborts the rebase and reports FAIL:conflict;
  another git failure FAIL:rebase. STOP:protected: the move changes sandbox read-only files; the user runs the
  printed git command, then reruns this command.
  --check: replays each branch commit onto the upstream ref in the object store (git merge-tree); no ref, index
  or worktree change. Prints CLEAN=yes and the resulting
  TREE=, or FAIL:conflict naming the first conflicting commit and its files.
  Prints BASE= MOVED=yes|no OVERLAP=<n>: files changed upstream since the old base that the branch also touches.
EOF
}

# Replay BASE..HEAD of <tree> onto $1 one commit at a time, as the rebase applies them.
rebase_check() {
  local tip=$1 c out rc files
  for c in $(git -C "$TREE" rev-list --reverse "$BASE..HEAD"); do
    rc=0; out=$(git -C "$TREE" merge-tree --write-tree --name-only --merge-base "$c^" "$tip" "$c" 2>>"$LOG") || rc=$?
    if [ $rc = 1 ]; then
      files=$(printf '%s\n' "$out" | awk 'NR > 1 && NF == 0 { exit } NR > 1 { print }' | sort -u | tr '\n' ' ')
      fail conflict "commit $(git -C "$TREE" log -1 --format='%h %s' "$c") conflicts in: $files; nothing changed"
    fi
    [ $rc = 0 ] || fail check "git merge-tree failed on $c; log: $LOG"
    tip=$(git -C "$TREE" commit-tree "$(printf '%s\n' "$out" | head -1)" -p "$tip" -m "lane rebase check" 2>>"$LOG") \
      || fail check "git commit-tree failed on $c; log: $LOG"
  done
  say "CLEAN=yes"
  say "TREE=$(git -C "$TREE" rev-parse "$tip^{tree}")"
}

cmd_rebase() {
  case "${1:-}" in -h|--help) rebase_help; return 0;; esac
  work_dir "${1:-}"; shift
  local check=0 a
  for a in "$@"; do
    case "$a" in --check) check=1;; *) usage "lane.sh rebase <work> [--check]";; esac
  done
  LOG=$WORK/logs/rebase-$(ts).log; : >"$LOG"
  local upstream; upstream=$(state_get upstream); [ -n "$upstream" ] || upstream=origin/master
  if [ "$DRY" = 1 ]; then
    [ $check = 0 ] || { say "+ git -C $ROOT fetch origin; git -C $TREE merge-tree per commit onto $upstream"; return 0; }
    say "+ git -C $ROOT fetch origin; git -C $TREE rebase --onto $upstream $BASE; git archive $upstream into $SRC"
    return 0
  fi
  local start=$SECONDS ledger=script:rebase; [ $check = 0 ] || ledger=script:rebase-check
  git -C "$ROOT" fetch origin >>"$LOG" 2>&1 || fail fetch "git fetch origin failed; log: $LOG"
  local new; new=$(git -C "$ROOT" rev-parse --verify "$upstream^{commit}" 2>/dev/null) || fail upstream "unknown upstream ref: $upstream"
  if [ "$new" = "$BASE" ]; then
    ledger_row "$(current_step)" "$ledger" - $(( (SECONDS - start) * 1000 )) - -
    say "BASE=$BASE"; say "MOVED=no"; say "OVERLAP=0"; return 0
  fi

  # HEAD contains <new> after the user's rebase (STOP:protected): the branch's own changes start at <new>, no rebase.
  local from=$BASE; ! git -C "$TREE" merge-base --is-ancestor "$new" HEAD || from=$new
  git -C "$TREE" diff --name-only "$BASE" "$new" | sort >"$WORK/logs/rebase-master.txt"
  git -C "$TREE" diff --name-only "$from" HEAD | sort >"$WORK/logs/rebase-branch.txt"
  local overlap; overlap=$(comm -12 "$WORK/logs/rebase-master.txt" "$WORK/logs/rebase-branch.txt" | wc -l | tr -d ' ')

  if [ $check = 1 ]; then
    say "BASE=$new"; say "MOVED=yes"; say "OVERLAP=$overlap"
    rebase_check "$new"
    ledger_row "$(current_step)" "$ledger" - $(( (SECONDS - start) * 1000 )) - -
    return 0
  fi

  [ -z "$(git -C "$TREE" status --porcelain --untracked-files=no)" ] || stop dirty "$TREE has uncommitted changes"
  # --onto: replay BASE..HEAD only; a rewritten upstream leaves the old base outside <new>.
  if [ "$from" = "$BASE" ]; then
    [ -z "$(ro_diff HEAD "$new")" ] || stop_ro "rebase --onto $new $BASE" "lane.sh rebase $WORK"
    if ! git -C "$TREE" rebase --onto "$new" "$BASE" >>"$LOG" 2>&1; then
      local conflicted; conflicted=$(git -C "$TREE" diff --name-only --diff-filter=U | tr '\n' ' ')
      git -C "$TREE" rebase --abort >>"$LOG" 2>&1 || true
      [ -z "$conflicted" ] || fail conflict "rebase onto $new conflicts in: $conflicted; aborted; log: $LOG"
      fail rebase "git rebase onto $new failed; aborted; log: $LOG"
    fi
  fi
  src_export "$new" >>"$LOG" 2>&1 || fail src "export of $new into $SRC failed; log: $LOG"
  state_set base "$new"
  ledger_row "$(current_step)" "$ledger" - $(( (SECONDS - start) * 1000 )) - -
  say "BASE=$new"
  say "MOVED=yes"
  say "OVERLAP=$overlap"
  say "log: $LOG"
}
