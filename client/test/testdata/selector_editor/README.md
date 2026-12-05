# Selector editor responses

Responses of the selector editor API that the server returns for one page of
`fixture.feeds.exampleBlog`. The page has a list of tag links and three posts,
one of which is a newsletter link. The widget tests in `features/feed_test.dart`
answer the editor requests with them.

- `editor.json`: The editor that opens with the first post marked. Its rules
  find all three posts.
- `not_a_post_state.json`: The state after the newsletter link is marked as not
  a post.
- `excluded_section_state.json`: The state after the main content, node 1, is
  excluded.

The files were recorded from the server code, not written by hand. When the API
changes, record them again from the same page and marks.
