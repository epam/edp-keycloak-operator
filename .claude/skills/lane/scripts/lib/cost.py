#!/usr/bin/env python3
"""Token use and list-price cost of one lane item, from the Claude Code transcripts.

usage: python3 -I cost.py <projects-dir> <agent-id> ...
Sessions: every session whose subagents/ holds one of the agent ids. Rows: the session's Lead and every
subagent of that session, nested ones included. A session that also ran other work counts that work too.
Usage is counted once per API response: a response written as several transcript lines repeats its usage.
"""
import collections
import glob
import json
import os
import sys

# USD per million tokens: input, 5m cache write, 1h cache write, cache read, output.
PRICES = {
    "claude-fable-5-2": (8, 10, 16, 0.20, 40),
    "claude-opus-5-5": (4, 5, 8, 0.20, 20),
    "claude-sonnet-5-5": (2, 2.5, 4, 0.10, 10),
    "claude-haiku-5-5": (0.10, 0.125, 0.20, 0.01, 0.50),
}
KEYS = ("req", "in", "w5", "w1", "cr", "out")


def usage(path):
    """Billing-class totals per model of one transcript."""
    responses = {}
    with open(path) as f:
        for line in f:
            try:
                m = json.loads(line)
            except json.JSONDecodeError:
                continue
            msg = m.get("message") or {}
            if m.get("type") != "assistant" or not msg.get("id") or msg.get("model") in (None, "<synthetic>"):
                continue
            responses[msg["id"]] = (msg["model"], msg.get("usage") or {})
    out = collections.defaultdict(collections.Counter)
    for model, u in responses.values():
        cc = u.get("cache_creation")
        t = out[model]
        t["req"] += 1
        t["in"] += u.get("input_tokens", 0)
        t["w5"] += cc.get("ephemeral_5m_input_tokens", 0) if cc else u.get("cache_creation_input_tokens", 0)
        t["w1"] += cc.get("ephemeral_1h_input_tokens", 0) if cc else 0
        t["cr"] += u.get("cache_read_input_tokens", 0)
        t["out"] += u.get("output_tokens", 0)
    return out


def cost(model, t):
    p = PRICES.get(model)
    if p is None:
        return None
    return sum(t[k] * price for k, price in zip(KEYS[1:], p)) / 1e6


def sessions(projects, ids):
    found = set()
    for aid in ids:
        for path in glob.glob(os.path.join(glob.escape(projects), "*", "*", "subagents", f"agent-{aid}.jsonl")):
            found.add(os.path.dirname(os.path.dirname(path)))
    return sorted(found)


def rows(session):
    yield "lead", session + ".jsonl"
    for meta_path in sorted(glob.glob(os.path.join(glob.escape(session), "subagents", "agent-*.meta.json"))):
        with open(meta_path) as f:
            meta = json.load(f)
        label = f"d{meta.get('spawnDepth', '?')} {meta.get('description', '?')}"
        yield label, meta_path[: -len(".meta.json")] + ".jsonl"


def main(argv):
    if len(argv) < 2:
        print(__doc__.strip(), file=sys.stderr)
        return 3
    projects, ids = argv[0], argv[1:]
    found = sessions(projects, ids)
    if not found:
        print(f"FAIL:cost no transcript of agents {' '.join(ids)} under {projects}")
        return 1
    grand = collections.Counter()
    unpriced = set()
    for session in found:
        print(f"session {os.path.basename(session)}")
        for label, path in rows(session):
            if not os.path.isfile(path):
                continue
            for model, t in usage(path).items():
                c = cost(model, t)
                if c is None:
                    unpriced.add(model)
                else:
                    grand["usd"] += c
                for k in KEYS:
                    grand[k] += t[k]
                usd = "n/a" if c is None else f"{c:.2f}"
                print(f"  {label[:44]:44} {model:18} req {t['req']:4} in {t['in']:6} w5m {t['w5']:8} "
                      f"w1h {t['w1']:8} read {t['cr']:10} out {t['out']:7} ${usd}")
    total_in = grand["in"] + grand["w5"] + grand["w1"] + grand["cr"]
    print(f"total ${grand['usd']:.2f} at list price; {grand['req']} requests; input {total_in} "
          f"(cache read {grand['cr'] * 100 // max(total_in, 1)}%); output {grand['out']}")
    if unpriced:
        print(f"no price for: {' '.join(sorted(unpriced))} (not in the total)")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
