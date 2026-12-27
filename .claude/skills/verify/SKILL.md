---
name: verify
description: Checks a finished change in go-games-site before reporting it done - git hooks, reviewer subagents, and trying the feature in the running app at phone and desktop widths. Use before saying any code change is complete.
---

# Verify a change

Work through these steps in order. Fix failures before moving on.

1. Run the git hooks (managed by `prek`, a `pre-commit` replacement) on the changed files:

   ```
   prek run --files $(git diff --name-only)
   ```

2. For significant Go work, spawn the `go-code-reviewer` subagent. For significant TypeScript/React work, spawn the `ui-reviewer` subagent. Spawn both in parallel if both apply. Wait for their results and address important findings.

3. If the change affects what a user sees or an API the UI calls, start the app with `make run-ui-backend` and `make run-ui-frontend` (both as background commands), then use the chrome skill on `http://localhost:5173`. Skip this step for internal changes the tests already cover.
   - Try the feature you built.
   - For UI changes, screenshot each changed screen at 360px wide and at desktop width. Compare each screenshot against `.claude/rules/ui.md` (carved vs metal text, no rounded corners, no horizontal scroll, touch target size), fix what is wrong, and screenshot again until it matches.
   - If you changed shared code (auth, lobby, navigation, shared components), smoke test register, sign in, view profile and start a game lobby.

4. Stop any servers you started.
