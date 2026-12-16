import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';
import 'package:paperdoll/app.dart';
import 'package:paperdoll/core/logging/app_logger.dart';
import 'package:paperdoll/core/logging/logging_provider_observer.dart';
import 'package:paperdoll/features/auth/presentation/providers/auth_providers.dart';

import 'launch_arguments.dart';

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
  final token = (await readLaunchArguments())['e2eAuthToken'] ?? '';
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
