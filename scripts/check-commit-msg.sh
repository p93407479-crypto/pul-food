#!/usr/bin/env sh
set -eu

msg_file="$1"
subject="$(head -n 1 "$msg_file" | tr -d '\r')"

# Allow git-generated merge, revert, fixup, and squash commits.
case "$subject" in
  "Merge "*|"Revert "*|"fixup! "*|"squash! "*)
    exit 0
    ;;
esac

pattern='^\[(feat|fix|hotfix|contract|docs|refactor|test|chore|perf)\](\(PUL-[1-9][0-9]*\))?: [a-z].*[^.]$'

if printf '%s\n' "$subject" | grep -Eq "$pattern"; then
  exit 0
fi

cat >&2 <<EOF
Invalid commit message:
  $subject

Expected format (see pul-docs/guidelines/commits.md):
  [type](PUL-<№>): <short english description>
  [type]: <short english description>   (for minor changes without an issue)

Allowed types: feat, fix, hotfix, contract, docs, refactor, test, chore, perf
Rules: lowercase English description, no trailing period.

Examples:
  [feat](PUL-12): add ingredient search by name
  [chore](PUL-4): configure repository and quality gate
  [docs]: fix typo in readme
EOF
exit 1
