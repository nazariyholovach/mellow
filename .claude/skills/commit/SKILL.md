---
name: commit
description: Commit the currently staged changes
disable-model-invocation: true
---

Commit exactly what is staged, nothing else. Unstaged and untracked changes stay as they are: never
run `git add`, `git commit -a`, or `git stash`, and never push.

## Message

`[scope] Description`

The description is 3-8 words, imperative, capitalized, with no trailing period. It says what the
change does, not which files it touched.

| Scope       | Covers                                      |
| ----------- | ------------------------------------------- |
| `api`       | changes inside `apps/api`                   |
| `web`       | changes inside `apps/web`                   |
| `docs`      | documentation                               |
| `workspace` | monorepo and shared workspace configuration |
| `deps`      | dependencies, package upgrades              |
| `infra`     | infrastructure, Docker, deployment          |
| `ci`        | CI pipelines and automation workflows       |

Every commit has exactly one scope, never a list like `[api, infra]`. When a file could fit two
scopes, choose by what the change is for: a `compose.yaml` edit is `infra` even when it only serves
the API.

## Steps

1. Read what is staged with `git diff --cached`. If nothing is, say so and stop.

2. Give each staged file one scope and group the files by scope.

3. With one group, commit it:

   ```bash
   git commit -m "[api] Add auth_sessions queries"
   ```

4. With several groups, make one commit per scope. For each group, set the rest of the index aside
   as a patch, commit, then put the rest back. This keeps partially staged files intact, which
   `git commit -- <paths>` does not.

   ```bash
   git diff --cached --binary -- <paths of the other groups> > "$TMPDIR/rest.patch"
   git restore --staged -- <paths of the other groups>
   git commit -m "[api] Add auth_sessions queries"
   git apply --cached "$TMPDIR/rest.patch"
   ```

## Output

Reply with the commit messages you created, one per line, and nothing else.
