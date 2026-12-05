import 'package:dio/dio.dart';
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
      return SelectorEditor.fromJson(res.data!);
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
    return runRequest(() async {
      final res = await _dio.put<Map<String, dynamic>>(
        '/feed-selector-editors/${editor.id}/marks',
        data: {
          'marked_posts': [
            for (final p in markedPosts) markedPostToJson(editor.page, p),
          ],
          'excluded_links': excludedLinks.toList(),
          'excluded_nodes': [
            for (final n in excludedNodes) editor.page.idOf(n),
          ],
        },
      );
      return EditorState.fromJson(editor.page, res.data!);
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
}
