---
name: polish
description: Review changes to the system's design, docs, code, and tests, and apply the improvements on your own judgment, without asking for approval. Use this skill in two cases. (1) The user asks you to review local changes or a PR and also wants the problems fixed, e.g. "review and fix", "polish this PR", "clean up my changes". (2) You have implemented a feature or fixed a bug yourself. Always run this skill as a self-check before you report the results to the user or open a PR, even if nobody asked for a review. The review is heavy, so run this skill once when the whole task is complete, not after every edit, and do not run it again for minor follow-up changes. If the user only wants review comments, use the `review` skill instead.
---

# Polish

Review the changes with the `review` skill, then improve them based on the comments. The _caller_ (who assigned the task to you) expects finished work, not a list of suggestions to approve. Therefore, make the decisions yourself, and involve the caller only in issues that you cannot settle.

## Workflow

1. **Identify the changes.** Use the changes that the caller specified, or the ones you have just made if this is a self-check. For a PR, make sure that its branch is checked out, because you will edit the files.
2. **Review.** Run the `review` skill on the changes. Ask for all relevant viewpoints unless the caller asked for specific ones. Skip its final step of reporting the comments to the caller, and continue with the next step here instead.
3. **Decide what to do with each comment.** See [Decisions](#decisions).
4. **Apply the improvements,** then run the checks that cover them, such as static analysis and tests.
5. **Review again only if needed.** If you stopped the review early or made drastic changes, such as changing the approach, go back to step 2, because the earlier comments no longer cover the current content. Do not repeat the review for minor edits, and do not review more than three times in total.
6. **Report.** See [Report](#report).

## Decisions

Review comments are suggestions, not instructions. The reviewer knows only the purpose and the summary that you gave it, so it can be wrong. Check each comment against the project principles and the requirements of the task, and then choose one of the following:

- **Apply** it if it is valid and the right direction is clear. This includes large changes. The size of a change is not a reason to ask the caller.
- **Discard** it if it is wrong, conflicts with the principles or the requirements, or does not justify the complexity it adds.
- **Leave it to the caller** if it is valid but you cannot determine the right direction. For example, it requires a change to the requirements, or a choice between options that depends on the caller's priorities. Do not stop to ask. Finish the other improvements first, and include the issue in the report.

Do not commit or push the improvements unless the caller asked for it or it is already part of your task.

## Report

Report only the issues that remain: the ones you left to the caller, and any checks that still fail. For each issue, explain the problem and give your opinion on how to resolve it. If nothing remains, say so in one sentence.

Do not list the comments you received, the improvements you applied, or the comments you discarded. The caller needs to know what requires their attention, and the other details would make that harder to find.

If this is a self-check, include the remaining issues in your report on the original task instead of writing a separate one.
