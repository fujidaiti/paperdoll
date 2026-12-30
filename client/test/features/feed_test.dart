import 'package:flutter_test/flutter_test.dart';
import 'package:openapi/api.dart' as api;
import 'package:paperdoll/core/router/app_router.dart';
import 'package:paperdoll/features/feed/presentation/feed_detail_screen.dart';
import 'package:paperdoll/features/feed/presentation/feed_search_screen.dart';
import 'package:paperdoll/features/feed/presentation/feeds_screen.dart';
import 'package:paperdoll/features/feed_entry/presentation/feed_entry_reader_screen.dart';
import 'package:paperdoll/features/feed_entry/presentation/widgets/reader_tab_view.dart';

import '../src/boilerplate.dart';
import '../src/fixture.dart';
import '../src/semantics.dart';
import '../src/stub_server.dart';

void main() {
  testWidgets('Check feeds and read a feed entry', (tester) async {
    final bbcNews = fixture.feeds.bbcNews;
    final entry = fixture.entries.nuclearDeal;
    final timeline = [
      entry,
      fixture.entries.houthiStrikes,
      fixture.entries.moonshotAi,
    ];

    final server = StubServer.withDefaultResponses()
      ..stubGet(
        '/feeds',
        body: api.GetFeeds200Response(
          feeds: [
            bbcNews,
            fixture.feeds.stackOverflow,
            fixture.feeds.wikipedia,
          ],
        ).toJson(),
      )
      ..stubGet('/feeds/${bbcNews.id}', body: bbcNews.toJson())
      ..stubGet(
        '/feeds/${bbcNews.id}/timeline',
        body: api.GetFeedTimeline200Response(entries: timeline).toJson(),
      )
      ..stubGet('/feed-entries/${entry.id}', body: entry.toJson());

    await pumpAppWithAuth(tester, server);

    await tester.tapAndSettle(byId(ScaffoldWithNavBarId.feedsNavDestination));
    expect(byId(FeedsScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(FeedsListId.feedRow(bbcNews.title)));
    expect(byId(FeedDetailScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(FeedDetailBodyId.entryRow(entry.title)));
    expect(byId(FeedEntryReaderScreenId.screen), findsOneWidget);
    expect(byId(FeedEntryReaderScreenId.title(entry.title)), findsOneWidget);
    expect(
      tester.getSemantics(byId(ReaderTabViewId.articleTab)),
      isSemantics(isSelected: true),
    );
  });

  testWidgets('Unsubscribe from a feed and subscribe again', (tester) async {
    final bbcNews = fixture.feeds.bbcNews;
    final server = _stubFeedSubscription(bbcNews);

    await pumpAppWithAuth(tester, server);
    await _openTimeline(tester, bbcNews);

    await tester.tapAndSettle(byId(SubscriptionMenuId.menuButton));
    await tester.tapAndSettle(byId(SubscriptionMenuId.unsubscribeMenuItem));
    expect(find.bySemanticsLabel('Unsubscribed'), findsOneWidget);

    // The feed is shared across all users, so it is not deleted: the screen
    // stays put and its timeline is still readable.
    expect(byId(FeedDetailScreenId.screen), findsOneWidget);
    expect(
      byId(FeedDetailBodyId.entryRow(fixture.entries.nuclearDeal.title)),
      findsOneWidget,
    );

    // The menu now offers the opposite action.
    await tester.tapAndSettle(byId(SubscriptionMenuId.menuButton));
    await tester.tapAndSettle(byId(SubscriptionMenuId.subscribeMenuItem));
    // "Subscribed" shows only once the "Unsubscribed" snackbar has timed out.
    await tester.pump(const Duration(seconds: 4));
    await tester.pumpAndSettle();
    expect(find.bySemanticsLabel('Subscribed'), findsOneWidget);

    await tester.tapAndSettle(byId(SubscriptionMenuId.menuButton));
    expect(byId(SubscriptionMenuId.unsubscribeMenuItem), findsOneWidget);
  });

  testWidgets('Undo an unsubscribe from the snackbar', (tester) async {
    final bbcNews = fixture.feeds.bbcNews;
    final server = _stubFeedSubscription(bbcNews);

    await pumpAppWithAuth(tester, server);
    await _openTimeline(tester, bbcNews);

    await tester.tapAndSettle(byId(SubscriptionMenuId.menuButton));
    await tester.tapAndSettle(byId(SubscriptionMenuId.unsubscribeMenuItem));
    expect(find.bySemanticsLabel('Unsubscribed'), findsOneWidget);

    await tester.tapAndSettle(find.bySemanticsLabel('Undo'));
    expect(find.bySemanticsLabel('Subscribed'), findsOneWidget);

    // The subscription is back, so the menu offers to drop it again.
    await tester.tapAndSettle(byId(SubscriptionMenuId.menuButton));
    expect(byId(SubscriptionMenuId.unsubscribeMenuItem), findsOneWidget);
  });

  testWidgets('Subscribe to a known web feed', (tester) async {
    final candidate = fixture.feedCandidates.nasa;
    final nasa = fixture.feeds.nasa;
    final subscriptions = <api.Feed>[];
    final server = StubServer.withDefaultResponses()
      ..onGet(
        '/feeds',
        respond: (_) =>
            (200, api.GetFeeds200Response(feeds: subscriptions).toJson()),
      )
      ..onPut(
        '/feeds',
        bodyMatcher: api.SubscribeToFeedRequest(url: nasa.url).toJson(),
        respond: (_) {
          subscriptions.add(nasa);
          return (200, nasa.toJson());
        },
      )
      ..stubGet(
        '/feeds/search',
        body: api.SearchFeeds200Response(feeds: [candidate]).toJson(),
      );

    await pumpAppWithAuth(tester, server);
    await tester.tapAndSettle(byId(ScaffoldWithNavBarId.feedsNavDestination));
    expect(byId(FeedsScreenId.screen), findsOneWidget);
    await tester.tapAndSettle(byId(FeedsScreenId.addFeedButton));
    expect(byId(FeedSearchScreenId.screen), findsOneWidget);

    await tester.enterTextAndSettle(
      byId(FeedSearchScreenId.textField),
      nasa.url,
    );
    await tester.tapAndSettle(byId(FeedSearchScreenId.searchButton));
    await tester.tapAndSettle(
      byId(FeedSearchScreenId.candidateTile(candidate.title)),
    );
    expect(
      find.bySemanticsLabel('Subscribed to ${candidate.title}'),
      findsOneWidget,
    );
    expect(byId(FeedsListId.feedRow(nasa.title)), findsOneWidget);
  });
}

/// Stubs [feed]'s header, its timeline, and the two subscription routes, with
/// a `subscribed` flag that the DELETE and PUT flip — so the app bar menu
/// reflects what the server last reported, including after a refresh. The feed
/// and its timeline keep being served either way, because a feed is shared
/// across all users and unsubscribing only drops the caller's subscription.
StubServer _stubFeedSubscription(api.Feed feed) {
  var subscribed = true;
  return StubServer.withDefaultResponses()
    ..onGet(
      '/feeds/${feed.id}',
      respond: (_) => (200, {...feed.toJson(), 'subscribed': subscribed}),
    )
    ..onDelete(
      '/feeds/${feed.id}',
      respond: (_) {
        subscribed = false;
        return (204, null);
      },
    )
    ..onPut(
      '/feeds',
      bodyMatcher: api.SubscribeToFeedRequest(url: feed.url).toJson(),
      respond: (_) {
        subscribed = true;
        return (200, {...feed.toJson(), 'subscribed': true});
      },
    )
    ..stubGet(
      '/feeds/${feed.id}/timeline',
      body: api.GetFeedTimeline200Response(
        entries: [fixture.entries.nuclearDeal],
      ).toJson(),
    );
}

/// Navigates from the shell's Today tab to [feed]'s timeline screen.
Future<void> _openTimeline(WidgetTester tester, api.Feed feed) async {
  await tester.tapAndSettle(byId(ScaffoldWithNavBarId.feedsNavDestination));
  expect(byId(FeedsScreenId.screen), findsOneWidget);
  await tester.tapAndSettle(byId(FeedsListId.feedRow(feed.title)));
  expect(byId(FeedDetailScreenId.screen), findsOneWidget);
}
