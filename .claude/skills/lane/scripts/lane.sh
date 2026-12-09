#!/usr/bin/env bash
# lane: the mechanical jobs of the lane skill.
# Usage: bash lane.sh [--dry-run] <command> [args]   (`bash lane.sh help` lists the commands)
set -euo pipefail
# The sandbox proxy CA is in SSL_CERT_FILE. On macOS a Go program reads that file only with this setting; its
# default comes from the program's go.mod (setup-envtest: off).
export GODEBUG=${GODEBUG:+$GODEBUG,}x509sslcertoverrideplatform=1

HERE=$(cd "$(dirname "$0")" && pwd -P)
ROOT_DIR=$(cd "$HERE/../../../.." && pwd -P)
. "$HERE/lib/env.sh"
. "$HERE/lib/common.sh"

DRY=0
if [ "${1:-}" = "--dry-run" ]; then DRY=1; shift; fi
CMD=${1:-help}
[ $# -eq 0 ] || shift

case "$CMD" in
  intake|status|state|lock|gate|tests|tools|build|install|kc|teardown|rebase|squash|msgcheck|cost)
    . "$HERE/cmd/$CMD.sh"
    "cmd_$CMD" "$@"
    ;;
  kc-src)
    . "$HERE/cmd/kcsrc.sh"
    cmd_kcsrc "$@"
    ;;
  upgrade)
    . "$HERE/cmd/install.sh"
    cmd_upgrade "$@"
    ;;
  help|-h|--help)
    cat <<EOF
lane.sh [--dry-run] <command> [args]      checkout: $ROOT_DIR

  intake <slug> <branch> [--issue N] [--waive-pr] [--adopt] [--base REF] [--source KEY] [--task TEXT]
                                   preflight, claim .work/<slug>, item branch, <src> export, namespace; prints BASE= NEXT=
  tools <work>                     tools in <checkout>/bin and envtest assets, from <src>
  rebase <work> [--check]          fetch; rebase the checkout onto the upstream ref, export <src>; prints BASE= MOVED= OVERLAP=
                                   --check: replay in the object store only, no tree change; prints CLEAN= or FAIL:conflict
  squash <work> [--reword <hash>=<file> ...]
                                   fold fixup! commits into the commits they name, reword; object store only
  kc-src [tag]                     Keycloak source at a release tag in the shared clone; prints KC_SRC= KC_TAG=
  status [--source KEY]            items of this checkout, live scope:crd items, live item namespaces;
                                   --source prints the work dir
  msgcheck <file>                  commit message against references/git-history.md "Message"; prints MSG=OK
  state <op> <work> ...            set | step | agent | ledger | totals | scope
  cost <work>                      ledger totals, then tokens by billing class and USD per agent and the Lead
  lock release <slug> | show       live scope:crd items (information only; state scope maintains it)
  gate <work> 3                    step 3 is complete: cause, evidence, inventory, plan sections
  tests <work> [pkg ...]           Keycloak fixture, full suite or packages, generated docs against the tree
  build <work> master|fix [--run N]
                                   make build, stage the binary; prints TAG= and NEXT= (the image helper)
  install <work> master|fix <tag>  CRDs by scope, helm install, Keycloak CR, realm <slug>-main
  upgrade <work> <tag>             helm upgrade of the item release to a fix image
  kc <work> [--master] realms | <kcadm args>
                                   kcadm in the Keycloak pod; realm args must be <slug>-*
  teardown <work>                  remove the item from the cluster, delete <src> and <work>/image; prints NEXT= (image removal)
                                   and the user's namespace and checkout commands

Exit codes: 0 OK, 1 FAIL, 2 STOP (precondition), 3 usage. Logs: <work>/logs/.
Sandbox: every command runs inside it. The image helper ~/$IMAGE_HELPER (a copy of scripts/lane-image.sh)
is the only excluded command, in the Lead's session only: run the NEXT= line exactly as printed, with no
pipe, redirect, 2>&1, ; or &&; any addition runs it sandboxed and fails with "permission denied ... docker.sock".
EOF
    ;;
  *)
    usage "unknown command: $CMD (bash lane.sh help)"
    ;;
esac
