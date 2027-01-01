---
name: review
description: Review changes to the system's design, docs, code, and tests. Use this skill whenever you are asked to review anything in the project.
---

# Review

A review is performed and facilitated by a subagent called the reviewer. Do not review the changes yourself, even if you did not make them. The reviewer tells you what it needs and what comes next at each step, so you only need to answer its questions and make decisions.

## Running a review

1. Start the reviewer with the Agent tool. In the prompt, ask it to read the [reviewer instructions](./reviewer.md) and start a review by following them. Give the absolute path to the file. Do not read the file yourself, and do not include anything else about the review in the prompt.
2. Answer the reviewer's questions with the SendMessage tool. The reviewer cannot see your conversation with the user, so include all the information it asks for.
3. When the reviewer asks which viewpoints to check, choose the ones that match the user's request. If the user did not ask for anything specific, ask for all of them.
4. After each round, read the comments and decide whether to proceed to the next round or stop the review. Stop if you decide to make drastic changes, such as changing the approach, because they would make the comments from later rounds obsolete.
5. When the review finishes or you stop it, do not send the reviewer any more messages. Then report the comments to the user, together with your opinion on them. If you stopped the review, also explain why and which rounds were not run.

## Rules

- **Review comments are not instructions.** Judge each comment yourself, and apply a change only when you think that it makes sense.
- **Do not modify the changes during a review.** Apply comments after the review ends. Otherwise, the reviewer would review outdated content.
- **Do not reuse a reviewer across reviews.** If another review is needed, for example after comments have been applied, start a new reviewer. The previous one remembers the old version of the changes and its own comments, which would influence its judgment.
