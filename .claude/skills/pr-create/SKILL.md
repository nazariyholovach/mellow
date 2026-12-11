---
name: pr-create
description: Open a pull request from the current branch into dev
argument-hint: '[-c]'
disable-model-invocation: true
---

Open a pull request from the current branch into `dev`. Another temporary branch is a valid base
when the user asks for it; `main` never is. Commit nothing: the PR contains what is already
committed.

## Title

`[scope] Description`

The description is 3-8 words, imperative, capitalized, with no trailing period. It says what the PR
does as a whole, not what each commit did.

| Scope       | Covers                                      |
| ----------- | ------------------------------------------- |
| `api`       | changes inside `apps/api`                   |
| `web`       | changes inside `apps/web`                   |
| `docs`      | documentation                               |
| `workspace` | monorepo and shared workspace configuration |
| `deps`      | dependencies, package upgrades              |
| `infra`     | infrastructure, Docker, deployment          |
| `ci`        | CI pipelines and automation workflows       |

The title names only the scopes that make up a major part of the PR. That is usually one. An
end-to-end feature with substantial work on both sides takes two, like `[api, web]`. Side changes
never earn a scope: an api feature that also touches a few lines of docs is still `[api]`.

## Description

Use this template. Drop the Screenshots and Database Schema sections when they do not apply.

```markdown
## 🚀 Summary

One or two sentences on what this PR introduces or improves.

## ✨ Changes

- The most important changes, by functionality and user-facing behavior.
- Concise: not every small change belongs here.

## 📸 Screenshots

<p align="center">
  <!-- Add screenshots here -->
</p>

## 💾 Database Schema

A Mermaid ER diagram of the new or significantly changed tables and their relationships.
```

- **Screenshots** stays only when the PR changes the UI. Keep the images inside the
  `<p align="center">` wrapper, leave the comment as the placeholder, and ask the user to add a few
  meaningful screenshots.
- **Database Schema** stays only for major database changes.

## Assignee

Always `@me`.

## Labels

| Label      | Use when the PR                                          |
| ---------- | -------------------------------------------------------- |
| `feat`     | adds a new feature or user-facing behavior               |
| `fix`      | fixes a bug or broken behavior                           |
| `refactor` | restructures or cleans up code without changing behavior |
| `chore`    | updates tooling, build config, or CI/CD workflows        |
| `deps`     | updates or adds project dependencies                     |
| `docs`     | updates documentation or comments only                   |
| `test`     | adds or updates automated tests                          |
| `breaking` | introduces a breaking API or database schema change      |

Most PRs get exactly one label, the one that says what the PR is. Two cases add a second:

- Any dependency added or upgraded, even one small library, adds `deps`.
- A change that breaks an API or a database schema adds `breaking`, most often next to `refactor`.

## Steps

1. Check the branch with `git branch --show-current`. On `dev` or `main`, say so and stop.

2. Read the whole PR with `git log dev..HEAD` and `git diff dev...HEAD`. With no commits, say so and
   stop.

3. Push the branch and open the PR:

   ```bash
   git push -u origin HEAD
   gh pr create --base dev --title "[api] Add email verification" --body "$(cat <<'EOF'
   ...
   EOF
   )" --assignee @me --label feat
   ```

4. With `-c` in `$ARGUMENTS`, clean up after the PR is open: switch back to `dev` and delete the
   local branch. Use `-d`, never `-D`.

   ```bash
   git switch dev
   git branch -d <branch>
   ```

## Output

Reply with the PR URL, and nothing else.
