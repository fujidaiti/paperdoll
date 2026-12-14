# Run the widget tests. No device needed: they run the whole app on the
# Flutter test framework, with stubbed HTTP and in-memory platform storage.
.PHONY: test
test:
	fvm flutter test

# Run the app in debug mode on the target specified by D=<device-id>.
.PHONY: dev
dev:
	fvm flutter run --flavor dev --dart-define-from-file=.env.dev.json -d $(D)
