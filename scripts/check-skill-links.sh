#!/usr/bin/env bash
# Skill-link guard: .claude/skills must be a single symlink to
# ../.agents/skills (Claude-Code discoverability with a single source of
# truth — the link never carries content, and every .agents/skills entry is
# discoverable through it by construction).
set -euo pipefail
cd "$(dirname "$0")/.."
if [ "$(readlink .claude/skills 2>/dev/null || true)" != "../.agents/skills" ]; then
  echo "skill-link: .claude/skills is not a symlink to ../.agents/skills (run: rm -rf .claude/skills && ln -s ../.agents/skills .claude/skills)" >&2
  exit 1
fi
