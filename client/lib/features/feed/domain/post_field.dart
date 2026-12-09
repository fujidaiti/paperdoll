import 'package:paperdoll/features/feed/domain/simplified_page.dart';

/// The attributes of a post that the user can map to nodes of a page.
enum PostField {
  title('Title'),

  /// The text of the post as one line, without the images and the times in
  /// it. A body node cannot contain the nodes of other fields.
  body('Body'),
  link('Link'),
  thumbnail('Thumbnail'),
  pubDate('Pub date');

  new(this.label);

  final String label;

  /// Whether [node] can provide a sensible value for this field.
  ///
  /// A title is a text value. An image or a time alone is not a body. A pub
  /// date is a time value, since the simplifier makes one from every text
  /// that is a full date.
  bool accepts(Node node) => switch (this) {
    title =>
      node.isValue &&
          !node.isImage &&
          !node.isTime &&
          (node.val?.isNotEmpty ?? false),
    body => !node.isImage && !node.isTime && _hasBodyText(node),
    link => node.pageLink != null,
    thumbnail => node.isImage,
    pubDate => node.isTime,
  };
}

/// Whether [node] or a node inside it has a text other than the alt text of an
/// image or a time, which a body leaves out.
bool _hasBodyText(Node node) =>
    (!node.isImage && !node.isTime && (node.val?.trim().isNotEmpty ?? false)) ||
    node.pageChildren.any(_hasBodyText);

/// The host and path of [link], by which the user excludes a link. It must
/// equal the key that the server builds with Go's `url.URL`, `Host + Path`
/// (see `PostSelector.excludedLink`): the port is kept, and the path is
/// decoded.
String hostPathOf(String link) {
  final uri = Uri.parse(link);
  final port = uri.hasPort ? ':${uri.port}' : '';
  return '${uri.host}$port${Uri.decodeComponent(uri.path)}';
}

/// A post that the user marked: its box, and the nodes of its fields.
typedef MarkedPost = ({Node box, Map<PostField, Node> fields});

/// The fields that are evident in [box]: the only link or time, the only
/// image at the shallowest level as the thumbnail, and the only heading of the
/// highest level as the title. Without headings, the title is the only text,
/// such as the text of a post that is a single link. Without such a heading or
/// text, a text marked as the link is also the title, such as the title link
/// of a card with other texts.
///
/// The body is the only paragraph, which is a plain text long enough not to be
/// a title or metadata such as an author. A container with two or more
/// paragraphs stands for them, unless it is the box or holds other
/// fields, since a body cannot contain other fields.
///
/// Nodes that link to the same URL count as one link, such as a card and a
/// title in it. Of those, the box itself is marked, or else the one
/// with text. A title with a link of its own provides the link of the post,
/// even when there are other links.
Map<PostField, Node> evidentFields(Node box) {
  final nodes = <Node>[];
  void collect(Node n) {
    nodes.add(n);
    n.pageChildren.forEach(collect);
  }

  collect(box);
  Node? only(Iterable<Node> matches) =>
      matches.length == 1 ? matches.first : null;
  final fields = <PostField, Node>{};
  void mark(PostField field, Node? node) {
    if (node != null && field.accepts(node)) {
      fields[field] = node;
    }
  }

  final links = nodes.where((n) => n.pageLink != null);
  if (links.map((n) => n.link).toSet().length == 1) {
    mark(
      PostField.link,
      links.where((n) => identical(n, box)).firstOrNull ??
          links.where((n) => n.allText.isNotEmpty).firstOrNull ??
          links.first,
    );
  }
  final images = nodes.where((n) => n.isImage).toList();
  if (images.isNotEmpty) {
    final depths = {for (final n in images) n: n.depth};
    final top = depths.values.reduce((a, b) => a < b ? a : b);
    mark(PostField.thumbnail, only(images.where((n) => depths[n] == top)));
  }
  mark(PostField.pubDate, only(nodes.where((n) => n.isTime)));
  final headings = nodes
      .where((n) => n.isValue && n.headingLevel != null)
      .toList();
  Node? title;
  if (headings.isEmpty) {
    title = only(nodes.where(PostField.title.accepts));
  } else {
    final top = headings
        .map((n) => n.headingLevel!)
        .reduce((a, b) => a < b ? a : b);
    title = only(headings.where((n) => n.headingLevel == top));
  }
  title ??= fields[PostField.link];
  mark(PostField.title, title);
  if (title?.pageLink case final link?
      when fields[PostField.link]?.link != link) {
    mark(PostField.link, title);
  }

  final marked = fields.values.toList();
  final paragraphs = nodes.where(
    (n) =>
        n.isValue &&
        n.headingLevel == null &&
        !n.isImage &&
        !n.isTime &&
        n.link == null &&
        (n.val?.length ?? 0) >= 80 &&
        !marked.any((l) => identical(l, n)),
  );
  final containers = {
    for (final p in paragraphs)
      if (!identical(p.parentNode, box) &&
          paragraphs
                  .where((q) => identical(q.parentNode, p.parentNode))
                  .length >=
              2 &&
          !marked.any(p.parentNode!.includes))
        p.parentNode!,
  };
  mark(
    PostField.body,
    only([
      ...containers,
      ...paragraphs.where((p) => !containers.contains(p.parentNode)),
    ]),
  );
  return fields;
}
