# lane tests

Run after a change to the skill, the hook or `.claude/settings.json`. `<root>` is the checkout.

```
bash <root>/.claude/skills/lane/tests/check.sh
python3 -I <root>/.claude/skills/lane/tests/trace.py <transcript.jsonl> --root <root> [--full]
```

`check.sh`: word budgets, no machine or person strings, repo constants in `scripts/lib/env.sh` only,
stated-once phrases, script syntax and `--help`, shellcheck when installed, the hook parses, the hook
decisions of `hook_test.py` (deny, ask and fall-through per sample command, fail-closed without `env.sh`).

`trace.py`: one sub-agent transcript: duration, turns, tokens, tool counts, skill files read with repeat
counts, other files read, failed or denied Bash commands, text lines that signal a gap in the skill.
Transcripts: `~/.claude/projects/<project>/<session>/subagents/agent-<id>.jsonl`; the ids are the `agents`
value of the item's `state.md`.

## Smoke run of every script

On the kind testbed with a scratch slug, in an item worktree made for it: `claude -w lane-smoke`
from `<main>` (`references/testbed.md` "Shared cluster"); about 15 minutes. `L` = `bash <root>/.claude/skills/lane/scripts/lane.sh`,
`W` = `<root>/.work/lane-smoke`. (X) marks the image helper, the only excluded command: run the printed `NEXT=`
line exactly as printed, nothing appended (no pipe, redirect or `&&`). Stop at the first unexpected result line.

```
L lock show                                                      expect: crd-lock: - (or the live crd items)
L status                                                         expect: no live namespaces, or known items only
L --dry-run intake lane-smoke fix/lane-smoke-x --task smoke      expect: BASE=<hash>; STOP:testbed = shared Keycloak or cert-manager not ready
L intake lane-smoke fix/lane-smoke-x --source text:smoke --task "script smoke run"   expect: BRANCH=fix/lane-smoke-x, NEXT=
L tools W                                                        expect: TOOLS=ok
L state scope W api/                                             expect: scope: crd, crd items: lane-smoke
L state set W scope=code keycloak=shared
L lock release lane-smoke                                        expect: crd-lock: - (or the other live crd items)
L build W master                                                 expect: TAG=lane-smoke-master-<ts>, NEXT=
NEXT line                                                        (X)  expect: IMAGE=
L install W master <tag>                                         expect: RESULT=OK, realm lane-smoke-main
L kc W realms                                                    expect: lane-smoke-main
L build W fix --run 1                                            expect: TAG=lane-smoke-fix-1-<ts>, NEXT=
NEXT line                                                        (X)  expect: IMAGE=
L upgrade W <tag>                                                expect: RESULT=OK
L tests W ./internal/controller/keycloakrealmuser/...            expect: RESULT=OK, validate-docs: 0
L rebase W --check                                               expect: MOVED=no, or CLEAN=yes
L rebase W                                                       expect: MOVED=no, or MOVED=yes and BASE=
L squash W                                                       expect: nothing to squash
L kc-src                                                         expect: KC_SRC=/tmp/keycloak, KC_TAG=<KEYCLOAK_VERSION>
L --dry-run teardown W                                           read the plan
L gate W 3                                                       expect: FAIL:gate, missing variant(state: pending) cause.md plan.md
L teardown W                                                     expect: removed: ..., NEXT=, the namespace and checkout commands
NEXT line                                                        (X)  expect: removed: node:..., docker:..., IMAGES=removed
```

After the run: `W/evidence/master/INVENTORY.txt` lists namespace, CRDs, secret, release, Keycloak CR, realm
and image; `W/agent-timings.md` has one `script:*` row per intake, tools, build, install, upgrade, tests,
rebase and teardown run; `W/master-src` and `W/image` are gone; `docker image ls` has no lane-smoke tag; the user runs the
printed namespace delete, then the printed checkout commands in their own terminal.
