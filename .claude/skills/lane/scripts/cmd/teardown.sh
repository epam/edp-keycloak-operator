# teardown: remove the item from the cluster, delete <src> and the staged binaries. The namespace, the images
# (image helper) and the checkout with its branch are the user's.
# Order: CRs (the operator deletes the realms), leftover realms and master users, helm release, namespace objects,
# cluster-scoped objects named with <ns> or <slug>, CRDs by the shared rule, crd-lock, <src>, <work>/image.

teardown_help() {
  cat <<EOF
lane.sh teardown <work>
  Removes everything INVENTORY.txt and state.md name on the cluster, except the namespace, and deletes <src>
  and <work>/image (the staged binaries).
  Runs on any branch; afterwards intake accepts another item in this checkout.
  CRDs: a crd item restores them from <src> only when no other live item namespace exists.
  Prints the image helper command (an excluded command), the user's namespace command, and the user's checkout
  commands for their own terminal: worktree remove and branch -D (a linked worktree), or switch and branch -D.
  Leftovers: exit 1 (FAIL:leftovers); fix the cause named in the log and rerun.
EOF
}

cmd_teardown() {
  case "${1:-}" in -h|--help) teardown_help; return 0;; esac
  work_dir "${1:-}" --any-branch; shift
  [ $# -eq 0 ] || usage "lane.sh teardown <work>"
  LOG=$WORK/logs/teardown-$(ts).log; : >"$LOG"
  local start=$SECONDS left="" removed="" kcns=$KC_NS kind name obj r id
  [ "$KEYCLOAK" != dedicated ] || kcns=$NS
  [ -f "$INV" ] || say "note: no $INV; cluster steps use the names in state.md"

  if kube get ns "$NS" >/dev/null 2>&1; then
    for kind in "${CR_DELETE_ORDER[@]}"; do
      kube get crd "$kind.$CRD_GROUP" >/dev/null 2>&1 || continue
      [ "$(kube -n "$NS" get "$kind" -o name 2>/dev/null | wc -l | tr -d ' ' || true)" != 0 ] || continue
      runlog kube -n "$NS" delete "$kind" --all --wait=true --timeout=180s && removed="$removed $kind" || left="$left $kind"
    done
    if [ "$KEYCLOAK" != dedicated ] && [ "$DRY" != 1 ] && kube -n "$kcns" get "deploy/$KC_DEPLOY" >/dev/null 2>&1; then
      for r in $(kc_item_realms "$kcns"); do
        kc_exec "$kcns" delete "realms/$r" >>"$LOG" 2>&1 && removed="$removed realm:$r" || left="$left realm:$r"
      done
      for id in $(kc_exec "$kcns" get users -r master -q "username=$SLUG-" --fields id,username 2>>"$LOG" | jq -r --arg p "$SLUG-" '.[] | select(.username | startswith($p)) | .id' 2>/dev/null || true); do
        kc_exec "$kcns" delete "users/$id" -r master >>"$LOG" 2>&1 && removed="$removed master-user:$id" || left="$left master-user:$id"
      done
    fi
    if helm list --kube-context "$CONTEXT" -n "$NS" --short 2>/dev/null | grep -qx "$RELEASE"; then
      runlog helm uninstall "$RELEASE" --kube-context "$CONTEXT" -n "$NS" --wait && removed="$removed helm:$RELEASE" || left="$left helm:$RELEASE"
    fi
    runlog kube -n "$NS" delete all,secret,configmap,serviceaccount,role,rolebinding --all --wait=true --timeout=120s || left="$left objects-in-$NS"
    if kube get crd certificates.cert-manager.io >/dev/null 2>&1; then
      runlog kube -n "$NS" delete certificate,issuer --all --wait=true --timeout=60s || left="$left certs-in-$NS"
    fi
  else
    say "namespace $NS: absent"
  fi

  for obj in \
    "mutatingwebhookconfiguration/$DEPLOY_NAME-mutating-webhook-configuration-$NS" \
    "validatingwebhookconfiguration/$DEPLOY_NAME-validating-webhook-configuration-$NS" \
    "clusterrole/edp-$NS-webhook-clusterrole" "clusterrolebinding/edp-$NS-webhook-clusterrolebinding" \
    "clusterrole/edp-$NS-clusterrole" "clusterrolebinding/edp-$NS-servicebindings" \
    "clusterrole/$DEPLOY_NAME-metrics-scraper-$SLUG" "clusterrolebinding/$DEPLOY_NAME-metrics-scraper-$SLUG"; do
    kube get "$obj" >/dev/null 2>&1 || continue
    runlog kube delete "$obj" && removed="$removed $obj" || left="$left $obj"
  done
  for kind in clusterkeycloakrealms clusterkeycloaks; do
    kube get crd "$kind.$CRD_GROUP" >/dev/null 2>&1 || continue
    for name in $(kube get "$kind" -o name 2>/dev/null | grep "/$SLUG-" || true); do
      runlog kube delete "$name" && removed="$removed $name" || left="$left $name"
    done
  done
  [ ! -f "$INV" ] || { grep ' timing: ' "$INV" | sed 's/^/manual restore: /' || true; }

  if [ "$SCOPE" = crd ]; then
    local others
    others=$(kube get ns -l "$LABEL" -o name 2>/dev/null | grep -v "^namespace/$NS\$" || true)
    if [ ! -d "$SRC/$CRD_DIR" ]; then
      say "crds: $SRC absent, not restored"
    elif [ -z "$others" ]; then
      runlog kube apply --server-side --force-conflicts -f "$SRC/$CRD_DIR" && say "crds: restored from $SRC" || left="$left crds"
    else
      say "crds: left as installed; other live items: $(printf '%s ' $others)"
    fi
  fi
  # A failed CRD restore keeps the crd-lock and <src>: the rerun restores from <src>.
  case "$left " in
    *" crds "*) say "crds: restore failed; crd-lock and $SRC kept for the rerun";;
    *)
      case " $(crd_items) " in
        *" $NS "*)
          crd_release "$NS"
          say "crd-lock: released"
          ;;
      esac
      [ ! -d "$SRC" ] || { runlog rm -rf "$SRC" && removed="$removed src"; } || left="$left src"
      ;;
  esac
  [ ! -d "$WORK/image" ] || { runlog rm -rf "$WORK/image" && removed="$removed staged-binaries"; } || left="$left image"

  [ "$DRY" = 1 ] || state_set installed "torn down $(utc)"
  ledger_row "$(current_step)" "script:teardown" - $(( (SECONDS - start) * 1000 )) - -

  say "removed:${removed:- nothing}"
  [ -z "$left" ] || say "leftovers:$left (see $LOG)"
  say "log: $LOG"
  say "NEXT=$HOME/$IMAGE_HELPER rm $IMAGE_REPO $SLUG $KIND_CLUSTER"
  if kube get ns "$NS" >/dev/null 2>&1; then say "user command: ! kubectl --context $CONTEXT delete ns $NS"; fi
  teardown_checkout
  [ -z "$left" ] || fail leftovers "see $LOG"
}

# The worktree guard refuses git on the main checkout, user `!` commands included: these run in the user's terminal.
teardown_checkout() {
  local main def extra=""
  main=$(git -C "$ROOT" rev-parse --path-format=absolute --git-common-dir); main=${main%/.git}
  say "user commands, in their own terminal, once the branch is merged or dropped:"
  if [ "$main" != "$ROOT" ]; then
    # A Claude Code worktree also holds its session branch worktree-<dir>.
    git -C "$ROOT" rev-parse --verify -q "refs/heads/worktree-$(basename "$ROOT")" >/dev/null && extra=" worktree-$(basename "$ROOT")"
    say "  git -C $main worktree remove --force $ROOT"
    say "  git -C $main branch -D $BRANCH$extra"
  else
    def=$(git -C "$ROOT" symbolic-ref -q --short refs/remotes/origin/HEAD || echo origin/master)
    say "  git -C $ROOT switch ${def#origin/}"
    say "  git -C $ROOT branch -D $BRANCH"
  fi
}
