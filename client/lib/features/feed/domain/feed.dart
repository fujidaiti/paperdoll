import 'package:freezed_annotation/freezed_annotation.dart';

part 'feed.freezed.dart';

/// An RSS source, or an unstructured feed (see [unstructured]). The source
/// itself is shared across all users; [subscribed] is the current user's own
/// relation to it.
@freezed
abstract class Feed with _$Feed {
  const factory({
    required int id,
    required String url,
    required String title,
    required bool subscribed,

    /// Whether this feed is a web page without an RSS feed, whose posts are
    /// extracted with post selectors. Its [url] and [siteUrl] are both the
    /// page's URL.
    required bool unstructured,

    /// Whether post selectors are saved for this feed, which only an
    /// unstructured feed can have.
    required bool hasSelectors,
    String? siteUrl,
    String? iconUrl,
    String? description,
  }) = _Feed;
}
