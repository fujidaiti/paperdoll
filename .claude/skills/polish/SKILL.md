---
name: polish
description: Review changes to the system's design, docs, code, and tests, and apply the improvements on your own judgment, without asking for approval. Use this skill in two cases. (1) The user asks you to review local changes or a PR and also wants them improved, e.g. "review and fix", "polish this PR", "clean up my changes". (2) You have finished making changes yourself, whatever their kind, such as a feature, a bug fix, a refactoring, or a documentation update. Always run this skill as a self-check before you report the results to the user or open a PR, even if nobody asked for a review. The review is heavy, so run this skill once when the whole task is complete, not after every edit, and do not run it again for minor follow-up changes. If the user only wants review comments, use the `review` skill instead.
---

# Polish

Get another view of the changes with the `review` skill, then check them against the project principles again and improve them where needed. The _caller_ (who assigned the task to you) expects finished work, not a list of suggestions to approve. Therefore, make the decisions yourself, and involve the caller only in issues that you cannot settle.

## Workflow

1. **Identify the changes.** Use the changes that the caller specified, or the ones you have just made if this is a self-check. For a PR, make sure that its branch is checked out, because you will edit the files.
2. **Review.** Run the `review` skill on the changes. Start it with the Skill tool instead of reading its files, because some of them are only for the reviewer.
3. **Take a second look.** After the review ends and before you edit anything, read the relevant principles again, even if you have read them before. See [Taking a second look](#taking-a-second-look).
4. **Make the improvements, if any,** then run the checks that cover them, such as static analysis and tests.
5. **Report.** See [Report](#report).

## Taking a second look

The goal is to make sure that the changes follow the project principles, not to address the review comments. The comments are there to help you see the changes from another view. They are neither instructions nor a complete list of problems. Therefore, do not go through them one by one to judge whether each is correct or should be applied. If you did, you would miss the problems that the reviewer did not mention.

Instead, look at the changes as a whole again with the comments in mind. Ask yourself:

- Do the changes follow the principles, including the parts that no comment mentions?
- What did I overlook or underestimate? Does it also affect other parts of the changes?
- Is there a better way to achieve the purpose of the changes?

If the changes already follow the principles, leave them as they are. This is a normal result, even if the reviewer made comments. Do not change something only to show that you took a second look.

Otherwise, make the improvements that the principles call for, in the way that you consider best. They may differ from what the reviewer suggested. The size of an improvement is not a reason to ask the caller.

Leave an issue to the caller only if you cannot determine the right direction. For example, it requires a change to the requirements, or a choice between options that depends on the caller's priorities. Do not stop to ask. Finish the other improvements first, and include the issue in the report.

## Report

Report only the issues that remain: the ones you left to the caller, and any checks that still fail. For each issue, explain the problem and give your opinion on how to resolve it. If nothing remains, say so in one sentence.

Do not list the review comments or the improvements you made. The caller needs to know what requires their attention, and the other details would make that harder to find.

If this is a self-check, include the remaining issues in your report on the original task instead of writing a separate one.
