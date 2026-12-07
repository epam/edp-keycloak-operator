# Shared helpers. Sourced by lane.sh after env.sh. Bash 3.2 compatible.
# Exit codes: 0 OK, 1 FAIL (the job ran and failed), 2 STOP (a precondition), 3 usage.

DRY=${DRY:-0}
LOG=${LOG:-/dev/null}

say() { printf '%s\n' "$*"; }
err() { printf '%s\n' "$*" >&2; }
stop() { say "STOP:$1"; [ -z "${2:-}" ] || say "$2"; exit 2; }
fail() { say "FAIL:$1"; [ -z "${2:-}" ] || say "$2"; exit 1; }
usage() { err "usage: $*"; exit 3; }

# Mutating command. Printed under --dry-run, run otherwise.
run() {
  if [ "$DRY" = 1 ]; then say "+ $*"; return 0; fi
  "$@"
}
# Mutating command whose output goes to $LOG.
runlog() {
  if [ "$DRY" = 1 ]; then say "+ $*"; return 0; fi
  printf '+ %s\n' "$*" >>"$LOG"
  "$@" >>"$LOG" 2>&1
}

kube() { kubectl --context "$CONTEXT" "$@"; }
need() { local c; for c in "$@"; do command -v "$c" >/dev/null 2>&1 || stop deps "missing command: $c"; done; }
ts() { date +%Y%m%d%H%M%S; }
utc() { date -u +%Y-%m-%dT%H:%M:%SZ; }
free_port() { python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()'; }
envtest_version() { go -C "$1" list -m -f '{{.Version}}' k8s.io/api | awk -F'[v.]' '{printf "1.%d", $3}'; }
repo_slug() { git -C "$ROOT_DIR" remote get-url origin | sed -E 's#^(git@github\.com:|https://github\.com/)##; s#\.git$##'; }

SLUG_RE='^[a-z0-9]([a-z0-9-]{0,18}[a-z0-9])?$'

# Files under SANDBOX_RO that differ between two commits.
ro_diff() { git -C "$ROOT_DIR" diff --name-only "$1" "$2" -- "${SANDBOX_RO[@]}"; }
# STOP:protected with the user's git command. A worktree session refuses `git -c` in a `!` command.
stop_ro() { stop protected "git $1 changes sandbox read-only files; the user runs: ! git -C $ROOT_DIR $1 ; then rerun $2"; }

# Loads <work>/state.md into SLUG BRANCH BASE NS RELEASE SCOPE KEYCLOAK. ROOT and TREE are the checkout of this
# script, SRC is <work>/master-src; <work> must be <checkout>/.work/<slug>.
# STOP:off-branch unless the checkout is on the item branch; `work_dir <work> --any-branch` skips that check
# (intake, teardown, state).
work_dir() {
  [ -n "${1:-}" ] || usage "<work> is required"
  [ -d "$1" ] || stop state "no such directory: $1"
  WORK=$(realpath "$1")
  [ -f "$WORK/state.md" ] || stop state "no state.md in $WORK"
  SLUG=$(state_get slug)
  printf '%s' "$SLUG" | grep -Eq "$SLUG_RE" || stop state "bad slug in state.md: $SLUG"
  [ "$WORK" = "$ROOT_DIR/$WORK_DIR/$SLUG" ] || stop state "$WORK is not $ROOT_DIR/$WORK_DIR/$SLUG"
  ROOT=$ROOT_DIR; TREE=$ROOT_DIR; SRC=$WORK/master-src
  BRANCH=$(state_get branch); BASE=$(state_get base); NS=$(state_get ns); RELEASE=$(state_get release)
  SCOPE=$(state_get scope); KEYCLOAK=$(state_get keycloak)
  if [ "${2:-}" != --any-branch ]; then
    local head; head=$(git -C "$ROOT_DIR" symbolic-ref -q --short HEAD || true)
    [ "$head" = "$BRANCH" ] || stop off-branch "$ROOT_DIR is on ${head:-a detached HEAD}, item $SLUG is on $BRANCH; one item per checkout: switch back to $BRANCH, or tear the item down"
  fi
  INV=$WORK/evidence/master/INVENTORY.txt
  mkdir -p "$WORK/logs"
}

# <src>: an export of <ref> without history and without .vscode (the sandbox protects its files).
# Unpacked into <src>.tmp and renamed: <src> exists only as a complete export.
src_export() {
  local ref=$1 tmp=$SRC.tmp tar=$WORK/master-src.tar
  if [ "$DRY" = 1 ]; then say "+ git archive $ref into $SRC"; return 0; fi
  rm -rf "$tmp" "$tar"; mkdir -p "$tmp"
  if git -C "$ROOT" archive -o "$tar" "$ref" -- . ':(exclude).vscode' && tar -xf "$tar" -C "$tmp"; then
    rm -f "$tar"; rm -rf "$SRC"; mv "$tmp" "$SRC"
  else
    rm -rf "$tmp" "$tar"; return 1
  fi
}

state_get() { sed -n "s/^$1: //p" "$WORK/state.md" | head -1; }
state_set() {
  grep -q "^$1: " "$WORK/state.md" || fail state "unknown key: $1"
  k="$1" v="$2" awk 'index($0, ENVIRON["k"] ": ") == 1 { print ENVIRON["k"] ": " ENVIRON["v"]; next } { print }' \
    "$WORK/state.md" >"$WORK/state.md.tmp" && mv "$WORK/state.md.tmp" "$WORK/state.md"
}
# Number of the step marked doing, or -.
current_step() { grep -E '^\| [0-9]+ .* \| doing \| ' "$WORK/state.md" | head -1 | sed -E 's/^\| ([0-9]+) .*/\1/' | grep . || say -; }

# crd-lock: the item namespaces labelled $SCOPE_LABEL=crd. Information only; nothing waits on it.
crd_items() { kube get ns -l "$SCOPE_LABEL=crd" -o jsonpath='{.items[*].metadata.name}' 2>/dev/null || true; }
crd_show() { local i; i=$(crd_items); say "crd-lock: ${i:--}"; }
crd_register() { run kube label ns "$1" "$SCOPE_LABEL=crd" --overwrite >/dev/null; }
crd_release() { ! kube get ns "$1" >/dev/null 2>&1 || run kube label ns "$1" "$SCOPE_LABEL-" >/dev/null 2>&1 || true; }

inv_append() {
  if [ "$DRY" = 1 ]; then say "+ inventory: $*"; return 0; fi
  mkdir -p "$(dirname "$INV")"
  printf '%s %s\n' "$(utc)" "$*" >>"$INV"
}
# ledger_row <step> <role> <model> <duration_ms> <tool_uses> <tokens>
ledger_row() {
  [ "$DRY" = 1 ] && return 0
  local f=$WORK/agent-timings.md
  [ -f "$f" ] || printf '| when | step | role | model | duration_ms | tool_uses | tokens |\n|---|---|---|---|---|---|---|\n' >"$f"
  printf '| %s | %s | %s | %s | %s | %s | %s |\n' "$(utc)" "$1" "$2" "$3" "$4" "$5" "$6" >>"$f"
}

# kcadm inside the Keycloak pod. Args: <keycloak namespace> <kcadm args...>. Output on stdout.
kc_exec() {
  local kcns=$1; shift
  local user pass cfg args
  user=$(kube -n "$kcns" get secret "$KC_SECRET" -o jsonpath='{.data.username}' | base64 -d)
  pass=$(kube -n "$kcns" get secret "$KC_SECRET" -o jsonpath='{.data.password}' | base64 -d)
  cfg="/tmp/kcadm-$SLUG-$$.config"
  args=$(printf ' %q' "$@")
  kube -n "$kcns" exec "deploy/$KC_DEPLOY" -c "$KC_CONTAINER" -- sh -c \
    "C=$cfg; K=/opt/keycloak/bin/kcadm.sh; \$K config credentials --config \$C --server http://localhost:8080 --realm master --user $(printf %q "$user") --password $(printf %q "$pass") >/dev/null 2>&1 && \$K$args --config \$C; rc=\$?; rm -f \$C; exit \$rc"
}
# Realms of this item on the shared or dedicated Keycloak, one per line.
kc_item_realms() {
  kc_exec "$1" get realms --fields realm | grep -o "\"$SLUG-[^\"]*\"" | tr -d '"' || true
}
