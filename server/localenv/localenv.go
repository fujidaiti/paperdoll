// Package localenv runs the local infrastructure for daily development and for
// tests: a Postgres container, a Mailpit container and a stub HTTP server.
//
// Together they form an environment, which is owned by the process that launches
// it with [SetUp]. A process can own only one environment at a time. The
// containers are removed by [ShutDown], or by the testcontainers' reaper (Ryuk)
// if the process dies without calling it.
//
// Every service is published on 127.0.0.1 only.
package localenv

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fujidaiti/paperdoll/server/db/migration"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// The host address every service is published on.
const hostIP = "127.0.0.1"

// The credentials and the name of the database.
const (
	dbUser     = "app"
	dbPassword = "app"
	dbName     = "app"
)

// The ports the services listen on inside their containers.
const (
	dbContainerPort   = "5432/tcp"
	smtpContainerPort = "1025/tcp"
	mailContainerPort = "8025/tcp"
)

type LaunchOption struct {
	// The host ports of Postgres, Mailpit's SMTP listener, Mailpit's UI and
	// HTTP API, and the stub HTTP server. Zero picks a free port. [Endpoints]
	// returns the ports in use.
	DBPort, SMTPPort, MailPort, StubPort int

	// The name of a Docker volume that keeps the DB across launches. It is
	// created if it doesn't exist. If empty, the DB is gone with the container.
	//
	// The caller must make sure that no other container uses the volume,
	// because two Postgres servers on the same data would corrupt it.
	DBVolume string

	// Whether to delete DBVolume before launching.
	Fresh bool
}

// SetUp starts Postgres, Mailpit and the stub HTTP server, and migrates the
// database. It fails if a given port is already taken.
// Make sure to always call [ShutDown] even if this returns a non-nil error.
func SetUp(ctx context.Context, opt LaunchOption) error {
	if stubServer != nil || dbServer != nil || mailServer != nil {
		panic("do not call SetUp twice")
	}
	// The stub goes first because it is the quickest one to fail.
	if err := startStubServer(ctx, opt.StubPort); err != nil {
		return err
	}
	if err := startDBServer(ctx, opt); err != nil {
		return err
	}
	return startMailServer(ctx, opt)
}

// Snapshot takes a snapshot of the current state of the DB, which [TearDown]
// restores. Callers that use [TearDown] must call this once after [SetUp].
//
// It closes and reopens the connection pool, so a handle that [DB] returned
// earlier is no longer valid.
func Snapshot(ctx context.Context) error {
	// container.Snapshot requires all DB connections to be closed.
	if err := db.Close(); err != nil {
		return fmt.Errorf("failed to close DB before taking a snapshot: %w", err)
	}
	if err := dbServer.Snapshot(ctx); err != nil {
		return fmt.Errorf("failed to take a DB snapshot: %w", err)
	}
	if err := openDB(ctx); err != nil {
		return fmt.Errorf("failed to reopen the DB: %w", err)
	}
	hasSnapshot = true
	return nil
}

func ShutDown(ctx context.Context) error {
	var err1, err2, err3, err4 error
	if db != nil {
		err1 = db.Close()
		db = nil
	}
	if dbServer != nil {
		err2 = dbServer.Terminate(ctx)
		dbServer = nil
	}
	if mailServer != nil {
		err3 = mailServer.Terminate(ctx)
		mailServer = nil
	}
	if stubServer != nil {
		err4 = stubServer.Shutdown(ctx)
		stubServer = nil
	}
	hasSnapshot = false
	endpoints = EndpointSet{}
	return errors.Join(err1, err2, err3, err4)
}

// TearDown restores the snapshot of the DB, and clears the mailbox and the stub
// rules. It panics if [Snapshot] has not been called.
//
// TODO(#156): return an error if any
func TearDown() {
	if !hasSnapshot {
		panic("localenv.TearDown needs a DB snapshot to restore: call localenv.Snapshot after localenv.SetUp")
	}

	// container.Restore force-kills open connections to the db, so a later
	// test could be handed a dead pooled connection and fail. Close/reopen
	// the pool around it so every test starts with a known-good connection.
	if err := db.Close(); err != nil {
		log.Printf("Failed to close DB before restore: %v\n", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := dbServer.Restore(ctx); err != nil {
		log.Printf("Failed to restore DB snapshot: %v\n", err)
	}
	if err := openDB(ctx); err != nil {
		log.Printf("Failed to reopen DB after restore: %v\n", err)
	}

	if err := clearMailbox(ctx); err != nil {
		log.Printf("Failed to clear the mailbox: %v\n", err)
	}

	clearStubRules()
}

// EndpointSet holds the addresses of the services in an environment.
type EndpointSet struct {
	// The connection string for Postgres, and its port.
	DSN, DBPort string

	// The address of Mailpit's SMTP listener.
	SMTPHost, SMTPPort string

	// The base URL of Mailpit's UI and HTTP API, and its port.
	MailURL, MailPort string

	// The URL of the stub HTTP server. Use it as an HTTP proxy.
	StubURL *url.URL
}

var endpoints EndpointSet

// Endpoints returns the addresses of the running services. It is only valid
// between [SetUp] and [ShutDown].
func Endpoints() EndpointSet {
	return endpoints
}

var (
	dbServer *postgres.PostgresContainer

	// Whether dbServer has a snapshot to restore.
	hasSnapshot bool
)

func startDBServer(ctx context.Context, opt LaunchOption) error {
	opts := []testcontainers.ContainerCustomizer{
		postgres.WithSQLDriver("pgx"),
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPassword),
		withPortBindings(map[string]int{dbContainerPort: opt.DBPort}),
		// Wait for a connection rather than for a log message: how many times
		// Postgres logs that it is ready depends on whether the volume has data.
		testcontainers.WithWaitStrategy(
			wait.ForSQL(dbContainerPort, "pgx", func(_ string, port network.Port) string { return dsn(port) }).
				WithStartupTimeout(60 * time.Second),
		),
	}
	if opt.DBVolume != "" {
		if opt.Fresh {
			if err := removeVolume(ctx, opt.DBVolume); err != nil {
				return err
			}
		}
		opts = append(opts,
			// Don't use testcontainers.WithMounts here. It labels the volume as a
			// part of the session, so Ryuk would delete it with the containers.
			testcontainers.WithHostConfigModifier(func(hc *container.HostConfig) {
				hc.Binds = append(hc.Binds, opt.DBVolume+":/var/lib/postgresql")
			}),
			// The postgres module turns fsync off by default, which could corrupt
			// the volume if Docker or the machine stops abruptly.
			testcontainers.WithCmd("postgres"),
		)
	}

	var err error
	dbServer, err = postgres.Run(ctx, "postgres:18-alpine", opts...)
	if err != nil {
		return fmt.Errorf("failed to launch the Postgres container (host port: %s): %w", describePort(opt.DBPort), err)
	}
	port, err := dbServer.MappedPort(ctx, dbContainerPort)
	if err != nil {
		return fmt.Errorf("failed to resolve the Postgres port: %w", err)
	}
	endpoints.DSN = dsn(port)
	endpoints.DBPort = port.Port()

	if err := openDB(ctx); err != nil {
		return fmt.Errorf("failed to open the DB for migration: %w", err)
	}
	if err := migration.Run(ctx, db, "up", nil); err != nil {
		return fmt.Errorf("failed to migrate DB: %w", err)
	}
	return nil
}

// removeVolume deletes a Docker volume. It does nothing if the volume doesn't
// exist, and fails if a container uses it.
func removeVolume(ctx context.Context, name string) error {
	docker, err := testcontainers.NewDockerClientWithOpts(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to Docker: %w", err)
	}
	defer func() { _ = docker.Close() }()
	// Force only makes Docker ignore a volume that doesn't exist.
	if _, err := docker.VolumeRemove(ctx, name, client.VolumeRemoveOptions{Force: true}); err != nil {
		return fmt.Errorf("failed to delete the volume %s: %w", name, err)
	}
	return nil
}

func dsn(port network.Port) string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=disable",
		dbUser, dbPassword, net.JoinHostPort(hostIP, port.Port()), dbName,
	)
}

var mailServer *testcontainers.DockerContainer

func startMailServer(ctx context.Context, opt LaunchOption) error {
	var err error
	mailServer, err = testcontainers.Run(ctx, "axllent/mailpit:latest",
		testcontainers.WithExposedPorts(smtpContainerPort, mailContainerPort),
		withPortBindings(map[string]int{
			smtpContainerPort: opt.SMTPPort,
			mailContainerPort: opt.MailPort,
		}),
		testcontainers.WithWaitStrategy(
			wait.ForHTTP("/readyz").WithPort(mailContainerPort).WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return fmt.Errorf(
			"failed to launch the Mailpit container (host ports: %s for SMTP, %s for the UI): %w",
			describePort(opt.SMTPPort), describePort(opt.MailPort), err,
		)
	}

	smtpPort, err := mailServer.MappedPort(ctx, smtpContainerPort)
	if err != nil {
		return fmt.Errorf("failed to resolve the SMTP port: %w", err)
	}
	mailPort, err := mailServer.MappedPort(ctx, mailContainerPort)
	if err != nil {
		return fmt.Errorf("failed to resolve the Mailpit UI port: %w", err)
	}
	endpoints.SMTPHost = hostIP
	endpoints.SMTPPort = smtpPort.Port()
	endpoints.MailURL = "http://" + net.JoinHostPort(hostIP, mailPort.Port())
	endpoints.MailPort = mailPort.Port()
	return nil
}

// clearMailbox deletes every email the mail server has stored.
func clearMailbox(ctx context.Context) error {
	// A DELETE with no message IDs in the body deletes them all.
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoints.MailURL+"/api/v1/messages", nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("unexpected status %d: %s", res.StatusCode, body)
	}
	return nil
}

// withPortBindings publishes container ports on the given host ports of
// [hostIP]. Docker picks a free port for a host port of zero.
func withPortBindings(hostPorts map[string]int) testcontainers.CustomizeRequestOption {
	return testcontainers.WithHostConfigModifier(func(hc *container.HostConfig) {
		hc.PortBindings = network.PortMap{}
		for containerPort, hostPort := range hostPorts {
			hc.PortBindings[network.MustParsePort(containerPort)] = []network.PortBinding{
				{HostIP: netip.MustParseAddr(hostIP), HostPort: strconv.Itoa(hostPort)},
			}
		}
	})
}

// describePort formats a host port in [LaunchOption] for error messages.
func describePort(port int) string {
	if port == 0 {
		return "automatic"
	}
	return strconv.Itoa(port)
}

var db *sql.DB

// DB returns the database handle. It is only valid between [SetUp] and
// [ShutDown], and until the next call of [Snapshot] or [TearDown].
func DB() *sql.DB {
	return db
}

// openDB modifies the global db variable. Errors should be handled on the call site.
func openDB(ctx context.Context) error {
	var err error
	if db, err = sql.Open("pgx", endpoints.DSN); err != nil {
		return fmt.Errorf("failed to connect to %s: %w", endpoints.DSN, err)
	}
	if err = db.PingContext(ctx); err != nil {
		return fmt.Errorf("failed to ping: %w", err)
	}
	return nil
}

var stubServer *http.Server

func startStubServer(ctx context.Context, port int) error {
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", net.JoinHostPort(hostIP, strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("failed to open a socket for the stub HTTP server: %w", err)
	}
	endpoints.StubURL = &url.URL{Scheme: "http", Host: ln.Addr().String()}

	srv := &http.Server{
		Handler: http.HandlerFunc(handleHTTPRequest),
		// Slowloris attack prevention
		ReadHeaderTimeout: 5 * time.Second,
	}
	stubServer = srv
	go func() {
		if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			panic(fmt.Sprintf("stub HTTP server exited abnormally: %v", err))
		}
	}()
	return nil
}

var (
	// Maps a host and a path, such as "www.news.com/path/to/file", to the path
	// of the file that the stub server replies with.
	stubRules = map[string]string{}

	// Guards stubRules, which the stub server reads while tests edit it.
	stubRulesMu sync.RWMutex
)

// StubHTTP registers a rule so the stub server (which the API server uses as
// its outbound HTTP proxy) replies with the file at fp for requests to
// host+path, replacing the existing rule for them if any. The host includes the
// port if the URL has one. The query string of a request is ignored. The
// content type is inferred from fp's extension, or from the file's content if
// the extension is not .html, .json or .xml:
//
//	localenv.StubHTTP("en.wikipedia.org", "/w/api.php", "./testdata/wikipedia_feed.xml")
//
// The stub only handles plain HTTP; it can't tunnel HTTPS, so stubbed requests
// must be made over http://.
func StubHTTP(host, path, fp string) {
	stubRulesMu.Lock()
	defer stubRulesMu.Unlock()
	stubRules[host+path] = fp
}

// Mount registers a rule for every file under root, as [StubHTTP] does. The
// first directory in root is the host, and the rest is the path. For example,
// the file root/www.news.com/path/to/file answers
// http://www.news.com/path/to/file.
//
// A file named index.html also answers the path of its directory, which ends
// with a slash: root/www.news.com/index.html answers http://www.news.com/ too.
//
// Existing rules for other URLs are kept. Files added to root later need
// another call.
func Mount(root string) error {
	return filepath.WalkDir(root, func(fp string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("failed to mount %s: %w", root, err)
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, fp)
		if err != nil {
			return fmt.Errorf("failed to mount %s: %w", root, err)
		}
		host, path, ok := strings.Cut(filepath.ToSlash(rel), "/")
		if !ok {
			// The file is directly in root, so it belongs to no host.
			return nil
		}
		StubHTTP(host, "/"+path, fp)
		if d.Name() == "index.html" {
			StubHTTP(host, "/"+strings.TrimSuffix(path, "index.html"), fp)
		}
		return nil
	})
}

func clearStubRules() {
	stubRulesMu.Lock()
	defer stubRulesMu.Unlock()
	clear(stubRules)
}

func handleHTTPRequest(w http.ResponseWriter, r *http.Request) {
	key := r.Host + r.URL.Path
	stubRulesMu.RLock()
	fp, ok := stubRules[key]
	stubRulesMu.RUnlock()
	if !ok {
		http.Error(w, fmt.Sprintf("no stub rule found for %q", key), http.StatusNotFound)
		return
	}

	data, err := os.ReadFile(fp)
	if err != nil {
		http.Error(w, fmt.Sprintf("request matched rule %q, but fixture not found in %q", key, fp), http.StatusNotFound)
		return
	}

	var mime string
	switch filepath.Ext(fp) {
	case ".html":
		mime = "text/html; charset=utf-8"
	case ".json":
		mime = "application/json"
	case ".xml":
		mime = "application/xml; charset=utf-8"
	default:
		mime = http.DetectContentType(data)
	}

	w.Header().Set("Content-Type", mime)
	if _, err := w.Write(data); err != nil {
		log.Printf("failed to write stub response for %q: %v", key, err)
	}
}
