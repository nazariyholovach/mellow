#!/usr/bin/env bash
# PreToolUse hook: blocks opening or retargeting a pull request into the main branch.

protected="main"

command=$(jq -r '.tool_input.command // ""')
gh_pr='gh[[:space:]]+pr[[:space:]]+(create|edit)'
base="(--base|-B)[=[:space:]]*[\"']?${protected}([^[:alnum:]_./-]|\$)"

if [[ $command =~ $gh_pr && $command =~ $base ]]; then
  echo "Pull requests into \`${protected}\` are not allowed. Use \`dev\` as the base." >&2
  exit 2
fi
