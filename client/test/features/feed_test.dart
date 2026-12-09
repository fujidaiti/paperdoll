import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:openapi/api.dart' as api;
import 'package:paperdoll/debug_keys.dart';
import 'package:patrol_finders/patrol_finders.dart';

import '../src/boilerplate.dart';
import '../src/fixture.dart';
import '../src/stub_server.dart';

void main() {
  patrolWidgetTest('Check feeds and read a feed entry', (t) async {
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

    await pumpAppWithAuth(t, server);

    await t(AppDebugKey.feedsNavDestination).tap();
    await t(AppDebugKey.feedsScreen).waitUntilVisible();
    await t(AppDebugKey.feedRow(bbcNews.title)).tap();
    await t(AppDebugKey.feedDetailScreen).waitUntilVisible();
    await t(AppDebugKey.feedEntryRow(entry.title)).tap();
    await t(AppDebugKey.feedEntryReaderScreen).waitUntilVisible();
    await t(AppDebugKey.readerTitle(entry.title)).waitUntilVisible();
    expect(
      t.tester.getSemantics(find.byKey(AppDebugKey.readerArticleTab)),
      isSemantics(isSelected: true),
    );
  });

  patrolWidgetTest('Unsubscribe from a feed and subscribe again', (t) async {
    final bbcNews = fixture.feeds.bbcNews;
    final server = _stubFeedSubscription(bbcNews);

    await pumpAppWithAuth(t, server);
    await _openTimeline(t, bbcNews);

    await t(AppDebugKey.feedDetailMenuButton).tap();
    await t(AppDebugKey.unsubscribeMenuItem).tap();
    await t(AppDebugKey.unsubscribeSuccessSnackBar).waitUntilVisible();

    // The feed is shared across all users, so it is not deleted: the screen
    // stays put and its timeline is still readable.
    expect(t(AppDebugKey.feedDetailScreen), findsOneWidget);
    expect(
      t(AppDebugKey.feedEntryRow(fixture.entries.nuclearDeal.title)),
      findsOneWidget,
    );

    // The menu now offers the opposite action.
    await t(AppDebugKey.feedDetailMenuButton).tap();
    await t(AppDebugKey.subscribeMenuItem).tap();
    await t(AppDebugKey.subscribeSuccessSnackBar).waitUntilVisible();

    await t(AppDebugKey.feedDetailMenuButton).tap();
    await t(AppDebugKey.unsubscribeMenuItem).waitUntilVisible();
  });

  patrolWidgetTest('Undo an unsubscribe from the snackbar', (t) async {
    final bbcNews = fixture.feeds.bbcNews;
    final server = _stubFeedSubscription(bbcNews);

    await pumpAppWithAuth(t, server);
    await _openTimeline(t, bbcNews);

    await t(AppDebugKey.feedDetailMenuButton).tap();
    await t(AppDebugKey.unsubscribeMenuItem).tap();
    await t(AppDebugKey.unsubscribeSuccessSnackBar).waitUntilVisible();

    await t('Undo').tap();
    await t(AppDebugKey.subscribeSuccessSnackBar).waitUntilVisible();

    // The subscription is back, so the menu offers to drop it again.
    await t(AppDebugKey.feedDetailMenuButton).tap();
    await t(AppDebugKey.unsubscribeMenuItem).waitUntilVisible();
  });

  patrolWidgetTest('Subscribe to a known web feed', (t) async {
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

    await pumpAppWithAuth(t, server);
    await t(AppDebugKey.feedsNavDestination).tap();
    await t(AppDebugKey.feedsScreen).waitUntilVisible();
    await t(AppDebugKey.addFeedButton).tap();
    await t(AppDebugKey.feedSearchScreen).waitUntilVisible();

    await t(AppDebugKey.feedSearchTextField).enterText(nasa.url);
    await t(AppDebugKey.feedSearchButton).tap();
    await t(AppDebugKey.feedCandidateTile(candidate.title)).tap();
    await t(AppDebugKey.subscribeSuccessSnackBar).waitUntilVisible();
    await t(AppDebugKey.feedRow(nasa.title)).waitUntilVisible();
  });
  patrolWidgetTest('Mark a found post as not a post and restore it', (t) async {
    final blog = fixture.feeds.exampleBlog;
    final editor = _readEditorJson('editor.json');
    final server = _stubSelectorEditor(blog, editor)
      ..stubPut(
        '/feed-selector-editors/42/marks',
        body: _readEditorJson('not_a_post_state.json'),
        bodyMatcher: {
          'excluded_links': ['blog.example.com/newsletter'],
        },
      )
      ..stubPut(
        '/feed-selector-editors/42/marks',
        body: editor,
        bodyMatcher: {'excluded_links': <String>[]},
      );

    await pumpAppWithAuth(t, server);
    await _openSelectorEditor(t, blog);
    await t('3 post(s) found.').waitUntilVisible();

    await t('Our newsletter').tap();
    await t('Not a post').tap();
    await t('2 post(s) found.').waitUntilVisible();

    await t('Our newsletter').tap();
    expect(t('Marked as not a post.'), findsOneWidget);
    await t('Restore').tap();
    await t('3 post(s) found.').waitUntilVisible();
  });

  patrolWidgetTest('Exclude a section that holds a marked post', (t) async {
    final blog = fixture.feeds.exampleBlog;
    final server = _stubSelectorEditor(blog, _readEditorJson('editor.json'))
      ..stubPut(
        '/feed-selector-editors/42/marks',
        body: _readEditorJson('excluded_section_state.json'),
        bodyMatcher: {
          'excluded_nodes': [1],
        },
      );

    await pumpAppWithAuth(t, server);
    await _openSelectorEditor(t, blog);

    // Widens the selection from the tapped link to the main content, which
    // holds every post.
    await t('Go').tap();
    await t.tester.drag(find.byType(Slider), const Offset(1000, 0));
    await t.pumpAndSettle();
    await t('Exclude').tap();
    expect(t('Exclude this section?'), findsOneWidget);
    await t(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.text('Exclude'),
      ),
    ).tap();

    await t(RegExp('^Excluded: ')).waitUntilVisible();
    expect(t('First post'), findsNothing);
  });

  patrolWidgetTest('Save the posts and see them in the timeline', (t) async {
    final blog = fixture.feeds.exampleBlog;
    final entry = fixture.entries.nuclearDeal;
    final server = _stubSelectorEditor(blog, _readEditorJson('editor.json'));

    await pumpAppWithAuth(t, server);
    await _openSelectorEditor(t, blog);

    // The commit stores the posts as entries of the feed.
    server
      ..stubPost('/feed-selector-editors/42/commit', status: 204)
      ..stubGet(
        '/feeds/${blog.id}/timeline',
        body: api.GetFeedTimeline200Response(entries: [entry]).toJson(),
      );
    await t(AppDebugKey.saveSelectorsButton).tap();
    await t(AppDebugKey.saveSelectorsSuccessSnackBar).waitUntilVisible();
    await t(AppDebugKey.feedDetailScreen).waitUntilVisible();
    await t(entry.title).waitUntilVisible();
  });

  patrolWidgetTest('Leave a selector editor that expired', (t) async {
    final blog = fixture.feeds.exampleBlog;
    final server = _stubSelectorEditor(blog, _readEditorJson('editor.json'))
      ..stubPut(
        '/feed-selector-editors/42/marks',
        status: 410,
        body: {'message': 'The selector editor expired'},
      );

    await pumpAppWithAuth(t, server);
    await _openSelectorEditor(t, blog);

    await t('Our newsletter').tap();
    await t('Not a post').tap();
    await t(AppDebugKey.selectorEditorExpiredDialog).waitUntilVisible();
    await t('OK').tap();
    await t(AppDebugKey.feedDetailScreen).waitUntilVisible();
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
Future<void> _openTimeline(PatrolTester t, api.Feed feed) async {
  await t(AppDebugKey.feedsNavDestination).tap();
  await t(AppDebugKey.feedsScreen).waitUntilVisible();
  await t(AppDebugKey.feedRow(feed.title)).tap();
  await t(AppDebugKey.feedDetailScreen).waitUntilVisible();
}

/// Reads a response of the selector editor API from test/testdata, recorded
/// from the server on the page of `fixture.feeds.exampleBlog`.
Map<String, Object?> _readEditorJson(String name) =>
    jsonDecode(File('test/testdata/selector_editor/$name').readAsStringSync())
        as Map<String, Object?>;

/// Stubs [feed]'s header and timeline, and opening the selector editor of the
/// feed with [editor].
StubServer _stubSelectorEditor(api.Feed feed, Map<String, Object?> editor) =>
    StubServer.withDefaultResponses()
      ..stubGet('/feeds', body: api.GetFeeds200Response(feeds: [feed]).toJson())
      ..stubGet('/feeds/${feed.id}', body: feed.toJson())
      ..stubGet(
        '/feeds/${feed.id}/timeline',
        body: api.GetFeedTimeline200Response(entries: []).toJson(),
      )
      ..stubPost(
        '/feeds/${feed.id}/selector-editors',
        status: 201,
        body: editor,
      );

/// Navigates from the shell's Today tab to the selector editor of [feed]
/// through the menu of its timeline.
Future<void> _openSelectorEditor(PatrolTester t, api.Feed feed) async {
  await _openTimeline(t, feed);
  await t(AppDebugKey.feedDetailMenuButton).tap();
  await t(AppDebugKey.editPostsMenuItem).tap();
  await t(AppDebugKey.selectorEditorScreen).waitUntilVisible();
}
