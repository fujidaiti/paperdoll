# Evident fields cases

`features/feed/evident_fields_test.dart` runs each page in this directory. A
page is a simplified page with node IDs (see `SimplifiedPage`), written on one
line, since a whitespace text between elements would take a node ID too.

- `data-box` marks the box that `evidentFields` reads.
- `data-field` names the fields that `evidentFields` must mark on a node,
  separated by spaces, such as `title link`. The names are those of `PostField`.

The file name tells the rule that the case checks.
