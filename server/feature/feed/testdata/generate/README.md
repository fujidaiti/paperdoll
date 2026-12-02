# Rule generator cases

`TestGenerateRules` runs each case in this directory. It generates rules from
the marks on the page and compares them with the expected rules.

A case is a txtar file with these sections:

| Section                | Holds                                                                      |
| ---------------------- | -------------------------------------------------------------------------- |
| `page.html`            | A simplified page.                                                         |
| `marks.json`           | The marks that a user makes on the page.                                   |
| `rules.json`           | The rules that the generator must return.                                  |
| `marks-reordered.json` | Optional. The same marks in another order, which must give the same rules. |

`page.html` is already simplified, so a bug in the simplifier does not fail
these cases. Each element has its node ID in `data-id`, and the ID must be its
position in document order, counted from `<body>` as 0. A text takes an ID too,
without the attribute. Whitespace between elements and inside texts is ignored,
so the page may be indented.

The expected rules are written by hand, and `-update` does not change them.
