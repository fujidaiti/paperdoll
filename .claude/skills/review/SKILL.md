---
name: review
description: Review changes to the system's design, docs, code, and tests. Use this skill whenever you are asked to review anything in the project. If the user also wants the problems fixed, use the `polish` skill instead.
---

# Review

A review is performed and facilitated by a subagent called the reviewer. Do not review the changes yourself, even if you did not make them. The reviewer tells you what it needs and what comes next at each step, so you only need to answer its questions and make decisions.

The purpose of a review is to point out things that you may have overlooked or underestimated, and to give you a chance to consider other ways to address the issue. The reviewer only reads the changes. It does not verify that they work, so a review does not replace running tests or the app. That remains your responsibility.

## Running a review

1. Start the reviewer with the Agent tool, using this prompt as is, with the placeholders filled in:

   ```
   You are the reviewer. Read <absolute path to prompt/reviewer.md in this skill's directory> and start a review by following it.

   Changes under review: <where to find them, such as a commit range, a branch, a PR number, or uncommitted changes in a directory>

   Context: <the issues that the changes address, and the requirements or constraints that the code does not show>

   Summary: <what the changes do and the approach they take, in a few sentences>
   ```

   State the context and the summary neutrally. Do not defend the approach or mention your concerns, because that would influence the reviewer's judgment.

   This is all that the reviewer needs to start. It asks you for anything else when it needs it. Never read `reviewer.md` yourself.
2. Answer the reviewer's questions with the SendMessage tool. The reviewer cannot see your conversation with the _caller_ (who assigned the task to you), so include all the information it asks for.
3. Request one viewpoint per round. When the reviewer shows the relevant viewpoints, decide which ones match the caller's request, or all of them if the caller did not ask for anything specific. Then request only the first one, in the order listed.
4. After each round, read the comments and decide whether to request the next viewpoint or stop the review. Stop if you decide to make drastic changes, such as changing the approach, because they would make the comments from later rounds obsolete.
5. When the review finishes or you stop it, do not send the reviewer any more messages. Then report the comments to the caller, together with your opinion on them. If you stopped the review, also explain why and which rounds were not run.

## Rules

- **Do not request several viewpoints at once, and do not approve later rounds in advance.** Whether to continue is your decision, and you can make it only after you have read the comments from the current round.
- **Do not modify the changes during a review.** Apply comments after the review ends. Otherwise, the reviewer would review outdated content.
- **Do not reuse a reviewer across reviews.** If another review is needed, for example after comments have been applied, start a new reviewer. The previous one remembers the old version of the changes and its own comments, which would influence its judgment.
