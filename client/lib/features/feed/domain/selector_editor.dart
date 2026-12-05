import 'package:paperdoll/features/feed/domain/post_field.dart';
import 'package:paperdoll/features/feed/domain/simplified_page.dart';

/// A temporary editor on the server in which the user edits the post
/// selectors of an unstructured feed (see SelectorEditor in
/// server/feature/feed/selector_editor.go). The server generates the
/// selectors from the marks of the user and tells what they find, so the
/// client never runs selectors.
class SelectorEditor {
  const new({
    required this.id,
    required this.page,
    required this.markedPosts,
    required this.excludedLinks,
    required this.excludedNodes,
    required this.state,
  });

  final int id;
  final SimplifiedPage page;

  /// The posts marked so far. A new editor starts with the posts that a user
  /// would mark to find the posts that the saved selectors find, since the
  /// saved selectors do not keep the marks of the user.
  final List<MarkedPost> markedPosts;

  /// The host and path of each excluded link (see [hostPathOf]).
  final Set<String> excludedLinks;

  /// The nodes that are excluded with their subtrees, such as a menu. No post
  /// is found in them, even one that is marked. A new editor starts with the
  /// nodes of the saved selectors that the page still has.
  final Set<Node> excludedNodes;

  final EditorState state;
}

/// What the selectors generated from the marks of an editor find on its page.
class EditorState {
  const new({
    required this.foundPosts,
    required this.excludedPosts,
    required this.preview,
  });

  /// The posts that the selectors find, in document order.
  final Map<Node, FoundPost> foundPosts;

  /// The nodes that would be posts if their links were not excluded, with the
  /// excluded link that excludes each.
  final Map<Node, String> excludedPosts;

  /// The values of the posts that the selectors extract, merged by link, as
  /// the server will save them.
  final List<Map<PostField, String>> preview;
}

/// A post that the selectors find: the nodes of its fields, and their values.
typedef FoundPost = ({
  Map<PostField, Node> fields,
  Map<PostField, String> values,
});
