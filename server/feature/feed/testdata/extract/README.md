# Extraction cases

`TestExtractPosts` runs each case in this directory. It extracts the posts from
the page with the rules and compares them with the expected posts.

A case is a txtar file with these sections:

| Section      | Holds                                                    |
| ------------ | -------------------------------------------------------- |
| `page.html`  | A simplified page.                                       |
| `rules.json` | The rules to extract the posts with.                     |
| `posts.json` | The posts that must be extracted, after merging by link. |

`page.html` is already simplified, so a bug in the simplifier does not fail
these cases. Each element has its node ID in `data-id`, and the ID must be its
position in document order, counted from `<body>` as 0. A text takes an ID too,
without the attribute. Whitespace between elements and inside texts is ignored,
so the page may be indented.

The expected posts are written by hand, and `-update` does not change them.
