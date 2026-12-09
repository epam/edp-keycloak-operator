#!/usr/bin/env python3
"""PreToolUse hook for the lane skill (Bash tool).

Deny: namespace deletes, deletes and uninstalls in protected namespaces, CRD deletes, git push, gh pr create,
gh issue comment.
Ask: make with a target of PROMPT_TARGETS.
Every other command goes to the normal permission rules: in the sandbox with autoAllowBashIfSandboxed it runs
without a prompt. The sandbox confines files, not the cluster: the denies are the cluster brake.
Values: .claude/skills/lane/scripts/lib/env.sh. Without it every kubectl delete and helm uninstall is denied.
Scope: the Bash command text only. Commands inside a script file the command runs are not matched; deletes in
another item's namespace are allowed.
"""
import json
import re
import sys
from pathlib import Path

ROOT_PATH = Path(__file__).resolve().parents[2]
ENV_FILE = ROOT_PATH / ".claude/skills/lane/scripts/lib/env.sh"


def env_values(name):
    try:
        text = ENV_FILE.read_text()
    except OSError:
        return []
    match = re.search(rf"^{name}=\((.*)\)$", text, re.M)
    return match.group(1).split() if match else []


ENV_READABLE = ENV_FILE.is_file()
PROMPT_TARGETS = env_values("PROMPT_TARGETS")
PROTECTED_NS = env_values("PROTECTED_NS")

DENY = [
    (r"\bkubectl\b.*\bdelete\s+(?:ns|namespace|namespaces)\b", "a namespace delete is the user's command"),
    (r"\bkubectl\b.*\bdelete\s+crd\b", "CRDs are shared by every item"),
    (r"\bgit(?:\s+-[Cc]\s+\S+|\s+--?[\w-]+(?:=\S*)?)*\s+push\b", "the user pushes"),
    (r"\bgh pr create\b", "the user opens the PR"),
    (r"\bgh issue comment\b", "the user posts the comment"),
]
for ns in PROTECTED_NS:
    DENY.append((rf"\bkubectl\b(?=.*\bdelete\b).*(?:-n|--namespace)[= ]{re.escape(ns)}\b", f"namespace {ns} is protected"))
    DENY.append((rf"\bhelm\b(?=.*\buninstall\b).*(?:-n|--namespace)[= ]{re.escape(ns)}\b", f"namespace {ns} is protected"))
if not ENV_READABLE:
    DENY.append((r"\bkubectl\b.*\bdelete\b", f"{ENV_FILE} is unreadable; deletes are blocked"))
    DENY.append((r"\bhelm\b.*\buninstall\b", f"{ENV_FILE} is unreadable; uninstalls are blocked"))

ASK = []
if PROMPT_TARGETS:
    targets = "|".join(re.escape(t) for t in PROMPT_TARGETS)
    ASK.append((rf"\bmake\b.*\s(?:{targets})(?=\s|$)", "the make target touches the cluster, a registry or the network"))


def decide(command):
    for decision, rules in (("deny", DENY), ("ask", ASK)):
        for pattern, reason in rules:
            if re.search(pattern, command):
                return decision, reason
    return None, None


def main():
    payload = json.load(sys.stdin)
    if payload.get("tool_name") != "Bash":
        return
    command = payload.get("tool_input", {}).get("command", "").strip()
    decision, reason = decide(command)
    if decision is None:
        return
    print(json.dumps({
        "hookSpecificOutput": {
            "hookEventName": "PreToolUse",
            "permissionDecision": decision,
            "permissionDecisionReason": reason,
        }
    }))


if __name__ == "__main__":
    main()
