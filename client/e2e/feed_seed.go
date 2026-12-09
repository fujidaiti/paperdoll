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
// subscription flow produces, including the fixture's entries.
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
	_, err := svc.Subscribe(ctx, uid, *must(url.Parse("http://feeds.bbci.co.uk/news/rss.xml")))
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

// seedFeedSuit_WebPage only provisions the test account and stubs a web page
// without a feed; the subscription and its selectors are made through the UI
// during the test. The page is a test page of the server's selector tests.
func seedFeedSuit_WebPage(ctx context.Context, db *sql.DB) error {
	if _, err := provisionTestAccount(ctx, db); err != nil {
		return err
	}
	testenv.StubHTTP(
		"blog.codinghorror.com",
		"/",
		"../../server/feature/feed/testdata/webpage/blog.codinghorror.com/source.html",
	)
	return nil
}
