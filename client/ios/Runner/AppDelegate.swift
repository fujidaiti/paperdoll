import Flutter
import Shared
import UIKit

private let secureStorageChannel = "dev.norelease.paperdoll/secure_storage"

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication
      .LaunchOptionsKey: Any]?
  ) -> Bool {
    sweepOrphanedUploadBodies()
    return super.application(
      application,
      didFinishLaunchingWithOptions: launchOptions
    )
  }

  func didInitializeImplicitFlutterEngine(
    _ engineBridge: FlutterImplicitEngineBridge
  ) {
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)
    FlutterMethodChannel(
      name: secureStorageChannel,
      binaryMessenger: engineBridge.applicationRegistrar.messenger()
    ).setMethodCallHandler { call, result in
      do {
        switch call.method {
        case "readAuthToken":
          result(SecureStorage.readAuthToken())
        case "writeAuthToken":
          try SecureStorage.writeAuthToken(
            (call.arguments as? [String: Any])?["value"] as? String
          )
          result(nil)
        default:
          result(FlutterMethodNotImplemented)
        }
      } catch {
        result(
          FlutterError(
            code: "secure_storage_failed",
            message: error.localizedDescription,
            details: nil
          )
        )
      }
    }
    #if E2E
      registerLaunchArgumentsChannel(
        messenger: engineBridge.applicationRegistrar.messenger()
      )
    #endif
  }

  #if E2E
    /// Lets e2e/main.dart read the launch arguments a Maestro flow passes to
    /// `launchApp`. Maestro passes them as process arguments (`-key value`).
    /// They are parsed here rather than read from UserDefaults' arguments
    /// domain, because that domain drops a value starting with "-", and an
    /// auth token can start with "-". Compiled only in the e2e build
    /// configurations, which set the E2E condition.
    private func registerLaunchArgumentsChannel(
      messenger: FlutterBinaryMessenger
    ) {
      FlutterMethodChannel(
        name: "dev.norelease.paperdoll/launch_arguments",
        binaryMessenger: messenger
      ).setMethodCallHandler { call, result in
        switch call.method {
        case "read":
          var arguments: [String: String] = [:]
          let process = ProcessInfo.processInfo.arguments
          var i = 1  // process[0] is the executable path.
          while i < process.count - 1 {
            if process[i].hasPrefix("-") {
              arguments[String(process[i].dropFirst())] = process[i + 1]
              i += 2
            } else {
              i += 1
            }
          }
          result(arguments)
        default:
          result(FlutterMethodNotImplemented)
        }
      }
    }
  #endif

  private var backgroundSessionCompletionHandlers: [String: () -> Void] = [:]

  override func application(
    _ application: UIApplication,
    handleEventsForBackgroundURLSession identifier: String,
    completionHandler: @escaping () -> Void
  ) {
    backgroundSessionCompletionHandlers[identifier] = completionHandler

    // Create a new session with the ID that the share extension generated,
    // so that we can receive session events.
    let configuration = URLSessionConfiguration.background(
      withIdentifier: identifier
    )
    configuration.sharedContainerIdentifier = AppGroup.identifier
    _ = URLSession(
      configuration: configuration,
      delegate: self,
      delegateQueue: nil
    )
  }

  /// Upload bodies older than this are assumed orphaned and swept on launch.
  private let orphanedBodyAge: TimeInterval = 24 * 60 * 60

  /// Removes request bodies orphaned by a crash before any task delegate fired.
  /// Anything younger than the cutoff may still belong to a transfer the system is holding.
  private func sweepOrphanedUploadBodies() {
    guard let directory = AppGroup.sharedDirectory else { return }
    let cutoff = Date().addingTimeInterval(-orphanedBodyAge)
    let bodies =
      (try? FileManager.default.contentsOfDirectory(
        at: directory,
        includingPropertiesForKeys: [.contentModificationDateKey]
      )) ?? []

    for body in bodies {
      let modified = try? body.resourceValues(forKeys: [
        .contentModificationDateKey
      ])
      .contentModificationDate
      if let modified, modified < cutoff {
        try? FileManager.default.removeItem(at: body)
      }
    }
  }
}

/// Handles HTTP transfer completion events for requests that the share extension makes.
/// Since URLSession requires us to write the request body to a local file, we remove it
/// here after the transfer finishes regardless of the result.
extension AppDelegate: URLSessionDataDelegate {
  func urlSession(
    _ session: URLSession,
    task: URLSessionTask,
    didCompleteWithError error: Error?
  ) {
    guard let name = task.taskDescription else { return }
    AppGroup.removeSharedFile(named: name)
  }

  func urlSessionDidFinishEvents(forBackgroundURLSession session: URLSession) {
    guard let identifier = session.configuration.identifier else { return }
    let completionHandler = backgroundSessionCompletionHandlers.removeValue(
      forKey: identifier
    )
    // UIKit requires this on the main thread.
    DispatchQueue.main.async { completionHandler?() }
  }
}
