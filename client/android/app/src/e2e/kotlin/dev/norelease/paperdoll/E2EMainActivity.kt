package dev.norelease.paperdoll

import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

private const val LAUNCH_ARGUMENTS_CHANNEL = "dev.norelease.paperdoll/launch_arguments"

/**
 * The launcher activity of the e2e flavor. It adds one thing to [MainActivity]:
 * a channel through which e2e/main.dart reads the launch arguments a Maestro
 * flow passes to `launchApp`, which Maestro sends as the intent's extras.
 */
class E2EMainActivity : MainActivity() {
    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)

        MethodChannel(
            flutterEngine.dartExecutor.binaryMessenger, LAUNCH_ARGUMENTS_CHANNEL
        ).setMethodCallHandler { call, result ->
            when (call.method) {
                "read" -> {
                    val extras = intent.extras
                    val arguments = extras?.keySet()?.associateWith { extras.getString(it) ?: "" }
                    result.success(arguments ?: emptyMap<String, String>())
                }

                else -> result.notImplemented()
            }
        }
    }
}
