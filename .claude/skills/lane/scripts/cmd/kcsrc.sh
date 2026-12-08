# kc-src: the Keycloak source at one release tag, in the clone shared by every checkout.

kcsrc_help() {
  cat <<EOF
lane.sh kc-src [tag]
  Default tag: KEYCLOAK_VERSION from the checkout's Makefile.
  $KC_SRC missing: blobless clone of $KC_SRC_REPO, no checkout. Tag missing in it: fetch that tag only.
  The clone's working tree and branch stay as they are. Read the tag's files with:
    git -C $KC_SRC show <tag>:<path>
    git -C $KC_SRC grep -n <pattern> <tag> -- <path>
  Prints KC_SRC= KC_TAG=. FAIL:kc-src when the clone or the fetch fails.
EOF
}

cmd_kcsrc() {
  case "${1:-}" in -h|--help) kcsrc_help; return 0;; esac
  local tag=${1:-}
  [ -n "$tag" ] || tag=$(awk -F'[?:]?= *' '/^KEYCLOAK_VERSION *[?:]?=/ { print $2; exit }' "$ROOT_DIR/Makefile")
  [ -n "$tag" ] || fail kc-src "no KEYCLOAK_VERSION in $ROOT_DIR/Makefile; pass the tag"
  if [ "$DRY" = 1 ]; then
    say "+ git clone --filter=blob:none --no-checkout $KC_SRC_REPO $KC_SRC (when missing); git fetch origin tag $tag (when missing)"
    return 0
  fi
  [ -d "$KC_SRC/.git" ] || git clone -q --filter=blob:none --no-checkout "$KC_SRC_REPO" "$KC_SRC" >&2 \
    || fail kc-src "git clone $KC_SRC_REPO into $KC_SRC failed"
  git -C "$KC_SRC" rev-parse --verify -q "refs/tags/$tag^{commit}" >/dev/null \
    || git -C "$KC_SRC" fetch -q --no-tags origin "refs/tags/$tag:refs/tags/$tag" >&2 \
    || fail kc-src "git fetch of tag $tag into $KC_SRC failed"
  say "KC_SRC=$KC_SRC"
  say "KC_TAG=$tag"
}
