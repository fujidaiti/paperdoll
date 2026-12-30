import 'package:flutter_test/flutter_test.dart';
import 'package:openapi/api.dart' as api;
import 'package:paperdoll/core/router/app_router.dart';
import 'package:paperdoll/features/feed/presentation/feed_detail_screen.dart';
import 'package:paperdoll/features/feed/presentation/feeds_screen.dart';
import 'package:paperdoll/features/feed_entry/presentation/feed_entry_reader_screen.dart';
import 'package:paperdoll/features/feed_entry/presentation/widgets/reader_tab_view.dart';
import 'package:paperdoll/features/reading_list/presentation/archived_reading_list_screen.dart';
import 'package:paperdoll/features/reading_list/presentation/reading_list_screen.dart';
import 'package:paperdoll/features/reading_list/presentation/widgets/reading_list_row.dart';
import 'package:paperdoll/features/web_clip/presentation/web_clip_reader_screen.dart';

import '../src/boilerplate.dart';
import '../src/fixture.dart';
import '../src/semantics.dart';
import '../src/stub_server.dart';

void main() {
  testWidgets('Read a saved web clip in reading list', (tester) async {
    final item = fixture.readingList.buildingEffectiveAgents;
    final webClip = fixture.webClips.buildingEffectiveAgents;
    final server = StubServer.withDefaultResponses()
      ..stubGet(
        '/reading-list',
        body: api.GetReadingList200Response(items: [item]).toJson(),
      )
      ..stubGet('/web-clips/${webClip.id}', body: webClip.toJson());
    await pumpAppWithAuth(tester, server);

    await tester.tapAndSettle(
      byId(ScaffoldWithNavBarId.readingListNavDestination),
    );
    expect(byId(ReadingListScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(ReadingListRowId.row(item.title)));
    expect(byId(WebClipReaderScreenId.screen), findsOneWidget);
    expect(byId(WebClipReaderScreenId.title(item.title)), findsOneWidget);
    expect(
      tester.getSemantics(byId(ReaderTabViewId.articleTab)),
      isSemantics(isSelected: true),
    );
  });

  testWidgets('Read a saved feed entry in reading list', (tester) async {
    final item = fixture.readingList.nuclearDeal;
    final entry = fixture.entries.nuclearDeal;
    final server = StubServer.withDefaultResponses()
      ..stubGet(
        '/reading-list',
        body: api.GetReadingList200Response(items: [item]).toJson(),
      )
      ..stubGet('/feed-entries/${entry.id}', body: entry.toJson());
    await pumpAppWithAuth(tester, server);

    await tester.tapAndSettle(
      byId(ScaffoldWithNavBarId.readingListNavDestination),
    );
    expect(byId(ReadingListScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(ReadingListRowId.row(item.title)));
    expect(byId(FeedEntryReaderScreenId.screen), findsOneWidget);
    expect(byId(FeedEntryReaderScreenId.title(item.title)), findsOneWidget);
    expect(
      tester.getSemantics(byId(ReaderTabViewId.articleTab)),
      isSemantics(isSelected: true),
    );
  });

  testWidgets('Read a web clip without content on the web', (tester) async {
    final item = fixture.readingList.claudeCodeBestPractices;
    final webClip = fixture.webClips.claudeCodeBestPractices;
    final server = StubServer.withDefaultResponses()
      ..stubGet(
        '/reading-list',
        body: api.GetReadingList200Response(items: [item]).toJson(),
      )
      ..stubGet('/web-clips/${webClip.id}', body: webClip.toJson());
    await pumpAppWithAuth(tester, server);

    await tester.tapAndSettle(
      byId(ScaffoldWithNavBarId.readingListNavDestination),
    );
    await tester.tapAndSettle(byId(ReadingListRowId.row(item.title)));
    expect(byId(WebClipReaderScreenId.screen), findsOneWidget);
    expect(
      tester.getSemantics(byId(ReaderTabViewId.webTab)),
      isSemantics(isSelected: true),
    );

    await tester.tapAndSettle(byId(ReaderTabViewId.articleTab));
    expect(
      find.bySemanticsLabel("This clip's content isn't available."),
      findsOneWidget,
    );
  });

  testWidgets('Read a saved feed entry on the web', (tester) async {
    final item = fixture.readingList.nuclearDeal;
    final entry = fixture.entries.nuclearDeal;
    final server = StubServer.withDefaultResponses()
      ..stubGet(
        '/reading-list',
        body: api.GetReadingList200Response(items: [item]).toJson(),
      )
      ..stubGet('/feed-entries/${entry.id}', body: entry.toJson());
    await pumpAppWithAuth(tester, server);

    await tester.tapAndSettle(
      byId(ScaffoldWithNavBarId.readingListNavDestination),
    );
    await tester.tapAndSettle(byId(ReadingListRowId.row(item.title)));
    expect(byId(FeedEntryReaderScreenId.screen), findsOneWidget);
    expect(
      tester.getSemantics(byId(ReaderTabViewId.articleTab)),
      isSemantics(isSelected: true),
    );

    await tester.tapAndSettle(byId(ReaderTabViewId.webTab));
    expect(
      tester.getSemantics(byId(ReaderTabViewId.webTab)),
      isSemantics(isSelected: true),
    );
  });

  testWidgets('Archive a reading list item by swiping', (tester) async {
    final item = fixture.readingList.buildingEffectiveAgents;
    final server = StubServer.withDefaultResponses()
      ..stubGet(
        '/reading-list',
        body: api.GetReadingList200Response(items: [item]).toJson(),
      )
      ..stubPatch(
        '/reading-list/${item.id}',
        status: 204,
        body: <String, dynamic>{},
        bodyMatcher: api.SetReadingListItemArchivedStatusRequest(archived: true)
            .toJson(),
      );
    await pumpAppWithAuth(tester, server);

    await tester.tapAndSettle(
      byId(ScaffoldWithNavBarId.readingListNavDestination),
    );
    expect(byId(ReadingListRowId.row(item.title)), findsOneWidget);
    await tester.fling(
      byId(ReadingListRowId.row(item.title)),
      const Offset(100, 0),
      1000,
    );
    await tester.pumpAndSettle();
    expect(find.bySemanticsLabel('Archived "${item.title}"'), findsOneWidget);
    expect(byId(ReadingListRowId.row(item.title)), findsNothing);
  });

  testWidgets('Read an archived item from the archived screen', (tester) async {
    final item = fixture.readingList.buildingEffectiveAgents;
    final webClip = fixture.webClips.buildingEffectiveAgents;
    final server = StubServer.withDefaultResponses()
      ..stubGet(
        '/reading-list',
        body: api.GetReadingList200Response(items: []).toJson(),
      )
      ..stubGet(
        '/reading-list/archived',
        body: api.GetReadingList200Response(items: [item]).toJson(),
      )
      ..stubGet('/web-clips/${webClip.id}', body: webClip.toJson());
    await pumpAppWithAuth(tester, server);

    await tester.tapAndSettle(
      byId(ScaffoldWithNavBarId.readingListNavDestination),
    );
    expect(byId(ReadingListScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(ReadingListScreenId.archivedButton));
    expect(byId(ArchivedReadingListScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(ReadingListRowId.row(item.title)));
    expect(byId(WebClipReaderScreenId.screen), findsOneWidget);
    expect(byId(WebClipReaderScreenId.title(item.title)), findsOneWidget);
  });

  testWidgets('Read an archived feed entry from the archived screen', (
    tester,
  ) async {
    final item = fixture.readingList.nuclearDeal;
    final entry = fixture.entries.nuclearDeal;
    final server = StubServer.withDefaultResponses()
      ..stubGet(
        '/reading-list',
        body: api.GetReadingList200Response(items: []).toJson(),
      )
      ..stubGet(
        '/reading-list/archived',
        body: api.GetReadingList200Response(items: [item]).toJson(),
      )
      ..stubGet('/feed-entries/${entry.id}', body: entry.toJson());
    await pumpAppWithAuth(tester, server);

    await tester.tapAndSettle(
      byId(ScaffoldWithNavBarId.readingListNavDestination),
    );
    expect(byId(ReadingListScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(ReadingListScreenId.archivedButton));
    expect(byId(ArchivedReadingListScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(ReadingListRowId.row(item.title)));
    expect(byId(FeedEntryReaderScreenId.screen), findsOneWidget);
    expect(byId(FeedEntryReaderScreenId.title(item.title)), findsOneWidget);
  });

  testWidgets('Save a feed entry to the reading list in reader', (
    tester,
  ) async {
    final feed = fixture.feeds.bbcNews;
    final entry = fixture.entries.nuclearDeal;

    final server = StubServer.withDefaultResponses()
      ..stubGet('/feeds', body: api.GetFeeds200Response(feeds: [feed]).toJson())
      ..stubGet('/feeds/${feed.id}', body: feed.toJson())
      ..stubGet(
        '/feeds/${feed.id}/timeline',
        body: api.GetFeedTimeline200Response(entries: [entry]).toJson(),
      )
      ..stubGet('/feed-entries/${entry.id}', body: entry.toJson())
      ..stubPost(
        '/reading-list',
        status: 201,
        body: api.ReadingListItem(
          id: 42,
          resourceId: entry.id,
          kind: api.ReadingListItemKindEnum.feedEntry,
          title: entry.title,
          savedAt: DateTime.utc(2026, 7, 1),
        ).toJson(),
        bodyMatcher: api.SaveToReadingListRequestOneOf1(feedEntryId: entry.id)
            .toJson(),
      );
    await pumpAppWithAuth(tester, server);

    await tester.tapAndSettle(byId(ScaffoldWithNavBarId.feedsNavDestination));
    expect(byId(FeedsScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(FeedsListId.feedRow(feed.title)));
    expect(byId(FeedDetailScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(FeedDetailBodyId.entryRow(entry.title)));
    expect(byId(FeedEntryReaderScreenId.screen), findsOneWidget);
    expect(
      tester.getSemantics(byId(FeedEntryReadingListActionsId.bookmarkButton)),
      isSemantics(tooltip: 'Save to reading list'),
    );
    await tester.tapAndSettle(
      byId(FeedEntryReadingListActionsId.bookmarkButton),
    );
    expect(
      tester.getSemantics(byId(FeedEntryReadingListActionsId.bookmarkButton)),
      isSemantics(tooltip: 'Remove from reading list'),
    );
    expect(find.bySemanticsLabel('Saved to reading list'), findsOneWidget);
  });
}
