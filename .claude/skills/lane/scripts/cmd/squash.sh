# squash: fold fixup! commits into the commits they name and apply rewords, in the object store only.

squash_help() {
  cat <<EOF
lane.sh squash <work> [--reword <hash>=<file> ...]
  Replays <base>..HEAD with git merge-tree: each commit, then every "fixup! <subject>" commit that names its
  subject, in order. A fixup folds into the commit it names, also when a later commit touches the same file.
  --reword <hash>=<file>: the message of commit <hash> (a pre-squash hash) becomes <file>; msgcheck it first.
  The new tip tree must equal the HEAD tree; every commit but the last must pass go vet on its own.
  Then the branch ref moves. Index and worktree are not touched: uncommitted edits stay as they are.
  FAIL (nothing changed): target (no earlier commit with the fixup's subject), conflict, tree, vet, squash.
  Prints OLD_HEAD= HEAD= TREE= and one "<new> <old> <subject>" line per commit.
EOF
}

# squash_apply <commit> <onto>: replays the change of <commit> on <onto>; sets APPLIED to the new commit.
squash_apply() {
  local out rc=0 files
  out=$(git -C "$TREE" merge-tree --write-tree --name-only --merge-base "$1^" "$2" "$1" 2>>"$LOG") || rc=$?
  if [ $rc = 1 ]; then
    files=$(printf '%s\n' "$out" | awk 'NR > 1 && NF == 0 { exit } NR > 1 { print }' | sort -u | tr '\n' ' ')
    fail conflict "$(git -C "$TREE" log -1 --format='%h %s' "$1") conflicts in: $files; nothing changed"
  fi
  [ $rc = 0 ] || fail squash "git merge-tree failed on $1; log: $LOG"
  APPLIED=$(git -C "$TREE" commit-tree "$(printf '%s\n' "$out" | head -1)" -p "$2" -m squash 2>>"$LOG") \
    || fail squash "git commit-tree failed on $1; log: $LOG"
}

cmd_squash() {
  case "${1:-}" in -h|--help) squash_help; return 0;; esac
  work_dir "${1:-}"; shift
  local rewords=() h
  while [ $# -gt 0 ]; do
    case "$1" in
      --reword)
        [ -n "${2:-}" ] && [ -f "${2#*=}" ] || usage "--reword <hash>=<file>: no such file: ${2:-}"
        h=$(git -C "$TREE" rev-parse --verify -q "${2%%=*}^{commit}") || usage "--reword: unknown commit ${2%%=*}"
        rewords+=("$h=${2#*=}"); shift 2;;
      *) usage "lane.sh squash <work> [--reword <hash>=<file> ...]";;
    esac
  done
  LOG=$WORK/logs/squash-$(ts).log; : >"$LOG"
  local start=$SECONDS head branch; head=$(git -C "$TREE" rev-parse HEAD); branch=$(state_get branch)
  local commits=() targets=() c i j subj fixups=0
  for c in $(git -C "$TREE" rev-list --reverse "$BASE..HEAD"); do commits+=("$c"); done
  [ ${#commits[@]} -gt 0 ] || fail squash "no commits in $BASE..HEAD"

  # A fixup's target: the last earlier commit, not itself a fixup, with the subject the fixup names.
  for i in "${!commits[@]}"; do
    subj=$(git -C "$TREE" log -1 --format=%s "${commits[$i]}")
    targets[$i]=-
    if [ "${subj#fixup! }" != "$subj" ]; then
      subj=${subj#fixup! }; targets[$i]=""; fixups=$((fixups + 1)); j=$i
      while [ $j -gt 0 ]; do
        j=$((j - 1))
        if [ "${targets[$j]}" = - ] && [ "$(git -C "$TREE" log -1 --format=%s "${commits[$j]}")" = "$subj" ]; then
          targets[$i]=$j; break
        fi
      done
      [ -n "${targets[$i]}" ] || fail target "no commit \"$subj\" before $(git -C "$TREE" log -1 --format=%h "${commits[$i]}"); nothing changed"
    fi
  done
  if [ $fixups = 0 ] && [ ${#rewords[@]} = 0 ]; then say "HEAD=$head"; say "nothing to squash"; return 0; fi
  if [ "$DRY" = 1 ]; then say "+ replay ${#commits[@]} commits ($fixups fixups) of $BASE..HEAD; update-ref refs/heads/$branch"; return 0; fi

  local tip=$BASE n=0 k f msg rows=""
  for i in "${!commits[@]}"; do
    [ "${targets[$i]}" = - ] || continue
    c=${commits[$i]}
    squash_apply "$c" "$tip"
    for k in "${!commits[@]}"; do
      if [ "${targets[$k]}" = "$i" ]; then squash_apply "${commits[$k]}" "$APPLIED"; fi
    done
    msg=$WORK/logs/squash-msg-$n.txt
    git -C "$TREE" log -1 --format=%B "$c" >"$msg"
    for f in ${rewords[@]+"${rewords[@]}"}; do
      if [ "${f%%=*}" = "$c" ]; then cp "${f#*=}" "$msg"; fi
    done
    tip=$(env GIT_AUTHOR_NAME="$(git -C "$TREE" log -1 --format=%an "$c")" \
      GIT_AUTHOR_EMAIL="$(git -C "$TREE" log -1 --format=%ae "$c")" \
      GIT_AUTHOR_DATE="$(git -C "$TREE" log -1 --format=%aD "$c")" \
      git -C "$TREE" commit-tree "$APPLIED^{tree}" -p "$tip" -F "$msg" 2>>"$LOG") \
      || fail squash "git commit-tree failed for $c; log: $LOG"
    rows="$rows$(git -C "$TREE" rev-parse --short "$tip") $(git -C "$TREE" rev-parse --short "$c") $(git -C "$TREE" log -1 --format=%s "$tip")
"
    n=$((n + 1))
  done
  [ "$(git -C "$TREE" rev-parse "$tip^{tree}")" = "$(git -C "$TREE" rev-parse "HEAD^{tree}")" ] \
    || fail tree "the squashed tree differs from the HEAD tree; nothing changed; log: $LOG"

  # Each commit but the last must vet on its own. Read-only sandbox paths are left out of the export.
  local ex=() p dir=$WORK/squash-check
  for p in "${SANDBOX_RO[@]}"; do ex+=(":(exclude)$p"); done
  for c in $(git -C "$TREE" rev-list --reverse "$BASE..$tip^"); do
    rm -rf "$dir"; mkdir -p "$dir"
    git -C "$TREE" archive "$c" -- . "${ex[@]}" | tar -x -C "$dir" 2>>"$LOG" || fail squash "export of $c failed; log: $LOG"
    go -C "$dir" vet ./... >>"$LOG" 2>&1 \
      || fail vet "$(git -C "$TREE" log -1 --format='%h %s' "$c") does not vet on its own; nothing changed; log: $LOG"
  done
  rm -rf "$dir"

  git -C "$TREE" update-ref -m "lane squash" "refs/heads/$branch" "$tip" "$head" 2>>"$LOG" \
    || fail squash "update-ref of $branch failed (HEAD moved?); log: $LOG"
  ledger_row "$(current_step)" script:squash - $(( (SECONDS - start) * 1000 )) - -
  say "OLD_HEAD=$head"
  say "HEAD=$tip"
  say "TREE=$(git -C "$TREE" rev-parse "$tip^{tree}")"
  printf '%s' "$rows"
}
