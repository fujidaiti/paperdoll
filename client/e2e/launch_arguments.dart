import 'package:flutter/services.dart';

const _channel = MethodChannel('dev.norelease.paperdoll/launch_arguments');

/// Reads the arguments a Maestro flow passed to `launchApp`.
///
/// The native handler exists only in the e2e flavor. On Android it returns the
/// launching intent's extras; on iOS, the values in the arguments domain of
/// `UserDefaults`.
Future<Map<String, String>> readLaunchArguments() async {
  final arguments = await _channel.invokeMapMethod<String, String>('read');
  return arguments ?? const {};
}
