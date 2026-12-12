import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openapi/api.dart' as api;
import 'package:paperdoll/debug_keys.dart';
import 'package:patrol_finders/patrol_finders.dart';

import '../src/boilerplate.dart';
import '../src/fixture.dart';
import '../src/stub_server.dart';

void main() {
  patrolWidgetTest("Check today's issue and read a story", (t) async {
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
    await pumpAppWithAuth(t, server);

    expect(t(AppDebugKey.todayScreen), findsOneWidget);
    await t(AppDebugKey.storyCard(story.title)).tap();
    await t(AppDebugKey.feedEntryReaderScreen).waitUntilVisible();
    await t(AppDebugKey.readerTitle(entry.title)).waitUntilVisible();
    expect(
      t.tester.getSemantics(find.byKey(AppDebugKey.readerArticleTab)),
      isSemantics(isSelected: true),
    );
  });

  patrolWidgetTest('Read a story without content on the web', (t) async {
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
    await pumpAppWithAuth(t, server);

    await t(AppDebugKey.storyCard(story.title)).tap();
    await t(AppDebugKey.feedEntryReaderScreen).waitUntilVisible();
    expect(
      t.tester.getSemantics(find.byKey(AppDebugKey.readerWebTab)),
      isSemantics(isSelected: true),
    );
  });

  patrolWidgetTest('Get a new edition after returning to the app', (t) async {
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
    await pumpAppWithAuth(t, server);
    expect(t(AppDebugKey.storyCard(oldStory.title)), findsOneWidget);

    // A new edition is published while the app is in the background.
    latestIssueId = 2;
    [
      AppLifecycleState.inactive,
      AppLifecycleState.hidden,
      AppLifecycleState.paused,
      AppLifecycleState.hidden,
      AppLifecycleState.inactive,
      AppLifecycleState.resumed,
    ].forEach(t.tester.binding.handleAppLifecycleStateChanged);
    await t(AppDebugKey.newerIssueBanner).waitUntilVisible();
    expect(t(AppDebugKey.storyCard(oldStory.title)), findsOneWidget);
    expect(t(AppDebugKey.storyCard(newStory.title)), findsNothing);

    await t(AppDebugKey.newerIssueBanner).tap();
    await t(AppDebugKey.storyCard(newStory.title)).waitUntilVisible();
    expect(t(AppDebugKey.storyCard(oldStory.title)), findsNothing);
    expect(t(AppDebugKey.newerIssueBanner), findsNothing);
  });

  patrolWidgetTest('Return to the app with no new edition', (t) async {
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
    await pumpAppWithAuth(t, server);

    [
      AppLifecycleState.inactive,
      AppLifecycleState.hidden,
      AppLifecycleState.paused,
      AppLifecycleState.hidden,
      AppLifecycleState.inactive,
      AppLifecycleState.resumed,
    ].forEach(t.tester.binding.handleAppLifecycleStateChanged);
    await t.pumpAndSettle();
    expect(t(AppDebugKey.storyCard(story.title)), findsOneWidget);
    expect(t(AppDebugKey.newerIssueBanner), findsNothing);
  });
}
