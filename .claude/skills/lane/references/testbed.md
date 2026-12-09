# Testbed: the decisions a cluster run needs

The commands live in `scripts/lane.sh` (`help` lists them).
This file holds what the scripts cannot decide. Constants (context, namespaces, image repository, flags) are
in `scripts/lib/env.sh`; read it once instead of guessing a value. The cluster is the `try-kuberocketci`
testbed (its `CLAUDE.md` and Makefile stand it up; the kube context is pinned by krci-kubelock); cert-manager,
the operator CRDs and the shared Keycloak stay installed between runs. "The user fixes the testbed" means that repo.

## Shared cluster

- The kind cluster hosts other components and other items at the same time. An item works only in its
  namespace `<ns>` (= `<slug>`, created and labelled by intake). Parallel items run from separate checkouts,
  one item per checkout: a worktree at `<main>/.claude/worktrees/<slug>` (`<main>`: the main checkout, the
  parent of `git -C <root> rev-parse --path-format=absolute --git-common-dir`). The user starts it from
  `<main>` with `claude -w <slug>`: branch `worktree-<slug>` from origin's default branch (setting
  `worktree.baseRef: "head"`: from local HEAD); intake then switches to `<branch>`. A clone also works.
  `git -C <main> worktree list` lists the checkouts, `lane.sh status` the namespaces. Intake stops with
  `STOP:busy` while another item of the checkout is not torn down; commands other than intake, `teardown` and
  `state` stop with `STOP:off-branch` while the checkout is off the item branch. Each item owns its checkout, `<work>`, `<branch>`, `<ns>`,
  `<release>`, its image tags and its `<slug>-*` realms, and touches nothing of another item. Items share
  the cluster, its CRDs and the shared Keycloak; the namespace labels are their only shared state.
- The operator is installed with cluster-wide reconciliation off (the install flag in `env.sh`); never turn
  it on: the webhook configurations lose their `namespaceSelector`, three of four have `failurePolicy: Fail`,
  and the operator reconciles every namespace. A scenario that needs cluster-wide reconciliation stops and
  goes to the Approver.
- Cluster-scoped objects an item may create or change, all named with `<ns>` or `<slug>`: the chart's two
  webhook configurations, its webhook ClusterRole and binding, the metrics-scraper ClusterRole and binding,
  and the namespace itself. Nothing else. Never touch the protected namespaces listed in `env.sh`, apart from
  reading the Keycloak admin secret.
- Deleting the namespace is the user's command: `! kubectl --context <ctx> delete ns <ns>`. The hook denies
  it to the skill so no item can remove another's.

## CRDs are shared by every item

- `scope: code` (no change under the CRD paths of `env.sh`): the scripts apply a CRD only when it is missing
  and never overwrite one; teardown leaves them.
- `scope: crd`: `state scope` registers the item in the crd-lock (`lane.sh lock show`), information only; no
  item waits on it. The master run still adds only missing CRDs (the installed set may be newer than `<src>`,
  and a forced base apply would prune fields other operators use); the fix run applies the CRDs from `<tree>`
  server-side, and teardown restores them from `<src>` only when no other live item namespace exists. While
  another crd item is live, the installed CRDs may be theirs: QA names them in the evidence.
- Helm never upgrades CRDs; the chart is installed with `--skip-crds` for that reason.
- KUTTL (`make e2e`) installs the chart with its CRDs and applies `Namespace keycloak`: it is not isolated.
  Run it only as a `crd` item while no other item namespace is live (`lane.sh status`); the user runs it
  with `!`. With other items live the Approver decides. It
  needs the repo root as working directory (step 00 uses `../../../deploy-templates`):
  `env -C <tree> env E2E_IMAGE_REPOSITORY=<image name> CONTAINER_REGISTRY_URL=<registry> CONTAINER_REGISTRY_SPACE=<space> E2E_IMAGE_TAG=<tag> kubectl-kuttl test --config <tree>/kuttl-test.yaml`
  (the three image parts split `IMAGE_REPO` of `env.sh` as `<registry>/<space>/<image name>`). Namespaces
  are auto-deleted; capture CR YAML with a `kubectl get <kind> -A -o yaml -w` watcher started beforehand
  (`-w` takes one resource type). KUTTL tells `[]` from an absent key in asserts. Every CR with a finalizer
  added to an e2e step also goes into `99-cleanup.yaml`. KUTTL leaves cluster-scoped
  `*-webhook-configuration-kuttl-<ns>` objects; delete them.

## Images and releases

- Images come only from the Lead: `lane.sh build`, then its `NEXT=` image helper; QA gets the tag. The native architecture through the
  Makefile; never `make e2e` (amd64, `--no-cache`), QEMU or a raw `go build`. The master build in `<src>`
  takes its version fields from the checkout's git, not from `<base>`. One fresh tag per build: kind caches
  by tag.
- After `lane.sh upgrade`, compare `helm get manifest <release> -n <ns>` with `helm template` of the same
  chart and values before measuring; a difference means the release did not take the chart you think.

## Keycloak

- Default `keycloak: shared`: the Keycloak CR in `<ns>` points at the shared service; QA reads admin events
  per realm. The Analyst marks the scenario `realm-local` or `server-global` in `cause.md`. `server-global`
  (master realm settings, server features, a Keycloak version, a restart) means `keycloak: dedicated`:
  `lane.sh install` then starts an own Keycloak in `<ns>` from the e2e manifest without its Namespace document.
  Never `kubectl delete -f` the original manifest, never restart or delete the shared deployment.
- The shared Keycloak is also the fixture of `lane.sh tests` for every item: the tests name their realms with a
  pid and time suffix (`pkg/testutils/realm.go`), so parallel runs share it. Never `make start-keycloak`
  (a Docker container on port 8086).
- Every realm, user, client or master-realm object an item creates is named `<slug>-<purpose>`
  (`<slug>-main`, `<slug>-viewer`). Never list, read or change another name. `lane.sh kc` enforces the
  prefix on realm arguments; `master` needs `--master`.
- Verify Keycloak behaviour on the cluster or in the source, never from memory. Source: `lane.sh kc-src [tag]`
  (default: `KEYCLOAK_VERSION` from the Makefile) clones or updates `/tmp/keycloak`; read the tag with
  `git -C /tmp/keycloak show <tag>:<path>` and `git -C /tmp/keycloak grep -n <pattern> <tag> -- <path>`.
  Admin REST attribute rules:
  `server-spi-private/src/main/java/org/keycloak/userprofile/DefaultAttributes.java`, `DefaultUserProfile.java`.
- Admin metadata endpoints (`/admin/serverinfo`, provider and config descriptions) declare only part of what a
  provider reads or stores. For the rest read the source, or `docker cp` the jars from the running container
  and use `javap -c` or `strings`.
- GET masks secret values, so it cannot show what was written. Count writes with admin events:
  `lane.sh kc <work> update events/config -r <slug>-<purpose> -s adminEventsEnabled=true`, then
  `lane.sh kc <work> get admin-events -r <slug>-<purpose> -q resourceTypes=<TYPE>`. Admin events cannot be
  cleared: count from a timestamp written before each phase.
- Not every admin write emits an admin event. Zero events prove zero writes only for a call known to emit
  one; otherwise read the state back and check the operator DEBUG `Sending request` lines (method and path,
  no query, no body).
- Requests by method, path and query, GETs included: the access log of container `nginx` in the Keycloak
  deployment (`kubectl --context <ctx> -n <keycloak namespace> logs deploy/keycloak -c nginx --since-time=<t>`).
  Every item writes to it: filter by the `<slug>-` realm.
- View-only user for negative tests: a master user `<slug>-viewer` with only client role `view-realm` of
  client `master-realm`. Recovery: grant it master realm role `admin`.

## Measurements

- **Fast feedback:** keep measurement windows at 2 to 3 minutes. A tunable timing may not drive the
  controller under test: check that controller's own requeue first. Lower tunable timings for the run
  (`successReconcileTimeout` / `SUCCESS_RECONCILE_TIMEOUT`, test-only constants), write
  `timing: <name> original=<value>` to `INVENTORY.txt`, restore afterwards and verify (`helm get values`,
  deployment env). Nudge reconciles with an annotation instead of waiting for a backoff.
- **Reconcile rate:** create the CR, wait for `status.failureCount`, then over a fixed window diff
  `failureCount` and `grep -c` of `Reconciling <Kind>` and the `non-zero result and a non-nil error` warning
  in the operator log; recreate the CR after switching images.
- **Webhook A/B:** patch `clientConfig.service.path` of one webhook to an unserved path; restore it and
  compare with a saved copy.
- **Metrics** on :8443 need authn/authz:
  ```
  kubectl --context <ctx> -n <ns> create serviceaccount metrics-scraper
  kubectl --context <ctx> create clusterrole keycloak-operator-metrics-scraper-<slug> --verb=get --non-resource-url=/metrics
  kubectl --context <ctx> create clusterrolebinding keycloak-operator-metrics-scraper-<slug> \
    --clusterrole=keycloak-operator-metrics-scraper-<slug> --serviceaccount=<ns>:metrics-scraper
  kubectl --context <ctx> -n <ns> port-forward deploy/keycloak-operator <free-port>:8443
  curl -sk -H "Authorization: Bearer $(kubectl --context <ctx> -n <ns> create token metrics-scraper)" https://localhost:<free-port>/metrics
  ```
  Teardown removes the ClusterRole and binding by that name.
- Capture operator logs before any `rollout restart`; the pod is gone afterwards. After an upgrade wait for
  the ready log line (`lane.sh upgrade` does) before measuring.
- `kubectl apply` of a manifest whose last-applied holds `[]` restores `[]` over a value the operator rewrote.
- Port-forwards: a free local port picked at run time, never a fixed one; stop every background job you
  started (port-forwards, watchers, log tails) with `TaskStop` before you report. A job alive at hand-back
  blocks your resume. Keep `kubectl delete` in a separate call from installs.

## Inventory and teardown

- `<work>/evidence/master/INVENTORY.txt` is the teardown list. The scripts append what they install; QA
  appends every CR, secret, realm, master-realm object, port and timing it creates or changes by hand, as
  it goes, never at the end.
- `lane.sh teardown <work>` removes everything in the documented order and prints the leftovers, the image
  helper command, the user's namespace command and the user's checkout commands. Timings are restored by hand
  from the `timing:` lines it prints.

## Permissions and sandbox

- The `krci-kubelock` mod of the `krci-triage` plugin pins `KUBECONFIG` to the context in `env.sh`: every
  `kubectl`, `helm`, `make` target and script sees only that context, and a command that names another
  context, `--kubeconfig`, a `KUBECONFIG=` override or a `~/.kube` path is denied before it runs. Its
  settings are the user's (`/config`); intake stops with `STOP:kubelock` while the pin is off. The scripts
  still pass `--context` and `--kube-context` explicitly, so a run without the lock cannot hit another cluster.
- The sandbox with `autoAllowBashIfSandboxed` runs every lane command without a prompt. It confines files,
  not the cluster. The hook `.claude/hooks/lane-allow.py` denies namespace deletes, deletes in protected
  namespaces, CRD deletes, `git push`, `gh pr create` and `gh issue comment`, and asks before a Make target in `PROMPT_TARGETS`;
  its docstring is the list. `.claude/settings.json` allows every `kubectl` on the pinned context without a
  prompt: the hook denies are the only brake, and isolation between items rests on the rules in this file.
- Every lane command runs in the sandbox, git writes included: the session's own checkout, a clone or a git
  worktree, is writable. The image helper (`scripts/lane-image.sh`, installed by the user as
  `~/.local/bin/lane-image` and listed in `sandbox.excludedCommands` by that path) is the only exception: it
  needs the Docker socket. The exclusion holds in the Lead's session, not in agents. The Lead runs every
  `NEXT=` helper line without asking the user, exactly as printed: one command, nothing appended — no pipe,
  redirect, `2>&1`, `;` or `&&`. Any addition breaks the match, the command runs sandboxed and fails with
  `permission denied ... docker.sock`; rerun the printed line alone. `lane.sh build` stops with `STOP:helper`
  while the installed copy differs.
- `make build`, `vet`, `lint-fix`, `generate`, `manifests` and the docs targets run inside the sandbox.
  `lane.sh tests` checks the generated docs against the worktree, committed or not; `make validate-docs`
  checks against the index.
- Envtest starts a local API server only and never touches the cluster. It runs in the sandbox: it removes its
  port files under `~/Library/Caches/kubebuilder-envtest`, which `sandbox.filesystem.allowWrite` lists.
- The sandbox proxy CA is in `SSL_CERT_FILE`. On macOS a Go program reads that file only with
  `GODEBUG=x509sslcertoverrideplatform=1`; its default comes from the program's `go.mod`. `setup-envtest`
  has it off and fails with `x509: OSStatus -26276`. `lane.sh` exports the setting; a direct call of
  `bin/setup-envtest` that downloads needs it as a prefix.
- Process substitution `<(...)` and `/dev/fd` fail; an empty `diff` is then false evidence. Write temp files.
- `kill`, `ps`, `pgrep` fail with "operation not permitted"; stop background work with `TaskStop`.
- Shell writes into `.claude/skills`, `.claude/hooks` and `.claude/settings*.json` fail; use the Write and
  Edit tools there. Git writes fail there too: intake and `lane.sh rebase` stop with `STOP:protected` and
  the user's git command when the move changes those files (`SANDBOX_RO` in `env.sh`).
- Tools in `<root>/bin` are built with the host `go` and not rebuilt when it changes. After a Go upgrade,
  `make lint` fails with typecheck errors such as `could not import math/rand/v2`: check with
  `go version -m <root>/bin/<tool>`, delete `<root>/bin/<tool>` and `<root>/bin/<tool>-<version>`, and the
  Lead reruns `lane.sh tools <work>`.
