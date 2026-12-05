import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:paperdoll/features/feed/domain/post_field.dart';
import 'package:paperdoll/features/feed/domain/simplified_page.dart';

/// Runs each case in test/testdata/evident_fields: a simplified page whose
/// box has a `data-box` attribute, and whose nodes that [evidentFields] must
/// mark name their fields in `data-field`.
void main() {
  final cases = Directory('test/testdata/evident_fields')
      .listSync()
      .whereType<File>()
      .where((f) => f.path.endsWith('.html'));
  for (final file in cases) {
    test(file.uri.pathSegments.last, () {
      final page = SimplifiedPage.parse(file.readAsStringSync());
      final box = page.nodes.singleWhere(
        (n) => n.attributes.containsKey('data-box'),
      );
      final want = {
        for (final n in page.nodes)
          for (final field in (n.attributes['data-field'] ?? '').split(' '))
            if (field.isNotEmpty) PostField.values.byName(field): n,
      };
      expect(evidentFields(box), want);
    });
  }
}
