# Post selector cases

Each directory here, except `webpage`, holds the txtar cases of one or two tests
of `server/feature/feed`. A test runs every case in its directory and compares
the result with the expected sections, which are written by hand. The real pages
in `webpage` have their own [README](webpage/README.md).

## Pages

`page.html` is a simplified page written by hand, so a bug in the simplifier
does not fail these cases. Its node IDs follow `SimplifyPage`: the `data-id` of
an element is its position in document order, where texts count too and `<body>`
is 0. Whitespace between elements and inside texts is ignored in `page.html` and
`want.html`, so they may be indented.

## body

`TestBodyText` takes the body text of the only child of `<body>`, as the
extraction does for the body field of a post.

- `page.html`: A simplified page whose `<body>` has exactly one child.
- `want.txt`: The body text of that child. Surrounding whitespace is ignored.

## editor

A case runs in one of two tests, depending on its expected output:

- `TestEditorState` runs a case with `state.json`. It generates rules from the
  marks and compares what they find on the page with the expected state.
- `TestResolveMarks` runs a case with `error.txt`. It checks that the marks are
  rejected as invalid, with the expected message.

Sections:

- `page.html`: A simplified page.
- `marks.json`: The marks that a user makes on the page.
- `state.json`: The found posts, the excluded posts and the preview that the
  rules give.
- `error.txt`: The error message for invalid marks. Surrounding whitespace is
  ignored.

## extract

`TestExtractPosts` extracts the posts from the page with the rules.

- `page.html`: A simplified page.
- `rules.json`: The rules to extract the posts with.
- `posts.json`: The posts that must be extracted, after merging by link.

## generate

`TestGenerateRules` generates rules from the marks on the page.

- `page.html`: A simplified page.
- `marks.json`: The marks that a user makes on the page.
- `rules.json`: The rules that the generator must return.
- `marks-reordered.json`: Optional. The same marks in another order, which must
  give the same rules.

## marks-for

`TestMarksFor` builds, from saved rules, the marks that a user would make to get
what the rules find, which is what a new selector editor starts with. It then
generates rules from those marks again.

- `page.html`: A simplified page.
- `rules.json`: The saved rules.
- `marks.json`: The marks that must be built from the rules.
- `regenerated.json`: Optional. The rules generated from the marks, when they
  differ from `rules.json`. Without it, they must equal `rules.json`.

## simplify

`TestSimplifyPage` simplifies the input page.

- `input.html`: The page as a site serves it. Its URL is `http://example.com/`.
- `want.html`: The simplified page that the simplifier must return.
