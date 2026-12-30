package localenv

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStubRules(t *testing.T) {
	t.Cleanup(clearStubRules)
	if err := Mount("./testdata/mount"); err != nil {
		t.Fatal(err)
	}
	StubHTTP("blog.localhost:8083", "/page.html", "./testdata/replacement.html")

	const (
		html = "text/html; charset=utf-8"
		json = "application/json"
		// What http.DetectContentType returns for XML.
		sniffedXML = "text/xml; charset=utf-8"
		plain      = "text/plain; charset=utf-8"
	)
	tests := []struct {
		name     string
		url      string
		status   int
		mime     string
		contains string
	}{
		{"file", "http://www.news.com/path/to/file.json", 200, json, "news json"},
		{"query is ignored", "http://www.news.com/path/to/file.json?a=b", 200, json, "news json"},
		{"no extension", "http://feed.test/rss", 200, sniffedXML, "feed without extension"},
		{"index.html", "http://www.news.com/index.html", 200, html, "news top page"},
		{"root directory", "http://www.news.com/", 200, html, "news top page"},
		{"nested directory", "http://www.news.com/blog/", 200, html, "news blog page"},
		{"host with port", "http://blog.localhost:8083/page.html", 200, html, "replacement"},
		{"unknown path", "http://www.news.com/nope", 404, plain, `"www.news.com/nope"`},
		{"unknown host", "http://other.com/index.html", 404, plain, `"other.com/index.html"`},
		{"host without its port", "http://blog.localhost/page.html", 404, plain, `"blog.localhost/page.html"`},
		{"directory without index.html", "http://www.news.com/path/", 404, plain, `"www.news.com/path/"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handleHTTPRequest(rec, httptest.NewRequest(http.MethodGet, tt.url, nil))
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if got := rec.Header().Get("Content-Type"); got != tt.mime {
				t.Errorf("content type = %q, want %q", got, tt.mime)
			}
			if got := rec.Body.String(); !strings.Contains(got, tt.contains) {
				t.Errorf("body = %q, want it to contain %q", got, tt.contains)
			}
		})
	}
}

func TestMount_EditsOnlyItsOwnURLs(t *testing.T) {
	t.Cleanup(clearStubRules)
	StubHTTP("kept.test", "/page", "./testdata/replacement.html")
	StubHTTP("www.news.com", "/index.html", "./testdata/replacement.html")
	if err := Mount("./testdata/mount"); err != nil {
		t.Fatal(err)
	}
	// Replaces one of the two rules that the mounted index.html has.
	StubHTTP("www.news.com", "/", "./testdata/replacement.html")

	for url, want := range map[string]string{
		"http://kept.test/page":          "replacement",
		"http://www.news.com/index.html": "news top page",
		"http://www.news.com/":           "replacement",
	} {
		rec := httptest.NewRecorder()
		handleHTTPRequest(rec, httptest.NewRequest(http.MethodGet, url, nil))
		if got := rec.Body.String(); !strings.Contains(got, want) {
			t.Errorf("%s: body = %q, want it to contain %q", url, got, want)
		}
	}
}

func TestMount_MissingRoot(t *testing.T) {
	t.Cleanup(clearStubRules)
	if err := Mount("./testdata/nonexistent"); err == nil {
		t.Error("expected an error")
	}
}

func TestStubHTTP_MissingFile(t *testing.T) {
	t.Cleanup(clearStubRules)
	StubHTTP("www.news.com", "/gone", "./testdata/nonexistent.html")

	rec := httptest.NewRecorder()
	handleHTTPRequest(rec, httptest.NewRequest(http.MethodGet, "http://www.news.com/gone", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestTearDown_WithoutSnapshot(t *testing.T) {
	defer func() {
		if msg, _ := recover().(string); !strings.Contains(msg, "call localenv.Snapshot") {
			t.Errorf("panic message = %q, want it to mention localenv.Snapshot", msg)
		}
	}()
	TearDown()
}
