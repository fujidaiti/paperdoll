//go:build integration

package itest

import (
	"database/sql"
	"net/url"
	"testing"

	"github.com/fujidaiti/paperdoll/server/feature/feed"
	"github.com/fujidaiti/paperdoll/server/feature/scraper"
	"github.com/fujidaiti/paperdoll/server/feature/user"
	"github.com/fujidaiti/paperdoll/server/itest/testenv"
	"github.com/google/go-cmp/cmp"
)

type feedSubscriptionRecord struct {
	FeedID int
	UserID user.UserID
}

type feedRecord struct {
	ID          int
	URL         string
	SiteURL     sql.NullString
	IconURL     sql.NullString
	Title       string
	Description sql.NullString
}

// feedValue is a cmp-friendly view of a [feed.Feed]'s attributes where every
// URL and the optional description are flattened to strings ("" for nil).
//
// TODO(#115): add a custom comparable URL type and use it throughout the codebase
type feedValue struct {
	URL          string
	SiteURL      string
	IconURL      string
	Title        string
	Description  string
	Unstructured bool
}

func newFeedValue(f feed.Feed) feedValue {
	urlString := func(u *url.URL) string {
		if u == nil {
			return ""
		}
		return u.String()
	}
	v := feedValue{
		URL:          f.URL.String(),
		SiteURL:      urlString(f.SiteURL),
		IconURL:      urlString(f.IconURL),
		Title:        f.Title,
		Unstructured: f.Unstructured,
	}
	if f.Description != nil {
		v.Description = *f.Description
	}
	return v
}

// nullString maps "" to a NULL, mirroring how [feed.Service.Subscribe] stores
// a nil pointer.
func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func TestFeed_Subscribe(t *testing.T) {
	t.Cleanup(testenv.TearDown)

	tests := []struct {
		name, host, path, fixture, feedURL string
		want                               feed.Feed
	}{
		{
			name:    "wikipedia recent changes",
			host:    "en.wikipedia.org",
			path:    "/w/api.php",
			fixture: "./testdata/feed/wikipedia_recent_changes.xml",
			feedURL: "http://en.wikipedia.org/w/api.php?limit=50&action=feedrecentchanges&feedformat=rss",
			want: feed.Feed{FeedAttrs: feed.FeedAttrs{
				URL:         *must(url.Parse("http://en.wikipedia.org/w/api.php?limit=50&action=feedrecentchanges&feedformat=rss")),
				SiteURL:     must(url.Parse("https://en.wikipedia.org/wiki/Special:RecentChanges")),
				IconURL:     nil, // no <image> in the feed
				Title:       "Wikipedia  - Recent changes [en]",
				Description: new("Track the most recent changes to the wiki in this feed."),
			}},
		},
		{
			name:    "nasa news releases",
			host:    "www.nasa.gov",
			path:    "/news-release/feed/",
			fixture: "./testdata/feed/nasa_news_release.xml",
			feedURL: "http://www.nasa.gov/news-release/feed/",
			want: feed.Feed{FeedAttrs: feed.FeedAttrs{
				URL:         *must(url.Parse("http://www.nasa.gov/news-release/feed/")),
				SiteURL:     must(url.Parse("https://www.nasa.gov")),
				IconURL:     nil, // no <image> in the feed
				Title:       "NASA",
				Description: new("Official National Aeronautics and Space Administration Website"),
			}},
		},
		{
			name:    "stackoverflow recent questions",
			host:    "stackoverflow.com",
			path:    "/feeds",
			fixture: "./testdata/feed/stackoverflow_feeds.xml",
			feedURL: "http://stackoverflow.com/feeds",
			want: feed.Feed{FeedAttrs: feed.FeedAttrs{
				URL:         *must(url.Parse("http://stackoverflow.com/feeds")),
				SiteURL:     must(url.Parse("https://stackoverflow.com/questions")),
				IconURL:     nil, // no <icon>/<logo> in the feed
				Title:       "Recent Questions - Stack Overflow",
				Description: new("most recent 30 from stackoverflow.com"),
			}},
		},
		{
			name:    "bbc news front page",
			host:    "feeds.bbci.co.uk",
			path:    "/news/rss.xml",
			fixture: "./testdata/feed/bbc_news_rss.xml",
			feedURL: "http://feeds.bbci.co.uk/news/rss.xml",
			want: feed.Feed{FeedAttrs: feed.FeedAttrs{
				URL:         *must(url.Parse("http://feeds.bbci.co.uk/news/rss.xml")),
				SiteURL:     must(url.Parse("https://www.bbc.co.uk/news")),
				IconURL:     must(url.Parse("https://news.bbcimg.co.uk/nol/shared/img/bbc_news_120x60.gif")),
				Title:       "BBC News",
				Description: new("BBC News - News Front Page"),
			}},
		},
	}

	// Seed a user
	uid := provisionDefaultTestAccount(t, mustTimeUTC("2026-07-01 13:30:00"))

	for _, tt := range tests {
		testenv.StubHTTP(tt.host, tt.path, tt.fixture)
		t.Run(tt.name, func(t *testing.T) {
			feedURL := must(url.Parse(tt.feedURL))
			s := feed.NewService(testenv.DB(), scraper.NewService(stubServerAddr))
			fd, err := s.Subscribe(t.Context(), uid, *feedURL)
			if err != nil {
				t.Fatalf("got %q, want a nil error", err)
			}

			if fd.ID == 0 {
				t.Errorf("feed ID must be assigned, got %d", fd.ID)
			}
			wantFeed := newFeedValue(tt.want)
			if d := cmp.Diff(wantFeed, newFeedValue(fd)); d != "" {
				t.Errorf("returned feed mismatch:\n%s", d)
			}

			var got feedRecord
			scanRowOrFatal(t, `
				SELECT id, url, site_url, icon_url, title, description FROM feeds WHERE url = $1
			`, []any{feedURL.String()}, &got.ID, &got.URL, &got.SiteURL, &got.IconURL, &got.Title, &got.Description)
			want := feedRecord{
				ID:          fd.ID,
				URL:         wantFeed.URL,
				SiteURL:     nullString(wantFeed.SiteURL),
				IconURL:     nullString(wantFeed.IconURL),
				Title:       wantFeed.Title,
				Description: nullString(wantFeed.Description),
			}
			if d := cmp.Diff(got, want); d != "" {
				t.Errorf("stored feed record mismatch:\n%s", d)
			}

			var got2 feedSubscriptionRecord
			scanRowOrFatal(t, `
				SELECT feed_id, user_id
				FROM feed_subscriptions ORDER BY created_at DESC LIMIT 1
			`, []any{}, &got2.FeedID, &got2.UserID)
			want2 := feedSubscriptionRecord{
				FeedID: fd.ID,
				UserID: uid,
			}
			if d := cmp.Diff(got2, want2); d != "" {
				t.Errorf("stored subscription record mismatch:\n%s", d)
			}
		})
	}
}

// Subscribing to a feed that is new to the server stores its current items as
// entries, without waiting for the first polling run.
func TestFeed_Subscribe_StoresEntriesOfNewFeed(t *testing.T) {
	t.Cleanup(testenv.TearDown)
	uid := provisionDefaultTestAccount(t, mustTimeUTC("2026-07-15 10:00:00"))
	testenv.StubHTTP("subscribe.test", "/rss", "./testdata/feed/subscribe_new_feed.xml")

	s := feed.NewService(testenv.DB(), scraper.NewService(stubServerAddr))
	fd, err := s.Subscribe(t.Context(), uid, *must(url.Parse("http://subscribe.test/rss")))
	if err != nil {
		t.Fatalf("got %q, want a nil error", err)
	}

	type feedEntryRow struct {
		DedupKey    string
		FeedID      int
		URL         string
		Title       string
		Description sql.NullString
		Content     sql.NullString
		PublishedAt sql.NullTime
	}
	got := scanRowsOrFatal(t, `
		SELECT dedup_key, feed_id, url, title, description, content, published_at
		FROM feed_entries ORDER BY dedup_key
	`, nil, func(rows *sql.Rows, e *feedEntryRow) error {
		return rows.Scan(&e.DedupKey, &e.FeedID, &e.URL, &e.Title, &e.Description, &e.Content, &e.PublishedAt)
	})
	want := []feedEntryRow{
		{
			DedupKey:    "subscribe-first",
			FeedID:      fd.ID,
			URL:         "http://articles.test/subscribe-first",
			Title:       "First item",
			Description: sql.NullString{String: "First desc", Valid: true},
			PublishedAt: sql.NullTime{Time: mustTimeUTC("2026-07-15 09:00:00"), Valid: true},
		},
		{
			DedupKey:    "subscribe-second",
			FeedID:      fd.ID,
			URL:         "http://articles.test/subscribe-second",
			Title:       "Second item",
			PublishedAt: sql.NullTime{Time: mustTimeUTC("2026-07-15 10:00:00"), Valid: true},
		},
	}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("stored feed entries mismatch:\n%s", d)
	}
}

// Subscribing to a feed that already exists on the server stores its new items,
// without duplicating the items that are already stored.
func TestFeed_Subscribe_StoresNewEntriesOfExistingFeed(t *testing.T) {
	t.Cleanup(testenv.TearDown)
	uidAlice, _ := provisionTestAccount(
		t, "alice@example.com", "alice#password$123", "Pixel9a/Android",
		mustTimeUTC("2026-07-15 10:00:00"),
	)
	uidBob, _ := provisionTestAccount(
		t, "bob@example.com", "bob#password$123", "iPhone17/iOS",
		mustTimeUTC("2026-07-15 10:00:00"),
	)
	feedURL := must(url.Parse("http://subscribe.test/rss"))
	s := feed.NewService(testenv.DB(), scraper.NewService(stubServerAddr))

	testenv.StubHTTP("subscribe.test", "/rss", "./testdata/feed/subscribe_new_feed.xml")
	if _, err := s.Subscribe(t.Context(), uidAlice, *feedURL); err != nil {
		t.Fatalf("got %q, want a nil error for the first subscription", err)
	}

	testenv.StubHTTP("subscribe.test", "/rss", "./testdata/feed/subscribe_existing_feed.xml")
	if _, err := s.Subscribe(t.Context(), uidBob, *feedURL); err != nil {
		t.Fatalf("got %q, want a nil error for the second subscription", err)
	}

	got := scanRowsOrFatal(t, `
		SELECT dedup_key FROM feed_entries ORDER BY dedup_key
	`, nil, func(rows *sql.Rows, k *string) error {
		return rows.Scan(k)
	})
	want := []string{"subscribe-first", "subscribe-second", "subscribe-third"}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("stored feed entries mismatch:\n%s", d)
	}
}

func TestFeed_Unsubscribe(t *testing.T) {
	t.Cleanup(testenv.TearDown)

	testenv.StubHTTP("feeds.bbci.co.uk", "/news/rss.xml", "./testdata/feed/bbc_news_rss.xml")
	feedURL := must(url.Parse("http://feeds.bbci.co.uk/news/rss.xml"))

	// Two users subscribed to the same feed.
	uid, _ := provisionTestAccount(t,
		"unsubscriber@example.com", "test#password$1234", "Pixel9a/Android",
		mustTimeUTC("2026-07-01 13:30:00"))
	otherUID, _ := provisionTestAccount(t,
		"other-subscriber@example.com", "test#password$1234", "Pixel9a/Android",
		mustTimeUTC("2026-07-01 13:30:00"))

	s := feed.NewService(testenv.DB(), scraper.NewService(stubServerAddr))
	fd := must(s.Subscribe(t.Context(), uid, *feedURL))
	must(s.Subscribe(t.Context(), otherUID, *feedURL))

	ok, err := s.Unsubscribe(t.Context(), uid, fd.ID)
	if err != nil {
		t.Fatalf("got %q, want a nil error", err)
	}
	if !ok {
		t.Error("unsubscribing an existing subscription must report true, got false")
	}

	got := scanValOrFatal[int](t, `
		SELECT COUNT(*) FROM feed_subscriptions WHERE user_id = $1 AND feed_id = $2
	`, uid, fd.ID)
	if got != 0 {
		t.Errorf("subscription row count = %d, want 0", got)
	}

	// The feed is shared across all users, so it must survive along with the
	// other user's subscription to it.
	got = scanValOrFatal[int](t, `SELECT COUNT(*) FROM feeds WHERE id = $1`, fd.ID)
	if got != 1 {
		t.Errorf("feed row count = %d, want 1", got)
	}
	got = scanValOrFatal[int](t, `
		SELECT COUNT(*) FROM feed_subscriptions WHERE user_id = $1 AND feed_id = $2
	`, otherUID, fd.ID)
	if got != 1 {
		t.Errorf("other user's subscription row count = %d, want 1", got)
	}
}

func TestFeed_SearchFeeds(t *testing.T) {
	t.Cleanup(testenv.TearDown)

	tests := []struct {
		name, host, path, fixture, query string
		want                             feed.FeedAttrs
	}{
		{
			name:    "wikipedia recent changes",
			host:    "en.wikipedia.org",
			path:    "/w/api.php",
			fixture: "./testdata/feed/wikipedia_recent_changes.xml",
			query:   "http://en.wikipedia.org/w/api.php?limit=50&action=feedrecentchanges&feedformat=rss",
			want: feed.FeedAttrs{
				URL:         *must(url.Parse("http://en.wikipedia.org/w/api.php?limit=50&action=feedrecentchanges&feedformat=rss")),
				SiteURL:     must(url.Parse("https://en.wikipedia.org/wiki/Special:RecentChanges")),
				IconURL:     nil, // no <image> in the feed
				Title:       "Wikipedia  - Recent changes [en]",
				Description: new("Track the most recent changes to the wiki in this feed."),
			},
		},
		{
			name:    "bbc news front page",
			host:    "feeds.bbci.co.uk",
			path:    "/news/rss.xml",
			fixture: "./testdata/feed/bbc_news_rss.xml",
			query:   "http://feeds.bbci.co.uk/news/rss.xml",
			want: feed.FeedAttrs{
				URL:         *must(url.Parse("http://feeds.bbci.co.uk/news/rss.xml")),
				SiteURL:     must(url.Parse("https://www.bbc.co.uk/news")),
				IconURL:     must(url.Parse("https://news.bbcimg.co.uk/nol/shared/img/bbc_news_120x60.gif")),
				Title:       "BBC News",
				Description: new("BBC News - News Front Page"),
			},
		},
	}

	for _, tt := range tests {
		testenv.StubHTTP(tt.host, tt.path, tt.fixture)
		t.Run(tt.name, func(t *testing.T) {
			s := feed.NewService(testenv.DB(), scraper.NewService(stubServerAddr))
			got, err := s.SearchFeeds(t.Context(), tt.query)
			if err != nil {
				t.Fatalf("got %v, want a nil error", err)
			}

			if len(got) != 1 {
				t.Fatalf("got %d results, want exactly 1", len(got))
			}
			wantValue := newFeedValue(feed.Feed{FeedAttrs: tt.want})
			if d := cmp.Diff(wantValue, newFeedValue(feed.Feed{FeedAttrs: got[0]})); d != "" {
				t.Errorf("returned feed mismatch:\n%s", d)
			}
		})
	}
}

func TestFeed_SearchFeeds_Page(t *testing.T) {
	t.Cleanup(testenv.TearDown)
	testenv.StubHTTP("www.nasa.gov", "/news", "./testdata/feed/page_with_feed.html")
	testenv.StubHTTP("www.nasa.gov", "/news-release/feed/", "./testdata/feed/nasa_news_release.xml")
	testenv.StubHTTP("blog.example.com", "/", "./testdata/feed/page_without_feed.html")
	testenv.StubHTTP("engineering.example.com", "/", "./testdata/feed/page_with_body_feed.html")
	testenv.StubHTTP("engineering.example.com", "/feed", "./testdata/feed/engineering_feed.xml")
	testenv.StubHTTP("other.example.com", "/feed", "./testdata/feed/nasa_news_release.xml")
	testenv.StubHTTP("engineering.example.com", "/posts/first/feed", "./testdata/feed/nasa_news_release.xml")
	// The feed that the page declares is not stubbed, so it is not found.
	testenv.StubHTTP("broken.example.com", "/", "./testdata/feed/page_with_broken_feed.html")

	tests := []struct {
		name, query string
		want        feedValue
	}{
		{
			name:  "page with an alternate feed",
			query: "http://www.nasa.gov/news",
			want: feedValue{
				URL:         "http://www.nasa.gov/news-release/feed/",
				SiteURL:     "https://www.nasa.gov",
				Title:       "NASA",
				Description: "Official National Aeronautics and Space Administration Website",
			},
		},
		{
			name:  "page linking a feed from its body",
			query: "http://engineering.example.com/",
			want: feedValue{
				URL:         "http://engineering.example.com/feed",
				SiteURL:     "https://engineering.example.com/",
				Title:       "Example Engineering",
				Description: "Posts of Example Engineering",
			},
		},
		{
			name:  "page without a feed",
			query: "http://blog.example.com/",
			want: feedValue{
				URL:          "http://blog.example.com/",
				SiteURL:      "http://blog.example.com/",
				Title:        "Example Blog",
				Unstructured: true,
			},
		},
		{
			name:  "page whose declared feed is broken",
			query: "http://broken.example.com/",
			want: feedValue{
				URL:          "http://broken.example.com/",
				SiteURL:      "http://broken.example.com/",
				Title:        "Broken Feed Blog",
				Unstructured: true,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := feed.NewService(testenv.DB(), scraper.NewService(stubServerAddr))
			got, err := s.SearchFeeds(t.Context(), tt.query)
			if err != nil {
				t.Fatalf("got %v, want a nil error", err)
			}
			if len(got) != 1 {
				t.Fatalf("got %d results, want exactly 1", len(got))
			}
			if d := cmp.Diff(tt.want, newFeedValue(feed.Feed{FeedAttrs: got[0]})); d != "" {
				t.Errorf("returned feed mismatch:\n%s", d)
			}
		})
	}
}

func TestFeed_SearchFeeds_NeitherFeedNorPage(t *testing.T) {
	t.Cleanup(testenv.TearDown)
	testenv.StubHTTP("api.example.com", "/config.xml", "./testdata/feed/not_a_feed.xml")

	s := feed.NewService(testenv.DB(), scraper.NewService(stubServerAddr))
	if got, err := s.SearchFeeds(t.Context(), "http://api.example.com/config.xml"); err == nil {
		t.Errorf("got %v, want an error", got)
	}
}
