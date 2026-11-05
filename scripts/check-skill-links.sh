#!/usr/bin/env bash
# Skill-link guard: every repo-owned skill under .agents/skills/ must have a
# symlink twin in .claude/skills/ (Claude-Code discoverability; single source
# of truth — the symlink never carries content). Fail with the missing links.
set -euo pipefail
cd "$(dirname "$0")/.."
missing=0
for d in .agents/skills/*/; do
  name=$(basename "$d")
  if [ ! -L ".claude/skills/$name" ]; then
    echo "skill-link: .claude/skills/$name is not a symlink into .agents/skills (run: ln -sfn ../../.agents/skills/$name .claude/skills/$name)" >&2
    missing=1
  fi
done
exit "$missing"
