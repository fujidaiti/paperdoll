import 'dart:async';

import 'package:flutter_test/flutter_test.dart';

Future<void> testExecutable(FutureOr<void> Function() testMain) async {
  // Fail a test that taps a covered widget, instead of only printing a warning.
  WidgetController.hitTestWarningShouldBeFatal = true;
  await testMain();
}
