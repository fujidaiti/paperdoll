package main

import (
	"context"
	"database/sql"
	"net/url"

	"github.com/fujidaiti/paperdoll/server/feature/feed"
	"github.com/fujidaiti/paperdoll/server/feature/scraper"
	"github.com/fujidaiti/paperdoll/server/itest/testenv"
)

var stubServerAddr = must(url.Parse("http://127.0.0.1:8081"))

// seedFeedSuit_BbcNews subscribes the test account to BBC News through the
// real [feed.Service.Subscribe] (fetching the fixture via the stub HTTP
// server, same as the API server does) rather than inserting feeds/
// feed_subscriptions rows directly, so the seeded state matches what a real
// subscription flow produces. Subscribing saves the fixture's entries without
// content, which only the background polling job fetches, so the content of
// one of them is then set directly.
func seedFeedSuit_BbcNews(ctx context.Context, db *sql.DB) error {
	if _, err := provisionTestAccount(ctx, db); err != nil {
		return err
	}

	var uid int
	if err := db.QueryRowContext(ctx, `
		SELECT id FROM users WHERE email = $1
	`, testAccountEmail).Scan(&uid); err != nil {
		return err
	}

	testenv.StubHTTP("feeds.bbci.co.uk", "/news/rss.xml", "./testdata/bbc_news_rss.xml")

	svc := feed.NewService(db, scraper.NewService(stubServerAddr))
	f, err := svc.Subscribe(ctx, uid, *must(url.Parse("http://feeds.bbci.co.uk/news/rss.xml")))
	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, `
		UPDATE feed_entries SET content = $1
		WHERE feed_id = $2 AND dedup_key = $3
	`, `<article><p>The US Department of Energy says the "peaceful" co-operation agreement `+
		`will give US firms great access to the Saudi nuclear energy programme.</p></article>`,
		f.ID,
		"https://www.bbc.co.uk/news/articles/cj03r59z73po#0",
	)
	return err
}

// seedFeedSuit_NasaCandidate only provisions the test account and stubs the
// NASA feed document; the actual subscribe happens through the live UI-driven
// search-and-subscribe flow during the test, via the session's own API
// server (wired to the same stub server as its outbound HTTP proxy).
func seedFeedSuit_NasaCandidate(ctx context.Context, db *sql.DB) error {
	if _, err := provisionTestAccount(ctx, db); err != nil {
		return err
	}
	testenv.StubHTTP("www.nasa.gov", "/news-release/feed/", "./testdata/nasa_news_release.xml")
	return nil
}
