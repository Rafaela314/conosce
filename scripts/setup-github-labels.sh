#!/usr/bin/env bash
# One-time setup: create GitHub labels for the agent workflow.
# Requires: gh CLI authenticated against this repo.
set -euo pipefail

create_label() {
  local name="$1"
  local color="$2"
  local description="$3"
  if gh label list --json name --jq ".[].name" | grep -qx "$name"; then
    echo "label exists: $name"
  else
    gh label create "$name" --color "$color" --description "$description"
    echo "created: $name"
  fi
}

create_label "agent-ready" "0E8A16" "Ready for agent pickup"
create_label "needs-spec" "FBCA04" "Needs clearer spec before agent work"
create_label "agent-in-progress" "1D76DB" "Agent is working on this"
create_label "pr-opened" "5319E7" "PR opened by agent"

echo "Done."
