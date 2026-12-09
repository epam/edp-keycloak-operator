# msgcheck: a commit message file against the mechanical rules of references/git-history.md "Message".
# The word rules (user-facing terms, one fact per bullet) stay with the Lead.

msgcheck_help() {
  cat <<EOF
lane.sh msgcheck <file>
  Subject: type(scope): summary or type: summary, type one of $MSG_TYPES, no period, at most 100 characters.
  Line 2 empty. Body: 2 to 5 "- " bullets; a line starting with two spaces continues a bullet; lines at most
  120 characters. Footer lines allowed: BREAKING CHANGE: (its value continues up to an empty line),
  Signed-off-by:. No Co-authored-by trailer.
  Prints MSG=OK, or FAIL:msg with one line per broken rule.
EOF
}

# The same list: .github/workflows/pr.yaml "Check Commit Format", .chglog/config.yml, CONTRIBUTING.md.
MSG_TYPES="feat fix docs style refactor perf test chore build ci revert"

cmd_msgcheck() {
  case "${1:-}" in -h|--help) msgcheck_help; return 0;; esac
  local f=${1:-}
  [ -f "$f" ] || usage "lane.sh msgcheck <file>"
  local errs="" n=0 bullets=0 breaking=0 line subject types
  types=$(printf '%s' "$MSG_TYPES" | tr ' ' '|')
  while IFS= read -r line || [ -n "$line" ]; do
    n=$((n + 1))
    if [ $n = 1 ]; then
      subject=$line
      [[ $subject =~ ^($types)(\([a-z0-9-]+\))?!?:\ [^\ ] ]] || errs="$errs"$'\n'"subject: not 'type(scope): summary' with type in: $MSG_TYPES"
      [[ $subject != *. ]] || errs="$errs"$'\n'"subject: ends with a period"
      [ ${#subject} -le 100 ] || errs="$errs"$'\n'"subject: ${#subject} characters (> 100)"
      continue
    fi
    [ ${#line} -le 120 ] || errs="$errs"$'\n'"line $n: ${#line} characters (> 120)"
    if [ $n = 2 ]; then [ -z "$line" ] || errs="$errs"$'\n'"line 2: not empty"; continue; fi
    # A BREAKING CHANGE value continues up to the next empty line.
    if [ "$breaking" = 1 ] && [ -n "$line" ]; then continue; fi
    breaking=0
    case "$line" in
      "- "*) bullets=$((bullets + 1));;
      "BREAKING CHANGE: "*) breaking=1;;
      "  "*|""|"Signed-off-by: "*) ;;
      [Cc]o-[Aa]uthored-[Bb]y:*) errs="$errs"$'\n'"line $n: co-author trailer";;
      *) errs="$errs"$'\n'"line $n: not a bullet, a continuation or a footer";;
    esac
  done <"$f"
  [ "$bullets" -ge 2 ] && [ "$bullets" -le 5 ] || errs="$errs"$'\n'"body: $bullets bullets (2 to 5)"
  [ -n "$errs" ] || { say "MSG=OK"; return 0; }
  fail msg "${errs#$'\n'}"
}
