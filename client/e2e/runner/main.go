package main

import (
	"bytes"
	"cmp"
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
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/fujidaiti/paperdoll/server/api"
	"github.com/fujidaiti/paperdoll/server/infra"
	"github.com/fujidaiti/paperdoll/server/itest/testenv"
	"github.com/gobwas/glob"
	"go.yaml.in/yaml/v3"
)

// The E2E runner. It owns the test environment (a test DB, a mail server and
// a stub HTTP server, see [testenv]), builds and installs the app, and runs
// each Maestro flow in its own session:
//
//  1. creates the test account, seeds the DB with the flow's seeder, and
//     starts a fresh API server;
//  2. runs `maestro test` on the flow, passing the test account's token as
//     E2E_AUTH_TOKEN if the flow's state is signedIn;
//  3. stops the API server and clears the DB, the mailbox and the stub rules.
//
// Flows never call the runner. They read emails straight from the mail
// server's HTTP API, which testenv binds to a fixed port (mailServerAPIPort).
//
// Usage, from client/e2e:
//
//	go run ./runner --device <id> [--profile] [--reuse-app] [<flow paths or globs>]
//
// Examples:
//
//	# Run every flow on an Android emulator.
//	go run ./runner --device emulator-5554
//
//	# Run one flow, with the app built in profile mode.
//	go run ./runner --device emulator-5554 --profile flows/auth/sign_out.yaml
//
//	# Run one flow with the app that an earlier run built.
//	go run ./runner --device emulator-5554 --reuse-app flows/auth/sign_out.yaml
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
	reuseApp := fset.Bool(
		"reuse-app",
		false,
		"install the app that an earlier run built, without checking that it is up to date",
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
		defer stopAndroidPortForwarding(*device)
		if err := startAndroidPortForwarding(ctx, *device); err != nil {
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

	if err := buildAndInstall(ctx, platform, *device, mode, *reuseApp); err != nil {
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
		fmt.Printf("\n=== %s (%d/%d) %s\n", f.name, i+1, len(flows), f.relPath)
		start := time.Now()
		outDir := filepath.Join(resultsDir, f.relPath)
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
		fmt.Printf("  %s  %-44s %6.1fs  %s\n", status, r.flow.name, r.duration.Seconds(), r.flow.relPath)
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

// Ports of an Android device that are forwarded to the same ports of the host,
// so that the app can reaches servers running on the host machiene.
var forwardedAndroidPorts = []string{apiServerPort, stubServerPort}

func startAndroidPortForwarding(ctx context.Context, device string) error {
	for _, port := range forwardedAndroidPorts {
		out, err := exec.CommandContext(
			ctx, "adb", "-s", device, "reverse", "tcp:"+port, "tcp:"+port,
		).CombinedOutput()
		if err != nil {
			return fmt.Errorf("failed to forward port %s: %w: %s", port, err, out)
		}
	}
	return nil
}

func stopAndroidPortForwarding(device string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, port := range forwardedAndroidPorts {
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
	// The header's name field, or relPath if the header has none.
	name string
	path string
	// The path relative to client/e2e, such as flows/auth/sign_out.yaml.
	relPath string
	seeder  string
	state   startState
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
// their headers read and validated. Without patterns, every flow is selected.
// Each pattern is a flow file, a directory, or a glob, relative to the working
// directory:
//
//	flows/auth/sign_out.yaml     one flow
//	flows/reading_list           every flow in the directory, at any depth
//	flows/auth/sign_*.yaml       "*" matches any characters except "/"
//	flows/**/read_*.yaml         "**" matches any characters, including "/"
//	flows/{auth,feed}/*.yaml     either of the alternatives
//
// Directories and globs leave out subflows, which are the files whose header
// has the property "subflow: true".
//
// It fails, before anything is started, if a pattern names a subflow file, or
// if a selected flow's header lacks the seeder or state property or names a
// value the runner doesn't know.
func selectFlows(patterns []string) ([]flow, error) {
	if len(patterns) == 0 {
		patterns = []string{flowsDir}
	}

	// Every flow file, including subflows.
	var candidates []string
	err := filepath.WalkDir(flowsDir, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case !d.IsDir() && filepath.Ext(p) == ".yaml":
			candidates = append(candidates, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	var paths []string
	for _, p := range patterns {
		p, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}
		var matches []string
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			// A file selects itself.
			matches = []string{p}
		} else {
			// A directory or a glob selects the candidates that it matches.
			if err == nil {
				// The path exists, so it is a directory: match everything in it.
				p = glob.QuoteMeta(p) + "/**"
			}
			g, err := glob.Compile(p, '/')
			if err != nil {
				return nil, fmt.Errorf("invalid pattern %s: %w", p, err)
			}
			for _, c := range candidates {
				if !g.Match(c) {
					continue
				}
				header, err := readFlowHeader(c)
				if err != nil {
					return nil, err
				}
				if !header.Properties.Subflow {
					matches = append(matches, c)
				}
			}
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
		relPath, err := filepath.Rel(e2eDir, p)
		if err != nil || strings.HasPrefix(relPath, "..") {
			relPath = p
		}
		f := flow{path: p, relPath: filepath.ToSlash(relPath)}

		header, err := readFlowHeader(p)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if header.Properties.Subflow {
			errs = append(errs, fmt.Errorf("%s: a subflow can't be run on its own", f.relPath))
			continue
		}
		f.name = cmp.Or(header.Name, f.relPath)
		f.seeder = header.Properties.Seeder
		f.state = header.Properties.State
		switch _, ok := seeders[f.seeder]; {
		case f.seeder == "":
			errs = append(errs, fmt.Errorf("%s: the seeder property is missing in the header", f.relPath))
		case !ok:
			errs = append(errs, fmt.Errorf("%s: unknown seeder %q", f.relPath, f.seeder))
		}
		switch f.state {
		case "":
			errs = append(errs, fmt.Errorf("%s: the state property is missing in the header", f.relPath))
		case stateFresh, stateSignedIn:
		default:
			errs = append(
				errs,
				fmt.Errorf("%s: unknown state %q (use %s or %s)", f.relPath, f.state, stateFresh, stateSignedIn),
			)
		}
		flows = append(flows, f)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return flows, nil
}

// flowHeader is the part of a flow file's header that the runner uses.
type flowHeader struct {
	Name       string `yaml:"name"`
	Properties struct {
		Seeder string     `yaml:"seeder"`
		State  startState `yaml:"state"`
		// Whether the file is a subflow, which only other flows run.
		Subflow bool `yaml:"subflow"`
	} `yaml:"properties"`
}

// readFlowHeader reads the header of the flow file at path, which is the first
// YAML document of the file.
func readFlowHeader(path string) (flowHeader, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return flowHeader{}, err
	}
	var header flowHeader
	if err := yaml.NewDecoder(bytes.NewReader(data)).Decode(&header); err != nil {
		return flowHeader{}, fmt.Errorf("%s: failed to read the header: %w", path, err)
	}
	return header, nil
}

// buildAndInstall builds the e2e flavor of the app and installs it on the device.
// If reuseApp is true, it skips the build and installs the app that an earlier
// run built. It doesn't check that the app matches the current code.
func buildAndInstall(
	ctx context.Context, platform devicePlatform, device string, mode buildMode, reuseApp bool,
) error {
	runCmd := func(name string, args ...string) error {
		fmt.Printf("$ %s %s\n", name, strings.Join(args, " "))
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = clientDir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}

	// Where the build puts the app.
	var app string
	var buildArgs, installCmd []string
	switch platform {
	case platformAndroid:
		app = filepath.Join(clientDir, "build", "app", "outputs", "flutter-apk", "app-e2e-"+string(mode)+".apk")
		buildArgs = []string{"flutter", "build", "apk"}
		installCmd = []string{"adb", "-s", device, "install", "-r", app}
	case platformIOS:
		// Flutter also copies the app to build/ios/iphonesimulator, but builds of the
		// other flavors overwrite that copy.
		app = filepath.Join(clientDir, "build", "ios", "Debug-e2e-iphonesimulator", "Runner.app")
		buildArgs = []string{"flutter", "build", "ios", "--simulator"}
		installCmd = []string{"xcrun", "simctl", "install", device, app}
	}

	if reuseApp {
		if _, err := os.Stat(app); err != nil {
			return fmt.Errorf("no app to reuse, run without --reuse-app to build it: %w", err)
		}
		fmt.Printf("Reusing %s\n", app)
	} else {
		env, err := json.MarshalIndent(map[string]string{"API_BASE_URL": "http://localhost:" + apiServerPort}, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(clientDir, ".env.e2e.json"), append(env, '\n'), 0o644); err != nil {
			return fmt.Errorf("failed to write .env.e2e.json: %w", err)
		}
		buildArgs = append(
			buildArgs,
			"--flavor", "e2e",
			"--dart-define-from-file=.env.e2e.json",
			"--"+string(mode),
			"-t", "e2e/main.dart",
		)
		if err := runCmd("fvm", buildArgs...); err != nil {
			return fmt.Errorf("failed to build the app: %w", err)
		}
	}

	if err := runCmd(installCmd[0], installCmd[1:]...); err != nil {
		return fmt.Errorf("failed to install the app: %w", err)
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
	// On interruption, let Maestro exit by itself, so that it stops its driver on
	// the device. If it is killed instead, the driver keeps running, and the next
	// run fails because it connects to that driver.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 15 * time.Second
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
