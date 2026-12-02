# Web pages

Each directory here holds a real page. These pages check that the simplifier,
the rule generator and the extraction work on messy HTML, and that the rules
still work when the page changes. The test URL of a page is `http://` plus the
directory name with `-` read as `/`.

| File                     | Kind    | Holds                                                                                                                              |
| ------------------------ | ------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| `source.html`            | fixture | The page as fetched with `curl`, without JavaScript                                                                                |
| `posts.fixture.json`     | fixture | The posts that the rules find, by node ID and value                                                                                |
| `preview.fixture.json`   | fixture | The posts that the rules extract, merged by link                                                                                   |
| `marks.fixture.json`     | fixture | The marks that a person makes to get those posts                                                                                   |
| `simplified.golden.html` | golden  | The simplified page                                                                                                                |
| `rules.golden.json`      | golden  | The rules generated from the marks                                                                                                 |
| `later/`                 | both    | The same page fetched later, with its own `source.html`, `posts.fixture.json`, `preview.fixture.json` and `simplified.golden.html` |

A post in `posts.fixture.json` takes each field from the first selector that
finds its node, so `preview.fixture.json` holds the fields that the other
selectors add.

`../viewer/` serves the pages with the posts of their fixtures highlighted, to
check a fixture by eye. Run it from `server/feature/feed`:

```console
go run ./testdata/viewer
```

## Updating

Golden files are outputs. After a change to the simplifier or the generator,
rewrite them and review the diff. Run this from `server`:

```console
go test ./feature/feed -run Golden -update
```

Fixtures are the source of truth, and no test rewrites them. When a change moves
the node IDs of a page, the web page tests fail even with `-update`, and a
person fixes the fixtures by hand.
