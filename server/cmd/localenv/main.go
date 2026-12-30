package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/fujidaiti/paperdoll/server/localenv"
	"github.com/moby/moby/client"
	"github.com/testcontainers/testcontainers-go"
)

// The pages the stub HTTP server serves, relative to the repository root.
const pagesDir = "server/cmd/localenv/testdata/www"

// Runs the local infrastructure for daily development (see [localenv]) until it
// is interrupted. The DB is kept in a Docker volume, one for each worktree.
//
// Usage, from anywhere in the repository:
//
//	go run ./server/cmd/localenv [--fresh]
//	    [--db-port N] [--smtp-port N] [--mail-port N] [--stub-port N]
func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "localenv:", err)
		os.Exit(1)
	}
}

func run(args []string) (err error) {
	var opt localenv.LaunchOption
	fset := flag.NewFlagSet("localenv", flag.ContinueOnError)
	fset.BoolVar(&opt.Fresh, "fresh", false, "delete this worktree's DB before launching")
	fset.IntVar(&opt.DBPort, "db-port", 0, "host port of Postgres (default: a free port)")
	fset.IntVar(&opt.SMTPPort, "smtp-port", 0, "host port of Mailpit's SMTP listener (default: a free port)")
	fset.IntVar(&opt.MailPort, "mail-port", 0, "host port of Mailpit's UI and HTTP API (default: a free port)")
	fset.IntVar(&opt.StubPort, "stub-port", 0, "host port of the stub HTTP server (default: a free port)")
	if err := fset.Parse(args); err != nil {
		return err
	}
	if fset.NArg() > 0 {
		return fmt.Errorf("unexpected argument: %s", fset.Arg(0))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	root, err := worktreeRoot(ctx)
	if err != nil {
		return err
	}
	opt.DBVolume = volumeName(root)
	if err := checkVolumeUnused(ctx, opt.DBVolume); err != nil {
		return err
	}

	defer func() {
		// From here on, another signal kills the process immediately.
		stop()
		fmt.Println("localenv: shutting down...")
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		err = errors.Join(err, localenv.ShutDown(ctx))
	}()
	if err := localenv.SetUp(ctx, opt); err != nil {
		return err
	}
	pages := filepath.Join(root, filepath.FromSlash(pagesDir))
	if err := localenv.Mount(pages); err != nil {
		return err
	}
	pageCount, err := countFiles(pages)
	if err != nil {
		return err
	}

	env := localenv.Endpoints()
	fmt.Printf("localenv: ready (worktree %s, volume %s)\n", filepath.Base(root), opt.DBVolume)
	// The names are those of the variables in server/.env, so that the lines can
	// be copied there.
	fmt.Printf("  DB_DSN=%s\n", env.DSN)
	fmt.Printf("  APP_SMTP_HOST=%s\n", env.SMTPHost)
	fmt.Printf("  APP_SMTP_PORT=%s\n", env.SMTPPort)
	fmt.Printf("  APP_HTTP_PROXY=%s\n", env.StubURL)
	fmt.Printf("  Mailpit UI: %s\n", env.MailURL)
	fmt.Printf("  Stub pages: %s (%d files)\n", pagesDir, pageCount)
	fmt.Println("Press Ctrl-C to stop.")

	<-ctx.Done()
	return nil
}

// worktreeRoot returns the absolute path of the git worktree that contains the
// working directory.
func worktreeRoot(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to find the root of the worktree: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// volumeName returns the name of the Docker volume that holds the DB of the
// worktree at root. It contains a hash of the path, so that worktrees whose
// directories have the same name don't share a volume.
func volumeName(root string) string {
	name := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			return r
		}
		return -1
	}, strings.ToLower(filepath.Base(root)))
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(root)))
	return fmt.Sprintf("paperdoll-%s-%s-pg", name, hash[:4])
}

// checkVolumeUnused returns an error if any container uses the volume. Two
// Postgres servers on the same data would corrupt it.
func checkVolumeUnused(ctx context.Context, volume string) error {
	docker, err := testcontainers.NewDockerClientWithOpts(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to Docker: %w", err)
	}
	defer func() { _ = docker.Close() }()
	res, err := docker.ContainerList(ctx, client.ContainerListOptions{
		All:     true,
		Filters: client.Filters{}.Add("volume", volume),
	})
	if err != nil {
		return fmt.Errorf("failed to list the containers that use the volume %s: %w", volume, err)
	}
	if len(res.Items) > 0 {
		return fmt.Errorf(
			"container %s already uses the volume %s: only one localenv can run in a worktree at a time "+
				"(if the previous one crashed, its containers are removed automatically within about 10 seconds)",
			res.Items[0].ID[:12], volume,
		)
	}
	return nil
}

// countFiles returns the number of files under root, at any depth.
func countFiles(root string) (int, error) {
	var n int
	err := filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
		}
		return err
	})
	return n, err
}
