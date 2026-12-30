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
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/fujidaiti/paperdoll/server/db/migration"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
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
	// The connection string for Postgres.
	DSN string

	// The address of Mailpit's SMTP listener.
	SMTPHost, SMTPPort string

	// The base URL of Mailpit's UI and HTTP API.
	MailURL string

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
	var err error
	dbServer, err = postgres.Run(ctx,
		"postgres:18-alpine",
		postgres.WithSQLDriver("pgx"),
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPassword),
		withPortBindings(map[string]int{dbContainerPort: opt.DBPort}),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(5*time.Second),
		),
	)
	if err != nil {
		return fmt.Errorf("failed to launch the Postgres container (host port: %s): %w", describePort(opt.DBPort), err)
	}
	port, err := dbServer.MappedPort(ctx, dbContainerPort)
	if err != nil {
		return fmt.Errorf("failed to resolve the Postgres port: %w", err)
	}
	endpoints.DSN = dsn(port)

	if err := openDB(ctx); err != nil {
		return fmt.Errorf("failed to open the DB for migration: %w", err)
	}
	if err := migration.Run(ctx, db, "up", nil); err != nil {
		return fmt.Errorf("failed to migrate DB: %w", err)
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
// content type is inferred from fp's extension:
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

	var mime string
	switch ext := filepath.Ext(fp); ext {
	case ".html":
		mime = "text/html; charset=utf-8"
	case ".json":
		mime = "application/json"
	case ".xml":
		mime = "application/xml; charset=utf-8"
	default:
		panic(fmt.Sprintf("unsupported stub file extension: %q", ext))
	}

	data, err := os.ReadFile(fp)
	if err != nil {
		http.Error(w, fmt.Sprintf("request matched rule %q, but fixture not found in %q", key, fp), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", mime)
	if _, err := w.Write(data); err != nil {
		log.Printf("failed to write stub response for %q: %v", key, err)
	}
}
