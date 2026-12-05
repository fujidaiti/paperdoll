import 'package:dio/dio.dart';
import 'package:openapi/api.dart' as api;
import 'package:paperdoll/core/network/request_runner.dart';
import 'package:paperdoll/features/feed/domain/post_field.dart';
import 'package:paperdoll/features/feed/domain/selector_editor.dart';
import 'package:paperdoll/features/feed/domain/simplified_page.dart';

/// Opens, edits, commits and closes the selector editors of unstructured
/// feeds on the server.
class const SelectorEditorRepository(final Dio _dio) {
  /// `POST /feeds/{id}/selector-editors` → a new editor of the feed.
  Future<SelectorEditor> open(int feedId) {
    return runRequest(() async {
      final res = await _dio.post<Map<String, dynamic>>(
        '/feeds/$feedId/selector-editors',
      );
      final body = api.SelectorEditor.fromJson(res.data)!;
      final page = SimplifiedPage.parse(body.page);
      return SelectorEditor(
        id: body.id,
        page: page,
        markedPosts: [
          for (final p in body.markedPosts)
            (
              box: page.nodeOf(p.box),
              fields: _byField(
                title: p.title,
                body: p.body,
                link: p.link,
                thumbnail: p.thumbnail,
                pubDate: p.pubDate,
              ).map((field, id) => MapEntry(field, page.nodeOf(id))),
            ),
        ],
        excludedLinks: {...body.excludedLinks},
        excludedNodes: {for (final id in body.excludedNodes) page.nodeOf(id)},
        state: _toState(
          page,
          api.SelectorEditorState(
            foundPosts: body.foundPosts,
            excludedPosts: body.excludedPosts,
            preview: body.preview,
          ),
        ),
      );
    });
  }

  /// `PUT /feed-selector-editors/{id}/marks` → replaces all marks of
  /// [editor], and returns what the selectors generated from them find.
  Future<EditorState> updateMarks(
    SelectorEditor editor,
    Iterable<MarkedPost> markedPosts,
    Set<String> excludedLinks,
    Set<Node> excludedNodes,
  ) {
    final page = editor.page;
    int? id(Node? node) => node == null ? null : page.idOf(node);
    return runRequest(() async {
      final res = await _dio.put<Map<String, dynamic>>(
        '/feed-selector-editors/${editor.id}/marks',
        data: api.UpdateSelectorEditorMarksRequest(
          markedPosts: [
            for (final p in markedPosts)
              api.MarkedPost(
                box: page.idOf(p.box),
                title: page.idOf(p.fields[PostField.title]!),
                body: id(p.fields[PostField.body]),
                link: page.idOf(p.fields[PostField.link]!),
                thumbnail: id(p.fields[PostField.thumbnail]),
                pubDate: id(p.fields[PostField.pubDate]),
              ),
          ],
          excludedLinks: excludedLinks.toList(),
          excludedNodes: [for (final n in excludedNodes) page.idOf(n)],
        ).toJson(),
      );
      return _toState(page, api.SelectorEditorState.fromJson(res.data)!);
    });
  }

  /// `POST /feed-selector-editors/{id}/commit` → saves the selectors of the
  /// editor to its feed, and deletes the editor.
  Future<void> commit(int editorId) {
    return runRequest(
      () => _dio.post<void>('/feed-selector-editors/$editorId/commit'),
    );
  }

  /// `DELETE /feed-selector-editors/{id}` → deletes the editor without saving
  /// its selectors.
  Future<void> close(int editorId) {
    return runRequest(
      () => _dio.delete<void>('/feed-selector-editors/$editorId'),
    );
  }

  static EditorState _toState(
    SimplifiedPage page,
    api.SelectorEditorState state,
  ) => EditorState(
    foundPosts: {
      for (final p in state.foundPosts)
        page.nodeOf(p.box): (
          fields: _byField(
            title: p.title,
            body: p.body,
            link: p.link,
            thumbnail: p.thumbnail,
            pubDate: p.pubDate,
          ).map((field, id) => MapEntry(field, page.nodeOf(id))),
          values: _values(p.values),
        ),
    },
    excludedPosts: {
      for (final p in state.excludedPosts) page.nodeOf(p.box): p.link,
    },
    preview: [for (final p in state.preview) _values(p)],
  );

  static Map<PostField, String> _values(api.ExtractedPost post) => _byField(
    title: post.title,
    body: post.body,
    link: post.link,
    thumbnail: post.thumbnail,
    pubDate: post.pubDate,
  );

  /// The given fields by [PostField], without the ones that are null. The API
  /// models have a property for each field, while the editor reads posts by
  /// field.
  static Map<PostField, T> _byField<T extends Object>({
    required T? title,
    required T? body,
    required T? link,
    required T? thumbnail,
    required T? pubDate,
  }) => {
    PostField.title: ?title,
    PostField.body: ?body,
    PostField.link: ?link,
    PostField.thumbnail: ?thumbnail,
    PostField.pubDate: ?pubDate,
  };
}
