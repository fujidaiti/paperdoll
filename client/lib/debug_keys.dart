import 'package:flutter/widgets.dart';

/// Names of the widgets that tests target.
///
/// Widget tests find a widget by its key. Maestro flows can't see keys, so a
/// widget that a flow targets is also wrapped in `Semantics(identifier: ...)`
/// with the key's string as the identifier: `AppDebugKey.signInScreen.value`.
// Intentional namespace class — Dart has no dedicated namespace syntax.
// ignore: avoid_classes_with_only_static_members
abstract final class AppDebugKey {
  static const addFeedButton = ValueKey('addFeedButton');
  static const archiveSuccessSnackBar = ValueKey('archiveSuccessSnackBar');
  static const archivedButton = ValueKey('archivedButton');
  static const archivedReadingListScreen = ValueKey(
    'archivedReadingListScreen',
  );
  static const unarchiveSuccessSnackBar = ValueKey('unarchiveSuccessSnackBar');
  static const feedDetailScreen = ValueKey('feedDetailScreen');
  static const feedDetailMenuButton = ValueKey('feedDetailMenuButton');
  static const subscribeMenuItem = ValueKey('subscribeMenuItem');
  static const unsubscribeMenuItem = ValueKey('unsubscribeMenuItem');
  static const feedEntryReaderArchiveButton = ValueKey(
    'feedEntryReaderArchiveButton',
  );
  static const feedEntryReaderArchivedBanner = ValueKey(
    'feedEntryReaderArchivedBanner',
  );
  static const feedEntryReaderBookmarkButton = ValueKey(
    'feedEntryReaderBookmarkButton',
  );
  static const feedEntryReaderOpenOriginalButton = ValueKey(
    'feedEntryReaderOpenOriginalButton',
  );
  static const feedEntryReaderScreen = ValueKey('feedEntryReaderScreen');
  static const feedSearchButton = ValueKey('feedSearchButton');
  static const feedSearchScreen = ValueKey('feedSearchScreen');
  static const feedSearchTextField = ValueKey('feedSearchTextField');
  static const feedsNavDestination = ValueKey('feedsNavDestination');
  static const feedsScreen = ValueKey('feedsScreen');
  static const readingListNavDestination = ValueKey(
    'readingListNavDestination',
  );
  static const readingListScreen = ValueKey('readingListScreen');
  static const readerArticleTab = ValueKey('readerArticleTab');
  static const readerWebTab = ValueKey('readerWebTab');
  static const webClipReaderScreen = ValueKey('webClipReaderScreen');
  static const webClipReaderArchiveButton = ValueKey(
    'webClipReaderArchiveButton',
  );
  static const webClipReaderArchivedBanner = ValueKey(
    'webClipReaderArchivedBanner',
  );
  static const webClipReaderBookmarkButton = ValueKey(
    'webClipReaderBookmarkButton',
  );
  static const webClipReaderOpenOriginalButton = ValueKey(
    'webClipReaderOpenOriginalButton',
  );
  static const removeFromReadingListSuccessSnackBar = ValueKey(
    'removeFromReadingListSuccessSnackBar',
  );
  static const saveToReadingListSuccessSnackBar = ValueKey(
    'saveToReadingListSuccessSnackBar',
  );
  static const settingsButton = ValueKey('settingsButton');
  static const settingsScreen = ValueKey('settingsScreen');
  static const signOutButton = ValueKey('signOutButton');
  static const signInScreen = ValueKey('signInScreen');
  static const signInEmailField = ValueKey('signInEmailField');
  static const signInPasswordField = ValueKey('signInPasswordField');
  static const signInSubmitButton = ValueKey('signInSubmitButton');
  static const signInGoToSignUpButton = ValueKey('signInGoToSignUpButton');
  static const signUpScreen = ValueKey('signUpScreen');
  static const signUpEmailField = ValueKey('signUpEmailField');
  static const signUpPasswordField = ValueKey('signUpPasswordField');
  static const signUpSubmitButton = ValueKey('signUpSubmitButton');
  static const signUpGoToSignInButton = ValueKey('signUpGoToSignInButton');
  static const subscribeSuccessSnackBar = ValueKey('subscribeSuccessSnackBar');
  static const unsubscribeSuccessSnackBar = ValueKey(
    'unsubscribeSuccessSnackBar',
  );
  static const verifyEmailScreen = ValueKey('verifyEmailScreen');
  static const verifyEmailCodeField = ValueKey('verifyEmailCodeField');
  static const verifyEmailSubmitButton = ValueKey('verifyEmailSubmitButton');
  static const verifyEmailResendButton = ValueKey('verifyEmailResendButton');
  static const verifyEmailCodeSentSnackBar = ValueKey(
    'verifyEmailCodeSentSnackBar',
  );
  static const verifyEmailStartOverButton = ValueKey(
    'verifyEmailStartOverButton',
  );
  static const verifyEmailGoToSignInButton = ValueKey(
    'verifyEmailGoToSignInButton',
  );
  static const todayNavDestination = ValueKey('todayNavDestination');
  static const todayScreen = ValueKey('todayScreen');
  static const newerIssueBanner = ValueKey('newerIssueBanner');

  static ValueKey<String> feedCandidateTile(String title) =>
      ValueKey('feedCandidate:$title');
  static ValueKey<String> feedEntryRow(String title) =>
      ValueKey('feedEntry:$title');
  static ValueKey<String> feedRow(String title) => ValueKey('feed:$title');
  static ValueKey<String> readingListRow(String title) =>
      ValueKey('readingList:$title');
  static ValueKey<String> readerTitle(String title) =>
      ValueKey('readerTitle:$title');
  static ValueKey<String> storyCard(String title) => ValueKey('story:$title');
}
