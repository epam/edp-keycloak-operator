#!/usr/bin/env bash
# lane-image: the lane's only step outside the sandbox (Docker socket). The user installs a copy as
# ~/.local/bin/lane-image and excludes that path from the sandbox; `lane.sh build` stops while the copy differs.
# Sources nothing. Reads one regular file: the staged binary under a lane work dir.
set -euo pipefail

# Equal to the repo Dockerfile without comments and blank lines; `lane.sh build` stops when they differ.
RECIPE='FROM gcr.io/distroless/static:nonroot
ARG TARGETARCH
WORKDIR /
COPY ./dist/manager-${TARGETARCH} /manager
USER 65532:65532
ENTRYPOINT ["/manager"]'
TAG_RE='[a-z0-9]([a-z0-9-]{0,18}[a-z0-9])?-(master|fix-[0-9]+)-[0-9]{14}'
REPO_RE='[a-z0-9]+([._/-][a-z0-9]+)*'

usage() {
  cat >&2 <<EOF
lane-image recipe                                   print the Dockerfile recipe
lane-image build <binary> <repo>:<tag> <kind-cluster>
  binary: <checkout>/.work/<slug>/image/<tag>/dist/manager-<arch>, a regular file with one link.
  docker build with the recipe, kind load, image id check on the node. Prints IMAGE=.
lane-image rm <repo> <slug> <kind-cluster>          remove <repo>:<slug>-<lane tag> in Docker and on the node
EOF
  exit 3
}
# Build context of `build`; global: the EXIT trap runs after the function returns.
CTX=
trap '[ -z "$CTX" ] || rm -rf "$CTX"' EXIT
# Whole-string match: a multi-line value fails.
match() { local re="^($2)\$"; [[ $1 =~ $re ]]; }
node() { docker exec "$1-control-plane" crictl "${@:2}"; }

build() {
  [ $# -eq 3 ] || usage
  local bin=$1 image=$2 cluster=$3 repo tag arch real want got
  repo=${image%:*}; tag=${image##*:}
  match "$repo" "$REPO_RE" && match "$tag" "$TAG_RE" && match "$cluster" '[a-z0-9-]+' || usage
  [ -f "$bin" ] && [ ! -L "$bin" ] || { echo "STOP:binary not a regular file: $bin"; exit 2; }
  real=$(realpath "$bin")
  match "$real" ".*/\.work/[a-z0-9-]+/image/$tag/dist/manager-[a-z0-9]+" || { echo "STOP:binary not a staged lane binary: $real"; exit 2; }
  [ -n "$(find "$real" -maxdepth 0 -type f -links 1)" ] || { echo "STOP:binary has more than one link: $real"; exit 2; }
  arch=${real##*/manager-}
  CTX=$(mktemp -d)
  mkdir "$CTX/dist"; cp "$real" "$CTX/dist/manager-$arch"
  printf '%s\n' "$RECIPE" | docker build -q --build-arg TARGETARCH="$arch" -t "$image" -f - "$CTX" >/dev/null \
    || { echo "FAIL:image docker build failed"; exit 1; }
  kind load docker-image "$image" --name "$cluster" >/dev/null 2>&1 || { echo "FAIL:image kind load failed"; exit 1; }
  want=$(docker image inspect "$image" --format '{{.Id}}')
  got=$(node "$cluster" inspecti -o json "$image" | jq -r '.status.id')
  [ "$want" = "$got" ] || { echo "FAIL:image image id differs: docker $want, node $got"; exit 1; }
  echo "IMAGE=$image"
}

remove() {
  [ $# -eq 3 ] || usage
  local repo=$1 slug=$2 cluster=$3 img left=0
  match "$repo" "$REPO_RE" && match "$slug" '[a-z0-9]([a-z0-9-]{0,18}[a-z0-9])?' && match "$cluster" '[a-z0-9-]+' || usage
  for img in $( {
    docker image ls "$repo" --format '{{.Repository}}:{{.Tag}}' 2>/dev/null || true
    node "$cluster" images -o json 2>/dev/null | jq -r '.images[].repoTags[]' | sed 's#^docker.io/##' || true
  } | grep -E "^$repo:$slug-(master|fix-[0-9]+)-[0-9]{14}\$" | sort -u ); do
    if node "$cluster" inspecti "$img" >/dev/null 2>&1; then
      if node "$cluster" rmi "$img" >/dev/null; then echo "removed: node:$img"; else echo "left: node:$img"; left=1; fi
    fi
    if docker image inspect "$img" >/dev/null 2>&1; then
      if docker rmi "$img" >/dev/null; then echo "removed: docker:$img"; else echo "left: docker:$img"; left=1; fi
    fi
  done
  [ "$left" = 0 ] || { echo "FAIL:leftovers"; exit 1; }
  echo "IMAGES=removed"
}

case "${1:-}" in
  recipe) printf '%s\n' "$RECIPE";;
  build) shift; build "$@";;
  rm) shift; remove "$@";;
  *) usage;;
esac
