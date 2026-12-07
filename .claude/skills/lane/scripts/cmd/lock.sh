# lock: show and release the crd-lock (common.sh).
# `state scope` registers and releases the item; teardown releases it.

cmd_lock() {
  local op=${1:-} slug=${2:-}
  case "$op" in
    release)
      printf '%s' "$slug" | grep -Eq "$SLUG_RE" || usage "lane.sh lock release <slug>"
      crd_release "$slug"
      crd_show
      ;;
    show|"")
      crd_show
      ;;
    -h|--help) say "lane.sh lock release <slug> | show   namespaces labelled $SCOPE_LABEL=crd; information only";;
    *) usage "lane.sh lock release <slug> | show";;
  esac
}
