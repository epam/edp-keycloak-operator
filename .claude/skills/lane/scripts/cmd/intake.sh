# intake: preflight, claim the slug, put the checkout on the item branch, export <src>, create the namespace.
# Runs no repo code: `lane.sh tools` builds the tools. A rerun with the same branch resumes: the item checks are
# skipped.

. "$HERE/cmd/state.sh"

intake_help() {
  cat <<EOF
lane.sh intake <slug> <branch> [--issue N] [--waive-pr] [--adopt] [--base REF] [--source KEY] [--task TEXT]
  slug: [a-z0-9-], 1 to 20 chars, no leading or trailing -.
  Checkout on <branch>: kept; base = its merge base with the upstream ref; STOP:ahead when it has commits.
  Checkout on another branch: STOP:dirty with tracked changes; git switch -c <branch> <base>.
  --adopt: reuse an existing branch or namespace of that name instead of stopping.
  --base REF: the upstream ref the item starts from and rebases onto (default origin/master; a release
  branch, or a commit to replay a fixed defect).
  --issue N: gh issue view into <work>/issue.json, and STOP:pr on an open PR (--waive-pr accepts it). When gh
  fails, STOP:issue prints the user's command that writes issue.json and lists the open PRs.
  One item per checkout: STOP:busy while another .work/<slug> of this checkout is not torn down.
  STOP (exit 2): slug, deps, kubelock, origin, slug-taken, busy, dirty, ahead, branch, protected, namespace,
  testbed, pr, issue. protected: the switch changes sandbox read-only files; the user runs the printed git command.
  FAIL (exit 1): branch, src, namespace; read the log, fix, rerun the same command (idempotent).
  Prints: BASE= UPSTREAM= WORK= TREE= SRC= BRANCH= NS= RELEASE= ISSUE= CRD_ITEMS= LOG= NEXT=
EOF
}

cmd_intake() {
  local slug="" branch="" issue="" waive=0 adopt=0 source="" task="" resume=0 upstream=origin/master start=$SECONDS
  while [ $# -gt 0 ]; do
    case "$1" in
      --issue) issue=${2:?}; shift 2;;
      --waive-pr) waive=1; shift;;
      --adopt) adopt=1; shift;;
      --base) upstream=${2:?}; shift 2;;
      --source) source=${2:?}; shift 2;;
      --task) task=${2:?}; shift 2;;
      -h|--help) intake_help; return 0;;
      -*) usage "unknown option $1";;
      *) if [ -z "$slug" ]; then slug=$1; elif [ -z "$branch" ]; then branch=$1; else usage "too many arguments"; fi; shift;;
    esac
  done
  [ -n "$slug" ] && [ -n "$branch" ] || usage "lane.sh intake <slug> <branch> [options]"
  printf '%s' "$slug" | grep -Eq "$SLUG_RE" || stop slug "slug must match $SLUG_RE"
  [ -z "$issue" ] || printf '%s' "$issue" | grep -Eq '^[0-9]+$' || usage "--issue takes a number"

  need "${DEPS_CMDS[@]}"
  local plugins=$HOME/.claude/plugins/installed_plugins.json missing="" p
  for p in "${DEPS_PLUGINS[@]}"; do grep -q "\"$p@" "$plugins" 2>/dev/null || missing="$missing plugin:$p"; done
  for p in "${DEPS_SKILLS[@]}"; do [ -f "$ROOT_DIR/.claude/skills/$p/SKILL.md" ] || missing="$missing skill:$p"; done
  [ -z "$missing" ] || stop deps "missing:$missing"
  # krci-kubelock (plugin krci-triage) pins KUBECONFIG to one context; its file name is the context with
  # characters outside [A-Za-z0-9_.-] replaced by _.
  [ "${KUBECONFIG:-}" = "$HOME/.kube/krci-kubelock/${CONTEXT//[^A-Za-z0-9_.-]/_}.yaml" ] \
    || stop kubelock "kube access is not pinned to $CONTEXT; /config -> krci-kubelock: on, context $CONTEXT"
  git -C "$ROOT_DIR" remote get-url origin >/dev/null 2>&1 || stop origin "no origin remote in $ROOT_DIR"
  local repo; repo=$(repo_slug)

  local work=$ROOT_DIR/$WORK_DIR/$slug
  if [ -d "$work" ]; then
    [ -f "$work/state.md" ] && [ "$(sed -n 's/^branch: //p' "$work/state.md")" = "$branch" ] \
      || stop slug-taken "$work exists; choose another slug, or tear the old item down"
    resume=1
    upstream=$(sed -n 's/^upstream: //p' "$work/state.md")
  fi
  # One item per checkout: another item whose installed value does not start with "torn down" holds it.
  local f busy=""
  for f in "$ROOT_DIR/$WORK_DIR"/*/state.md; do
    [ -f "$f" ] && [ "$(dirname "$f")" != "$work" ] || continue
    case "$(sed -n 's/^installed: //p' "$f" | head -1)" in "torn down"*) ;; *) busy="$busy $(basename "$(dirname "$f")")";; esac
  done
  [ -z "$busy" ] || stop busy "$ROOT_DIR holds the live item:$busy; lane.sh teardown <work> frees the checkout, or start the session in another checkout"
  local skip_item_checks=0
  [ $resume = 1 ] || [ $adopt = 1 ] && skip_item_checks=1

  if [ "$DRY" = 1 ]; then say "+ git -C $ROOT_DIR fetch origin"; else git -C "$ROOT_DIR" fetch origin >/dev/null 2>&1 || stop origin "git fetch origin failed"; fi
  local up; up=$(git -C "$ROOT_DIR" rev-parse --verify "$upstream^{commit}" 2>/dev/null) || stop origin "unknown base ref: $upstream"

  local current base switch=""
  current=$(git -C "$ROOT_DIR" symbolic-ref -q --short HEAD || true)
  if [ "$current" = "$branch" ]; then
    base=$(git -C "$ROOT_DIR" merge-base HEAD "$up")
    [ $skip_item_checks = 1 ] || [ "$(git -C "$ROOT_DIR" rev-list --count "$base..HEAD")" = 0 ] \
      || stop ahead "$branch has commits not on $upstream: $(git -C "$ROOT_DIR" log --format='%h %s' "$base..HEAD" | tr '\n' ';')"
  else
    [ -z "$(git -C "$ROOT_DIR" status --porcelain --untracked-files=no)" ] || stop dirty "$ROOT_DIR has uncommitted changes"
    base=$up
    if git -C "$ROOT_DIR" rev-parse --verify -q "refs/heads/$branch" >/dev/null; then
      [ $skip_item_checks = 1 ] || stop branch "branch $branch exists (--adopt switches to it)"
      switch="switch $branch"
      base=$(git -C "$ROOT_DIR" merge-base "refs/heads/$branch" "$up")
      [ -z "$(ro_diff HEAD "refs/heads/$branch")" ] || stop_ro "$switch" intake
    else
      switch="switch -c $branch $base"
      [ -z "$(ro_diff HEAD "$base")" ] || stop_ro "$switch" intake
    fi
  fi
  [ $skip_item_checks = 1 ] || ! kube get ns "$slug" >/dev/null 2>&1 || stop namespace "namespace $slug exists on $CONTEXT (--adopt reuses it)"
  local d
  for d in "${TESTBED_DEPLOYS[@]}"; do
    kube -n "${d%/*}" rollout status "deploy/${d#*/}" --timeout=60s >/dev/null 2>&1 || stop testbed "deploy/${d#*/} in ${d%/*} is not ready"
  done

  if [ "$DRY" = 1 ]; then
    say "+ mkdir $work; state init; git ${switch:-(on $branch)}; git archive $base into $work/master-src; ns $slug"
    say "BASE=$base"
    say "CRD_ITEMS=$(crd_items)"
    return 0
  fi

  if [ $resume = 0 ]; then
    mkdir -p "$ROOT_DIR/$WORK_DIR"
    mkdir "$work" || stop slug-taken "$work appeared; choose another slug"
    state_init "$work" "slug=$slug" "root=$ROOT_DIR" "work=$work" "branch=$branch" "upstream=$upstream" \
      "base=$base" "src=$work/master-src" "tree=$ROOT_DIR" >/dev/null
  fi
  work_dir "$work" --any-branch
  LOG=$WORK/logs/intake.log
  [ -z "$source" ] || state_set source "$source"
  [ -z "$task" ] || state_set task "$task"
  [ $resume = 1 ] || state_step 1 doing "base=$base" >/dev/null

  local issue_file=-
  if [ -n "$issue" ]; then
    issue_file=$WORK/issue.json
    if [ ! -s "$issue_file" ]; then
      if ! gh issue view "$issue" -R "$repo" --json number,title,body,labels,comments >"$issue_file.tmp" 2>>"$LOG"; then
        rm -f "$issue_file.tmp"
        stop issue "gh issue view failed (no token in the sandbox?); the user runs:
! gh issue view $issue -R $repo --json number,title,body,labels,comments > $issue_file && gh pr list -R $repo --state open --search \"#$issue\"
then rerun intake; an open PR in that output goes to the Approver"
      fi
      mv "$issue_file.tmp" "$issue_file"
    fi
    # The issue value is set only after this check passes: a rerun after STOP:pr checks again.
    if [ $waive = 0 ] && [ "$(state_get issue)" = - ]; then
      local prs; prs=$(gh pr list -R "$repo" --state open --search "#$issue" --json number,url --jq '.[] | "\(.number) \(.url)"' 2>/dev/null || true)
      [ -z "$prs" ] || stop pr "open PR for #$issue: $prs (pass --waive-pr to accept it)"
    fi
    local waived=""; [ $waive = 0 ] || waived=" (open PR waived)"
    state_set issue "#$issue $repo$waived"
  fi

  [ -z "$switch" ] || runlog git -C "$ROOT_DIR" $switch || fail branch "git $switch failed; log: $LOG"
  [ -d "$SRC" ] || src_export "$base" >>"$LOG" 2>&1 || fail src "export of $base into $SRC failed; log: $LOG"
  if ! kube get ns "$NS" >/dev/null 2>&1; then runlog kube create ns "$NS" || fail namespace "create ns $NS failed; log: $LOG"; fi
  runlog kube label ns "$NS" "$LABEL=$SLUG" --overwrite || fail namespace "label ns $NS failed; log: $LOG"

  ledger_row 1 script:intake - $(( (SECONDS - start) * 1000 )) - -
  say "BASE=$(state_get base)"
  say "UPSTREAM=$upstream"
  say "WORK=$WORK"
  say "TREE=$TREE"
  say "SRC=$SRC"
  say "BRANCH=$branch"
  say "NS=$NS"
  say "RELEASE=$RELEASE"
  say "ISSUE=$issue_file"
  say "CRD_ITEMS=$(crd_items)"
  say "LOG=$LOG"
  say "NEXT=bash $HERE/lane.sh tools $WORK"
}
