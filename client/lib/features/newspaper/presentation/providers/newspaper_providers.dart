import 'package:flutter/foundation.dart';
import 'package:paperdoll/core/logging/app_logger.dart';
import 'package:paperdoll/core/network/dio_provider.dart';
import 'package:paperdoll/core/pagination/page_result.dart';
import 'package:paperdoll/core/pagination/paged_state.dart';
import 'package:paperdoll/features/newspaper/data/newspaper_repository_impl.dart';
import 'package:paperdoll/features/newspaper/domain/newspaper.dart';
import 'package:paperdoll/features/newspaper/domain/newspaper_repository.dart';
import 'package:paperdoll/features/newspaper/domain/story.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';

part 'newspaper_providers.g.dart';

@riverpod
NewspaperRepository newspaperRepository(Ref ref) =>
    NewspaperRepositoryImpl(ref.watch(dioProvider));

/// Today's issue: the header (from the first page) plus its stories accumulated
/// across pages. [newerIssueAvailable] is set once the server is found to have
/// published a newer issue than this one; the screen keeps showing this issue
/// until the user asks for the newer one.
@immutable
class const TodayState({
  required final int id,
  required final DateTime publishedAt,
  required final PagedState<Story> stories,
  final bool newerIssueAvailable = false,
}) {
  /// Same issue header with a different accumulated [stories] state.
  TodayState withStories(PagedState<Story> stories) => TodayState(
    id: id,
    publishedAt: publishedAt,
    stories: stories,
    newerIssueAvailable: newerIssueAvailable,
  );

  /// Same issue, flagged as superseded by a newer one on the server.
  TodayState withNewerIssueAvailable() => TodayState(
    id: id,
    publishedAt: publishedAt,
    stories: stories,
    newerIssueAvailable: true,
  );
}

/// Today's newspaper, with its stories paginated. [build] loads the first page;
/// [loadMore] appends the next page of stories while keeping the header;
/// [checkForNewerIssue] flags a newer issue without replacing this one.
@riverpod
class TodayNewspaper extends _$TodayNewspaper {
  @override
  Future<TodayState> build() async {
    final paper = await ref.watch(newspaperRepositoryProvider).getToday();
    return TodayState(
      id: paper.id,
      publishedAt: paper.publishedAt,
      stories: PagedState.first(_pageOf(paper)),
    );
  }

  /// Fetches the next page of stories and appends it, keeping the header.
  /// Mirrors [appendNextPage] but threads the story page through the
  /// [TodayState] envelope. No-ops when a fetch is in flight or there are no
  /// more stories.
  Future<void> loadMore() async {
    final current = state.value;
    if (current == null ||
        !current.stories.hasMore ||
        current.stories.isLoadingMore) {
      return;
    }
    state = AsyncData(current.withStories(current.stories.loadingMore()));
    try {
      final paper = await ref
          .read(newspaperRepositoryProvider)
          .getToday(cursor: current.stories.nextCursor);
      // A refresh during the fetch clears isLoadingMore; drop the stale page.
      final latest = state.value;
      if (latest == null || !latest.stories.isLoadingMore) {
        return;
      }
      state = AsyncData(
        latest.withStories(latest.stories.append(_pageOf(paper))),
      );
    } on Object catch (error) {
      final latest = state.value;
      if (latest == null || !latest.stories.isLoadingMore) {
        return;
      }
      state = AsyncData(
        latest.withStories(latest.stories.loadMoreFailed(error)),
      );
    }
  }

  /// Asks the server for its latest issue and, when it differs from the one
  /// shown, sets [TodayState.newerIssueAvailable] instead of swapping it in:
  /// the list only changes when the user asks (refreshing rebuilds the state,
  /// which clears the flag). A failed check is dropped, as nobody asked for it.
  Future<void> checkForNewerIssue() async {
    final current = state.value;
    if (current == null || current.newerIssueAvailable || state.isLoading) {
      return;
    }
    final Newspaper latest;
    try {
      latest = await ref.read(newspaperRepositoryProvider).getToday();
    } on Object catch (error, stackTrace) {
      appLogger.warning('Checking for a newer issue failed', error, stackTrace);
      return;
    }
    // A refresh during the check already shows the latest issue, or will.
    final now = state.value;
    if (state.isLoading || now == null || now.id != current.id) {
      return;
    }
    if (latest.id != now.id) {
      state = AsyncData(now.withNewerIssueAvailable());
    }
  }

  PageResult<Story> _pageOf(Newspaper paper) =>
      PageResult(items: paper.stories, nextCursor: paper.nextCursor);
}
