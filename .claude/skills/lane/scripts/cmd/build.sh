# build: operator binary from <src> (master) or <tree> (fix), staged for the image helper.

build_help() {
  cat <<EOF
lane.sh build <work> master|fix [--run N]
  make build in <src> or <tree>; stages <work>/image/<tag>/dist/manager-<arch>. Runs in the sandbox.
  Tag: <slug>-master-<ts> or <slug>-fix-<n>-<ts>; n from --run or state qa-run. Arch from go env GOARCH.
  STOP:helper when ~/$IMAGE_HELPER is missing or differs from scripts/lane-image.sh: prints the install command.
  STOP:dockerfile when the build tree Dockerfile differs from the recipe in lane-image.sh: the user builds the image.
  Appends the tag to INVENTORY.txt. Prints TAG= and NEXT= (the image helper command, an excluded command).
EOF
}

cmd_build() {
  case "${1:-}" in -h|--help) build_help; return 0;; esac
  work_dir "${1:-}"; shift
  local which=${1:-}; [ $# -eq 0 ] || shift
  local runn=""
  [ "${1:-}" != --run ] || runn=${2:?N}
  local bt tag arch helper=$HOME/$IMAGE_HELPER start=$SECONDS
  arch=$(go env GOARCH)
  case "$which" in
    master) bt=$SRC; tag="$SLUG-master-$(ts)";;
    fix) bt=$TREE; [ -n "$runn" ] || runn=$(state_get qa-run); tag="$SLUG-fix-$runn-$(ts)";;
    *) usage "lane.sh build <work> master|fix [--run N]";;
  esac
  cmp -s "$helper" "$HERE/lane-image.sh" \
    || stop helper "$helper is missing or differs from the skill copy; the user runs: ! install -m 755 $HERE/lane-image.sh $helper"
  [ -d "$bt" ] || stop src "no build tree at $bt"
  [ "$(grep -v -e '^#' -e '^$' "$bt/Dockerfile")" = "$(bash "$HERE/lane-image.sh" recipe)" ] \
    || stop dockerfile "$bt/Dockerfile differs from the recipe in lane-image.sh; the user builds this image"
  LOG=$WORK/logs/build-$tag.log; : >"$LOG"

  runlog make -C "$bt" LOCALBIN="$ROOT/bin" build HOST_OS=linux HOST_ARCH="$arch" || fail build "make build failed; log: $LOG"
  runlog mkdir -p "$WORK/image/$tag/dist"
  runlog cp "$bt/dist/manager-$arch" "$WORK/image/$tag/dist/" || fail build "no binary $bt/dist/manager-$arch; log: $LOG"
  inv_append "image: $IMAGE_REPO:$tag ($which${runn:+ run $runn}) from $bt"
  ledger_row "$(current_step)" "script:build-$which" - $(( (SECONDS - start) * 1000 )) - -
  say "TAG=$tag"
  say "NEXT=$helper build $WORK/image/$tag/dist/manager-$arch $IMAGE_REPO:$tag $KIND_CLUSTER"
  say "log: $LOG"
}
