package feed

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/fujidaiti/paperdoll/server/feature/user"
	"github.com/mmcdole/gofeed"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

type Feed struct {
	ID int
	FeedAttrs
	// HasSelectors reports whether the post selectors of an unstructured feed
	// have been saved.
	HasSelectors bool
}

type FeedAttrs struct {
	URL         url.URL
	SiteURL     *url.URL
	IconURL     *url.URL
	Title       string
	Description *string
	// Unstructured reports whether the feed is a web page without a feed,
	// whose posts are extracted with post selectors.
	Unstructured bool
}

// Subscribe creates a new subscription to a web feed for the user, from its URL
// or the URL of a page (see discover). Feeds are identified by the URL and this
// operation is idempotent; subscribing to the same feed (URL) twice has no
// additional effect.
//
// The feed's current entries are stored too, so that they are available before
// the next polling run. A web page without a feed has no entries until its
// selectors are committed (see CommitSelectorEditor).
func (s *Service) Subscribe(ctx context.Context, uid user.UserID, fu url.URL) (Feed, error) {
	// TODO(#123): Check if the f already exists first to avoid making an unnecessary request
	// TODO(#115): Validate and cleanup the url (check schema, remove tracking params, etc.)
	var f Feed
	var items []*gofeed.Item
	if a, is, err := s.discover(ctx, fu); err != nil {
		fmt.Println(err)
		return Feed{}, err
	} else {
		f, items = Feed{FeedAttrs: a}, is
	}
	var su, iu, desc sql.NullString
	if u := f.IconURL; u != nil {
		iu = sql.NullString{String: u.String(), Valid: true}
	}
	if u := f.SiteURL; u != nil {
		su = sql.NullString{String: u.String(), Valid: true}
	}
	if d := f.Description; d != nil {
		desc = sql.NullString{String: *d, Valid: true}
	}

	err := s.DB.QueryRowContext(ctx, `
		INSERT INTO feeds (url, site_url, icon_url, title, description, unstructured)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (url) DO UPDATE SET url = EXCLUDED.url
		RETURNING id, unstructured, extraction_rules IS NOT NULL;
	`, f.URL.String(), su, iu, f.Title, desc, f.Unstructured).Scan(&f.ID, &f.Unstructured, &f.HasSelectors)
	if err != nil {
		return Feed{}, err
	}
	if _, err := saveEntries(ctx, s.DB, f.ID, items); err != nil {
		return Feed{}, err
	}
	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO feed_subscriptions (user_id, feed_id) VALUES ($1, $2)
		ON CONFLICT (user_id, feed_id) DO NOTHING
	`, uid, f.ID)
	if err != nil {
		return Feed{}, err
	}
	return f, nil
}

// Unsubscribe drops the user's subscription to the feed. The feeds row is
// shared across all users, so only the join row is deleted and the feed itself
// stays intact. Reports false with no error if the user was not subscribed,
// true otherwise.
func (s *Service) Unsubscribe(ctx context.Context, uid user.UserID, feedID int) (bool, error) {
	res, err := s.DB.ExecContext(ctx, `
		DELETE FROM feed_subscriptions
		WHERE user_id = $1 AND feed_id = $2;
	`, uid, feedID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n != 0, nil
}

// SearchFeeds searches subscriptable feeds by the given query.
func (s *Service) SearchFeeds(ctx context.Context, query string) ([]FeedAttrs, error) {
	// TODO(#125): Accept arbitrary keywards as a query
	// TODO(#115): Validate and cleanup the url (check schema, remove tracking params, etc.)
	u, err := url.Parse(query)
	if err != nil {
		return []FeedAttrs{}, nil
	}
	a, _, err := s.discover(ctx, *u)
	if err != nil {
		return nil, err
	}
	return []FeedAttrs{a}, nil
}

// discover returns the feed at u and its current items. When u is an HTML page,
// the feed is the first RSS, Atom or JSON feed that the page links as an
// alternate in its head, or else the first feed that the page links from its
// body at one of rootFeedPaths, or else the page itself as an unstructured feed,
// which has no items. It fails when u is neither a feed nor an HTML page.
func (s *Service) discover(ctx context.Context, u url.URL) (FeedAttrs, []*gofeed.Item, error) {
	raw, pageURL, contentType, err := s.fetch(ctx, u)
	if err != nil {
		return FeedAttrs{}, nil, err
	}
	if f, err := gofeed.NewParser().Parse(bytes.NewReader(raw)); err == nil {
		return feedAttrs(u, f), f.Items, nil
	}
	page, err := decodeHTML(raw, contentType)
	if err != nil {
		return FeedAttrs{}, nil, err
	}
	root, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return FeedAttrs{}, nil, err
	}
	var head *html.Node
	for n := range root.Descendants() {
		if n.Type == html.ElementNode && n.Data == "head" {
			head = n
			break
		}
	}
	var title string
	var alternate *url.URL
	if head != nil {
		for n := range head.Descendants() {
			if n.Type != html.ElementNode {
				continue
			}
			switch n.Data {
			case "title":
				if title == "" && n.FirstChild != nil {
					title = normalizeSpace(n.FirstChild.Data)
				}
			case "link":
				rels := strings.Fields(strings.ToLower(attr(n, "rel")))
				if alternate != nil || !slices.Contains(rels, "alternate") {
					continue
				}
				switch strings.ToLower(attr(n, "type")) {
				case "application/rss+xml", "application/atom+xml", "application/feed+json":
					if h, err := pageURL.Parse(attr(n, "href")); err == nil {
						alternate = h
					}
				}
			}
		}
	}
	// A declared feed can be broken, such as one that the site turned off, so
	// the steps below are tried after it fails.
	if alternate != nil {
		if raw, _, _, err := s.fetch(ctx, *alternate); err == nil {
			if f, err := gofeed.NewParser().Parse(bytes.NewReader(raw)); err == nil {
				return feedAttrs(*alternate, f), f.Items, nil
			}
		}
	}
	// Some pages link their feed only from the body, such as a feed icon in
	// the footer. Only a link to one of the usual feed paths at the root of
	// the same host is taken, so that a feed of another site or a comment
	// feed is not taken for the page's feed.
	seen := map[string]bool{}
	for n := range root.Descendants() {
		if n.Type != html.ElementNode || n.Data != "a" {
			continue
		}
		h, err := pageURL.Parse(attr(n, "href"))
		if err != nil || h.Host != pageURL.Host {
			continue
		}
		// Keyed by the path alone, so that at most one fetch per feed path is
		// made, whatever queries the links have.
		path := strings.TrimSuffix(h.Path, "/")
		if !slices.Contains(rootFeedPaths, path) || seen[path] {
			continue
		}
		seen[path] = true
		raw, _, _, err := s.fetch(ctx, *h)
		if err != nil {
			continue
		}
		if f, err := gofeed.NewParser().Parse(bytes.NewReader(raw)); err == nil {
			return feedAttrs(*h, f), f.Items, nil
		}
	}
	if title == "" {
		title = pageURL.Host
	}
	site := *pageURL
	return FeedAttrs{URL: *pageURL, SiteURL: &site, Title: title, Unstructured: true}, nil, nil
}

// rootFeedPaths are the paths at which sites commonly serve their feed, such
// as /feed of WordPress, /rss of Ghost and /index.xml of Hugo.
var rootFeedPaths = []string{
	"/feed", "/rss", "/atom", "/feed.xml", "/rss.xml", "/atom.xml", "/index.xml",
}

// fetch returns the body of the resource at u, its URL after redirects, and
// its Content-Type header.
func (s *Service) fetch(ctx context.Context, u url.URL) ([]byte, *url.URL, string, error) {
	// TODO(#1): Reject internal addresses. The body of a page that is not a
	//      feed reaches the user through the selector editor, so an internal
	//      URL would expose its response.
	res, err := s.scraper.Fetch(ctx, u)
	if err != nil {
		return nil, nil, "", err
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			fmt.Println(err)
		}
	}()
	if res.StatusCode != http.StatusOK {
		return nil, nil, "", fmt.Errorf("failed to fetch %s: %s", u.String(), res.Status)
	}
	// TODO(#113): Limit body size
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, nil, "", err
	}
	return raw, res.Request.URL, res.Header.Get("Content-Type"), nil
}

// decodeHTML returns raw, which was served with contentType, in UTF-8. The
// encoding comes from contentType, or else from the page itself. It fails
// when raw is not an HTML page.
func decodeHTML(raw []byte, contentType string) ([]byte, error) {
	mediaType := contentType
	if mediaType == "" {
		mediaType = http.DetectContentType(raw)
	}
	mediaType, _, err := mime.ParseMediaType(mediaType)
	if err != nil {
		return nil, err
	}
	if mediaType != "text/html" && mediaType != "application/xhtml+xml" {
		return nil, fmt.Errorf("not an HTML page: %s", mediaType)
	}
	// The sniffed type always says UTF-8, so only the served one is passed.
	e, _, _ := charset.DetermineEncoding(raw, contentType)
	return e.NewDecoder().Bytes(raw)
}

func feedAttrs(u url.URL, raw *gofeed.Feed) FeedAttrs {
	a := FeedAttrs{URL: u, Title: raw.Title}
	if raw.Link != "" {
		if su, err := url.Parse(raw.Link); err == nil {
			a.SiteURL = su
		}
	}
	if raw.Image != nil && raw.Image.URL != "" {
		if u, err := url.Parse(raw.Image.URL); err == nil {
			a.IconURL = u
		}
	}
	if raw.Description != "" {
		a.Description = &raw.Description
	}
	return a
}

var (
	ErrFeedNotFound    = errors.New("feed not found")
	ErrNotUnstructured = errors.New("feed is not unstructured")
)
