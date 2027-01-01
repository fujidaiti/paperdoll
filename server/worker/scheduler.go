package worker

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/fujidaiti/paperdoll/server/cfg"
	"github.com/fujidaiti/paperdoll/server/feature/feed"
	"github.com/fujidaiti/paperdoll/server/feature/newspaper"
	"github.com/fujidaiti/paperdoll/server/feature/scraper"
	"github.com/go-co-op/gocron/v2"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// StartScheduler runs the periodic jobs until ctx is cancelled. It then waits
// for the running jobs to finish, and cancels those that exceed the time limit.
func StartScheduler(ctx context.Context) {
	// The time limit for running jobs to finish.
	//
	// It must be longer than the longest job, which is [newspaper.Job] with 1
	// minute of timeout and 10 seconds of cleanup. Together with the 12 seconds
	// that gocron can take to shut down first (a stop timeout of 10 seconds plus 2
	// seconds, by default), it must also be shorter than the 90 seconds that
	// systemd waits by default before it kills the process.
	const shutdownTimeout = 75 * time.Second

	dsn := os.Getenv("DB_DSN")
	if len(dsn) == 0 {
		panic("DB_DSN is required.")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		panic(err)
	}
	defer func() {
		fmt.Println("Closing DB...")
		if err := db.Close(); err != nil {
			fmt.Println(err)
		}
	}()
	if err := db.Ping(); err != nil {
		panic(err)
	}

	config, err := cfg.Read()
	if err != nil {
		panic(err)
	}

	scraperSvc := scraper.NewService(config.HTTPProxy)

	p := &pool{}
	p.start(16)
	defer func() {
		fmt.Println("Shutting down workers...")
		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := p.shutdown(ctx); err != nil {
			fmt.Println("Graceful shutdown failed:")
			fmt.Println(err)
		}
	}()

	scheduler, err := gocron.NewScheduler()
	if err != nil {
		panic(err)
	}
	defer func() {
		fmt.Println("Shutting down scheduler...")
		if err := scheduler.Shutdown(); err != nil {
			fmt.Println(err)
		}
	}()
	_, err = scheduler.NewJob(
		gocron.DurationJob(time.Hour),
		gocron.NewTask(func() {
			fmt.Println("--------------------------")
			fmt.Println("Rfreshing feeds...")
			jobs, err := feed.CollectJobs(ctx, db, scraperSvc, time.Now())
			if err != nil {
				fmt.Println(err)
				return
			}
			if len(jobs) == 0 {
				fmt.Println("No polling is scheduled.")
				return
			}
			for _, job := range jobs {
				err := p.push(ctx, &job)
				if err != nil {
					fmt.Println(err)
					return
				}
			}
		}),
	)
	if err != nil {
		panic(err)
	}

	_, err = scheduler.NewJob(
		gocron.DurationJob(5*time.Minute),
		gocron.NewTask(func() {
			jobs, err := newspaper.CollectJobs(ctx, db, time.Now())
			if err != nil {
				fmt.Println(err)
			}
			for _, job := range jobs {
				err := p.push(ctx, &job)
				if err != nil {
					fmt.Println(err)
					return
				}
			}
		}),
	)
	if err != nil {
		panic(err)
	}
	scheduler.Start()
	<-ctx.Done()
}
