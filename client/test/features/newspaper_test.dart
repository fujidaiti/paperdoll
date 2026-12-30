import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openapi/api.dart' as api;
import 'package:paperdoll/features/feed_entry/presentation/feed_entry_reader_screen.dart';
import 'package:paperdoll/features/feed_entry/presentation/widgets/reader_tab_view.dart';
import 'package:paperdoll/features/newspaper/presentation/today_screen.dart';

import '../src/boilerplate.dart';
import '../src/fixture.dart';
import '../src/semantics.dart';
import '../src/stub_server.dart';

void main() {
  testWidgets("Check today's issue and read a story", (tester) async {
    final story = fixture.stories.nuclearDeal;
    final entry = fixture.entries.nuclearDeal;

    final server = StubServer.withDefaultResponses()
      ..stubGet(
        '/newspapers/today',
        body: api.GetTodaysNewspaper200Response(
          id: 1,
          publishedAt: DateTime.utc(2026, 7, 1),
          stories: [story],
        ).toJson(),
      )
      ..stubGet('/feed-entries/${entry.id}', body: entry.toJson());
    await pumpAppWithAuth(tester, server);

    expect(byId(TodayScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(TodayScreenId.storyCard(story.title)));
    expect(byId(FeedEntryReaderScreenId.screen), findsOneWidget);
    expect(byId(FeedEntryReaderScreenId.title(entry.title)), findsOneWidget);
    expect(
      tester.getSemantics(byId(ReaderTabViewId.articleTab)),
      isSemantics(isSelected: true),
    );
  });

  testWidgets('Read a story without content on the web', (tester) async {
    final story = fixture.stories.houthiStrikes;
    final entry = fixture.entries.houthiStrikes;

    final server = StubServer.withDefaultResponses()
      ..stubGet(
        '/newspapers/today',
        body: api.GetTodaysNewspaper200Response(
          id: 1,
          publishedAt: DateTime.utc(2026, 7, 1),
          stories: [story],
        ).toJson(),
      )
      ..stubGet('/feed-entries/${entry.id}', body: entry.toJson());
    await pumpAppWithAuth(tester, server);

    await tester.tapAndSettle(byId(TodayScreenId.storyCard(story.title)));
    expect(byId(FeedEntryReaderScreenId.screen), findsOneWidget);
    expect(
      tester.getSemantics(byId(ReaderTabViewId.webTab)),
      isSemantics(isSelected: true),
    );
  });

  testWidgets('Get a new edition after returning to the app', (tester) async {
    final oldStory = fixture.stories.nuclearDeal;
    final newStory = fixture.stories.houthiStrikes;

    var latestIssueId = 1;
    final server = StubServer.withDefaultResponses()
      ..onGet(
        '/newspapers/today',
        respond: (_) => (
          200,
          api.GetTodaysNewspaper200Response(
            id: latestIssueId,
            publishedAt: DateTime.utc(2026, 7, latestIssueId),
            stories: [if (latestIssueId == 1) oldStory else newStory],
          ).toJson(),
        ),
      )
      ..onGet(
        '/newspapers/today/summary',
        respond: (_) => (
          200,
          api.GetTodaysNewspaperSummary200Response(
            id: latestIssueId,
            publishedAt: DateTime.utc(2026, 7, latestIssueId),
          ).toJson(),
        ),
      );
    await pumpAppWithAuth(tester, server);
    expect(byId(TodayScreenId.storyCard(oldStory.title)), findsOneWidget);

    // A new edition is published while the app is in the background.
    latestIssueId = 2;
    [
      AppLifecycleState.inactive,
      AppLifecycleState.hidden,
      AppLifecycleState.paused,
      AppLifecycleState.hidden,
      AppLifecycleState.inactive,
      AppLifecycleState.resumed,
    ].forEach(tester.binding.handleAppLifecycleStateChanged);
    await tester.pumpAndSettle();
    expect(byId(TodayScreenId.newerIssueBanner), findsOneWidget);
    expect(byId(TodayScreenId.storyCard(oldStory.title)), findsOneWidget);
    expect(byId(TodayScreenId.storyCard(newStory.title)), findsNothing);

    await tester.tapAndSettle(byId(TodayScreenId.newerIssueBanner));
    expect(byId(TodayScreenId.storyCard(newStory.title)), findsOneWidget);
    expect(byId(TodayScreenId.storyCard(oldStory.title)), findsNothing);
    expect(byId(TodayScreenId.newerIssueBanner), findsNothing);
  });

  testWidgets('Return to the app with no new edition', (tester) async {
    final story = fixture.stories.nuclearDeal;

    final server = StubServer.withDefaultResponses()
      ..stubGet(
        '/newspapers/today',
        body: api.GetTodaysNewspaper200Response(
          id: 1,
          publishedAt: DateTime.utc(2026, 7, 1),
          stories: [story],
        ).toJson(),
      )
      ..stubGet(
        '/newspapers/today/summary',
        body: api.GetTodaysNewspaperSummary200Response(
          id: 1,
          publishedAt: DateTime.utc(2026, 7, 1),
        ).toJson(),
      );
    await pumpAppWithAuth(tester, server);

    [
      AppLifecycleState.inactive,
      AppLifecycleState.hidden,
      AppLifecycleState.paused,
      AppLifecycleState.hidden,
      AppLifecycleState.inactive,
      AppLifecycleState.resumed,
    ].forEach(tester.binding.handleAppLifecycleStateChanged);
    await tester.pumpAndSettle();
    expect(byId(TodayScreenId.storyCard(story.title)), findsOneWidget);
    expect(byId(TodayScreenId.newerIssueBanner), findsNothing);
  });
}
