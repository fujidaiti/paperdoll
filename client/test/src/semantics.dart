import 'package:flutter_test/flutter_test.dart';

/// Finds the widget with the semantics identifier [id].
Finder byId(String id) => find.bySemanticsIdentifier(id);

extension SemanticsTester on WidgetTester {
  Future<void> tapAndSettle(Finder finder) async {
    await tap(finder);
    await pumpAndSettle();
  }

  Future<void> enterTextAndSettle(Finder finder, String text) async {
    await enterText(finder, text);
    await pumpAndSettle();
  }
}
