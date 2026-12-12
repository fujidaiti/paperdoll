//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of openapi.api;

class GetTodaysNewspaperSummary200Response {
  /// Returns a new [GetTodaysNewspaperSummary200Response] instance.
  GetTodaysNewspaperSummary200Response({
    required this.id,
    required this.publishedAt,
  });

  int id;

  DateTime publishedAt;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is GetTodaysNewspaperSummary200Response &&
          other.id == id &&
          other.publishedAt == publishedAt;

  @override
  int get hashCode =>
      // ignore: unnecessary_parenthesis
      (id.hashCode) + (publishedAt.hashCode);

  @override
  String toString() =>
      'GetTodaysNewspaperSummary200Response[id=$id, publishedAt=$publishedAt]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    json[r'id'] = this.id;
    json[r'published_at'] = this.publishedAt.toUtc().toIso8601String();
    return json;
  }

  /// Returns a new [GetTodaysNewspaperSummary200Response] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static GetTodaysNewspaperSummary200Response? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        assert(json.containsKey(r'id'),
            'Required key "GetTodaysNewspaperSummary200Response[id]" is missing from JSON.');
        assert(json[r'id'] != null,
            'Required key "GetTodaysNewspaperSummary200Response[id]" has a null value in JSON.');
        assert(json.containsKey(r'published_at'),
            'Required key "GetTodaysNewspaperSummary200Response[published_at]" is missing from JSON.');
        assert(json[r'published_at'] != null,
            'Required key "GetTodaysNewspaperSummary200Response[published_at]" has a null value in JSON.');
        return true;
      }());

      return GetTodaysNewspaperSummary200Response(
        id: mapValueOfType<int>(json, r'id')!,
        publishedAt: mapDateTime(json, r'published_at', r'')!,
      );
    }
    return null;
  }

  static List<GetTodaysNewspaperSummary200Response> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <GetTodaysNewspaperSummary200Response>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = GetTodaysNewspaperSummary200Response.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, GetTodaysNewspaperSummary200Response> mapFromJson(
      dynamic json) {
    final map = <String, GetTodaysNewspaperSummary200Response>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value =
            GetTodaysNewspaperSummary200Response.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of GetTodaysNewspaperSummary200Response-objects as value to a dart map
  static Map<String, List<GetTodaysNewspaperSummary200Response>>
      mapListFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final map = <String, List<GetTodaysNewspaperSummary200Response>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = GetTodaysNewspaperSummary200Response.listFromJson(
          entry.value,
          growable: growable,
        );
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'id',
    'published_at',
  };
}
