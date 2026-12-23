package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/fujidaiti/paperdoll/server/api"
	"github.com/fujidaiti/paperdoll/server/infra"
	"github.com/fujidaiti/paperdoll/server/itest/testenv"
	"go.yaml.in/yaml/v3"
)

// The E2E runner. It owns the test environment (a test DB, a mail server and
// a stub HTTP server, see [testenv]), builds and installs the app, and runs
// each Maestro flow in its own session:
//
//  1. creates the test account, seeds the DB with the flow's SEEDER, and
//     starts a fresh API server;
//  2. runs `maestro test` on the flow, passing the test account's token as
//     E2E_AUTH_TOKEN if the flow's STATE is signedIn;
//  3. stops the API server and clears the DB, the mailbox and the stub rules.
//
// Flows never call the runner. They read emails straight from the mail
// server's HTTP API, which testenv binds to a fixed port (mailServerAPIPort).
//
// Usage, from client/e2e:
//
//	go run ./runner --device <id> [--profile] [<flow paths or globs>]
//
// Examples:
//
//	# Run every flow on an Android emulator.
//	go run ./runner --device emulator-5554
//
//	# Run one flow, with the app built in profile mode.
//	go run ./runner --device emulator-5554 --profile flows/auth/sign_out.yaml
//
//	# Run every flow in a directory on an iOS simulator.
//	go run ./runner --device 030FFDCF-5961-4EC8-A8E7-EF8079F635BF flows/reading_list
//
//	# Run the flows that match a glob. Quote it so that the shell doesn't expand it.
//	go run ./runner --device emulator-5554 'flows/**/read_*.yaml'
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

const (
	// The API server's port, which is the one api.NewServer listens on.
	apiServerPort = "8080"

	stubServerHost = "127.0.0.1"
	// Flows open pages at http://blog.localhost:8081, so this must not change
	// without updating flows/reading_list/subflows.
	stubServerPort = "8081"

	mailServerHost     = "127.0.0.1"
	mailServerSMTPPort = "1026"
	// Flow scripts read emails from http://localhost:8026, so this must not change
	// without updating flows/auth/scripts/read_mail_otp.js.
	mailServerAPIPort = "8026"
)

// The stub HTTP server's URL on the host. The API server uses it as its
// outbound HTTP proxy.
var stubServerAddr = must(url.Parse("http://" + net.JoinHostPort(stubServerHost, stubServerPort)))

// Directories of the runner itself, of client/e2e and of client. They are
// derived from this source file's path, so the runner finds its files (test
// data, flows, the Flutter project) wherever it was started from.
var (
	runnerDir = func() string {
		_, file, _, _ := runtime.Caller(0)
		return filepath.Dir(file)
	}()
	e2eDir    = filepath.Dir(runnerDir)
	clientDir = filepath.Dir(e2eDir)
	flowsDir  = filepath.Join(e2eDir, "flows")
)

// errFlowsFailed is returned when the run finished but at least one flow failed.
// The summary already says which, so main only sets the exit code.
var errFlowsFailed = errors.New("some flows failed")

func run(args []string) error {
	fset := flag.NewFlagSet("runner", flag.ContinueOnError)
	device := fset.String(
		"device",
		"",
		"ID of the Android emulator or iOS simulator to install on and run flows on (required)",
	)
	profileMode := fset.Bool(
		"profile",
		false,
		"build the app in profile mode (Android only)",
	)
	if err := fset.Parse(args); err != nil {
		return err
	}

	if *device == "" {
		return errors.New("--device is required")
	}

	flows, err := selectFlows(fset.Args())
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	platform, err := detectPlatform(ctx, *device)
	if err != nil {
		return err
	}
	mode := buildModeDebug
	if *profileMode {
		mode = buildModeProfile
	}
	if platform == platformIOS && *profileMode {
		return errors.New("--profile is not supported on iOS")
	}

	if platform == platformAndroid {
		defer removeADBPortForwarding(*device)
		if err := forwardADBPorts(ctx, *device); err != nil {
			return err
		}
	}

	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if err := testenv.ShutDown(ctx); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}()
	err = testenv.SetUp(ctx, netip.MustParseAddr(stubServerHost), stubServerPort, testenv.LaunchOption{
		EnableMailServer:   true,
		MailServerHost:     netip.MustParseAddr(mailServerHost),
		MailServerSMTPPort: mailServerSMTPPort,
		MailServerAPIPort:  mailServerAPIPort,
	})
	if err != nil {
		return err
	}

	if err := buildAndInstall(ctx, platform, *device, mode); err != nil {
		return err
	}

	resultsDir, err := os.MkdirTemp("", "paperdoll-e2e-")
	if err != nil {
		return fmt.Errorf("failed to create the results directory: %w", err)
	}

	type result struct {
		flow     flow
		err      error
		duration time.Duration
	}
	var results []result
	for i, f := range flows {
		if ctx.Err() != nil {
			break
		}
		fmt.Printf("\n=== %s (%d/%d)\n", f.name, i+1, len(flows))
		start := time.Now()
		outDir := filepath.Join(resultsDir, strings.TrimSuffix(strings.TrimPrefix(f.name, "flows/"), ".yaml"))
		err := runFlow(ctx, f, flowOptions{
			device:          *device,
			outDir:          outDir,
			reinstallDriver: i == 0,
		})
		results = append(results, result{f, err, time.Since(start)})
		if err != nil {
			fmt.Printf("--- FAIL %s: %v\n", f.name, err)
		}
	}

	fmt.Printf("\nResults (logs in %s):\n", resultsDir)
	var failed int
	var total time.Duration
	for _, r := range results {
		status := "PASS"
		if r.err != nil {
			status = "FAIL"
			failed++
		}
		total += r.duration
		fmt.Printf("  %s  %-48s %6.1fs\n", status, r.flow.name, r.duration.Seconds())
	}
	if skipped := len(flows) - len(results); skipped > 0 {
		fmt.Printf("  %d flows not run (interrupted)\n", skipped)
	}
	fmt.Printf("%d passed, %d failed, %.1fs in flows\n", len(results)-failed, failed, total.Seconds())

	if ctx.Err() != nil {
		return ctx.Err()
	}
	if failed > 0 {
		return errFlowsFailed
	}
	return nil
}

type devicePlatform string

const (
	platformAndroid devicePlatform = "android"
	platformIOS     devicePlatform = "ios"
)

// buildMode is a Flutter build mode. Its value is the name of the option that
// selects it in `flutter build`.
type buildMode string

const (
	buildModeDebug   buildMode = "debug"
	buildModeProfile buildMode = "profile"
)

// detectPlatform returns the platform of the device with the given ID. It fails
// if the device is not attached, or is not an Android emulator or an iOS
// simulator.
func detectPlatform(ctx context.Context, device string) (devicePlatform, error) {
	cmd := exec.CommandContext(
		ctx, "fvm", "flutter", "devices", "--device-connection", "attached", "--machine",
	)
	cmd.Dir = clientDir
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to list devices: %w", err)
	}
	var devices []struct {
		ID string `json:"id"`
		// Includes the CPU architecture on Android, such as android-arm64.
		TargetPlatform string `json:"targetPlatform"`
		// Also true for iOS simulators.
		Emulator bool `json:"emulator"`
	}
	if err := json.Unmarshal(out, &devices); err != nil {
		return "", fmt.Errorf("failed to parse the device list: %w", err)
	}

	for _, d := range devices {
		if d.ID != device {
			continue
		}
		switch {
		case d.Emulator && strings.HasPrefix(d.TargetPlatform, "android"):
			return platformAndroid, nil
		case d.Emulator && d.TargetPlatform == "ios":
			return platformIOS, nil
		}
		return "", fmt.Errorf(
			"device %q (%s) is not supported: use an Android emulator or an iOS simulator", device, d.TargetPlatform,
		)
	}
	return "", fmt.Errorf("device %q is not found", device)
}

// forwardedADBPorts are the ports an android device reaches the host's servers at.
var forwardedADBPorts = []string{apiServerPort, stubServerPort}

// forwardADBPorts makes localhost:<port> on an Android device reach the same port
// on the host, for each of forwardedPorts.
func forwardADBPorts(ctx context.Context, device string) error {
	for _, port := range forwardedADBPorts {
		out, err := exec.CommandContext(
			ctx, "adb", "-s", device, "reverse", "tcp:"+port, "tcp:"+port,
		).CombinedOutput()
		if err != nil {
			return fmt.Errorf("failed to forward port %s: %w: %s", port, err, out)
		}
	}
	return nil
}

// removeADBPortForwarding undoes forwardPorts. It takes no context, so that it
// also runs after an interruption.
func removeADBPortForwarding(device string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, port := range forwardedADBPorts {
		out, err := exec.CommandContext(
			ctx, "adb", "-s", device, "reverse", "--remove", "tcp:"+port,
		).CombinedOutput()
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to stop forwarding port %s: %v: %s\n", port, err, out)
		}
	}
}

// flow is a Maestro flow file and the starting state its header declares.
type flow struct {
	// The path relative to client/e2e, such as flows/auth/sign_out.yaml.
	name   string
	path   string
	seeder string
	state  startState
}

// startState is the state the app starts a flow in.
type startState string

const (
	// The app starts signed out.
	stateFresh startState = "fresh"
	// The app starts signed in as the test account.
	stateSignedIn startState = "signedIn"
)

// selectFlows returns the flows that patterns select, in path order, with
// their headers read and validated. Each pattern is a flow file, a directory,
// or a glob in which "**" matches any number of directories. Directories and
// globs leave out subflows: flows/common, which holds subflows that several
// flows share, and every subflows directory, which holds subflows of the flows
// next to it. Without patterns, every flow is selected.
//
// It fails, before anything is started, if a selected flow's header lacks
// SEEDER or STATE or names a value the runner doesn't know.
func selectFlows(patterns []string) ([]flow, error) {
	if len(patterns) == 0 {
		patterns = []string{filepath.Join(flowsDir, "**", "*.yaml")}
	}
	commonDir := filepath.Join(flowsDir, "common") + string(filepath.Separator)

	var paths []string
	for _, p := range patterns {
		p, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}
		var matches []string
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			matches = []string{p}
		} else {
			if err == nil {
				p = filepath.Join(p, "**", "*.yaml")
			}
			matches, err = glob(p)
			if err != nil {
				return nil, err
			}
			matches = slices.DeleteFunc(matches, func(m string) bool {
				return strings.HasPrefix(m, commonDir) ||
					slices.Contains(strings.Split(filepath.Dir(m), string(filepath.Separator)), "subflows")
			})
		}
		if len(matches) == 0 {
			return nil, fmt.Errorf("no flow matches %s", p)
		}
		paths = append(paths, matches...)
	}
	slices.Sort(paths)
	paths = slices.Compact(paths)

	var flows []flow
	var errs []error
	for _, p := range paths {
		name, err := filepath.Rel(e2eDir, p)
		if err != nil || strings.HasPrefix(name, "..") {
			name = p
		}
		f := flow{name: filepath.ToSlash(name), path: p}

		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		// The header is the first YAML document of the flow file.
		var header struct {
			Env map[string]string `yaml:"env"`
		}
		if err := yaml.NewDecoder(bytes.NewReader(data)).Decode(&header); err != nil {
			errs = append(errs, fmt.Errorf("%s: failed to read the header: %w", f.name, err))
			continue
		}
		f.seeder = header.Env["SEEDER"]
		f.state = startState(header.Env["STATE"])
		switch _, ok := seeders[f.seeder]; {
		case f.seeder == "":
			errs = append(errs, fmt.Errorf("%s: SEEDER is missing in the header", f.name))
		case !ok:
			errs = append(errs, fmt.Errorf("%s: unknown SEEDER %q", f.name, f.seeder))
		}
		switch f.state {
		case "":
			errs = append(errs, fmt.Errorf("%s: STATE is missing in the header", f.name))
		case stateFresh, stateSignedIn:
		default:
			errs = append(
				errs,
				fmt.Errorf("%s: unknown STATE %q (use %s or %s)", f.name, f.state, stateFresh, stateSignedIn),
			)
		}
		flows = append(flows, f)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return flows, nil
}

// glob returns the files that match pattern, an absolute path in which "**"
// matches any number of directories and other segments follow [path.Match].
func glob(pattern string) ([]string, error) {
	segments := strings.Split(filepath.ToSlash(pattern), "/")
	// Walk from the longest leading part without wildcards, or from the whole
	// pattern if it has none, so a path that does not exist matches nothing.
	root := filepath.ToSlash(pattern)
	for i, s := range segments {
		if strings.ContainsAny(s, `*?[\`) {
			root = "/" + path.Join(segments[:i]...)
			break
		}
	}

	var matchSegments func(pattern, name []string) bool
	matchSegments = func(pattern, name []string) bool {
		if len(pattern) == 0 {
			return len(name) == 0
		}
		if pattern[0] == "**" {
			for i := 0; i <= len(name); i++ {
				if matchSegments(pattern[1:], name[i:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 {
			return false
		}
		ok, _ := path.Match(pattern[0], name[0])
		return ok && matchSegments(pattern[1:], name[1:])
	}

	var matches []string
	err := filepath.WalkDir(filepath.FromSlash(root), func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || d.IsDir() {
			return err
		}
		if matchSegments(segments, strings.Split(filepath.ToSlash(p), "/")) {
			matches = append(matches, p)
		}
		return nil
	})
	return matches, err
}

// buildAndInstall writes client/.env.e2e.json, builds the e2e flavor of the app
// from e2e/main.dart, and installs it on the device.
func buildAndInstall(ctx context.Context, platform devicePlatform, device string, mode buildMode) error {
	env, err := json.MarshalIndent(map[string]string{"API_BASE_URL": "http://localhost:" + apiServerPort}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(clientDir, ".env.e2e.json"), append(env, '\n'), 0o644); err != nil {
		return fmt.Errorf("failed to write .env.e2e.json: %w", err)
	}

	runCmd := func(dir, name string, args ...string) error {
		fmt.Printf("$ %s %s\n", name, strings.Join(args, " "))
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = dir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}

	flutterArgs := []string{
		"--flavor", "e2e",
		"--dart-define-from-file=.env.e2e.json",
		"--" + string(mode),
		"-t", "e2e/main.dart",
	}
	switch platform {
	case platformAndroid:
		if err := runCmd(clientDir, "fvm", append([]string{"flutter", "build", "apk"}, flutterArgs...)...); err != nil {
			return fmt.Errorf("failed to build the app: %w", err)
		}
		apk := filepath.Join(clientDir, "build", "app", "outputs", "flutter-apk", "app-e2e-"+string(mode)+".apk")
		if err := runCmd(clientDir, "adb", "-s", device, "install", "-r", apk); err != nil {
			return fmt.Errorf("failed to install the app: %w", err)
		}
	case platformIOS:
		if err := runCmd(
			clientDir,
			"fvm",
			append([]string{"flutter", "build", "ios", "--simulator"}, flutterArgs...)...); err != nil {
			return fmt.Errorf("failed to build the app: %w", err)
		}
		app := filepath.Join(clientDir, "build", "ios", "iphonesimulator", "Runner.app")
		if err := runCmd(clientDir, "xcrun", "simctl", "install", device, app); err != nil {
			return fmt.Errorf("failed to install the app: %w", err)
		}
	}
	return nil
}

type flowOptions struct {
	device string
	// Where Maestro's output and the API server's log go.
	outDir string
	// Whether Maestro reinstalls its driver on the device. Only the first flow
	// does, so that a driver left over from another Maestro version is replaced.
	reinstallDriver bool
}

// runFlow runs one flow in a fresh session: it creates the test account, seeds
// the DB, starts an API server, and runs Maestro on the flow, passing the
// account's token if the flow starts signed in. Whatever happens, it stops the
// API server and clears the DB, the mailbox and the stub rules before
// returning.
func runFlow(ctx context.Context, f flow, opt flowOptions) error {
	if err := os.MkdirAll(opt.outDir, 0o755); err != nil {
		return err
	}
	apiLog, err := os.Create(filepath.Join(opt.outDir, "api.log"))
	if err != nil {
		return err
	}
	defer func() { _ = apiLog.Close() }()

	defer testenv.TearDown()
	uid, token, err := provisionTestAccount(ctx, testenv.DB())
	if err != nil {
		return fmt.Errorf("failed to create the test account: %w", err)
	}
	if err := seeders[f.seeder](ctx, testenv.DB(), uid); err != nil {
		return fmt.Errorf("failed to seed the DB with %s: %w", f.seeder, err)
	}

	srv := api.NewServer(
		testenv.DB(),
		stubServerAddr,
		&infra.DebugSMTPClient{
			From: "e2e-runner@paperdoll.test",
			Host: mailServerHost,
			Port: mailServerSMTPPort,
		},
	)
	logger := log.New(apiLog, "", log.Ltime|log.Lmicroseconds)
	srv.ErrorLog = logger
	handler := srv.Handler
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		handler.ServeHTTP(rec, r)
		logger.Printf("%s %s -> %d (%s)", r.Method, r.URL, rec.status, time.Since(start).Round(time.Millisecond))
	})
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("failed to start the API server: %w", err)
	}
	go func() {
		if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			logger.Printf("the API server exited abnormally: %v", err)
		}
	}()
	defer func() {
		sctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := srv.Shutdown(sctx); err != nil {
			fmt.Fprintf(os.Stderr, "failed to stop the API server: %v\n", err)
		}
	}()

	// The app starts signed in as the test account only if it gets the token.
	var authToken string
	if f.state == stateSignedIn {
		authToken = token.Encode()
	}

	maestroLog, err := os.Create(filepath.Join(opt.outDir, "maestro.log"))
	if err != nil {
		return err
	}
	defer func() { _ = maestroLog.Close() }()
	args := []string{
		"test",
		"--device", opt.device,
		"--no-ansi",
		"--test-output-dir", filepath.Join(opt.outDir, "maestro"),
		"-e", "E2E_AUTH_TOKEN=" + authToken,
	}
	if !opt.reinstallDriver {
		args = append(args, "--no-reinstall-driver")
	}
	args = append(args, f.path)
	cmd := exec.CommandContext(ctx, "maestro", args...)
	// The runner is tested with one Maestro version (see client/e2e/README.md),
	// so the update notice only adds noise to every flow's output.
	cmd.Env = append(os.Environ(),
		"MAESTRO_DISABLE_UPDATE_CHECK=true",
		// Installing the iOS driver on the first flow can take longer than
		// Maestro's default timeout.
		"MAESTRO_DRIVER_STARTUP_TIMEOUT=120000",
	)
	cmd.Stdout = io.MultiWriter(os.Stdout, maestroLog)
	cmd.Stderr = io.MultiWriter(os.Stderr, maestroLog)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("maestro: %w", err)
	}
	return nil
}

// statusRecorder remembers the status code a handler wrote, for the API log.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
