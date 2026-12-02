# Selector editor cases

Each case in this directory gives marks on a page, and runs in one of two tests,
depending on its expected output:

- `TestEditorState` runs a case with `state.json`. It generates rules from the
  marks and compares what they find on the page with the expected state.
- `TestResolveMarks` runs a case with `error.txt`. It checks that the marks are
  rejected as invalid, with the expected message.

A case is a txtar file with these sections:

| Section      | Holds                                                                    |
| ------------ | ------------------------------------------------------------------------ |
| `page.html`  | A simplified page.                                                       |
| `marks.json` | The marks that a user makes on the page.                                 |
| `state.json` | The found posts, the excluded posts and the preview that the rules give. |
| `error.txt`  | The error message for invalid marks. Surrounding whitespace is ignored.  |

`page.html` is already simplified, so a bug in the simplifier does not fail
these cases. Each element has its node ID in `data-id`, and the ID must be its
position in document order, counted from `<body>` as 0. A text takes an ID too,
without the attribute. Whitespace between elements and inside texts is ignored,
so the page may be indented.

The expected outputs are written by hand, and `-update` does not change them.
