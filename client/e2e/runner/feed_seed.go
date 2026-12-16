package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/fujidaiti/paperdoll/server/feature/feed"
	"github.com/fujidaiti/paperdoll/server/feature/scraper"
)

var stubServerAddr = must(url.Parse("http://127.0.0.1:8081"))

// seedFeedSuit_BbcNews subscribes the test account to BBC News through the
// real [feed.Service.Subscribe] (fetching the fixture via the stub HTTP
// server, same as the API server does) rather than inserting feeds/
// feed_subscriptions rows directly, so the seeded state matches what a real
// subscription flow produces, including the fixture's entries.
//
// The entry the flows open also gets its content, as the polling job would
// store it after scraping the article. Without content, the reader shows the
// live article page in a WebView, which depends on the internet and can open
// a browser tab over the app when the page navigates by itself.
func seedFeedSuit_BbcNews(ctx context.Context, db *sql.DB, _ string) error {
	if _, err := provisionTestAccount(ctx, db); err != nil {
		return err
	}

	var uid int
	if err := db.QueryRowContext(ctx, `
		SELECT id FROM users WHERE email = $1
	`, testAccountEmail).Scan(&uid); err != nil {
		return err
	}

	stubHTTP("feeds.bbci.co.uk", "/news/rss.xml", "testdata/bbc_news_rss.xml")

	svc := feed.NewService(db, scraper.NewService(stubServerAddr))
	if _, err := svc.Subscribe(ctx, uid, *must(url.Parse("http://feeds.bbci.co.uk/news/rss.xml"))); err != nil {
		return err
	}

	content, err := os.ReadFile(filepath.Join(runnerDir, "testdata/bbc_nuclear_deal_content.html"))
	if err != nil {
		return err
	}
	res, err := db.ExecContext(ctx, `
		UPDATE feed_entries SET content = $1, snapshot_at = $2 WHERE title = $3
	`, string(content), time.Now(), "US signs landmark nuclear deal with Saudi Arabia")
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("expected to add content to 1 entry, got %d", n)
	}
	return nil
}

// seedFeedSuit_NasaCandidate only provisions the test account and stubs the
// NASA feed document; the actual subscribe happens through the live UI-driven
// search-and-subscribe flow during the test, via the session's own API
// server (wired to the same stub server as its outbound HTTP proxy).
func seedFeedSuit_NasaCandidate(ctx context.Context, db *sql.DB, _ string) error {
	if _, err := provisionTestAccount(ctx, db); err != nil {
		return err
	}
	stubHTTP("www.nasa.gov", "/news-release/feed/", "testdata/nasa_news_release.xml")
	return nil
}
