# Agent rules

## Git rules

### Commits

- Never run `git commit` unless the user explicitly tells you to commit.
- Never add co-author trailers or tool/AI attribution to commit messages.
- Use `<area>: <what changed>`: `app-ui:` for app UI, `app:` for Go backend,
  and `frontend:` for other frontend code.
- When work is finished and tested, say:
  `Good point to commit: <files>, suggested message: <message>` and wait.

### Branches

- Keep all related work for one cohesive feature set on the same branch,
  including follow-up fixes and implementation iterations.
- Create a separate branch only for a different, unrelated feature set.
- Ask before creating or switching branches, unless the user explicitly
  directs you to a specific existing branch.
- After completing an independent feature set, suggest returning to the
  previous branch and wait for approval.

### Remote and merging

- Never push, create a pull request, or merge unless the user explicitly asks.
- Never run destructive Git commands (including `reset --hard`, force push,
  `clean`, or checkout over local changes) without explicit approval.

See [QWEN.md](QWEN.md) for project and task workflow rules.
