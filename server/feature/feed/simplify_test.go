package feed

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/net/html"
	"golang.org/x/tools/txtar"
)

var update = flag.Bool("update", false, "update the golden files in testdata/webpage")

// webpages returns the names of the test pages in testdata/webpage.
func webpages(t *testing.T) []string {
	t.Helper()
	dirs, err := filepath.Glob("testdata/webpage/*")
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no test pages")
	}
	names := make([]string, 0, len(dirs))
	for _, d := range dirs {
		names = append(names, filepath.Base(d))
	}
	return names
}

// simplifyWebpage returns the simplified page of the test page name. version
// is "" for the page as first fetched, and "later" for its later version.
func simplifyWebpage(t *testing.T, name, version string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata/webpage", name, version, "source.html"))
	if err != nil {
		t.Fatal(err)
	}
	// The test URL of a page is its directory name with "-" read as "/".
	page, err := SimplifyPage(raw, "http://"+strings.ReplaceAll(name, "-", "/"))
	if err != nil {
		t.Fatal(err)
	}
	return page
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// parseGoldenPage parses a simplified page that was written by hand or
// formatted by Prettier, which adds whitespace between elements and inside
// texts. SimplifyPage never writes a text of only whitespace and normalizes the
// whitespace of every text, so doing the same after parsing gives back the
// page that it wrote.
func parseGoldenPage(raw []byte) (*html.Node, error) {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	var visit func(n *html.Node)
	visit = func(n *html.Node) {
		for c := n.FirstChild; c != nil; {
			next := c.NextSibling
			if c.Type == html.TextNode {
				if c.Data = normalizeSpace(c.Data); c.Data == "" {
					n.RemoveChild(c)
				}
			} else {
				visit(c)
			}
			c = next
		}
	}
	visit(doc)
	return doc, nil
}

// renderGoldenPage returns the simplified page raw in a form that does not
// depend on its formatting. The parser reorders the attributes of some
// elements, so a page is compared as it renders after parsing.
func renderGoldenPage(t *testing.T, raw []byte) []byte {
	t.Helper()
	doc, err := parseGoldenPage(raw)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := html.Render(&b, doc); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// checkGolden compares got, an HTML page or compact JSON, with the golden file
// at path, or writes got to it with -update. A file is written without
// formatting, which Prettier does on commit, and is compared without the
// whitespace that Prettier adds. On a difference, both are split after each
// ">" or "}", so that the diff shows the parts that differ.
func checkGolden(t *testing.T, path string, got []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	switch filepath.Ext(path) {
	case ".json":
		var b bytes.Buffer
		if err := json.Compact(&b, want); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		want = b.Bytes()
	case ".html":
		want, got = renderGoldenPage(t, want), renderGoldenPage(t, got)
	}
	split := regexp.MustCompile(`[>}]`)
	lines := func(b []byte) []string {
		return strings.SplitAfter(split.ReplaceAllString(string(b), "$0\n"), "\n")
	}
	if diff := cmp.Diff(lines(want), lines(got)); diff != "" {
		t.Errorf("%s differs (-want +got):\n%s", path, diff)
	}
}

// runTxtarCases runs run as a subtest for each case in testdata/dir that has
// the given section, with the sections of the case by name. A case is a txtar
// file, whose comment documents the behaviour that it tests and whose name
// without the extension becomes the name of the subtest. For example, when
// TestEditorState calls runTxtarCases(t, "editor", "state.json", run), the case
// testdata/editor/excluded-node-drops-posts-inside.txtar:
//
//	No post is found inside an excluded node.
//	-- page.html --
//	<body data-id="0">...</body>
//	-- marks.json --
//	{"marked_posts": [], "excluded_links": [], "excluded_nodes": [6]}
//	-- state.json --
//	{"found_posts": [], "excluded_posts": [], "preview": []}
//
// runs as the subtest TestEditorState/excluded-node-drops-posts-inside, with
// these sections:
//
//	map[string]string{
//		"page.html":  "<body data-id=\"0\">...</body>\n",
//		"marks.json": "{\"marked_posts\": [], ...}\n",
//		"state.json": "{\"found_posts\": [], ...}\n",
//	}
func runTxtarCases(t *testing.T, dir, section string, run func(t *testing.T, sections map[string]string)) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("testdata", dir, "*.txtar"))
	if err != nil {
		t.Fatal(err)
	}
	ran := 0
	for _, f := range files {
		archive, err := txtar.ParseFile(f)
		if err != nil {
			t.Fatal(err)
		}
		sections := map[string]string{}
		for _, s := range archive.Files {
			sections[s.Name] = string(s.Data)
		}
		if _, ok := sections[section]; !ok {
			continue
		}
		ran++
		t.Run(strings.TrimSuffix(filepath.Base(f), ".txtar"), func(t *testing.T) { run(t, sections) })
	}
	if ran == 0 {
		t.Fatalf("no cases with the section %s in testdata/%s", section, dir)
	}
}

// parseCasePage parses the simplified page of a case, which may be indented.
func parseCasePage(t *testing.T, page string) (*html.Node, *pageIndex) {
	t.Helper()
	doc, index, err := parseEditorPage(string(renderGoldenPage(t, []byte(page))))
	if err != nil {
		t.Fatal(err)
	}
	return doc, index
}

// checkJSON compares the JSON of got with want, a JSON document.
func checkJSON(t *testing.T, want string, got any) {
	t.Helper()
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var w, g any
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("%v in %s", err, want)
	}
	if err := json.Unmarshal(data, &g); err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(w, g); d != "" {
		t.Errorf("JSON differs (-want +got):\n%s", d)
	}
}

// TestSimplifyPage checks the output of SimplifyPage for each behaviour in
// testdata/simplify.
func TestSimplifyPage(t *testing.T) {
	runTxtarCases(t, "simplify", "want.html", func(t *testing.T, sections map[string]string) {
		got, err := SimplifyPage([]byte(sections["input.html"]), "http://example.com/")
		if err != nil {
			t.Fatal(err)
		}
		want := renderGoldenPage(t, []byte(sections["want.html"]))
		if d := cmp.Diff(string(want), string(renderGoldenPage(t, []byte(got)))); d != "" {
			t.Errorf("page differs (-want +got):\n%s", d)
		}
	})
}

// TestSimplifyPageGolden checks the simplified page of each version of each
// test page against its golden file, and that the page still holds the posts
// of its fixture: the box of a post is an element below the body, and the node
// at the ID of each field has the value of that field in the fixture. The
// fixture is checked even with -update, since no test rewrites a fixture.
func TestSimplifyPageGolden(t *testing.T) {
	for _, name := range webpages(t) {
		for _, version := range []string{"", "later"} {
			t.Run(filepath.Join(name, version), func(t *testing.T) {
				dir := filepath.Join("testdata/webpage", name, version)
				page := simplifyWebpage(t, name, version)
				checkGolden(t, filepath.Join(dir, "simplified.golden.html"), []byte(page))

				_, index, err := parseEditorPage(page)
				if err != nil {
					t.Fatal(err)
				}
				var posts []FoundPost
				readJSON(t, filepath.Join(dir, "posts.fixture.json"), &posts)
				for _, p := range posts {
					box := p.IDs["box"]
					if box <= 0 || box >= len(index.nodes) || index.nodes[box].Type != html.ElementNode {
						t.Errorf("post %d: the box is not an element below the body", box)
						continue
					}
					for f, want := range p.Values {
						id, ok := p.IDs[string(f)]
						if !ok {
							t.Errorf("post %d: the %s has a value but no node", box, f)
							continue
						}
						if id < 0 || id >= len(index.nodes) {
							t.Errorf("post %d: the %s is the node %d, which is not on the page", box, f, id)
							continue
						}
						if got, _ := f.valueOf(index.nodes[id]); got != want {
							t.Errorf("post %d: the %s at node %d is %q, want %q", box, f, id, got, want)
						}
					}
				}
			})
		}
	}
}
