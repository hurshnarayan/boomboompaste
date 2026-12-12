# Agent rules

## Explicit approval
- Any listed action that requires approval may proceed only when the user explicitly asks for that action.
- The user may explicitly approve an action in the current or a later instruction; otherwise, stop and ask before proceeding.

## Build and installation
- The app name is `Sizzie`; always install the macOS application as `/Applications/Sizzie.app`.
- After any app or frontend change, build the app, copy it to `/Applications/Sizzie.app`, and relaunch it so it is ready for testing.
- Run the relevant tests and frontend lint/build checks before the install/relaunch step.

# Git rules

## Commits
- Never run `git commit` unless the user explicitly tells you to commit.
- Never add yourself as a co-author. Do not include "Co-authored-by", "Signed-off-by", tool, or AI mentions in commit messages.
- Commit messages must use the format `<area>: <what changed>`.
  - `app-ui:` for UI work
  - `app:` for backend Go work
  - `frontend:` for other frontend code
- When work is finished and tested, say:
  `Good point to commit: <files>, suggested message: <message>`
  and wait for instructions.

## Branches
- Do all feature and bug work on a separate branch:
  - Features: `feat/<short-name>`
  - Fixes: `bug-fix/<short-name>`
- Ask before creating or switching branches. Only proceed after explicit approval.
- When a feature or fix is complete, suggest returning to the previous branch and wait for approval.

## Remote and merging
- Never push, create a pull request, or merge unless the user explicitly asks.
- Never run destructive Git commands, including `reset --hard`, force push, `clean`, or `checkout` over changes, without explicit approval.
