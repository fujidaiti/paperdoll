import 'package:flutter_test/flutter_test.dart';
import 'package:paperdoll/features/feed/domain/post_field.dart';

/// The keys must equal those that the server builds with Go's
/// `url.URL.Host + url.URL.Path`.
void main() {
  for (final (link, want) in [
    ('https://blog.example.com/posts/1', 'blog.example.com/posts/1'),
    ('http://10.0.2.2:8080/posts/1', '10.0.2.2:8080/posts/1'),
    ('https://example.com/caf%C3%A9?q=1#top', 'example.com/café'),
  ]) {
    test(link, () => expect(hostPathOf(link), want));
  }
}
