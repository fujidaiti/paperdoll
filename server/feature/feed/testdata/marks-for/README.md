# Marks-for cases

`TestMarksFor` runs each case in this directory. Given saved rules, it builds
the marks that a user would make to get what the rules find, which is what a new
selector editor starts with. It then generates rules from those marks again.

A case is a txtar file with these sections:

| Section            | Holds                                                                                                                       |
| ------------------ | --------------------------------------------------------------------------------------------------------------------------- |
| `page.html`        | A simplified page.                                                                                                          |
| `rules.json`       | The saved rules.                                                                                                            |
| `marks.json`       | The marks that must be built from the rules.                                                                                |
| `regenerated.json` | Optional. The rules generated from the marks, when they differ from `rules.json`. Without it, they must equal `rules.json`. |

`page.html` is already simplified, so a bug in the simplifier does not fail
these cases. Each element has its node ID in `data-id`, and the ID must be its
position in document order, counted from `<body>` as 0. A text takes an ID too,
without the attribute. Whitespace between elements and inside texts is ignored,
so the page may be indented.

The expected outputs are written by hand, and `-update` does not change them.
