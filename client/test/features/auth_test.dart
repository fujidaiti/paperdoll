import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:openapi/api.dart' as api;
import 'package:paperdoll/core/router/routes.dart';
import 'package:paperdoll/features/auth/presentation/sign_in_screen.dart';
import 'package:paperdoll/features/auth/presentation/sign_up_screen.dart';
import 'package:paperdoll/features/auth/presentation/verify_email_screen.dart';
import 'package:paperdoll/features/newspaper/presentation/today_screen.dart';

import '../src/boilerplate.dart';
import '../src/semantics.dart';
import '../src/stub_server.dart';

const _email = 'newuser@example.com';
const _password = 'a-strong-password';
const _ticket = 'ticket-from-signup';
const _code = '123456';
const _token = 'issued-token';

void main() {
  group('Sign up', () {
    testWidgets('Sign up to get a verification code', (tester) async {
      await pumpApp(tester, serverStubbingSignUp(status: 202));
      await startSignUp(tester);
      expect(byId(VerifyEmailScreenId.screen), findsOneWidget);
      // The address shares its label with the text around it.
      expect(
        find.bySemanticsLabel(RegExp(RegExp.escape(_email))),
        findsOneWidget,
      );
    });

    testWidgets('Sign up with an invalid address keeps the form open', (
      tester,
    ) async {
      await pumpApp(
        tester,
        serverStubbingSignUp(status: 400, message: 'Bad email'),
      );
      await startSignUp(tester);
      expect(find.bySemanticsLabel('Bad email'), findsOneWidget);
      expect(byId(SignUpScreenId.screen), findsOneWidget);
    });

    testWidgets('Sign up with a taken address offers signing in', (
      tester,
    ) async {
      await pumpApp(
        tester,
        serverStubbingSignUp(status: 409, message: 'Email already registered'),
      );
      await startSignUp(tester);
      expect(find.bySemanticsLabel('Email already registered'), findsOneWidget);
      expect(byId(SignUpScreenId.screen), findsOneWidget);

      await tester.tapAndSettle(find.bySemanticsLabel('Sign in'));
      expect(byId(SignInScreenId.screen), findsOneWidget);
    });

    testWidgets('Sign up refused by the send throttle keeps the form open', (
      tester,
    ) async {
      await pumpApp(
        tester,
        serverStubbingSignUp(status: 429, message: 'Too many codes sent'),
      );
      await startSignUp(tester);
      expect(find.bySemanticsLabel('Too many codes sent'), findsOneWidget);
      expect(byId(SignUpScreenId.screen), findsOneWidget);
    });

    testWidgets('Sign up failing on the server keeps the form open', (
      tester,
    ) async {
      await pumpApp(
        tester,
        serverStubbingSignUp(status: 500, message: 'Server down'),
      );
      await startSignUp(tester);
      expect(find.bySemanticsLabel('Server down'), findsOneWidget);
      expect(byId(SignUpScreenId.screen), findsOneWidget);
    });
  });

  group('Verify email', () {
    testWidgets('Verify the email address to finish signing up', (
      tester,
    ) async {
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/verify-email',
          body: api.AuthToken(token: _token).toJson(),
          bodyMatcher: api.VerifySignUpEmailRequest(
            ticket: _ticket,
            verificationCode: _code,
            device: 'TestDevice',
          ).toJson(),
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await enterCode(tester, _code);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));

      expect(byId(TodayScreenId.screen), findsOneWidget);
    });

    testWidgets('Verify a code that starts with a zero', (tester) async {
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/verify-email',
          body: api.AuthToken(token: _token).toJson(),
          // A String, not a number: the leading zero is part of the code.
          bodyMatcher: {'verification_code': '042931'},
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await enterCode(tester, '042931');
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));
      expect(byId(TodayScreenId.screen), findsOneWidget);
    });

    testWidgets('Verify with a wrong code to correct it in place', (
      tester,
    ) async {
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/verify-email',
          status: 401,
          body: api.Error(message: 'The code is wrong').toJson(),
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await enterCode(tester, '000000');
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));

      expect(find.bySemanticsLabel('The code is wrong'), findsOneWidget);
      expect(byId(VerifyEmailScreenId.screen), findsOneWidget);
      // The code stays put so the user edits it rather than retyping it.
      expect(codeFieldText(tester), '000000');
    });

    testWidgets('Retry after a wrong code finishes signing up', (tester) async {
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/verify-email',
          status: 401,
          body: api.Error(message: 'The code is wrong').toJson(),
          bodyMatcher: {'verification_code': '000000'},
        )
        ..stubPost(
          '/signup/verify-email',
          body: api.AuthToken(token: _token).toJson(),
          bodyMatcher: {'verification_code': _code},
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await enterCode(tester, '000000');
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));
      await enterCode(tester, _code);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));
      expect(byId(TodayScreenId.screen), findsOneWidget);
    });

    testWidgets('Verify with a malformed code keeps the screen open', (
      tester,
    ) async {
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/verify-email',
          status: 400,
          body: api.Error(message: 'Malformed code').toJson(),
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await enterCode(tester, _code);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));
      expect(find.bySemanticsLabel('Malformed code'), findsOneWidget);
      expect(byId(VerifyEmailScreenId.screen), findsOneWidget);
    });

    testWidgets('Verify a dead attempt to start over', (tester) async {
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/verify-email',
          status: 404,
          body: api.Error(message: 'No live attempt').toJson(),
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await enterCode(tester, _code);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));

      // Further codes are refused, so the screen stops taking them.
      expect(byId(VerifyEmailScreenId.codeField), findsNothing);
      expect(byId(VerifyEmailScreenId.submitButton), findsNothing);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.startOverButton));
      expect(byId(SignUpScreenId.screen), findsOneWidget);
    });

    testWidgets('Verify an address taken meanwhile to sign in instead', (
      tester,
    ) async {
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/verify-email',
          status: 409,
          body: api.Error(message: 'Email already registered').toJson(),
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await enterCode(tester, _code);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));

      // The user is told, not moved: leaving the screen is their choice.
      expect(byId(VerifyEmailScreenId.screen), findsOneWidget);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.goToSignInButton));
      expect(byId(SignInScreenId.screen), findsOneWidget);
    });

    testWidgets('Verify again after the server fails', (tester) async {
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/verify-email',
          status: 500,
          body: api.Error(message: 'Server down').toJson(),
          bodyMatcher: {'verification_code': '111111'},
        )
        ..stubPost(
          '/signup/verify-email',
          body: api.AuthToken(token: _token).toJson(),
          bodyMatcher: {'verification_code': _code},
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await enterCode(tester, '111111');
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));
      expect(find.bySemanticsLabel('Server down'), findsOneWidget);

      // The attempt is still live, so the screen stays usable.
      await enterCode(tester, _code);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));
      expect(byId(TodayScreenId.screen), findsOneWidget);
    });

    testWidgets('Submit stays disabled below six digits', (tester) async {
      await pumpApp(tester, serverStubbingSignUp());
      await startSignUp(tester);

      expect(
        tester.getSemantics(byId(VerifyEmailScreenId.submitButton)),
        isSemantics(hasEnabledState: true, isEnabled: false),
      );
      await enterCode(tester, '12345');
      expect(
        tester.getSemantics(byId(VerifyEmailScreenId.submitButton)),
        isSemantics(hasEnabledState: true, isEnabled: false),
      );
      await enterCode(tester, _code);
      expect(
        tester.getSemantics(byId(VerifyEmailScreenId.submitButton)),
        isSemantics(hasEnabledState: true, isEnabled: true),
      );
    });
  });

  group('Resend verification', () {
    testWidgets('Send another code and verify with it', (tester) async {
      const newTicket = 'ticket-from-resend';
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/resend-verification',
          status: 202,
          body: api.SignUpTicket(ticket: newTicket).toJson(),
          bodyMatcher: api.ResendSignUpVerificationRequest(ticket: _ticket)
              .toJson(),
        )
        // Only the replacement ticket is answered: verifying with the original
        // one would go unstubbed and fail the test.
        ..stubPost(
          '/signup/verify-email',
          body: api.AuthToken(token: _token).toJson(),
          bodyMatcher: {'ticket': newTicket},
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await enterCode(tester, '111111');
      await tester.tapAndSettle(byId(VerifyEmailScreenId.resendButton));

      expect(
        find.bySemanticsLabel('A new code was sent to $_email'),
        findsOneWidget,
      );
      // The old code no longer verifies, so keeping it on screen would mislead.
      expect(codeFieldText(tester), isEmpty);

      await enterCode(tester, _code);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));
      expect(byId(TodayScreenId.screen), findsOneWidget);
    });

    testWidgets('Send another code for a dead attempt to start over', (
      tester,
    ) async {
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/resend-verification',
          status: 404,
          body: api.Error(message: 'No live attempt').toJson(),
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.resendButton));
      await tester.tapAndSettle(byId(VerifyEmailScreenId.startOverButton));
      expect(byId(SignUpScreenId.screen), findsOneWidget);
    });

    testWidgets('Send another code to an address taken meanwhile', (
      tester,
    ) async {
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/resend-verification',
          status: 409,
          body: api.Error(message: 'Email already registered').toJson(),
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.resendButton));
      expect(byId(VerifyEmailScreenId.screen), findsOneWidget);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.goToSignInButton));
      expect(byId(SignInScreenId.screen), findsOneWidget);
    });

    testWidgets('Send another code refused by the send throttle', (
      tester,
    ) async {
      final server = serverStubbingSignUp()
        ..stubPost(
          '/signup/resend-verification',
          status: 429,
          body: api.Error(message: 'Too many codes sent').toJson(),
        )
        ..stubPost(
          '/signup/verify-email',
          body: api.AuthToken(token: _token).toJson(),
          bodyMatcher: {'ticket': _ticket},
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.resendButton));
      expect(find.bySemanticsLabel('Too many codes sent'), findsOneWidget);

      // The earlier code may still be valid, so the screen stays usable.
      await enterCode(tester, _code);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.submitButton));
      expect(byId(TodayScreenId.screen), findsOneWidget);
    });

    testWidgets('Send another code again after the server fails', (
      tester,
    ) async {
      var resends = 0;
      final server = serverStubbingSignUp()
        ..onPost(
          '/signup/resend-verification',
          respond: (_) {
            resends++;
            return (500, api.Error(message: 'Server down').toJson());
          },
        );
      await pumpApp(tester, server);

      await startSignUp(tester);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.resendButton));
      expect(find.bySemanticsLabel('Server down'), findsOneWidget);
      await tester.tapAndSettle(byId(VerifyEmailScreenId.resendButton));
      expect(resends, 2);
    });
  });

  group('Router', () {
    testWidgets('Opening verification without an attempt goes to sign up', (
      tester,
    ) async {
      await pumpApp(tester, StubServer.withDefaultResponses());
      GoRouter.of(tester.element(byId(SignInScreenId.screen)))
          .goNamed(routeVerifyEmailName);
      await tester.pumpAndSettle();
      expect(byId(SignUpScreenId.screen), findsOneWidget);
    });
  });

  group('Sign in', () {
    testWidgets('Sign in to an existing account', (tester) async {
      final server = StubServer.withDefaultResponses()
        ..stubPost(
          '/signin',
          body: api.AuthToken(token: _token).toJson(),
          bodyMatcher: api.SignInRequest(
            email: 'alice@example.com',
            password: 'correct-password',
            device: 'TestDevice',
          ).toJson(),
        );
      await pumpApp(tester, server);

      expect(byId(SignInScreenId.screen), findsOneWidget);
      await signIn(tester, 'alice@example.com', 'correct-password');
      expect(byId(TodayScreenId.screen), findsOneWidget);
    });

    testWidgets('Sign in with a padded email address', (tester) async {
      final server = StubServer.withDefaultResponses()
        ..stubPost(
          '/signin',
          body: api.AuthToken(token: _token).toJson(),
          bodyMatcher: api.SignInRequest(
            email: 'user@example.com',
            password: 'a-password',
            device: 'TestDevice',
          ).toJson(),
        );
      await pumpApp(tester, server);

      await signIn(tester, '  user@example.com  ', 'a-password');
      expect(byId(TodayScreenId.screen), findsOneWidget);
    });

    testWidgets('Signing in with wrong credentials keeps the form open', (
      tester,
    ) async {
      final server = StubServer.withDefaultResponses()
        ..stubPost(
          '/signin',
          status: 400,
          body: api.Error(message: 'Email or password is incorrect').toJson(),
          bodyMatcher: api.SignInRequest(
            email: 'alice@example.com',
            password: 'wrong-password',
            device: 'TestDevice',
          ).toJson(),
        );
      await pumpApp(tester, server);

      await signIn(tester, 'alice@example.com', 'wrong-password');
      expect(
        find.bySemanticsLabel('Email or password is incorrect'),
        findsOneWidget,
      );
      expect(byId(SignInScreenId.screen), findsOneWidget);
    });

    testWidgets('Submitting empty credentials does nothing', (tester) async {
      await pumpApp(tester, StubServer.withDefaultResponses());
      await tester.tapAndSettle(byId(SignInScreenId.submitButton));
      // The screen guards on empty input, so it stays put without asking the
      // server — `/signin` is left unstubbed, and a request would surface an
      // error snackbar.
      expect(find.byType(SnackBar), findsNothing);
      expect(byId(SignInScreenId.screen), findsOneWidget);
    });

    testWidgets('Switch between sign-in and sign-up', (tester) async {
      await pumpApp(tester, StubServer.withDefaultResponses());
      await tester.tapAndSettle(byId(SignInScreenId.goToSignUpButton));
      expect(byId(SignUpScreenId.screen), findsOneWidget);
      await tester.tapAndSettle(byId(SignUpScreenId.goToSignInButton));
      expect(byId(SignInScreenId.screen), findsOneWidget);
    });

    testWidgets('Open the app with a stored token', (tester) async {
      await pumpApp(
        tester,
        StubServer.withDefaultResponses(),
        token: 'stored-token',
      );
      expect(byId(TodayScreenId.screen), findsOneWidget);
      expect(byId(SignInScreenId.screen), findsNothing);
      expect(byId(SignUpScreenId.screen), findsNothing);
    });
  });
}

/// A server that answers `POST /signup` for the fixed credentials. Defaults to
/// the 202 + ticket of the happy path; pass [status] and [message] for the
/// failures.
StubServer serverStubbingSignUp({int status = 202, String? message}) {
  return StubServer.withDefaultResponses()..stubPost(
    '/signup',
    status: status,
    body: message == null
        ? api.SignUpTicket(ticket: _ticket).toJson()
        : api.Error(message: message).toJson(),
    bodyMatcher: api.SignUpRequest(email: _email, password: _password).toJson(),
  );
}

/// Walks from the sign-in screen through the sign-up form with the fixed
/// credentials, landing on the verification screen when the server answered
/// 202.
Future<void> startSignUp(WidgetTester tester) async {
  await tester.tapAndSettle(byId(SignInScreenId.goToSignUpButton));
  await tester.enterTextAndSettle(byId(SignUpScreenId.emailField), _email);
  await tester.enterTextAndSettle(
    byId(SignUpScreenId.passwordField),
    _password,
  );
  await tester.tapAndSettle(byId(SignUpScreenId.submitButton));
}

Future<void> enterCode(WidgetTester tester, String code) =>
    tester.enterTextAndSettle(byId(VerifyEmailScreenId.codeField), code);

String codeFieldText(WidgetTester tester) =>
    tester.getSemantics(byId(VerifyEmailScreenId.codeField)).value;

Future<void> signIn(WidgetTester tester, String email, String password) async {
  await tester.enterTextAndSettle(byId(SignInScreenId.emailField), email);
  await tester.enterTextAndSettle(byId(SignInScreenId.passwordField), password);
  await tester.tapAndSettle(byId(SignInScreenId.submitButton));
}
