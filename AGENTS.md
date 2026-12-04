# Project Agent Rules

## Push And Workflow Verification

- When pushing changes in this project, use `git push origin <branch>` for the project remote unless the user explicitly asks otherwise.
- After every push, use `gh` to read the GitHub Actions workflow results for the pushed commit.
- If any workflow fails, inspect the failed job and step logs with `gh run view --log-failed`, identify the root cause, fix it, commit, and push again.
- Repeat the check/fix/push loop until the relevant workflows for the pushed commit complete successfully, or until a failure requires user input or external access that is not available.
- Report the final workflow status, commit hash, and any unresolved blocker to the user.

## Upstream Merge Checks

- Enable `git config --local rerere.enabled true` before merging, and review any reused resolution with `git rerere diff` and `git diff --cached` before committing.
- When a merge changes a Go method signature, check all callers, including test doubles and build-tagged tests. Remove imports left over from discarded conflict hunks.
- Reproduce backend lint from `backend/` with `golangci-lint run --timeout=30m` using the version pinned in `.github/workflows/backend-ci.yml`. Fix compilation errors at their source and limit any lint exception to the confirmed rule and file.
