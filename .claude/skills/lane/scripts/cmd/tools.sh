# tools: the tools in <root>/bin from <src>, and the envtest assets.

tools_help() {
  cat <<EOF
lane.sh tools <work>
  make <tools> in <src> with LOCALBIN=<root>/bin; the setup-envtest target puts the envtest assets in
  <root>/bin/k8s. Idempotent. Runs in the sandbox.
  FAIL (exit 1): tools; read the log, fix, rerun.
EOF
}

cmd_tools() {
  case "${1:-}" in -h|--help) tools_help; return 0;; esac
  work_dir "${1:-}"
  local start=$SECONDS attempt=1
  LOG=$WORK/logs/tools.log
  if [ "$DRY" = 1 ]; then say "+ make -C $SRC LOCALBIN=$ROOT_DIR/bin ${TOOLS[*]}"; return 0; fi
  while :; do
    if make -C "$SRC" LOCALBIN="$ROOT_DIR/bin" "${TOOLS[@]}" >>"$LOG" 2>&1; then break; fi
    if [ $attempt -lt 2 ] && tail -20 "$LOG" | grep -qE 'text file busy|rename|index\.lock'; then attempt=2; sleep 10; continue; fi
    fail tools "tool build failed; log: $LOG"
  done
  ledger_row 1 script:tools - $(( (SECONDS - start) * 1000 )) - -
  say "TOOLS=ok"
  say "LOG=$LOG"
}
