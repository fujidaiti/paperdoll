# Page simplifier cases

`TestSimplifyPage` runs each case in this directory. It simplifies the input
page and compares the result with the expected page.

A case is a txtar file with these sections:

| Section      | Holds                                                           |
| ------------ | --------------------------------------------------------------- |
| `input.html` | The page as a site serves it. Its URL is `http://example.com/`. |
| `want.html`  | The simplified page that the simplifier must return.            |

Whitespace between elements and inside texts is ignored, so `want.html` may be
indented. The expected page is written by hand, and `-update` does not change
it.
