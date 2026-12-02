# Post body cases

`TestBodyText` runs each case in this directory. It takes the body text of the
only child of `<body>`, as the extraction does for the body field of a post, and
compares it with the expected text.

A case is a txtar file with these sections:

| Section     | Holds                                                           |
| ----------- | --------------------------------------------------------------- |
| `page.html` | A simplified page whose `<body>` has exactly one child.         |
| `want.txt`  | The body text of that child. Surrounding whitespace is ignored. |

`page.html` is already simplified, so a bug in the simplifier does not fail
these cases. Each element has its node ID in `data-id`, and the ID must be its
position in document order, counted from `<body>` as 0. A text takes an ID too,
without the attribute. Whitespace between elements and inside texts is ignored,
so the page may be indented.

The expected text is written by hand, and `-update` does not change it.
