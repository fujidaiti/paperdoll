# Run the widget tests. No device needed: they run the whole app on the
# Flutter test framework, with stubbed HTTP and in-memory platform storage.
.PHONY: test
test:
	fvm flutter test

# Run the app in debug mode on the target specified by D=<device-id>, with
# the flavor specified by F=<flavor> (stg, dev or e2e; dev by default).
F ?= dev
.PHONY: dev
dev:
	fvm flutter run --flavor $(F) --dart-define-from-file=.env.$(F).json -d $(D)
