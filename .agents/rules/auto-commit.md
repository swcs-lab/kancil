# Rule: End-of-Task Verify & Auto Commit

1. **Verify Before Committing**:
   - Always run `./.agents/scripts/verify.sh` and confirm 0 errors before committing.

2. **Auto Commit via `.agents/scripts/auto_commit.sh`**:
   - Write a descriptive conventional commit message (`type: subject`) to `.agents/scripts/COMMIT_MSG`.
   - Run `bash .agents/scripts/auto_commit.sh` to stage all changes, commit, remove `COMMIT_MSG`, and refresh `hot-reload.key` for `air`.

3. **Never Push Automatically**:
   - Only run `git push` when the user explicitly requests it.
