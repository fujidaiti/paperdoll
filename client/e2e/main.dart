import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';
import 'package:paperdoll/app.dart';
import 'package:paperdoll/core/logging/app_logger.dart';
import 'package:paperdoll/core/logging/logging_provider_observer.dart';
import 'package:paperdoll/features/auth/presentation/providers/auth_providers.dart';

const _launchArgumentsChannel = MethodChannel(
  'dev.norelease.paperdoll/launch_arguments',
);

/// The app's entry point in the e2e build (`flutter build -t e2e/main.dart`).
///
/// It starts the app as `lib/main.dart` does. The only difference is that it
/// first writes the auth token a Maestro flow passes as the `e2eAuthToken`
/// launch argument, so the app starts signed in. The flow resets the app's
/// storage before launch, so nothing else needs to be done here.
Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  configureLogging();
  final container = createPaperdollContainer(
    observers: [const LoggingProviderObserver()],
  );
  final token = (await _readLaunchArguments())['e2eAuthToken'] ?? '';
  if (token.isNotEmpty) {
    await container.read(authRepositoryProvider).writeAuthToken(token);
  }
  runApp(
    UncontrolledProviderScope(
      container: container,
      child: const PaperdollApp(),
    ),
  );
}

/// Reads the arguments a Maestro flow passed to `launchApp`.
///
/// The native handler exists only in the e2e flavor. On Android it returns the
/// launching intent's extras; on iOS, the `-key value` pairs in the process
/// arguments.
Future<Map<String, String>> _readLaunchArguments() async {
  final arguments = await _launchArgumentsChannel
      .invokeMapMethod<String, String>('read');
  return arguments ?? const {};
}
